package p130

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p124"
	"unsafe"
)

func Fn130(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, P, ak, Q, al, R, am, an, S, ao, c, x, f, g, y, ap int32
	var T, o, z, aq, ar, p, A, as, at, h, B, C, U, au, av, D int32
	var E, V, aw, ax, F, q, i, G, ay, W, r, H, az, aA, s, I int32
	var aB, aC, t, aD, X, aE, aF, Y, Z, aa, aG, aH, k, aI, d, ab int32
	var e, l, ac, J, K, aJ, ad, aK, ae, aL, aM, aN, u, af, aO, ag int32
	var aP, j, ah, n, aQ, v, L, aR, aS, w, N, aT, aU, ai, O, aV int32
	var aW, aX int32
	var aY int64
	m.StepsLeft = b - 1
	Fn4702(m, l0+128)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = P
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if ak == P {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = al - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4701(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto e
	}
f:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = S
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ao == S {
		goto q
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if aH != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ab + k*12
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == d {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != ac {
		goto r
	}
	u = l
s:
	if 4294967293 < uint32(u-1) {
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if af == 255 {
		goto g
	}
	aO = af - 1
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(aO)
g:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ag != 255 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ah) < uint32(j) {
		goto v
	}
	n = ah
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ&4 != 0 {
		goto x
	}
	w = j
	N = j*24 + 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == n {
		O = n
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+N))))
	if aU != 0 {
		ai = w
		goto h
	}
	w = w + 1
	N = N + 24
	goto y
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = c + 32
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(g) < uint32(f) {
		goto z
	}
	y = g
A:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = ap & 4
	if T != 0 {
		goto B
	}
	p = g
	A = g*24 + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == y {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+A))))
	if at != 0 {
		h = p
		goto i
	}
	p = p + 1
	A = A + 24
	goto C
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(i) < uint32(q) {
		goto D
	}
	G = i
E:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = ay & 4
	if W == 0 {
		goto F
	}
	s = i
	I = i<<4 | 8
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == G {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+I))))
	if aC != 0 {
		t = s
		goto l
	}
	s = s + 1
	I = I + 16
	goto G
z:
	y = f
	goto A
d:
	goto j
i:
	if uint32(f) <= uint32(h) {
		goto d
	}
	if T != 0 {
		goto H
	}
	D = h
	E = h*24 + 32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == f-1 {
		goto m
	}
	V = D + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+E))))
	if ax == 0 {
		D = V
		E = E + 24
		goto I
	}
	F = V
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	goto j
B:
	o = g
	z = g<<4 | 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == y {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+z))))
	if ar != 0 {
		h = o
		goto i
	}
	o = o + 1
	z = z + 16
	goto J
m:
	F = f
	goto n
H:
	B = h
	C = h<<4 + 24
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == f-1 {
		goto m
	}
	U = B + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+C))))
	if av == 0 {
		B = U
		C = C + 16
		goto K
	}
	F = U
	goto n
o:
	if aa != 3 {
		goto a
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(aG)
	m.StepsLeft = b
	return
D:
	G = q
	goto E
k:
	aa = 3
	goto o
l:
	aD = base.B2i32(uint32(q) <= uint32(t))
	if uint32(q) <= uint32(t) {
		goto L
	}
	X = 2
M:
	if aD|W != 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t*24)+20))
	if aF != 0 {
		goto O
	}
	Y = 2
P:
	Z = Y
Q:
	aa = Z
	goto o
F:
	r = i
	H = i*24 + 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == G {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+H))))
	if aA != 0 {
		t = r
		goto l
	}
	r = r + 1
	H = H + 24
	goto R
L:
	X = 3
	goto M
N:
	Z = X
	goto Q
O:
	Y = 1
	goto P
S:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(aW+aX*12)+4)) = aV + 1
	goto a
b:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	goto S
r:
	J = ac
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == J {
		m.StepsLeft = b - 1
		Fn4586(m, k)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(e)))
		u = aN
		goto s
	}
	K = ab + J*12
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if d != aJ {
		aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
		J = aM
		goto T
	}
	if 4294967293 < uint32(l-1) {
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	if ad == 255 {
		goto p
	}
	aK = ad - 1
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(aK)
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ae != 255 {
		goto U
	}
V:
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	m.StepsLeft = b - 1
	Fn4586(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	aL = ae + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aL)
	goto V
t:
	aP = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aP)
	goto u
v:
	n = j
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	goto b
h:
	O = ai
	goto c
x:
	v = j
	L = j<<4 | 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == n {
		O = n
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+L))))
	if aS != 0 {
		ai = v
		goto h
	}
	v = v + 1
	L = L + 16
	goto W
}
func Fn206(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, n, d, f, o, g, p, c, q, h, r, s int32
	var t int32
	m.StepsLeft = a - 1
	Fn4415(m, l0)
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
	Fn4685(m, c)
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
	Fn4986(m, d)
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
	Fn173(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn178(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn24569(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	Fn4424(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn254(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, t, j, u, v, k, l, n int32
	var o, w, x, e, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 127
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto c
	}
	if g == 0 {
		e = f
		goto a
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	j = 1
	m.StepsLeft = a - 1
	u = Fn717(m, d, c+12, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto e
	}
	k = 9
	l = d
	n = j
f:
	o = 0
	m.StepsLeft = a - 1
	Fn693(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(p)+40)) = 4
	*(*int32)(unsafe.Add(b, uint32(p)+32)) = e
	goto g
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto a
c:
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn692(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = h
		l = 0
		n = i
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	e = t
	goto a
}
func Fn330(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, g, c, h, n, i, o, d, p, q, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn24569(m, f)
	a = m.M
	b = m.StepsLeft
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	i = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	if h&128 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if d == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn24569(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn24569(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b
	return
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, l, B, C, D, E, e, n, o, F, G, f, g, H, p int32
	var h, q, c, d, I, r, J, K, s, i, t, j, k, u, L, N int32
	var O, v, w, P, Q, R, S, x, y int32
	_ = F
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch z - 6 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 34, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	n = e + 88
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto i
	}
	f = o
j:
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(g+(H|f)<<2)))
	if p == -1 {
		goto c
	}
	h = p + g
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == l2 {
		j = h
		goto d
	}
	c = h
	d = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(I != f) != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r != J {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn24543(m, d+16, l2+16, r)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		j = c
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == -1 {
		goto c
	}
	i = s + g
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t != l2 {
		c = i
		d = t
		goto k
	}
	j = i
d:
	k = j
l:
	if k == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if L&4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = E
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	l = Fn3265(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O == 8 {
		goto o
	}
	y = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	F = Fn4540(m, l2)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = G
	goto j
c:
	k = 0
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N != e {
		goto f
	}
	goto n
o:
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, l2, v, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	x = v
r:
	y = x
	goto p
q:
	x = 3
	goto r
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, n, o, p, h, q, i, r, s, e, g, t int32
	var j, u int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l == 6 {
		e = l2
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if f&65280 != 0 {
		goto c
	}
	h = f
d:
	if h&255 == 6 {
		goto e
	}
	m.StepsLeft = c - 1
	i = Fn723(m, b, 2)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		e = b
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn698(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = b
f:
	m.StepsLeft = c - 1
	Fn4702(m, j)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	Fn479(m, l0, l1, g)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != b {
		goto g
	}
	j = e
	goto f
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = p
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	g = q
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn504(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, g, s, t, f, d, e, u, h int32
	var v, w, x, i, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn730(m, l, 8558653, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	g = Fn4630(m, 57527752, r)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f = t
e:
	if f != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	i = x
	j = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto c
d:
	f = 0
	goto e
f:
	m.StepsLeft = b - 1
	d = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5034(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto h
	}
i:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(v)
	i = e
	j = 262
	goto g
h:
	base.MemoryCopy(m, h, f, d)
	goto i
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, c, d, l, g, h, n, o, p, q, r, s, t int32
	var e int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 2 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if o&4 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	q = Fn824(m, l0, p+l2*20)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = 0
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn702(m, s, l1, l2+1, 8571856)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = -1
c:
	m.StepsLeft = b
	return e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = j + l2*28
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if k != 64 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = 0
	if g&65280 == h {
		e = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
}
func Fn643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	o := m.M
	var f, c, i, j, g, d, k, l, a, h, n, e int32
	f = 0
	if l1 == f {
		e = f
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(o, uint32(l0))))
	i = 255
	if base.B2i32(base.B2i32(c == 95)|base.B2i32(126 < uint32(c))|base.B2i32(229 < uint32((c-91)&i)) == 0)&base.B2i32(uint32((c-123)&i) < 230) != 0 {
		e = f
		goto a
	}
	j = 1
	g = l0 + j
	d = l1 - j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = base.B2i32(d == 0)
	if d == 0 {
		e = k
		goto a
	}
	l = 1
	a = int32(*(*uint8)(unsafe.Add(o, uint32(g))))
	h = 255
	n = 229
	if base.B2i32(126 < uint32(a))|base.B2i32(245 < uint32((a-58)&h))|base.B2i32(a == 95)|(base.B2i32(uint32(n) < uint32((a-91)&h))|base.B2i32(uint32(n) < uint32((a-123)&h))) != 0 {
		g = g + l
		d = d - l
		goto b
	}
	e = k
a:
	m.StepsLeft = b
	return e
}
func Fn690(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, c, y, z, d, e, A, B, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g - 1 {
	case 0:
		goto a
	case 1, 2:
		goto b
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	default:
		f = 0
	}
i:
	m.StepsLeft = b
	return f
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	c = Fn4630(m, 57527752, x)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = z
k:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+192))
	f = B
	goto i
g:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b
	return v
f:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+184))
	m.StepsLeft = b
	return t
e:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+120))
	m.StepsLeft = b
	return r
d:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+180))
	m.StepsLeft = b
	return p
c:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+176))
	m.StepsLeft = b
	return n
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+172))
	m.StepsLeft = b
	return k
a:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+168))
	m.StepsLeft = b
	return i
j:
	d = 0
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(e)+188))
	m.StepsLeft = b
	return A
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, o, p, g, q, r, h, i, s, j, e, t, u int32
	var v, w, k, d, x, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if n != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l1&-2 == 16 {
		goto f
	}
	if base.B2i32(f != 6)|base.B2i32(3 < uint32(l1-30)) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + g
	q = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	m.StepsLeft = b - 1
	Fn699(m, l0, 8604102, c+g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h == 10 {
		goto g
	}
	j = l2
	e = h
h:
	switch e {
	case 0:
		k = 8620815
		goto e
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn688(m, e)
	a = m.M
	b = m.StepsLeft
	d = w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	Fn699(m, l0, 8601118, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto a
f:
	if f != 6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn700(m, l0, 8501036, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = s
	goto h
e:
	d = k
	goto b
j:
	k = 8667609
	goto e
i:
	d = 8681756
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = v + 16
	goto b
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, f, h, p, z, e, j, A, q, c, r, B, k, l, C int32
	var D, E, s, t, u, F, v, w, G, H, i, x, y, I, n, J int32
	var K, L, N, g int32
	var O, P int64
	_, _ = D, F
	o = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		g = o
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 5:
		goto e
	case 4:
		goto f
	default:
		g = o
	}
a:
	m.StepsLeft = b
	return g
f:
	n = 0
	if l2 == n {
		g = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = P
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	N = K | L&254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(N)
	g = n
	goto a
e:
	y = 0
	if l2 == y {
		g = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	m.StepsLeft = b
	return 0
d:
	if l2 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	h = l0 + 66
	p = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	j = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	m.StepsLeft = b - 1
	A = Fn24542(m, 8810875, j, 4)
	a = m.M
	b = m.StepsLeft
	if A == p {
		goto h
	}
	q = 0
	m.StepsLeft = b - 1
	c = Fn24568(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == q {
		i = q
		goto b
	}
	r = 0
	base.MemoryFill(m, c, r, int32(112))
	m.StepsLeft = b - 1
	B = Fn24547(m, h, 43)
	a = m.M
	b = m.StepsLeft
	if B == r {
		goto i
	}
	l = p
j:
	m.StepsLeft = b - 1
	C = Fn24547(m, h, 101)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto k
	}
	s = j
l:
	if s&255 == 97 {
		goto m
	}
	w = l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if w&8 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn24385(m, f)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 15851
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15852
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15853
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15854
	m.StepsLeft = b - 1
	H = Fn24521(m, c)
	a = m.M
	b = m.StepsLeft
	i = H
b:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto o
	}
	x = -1
p:
	m.StepsLeft = b
	return x
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	i = 0
	goto b
i:
	if j == 114 {
		goto q
	}
	k = 4
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = k
	goto j
q:
	k = 8
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	D = Fn24347(m, f, 2, e+16)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = E
	goto l
m:
	t = 0
	m.StepsLeft = b - 1
	u = Fn24347(m, f, 3, t)
	a = m.M
	b = m.StepsLeft
	if u&1 == t {
		goto s
	}
t:
	v = l | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 1
	m.StepsLeft = b - 1
	F = Fn24347(m, f, 4, e)
	a = m.M
	b = m.StepsLeft
	goto t
o:
	x = 0
	goto p
}
func Fn897(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, g, h, o, j, v, k, p, l, n, w, q, x, r int32
	var d, i, y, z, e, f, A, s, B, C, D int32
	_, _ = y, C
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	u = Fn4556(m, l0, 8821346, 10)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	g = 8821346
	h = 0
	m.StepsLeft = a - 1
	Fn24381(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn24548(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g == o {
		goto d
	}
	j = o - g
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[6]))))
	if v != 0 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[7]))
	if k == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)))
	if p == 0 {
		d = h
		goto a
	}
	l = p
	n = k + 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn24558(m, g, l, j)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(n)))
	if r != 0 {
		l = r
		n = n + 4
		goto e
	}
	d = h
a:
	i = d
h:
	if i == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	e = Fn24556(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn5034(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	s = f + 16
	if e != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(e+s))) = uint8(B)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	C = Fn4599(m, l0, 8821346, 10, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	i = 0
	goto h
l:
	d = q + 1
	goto a
f:
	q = l + j
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if x == 61 {
		goto l
	}
	goto g
i:
	m.StepsLeft = a - 1
	y = Fn4616(m, l0, 8821346, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
j:
	base.MemoryCopy(m, s, i, e)
	goto k
}
func Fn1094(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, e, f, g, q, h, i, j, r, k, s int32
	var t, u int32
	var v, w int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1092(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4419(m, c, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0-24))))
	if p != 1 {
		goto b
	}
	d = 20
	e = *(*int32)(unsafe.Add(a, uint32(l0-d)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c-24))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c-d))) = e
	switch e - f {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	i = 16
	w = *(*int64)(unsafe.Add(a, uint32(l0-i)))
	*(*int64)(unsafe.Add(a, uint32(c-i))) = w
	j = 4
	r = *(*int32)(unsafe.Add(a, uint32(l0-j)))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = r
	k = 8
	s = *(*int32)(unsafe.Add(a, uint32(l0-k)))
	m.StepsLeft = b - 1
	t = Fn5043(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-k))) = t
	goto b
c:
	h = 16
	v = *(*int64)(unsafe.Add(a, uint32(l0-h)))
	*(*int64)(unsafe.Add(a, uint32(c-h))) = v
	m.StepsLeft = b
	return c
e:
	g = 16
	q = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(c-g))) = q
	m.StepsLeft = b
	return c
}
func Fn1192(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, f, g, h, q, r, s int32
	var t, u, v, w, x, y int32
	_ = u
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn731(m, j, e, 8862327, c)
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
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	g = f - 8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + d
	goto d
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1156(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	u = Fn739(m, l1, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1193(m, w-24, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1201(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[10]))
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
	k = Fn731(m, h, f, 8621142, b)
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
	Fn1202(m, n, o, p, q)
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
func Fn1209(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, c, f, p, g, q, d, r, s, h, t, u, i, j, k int32
	var l, v, w, n, x, y, z int32
	e = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != f {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	t = Fn717(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	i = d
	j = 9
	k = h
e:
	l = 0
	m.StepsLeft = a - 1
	Fn693(m, j, k, l, l, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn1089(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1208(m, c+16, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	goto f
c:
	g = 1
	m.StepsLeft = a - 1
	Fn692(m, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = e
		j = f
		k = e
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	goto b
}
func Fn1245(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn739(m, l1, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t - 8
	m.StepsLeft = b - 1
	f = Fn997(m)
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
	Fn691(m)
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
	Fn1156(m, o)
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
	w = Fn5043(m, h)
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
func Fn1273(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, d, l, n, o, p, c, h, q, r, s, f, i, t, j int32
	var u, v, w, k, x int32
	_ = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int32)(unsafe.Add(a, uint32(g-24)))
	d = l0 + 72
	m.StepsLeft = b - 1
	Fn4702(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g-28)))
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	c = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c == p)|base.B2i32(c == o) == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	q = Fn739(m, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = s - 8
	m.StepsLeft = b - 1
	i = Fn997(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	base.MemoryCopy(m, i, e, int32(224))
	j = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if j != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if k != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		c = h
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	u = Fn5043(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = u
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = k
	goto h
}
func Fn1326(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, j, k, f, g, A, B, l, n, o, p int32
	var c, h, C, d, D, E, F, G, q, i, H, r, s, t, e, I int32
	var J, K, L, N, O, P int32
	_ = O
	u = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if w != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	if base.B2i32(z != 0) == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	if j != 0 {
		goto i
	}
	k = 57623824
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto l
	}
m:
	k = f + 32
	goto j
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	K = Fn1388(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if base.B2i32(K != -1)&(N^1) != 0 {
		goto b
	}
	O = 57531168
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = P | 2
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	if e == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[19])) = t
	goto d
h:
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[13])) = x
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	t = y
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[13])) = n
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	if o == -1 {
		goto o
	}
	r = o
p:
	s = r
q:
	t = s
	goto e
i:
	l = j
r:
	n = l
	goto f
s:
	B = *(*int32)(unsafe.Add(a, uint32(g)+104))
	l = B
	goto r
k:
	n = 0
	goto f
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 1 {
		goto s
	}
	goto m
o:
	p = 57623824
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto v
	}
w:
	p = c + 32
	goto t
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if F != 149 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if G != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	if q != 0 {
		i = q
		goto g
	}
c:
	i = d
g:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = H
	goto p
u:
	s = 0
	goto q
v:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto x
	}
	goto w
y:
	D = *(*int32)(unsafe.Add(a, uint32(h)+68))
	i = D
	goto g
n:
	m.StepsLeft = b
	return
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	m.StepsLeft = a - 1
	d = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn746(m, l1, 8704121, 4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn742(m, l1, 8694032, 4, i&15)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn742(m, l1, 8499062, 5, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn742(m, l1, 8623476, 5, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn742(m, l1, 8662315, 10, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn742(m, l1, 8662272, 11, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn742(m, l1, 8770443, 11, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return l1
	}
a:
	m.StepsLeft = a
	return 0
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
	goto c
}
func Fn1433(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, j, k, t, u, l, n, o int32
	var p, v, w, e, x int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto c
	}
	if g == 0 {
		e = f
		goto a
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	t = Fn717(m, d, c+12, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto e
	}
	l = k
	n = 9
	o = d
f:
	p = 0
	m.StepsLeft = a - 1
	Fn693(m, n, l, p, p, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn1414(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = w
	goto a
c:
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn692(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = i
		n = h
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	e = j
	goto a
}
func Fn1500(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, s, F, j, G, t, H, k, I, u, J, v, w, x, y int32
	var z, A, K, l, B, C, h, f, i int32
	var L, n, d, N, o, e, O, P, Q, g, R, p, c float64
	var D, q int64
	r = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto e
	}
	j = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 5 {
		goto f
	}
	t = 1
	m.StepsLeft = a - 1
	n = Fn720(m, j, t)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if base.F64_ne(n, n) != 0 {
		v = j
		w = t
		goto g
	}
	d = n
h:
	k = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 5 {
		goto i
	}
	u = 2
	m.StepsLeft = a - 1
	o = Fn720(m, k, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if base.F64_eq(o, o) != 0 {
		e = o
		goto c
	}
	v = k
	w = u
g:
	x = 20
	y = v
	z = w
	A = 9
j:
	m.StepsLeft = a - 1
	Fn693(m, A, z, 0, x, y)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	if base.F64_eq(e, e)&base.F64_eq(d, d) == 0 {
		goto k
	}
	D = base.I64_reinterpret_f64(e)
	l = base.I32_wrap_i64(int64(uint64(D) >> 32))
	B = base.I32_wrap_i64(D)
	if l-1072693248|B == 0 {
		goto l
	}
	C = int32(uint32(l)>>30) & 2
	q = base.I64_reinterpret_f64(d)
	h = C | base.I32_wrap_i64(int64(uint64(q)>>63))
	f = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if f|base.I32_wrap_i64(q) == 0 {
		goto m
	}
	i = l & 2147483647
	if i|B == 0 {
		goto n
	}
	if i == 2146435072 {
		goto o
	}
	if base.B2i32(f != 2146435072)&base.B2i32(uint32(f) <= uint32(i+67108864)) == 0 {
		goto p
	}
	if C != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Q = Fn24453(m, base.F64_abs(base.F64_div(d, e)))
	b = m.M
	a = m.StepsLeft
	g = Q
s:
	switch h - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
		p = g
	}
d:
	c = p
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
e:
	s = 2
	m.StepsLeft = a - 1
	Fn692(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		x = 0
		y = r
		z = r
		A = 1
		goto j
	}
b:
	m.StepsLeft = a
	return
f:
	L = *(*float64)(unsafe.Add(b, uint32(j)))
	d = L
	goto h
i:
	N = *(*float64)(unsafe.Add(b, uint32(k)))
	e = N
	goto c
k:
	c = base.F64_add(d, e)
	goto a
l:
	m.StepsLeft = a - 1
	O = Fn24453(m, d)
	b = m.M
	a = m.StepsLeft
	c = O
	goto a
m:
	switch h - 2 {
	case 0:
		goto w
	case 1:
	default:
		p = d
		goto d
	}
	c = float64(-3.141592653589793)
	goto a
w:
	c = float64(3.141592653589793)
	goto a
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
x:
	R = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[24])))
	p = R
	goto d
o:
	if f != 2146435072 {
		goto x
	}
	P = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[25])))
	c = P
	goto a
p:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
q:
	if uint32(f+67108864) < uint32(i) {
		g = float64(0)
		goto s
	}
	goto r
v:
	c = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
u:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
t:
	c = base.F64_neg(g)
	goto a
}
func Fn1532(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, an, E, ao, l, ap, F, aq, n, ar, G, as, H, I, J, K int32
	var L, N, at, O, o, P, Q, R, S, p, h, T, U, V, q, i int32
	var W, X, r, Y, Z, j int32
	var au, s, c, av, t, e, aa, ab, f float64
	var g, u, d, ac, ad, ae, af, v, ag, ah, ai, w, x, y, aj, ak int64
	var z, A, k, B, al, C, am int64
	D = 0
	an = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if an != 2 {
		goto f
	}
	l = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ap == 5 {
		goto g
	}
	F = 1
	m.StepsLeft = a - 1
	s = Fn720(m, l, F)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if base.F64_ne(s, s) != 0 {
		H = l
		I = F
		goto h
	}
	c = s
i:
	n = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ar == 5 {
		goto j
	}
	G = 2
	m.StepsLeft = a - 1
	t = Fn720(m, n, G)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if base.F64_eq(t, t) != 0 {
		e = t
		goto c
	}
	H = n
	I = G
h:
	J = 20
	K = H
	L = I
	N = 9
k:
	m.StepsLeft = a - 1
	Fn693(m, N, L, 0, J, K)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	g = base.I64_reinterpret_f64(e)
	u = g << 1
	if base.B2i32(u == 0)|base.F64_ne(e, e) == 0 {
		goto l
	}
m:
	aa = base.F64_mul(c, e)
	f = base.F64_div(aa, aa)
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
f:
	E = 2
	m.StepsLeft = a - 1
	Fn692(m, E, E)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		J = 0
		K = D
		L = D
		N = 1
		goto k
	}
b:
	m.StepsLeft = a
	return
g:
	au = *(*float64)(unsafe.Add(b, uint32(l)))
	c = au
	goto i
j:
	av = *(*float64)(unsafe.Add(b, uint32(n)))
	e = av
	goto c
n:
	ac = d << 1
	if uint64(ac) <= uint64(u) {
		goto o
	}
	P = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if o == 0 {
		goto p
	}
	h = o
	v = d&4503599627370495 | 4503599627370496
q:
	if P == 0 {
		goto r
	}
	i = P
	w = g&4503599627370495 | 4503599627370496
s:
	if i < h {
		goto t
	}
	z = v
	r = h
u:
	A = z - w
	if A < 0 {
		k = z
		goto d
	}
	if A != 0 {
		k = A
		goto d
	}
	f = base.F64_mul(c, float64(0))
	goto a
l:
	d = base.I64_reinterpret_f64(c)
	O = 2047
	o = base.I32_wrap_i64(int64(uint64(d)>>52)) & O
	if o != O {
		goto n
	}
	goto m
o:
	if ac == u {
		goto v
	}
	ab = c
w:
	f = ab
	goto a
v:
	ab = base.F64_mul(c, float64(0))
	goto w
p:
	Q = 0
	ad = d << 12
	if 0 <= ad {
		goto x
	}
	p = Q
y:
	h = p
	v = d << (uint(base.I64_extend_i32_u(1-p)) % 64)
	goto q
x:
	ae = ad
	R = Q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = R - 1
	af = ae << 1
	if 0 <= af {
		ae = af
		R = S
		goto z
	}
	p = S
	goto y
r:
	T = 0
	ag = g << 12
	if 0 <= ag {
		goto A
	}
	q = T
B:
	i = q
	w = g << (uint(base.I64_extend_i32_u(1-q)) % 64)
	goto s
A:
	ah = ag
	U = T
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = U - 1
	ai = ah << 1
	if 0 <= ai {
		ah = ai
		U = V
		goto C
	}
	q = V
	goto B
t:
	x = v
	W = h
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = x - w
	if y < 0 {
		aj = x
		goto e
	}
	if y != 0 {
		aj = y
		goto e
	}
	f = base.F64_mul(c, float64(0))
	goto a
E:
	z = ak
	r = i
	goto u
e:
	ak = aj << 1
	X = W - 1
	if i < X {
		x = ak
		W = X
		goto D
	}
	goto E
d:
	if uint64(k) <= 4503599627370495 {
		goto F
	}
	C = k
	j = r
G:
	if 0 < j {
		goto H
	}
	am = int64(uint64(C) >> (uint(base.I64_extend_i32_u(1-j)) % 64))
I:
	f = base.F64_reinterpret_i64(d&int64(-9223372036854775807-1) | am)
	goto a
F:
	B = k
	Y = r
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = Y - 1
	al = B << 1
	if uint64(B) < 2251799813685248 {
		B = al
		Y = Z
		goto J
	}
	C = al
	j = Z
	goto G
H:
	am = C - 4503599627370496 | base.I64_extend_i32_u(j)<<52
	goto I
}
func Fn1534(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, u, c, v, i, w, d, x, j, y, k, l, n, o int32
	var p, q, z int32
	var A, e, r, B, f, s, C float64
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	e = Fn720(m, c, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.F64_ne(e, e) != 0 {
		k = c
		l = i
		goto e
	}
	r = e
f:
	d = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 5 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	f = Fn720(m, d, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_eq(f, f) != 0 {
		s = f
		goto b
	}
	k = d
	l = j
e:
	n = 20
	o = k
	p = l
	q = 9
h:
	m.StepsLeft = a - 1
	Fn693(m, q, p, 0, n, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	m.StepsLeft = a - 1
	C = Fn24475(m, r, s)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l1))) = C
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn692(m, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = g
		p = g
		q = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	A = *(*float64)(unsafe.Add(b, uint32(c)))
	r = A
	goto f
g:
	B = *(*float64)(unsafe.Add(b, uint32(d)))
	s = B
	goto b
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, b, k, l, d, n, e, o, p, h, q, r, i, s, f, g int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == l1 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn1537(m, b+12, 4, 1)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		g = -1
		goto c
	}
	d = l1 - l0
	if d == -1 {
		goto e
	}
	e = d + 1
	if d&e == 0 {
		goto f
	}
	p = base.I32_rem_u_s(int32(-1), e)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if uint32(h) <= uint32(-2-p) {
		i = h
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn1537(m, b+12, 4, 1)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != -1 {
		goto g
	}
	g = -1
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	g = 0
	goto c
b:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(c, uint32(b)+12))
	f = n
	goto a
d:
	s = base.I32_rem_u_s(i, e)
	f = s + l0
	goto a
f:
	o = *(*int32)(unsafe.Add(c, uint32(b)+12))
	i = o
	goto d
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1555(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn1555(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1589(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, f, v, c, w, x, g, h, y, i, d, z, A, j, k int32
	var B, l, n, o, p, q, r, C, s, t, D, E int32
	e = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto c
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn710(m, c, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		l = c
		n = g
		goto e
	}
	i = h
f:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 6 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	k = Fn710(m, d, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		s = k
		goto b
	}
	l = d
	n = j
e:
	o = 4
	p = l
	q = n
	r = 9
h:
	m.StepsLeft = a - 1
	Fn693(m, r, q, 0, o, p)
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
	D = *(*int32)(unsafe.Add(b, _consts[26]))
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	E = Fn24549(m, i+t, s+t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a
	return
c:
	f = 2
	m.StepsLeft = a - 1
	Fn692(m, f, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		o = 0
		p = e
		q = e
		r = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	i = x
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	s = A
	goto b
i:
	*(*int32)(unsafe.Add(b, _consts[26])) = 74433188
	goto j
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, c, d, h, l, n, f, e, i, o, p, q, j, g int32
	k = m.G0
	c = k - 256
	m.G0 = c
	if l3-l1 == 1 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = l0 + d
			if uint32(l2) <= uint32(h) {
				g = d
				break
			}
			l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
			if l4 == base.B2i32(l != n) {
				g = d
				break
			}
			d = d + 1
			continue
			break
		}
	} else {
		base.MemoryFill(m, c, int32(0), int32(256))
		f = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l3) <= uint32(f) {
				break
			}
			q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
			j = 1
			*(*uint8)(unsafe.Add(b, uint32(c+q))) = uint8(j)
			f = f + j
			continue
			break
		}
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = l0 + e
			if uint32(l2) <= uint32(i) {
				g = e
				break
			}
			o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
			if p != l4 {
				g = e
				break
			}
			e = e + 1
			continue
			break
		}
	}
	m.G0 = c + 256
	m.StepsLeft = a
	return g
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, c, e, q, r, i, s, d, f, j, t, u int32
	var v, w, x, k, y, z, A, l, B int32
	g = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4727(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = h
	e = h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn4727(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = i
	f = i
g:
	j = 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	v = Fn1579(m, e+j, t, f+j, u, l2)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return v
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g
	e = o
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = g
	f = r
	goto g
}
func Fn1871(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, d, e int32
	var q, r int64
	_ = i
	f = m.G0
	b = f - 48
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[27])) = 2
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, _consts[29])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	m.StepsLeft = c - 1
	i = Fn3258(m, 57619144, 57619192)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 4 {
		goto b
	}
	m.StepsLeft = c - 1
	n = Fn4715(m, b, 0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = n
c:
	m.G0 = b + 48
	e = 0
	m.StepsLeft = c
	return base.B2i32(e < d) - base.B2i32(d < e)
a:
	m.StepsLeft = c
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
	goto c
}
func Fn2046(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var z, i, A, B, C, c, j, e, n, o, p, f, d, D, q, r int32
	var k, l, s, t, E, F, u, g, v, h, w, G, x, H, y int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z != 7 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = B
	j = C
	e = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto d
	}
	n = 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+n))))
	if o != n {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if f != d {
		goto f
	}
	x = p
g:
	H = *(*int32)(unsafe.Add(a, uint32(x-8)))
	y = int32(int64(e) | int64(int32(1)<<(uint(H-1)%32)))
h:
	c = c + (A<<1&8 ^ 24)
	j = j - 1
	e = y
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return e
e:
	if o == 0 {
		y = e
		goto h
	}
	goto a
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if D&1 != 0 {
		goto i
	}
	u = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == d)
	if g == d {
		h = v
		goto b
	}
	if g != 0 {
		u = g
		goto j
	}
	h = v
b:
	w = h
k:
	if w == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	x = G
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto l
	}
	r = q + 1
	k = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = r - 1
	s = 0
	t = base.B2i32(l != s)
	if l == s {
		h = t
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	F = *(*int32)(unsafe.Add(a, uint32(E+k)))
	if F != d {
		r = l
		k = k + 4
		goto m
	}
	h = t
	goto b
l:
	w = 0
	goto k
}
func Fn2064(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, k, l, d, f, n, g, o, p, h, q, i, r, s int32
	var t, u int32
	e = l0 - 12
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = k
	f = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if n != 0 {
		goto e
	}
f:
	d = d + (j<<1&8 ^ 24)
	f = f - 1
	goto d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn4415(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn2029(m, g-56)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(b, uint32(g-16))) = -4294967296
		p = 0
		*(*uint8)(unsafe.Add(b, uint32(g-24))) = uint8(p)
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn2019(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4618(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn4986(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, g, bH, t, bI, h, i, bJ, u, v, V, W, X, w int32
	var Y, Z, aa, ab, ac, x, d, bK, ad, bL, ae, bM, af, bN, ag, bO int32
	var ah, bP, ai, bQ, aj, bR, ak, bS, al, bT, am, bU, an, bV, ao, bW int32
	var ap, bX, aq, bY, ar, bZ, y, as, at, au, p, q, av, z, j, aw int32
	var ax, ay, az, c, aA, aB, aC, b0, aD, b1, aE, b2, aF, b3, aG, b4 int32
	var aH, b5, aI, b6, aJ, b7, aK, b8, aL, b9, aM, ca, aN, cb, aO, cc int32
	var aP, cd, aQ, ce, aR, aS, cf, r, A, aT, aU, s, B, n, C, D int32
	var aV, aW, aX, E, aY, aZ, a0, F, a1, a2, cg, G, a3, a4, a5, a6 int32
	var H, I, a7, k, a8, a9, ch, ba, ci, bb, cj, bc, ck, J, bd, be int32
	var bf, o, K, bg, cl, bh, bi, L, bj, bk, bl, N, bm, bn, cm, O int32
	var bo, bp, bq, br, P, Q, bs, l, bt, bu, cn, bv, co, bw, cp, bx int32
	var cq, R, by, bz, bA, S, T, bB, cr, cs, bC, bD, bE, U, ct, cu int32
	var cv, e int32
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bF == 0 {
		e = f
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bG == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		e = f
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(l1 == 0)|base.B2i32(bH != l0) != 0 {
		e = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(t-16212) < 4294967264 {
		e = f
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bI != 0 {
		goto g
	}
	if t != 16190 {
		goto h
	}
i:
	h = 1
	i = 0
	if l2 == h {
		goto j
	}
	if l1 != 0 {
		goto k
	}
	bE = 1
l:
	U = bE
c:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if U != ct {
		e = -3
		goto a
	}
h:
	m.StepsLeft = b - 1
	cu = Fn2148(m, l0, l1+l2, l2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto m
	}
	if cu != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1
	e = 0
a:
	m.StepsLeft = b
	return e
g:
	if t == 16190 {
		goto i
	}
	e = f
	goto a
j:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = h + bJ
	if 65520 < uint32(u) {
		goto o
	}
	v = u
p:
	V = v + i
	W = V << 16
	if 65520 < uint32(V) {
		goto q
	}
	X = W
r:
	U = X | v
	goto c
o:
	v = u - 65521
	goto p
q:
	X = W + 983040
	goto r
k:
	if 16 <= uint32(l2) {
		goto s
	}
	if l2 == 0 {
		o = h
		K = i
		goto d
	}
	aW = l2 & 3
	if aW == 0 {
		goto t
	}
	aX = l2
	E = l1
	aY = h
	aZ = i
	a0 = aW
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	a1 = E + F
	a2 = aX - F
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = aY + cg
	a3 = G + aZ
	a4 = a0 - F
	if a4 != 0 {
		aX = a2
		E = a1
		aY = G
		aZ = a3
		a0 = a4
		goto u
	}
	a5 = a2
	a6 = a1
	H = G
	I = a3
v:
	if uint32(l2) < 4 {
		o = H
		K = I
		goto d
	}
	a7 = a5
	k = a6
	a8 = H
	a9 = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ba = a8 + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	bb = ba + ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	bc = bb + cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	J = bc + ck
	bd = J + (bc + (bb + (ba + a9)))
	be = 4
	bf = a7 - be
	if bf != 0 {
		a7 = bf
		k = k + be
		a8 = J
		a9 = bd
		goto w
	}
	o = J
	K = bd
d:
	bg = 65521
	cl = base.I32_rem_u_s(K, bg)
	if 65520 < uint32(o) {
		goto x
	}
	bh = o
y:
	U = cl<<16 | bh
	goto c
e:
	bE = bD<<16 | bC
	goto l
b:
	bB = 65521
	cr = base.I32_rem_u_s(T, bB)
	cs = base.I32_rem_u_s(S, bB)
	bC = cs
	bD = cr
	goto e
f:
	if uint32(n) < 4 {
		S = P
		T = Q
		goto b
	}
	bs = bq
	l = br
	bt = P
	bu = Q
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bv = bt + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	bw = bv + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	bx = bw + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	R = bx + cq
	by = R + (bx + (bw + (bv + bu)))
	bz = 4
	bA = bs - bz
	if bA != 0 {
		bs = bA
		l = l + bz
		bt = R
		bu = by
		goto z
	}
	S = R
	T = by
	goto b
A:
	bi = n
	L = B
	bj = C
	bk = D
	bl = aV
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	bm = L + N
	bn = bi - N
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = bj + cm
	bo = O + bk
	bp = bl - N
	if bp != 0 {
		bi = bn
		L = bm
		bj = O
		bk = bo
		bl = bp
		goto B
	}
	bq = bn
	br = bm
	P = O
	Q = bo
	goto f
s:
	if 5552 <= uint32(l2) {
		goto C
	}
	aw = l1
	ax = l2
	ay = h
	az = i
D:
	c = aw
	aA = ax
	aB = ay
	aC = az
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aD = aB + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aE = aD + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aF = aE + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aG = aF + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aH = aG + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aI = aH + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aJ = aI + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aK = aJ + b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aL = aK + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aM = aL + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aN = aM + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aO = aN + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aP = aO + cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aQ = aP + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aR = aQ + ce
	aS = 15
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c+aS))))
	r = aR + cf
	A = aD + aC + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + aO + aP + aQ + aR + r
	aT = 16
	aU = c + aT
	s = aA - aT
	if uint32(aS) < uint32(s) {
		c = aU
		aA = s
		aB = r
		aC = A
		goto E
	}
	if s == 0 {
		S = r
		T = A
		goto b
	}
	B = aU
	n = s
	C = r
	D = A
F:
	aV = n & 3
	if aV != 0 {
		goto A
	}
	bq = n
	br = B
	P = C
	Q = D
	goto f
C:
	w = l1
	Y = l2
	Z = h
	aa = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z
	ac = aa
	x = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = w + x
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = ab + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = ad + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = ae + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ag = af + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ah = ag + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ai = ah + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aj = ai + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ak = aj + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	al = ak + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	am = al + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	an = am + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	ao = an + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	ap = ao + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	aq = ap + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	ar = aq + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	y = ar + bZ
	as = ad + ac + ae + af + ag + ah + ai + aj + ak + al + am + an + ao + ap + aq + ar + y
	at = x + 16
	if at != 5552 {
		ab = y
		ac = as
		x = at
		goto H
	}
	au = 65521
	p = base.I32_rem_u_s(as, au)
	q = base.I32_rem_u_s(y, au)
	av = 5552
	z = w + av
	j = Y - av
	if 5551 < uint32(j) {
		w = z
		Y = j
		Z = q
		aa = p
		goto G
	}
	if j == 0 {
		bC = q
		bD = p
		goto e
	}
	if uint32(j) < 16 {
		B = z
		n = j
		C = q
		D = p
		goto F
	}
	aw = z
	ax = j
	ay = q
	az = p
	goto D
t:
	a5 = l2
	a6 = l1
	H = h
	I = i
	goto v
x:
	bh = o - bg
	goto y
m:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16210
	m.StepsLeft = b
	return -4
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, o, i, j, c, p, q, r, s, k, l, t, e, n int32
	var u, v, d int32
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f != 63 {
		goto d
	}
	i = l1 + 1
	j = 0
	m.StepsLeft = a - 1
	c = Fn2311(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		d = j
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+56)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(r)+60)) = c
	if uint32(l2) <= uint32(c) {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s != 35 {
		goto e
	}
	k = c + 1
	m.StepsLeft = a - 1
	l = Fn2311(m, l0, k, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		d = j
		goto b
	}
	e = l
	n = k
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(u)+64)) = n
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v)+68)) = e
	d = e
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return l2
d:
	if f != 35 {
		d = l1
		goto b
	}
	g = l1 + 1
	m.StepsLeft = a - 1
	h = Fn2311(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		e = h
		n = g
		goto f
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, k, l, d, e, r, c, g, h, n, o, p, q, s, i, j int32
	var t, u, f int32
	a = l3
	if uint32(a) <= 127 {
		goto d
	}
	if 194727 < uint32(a) {
		c = 65535
		goto a
	}
	if uint32(a) <= 65517 {
		goto e
	}
	if uint32(a) < 131210 {
		c = 65535
		goto a
	}
	if uint32(a) < 172369 {
		goto f
	}
	if uint32(a) < 194708 {
		c = 65535
		goto a
	}
	if a == 194727 {
		c = 65535
		goto a
	}
	d = 56891344
	e = -389416
b:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(e+(d+a<<1)))))
	c = r
a:
	g = c & 65535
	if g == 65535 {
		f = 255
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		f = 254
		goto c
	}
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h + n
	o = 65535
	p = 157
	q = base.I32_div_u_s(g&o, p)
	s = q - 127
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(s)
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + n
	j = g - q*p
	if uint32(j&o) <= 62 {
		goto g
	}
	u = j + 98
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(u)
h:
	f = 2
c:
	return base.I32_extend8_s(f)
d:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + l
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(a)
	f = l
	goto c
e:
	if uint32(a-167) < 939 {
		goto i
	}
	if uint32(a) < 8211 {
		c = 65535
		goto a
	}
	if uint32(a) < 40882 {
		goto j
	}
	if uint32(a) <= 64011 {
		c = 65535
		goto a
	}
	d = 56806000
	e = -128024
	goto b
i:
	d = 56738768
	e = -334
	goto b
j:
	d = 56740656
	e = -16422
	goto b
f:
	d = 56809024
	e = -262420
	goto b
g:
	t = j | 64
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(t)
	goto h
}
func Fn2664(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, f, k, h, l, n, g, c, o, d, e, p, q, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(j != 7)|base.B2i32(f != 1) == 0 {
		goto d
	}
	if f == 0 {
		goto a
	}
	g = f
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = c + o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(c) {
		i = d
		goto f
	}
	e = d - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p != 47 {
		d = e
		goto e
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i - c
a:
	m.StepsLeft = b
	return
c:
	g = 1
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(k) < 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 25 < uint32((l&223-65)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if n != 58 {
		g = 1
		goto b
	}
	goto a
	goto a
}
func Fn2689(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, k, l, n, e, o, p, f, q, r, g, s, t, u, v int32
	var w, x, h, y, z, i, A, B, C, D, j int32
	_ = C
	d = *(*int32)(unsafe.Add(b, _consts[31]))
	m.StepsLeft = a - 1
	c = Fn2413(m, d, 88)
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
	l = Fn2665(m, l0, c, d)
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
	o = Fn2662(m, l0+e, c+e, d)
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
	q = Fn2662(m, l0+f, c+f, d)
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
	s = Fn2658(m, l0+g, c+g, d)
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
	w = Fn2663(m, l0, c)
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
	y = Fn2662(m, l0+h, c+h, d)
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
	A = Fn2662(m, l0+i, c+i, d)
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
	C = Fn2649(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, d, k, g, l, n, o, p, e, q, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 1 {
		goto c
	}
	m.StepsLeft = c - 1
	d = Fn5037(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if b != 0 {
		goto e
	}
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto g
	}
	h = 262
h:
	i = h
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	m.StepsLeft = c
	return 0
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[33])))
	e = p
	goto a
j:
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	e = n
	goto a
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j != 0 {
		goto j
	}
	i = 1
	goto i
d:
	m.StepsLeft = c
	return 0
e:
	base.MemoryCopy(m, g, f, b)
	goto f
g:
	h = 6
	goto h
}
func Fn2706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, d, k, g, l, n, o, p, e, q, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b|j != 0 {
		goto b
	}
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	m.StepsLeft = c
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 <= uint32(b) {
		goto d
	}
	if b == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[33])))
	e = p
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto f
	}
	h = 262
g:
	i = h
	goto c
d:
	m.StepsLeft = c - 1
	d = Fn5037(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if b != 0 {
		goto i
	}
j:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	e = d
	goto a
h:
	m.StepsLeft = c
	return 0
i:
	base.MemoryCopy(m, g, f, b)
	goto j
e:
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	e = n
	goto a
f:
	h = 6
	goto g
}
func Fn2951(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, g, h, i, r, j, k, l, n, s, c, t, u int32
	var d, v, o, w int32
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto b
	}
	h = l0 + 48
	i = 9
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == i {
		goto c
	}
	j = 1
	k = i
	l = h
	n = 14
d:
	m.StepsLeft = a - 1
	Fn693(m, k, j, 0, n, l)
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
	c = Fn2952(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if o&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn692(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn699(m, 1, 8420735, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w + 1
	goto g
}
func Fn3026(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, o, F, p, f, G, H, q, r, I, s, t, u, v, J int32
	var c, w, x, K, L, g, h, N, y, i, z, d, e, O, A, P int32
	var Q, B, j, C, k, l, D, R, S, T, U, V, W, X int32
	_, _ = K, W
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != n {
		goto g
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto h
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn710(m, f, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if r != 0 {
		c = r
		goto c
	}
	s = f
	t = 9
	u = q
	v = 4
i:
	m.StepsLeft = b - 1
	Fn693(m, t, u, 0, v, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto j
	}
	g = x
k:
	h = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h+(N|g)<<2)))
	if y == -1 {
		goto d
	}
	i = y + h
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if z == c {
		k = i
		goto e
	}
	d = i
	e = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(O != g) != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != P {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn24543(m, e+16, c+16, A)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		k = d
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == -1 {
		goto d
	}
	j = B + h
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if C != c {
		d = j
		e = C
		goto l
	}
	k = j
e:
	l = k
m:
	if l == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(D)+36)))
	if R&1 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[35]))
	if S != 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	o = 1
	m.StepsLeft = b - 1
	Fn692(m, o, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		p = 0
		s = p
		t = n
		u = 0
		v = p
		goto i
	}
b:
	m.StepsLeft = b
	return
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	c = H
	goto c
j:
	m.StepsLeft = b - 1
	K = Fn4540(m, c)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = L
	goto k
d:
	l = 0
	goto m
n:
	m.StepsLeft = b - 1
	T = Fn331(m, D, 16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	W = Fn4614(m, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, H, u, I, d, J, v, w, K, x, e, y, L, N, i int32
	var j, k, l, O, c, n, z, P, Q, o, p, R, A, q, B, f int32
	var g, S, C, T, U, D, r, E, s, F, G int32
	_ = P
	h = 0
	t = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != t {
		goto g
	}
	d = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		e = x
		goto b
	}
	c = 0
i:
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	if n == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto k
	}
	o = z
l:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = *(*int32)(unsafe.Add(a, uint32(p+(R|o)<<2)))
	if A == -1 {
		goto c
	}
	q = A + p
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B == c {
		s = q
		goto d
	}
	f = q
	g = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(S != o) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != T {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn24543(m, g+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		s = f
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == -1 {
		goto c
	}
	r = D + p
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E != c {
		f = r
		g = E
		goto m
	}
	s = r
d:
	F = s
n:
	if F != 0 {
		goto o
	}
	G = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn693(m, i, k, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	u = 1
	m.StepsLeft = b - 1
	Fn692(m, u, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = t
		j = h
		k = h
		l = h
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	y = 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	N = Fn24556(m, e+y)
	a = m.M
	b = m.StepsLeft
	if L == N {
		c = e
		goto i
	}
	i = 9
	j = d
	k = 1
	l = y
	goto a
h:
	v = 1
	m.StepsLeft = b - 1
	w = Fn710(m, d, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if w != 0 {
		e = w
		goto b
	}
	i = 9
	j = d
	k = v
	l = 16
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	P = Fn4540(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = Q
	goto l
c:
	F = 0
	goto n
o:
	G = 3
	goto p
}
func Fn3152(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, f, g, s, t, c, u, v, w, x, h, i, j int32
	var k, l, n, o, y, p, z, A, B int32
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
	h = *(*int32)(unsafe.Add(b, _consts[3]))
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
	Fn693(m, l, o, 0, k, n)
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
	Fn3104(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3151(m, p, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3107(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn692(m, e, e)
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
	t = *(*int32)(unsafe.Add(b, _consts[37]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[38]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn699(m, 1, 8734689, 0)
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
func Fn3281(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, f, p, q, g, r, e, h, i, j, s, k, t int32
	var l, u int32
	n = m.G0
	c = n - 32
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn3248(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		e = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(p) < uint32(l1) {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = 20
	r = *(*int32)(unsafe.Add(a, uint32(q+l1*g-g)))
	e = r + 16
c:
	if e != 0 {
		goto d
	}
	h = 9076941
e:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if e != 0 {
		goto f
	}
	i = 9076941
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if e != 0 {
		goto h
	}
	j = 9076941
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8736514, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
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
d:
	h = 9004447
	goto e
f:
	i = e
	goto g
h:
	j = 9014400
	goto i
j:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3314(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, b, p, q, f, r, d, g, h, s, i, j, t, k, l int32
	var n, u int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		d = e
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(p) < uint32(l1) {
			d = e
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			f = 20
			r = *(*int32)(unsafe.Add(a, uint32(q+l1*f-f)))
			d = r + 16
		}
	}
	g = 9076941
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(h)+4))
		i = 8926920
		j = s + 16
	} else {
		i = g
		j = g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		k = 9004447
	} else {
		k = 9076941
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	if d != 0 {
		l = d
	} else {
		l = 9076941
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	if d != 0 {
		n = 9014400
	} else {
		n = 9076941
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c - 1
	Fn4519(m, 2, 8602873, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, f, k, l, n, d, o, p, q, r, s, g, t, e int32
	var u, c, v int32
	var w int64
	m.StepsLeft = b - 1
	Fn4519(m, 8, 8736675, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	if i != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if j != 0 {
		goto d
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if l == 0 {
		c = l0
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 10 {
		goto f
	}
	e = l0
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	c = e
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 57623504
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		goto h
	}
	g = d + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if t == 0 {
		c = g
		goto b
	}
	e = g
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	r = Fn3328(m, l0, l1, 2, int32(uint32(q)>>31), l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return r
}
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, f, q, r, d, s, g, t, h, u, v int32
	var w, e, x, i, y, j, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto d
	}
	f = c
e:
	m.StepsLeft = b - 1
	Fn3619(m, l0+k, l0+l, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4701(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4701(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 56
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 12 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	} else {
		c = d
		i = g
	}
	if i&255 == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		e = j + 1
		if e < j {
			k = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
			l = 0
			n = 1105199104
			o = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			r = *(*int32)(unsafe.Add(a, uint32(c)+4))
			s = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = e
			n = r
			o = s
		}
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + t
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(f))) = l
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	u = Fn3641(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return u
}
func Fn3648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 12 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	} else {
		c = d
		i = g
	}
	if i&255 == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		e = j - 1
		if j <= e {
			k = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
			l = 2097152
			n = -1042284544
			o = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			r = *(*int32)(unsafe.Add(a, uint32(c)+4))
			s = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = e
			n = r
			o = s
		}
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + t
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(f))) = l
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	u = Fn3647(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return u
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, b, e, d, l, n, f, o, p, g, h int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 10 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p
b:
	h = i + j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	m.StepsLeft = c
	return l1 + 28
a:
	if e == 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	d = Fn5010(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	g = d
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
e:
	m.StepsLeft = c
	return 0
}
func Fn3795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, n, o, d, i, p, e, q, c, j, k, r, s, t int32
	var u, v, l, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if h == 0 {
		goto c
	}
	d = g
	i = h
d:
	if i&255 == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn4724(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	c = e
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, k, j, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
c:
	m.StepsLeft = b - 1
	Fn3325(m, f, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
		d = 57623504
		i = o
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = p
	goto f
}
func Fn3976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, p, q, d, r, g, s, h, t, i, u, v, w int32
	var e, x, j, y, k, l, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 8 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn550(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	l = e
f:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4701(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4525(m, f, 8476534, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		l = d
		goto f
	}
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	goto e
}
func Fn3981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, o, p, q, r, s, e int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch (d<<7 | int32(uint32(d)>>1)) & 255 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4525(m, e, 8651382, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
d:
	m.StepsLeft = b - 1
	Fn3318(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	c = p + 8
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	l = Fn3271(m, j, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = l
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = i
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, h, i, d, j, o, k, p, q, r, s, e, f, t int32
	var l, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = g + n
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = h - 1
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(j) <= uint32(i) {
		goto b
	}
	k = i
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+k*20)+11)))
	if q&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn4033(m, l0, l1, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.StepsLeft = b
	return r
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if l&65280 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return l1 + 28
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if o&64 == 0 {
		goto a
	}
	k = j
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	goto f
}
func Fn4136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, c, k, l, n, o, p, q, r, s, t, u, v int32
	var e, w, x, y, z, A, B, C, f, D, E, F, G, H, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[40])))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d {
	case 0:
		g = c
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	}
	B = *(*int32)(unsafe.Add(a, _consts[41]))
	C = *(*int32)(unsafe.Add(a, _consts[42]))
	f = 2
	D = *(*int32)(unsafe.Add(a, uint32(C+d&255<<(uint(f)%32))))
	m.StepsLeft = b - 1
	E = Fn4403(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(B+E<<(uint(f)%32))))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	e = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+t<<(uint(e)%32))))
	m.StepsLeft = b - 1
	x = Fn4403(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(u+x<<(uint(e)%32))))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return z
f:
	m.StepsLeft = b
	return c | 1
e:
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return s | 1
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if k&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn3714(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = n
	m.StepsLeft = b - 1
	Fn217(m, l, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
}
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, s, d, t, h int32
	var u, i, v, w, x, y, z int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4525(m, e, 8533763, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if k&6 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4701(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r&6 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4701(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x&6 != 0 {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
	goto e
}
func Fn4179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, c, j, k, f, l, n, g, o, p, q, r int32
	var s, t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 10 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = q
	m.StepsLeft = b - 1
	Fn217(m, d, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.StepsLeft = b
	return 1
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = s
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	goto a
d:
	m.StepsLeft = b - 1
	Fn5030(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn4241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, g, G, H, h, c, I, i, d, J, K, L, j, k int32
	var N, e, O, l, P, n, Q, R, S int32
	var T int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch p - 1 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
		h = 0
	}
l:
	c = h
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	if c != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(K)
	T = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	j = d
	k = 262
n:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if O == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	n = P - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4701(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S + 28
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn112(m, E)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if F != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+192))
	h = H
	goto l
j:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c = D
	goto a
i:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+184))
	c = B
	goto a
h:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+120))
	c = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	c = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	c = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	c = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+168))
	c = r
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)+188))
	c = G
	goto a
m:
	j = c
	k = 6
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn4270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, g, c, l, n, h, o, i, p, q, r, s int32
	var t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if c&e != 0 {
		goto c
	}
	h = c
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 1 {
		goto e
	}
	i = 57528468
f:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(h+p<<2)))
	if q != 3 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	t = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if v == 1 {
		goto i
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
c:
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	n = *(*int32)(unsafe.Add(a, uint32(l+c)))
	h = n
	goto d
e:
	i = 57528472
	goto f
g:
	m.StepsLeft = b - 1
	Fn3298(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3334(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, k, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l2 + g
	switch l0 - 1 {
	case 0, 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	if h != 8 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = n + 1
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a - 1
	Fn4519(m, 2, 8497066, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	Fn4525(m, e, 8497024, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn4525(m, d, 8497043, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	if i == 8 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4497(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, f, j, k, l, e, n, o, p, q, r, s, t int32
	var g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[49]))
	d = l0
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(d+4)))
	l = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	e = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, k, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	o = Fn4591(m, 57621512, e, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
b:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if s&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	g = t - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn24569(m, e)
	b = m.M
	a = m.StepsLeft
c:
	d = d + 16
	f = f - 1
	goto d
a:
	m.StepsLeft = a
	return
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	Fn24512(m, i, 9074350, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, e, f, C, r, g, s, c, d, D, h, E, i int32
	var j, k, t, u, v, l, w, n, x, o, y, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto e
	}
	e = q
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f+(C|e)<<2)))
	if r == -1 {
		goto a
	}
	g = r + f
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s == l1 {
		p = g
		goto b
	}
	c = g
	d = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(D != e) != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != E {
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = d + 16
	k = l1 + 16
	t = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u == v {
		goto i
	}
	n = u - v
d:
	if n == 0 {
		p = c
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto a
	}
	o = x + f
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l1 {
		c = o
		d = y
		goto g
	}
	p = o
b:
	m.StepsLeft = b
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	A = Fn4541(m, l1+16, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = B
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	l = 1
	w = t - l
	if w != 0 {
		j = j + l
		k = k + l
		t = w
		goto h
	}
	n = i
	goto d
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, f, h, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 10715036
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8589934584
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l3 != 0 {
		goto b
	}
	e = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if uint32(l1) < 9 {
		d = 8
		goto a
	}
	if 33554433 <= uint32(l1) {
		goto d
	}
	d = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = 151
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	f = 0
	m.StepsLeft = b - 1
	Fn4981(m, f, 8982972, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = f
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn4563(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, f, i, e int32
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10715036
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	if uint32(l0) < 9 {
		e = 8
		goto b
	}
	if 33554433 <= uint32(l0) {
		goto c
	}
	e = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	f = 0
	m.StepsLeft = b - 1
	Fn4981(m, f, 8982972, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn4660(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, d, r, g, h, i, s, f, j, t int32
	var e, u int32
	var v int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn730(m, l, 8389957, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn4661(m, p, q, 0, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g&65280 == 0 {
		e = d
		goto c
	}
	if g&255 == 10 {
		goto d
	}
	f = d
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	e = f
c:
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if s == 0 {
		e = i
		goto c
	}
	f = i
	goto e
}
func Fn4755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, c, f, p, q, g, r, d, h, i, s, t, u int32
	var v, j, w, x, y, k, z int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn4727(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = e
	f = e
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4727(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
	h = g
g:
	i = 16
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	if s == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	t = Fn24549(m, f+i, h+i)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return t
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 0
	f = n
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	h = q
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[26])) = 74433188
	goto i
}
func Fn4764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, v, d, e, f, g, w, o, h, i, j, p, q, r, k, s int32
	var l, t, u, x, y, c, z, A int32
	var B, C float64
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n != v {
		c = 0
		goto a
	}
	d = 1
	switch n - d {
	case 0, 1, 2:
		c = d
		goto a
	case 3, 7, 8:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	default:
	}
	c = 0
a:
	m.StepsLeft = a
	return c
c:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return base.B2i32(z == A)
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == u {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn4646(m, t, u, 2815, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	m.StepsLeft = a
	return base.B2i32(x == 0)
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == f {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+12))
	w = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != w {
		c = 0
		goto a
	}
	o = 16
	h = 0
	if g == h {
		l = h
		goto b
	}
	i = e + o
	j = f + o
	p = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q == r {
		goto i
	}
	l = q - r
b:
	m.StepsLeft = a
	return base.B2i32(l == 0)
d:
	B = *(*float64)(unsafe.Add(b, uint32(l0)))
	C = *(*float64)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return base.F64_eq(B, C)
i:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto h
	}
	l = h
	goto b
g:
	m.StepsLeft = a
	return 0
}
func Fn4824(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, y, e, z, A, B, f, g, h, i, T, U, C, D, j int32
	var V, W, c, k, E, X, F, G, H, l, n, o, p, Y, Z, I int32
	var J, q, aa, ab, d, K, L, ac, N, O, P, r, s, t, u, ad int32
	var ae, Q, R, v, S int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+260))
	e = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if w == e {
		goto d
	}
	c = w
	k = x
e:
	E = *(*int32)(unsafe.Add(a, uint32(k)+264))
	X = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if X == c {
		goto f
	}
	d = c
	K = k
g:
	L = *(*int32)(unsafe.Add(a, uint32(K)+84))
	ac = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ac != d {
		goto h
	}
	N = 16
	O = l0 + N
	P = L + N
	if O == P {
		goto i
	}
	r = O
	s = P
	t = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto k
	}
	u = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[51]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[51]))))
	if Q == R {
		r = r + u
		s = s + u
		t = t - u
		goto j
	}
	v = Q - R
a:
	if v != 0 {
		goto l
	}
	S = 3
m:
	m.StepsLeft = b
	return S
d:
	z = 16
	A = l0 + z
	B = y + z
	if A == B {
		goto n
	}
	f = A
	g = B
	h = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto p
	}
	i = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[51]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[51]))))
	if C == D {
		f = f + i
		g = g + i
		h = h - i
		goto o
	}
	j = C - D
b:
	if j == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = W
	k = V
	goto e
n:
	j = 0
	goto b
p:
	j = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto b
q:
	m.StepsLeft = b
	return 1
f:
	F = 16
	G = l0 + F
	H = E + F
	if G == H {
		goto r
	}
	l = G
	n = H
	o = c
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto t
	}
	p = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[51]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[51]))))
	if I == J {
		l = l + p
		n = n + p
		o = o - p
		goto s
	}
	q = I - J
c:
	if q == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = ab
	K = aa
	goto g
r:
	q = 0
	goto c
t:
	q = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
u:
	m.StepsLeft = b
	return 2
h:
	m.StepsLeft = b
	return 0
i:
	v = 0
	goto a
k:
	v = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto a
l:
	S = 0
	goto m
}
func Fn4834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, i, l, j, n, o, k, p, q, r, s, h int32
	var t int64
	_ = q
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	e = *(*int32)(unsafe.Add(a, _consts[53]))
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
	j = Fn5035(m, l, g)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = i
	f = i
	g = g + 256
	goto f
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	q = Fn4807(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4855(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, c, y, j, k, l, g, n, z, A, B, d, h, o, C int32
	var p, D, E, F, f, q, r, G, s, H, t, e, I, u, J, v int32
	var K, L, N, O, w, P, Q int32
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if i != 64 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn4850(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+260))
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if j == g {
		goto e
	}
	d = j
	h = k
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)+264))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C == d {
		goto g
	}
	f = d
	q = h
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)+84))
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if G != f {
		goto i
	}
	s = 16
	m.StepsLeft = b - 1
	H = Fn4751(m, c+s, f, r+s, f)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto j
	}
	t = 3
k:
	e = t
b:
	if e == 3 {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if I == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	v = J - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4701(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = e << 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(O)
	if N&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8474093, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8591375, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 71 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8591474, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
e:
	n = 16
	m.StepsLeft = b - 1
	z = Fn4751(m, c+n, g, l+n, g)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		B = *(*int32)(unsafe.Add(a, uint32(c)+12))
		d = B
		h = A
		goto f
	}
	e = 1
	goto b
g:
	p = 16
	m.StepsLeft = b - 1
	D = Fn4751(m, c+p, d, o+p, d)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, _consts[1]))
		F = *(*int32)(unsafe.Add(a, uint32(c)+12))
		f = F
		q = E
		goto h
	}
	e = 2
	goto b
i:
	e = 0
	goto b
j:
	t = 0
	goto k
m:
	w = 6
	goto n
}
func Fn4993(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, l, f, g, A, B, n, o, p, q, d, h, C int32
	var e, D, E, F, G, r, i, H, s, t, I, J, K, j, u, L int32
	var N, v, w, O, P, Q, x, R int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	if z != 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	j = J
	u = K
h:
	if j != 0 {
		v = j
		w = u
		goto i
	}
g:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+44))
	v = N
	w = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn24512(m, P, 9057874, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[54]))
	if x != 0 {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn24349(m, 137)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto k
	}
	l = 57623824
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto n
	}
o:
	l = f + 32
	goto l
d:
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	if p == -1 {
		goto p
	}
	s = p
q:
	t = s
r:
	j = o
	u = t
	goto h
k:
	n = k
s:
	o = n
	goto d
t:
	B = *(*int32)(unsafe.Add(a, uint32(g)+104))
	n = B
	goto s
m:
	o = 0
	goto d
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 1 {
		goto t
	}
	goto o
p:
	q = 57623824
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto v
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto w
	}
x:
	q = d + 32
	goto u
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F != 149 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	if r != 0 {
		i = r
		goto e
	}
a:
	i = e
e:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	s = H
	goto q
v:
	t = 0
	goto r
w:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto y
	}
	goto x
z:
	D = *(*int32)(unsafe.Add(a, uint32(h)+68))
	i = D
	goto e
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5094(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var i, j, b, c, k, l, g, t, n, o, u, p, v, d, h, q int32
	var r, s, e int32
	i = 0
	if l0 == i {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if j == 0 {
		goto d
	}
	b = l0
	c = j
	k = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = b + 1
	if 0 <= base.I32_extend8_s(c) {
		d = l
		goto b
	}
	g = -1
	t = int32(*(*int8)(unsafe.Add(f, uint32(l))))
	if -65 < t {
		e = g
		goto a
	}
	n = b + 2
	o = 224
	if c&o != o {
		d = n
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(f, uint32(n))))
	if -65 < u {
		e = g
		goto a
	}
	p = 240
	if c&p == p {
		goto f
	}
	d = b + 3
b:
	h = k + 1
	q = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if q != 0 {
		b = d
		c = q
		k = h
		goto e
	}
	r = 0
	if r < h {
		goto g
	}
	s = r
h:
	e = s
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return 0
f:
	if c&248 != 240 {
		e = g
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(f, uint32(b)+3)))
	if -65 < v {
		e = g
		goto a
	}
	d = b + 4
	goto b
g:
	s = h
	goto h
}
func Fn5318(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, f, l, n, o, p, q, g, h, r, s int32
	var d int64
	_ = p
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b
	return h
b:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	e = Fn5175(m, 4000)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if l0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	h = c
	goto d
e:
	m.StepsLeft = b - 1
	f = Fn5175(m, 4000)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn5296(m, c, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn5178(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, d, g, p, q, h, e, r, i, s, t, j, u, v, k int32
	var l, n, w, x, y, c int32
	f = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 < f {
		c = f
		goto a
	}
	g = -1
	if l0 == 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 0 {
		c = g
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	x = Fn5188(m, w, l2, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = l1
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 2
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		goto e
	}
	i = h
f:
	m.StepsLeft = a - 1
	s = Fn5188(m, i, l2, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	j = -1
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	m.StepsLeft = a - 1
	u = Fn5295(m, l0, d+12, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = j
		goto a
	}
	k = 2147483647
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(k) <= uint32(l) {
		goto g
	}
	n = l
h:
	c = n
	goto a
e:
	m.StepsLeft = a - 1
	e = Fn5175(m, 50)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	if e == 0 {
		goto c
	}
	i = e
	goto f
b:
	m.StepsLeft = a
	return 0
g:
	n = k
	goto h
}
func Fn5352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, c, k, l, h, n, o, p, i, q, r, s, g, t int32
	var u, v, w, x, e int32
	_ = w
	j = m.G0
	d = j - 16
	m.G0 = d
	f = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn5292(m, l1, 1, d+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	w = Fn5296(m, c, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn5348(m, c, h, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn5175(m, 4000)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
		v = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5297(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	g = 0
	m.StepsLeft = b - 1
	Fn5536(m, g, g, g, 7, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, aJ, c, n, L, h, f, N, O, P, Q, R, S, T, o int32
	var U, p, V, W, q, X, Y, Z, aa, r, s, t, u, ab, ac, v int32
	var ad, ae, af, d, w, ag, aK, ah, aL, aM, aN, aO, aP, ai, x, y int32
	var aj, aQ, i, ak, j, g, al, am, an, ao, ap, aq, ar, z, as, A int32
	var at, au, B, av, aw, ax, ay, C, D, E, F, az, aA, G, aB, aC int32
	var aD, e, H, aE, aR, aF, aS, aT, aU, aV, aW, aG, I, J, aH, aX int32
	var k, K, aY, aZ int32
	_ = aY
	aI = m.G0
	l = aI - 16
	m.G0 = l
	if l0 == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aJ != 3 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if L == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if h != 0 {
		goto l
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if ak == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if j == 0 {
		goto g
	}
	g = 0
	if base.B2i32(j == g)|base.B2i32(c == g) != 0 {
		k = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if al == 0 {
		k = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	an = base.I32_rotl(am, int32(15))
	ao = am ^ 15104
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 0 {
		goto n
	}
	B = ao
	av = an
o:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = B * 81
	ay = 7
	C = 5
	D = base.I32_rotl(ax+base.I32_rotl(av+B*9, ay)*C, ay) * C
	E = D ^ ax + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	az = F ^ E + base.I32_rotl(F, C)
	aA = az ^ F + base.I32_rotl(az, int32(24))
	G = al - 1
	aB = aA & G
	aC = aw + aB*20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		k = g
		goto b
	}
	e = aC
	H = 0
	aE = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE != aA|-2147483648 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(aR == 0)|base.B2i32(aF != c) != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aT == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	aU = Fn24549(m, aF, c)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aW == 0 {
		goto i
	}
d:
	aG = H + (aB + 1)
	if aG&G != 0 {
		goto q
	}
	I = aw
r:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		k = g
		goto b
	}
	aH = H + 1
	if uint32(aH) <= uint32((aG-J)&G) {
		e = I
		H = aH
		aE = J
		goto p
	}
	k = g
b:
	if k != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	K = 0
	m.StepsLeft = b - 1
	aY = Fn5382(m, l1, n, 537, 2, c, K, K, K, 9056709, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
l:
	f = 0
	if base.B2i32(h == f)|base.B2i32(c == f) != 0 {
		i = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 0 {
		i = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R != 0 {
		goto t
	}
	q = Q
	X = P
u:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = q * 81
	aa = 7
	r = 5
	s = base.I32_rotl(Z+base.I32_rotl(X+q*9, aa)*r, aa) * r
	t = s ^ Z + base.I32_rotl(s, int32(14))
	u = t ^ s + base.I32_rotl(t, int32(26))
	ab = u ^ t + base.I32_rotl(u, r)
	ac = ab ^ u + base.I32_rotl(ab, int32(24))
	v = N - 1
	ad = ac & v
	ae = Y + ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		i = f
		goto c
	}
	d = ae
	w = 0
	ag = af
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != ac|-2147483648 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aK == 0)|base.B2i32(ah != c) != 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aM == 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aN = Fn24549(m, ah, c)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aP == 0 {
		goto k
	}
e:
	ai = w + (ad + 1)
	if ai&v != 0 {
		goto w
	}
	x = Y
x:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		i = f
		goto c
	}
	aj = w + 1
	if uint32(aj) <= uint32((ai-y)&v) {
		d = x
		w = aj
		ag = y
		goto v
	}
	i = f
c:
	if i != 0 {
		goto a
	}
	goto m
t:
	S = R
	T = Q
	o = c + 1
	U = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = (T + S&255) * 9
	V = base.I32_rotl(p+U, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W != 0 {
		S = W
		T = p
		o = o + 1
		U = V
		goto y
	}
	q = p
	X = V
	goto u
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = aQ
	goto c
k:
	goto z
w:
	x = d + 20
	goto x
n:
	aq = ap
	ar = ao
	z = c + 1
	as = an
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = (ar + aq&255) * 9
	at = base.I32_rotl(A+as, int32(7)) * 5
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if au != 0 {
		aq = au
		ar = A
		z = z + 1
		as = at
		goto A
	}
	B = A
	av = at
	goto o
B:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = aX
	goto b
i:
	goto B
q:
	I = e + 20
	goto r
s:
	m.StepsLeft = b
	return
}
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, f, j, k, l, n, o, p, g int32
	var d int64
	h = *(*int32)(unsafe.Add(a, _consts[55]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10782344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 == e {
		goto b
	}
	m.StepsLeft = c - 1
	f = Fn5077(m, l1, l2)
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
	Fn5447(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
b:
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[58]))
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
func Fn5473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, l, f, g, n, o, p, h, i, q, r, j int32
	var d int64
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = c - 1
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	j = e
d:
	m.StepsLeft = c
	return j
a:
	m.StepsLeft = c
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	if l1 == f {
		goto b
	}
	m.StepsLeft = c - 1
	g = Fn5077(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g != 0 {
		goto b
	}
	h = e
	i = 57121316
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = h
	goto d
b:
	o = *(*int32)(unsafe.Add(a, _consts[57]))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	if p == 0 {
		goto g
	}
	h = b
	i = 57625544
	goto e
f:
	m.StepsLeft = c
	return b
g:
	m.StepsLeft = c
	return b
}
func Fn5705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, l, i, d, n, o, e, p, q, j, f, g, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h < c {
		goto b
	}
	if c <= 0 {
		goto c
	}
	if 178956970 < uint32(c) {
		goto a
	}
	i = 1
	d = int32(uint32(c+i)>>(uint(i)%32)) + c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, d*12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = e
	f = q
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 1
	g = j + f*12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	m.StepsLeft = b
	return 0
a:
	k = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	m.StepsLeft = b
	return k
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = l
	f = h
	goto f
c:
	d = 10
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn5722(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, c, g, p, h, q, d, i, r, s, t, j int32
	var u, v, k, w, x, y, z, A, B int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	l = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5454(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if h != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn5454(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if 0 < q {
		goto l
	}
	k = h
m:
	w = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto k
l:
	d = 0
	i = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+36))
	s = *(*int32)(unsafe.Add(b, uint32(r+d)))
	m.StepsLeft = a - 1
	Fn5723(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i + 1
	u = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if j < u {
		d = d + 4
		i = j
		goto n
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+36))
	k = v
	goto m
}
func Fn5775(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, p, c, i, q, j, k, r, s, l, t, u, n int32
	var v, e, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 < f {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	if l1 <= 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	g = f
	d = l1*24 + 20
	h = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = p + d
	i = c - 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q&1 != 0 {
		goto f
	}
	e = g
g:
	o = h + 1
	if o < e {
		g = e
		d = d + 24
		h = o
		goto e
	}
	goto b
f:
	j = c - 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto j
	}
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = v
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto i
	}
l:
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto l
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
}
func Fn5833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, e, h, p, q, i, r, f, s, j, k, l, t, n, u int32
	var g, v, c int32
	d = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	if l0 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn5490(m, h, l1, e+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if j == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if k == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn5078(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if n != 0 {
		goto e
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5536(m, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	c = 0
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i != 0 {
		goto f
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5536(m, f, f, f, 1, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = a - 1
	Fn6065(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn6065(m, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5865(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, l, f, n, o, p, g, q, r, s int32
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 140)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	k = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = e
	m.StepsLeft = a - 1
	g = Fn5551(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = g
	m.StepsLeft = a - 1
	r = Fn5558(m, g, l0, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = r
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	m.StepsLeft = a - 1
	Fn5536(m, d, d, d, 16, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn5536(m, f, f, f, 16, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 0
	o = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5868(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, l, n, o, p, d, g, q, r, s, t, h, u, i, e int32
	var j, v, w, k, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k != 0 {
		goto k
	}
b:
	y = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
l:
	l = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto m
	}
a:
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
n:
	q = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto o
g:
	m.StepsLeft = a - 1
	Fn5154(m, h, 2987)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
i:
	e = i
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	v = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto p
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn5553(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var p, d, q, e, r, f, g, a, h, i, s, j, t, u, v, k int32
	var w, l, x, n, y, z, A, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = *(*int32)(unsafe.Add(c, uint32(l1)))
	if e == 1 {
		goto c
	}
	switch e - 1 {
	case 0, 3:
		g = 8579101
		goto d
	case 1:
		goto e
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 17:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	case 23:
		goto r
	case 24:
		goto s
	case 25:
		goto t
	default:
	}
	switch e - 2000 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
f:
	g = 8442442
d:
	a = g
a:
	h = a
w:
	m.StepsLeft = b - 1
	i = Fn5092(m, q, h)
	c = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = i
	m.StepsLeft = b - 1
	j = Fn5092(m, i, 9014217)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = j
	m.StepsLeft = b - 1
	u = Fn5926(m, d+12, l1)
	c = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5092(m, j, u)
	c = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = k
	m.StepsLeft = b - 1
	l = Fn5092(m, k, 9014218)
	c = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if n != 0 {
		goto x
	}
	o = l
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
c:
	r = *(*int32)(unsafe.Add(c, uint32(l1)+88))
	if r == 45 {
		goto z
	}
	f = 8579101
A:
	h = f
	goto w
z:
	f = 8578815
	goto A
v:
	a = 8580087
	goto a
u:
	a = 8736935
	goto a
e:
	a = 8982014
	goto a
r:
	a = 8438452
	goto a
q:
	a = 8438428
	goto a
p:
	a = 8438479
	goto a
s:
	a = 8709489
	goto a
j:
	a = 8987635
	goto a
i:
	a = 8989233
	goto a
h:
	a = 8989210
	goto a
o:
	a = 8587512
	goto a
m:
	a = 8578706
	goto a
n:
	a = 8578683
	goto a
l:
	a = 8587533
	goto a
t:
	a = 8680533
	goto a
k:
	a = 8587492
	goto a
g:
	a = 8578815
	goto a
b:
	m.StepsLeft = b
	return 0
x:
	y = *(*int32)(unsafe.Add(c, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, n)
	c = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(c, uint32(l0)))
	o = A
	goto y
}
func Fn6032(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, f, c, d, g, n, o, p, q, r, s, t, h, u int32
	var v, w, x, y, i, j, z, A int32
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	if e != 0 {
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	Fn5154(m, z, 3024)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = b - 1
	Fn5858(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	c = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if c != 0 {
		goto d
	}
	i = f
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	*(*int32)(unsafe.Add(a, _consts[60])) = j
	goto c
a:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	i = y
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto h
	}
	h = d
i:
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn5858(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = t
	goto i
}
func Fn6049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, G, H, d, x, i, y, j, k, l, e, z, n, o, I int32
	var p, A, q, B, C, D, r, E, s, t, u, f, F, v, w, g int32
	h = m.G0
	c = h + -64
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	G = Fn24523(m, h+-48, 43, 8971459, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = d + 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	y = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if base.B2i32(i == 0)|base.B2i32(i != y) != 0 {
		n = i
		o = y
		goto b
	}
	j = d + 2
	k = 8972241
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if e == 0 {
		n = e
		o = l
		goto b
	}
	z = 1
	if e == l {
		j = j + z
		k = k + z
		goto f
	}
	n = e
	o = l
b:
	if n-o != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+17))
	if I != 3157552 {
		goto c
	}
	g = 0
a:
	m.G0 = c - -64
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
c:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if p != A {
		goto g
	}
	if p == 45 {
		goto h
	}
	q = 1
i:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	C = G - 3
	if B != C {
		goto j
	}
	D = h + -48 | 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(r == 0)|base.B2i32(r != E) != 0 {
		v = r
		w = E
		goto d
	}
	s = d + 2
	t = D + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if f == 0 {
		v = f
		w = u
		goto d
	}
	F = 1
	if f == u {
		s = s + F
		t = t + F
		goto k
	}
	v = f
	w = u
d:
	g = (v - w) * q
	goto a
g:
	g = A - p
	goto a
h:
	q = -1
	goto i
j:
	g = (B - C) * q
	goto a
}
func Fn6051(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var h, c, b, p, i, j, q, g, k, d, r, l, n, o, e, s int32
	var t int32
	h = 0
	if l0 == h {
		goto b
	}
	c = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = l0 + c
	p = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	i = p - 9
	if int32(1)<<(uint(i)%32)&8388627 != 0 {
		goto d
	}
	j = 0
e:
	if j != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn24556(m, b)
	f = m.M
	a = m.StepsLeft
	g = q + b
	k = g - 1
	if uint32(k) <= uint32(b) {
		e = g
		goto a
	}
	d = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	l = r - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto h
	}
	e = d + 1
a:
	if c|base.B2i32(e != g) == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	s = Fn5077(m, b, e-l0-c)
	f = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	m.StepsLeft = a
	return s
b:
	m.StepsLeft = a
	return 0
d:
	j = base.B2i32(uint32(i) <= 23)
	goto e
f:
	c = c + 1
	goto c
h:
	o = d - 1
	if uint32(b) < uint32(o) {
		d = o
		goto g
	}
	e = b + 1
	goto a
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
}
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var u, e, f, v, d, w, o, h, i, j, x, y, p, z, q, k int32
	var r, s, t, a, g, A, B, C, l, D, E, n int32
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	f = Fn6087(m, l2, l0, l1)
	c = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
	d = l0
i:
	if l2 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+361)))
	if w&8 == 0 {
		goto c
	}
	o = 8975429
	if base.B2i32(d == o)|0 != 0 {
		goto d
	}
	if d == 0 {
		goto j
	}
	h = d
	i = o
	j = 6
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(c, uint32(x)+uint32(_consts[63]))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[63]))))
	q = y - z
	if q != 0 {
		r = q
		goto l
	}
	if j == 0 {
		goto d
	}
	k = 1
	if p != 0 {
		h = h + k
		i = i + k
		j = j - k
		goto k
	}
d:
	r = 0
l:
	s = r
m:
	if s != 0 {
		goto c
	}
	switch int32(1542) {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		t = 8669706
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 35, 36:
		goto F
	case 37:
		goto G
	case 38:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 45:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 58:
		goto U
	case 59:
		goto V
	case 60:
		goto W
	case 61:
		goto X
	case 63:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	case 73:
		goto ae
	case 74:
		goto af
	case 77:
		goto ag
	case 78:
		goto ah
	case 79:
		goto ai
	case 80:
		goto aj
	case 81:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	case 84:
		goto an
	case 85:
		goto ao
	case 87:
		goto ap
	case 88:
		goto aq
	case 91:
		goto ar
	case 94:
		goto as
	case 95:
		goto at
	case 109:
		goto au
	case 113:
		goto av
	case 114:
		goto e
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch int32(43) {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 14:
		goto aN
	case 15:
		goto e
	case 16:
		goto aO
	case 17:
		goto aP
	case 18:
		goto aQ
	case 19:
		goto aR
	case 20:
		goto aS
	case 21:
		goto aT
	case 22:
		goto aU
	case 23:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 26:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	case 31:
		goto a3
	case 32:
		goto a4
	case 33:
		goto a5
	case 34:
		goto a6
	case 35:
		goto a7
	case 36:
		goto a8
	case 37:
		goto a9
	case 38:
		goto ba
	case 39:
		goto bb
	case 40:
		goto bc
	case 41:
		goto bd
	case 42:
		goto be
	case 43:
		goto bf
	case 44:
		goto bg
	case 45:
		goto bh
	case 46:
		goto bi
	case 47:
		goto bj
	case 48:
		goto bk
	case 49:
		goto bl
	case 50:
		goto bm
	case 51:
		goto bn
	case 52:
		goto bo
	case 53:
		goto bp
	case 54:
		goto bq
	case 55:
		goto br
	case 56:
		goto bs
	case 57:
		goto bt
	default:
	}
o:
	t = 8718094
r:
	a = t
a:
	*(*int32)(unsafe.Add(c, uint32(e)+4)) = a
	*(*int32)(unsafe.Add(c, uint32(e))) = d
	g = 0
	m.StepsLeft = b - 1
	Fn6067(m, l2, 8, 1543, 2, d, g, g, g, 9048173, e)
	c = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = g
bu:
	if f == 0 {
		n = l
		goto f
	}
	D = *(*int32)(unsafe.Add(c, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, f)
	c = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = l
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
g:
	n = 0
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	d = f
	goto i
c:
	m.StepsLeft = b - 1
	B = Fn6091(m, l2, d)
	c = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = B
	goto bu
j:
	s = -1
	goto m
bt:
	a = 8619426
	goto a
bs:
	a = 8400753
	goto a
br:
	a = 8680413
	goto a
bq:
	a = 8680442
	goto a
bp:
	a = 8627982
	goto a
bo:
	a = 8770424
	goto a
bn:
	a = 8765209
	goto a
bm:
	a = 8457584
	goto a
bl:
	a = 8537328
	goto a
bk:
	a = 8620855
	goto a
bj:
	a = 8423480
	goto a
bi:
	a = 8537406
	goto a
bh:
	a = 8537133
	goto a
bg:
	a = 8535892
	goto a
bf:
	a = 8391907
	goto a
be:
	a = 8629105
	goto a
bd:
	a = 8423855
	goto a
bc:
	a = 8478919
	goto a
bb:
	a = 8629738
	goto a
ba:
	a = 8614694
	goto a
a9:
	a = 8714969
	goto a
a8:
	a = 8695901
	goto a
a7:
	a = 8757979
	goto a
a6:
	a = 8478044
	goto a
a5:
	a = 8586634
	goto a
a4:
	a = 8761235
	goto a
a3:
	a = 8390645
	goto a
a2:
	a = 8394728
	goto a
a1:
	a = 8762665
	goto a
a0:
	a = 8738473
	goto a
aZ:
	a = 8739915
	goto a
aY:
	a = 8711671
	goto a
aX:
	a = 8535544
	goto a
aW:
	a = 8394459
	goto a
aV:
	a = 8738497
	goto a
aU:
	a = 8614621
	goto a
aT:
	a = 8646253
	goto a
aS:
	a = 8637235
	goto a
aR:
	a = 8496209
	goto a
aQ:
	a = 8506970
	goto a
aP:
	a = 8394854
	goto a
aO:
	a = 8535181
	goto a
aN:
	a = 8622087
	goto a
aM:
	a = 8477992
	goto a
aL:
	a = 8715412
	goto a
aK:
	a = 8478165
	goto a
aJ:
	a = 8470286
	goto a
aI:
	a = 8536595
	goto a
aH:
	a = 8786819
	goto a
aG:
	a = 8503309
	goto a
aF:
	a = 8781849
	goto a
aE:
	a = 8393506
	goto a
aD:
	a = 8718285
	goto a
aC:
	a = 8529844
	goto a
aB:
	a = 8711292
	goto a
aA:
	a = 8783354
	goto a
az:
	a = 8538449
	goto a
u:
	a = 8545538
	goto a
C:
	a = 8655864
	goto a
ax:
	a = 8391938
	goto a
aw:
	a = 8510430
	goto a
e:
	a = 8443174
	goto a
av:
	a = 8787084
	goto a
aj:
	a = 8655525
	goto a
au:
	a = 8646352
	goto a
at:
	a = 8594000
	goto a
ao:
	a = 8628701
	goto a
an:
	a = 8787906
	goto a
q:
	a = 8443443
	goto a
p:
	a = 8390665
	goto a
ag:
	a = 9011081
	goto a
ah:
	a = 8703555
	goto a
D:
	a = 9025758
	goto a
E:
	a = 9014090
	goto a
af:
	a = 9013067
	goto a
ae:
	a = 8744515
	goto a
W:
	a = 8765387
	goto a
z:
	a = 9013084
	goto a
ak:
	a = 8696701
	goto a
T:
	a = 8764925
	goto a
S:
	a = 8773248
	goto a
U:
	a = 8772113
	goto a
as:
	a = 8764557
	goto a
V:
	a = 8455822
	goto a
ay:
	a = 8455962
	goto a
al:
	a = 8764850
	goto a
ad:
	a = 9013054
	goto a
y:
	a = 8455901
	goto a
R:
	a = 8765004
	goto a
Q:
	a = 8765042
	goto a
aa:
	a = 8764887
	goto a
P:
	a = 8764964
	goto a
O:
	a = 8587094
	goto a
Z:
	a = 8587054
	goto a
N:
	a = 8587012
	goto a
ar:
	a = 8755959
	goto a
am:
	a = 8773132
	goto a
M:
	a = 8587555
	goto a
L:
	a = 8687237
	goto a
Y:
	a = 8704110
	goto a
K:
	a = 8702798
	goto a
ai:
	a = 8987370
	goto a
ac:
	a = 8648083
	goto a
ab:
	a = 8648234
	goto a
X:
	a = 8440136
	goto a
J:
	a = 8765107
	goto a
I:
	a = 8765077
	goto a
G:
	a = 8500208
	goto a
H:
	a = 8765183
	goto a
ap:
	a = 8455859
	goto a
F:
	a = 8765154
	goto a
aq:
	a = 8561136
	goto a
B:
	a = 9013109
	goto a
A:
	a = 8703213
	goto a
x:
	a = 8644490
	goto a
w:
	a = 8644460
	goto a
v:
	a = 8443388
	goto a
n:
	a = 8536931
	goto a
t:
	a = 8670667
	goto a
s:
	a = 8669741
	goto a
}
func Fn6199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, k, l, n, d, o, f, p, q, r int32
	var g int64
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4685(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn729(m, 57626028)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4685(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, _consts[67])) = g
	*(*int64)(unsafe.Add(a, _consts[64])) = g
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn4424(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4424(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6330(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, k, l, f, n, o, p, q, g, r, s, t, u int32
	var h, i int32
	m.StepsLeft = a - 1
	c = Fn11760(m, 80, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	e = c + 72
	m.StepsLeft = a - 1
	k = Fn6290(m, 12, c, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
h:
	i = h
	goto f
c:
	h = c
	goto h
d:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 1
	goto c
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if u != 0 {
		goto c
	}
	goto d
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8412309)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 32, 786693, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6293(m, 12, c, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6397(m *base.Module, l0 int64, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, y, f, g, h, i, c, j, z, A, B, d, C, D, e int32
	var p, k, E, q, r, F, s, G, H, I, J, l, t, u, v, w int32
	var K, x, L, N, O, P, Q int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == n {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	f = y
f:
	if f <= 0 {
		goto b
	}
	g = f + 1
	h = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = g - 2
	j = 0
	if base.B2i32(i == j)|base.B2i32(c < j) != 0 {
		d = j
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z <= c {
		d = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	d = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C == D {
		goto h
	}
	l = h
i:
	t = 1
	u = g - t
	if uint32(t) < uint32(u) {
		g = u
		h = l
		goto g
	}
	if l <= 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+52))
	x = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L - x
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn6256(m, N, 3084)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn6252(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	f = -1
	goto f
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 0
	if base.B2i32(e == p)|base.B2i32(c < p) != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k <= c {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = E + c<<2
	if k-1 != c {
		goto l
	}
	s = c
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, d, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = h + 1
	goto i
l:
	r = (k + (c ^ -1)) << 2
	if r != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	s = F - 1
	goto m
n:
	base.MemoryCopy(m, q, q+4, r)
	goto o
a:
	m.StepsLeft = b
	return
j:
	x = 0
	goto k
}
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn6267(m, p)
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
	Fn6378(m, x, 3092, c)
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
	Fn6280(m, c, 3093)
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
func Fn6488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, d, B, C, D, E, F, G, H, q, I, J, K, r, L int32
	var N, O, P, Q, R, s, c, t, S, u, h, T, e, i, f, j int32
	var v, k, w, U, V, l, n, x, o, W, X, p, Y, Z, y, z int32
	g = 0
	m.StepsLeft = b - 1
	Fn6449(m, l4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6451(m, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	if l1 == l2 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn6469(m, d, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = g
		goto b
	}
h:
	if l0 == l3 {
		goto i
	}
	m.StepsLeft = b - 1
	J = Fn6477(m, 0, l0, d, l3, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == 0 {
		c = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if N != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn6478(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
k:
	if s != 0 {
		c = r
		goto b
	}
c:
	c = 0
b:
	if l4 != 0 {
		goto l
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	C = Fn6461(m, d, l1, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	c = g
	goto b
i:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8742774)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11757(m, 3, 524550, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	O = Fn6481(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = O
	goto k
l:
	t = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if t != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	T = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	e = *(*int32)(unsafe.Add(a, uint32(T+u<<2)))
	if uint32(h) <= uint32(e) {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	f = h - e
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = i - f
	j = 1
	v = (i - j) & 15
	if f&j == 0 {
		l = f
		n = v
		goto f
	}
	k = 1
	w = f - k
	if i&15 != k {
		l = w
		n = v - k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = V
	l = w
	n = 15
f:
	if h == e+j {
		goto e
	}
	x = l
	o = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto o
	}
	p = o - 1
p:
	if p != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
	y = 15
r:
	z = x - 2
	if z != 0 {
		x = z
		o = y
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = e
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = t - 1
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = X
	p = 15
	goto p
q:
	y = p - 1
	goto r
}
func Fn6492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var g, e, h, t, u, i, v, f, j, w, x, k int64
	var a, l, n, d, o, p, q, r, s int32
	g = 0
	if l1 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if a <= 0 {
		goto b
	}
	e = base.I64_extend_i32_u(l1)
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a != 1 {
		goto c
	}
	s = a
	j = g
d:
	w = int64(*(*uint32)(unsafe.Add(c, uint32(l+s<<2-4))))
	x = base.I64_rem_u_s(w|j<<32, e)
	k = x
e:
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
a:
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return 0
c:
	n = a & 2147483646
	d = a<<2 + l - 8
	o = a
	h = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int64(*(*uint32)(unsafe.Add(c, uint32(d))))
	u = int64(*(*uint32)(unsafe.Add(c, uint32(d+4))))
	i = 32
	v = base.I64_rem_u_s(u|h<<(uint(i)%64), e)
	f = base.I64_rem_u_s(t|v<<(uint(i)%64), e)
	p = 2
	q = o - p
	r = n - p
	if r != 0 {
		n = r
		d = d - 8
		o = q
		h = f
		goto f
	}
	if a&1 == 0 {
		k = f
		goto e
	}
	s = q
	j = f
	goto d
}
func Fn6672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn6666(m, l1, l0, i)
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
	k = Fn6604(m, 57157460)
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
	Fn6659(m, d+12, l, l)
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
	Fn6434(m, f)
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
	g = Fn6604(m, 57157460)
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
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, c, o, p, h, d, q, g, e, r, s, i, t, j int32
	var k, u int32
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l != 16 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n == 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6673(m, 57158012, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if l1 != 0 {
		goto d
	}
e:
	if l2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if l3 < d {
		goto f
	}
	g = d
g:
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, l2, q, g)
c:
	if d != -1 {
		j = d
		k = c
		goto h
	}
	e = c
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8648774)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 109, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = -1
	k = e
h:
	m.StepsLeft = a - 1
	Fn6656(m, k, 57158012)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	goto e
f:
	g = l3
	goto g
}
func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, P, c, g, A, k, Q, l, B, n, o, R, C, S, D, e int32
	var E, F, G, T, U, p, H, q, r, s, h, I, t, u, i, J int32
	var v, V, w, K, x, y, W, L, X, N, f, z, Y, O, Z, aa int32
	var d int32
	j = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	if l2 == j {
		d = j
		goto a
	}
	if l0 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if F == 0 {
		d = j
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	G = Fn6255(m, F, c+4)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if G != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	H = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	if base.B2i32(p == 0)|base.B2i32(p != H) != 0 {
		t = p
		u = H
		goto f
	}
	q = l1 + 1
	r = 8827965
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if h == 0 {
		t = h
		u = s
		goto f
	}
	I = 1
	if h == s {
		q = q + I
		r = r + I
		goto j
	}
	t = h
	u = s
f:
	if t-u != 0 {
		goto d
	}
	i = 0
	m.StepsLeft = a - 1
	Fn24381(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn24548(m, l2, 61)
	b = m.M
	a = m.StepsLeft
	if l2 == J {
		goto k
	}
	v = J - l2
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l2+v))))
	if V != 0 {
		f = i
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[7]))
	if w == 0 {
		f = i
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(w)))
	if K == 0 {
		f = i
		goto b
	}
	x = K
	y = w + 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn24558(m, l2, x, v)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto m
	}
g:
	N = *(*int32)(unsafe.Add(b, uint32(y)))
	if N != 0 {
		x = N
		y = y + 4
		goto l
	}
	f = i
b:
	z = f
n:
	if z != 0 {
		d = z
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8449433
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	O = Fn6255(m, Y, c+4)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if O == 0 {
		d = 0
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(O)+8))
	d = aa
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
h:
	g = 0
	m.StepsLeft = a - 1
	Fn24381(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn24548(m, l2, 61)
	b = m.M
	a = m.StepsLeft
	if l2 == A {
		goto o
	}
	k = A - l2
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l2+k))))
	if Q != 0 {
		e = g
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[7]))
	if l == 0 {
		e = g
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l)))
	if B == 0 {
		e = g
		goto c
	}
	n = B
	o = l + 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn24558(m, l2, n, k)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	if D != 0 {
		n = D
		o = o + 4
		goto p
	}
	e = g
c:
	E = e
s:
	d = E
	goto a
o:
	E = 0
	goto s
t:
	e = C + 1
	goto c
q:
	C = n + k
	S = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if S == 61 {
		goto t
	}
	goto r
e:
	m.StepsLeft = a
	return 0
i:
	U = *(*int32)(unsafe.Add(b, uint32(G)+8))
	d = U
	goto a
k:
	z = 0
	goto n
u:
	f = L + 1
	goto b
m:
	L = x + v
	X = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if X == 61 {
		goto u
	}
	goto g
	goto g
}
func Fn6792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, j, e, f, k, l, n, o, p, q, r, s, t int32
	var u, g, v int32
	m.StepsLeft = a - 1
	d = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11759(m, 12, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn24556(m, l1)
	b = m.M
	a = m.StepsLeft
	e = j + 1
	m.StepsLeft = a - 1
	f = Fn11759(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	n = Fn6253(m, l, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)+56))
	if 0 < q {
		goto b
	}
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	Fn11763(m, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn6265(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn11763(m, t, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = c
	goto d
c:
	m.StepsLeft = a - 1
	Fn6265(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, f, l1, e)
	goto f
}
func Fn6818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, f, n, o, p, g, q, r, c, d, h, i, j, s, t int32
	var e int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	r = m.G0
	c = r - 16
	m.G0 = c
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) == d {
		goto f
	}
b:
	e = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8581739)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 105, f, f)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8581739)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 14, 107, g, g)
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
	j = Fn6255(m, i, c+4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		e = h
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	e = t
	goto c
f:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn7031(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, e, k, f, d, l, n, o, p, g, q, r, s, t int32
	var u, h, v, w int32
	if l0 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11760(m, 8, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8416625)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 524294, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+108))
	f = k
g:
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8416625)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 524294, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	f = 0
	goto g
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = n + 1
	goto b
	goto b
}
func Fn7064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, F, G, H, g, I, h, J, c, u, K, v, L, i, N, O int32
	var P, Q, R, S, T, w, U, x, V, d, y, W, z, j, X, e int32
	var k, f, l, A, n, B, Y, Z, o, p, C, q, aa, ab, r, ac int32
	var ad, D, E, ae, s int32
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if F != 0 {
		s = t
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn8089(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		s = t
		goto c
	}
	g = 0
	if l2 != 0 {
		c = l2
		u = 0
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	h = Fn6444(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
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
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn8088(m, l0, l1, v, i, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn8086(m, l0, l1, v, i, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if S != 0 {
		d = 1
		goto b
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, w, 8697731)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 786691, x, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = w
b:
	if c != 0 {
		goto h
	}
e:
	m.StepsLeft = b - 1
	Fn6448(m, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = d
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = W - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(X+z<<2)))
	if uint32(j) <= uint32(e) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = j - e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - f
	l = 1
	A = (k - l) & 15
	if f&l == 0 {
		o = f
		p = A
		goto g
	}
	n = 1
	B = f - n
	if k&15 != n {
		o = B
		p = A - n
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	o = B
	p = 15
g:
	if j == e+l {
		goto f
	}
	C = o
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	D = 15
n:
	E = C - 2
	if E != 0 {
		C = E
		q = D
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y - 1
	goto e
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	r = 15
	goto l
m:
	D = r - 1
	goto n
}
func Fn7080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, f, k, c, l, g, n, o, p, q, r, h int32
	d = 0
	if l2|base.B2i32(l3 == d) != 0 {
		goto b
	}
	e = 1
c:
	if e != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn11760(m, 40, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a
	return h
b:
	e = base.B2i32(l0 == d) | base.B2i32(l1 == d)
	goto c
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8649086)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11757(m, 15, 786690, f, f)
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
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	g = int32(uint32(l3+7) >> 3)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = n + g
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	p = Fn6277(m, o, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if !(p <= 0) {
		*(*int32)(unsafe.Add(b, uint32(c)+24)) = l2
		h = 1
		goto f
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7155(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, cB, cY, cC, cI, cZ, c0, c1, c2, b, cJ, g, j, ar, cD, as int32
	var bD, bE, bF, bG, bH, bI, at, bJ, au, bK, bL, k, av, bM, bN, l int32
	var bO, n, bP, o, p, bQ, bR, q, r, s, t, bS, bT, u, v, w int32
	var x, bU, bV, aw, y, z, bW, A, bX, B, bY, C, D, E, F, G int32
	var H, I, J, K, L, N, ax, bZ, cK, ay, az, b0, aA, aB, b1, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, d, b2, aP, b3 int32
	var aQ, b4, aR, b5, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, cL, b6 int32
	var cM, cE, cN, cO, cP, cF, cQ, c3, c4, c5, c6, c, cR, h, O, a2 int32
	var cG, a3, b7, b8, b9, ca, cb, cc, a4, cd, a5, ce, cf, P, a6, cg int32
	var ch, Q, ci, R, cj, S, T, ck, cl, U, V, W, X, cm, cn, Y int32
	var Z, aa, ab, co, cp, a7, ac, ad, cq, ae, cr, af, cs, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, a8, ct, cS, a9, ba, cu, bb, bc int32
	var cv, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, e, cw int32
	var bq, cx, br, cy, bs, cz, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var cT, cA, cU, cH, cV, cW, cX, c7, c8, c9, da, db int32
	var dc int64
	i = l1 + 24
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cY = 128
	*(*uint8)(unsafe.Add(a, uint32(i+cB))) = uint8(cY)
	cC = cB + 1
	if uint32(cC) < 57 {
		cF = cC
	} else {
		cI = 63 - cB
		if cI != 0 {
			base.MemoryFill(m, i+cC, int32(0), cI)
		} else {
		}
		cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
		c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		b = i
		cJ = 1
		g = c0
		j = c1
		ar = c2
		cD = cZ
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			as = 16
			bD = *(*int32)(unsafe.Add(a, uint32(b+as)))
			bE = *(*int32)(unsafe.Add(a, uint32(b+32)))
			bF = *(*int32)(unsafe.Add(a, uint32(b+48)))
			bG = *(*int32)(unsafe.Add(a, uint32(b)))
			bH = *(*int32)(unsafe.Add(a, uint32(b+36)))
			bI = *(*int32)(unsafe.Add(a, uint32(b+52)))
			at = 4
			bJ = *(*int32)(unsafe.Add(a, uint32(b+at)))
			au = 20
			bK = *(*int32)(unsafe.Add(a, uint32(b+au)))
			bL = 7
			k = base.I32_rotl(bG+(cD+((j^ar)&g^ar))-680876936, bL) + g
			av = 12
			bM = *(*int32)(unsafe.Add(a, uint32(b+av)))
			bN = *(*int32)(unsafe.Add(a, uint32(b+8)))
			l = base.I32_rotl(ar+bJ+(k&(g^j)^j)-389564586, av) + k
			bO = 17
			n = base.I32_rotl(j+bN+(l&(k^g)^g)+606105819, bO) + l
			bP = 22
			o = base.I32_rotl(g+bM+(n&(k^l)^k)-1044525330, bP) + n
			p = base.I32_rotl(bD+k+(o&(l^n)^l)-176418897, bL) + o
			bQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
			bR = *(*int32)(unsafe.Add(a, uint32(b+24)))
			q = base.I32_rotl(l+bK+(p&(o^n)^n)+1200080426, av) + p
			r = base.I32_rotl(n+bR+(q&(o^p)^o)-1473231341, bO) + q
			s = base.I32_rotl(o+bQ+(r&(q^p)^p)-45705983, bP) + r
			t = base.I32_rotl(bE+p+(s&(r^q)^q)+1770035416, bL) + s
			bS = *(*int32)(unsafe.Add(a, uint32(b+44)))
			bT = *(*int32)(unsafe.Add(a, uint32(b+40)))
			u = base.I32_rotl(q+bH+(t&(r^s)^r)-1958414417, av) + t
			v = base.I32_rotl(bT+r+(u&(s^t)^s)-42063, bO) + u
			w = base.I32_rotl(bS+s+(v&(u^t)^t)-1990404162, bP) + v
			x = base.I32_rotl(bF+t+(w&(u^v)^u)+1804603682, bL) + w
			bU = *(*int32)(unsafe.Add(a, uint32(b+60)))
			bV = *(*int32)(unsafe.Add(a, uint32(b+56)))
			aw = base.I32_rotl(u+bI+(x&(v^w)^v)-40341101, av) + x
			y = base.I32_rotl(bV+v+(aw&(w^x)^w)-1502002290, bO) + aw
			z = base.I32_rotl(bU+w+(y&(x^aw)^x)+1236535329, bP) + y
			bW = 5
			A = base.I32_rotl(bJ+x+((z^y)&aw^y)-165796510, bW) + z
			bX = 9
			B = base.I32_rotl(aw+bR+((z^A)&y^z)-1069501632, bX) + A
			bY = 14
			C = base.I32_rotl(y+bS+((B^A)&z^A)+643717713, bY) + B
			D = base.I32_rotl(z+bG+((C^B)&A^B)-373897302, au) + C
			E = base.I32_rotl(bK+A+((D^C)&B^C)-701558691, bW) + D
			F = base.I32_rotl(B+bT+((D^E)&C^D)+38016083, bX) + E
			G = base.I32_rotl(C+bU+((F^E)&D^E)-660478335, bY) + F
			H = base.I32_rotl(D+bD+((G^F)&E^F)-405537848, au) + G
			I = base.I32_rotl(bH+E+((H^G)&F^G)+568446438, bW) + H
			J = base.I32_rotl(F+bV+((H^I)&G^H)-1019803690, bX) + I
			K = base.I32_rotl(G+bM+((J^I)&H^I)-187363961, bY) + J
			L = base.I32_rotl(H+bE+((K^J)&I^J)+1163531501, au) + K
			N = base.I32_rotl(bI+I+((L^K)&J^K)-1444681467, bW) + L
			ax = base.I32_rotl(J+bN+((L^N)&K^L)-51403784, bX) + N
			bZ = base.I32_rotl(K+bQ+((ax^N)&L^N)+1735328473, bY) + ax
			cK = bZ ^ ax
			ay = base.I32_rotl(L+bF+(cK&N^ax)-1926607734, au) + bZ
			az = base.I32_rotl(bK+N+(cK^ay)-378558, at) + ay
			b0 = 11
			aA = base.I32_rotl(ax+bE+(ay^bZ^az)-2022574463, b0) + az
			aB = base.I32_rotl(bZ+bS+(aA^(ay^az))+1839030562, as) + aA
			b1 = 23
			aC = base.I32_rotl(ay+bV+(aA^az^aB)-35309556, b1) + aB
			aD = base.I32_rotl(bJ+az+(aB^aA^aC)-1530992060, at) + aC
			aE = base.I32_rotl(aA+bD+(aC^aB^aD)+1272893353, b0) + aD
			aF = base.I32_rotl(aB+bQ+(aE^(aC^aD))-155497632, as) + aE
			aG = base.I32_rotl(aC+bT+(aE^aD^aF)-1094730640, b1) + aF
			aH = base.I32_rotl(bI+aD+(aF^aE^aG)+681279174, at) + aG
			aI = base.I32_rotl(aE+bG+(aG^aF^aH)-358537222, b0) + aH
			aJ = base.I32_rotl(aF+bM+(aI^(aG^aH))-722521979, as) + aI
			aK = base.I32_rotl(aG+bR+(aI^aH^aJ)+76029189, b1) + aJ
			aL = base.I32_rotl(bH+aH+(aJ^aI^aK)-640364487, at) + aK
			aM = base.I32_rotl(aI+bF+(aK^aJ^aL)-421815835, b0) + aL
			aN = base.I32_rotl(aJ+bU+(aK^aL^aM)+530742520, as) + aM
			aO = base.I32_rotl(aK+bN+(aM^aL^aN)-995338651, b1) + aN
			d = -1
			b2 = 6
			aP = base.I32_rotl(bG+aL+(aO|(aM^d)^aN)-198630844, b2) + aO
			b3 = 10
			aQ = base.I32_rotl(aM+bQ+(aP|(aN^d)^aO)+1126891415, b3) + aP
			b4 = 15
			aR = base.I32_rotl(aN+bV+(aQ|(aO^d)^aP)-1416354905, b4) + aQ
			b5 = 21
			aS = base.I32_rotl(aO+bK+(aR|(aP^d)^aQ)-57434055, b5) + aR
			aT = base.I32_rotl(bF+aP+(aS|(aQ^d)^aR)+1700485571, b2) + aS
			aU = base.I32_rotl(aQ+bM+(aT|(aR^d)^aS)-1894986606, b3) + aT
			aV = base.I32_rotl(aR+bT+(aU|(aS^d)^aT)-1051523, b4) + aU
			aW = base.I32_rotl(aS+bJ+(aV|(aT^d)^aU)-2054922799, b5) + aV
			aX = base.I32_rotl(bE+aT+(aW|(aU^d)^aV)+1873313359, b2) + aW
			aY = base.I32_rotl(aU+bU+(aX|(aV^d)^aW)-30611744, b3) + aX
			aZ = base.I32_rotl(aV+bR+(aY|(aW^d)^aX)-1560198380, b4) + aY
			a0 = base.I32_rotl(aW+bI+(aZ|(aX^d)^aY)+1309151649, b5) + aZ
			a1 = base.I32_rotl(bD+aX+(a0|(aY^d)^aZ)-145523070, b2) + a0
			cL = cD + a1
			*(*int32)(unsafe.Add(a, uint32(l1))) = cL
			b6 = base.I32_rotl(aY+bS+(a1|(aZ^d)^a0)-1120210379, b3) + a1
			cM = b6 + ar
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cM
			cE = base.I32_rotl(aZ+bN+(b6|(a0^d)^a1)+718787259, b4) + b6
			cN = cE + j
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cN
			cO = cE + g + base.I32_rotl(a0+bH+(cE|(a1^d)^b6)-343485551, b5)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cO
			cP = cJ - 1
			if cP != 0 {
				b = b - -64
				cJ = cP
				g = cO
				j = cN
				ar = cM
				cD = cL
				continue
			}
			break
			break
		}
		cF = 0
	}
	cQ = 56 - cF
	if cQ != 0 {
		base.MemoryFill(m, i+cF, int32(0), cQ)
	} else {
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = dc
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = i
	cR = 1
	h = c4
	O = c5
	a2 = c6
	cG = c3
	for {
		f--
		if f < 0 {
			f = base.StepsOut(m, f)
		}
		a3 = 16
		b7 = *(*int32)(unsafe.Add(a, uint32(c+a3)))
		b8 = *(*int32)(unsafe.Add(a, uint32(c+32)))
		b9 = *(*int32)(unsafe.Add(a, uint32(c+48)))
		ca = *(*int32)(unsafe.Add(a, uint32(c)))
		cb = *(*int32)(unsafe.Add(a, uint32(c+36)))
		cc = *(*int32)(unsafe.Add(a, uint32(c+52)))
		a4 = 4
		cd = *(*int32)(unsafe.Add(a, uint32(c+a4)))
		a5 = 20
		ce = *(*int32)(unsafe.Add(a, uint32(c+a5)))
		cf = 7
		P = base.I32_rotl(ca+(cG+((O^a2)&h^a2))-680876936, cf) + h
		a6 = 12
		cg = *(*int32)(unsafe.Add(a, uint32(c+a6)))
		ch = *(*int32)(unsafe.Add(a, uint32(c+8)))
		Q = base.I32_rotl(a2+cd+(P&(h^O)^O)-389564586, a6) + P
		ci = 17
		R = base.I32_rotl(O+ch+(Q&(P^h)^h)+606105819, ci) + Q
		cj = 22
		S = base.I32_rotl(h+cg+(R&(P^Q)^P)-1044525330, cj) + R
		T = base.I32_rotl(b7+P+(S&(Q^R)^Q)-176418897, cf) + S
		ck = *(*int32)(unsafe.Add(a, uint32(c+28)))
		cl = *(*int32)(unsafe.Add(a, uint32(c+24)))
		U = base.I32_rotl(Q+ce+(T&(S^R)^R)+1200080426, a6) + T
		V = base.I32_rotl(R+cl+(U&(S^T)^S)-1473231341, ci) + U
		W = base.I32_rotl(S+ck+(V&(U^T)^T)-45705983, cj) + V
		X = base.I32_rotl(b8+T+(W&(V^U)^U)+1770035416, cf) + W
		cm = *(*int32)(unsafe.Add(a, uint32(c+44)))
		cn = *(*int32)(unsafe.Add(a, uint32(c+40)))
		Y = base.I32_rotl(U+cb+(X&(V^W)^V)-1958414417, a6) + X
		Z = base.I32_rotl(cn+V+(Y&(W^X)^W)-42063, ci) + Y
		aa = base.I32_rotl(cm+W+(Z&(Y^X)^X)-1990404162, cj) + Z
		ab = base.I32_rotl(b9+X+(aa&(Y^Z)^Y)+1804603682, cf) + aa
		co = *(*int32)(unsafe.Add(a, uint32(c+60)))
		cp = *(*int32)(unsafe.Add(a, uint32(c+56)))
		a7 = base.I32_rotl(Y+cc+(ab&(Z^aa)^Z)-40341101, a6) + ab
		ac = base.I32_rotl(cp+Z+(a7&(aa^ab)^aa)-1502002290, ci) + a7
		ad = base.I32_rotl(co+aa+(ac&(ab^a7)^ab)+1236535329, cj) + ac
		cq = 5
		ae = base.I32_rotl(cd+ab+((ad^ac)&a7^ac)-165796510, cq) + ad
		cr = 9
		af = base.I32_rotl(a7+cl+((ad^ae)&ac^ad)-1069501632, cr) + ae
		cs = 14
		ag = base.I32_rotl(ac+cm+((af^ae)&ad^ae)+643717713, cs) + af
		ah = base.I32_rotl(ad+ca+((ag^af)&ae^af)-373897302, a5) + ag
		ai = base.I32_rotl(ce+ae+((ah^ag)&af^ag)-701558691, cq) + ah
		aj = base.I32_rotl(af+cn+((ah^ai)&ag^ah)+38016083, cr) + ai
		ak = base.I32_rotl(ag+co+((aj^ai)&ah^ai)-660478335, cs) + aj
		al = base.I32_rotl(ah+b7+((ak^aj)&ai^aj)-405537848, a5) + ak
		am = base.I32_rotl(cb+ai+((al^ak)&aj^ak)+568446438, cq) + al
		an = base.I32_rotl(aj+cp+((al^am)&ak^al)-1019803690, cr) + am
		ao = base.I32_rotl(ak+cg+((an^am)&al^am)-187363961, cs) + an
		ap = base.I32_rotl(al+b8+((ao^an)&am^an)+1163531501, a5) + ao
		aq = base.I32_rotl(cc+am+((ap^ao)&an^ao)-1444681467, cq) + ap
		a8 = base.I32_rotl(an+ch+((ap^aq)&ao^ap)-51403784, cr) + aq
		ct = base.I32_rotl(ao+ck+((a8^aq)&ap^aq)+1735328473, cs) + a8
		cS = ct ^ a8
		a9 = base.I32_rotl(ap+b9+(cS&aq^a8)-1926607734, a5) + ct
		ba = base.I32_rotl(ce+aq+(cS^a9)-378558, a4) + a9
		cu = 11
		bb = base.I32_rotl(a8+b8+(a9^ct^ba)-2022574463, cu) + ba
		bc = base.I32_rotl(ct+cm+(bb^(a9^ba))+1839030562, a3) + bb
		cv = 23
		bd = base.I32_rotl(a9+cp+(bb^ba^bc)-35309556, cv) + bc
		be = base.I32_rotl(cd+ba+(bc^bb^bd)-1530992060, a4) + bd
		bf = base.I32_rotl(bb+b7+(bd^bc^be)+1272893353, cu) + be
		bg = base.I32_rotl(bc+ck+(bf^(bd^be))-155497632, a3) + bf
		bh = base.I32_rotl(bd+cn+(bf^be^bg)-1094730640, cv) + bg
		bi = base.I32_rotl(cc+be+(bg^bf^bh)+681279174, a4) + bh
		bj = base.I32_rotl(bf+ca+(bh^bg^bi)-358537222, cu) + bi
		bk = base.I32_rotl(bg+cg+(bj^(bh^bi))-722521979, a3) + bj
		bl = base.I32_rotl(bh+cl+(bj^bi^bk)+76029189, cv) + bk
		bm = base.I32_rotl(cb+bi+(bk^bj^bl)-640364487, a4) + bl
		bn = base.I32_rotl(bj+b9+(bl^bk^bm)-421815835, cu) + bm
		bo = base.I32_rotl(bk+co+(bl^bm^bn)+530742520, a3) + bn
		bp = base.I32_rotl(bl+ch+(bn^bm^bo)-995338651, cv) + bo
		e = -1
		cw = 6
		bq = base.I32_rotl(ca+bm+(bp|(bn^e)^bo)-198630844, cw) + bp
		cx = 10
		br = base.I32_rotl(bn+ck+(bq|(bo^e)^bp)+1126891415, cx) + bq
		cy = 15
		bs = base.I32_rotl(bo+cp+(br|(bp^e)^bq)-1416354905, cy) + br
		cz = 21
		bt = base.I32_rotl(bp+ce+(bs|(bq^e)^br)-57434055, cz) + bs
		bu = base.I32_rotl(b9+bq+(bt|(br^e)^bs)+1700485571, cw) + bt
		bv = base.I32_rotl(br+cg+(bu|(bs^e)^bt)-1894986606, cx) + bu
		bw = base.I32_rotl(bs+cn+(bv|(bt^e)^bu)-1051523, cy) + bv
		bx = base.I32_rotl(bt+cd+(bw|(bu^e)^bv)-2054922799, cz) + bw
		by = base.I32_rotl(b8+bu+(bx|(bv^e)^bw)+1873313359, cw) + bx
		bz = base.I32_rotl(bv+co+(by|(bw^e)^bx)-30611744, cx) + by
		bA = base.I32_rotl(bw+cl+(bz|(bx^e)^by)-1560198380, cy) + bz
		bB = base.I32_rotl(bx+cc+(bA|(by^e)^bz)+1309151649, cz) + bA
		bC = base.I32_rotl(b7+by+(bB|(bz^e)^bA)-145523070, cw) + bB
		cT = cG + bC
		*(*int32)(unsafe.Add(a, uint32(l1))) = cT
		cA = base.I32_rotl(bz+cm+(bC|(bA^e)^bB)-1120210379, cx) + bC
		cU = cA + a2
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cU
		cH = base.I32_rotl(bA+ch+(cA|(bB^e)^bC)+718787259, cy) + cA
		cV = cH + O
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cV
		cW = cH + h + base.I32_rotl(bB+cb+(cH|(bC^e)^cA)-343485551, cz)
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cW
		cX = cR - 1
		if cX != 0 {
			c = c - -64
			cR = cX
			h = cW
			O = cV
			a2 = cU
			cG = cT
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	m.StepsLeft = f - 1
	Fn6424(m, i, 64)
	a = m.M
	f = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		m.StepsLeft = f
		return 0
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = db
	m.StepsLeft = f
	return 1
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, c, ad, ae, d, af, ag, ah, D, E, r, g, ai, h, F int32
	var i, G, H, aj, I, ak, J, K, j, s, al, am, an, ao, ap, aq int32
	var L, N, t, k, ar, l, O, n, P, Q, as, R, at, S, T, o int32
	var u, au, f, U, av, V, v, aw, p, w, q, x, W, y, X, ax int32
	var ay, z, A, Y, B, az, aA, C, aB, aC, Z, aa, aD, ab int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 64
	m.StepsLeft = b
	return 1
l:
	m.StepsLeft = b - 1
	c = Fn6444(m, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	ab = e
n:
	m.StepsLeft = b
	return ab
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		goto l
	}
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn6522(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		f = e
		goto b
	}
	if d != 0 {
		goto o
	}
	D = 0
p:
	if D == 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto r
	}
	g = 1
s:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != ai {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F < h {
		j = g
		goto c
	}
	if F <= h {
		goto t
	}
u:
	if r != 0 {
		goto v
	}
	K = -1
w:
	j = K
c:
	s = j
e:
	if s <= 0 {
		goto x
	}
y:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn6518(m, d, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn6495(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		f = e
		goto b
	}
	if d != 0 {
		goto z
	}
	L = 0
A:
	if L == 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != 0 {
		goto C
	}
	k = 1
D:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t != ar {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O < l {
		o = k
		goto d
	}
	if O <= l {
		goto E
	}
F:
	if t != 0 {
		goto G
	}
	T = -1
H:
	o = T
d:
	u = o
f:
	if 0 <= u {
		goto I
	}
J:
	f = 1
b:
	if c != 0 {
		goto K
	}
g:
	m.StepsLeft = b - 1
	Fn6448(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ab = f
	goto n
o:
	D = l1
	goto p
q:
	if l1 != 0 {
		goto L
	}
	E = base.B2i32(d != 0)
M:
	s = E
	goto e
L:
	E = -1
	goto M
r:
	g = -1
	goto s
t:
	i = h<<2 - 4
	G = h + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G - 1
	if H <= 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(aj+i)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(ak+i)))
	if uint32(J) < uint32(I) {
		j = g
		goto c
	}
	if uint32(J) <= uint32(I) {
		i = i - 4
		G = H
		goto N
	}
	goto u
O:
	s = 0
	goto e
v:
	K = 1
	goto w
x:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al | 1
	goto y
z:
	L = l1
	goto A
B:
	if l1 != 0 {
		goto P
	}
	N = base.B2i32(d != 0)
Q:
	u = N
	goto f
P:
	N = -1
	goto Q
C:
	k = -1
	goto D
E:
	n = l<<2 - 4
	P = l + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P - 1
	if Q <= 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(as+n)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(at+n)))
	if uint32(S) < uint32(R) {
		o = k
		goto d
	}
	if uint32(S) <= uint32(R) {
		n = n - 4
		P = Q
		goto R
	}
	goto F
S:
	u = 0
	goto f
G:
	T = 1
	goto H
I:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = au | 2
	goto J
K:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if U != 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = av - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, uint32(aw+V<<2)))
	if uint32(v) <= uint32(p) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = v - p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w - q
	x = 1
	W = (w - x) & 15
	if q&x == 0 {
		z = q
		A = W
		goto i
	}
	y = 1
	X = q - y
	if w&15 != y {
		z = X
		A = W - y
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	z = X
	A = 15
i:
	if v == p+x {
		goto h
	}
	Y = z
	B = A
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto V
	}
	C = B - 1
W:
	if C != 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	Z = 15
Y:
	aa = Y - 2
	if aa != 0 {
		Y = aa
		B = Z
		goto U
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U - 1
	goto g
V:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	C = 15
	goto W
X:
	Z = C - 1
	goto Y
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, d, f, aj, E, F, c, h, i, j, ak, G, al, k, g, H int32
	var I, J, l, K, L, n, o, N, O, p, q, P, r, s, Q, t int32
	var u, R, S, T, U, V, W, X, Y, am, v, Z, aa, w, ab, x int32
	var y, ac, z, A, ad, B, C, ae, af, D, an, ao, ap, aq, e, ar int32
	var as, ag, at, au, ah int32
	ai = m.G0
	d = ai - 16
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn6523(m, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if f == 0 {
		e = 106
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	Fn7203(m, l0+8, d+12, E, E)
	b = m.M
	a = m.StepsLeft
	F = 107
	c = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c == 0 {
		e = F
		goto b
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = i - 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if ak&4 != 0 {
		goto d
	}
	if i == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(am+j<<2)))
	Z = 0
	aa = 16
	w = int32(uint32(v) >> (uint(aa) % 32))
	if w != 0 {
		goto f
	}
	ab = Z
g:
	if w != 0 {
		goto h
	}
	x = v
i:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto j
	}
	ac = 0
k:
	if y != 0 {
		goto l
	}
	z = x
m:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto n
	}
	ad = 0
o:
	if A != 0 {
		goto p
	}
	B = z
q:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto r
	}
	ae = 0
s:
	if C != 0 {
		goto t
	}
	af = B
u:
	D = j<<5 | base.B2i32(v != Z) | ab | ac | ad | ae + base.B2i32(1 < uint32(af))
c:
	if uint32(D+14) < 15 {
		e = F
		goto b
	}
	m.StepsLeft = a - 1
	an = Fn7271(m, l0, f, d+8)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	ap = Fn7301(m, l0, f, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 1 {
		ah = 1
		goto w
	}
	e = 106
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8403704)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11757(m, 5, e, ag, ag)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, f)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ah = 0
w:
	m.G0 = d + 16
	m.StepsLeft = a
	return ah
a:
	m.StepsLeft = a
	return 0
d:
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < G {
		goto x
	}
	X = h
y:
	if i != 0 {
		goto z
	}
	Y = 0
A:
	D = Y
	goto c
x:
	al = *(*int32)(unsafe.Add(b, uint32(c)))
	k = al
	g = j
	H = h
	I = G
	J = h
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto C
	}
	l = -1
D:
	K = 0
	L = 16
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	o = int32(uint32(n) >> (uint(L) % 32))
	if o != 0 {
		goto E
	}
	N = K
F:
	O = 0
	if o != 0 {
		goto G
	}
	p = n
H:
	q = int32(uint32(p) >> 8)
	if q != 0 {
		goto I
	}
	P = O
J:
	if q != 0 {
		goto K
	}
	r = p
L:
	s = int32(uint32(r) >> 4)
	if s != 0 {
		goto M
	}
	Q = 0
N:
	if s != 0 {
		goto O
	}
	t = r
P:
	u = int32(uint32(t) >> 2)
	if u != 0 {
		goto Q
	}
	R = 0
R:
	if u != 0 {
		goto S
	}
	S = t
T:
	if g != 0 {
		goto U
	}
	T = N | base.B2i32(n != O) | P | Q | R + base.B2i32(1 < uint32(S))
V:
	U = (l^-1)&32 + H + T
	V = 1
	W = I - V
	if W != 0 {
		k = k + 4
		g = g - V
		H = U
		I = W
		J = l
		goto B
	}
	X = U
	goto y
C:
	l = J
	goto D
E:
	N = L
	goto F
G:
	p = o
	goto H
I:
	P = 8
	goto J
K:
	r = q
	goto L
M:
	Q = 4
	goto N
O:
	t = s
	goto P
Q:
	R = 2
	goto R
S:
	S = u
	goto T
U:
	T = K
	goto V
z:
	Y = X
	goto A
e:
	D = 0
	goto c
f:
	ab = aa
	goto g
h:
	x = w
	goto i
j:
	ac = 8
	goto k
l:
	z = y
	goto m
n:
	ad = 4
	goto o
p:
	B = A
	goto q
r:
	ae = 2
	goto s
t:
	af = C
	goto u
v:
	e = 102
	goto b
}
func Fn7524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, d, g, q, c, h, r, i, s, t, e, u, j, v, k int32
	var w, x, l, y, n, z, o int32
	m.StepsLeft = a - 1
	f = Fn6647(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q != f {
		goto c
	}
	i = g
d:
	m.StepsLeft = a - 1
	s = Fn6311(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return s
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l1 != 0 {
		goto e
	}
	o = 0
f:
	m.StepsLeft = a
	return o
c:
	c = d + 12
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if h == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != r {
		c = c + 12
		goto g
	}
	i = h
	goto d
e:
	m.StepsLeft = a - 1
	e = Fn6645(m, l1, 0, 10)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	k = 524301
i:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8897305)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 34, k, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
j:
	m.StepsLeft = a - 1
	Fn6515(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n
	goto f
h:
	m.StepsLeft = a - 1
	j = Fn8501(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		n = j
		goto j
	}
	k = 524322
	goto i
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, c, o, h, i, e, p, j, q, r, s, t, k, u int32
	var v, l, n, w, x int32
	f = 8
	d = base.I32_rem_s(l2, f)
	g = base.I32_div_s(l2+7, f)
	if base.B2i32(l2 < 0)|base.B2i32(uint32(l3<<3) < uint32(l2)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn6604(m, 57169256)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == h {
		goto d
	}
	j = i
e:
	m.StepsLeft = b - 1
	q = Fn6593(m, j, l1, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	if 0 < d {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = 8
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = (n-d)&7 | w&-16 | n
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6656(m, c, 57169256)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	e = Fn6436(m, 3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		goto c
	}
	j = e
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	k = t + g - 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = u & (int32(-256) >> (uint(d) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(v)
	goto g
}
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = l1*24 + 57170744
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
	l = Fn7590(m, 910, l0, l2|8)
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
	e = *(*int32)(unsafe.Add(b, _consts[69]))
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
	j = *(*int32)(unsafe.Add(b, _consts[69]))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l1
	m.StepsLeft = a - 1
	Fn6284(m, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	c = Fn6274(m, p, d+8)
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
	r = *(*int32)(unsafe.Add(b, _consts[70]))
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
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, c, e, s, h, i, t, j, f, k, l, u, g, n, v int32
	var o, w, x, y, z, p, A, q int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	e = Fn6599(m, l2, c+12, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn6342(m, l1, h, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != i {
		goto d
	}
c:
	o = 1
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11763(m, w, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = o
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566838)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 524301, p, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		q = d
		goto f
	}
a:
	m.StepsLeft = a
	return 0
d:
	j = e
	f = i
	k = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f <= 0 {
		o = d
		goto e
	}
	l = f + k
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = j - f
	m.StepsLeft = a - 1
	n = Fn6342(m, l1, l+u, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != g {
		j = g
		f = n
		k = l
		goto g
	}
	goto c
	goto c
}
func Fn8103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, l, n, e, o, p, f, q, r, g, s int32
	var t int32
	m.StepsLeft = a - 1
	c = Fn11760(m, 60, 9076941, 0)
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
	j = *(*int32)(unsafe.Add(b, _consts[71]))
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	k = Fn6290(m, 8, c, c+40)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8439230)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, f, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	Fn8134(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	d = Fn6311(m, l1)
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
func Fn8144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, q, h, i, r, s, t, u, f, v, d, w, x, j int32
	var y, z, A, B, C, D, E, F, g, G, k, H, l, I, n, J int32
	var e int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	p = Fn8143(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = 0
		goto b
	}
	if c != 0 {
		goto f
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	d = Fn8071(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		e = 0
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if y == 0 {
		g = 122
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	B = Fn8093(m, z, d, 0, A, j, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = 524304
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	E = Fn8089(m, D, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		n = 1
		goto g
	}
	g = 130
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, k, 8630801)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, g, l, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = k
g:
	m.StepsLeft = a - 1
	Fn8068(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = n
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
f:
	h = 1
	i = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != h {
		f = i
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 1 {
		f = i
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = base.B2i32(u == 0)
e:
	if f != 0 {
		e = h
		goto b
	}
	goto c
	goto c
}
func Fn8184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, I, p, J, q, r, c, K, g, s, h, e, i, t, u, v int32
	var L, w, x, y, z, A, j, B, C, D, E, N, F, k, l, G int32
	var d, O, n, P, Q, f, R, S, H, T int32
	m.StepsLeft = a - 1
	o = Fn8175(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if o <= 0 {
		f = o
		goto d
	}
	p = 0
	J = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if J != 2 {
		f = p
		goto d
	}
	switch l0 - 1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
e:
	m.StepsLeft = a - 1
	P = Fn8174(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
d:
	m.StepsLeft = a
	return f
f:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8948282)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 222, H, H)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.StepsLeft = a
		return 0
	}
c:
	m.StepsLeft = a
	return 0
k:
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	if s == 0 {
		f = p
		goto d
	}
	h = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = h + 1
	i = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	t = i & 255
	if base.B2i32(t == 32)|base.B2i32(4294967290 < uint32(i-14)) != 0 {
		h = e
		goto l
	}
	u = 1
	switch t - 43 {
	case 0:
		v = u
		goto g
	default:
	case 2:
		goto m
	}
	w = e - 1
	x = i
	y = u
n:
	z = 0
	A = x - 48
	if uint32(A) <= 9 {
		goto o
	}
	k = z
p:
	if y != 0 {
		goto q
	}
	l = k
r:
	switch l - 1126 {
	case 0:
		G = 57164144
		goto h
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto w
	case 86:
		goto x
	case 87:
		goto y
	case 88:
		goto z
	case 89:
		goto A
	case 90:
		goto B
	case 91:
		goto C
	default:
	}
	switch l - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
w:
	d = 0
a:
	if d == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)))
	n = O
H:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = n
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	goto e
j:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	switch q - 1126 {
	case 0:
		r = 57164144
		goto i
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto M
	case 86:
		goto N
	case 87:
		goto O
	case 88:
		goto P
	case 89:
		goto Q
	case 90:
		goto R
	case 91:
		goto S
	default:
	}
	switch q - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
M:
	c = 0
b:
	if c == 0 {
		goto W
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	g = K
X:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = g
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	goto e
i:
	c = r
	goto b
V:
	r = 57164508
	goto i
U:
	c = 57164480
	goto b
T:
	c = 57164452
	goto b
S:
	c = 57164424
	goto b
R:
	c = 57164396
	goto b
Q:
	c = 57164368
	goto b
P:
	c = 57164340
	goto b
O:
	c = 57164312
	goto b
N:
	c = 57164284
	goto b
L:
	c = 57164256
	goto b
K:
	c = 57164228
	goto b
J:
	c = 57164200
	goto b
I:
	c = 57164172
	goto b
W:
	g = 0
	goto X
g:
	L = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	w = e
	x = L
	y = v
	goto n
m:
	v = 0
	goto g
o:
	j = w + 1
	B = A
	C = z
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 10
	E = C*D - B
	N = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	F = N - 48
	if uint32(F) < uint32(D) {
		j = j + 1
		B = F
		C = E
		goto Y
	}
	k = E
	goto p
q:
	l = 0 - k
	goto r
h:
	d = G
	goto a
F:
	G = 57164508
	goto h
E:
	d = 57164480
	goto a
D:
	d = 57164452
	goto a
C:
	d = 57164424
	goto a
B:
	d = 57164396
	goto a
A:
	d = 57164368
	goto a
z:
	d = 57164340
	goto a
y:
	d = 57164312
	goto a
x:
	d = 57164284
	goto a
v:
	d = 57164256
	goto a
u:
	d = 57164228
	goto a
t:
	d = 57164200
	goto a
s:
	d = 57164172
	goto a
G:
	n = 0
	goto H
}
func Fn8249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, n, o, p, q, f, r, s, t, u, d, g, h, v int32
	var w, i, j, x, y, c int32
	if l0 == l1 {
		goto c
	}
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		c = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if k == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	n = Fn6894(m, l0, 2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto f
	}
g:
	f = 7
h:
	m.StepsLeft = a - 1
	r = Fn8241(m, l0, l1, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return c
i:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t != u {
		goto j
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		c = -2
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+76))
	if g != 0 {
		goto k
	}
	i = d
l:
	j = *(*int32)(unsafe.Add(b, uint32(i)+28))
	if j == 0 {
		c = -2
		goto a
	}
	m.StepsLeft = a - 1
	x = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
	goto a
d:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if l == 0 {
		goto i
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	p = Fn6894(m, l1, 2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		f = 6
		goto h
	}
	goto g
j:
	m.StepsLeft = a
	return -1
k:
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if h <= 0 {
		c = h
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = w
	goto l
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8559888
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
	o = Fn8265(m, l0, d)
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
	u = Fn24556(m, l1)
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
func Fn8337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, g, o, h, p, d, e, q, r, s, f int32
	var i, t, u int64
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8630568)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 147, g, g)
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h != 0 {
		goto g
	}
c:
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8475650
	e = c + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	t = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = u
	m.StepsLeft = b - 1
	r = Fn8434(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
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
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p != 116 {
		f = -1
		goto b
	}
	goto c
	goto c
}
func Fn8342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, g, o, h, p, d, c, q, r, j, k, s, t, l, u int32
	var v, i, w, x, y, z, A, e int32
	_ = y
	n = m.G0
	f = n - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if o != 0 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = a - 1
	c = Fn7320(m, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if j != 0 {
		goto f
	}
g:
	l = 0
	u = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	i = Fn7277(m, l, c+8, l, u, v, f+12, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6551(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < i {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7321(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = i
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	h = Fn6550(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn6553(m, h, 3222, l0)
	b = m.M
	a = m.StepsLeft
	d = h
	goto d
a:
	m.StepsLeft = a
	return 0
i:
	e = 0
	goto b
e:
	m.StepsLeft = a - 1
	Fn6551(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	goto b
f:
	k = c + 8
	m.StepsLeft = a - 1
	s = Fn8596(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(k)+44)) = s
	goto g
h:
	m.StepsLeft = a - 1
	y = Fn8250(m, l1, 116, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = i
	goto b
}
func Fn8475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, w, x, y, z, A, B, c, C, d, l, n, o, e, f int32
	var g, p, q, r, h, s, i, j, t, k int32
	if l1 == 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if u != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	w = Fn6874(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= w {
		goto b
	}
	m.StepsLeft = a
	return -2
f:
	m.StepsLeft = a
	return base.B2i32(l0 != 0)
g:
	m.StepsLeft = a
	return -1
b:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	A = Fn6874(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		goto c
	}
	m.StepsLeft = a
	return -2
h:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v == 0 {
		goto b
	}
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	d = c - C
	if d|c == 0 {
		goto l
	}
	if d == 0 {
		goto m
	}
	j = d
n:
	t = 0
	k = base.B2i32(t < j) - base.B2i32(j < t)
d:
	m.StepsLeft = a
	return k
j:
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if z == 0 {
		goto c
	}
	goto k
l:
	m.StepsLeft = a
	return 0
m:
	l = -2
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n == 0 {
		k = l
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o == 0 {
		k = l
		goto d
	}
	e = 0
	if c == e {
		i = e
		goto e
	}
	f = n
	g = o
	p = c
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q == r {
		goto p
	}
	i = q - r
e:
	j = i
	goto n
p:
	h = 1
	s = p - h
	if s != 0 {
		f = f + h
		g = g + h
		p = s
		goto o
	}
	i = e
	goto e
}
func Fn8520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, i, j, q, r, e, s, t, u, f, v, w, x, k int32
	var d, y, z, A, B, g, C, D, E, h, F, G, l, H, n int32
	_, _, _, _, _ = q, v, y, A, F
	o = m.G0
	c = o - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = p
f:
	if i <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9076941
	j = l2 + 2
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = j
	m.StepsLeft = a - 1
	q = Fn6358(m, l0, 8514628, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	if base.B2i32(l1 == e)|0 != 0 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= e {
		f = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+0)))
	f = u
c:
	m.StepsLeft = a - 1
	v = Fn7502(m, l0, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = x
h:
	if k < 2 {
		goto b
	}
	d = 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn6346(m, l0, 9076890)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9076941
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	A = Fn6358(m, l0, 8514628, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(d < g) != 0 {
		h = g
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C <= d {
		h = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+d<<2)))
	h = E
d:
	m.StepsLeft = a - 1
	F = Fn7502(m, l0, h)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = d + 1
	if l1 == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = H
k:
	if l < n {
		d = l
		goto i
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return 1
e:
	i = -1
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	k = -1
	goto h
j:
	n = -1
	goto k
}
func Fn8684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto h
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	p = Fn8466(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	t = Fn8466(m, r, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	x = Fn8466(m, v, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = z
		m.StepsLeft = b
		return 1
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn8448(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn8448(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn8448(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = b
	return f
d:
	m.StepsLeft = b - 1
	c = Fn8451(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c == 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	d = Fn8451(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	e = Fn8451(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if e == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, i, j, k, e, p, f, g, q, r, s, h, l, t, u int32
	var d, v, w, n int32
	o = m.G0
	c = o - 176
	m.G0 = c
	i = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	j = *(*int32)(unsafe.Add(b, _consts[72]))
	k = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	if j == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6274(m, j, k)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[72]))
	g = 0
	if base.B2i32(f == g)|base.B2i32(e < g) != 0 {
		h = g
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	if q <= e {
		h = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+e<<2)))
	h = s
c:
	d = h
g:
	if d == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if v&1 == 0 {
		n = d
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = w
	goto f
e:
	if l0 != 0 {
		goto h
	}
i:
	m.G0 = c + 176
	m.StepsLeft = a
	return n
j:
	n = 0
	goto e
d:
	goto j
a:
	m.StepsLeft = a - 1
	l = Fn6587(m, c+8, 57198048, 15, 4, 4162)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l)))
	d = u
	goto g
b:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto i
}
func Fn8880(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn11569(m, l1, 18)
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
	g = Fn11516(m, l1, i, 1)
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
	c = Fn11518(m, l1, i, 4178)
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
	v = Fn11524(m, c, j, j)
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
	Fn11514(m, c)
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
	Fn11514(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn11524(m, g, 0, 1)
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
	z = Fn11522(m, c, 0)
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
	B = Fn11523(m, c, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, A, l, n, c, B, C, o, D, E, F, p, e, q int32
	var G, r, s, f, H, I, J, t, u, g, v, K, w, x, h, L int32
	var N, O, P, y, Q, z, R, i int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	d = l1
	k = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn24549(m, 8658432, k)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto i
	}
	l = d + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		d = l
		k = n
		goto h
	}
c:
	c = 0
j:
	if c == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 5 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if o != D {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn6744(m, c, l0+32, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	e = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn24549(m, 8606099, q)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto l
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto k
	}
e:
	f = 0
m:
	if f != 0 {
		goto n
	}
o:
	t = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	g = l1
	v = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn24549(m, 8605794, v)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto q
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto p
	}
f:
	h = 0
r:
	if h == 0 {
		i = t
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	N = Fn6729(m, h, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		i = t
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, y, 8493522)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 104, z, z)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = y
g:
	m.StepsLeft = a
	return i
i:
	c = d
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	f = e
	goto m
n:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	I = Fn6729(m, f, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	goto o
q:
	h = g
	goto r
}
func Fn9118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, A, l, n, c, B, C, o, D, E, F, p, e, q int32
	var G, r, s, f, H, I, t, u, g, v, J, w, x, h, K, L int32
	var N, O, y, P, z, Q, i int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	d = l1
	k = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn24549(m, 8658432, k)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto i
	}
	l = d + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		d = l
		k = n
		goto h
	}
c:
	c = 0
j:
	if c == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 5 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+408)))
	o = 5
	if C&o != o {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if D != 16 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn6744(m, c, l0+108, 16)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	e = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn24549(m, 8606099, q)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto l
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto k
	}
e:
	f = 0
m:
	if f != 0 {
		goto n
	}
o:
	t = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	g = l1
	v = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn24549(m, 8605794, v)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto q
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto p
	}
f:
	h = 0
r:
	if h == 0 {
		i = t
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	L = Fn6729(m, h, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		i = t
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, y, 8493545)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 104, z, z)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = y
g:
	m.StepsLeft = a
	return i
i:
	c = d
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	f = e
	goto m
n:
	m.StepsLeft = a - 1
	H = Fn6729(m, f, 16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto o
q:
	h = g
	goto r
}
func Fn9175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, f, g, h, i, l, n, o, p, j, q, r, s, e int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if l4 == d {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn9173(m, l0, l1, l2, l4, l5)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = l5
e:
	e = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if g&2 == f {
		e = d
		goto b
	}
	h = 0
	i = 9
	if base.B2i32(g&4 == h)|base.B2i32(g&i == i) == h {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto e
f:
	m.StepsLeft = a - 1
	l = Fn9173(m, l0, c+14, l2, c+15, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = d
		goto b
	}
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8549847)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn9383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, e, w, k, g, l, x, n, o, h, y, z, A, p, i int32
	var q, B, r, s, j, C, D, E, f, F, t, G, u, H, d int32
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		d = e
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto d
	}
	g = l1
	l = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn24549(m, 8605794, l)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto h
	}
	n = g + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		g = n
		l = o
		goto g
	}
d:
	h = 0
i:
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	y = Fn6726(m, h, c+12)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = 103
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if A == 32 {
		goto e
	}
	f = 105
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, t, 8493498)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, f, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = t
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto f
	}
	i = l1
	q = p
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn24549(m, 8605801, q)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto k
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto j
	}
f:
	j = 0
l:
	if j == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn6726(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		f = 103
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if E == 16 {
		d = e
		goto b
	}
	f = 109
	goto c
h:
	h = g
	goto i
a:
	m.StepsLeft = a
	return 0
k:
	j = i
	goto l
}
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, b, j, c, f, k, g, l, n, o, p, q, r, s int32
	var d int32
	var t, u int64
	e = 0
	if l2 != 13 {
		d = e
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+649)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	b = h | i<<8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if j&2 == 0 {
		goto b
	}
	g = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = n ^ o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = p ^ q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	s = r & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(s)
	d = 16
a:
	return d
b:
	if uint32(b) < 16 {
		d = e
		goto a
	}
	c = b - 16
	f = 8
	k = c<<(uint(f)%32) | int32(uint32(c&65280)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+655)) = uint16(k)
	g = c
	goto c
}
func Fn9493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, g, d, l, h, n, o, i, e, j, p int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	c = 64 - f
	if uint32(l2) <= uint32(c) {
		i = l1
		e = l2
		j = f
	} else {
		if f != 0 {
			k = l0 + 48
			if c != 0 {
				base.MemoryCopy(m, f+k, l1, c)
			} else {
			}
			m.StepsLeft = a - 1
			Fn9494(m, l0, k, 64)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+112)) = 0
			g = l1 + c
			d = l2 - c
		} else {
			g = l1
			d = l2
		}
		if uint32(d) < 65 {
			i = g
			e = d
			j = 0
		} else {
			l = d & 63
			if l != 0 {
				h = l
			} else {
				h = 64
			}
			n = d - h
			m.StepsLeft = a - 1
			Fn9494(m, l0, g, n)
			b = m.M
			a = m.StepsLeft
			o = *(*int32)(unsafe.Add(b, uint32(l0)+112))
			i = g + n
			e = h
			j = o
		}
	}
	if e != 0 {
		base.MemoryCopy(m, l0+j+48, i, e)
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = p + e
	m.StepsLeft = a
	return 1
}
func Fn9605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	e = int32(uint32(d) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(e)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(uint32(i) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(j)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(uint32(o) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(p)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(uint32(t) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(u)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	return
}
func Fn9647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, u, l, n, f, e, v, c, o, w, x, y, z, A int32
	var B, h, C, D, E, F, p, G, d, q, H, I, J, K, L, N int32
	var i, O, P, Q, R, S, r, T int32
	var s, t int64
	if base.B2i32(l3 == 0)|0 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j == 0 {
		goto b
	}
	g = l3
	k = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	u = Fn24549(m, 8406300, k)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto e
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto d
	}
b:
	f = 0
f:
	if f != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b
	return base.B2i32(Q == 0)
c:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8402397)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 105, r, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	f = g
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v != 32 {
		goto c
	}
	c = l0 + 16
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A & 268435455
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = 268435452
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B & h
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C & h
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D & h
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
	goto h
i:
	if l2 == 32 {
		d = l0 + 16
		q = 0
		H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+192)) = H
		I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+196)) = I
		J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+200)) = J
		K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		t = 0
		*(*int64)(unsafe.Add(a, uint32(d))) = t
		*(*int32)(unsafe.Add(a, uint32(d)+204)) = K
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		L = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = L & 268435455
		N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = 268435452
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = N & i
		O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = O & i
		P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(d)+224)) = q
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = P & i
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 4294967296
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8402397)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 105, p, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn9724(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn7032(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11765(m, h, i, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11765(m, k, l, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11765(m, o, p, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn11765(m, r, s, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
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
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn9730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, k, l, n, o, p, q, r, s, t, u, f, v, g int32
	var w, x, h, y, i, z, A, B, C, c int32
	d = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	if d <= l1 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	n = Fn6714(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6716(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6707(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn6715(m, l0, 4, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	if l1 < 0 {
		goto e
	}
	f = e + 12
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(f))) = v
	g = 1
g:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn6707(m, l0)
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
	h = e + 8
	if h == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(h))) = y
	i = 1
i:
	if i == 0 {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+12))
	A = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if z == A {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn6715(m, l0, base.I64_extend_i32_u(l1|160), 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = base.B2i32(B != 0)
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
c:
	if 30 < uint32(l1) {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6714(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	c = 1
	goto a
f:
	g = 0
	goto g
h:
	i = 0
	goto i
}
func Fn9764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, d, i, j, f, c, e, n, o, p, q, r, s, t, k int32
	var u, g int32
	h = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	i = int32(uint32(l2+7) >> 3)
	if uint32(l3) < uint32(i) {
		goto c
	}
	j = l3
d:
	if l2 < 0 {
		goto e
	}
	f = j
f:
	if uint32(f) < uint32(l4) {
		goto g
	}
	c = l4
h:
	m.StepsLeft = a - 1
	e = Fn6440(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	p = Fn9765(m, l0, e, c, o, l5, d+12, 4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	g = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
c:
	j = i
	goto d
e:
	f = l3
	goto f
g:
	c = f
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn6443(m, e, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8785549)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 191, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = h
	goto b
}
func Fn9812(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, e, l, n, f, o, p, q, r, s, t int32
	var u, v, g, w int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if f != 0 {
		goto k
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	Fn8447(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	Fn6773(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn11763(m, u, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	base.MemoryFill(m, l0, g, int32(104))
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn11765(m, c, h, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11765(m, d, j, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto h
i:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11765(m, e, l, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11765(m, f, o, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, e, f, n, i, o, p, q, r, s, t, g, u int32
	var h int32
	var j, v, w int64
	k = m.G0
	c = k - 80
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	m.StepsLeft = b - 1
	d = Fn8451(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	e = c + 32
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8663024
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	v = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = w
	i = 0
	m.StepsLeft = b - 1
	o = Fn8453(m, d, l0, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 1 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn8459(m, d, l3, 64)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn8461(m, d, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = base.B2i32(s == 1)
b:
	m.StepsLeft = b - 1
	Fn8452(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = g
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return h
d:
	h = 0
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	h = 0
	goto c
}
func Fn9909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	_ = g
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e
c:
	if l1&7 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
d:
	m.StepsLeft = a - 1
	c = Fn11760(m, 60, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 962072676352
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+36)) = 4294967295
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = 12884901887
	m.StepsLeft = a - 1
	i = Fn9910(m, c, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	Fn11763(m, k, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn11763(m, n, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn11765(m, p, q, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	g = Fn9910(m, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return c
}
func Fn10102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, e, o, f, O, p, w, g, x, h, y, i, P, j int32
	var Q, z, R, S, A, T, U, B, V, W, q, r, s, C, t, u int32
	var D, E, X, Y, F, v, G, H, I, c, J, K, Z, L, N, aa int32
	var ab, ac, ad, k int32
	d = 0
	l = 1
	if l2&l == d {
		k = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	if n != 0 {
		o = n
		goto c
	}
	c = d
a:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto f
	}
	K = 0
	if c == K {
		k = K
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = Z
	N = J
g:
	m.StepsLeft = b - 1
	aa = Fn8594(m, L)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn8580(m, N, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	k = base.B2i32(ac != 0)
b:
	m.StepsLeft = b
	return k
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != O {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto h
	}
	if p == 0 {
		c = d
		goto a
	}
	if e == 0 {
		L = p
		N = w
		goto g
	}
i:
	g = 0
	if f == g {
		goto j
	}
	x = f & 3
	if 4 <= uint32(f) {
		goto k
	}
	s = g
	C = g
l:
	t = e + s
	u = o + s
	D = C
	E = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = X ^ Y | D
	v = 1
	G = E - v
	if G != 0 {
		t = t + v
		u = u + v
		D = F
		E = G
		goto m
	}
	H = F
n:
	I = H & 255
o:
	c = base.B2i32(I == 0)
	goto a
e:
	if n != 0 {
		c = d
		goto a
	}
	o = 0
	goto c
h:
	if p != 0 {
		c = d
		goto a
	}
	if e != 0 {
		goto i
	}
	k = l
	goto b
j:
	I = 0
	goto o
k:
	h = g
	y = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = e + h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = o + h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+z))))
	A = 2
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+A))))
	B = 3
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+B))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j+B))))
	q = y | (P ^ Q) | (R ^ S) | (T ^ U) | (V ^ W)
	r = h + 4
	if f&-4 != r {
		h = r
		y = q
		goto p
	}
	if x == 0 {
		H = q
		goto n
	}
	s = r
	C = q
	goto l
f:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
}
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, h, f, d, l, i, n, g, j, o, p, q, r, s, t int32
	var u, v, w, x, y, z, e int32
	c = 0
	k = m.G0
	h = 128
	f = k - h
	m.G0 = f
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l)+144))
	n = *(*int32)(unsafe.Add(b, uint32(i)+52))
	g = *(*int32)(unsafe.Add(b, uint32(i)+12))
	base.MemoryFill(m, f, c, h)
	j = l0 + 20
	m.StepsLeft = a - 1
	o = Fn8453(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8459(m, d, l1, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8459(m, d, f, n-g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn8459(m, d, l2, 22)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn8459(m, d, l3, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8461(m, d, j, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = base.B2i32(y == 1)
b:
	if g != 0 {
		goto c
	}
d:
	m.G0 = f + 128
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, l5, j, g)
	goto d
}
func Fn10304(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, d, f, l, n, g, o, e, h, p, q, i, r, s int32
	var t, u int32
	var v int64
	m.StepsLeft = a - 1
	c = Fn11760(m, 12, 9076941, 0)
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
	v = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c))) = v
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+80))
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = f + 1
	if 0 < f {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8409947)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786691, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+80))
	*(*int32)(unsafe.Add(b, uint32(e)+80)) = h + 1
	if 0 < h {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8409947)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786691, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn7375(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a
	return c
}
func Fn10403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8684854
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
	t = Fn24549(m, 8684854, j)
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
	Fn11763(m, u, 9076941, n)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	m.StepsLeft = b - 1
	w = Fn6741(m, g, l0+156, 0, l0+160)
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
func Fn10427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, p, q, g, r, s, t, d, u, v, h, e, w int32
	var i, x, y, z, A, j, B, k, c int32
	f = 0
	m.StepsLeft = a - 1
	l = Fn10397(m, l0, l1, 5590, l2, l4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if o == 6 {
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn10419(m, l0, l3, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = f
		goto b
	}
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	v = u&252 | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(v)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h != 0 {
		i = h
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn8451(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = e
	if e != 0 {
		i = e
		goto c
	}
	j = 0
e:
	m.StepsLeft = a - 1
	Fn8452(m, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = k
	c = k
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450285)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 178, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	y = Fn8453(m, i, x, l2)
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
	A = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	j = A
	goto e
}
func Fn10536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, l, d, g, n, o, p, q, r, s, t, u, h, i int32
	var v, w, x, e int32
	var j, y, z int64
	f = 0
	k = m.G0
	c = k - 80
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 32768 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if l4 != h {
		goto d
	}
	i = 0
e:
	if i != 0 {
		e = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	w = Fn7039(m, 0, l3, l4, l1, l2, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = w
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
c:
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8684854
	g = c + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(g))) = j
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	m.StepsLeft = b - 1
	o = Fn10537(m, l0, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	r = Fn8459(m, q, l3, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn10538(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	i = h
	goto e
}
func Fn10607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, n, o, p, q, r, s, f, t, u, g, v, w int32
	var x, h, i, y, z, A, B, j, e int32
	c = 0
	k = m.G0
	d = k - 96
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	if l == 0 {
		e = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn10606(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = c
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	f = d + 16
	m.StepsLeft = a - 1
	t = Fn8461(m, s, f, d+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+12))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	w = Fn7025(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if uint32(l3) < uint32(w) {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if g != h {
		goto d
	}
	i = 0
e:
	if i != 0 {
		e = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	z = Fn10596(m, f, g, l1, d+92, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z <= 0 {
		e = c
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+92))
	j = B
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = j
	e = 1
a:
	m.G0 = d + 96
	m.StepsLeft = a
	return e
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = Fn7025(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		j = o
		goto f
	}
b:
	m.StepsLeft = a
	return 0
d:
	i = h
	goto e
}
func Fn10635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, l, n, g, o, p, q, r, d, h, s, t, u, i, j int32
	var v, w, x, y, z, k, A, B, C, D, e int32
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l2|f == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	d = f
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if h != 0 {
		goto f
	}
	i = 0
	j = d
g:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(b, uint32(j)+28))
	m.StepsLeft = a - 1
	x = Fn8904(m, v, 0, i, l1, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = c
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(b, uint32(k)+8))
	B = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	C = Fn8673(m, z, A, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = base.B2i32(C != 0)
b:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450710)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 114, g, g)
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
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = p + 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn10094(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	d = l2
	goto e
f:
	m.StepsLeft = a - 1
	s = Fn8594(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = s
	j = u
	goto g
}
func Fn10840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, j, k, l, f, n, c, o, p, q, r, s, d, t int32
	var u, v, w, g, x int32
	_ = t
	if l2 == 0 {
		goto e
	}
	if l6 == 0 {
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	f = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8895(m, n, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		d = f
		goto c
	}
	if l7 != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	r = m.T0[l6].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, l2, l3, l4, l9, l10, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
c:
	m.StepsLeft = a - 1
	t = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786690, e, e)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	k = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = a - 1
	p = Fn7190(m, l0+16, l7, l8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = f
		goto c
	}
	goto d
	goto d
}
func Fn10850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, d, k, l, n, e, o, f, p, q, r, g, s int32
	var t int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if base.B2i32(l2 == c)|base.B2i32(h == c)|(base.B2i32(i == c)|base.B2i32(j == c)) != c {
		*(*int32)(unsafe.Add(b, uint32(l4))) = -1
		*(*int32)(unsafe.Add(b, uint32(l3))) = 0
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	d = Fn6433(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn7860(m, l0, d+8)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	*(*int32)(unsafe.Add(b, uint32(l4))) = 16
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8494750)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8494750)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6434(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11289(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var r, bf, ce, bg, bW, cf, cg, ch, ci, b, bX, p, s, Z, bh, bi int32
	var bj, bk, bl, bm, bn, bo, i, aa, aF, ab, k, ac, aG, ad, ae, bp int32
	var bq, br, af, ag, ah, ai, bs, bt, bu, aj, ak, al, am, bv, bw, bx int32
	var an, t, u, d, v, aH, w, l, x, aI, y, z, A, B, C, D int32
	var E, F, G, H, ao, by, bz, bY, e, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, bZ, bA, b0, b1, b2, b3, b4, bB, b5 int32
	var cj, ck, cl, cm, c, b6, q, I, ap, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, j, aq, aX, ar, n, as, aY, at, au, bK, bL, bM, av, aw, ax int32
	var ay, bN, bO, bP, az, aA, aB, aC, bQ, bR, bS, aD, J, K, f, L int32
	var aZ, N, o, O, a0, P, Q, R, S, T, U, V, W, X, Y, aE int32
	var bT, bU, b7, g, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, b8, bV, b9, ca, cb, cc, cd, cn, co, cp, cq, cr int32
	var cs int64
	r = l1 + 24
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ce = 128
	*(*uint8)(unsafe.Add(a, uint32(r+bf))) = uint8(ce)
	bg = bf + 1
	if uint32(bg) < 57 {
		bB = bg
	} else {
		bW = 63 - bf
		if bW != 0 {
			base.MemoryFill(m, r+bg, int32(0), bW)
		} else {
		}
		cf = *(*int32)(unsafe.Add(a, uint32(l1)))
		cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		b = r
		bX = 1
		p = cg
		s = ch
		Z = ci
		bh = cf
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			bi = *(*int32)(unsafe.Add(a, uint32(b+12)))
			bj = *(*int32)(unsafe.Add(a, uint32(b+4)))
			bk = *(*int32)(unsafe.Add(a, uint32(b+8)))
			bl = *(*int32)(unsafe.Add(a, uint32(b)))
			bm = *(*int32)(unsafe.Add(a, uint32(b+48)))
			bn = *(*int32)(unsafe.Add(a, uint32(b+32)))
			bo = *(*int32)(unsafe.Add(a, uint32(b+16)))
			i = 3
			aa = base.I32_rotl(bl+((s^Z)&p^Z+bh), i)
			aF = 7
			ab = base.I32_rotl(Z+bj+(aa&(p^s)^s), aF)
			k = 11
			ac = base.I32_rotl(s+bk+(ab&(aa^p)^p), k)
			aG = 19
			ad = base.I32_rotl(p+bi+(ac&(aa^ab)^aa), aG)
			ae = base.I32_rotl(bo+aa+(ad&(ac^ab)^ab), i)
			bp = *(*int32)(unsafe.Add(a, uint32(b+28)))
			bq = *(*int32)(unsafe.Add(a, uint32(b+24)))
			br = *(*int32)(unsafe.Add(a, uint32(b+20)))
			af = base.I32_rotl(br+ab+(ae&(ad^ac)^ac), aF)
			ag = base.I32_rotl(bq+ac+(af&(ad^ae)^ad), k)
			ah = base.I32_rotl(bp+ad+(ag&(af^ae)^ae), aG)
			ai = base.I32_rotl(bn+ae+(ah&(ag^af)^af), i)
			bs = *(*int32)(unsafe.Add(a, uint32(b+44)))
			bt = *(*int32)(unsafe.Add(a, uint32(b+40)))
			bu = *(*int32)(unsafe.Add(a, uint32(b+36)))
			aj = base.I32_rotl(af+bu+(ai&(ag^ah)^ag), aF)
			ak = base.I32_rotl(bt+ag+(aj&(ah^ai)^ah), k)
			al = base.I32_rotl(bs+ah+(ak&(aj^ai)^ai), aG)
			am = base.I32_rotl(bm+ai+(al&(aj^ak)^aj), i)
			bv = *(*int32)(unsafe.Add(a, uint32(b+60)))
			bw = *(*int32)(unsafe.Add(a, uint32(b+56)))
			bx = *(*int32)(unsafe.Add(a, uint32(b+52)))
			an = base.I32_rotl(aj+bx+(am&(al^ak)^ak), aF)
			t = base.I32_rotl(bw+ak+(an&(al^am)^al), k)
			u = base.I32_rotl(bv+al+(t&(am^an)^am), aG)
			d = 1518500249
			v = base.I32_rotl(bl+am+(u&(t|an)|t&an)+d, i)
			aH = 5
			w = base.I32_rotl(an+bo+(v&(t|u)|t&u)+d, aH)
			l = 9
			x = base.I32_rotl(t+bn+(w&(v|u)|v&u)+d, l)
			aI = 13
			y = base.I32_rotl(u+bm+(x&(w|v)|w&v)+d, aI)
			z = base.I32_rotl(bj+v+(y&(w|x)|w&x)+d, i)
			A = base.I32_rotl(w+br+(z&(y|x)|y&x)+d, aH)
			B = base.I32_rotl(x+bu+(A&(y|z)|y&z)+d, l)
			C = base.I32_rotl(y+bx+(B&(A|z)|A&z)+d, aI)
			D = base.I32_rotl(bk+z+(C&(A|B)|A&B)+d, i)
			E = base.I32_rotl(A+bq+(D&(C|B)|C&B)+d, aH)
			F = base.I32_rotl(B+bt+(E&(C|D)|C&D)+d, l)
			G = base.I32_rotl(C+bw+(F&(E|D)|E&D)+d, aI)
			H = base.I32_rotl(bi+D+(G&(E|F)|E&F)+d, i)
			ao = base.I32_rotl(E+bp+(H&(G|F)|G&F)+d, aH)
			by = base.I32_rotl(F+bs+(ao&(G|H)|G&H)+d, l)
			bz = base.I32_rotl(G+bv+(by&(ao|H)|ao&H)+d, aI)
			bY = bz ^ by
			e = 1859775393
			aJ = base.I32_rotl(bl+H+(bY^ao)+e, i)
			aK = base.I32_rotl(ao+bn+(aJ^bY)+e, l)
			aL = base.I32_rotl(by+bo+(aK^(aJ^bz))+e, k)
			aM = 15
			aN = base.I32_rotl(bz+bm+(aK^aJ^aL)+e, aM)
			aO = base.I32_rotl(bk+aJ+(aL^aK^aN)+e, i)
			aP = base.I32_rotl(aK+bt+(aL^aN^aO)+e, l)
			aQ = base.I32_rotl(aL+bq+(aP^(aN^aO))+e, k)
			aR = base.I32_rotl(aN+bw+(aP^aO^aQ)+e, aM)
			aS = base.I32_rotl(bj+aO+(aQ^aP^aR)+e, i)
			aT = base.I32_rotl(aP+bu+(aQ^aR^aS)+e, l)
			aU = base.I32_rotl(aQ+br+(aT^(aR^aS))+e, k)
			aV = base.I32_rotl(aR+bx+(aT^aS^aU)+e, aM)
			aW = base.I32_rotl(bi+aS+(aU^aT^aV)+e, i)
			bZ = bh + aW
			*(*int32)(unsafe.Add(a, uint32(l1))) = bZ
			bA = base.I32_rotl(aT+bs+(aU^aV^aW)+e, l)
			b0 = bA + Z
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b0
			b1 = base.I32_rotl(aU+bp+(aV^aW^bA)+e, k)
			b2 = b1 + s
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b2
			b3 = base.I32_rotl(aV+bv+(bA^aW^b1)+e, aM) + p
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b3
			b4 = bX - 1
			if b4 != 0 {
				b = b - -64
				bX = b4
				p = b3
				s = b2
				Z = b0
				bh = bZ
				continue
			}
			break
			break
		}
		bB = 0
	}
	b5 = 56 - bB
	if b5 != 0 {
		base.MemoryFill(m, r+bB, int32(0), b5)
	} else {
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = cs
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = r
	b6 = 1
	q = ck
	I = cl
	ap = cm
	bC = cj
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
		bE = *(*int32)(unsafe.Add(a, uint32(c+4)))
		bF = *(*int32)(unsafe.Add(a, uint32(c+8)))
		bG = *(*int32)(unsafe.Add(a, uint32(c)))
		bH = *(*int32)(unsafe.Add(a, uint32(c+48)))
		bI = *(*int32)(unsafe.Add(a, uint32(c+32)))
		bJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
		j = 3
		aq = base.I32_rotl(bG+((I^ap)&q^ap+bC), j)
		aX = 7
		ar = base.I32_rotl(ap+bE+(aq&(q^I)^I), aX)
		n = 11
		as = base.I32_rotl(I+bF+(ar&(aq^q)^q), n)
		aY = 19
		at = base.I32_rotl(q+bD+(as&(aq^ar)^aq), aY)
		au = base.I32_rotl(bJ+aq+(at&(as^ar)^ar), j)
		bK = *(*int32)(unsafe.Add(a, uint32(c+28)))
		bL = *(*int32)(unsafe.Add(a, uint32(c+24)))
		bM = *(*int32)(unsafe.Add(a, uint32(c+20)))
		av = base.I32_rotl(bM+ar+(au&(at^as)^as), aX)
		aw = base.I32_rotl(bL+as+(av&(at^au)^at), n)
		ax = base.I32_rotl(bK+at+(aw&(av^au)^au), aY)
		ay = base.I32_rotl(bI+au+(ax&(aw^av)^av), j)
		bN = *(*int32)(unsafe.Add(a, uint32(c+44)))
		bO = *(*int32)(unsafe.Add(a, uint32(c+40)))
		bP = *(*int32)(unsafe.Add(a, uint32(c+36)))
		az = base.I32_rotl(av+bP+(ay&(aw^ax)^aw), aX)
		aA = base.I32_rotl(bO+aw+(az&(ax^ay)^ax), n)
		aB = base.I32_rotl(bN+ax+(aA&(az^ay)^ay), aY)
		aC = base.I32_rotl(bH+ay+(aB&(az^aA)^az), j)
		bQ = *(*int32)(unsafe.Add(a, uint32(c+60)))
		bR = *(*int32)(unsafe.Add(a, uint32(c+56)))
		bS = *(*int32)(unsafe.Add(a, uint32(c+52)))
		aD = base.I32_rotl(az+bS+(aC&(aB^aA)^aA), aX)
		J = base.I32_rotl(bR+aA+(aD&(aB^aC)^aB), n)
		K = base.I32_rotl(bQ+aB+(J&(aC^aD)^aC), aY)
		f = 1518500249
		L = base.I32_rotl(bG+aC+(K&(J|aD)|J&aD)+f, j)
		aZ = 5
		N = base.I32_rotl(aD+bJ+(L&(J|K)|J&K)+f, aZ)
		o = 9
		O = base.I32_rotl(J+bI+(N&(L|K)|L&K)+f, o)
		a0 = 13
		P = base.I32_rotl(K+bH+(O&(N|L)|N&L)+f, a0)
		Q = base.I32_rotl(bE+L+(P&(N|O)|N&O)+f, j)
		R = base.I32_rotl(N+bM+(Q&(P|O)|P&O)+f, aZ)
		S = base.I32_rotl(O+bP+(R&(P|Q)|P&Q)+f, o)
		T = base.I32_rotl(P+bS+(S&(R|Q)|R&Q)+f, a0)
		U = base.I32_rotl(bF+Q+(T&(R|S)|R&S)+f, j)
		V = base.I32_rotl(R+bL+(U&(T|S)|T&S)+f, aZ)
		W = base.I32_rotl(S+bO+(V&(T|U)|T&U)+f, o)
		X = base.I32_rotl(T+bR+(W&(V|U)|V&U)+f, a0)
		Y = base.I32_rotl(bD+U+(X&(V|W)|V&W)+f, j)
		aE = base.I32_rotl(V+bK+(Y&(X|W)|X&W)+f, aZ)
		bT = base.I32_rotl(W+bN+(aE&(X|Y)|X&Y)+f, o)
		bU = base.I32_rotl(X+bQ+(bT&(aE|Y)|aE&Y)+f, a0)
		b7 = bU ^ bT
		g = 1859775393
		a1 = base.I32_rotl(bG+Y+(b7^aE)+g, j)
		a2 = base.I32_rotl(aE+bI+(a1^b7)+g, o)
		a3 = base.I32_rotl(bT+bJ+(a2^(a1^bU))+g, n)
		a4 = 15
		a5 = base.I32_rotl(bU+bH+(a2^a1^a3)+g, a4)
		a6 = base.I32_rotl(bF+a1+(a3^a2^a5)+g, j)
		a7 = base.I32_rotl(a2+bO+(a3^a5^a6)+g, o)
		a8 = base.I32_rotl(a3+bL+(a7^(a5^a6))+g, n)
		a9 = base.I32_rotl(a5+bR+(a7^a6^a8)+g, a4)
		ba = base.I32_rotl(bE+a6+(a8^a7^a9)+g, j)
		bb = base.I32_rotl(a7+bP+(a8^a9^ba)+g, o)
		bc = base.I32_rotl(a8+bM+(bb^(a9^ba))+g, n)
		bd = base.I32_rotl(a9+bS+(bb^ba^bc)+g, a4)
		be = base.I32_rotl(bD+ba+(bc^bb^bd)+g, j)
		b8 = bC + be
		*(*int32)(unsafe.Add(a, uint32(l1))) = b8
		bV = base.I32_rotl(bb+bN+(bc^bd^be)+g, o)
		b9 = bV + ap
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b9
		ca = base.I32_rotl(bc+bK+(bd^be^bV)+g, n)
		cb = ca + I
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cb
		cc = base.I32_rotl(bd+bQ+(bV^be^ca)+g, a4) + q
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cc
		cd = b6 - 1
		if cd != 0 {
			c = c - -64
			b6 = cd
			q = cc
			I = cb
			ap = b9
			bC = b8
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	m.StepsLeft = h - 1
	Fn6424(m, r, 64)
	a = m.M
	h = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		m.StepsLeft = h
		return 0
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cr
	m.StepsLeft = h
	return 1
}
func Fn11292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, e, u, Q, c, v, w, R, S, x, y, l, z, h int32
	var i, A, T, U, B, V, W, C, X, Y, D, E, n, o, p, Z int32
	var d, F, G, aa, ab, H, I, q, J, j, k, K, ac, ad, L, ae int32
	var af, N, ag, ah, O, P, f, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto c
	}
	n = l1
	o = l2
d:
	p = o & -8
	if p != 0 {
		goto e
	}
a:
	f = o & 7
	if f == 0 {
		goto f
	}
	if f == 0 {
		r = f
		goto b
	}
	base.MemoryCopy(m, l0+4, n+p, f)
	r = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
f:
	m.StepsLeft = b
	return 1
c:
	s = l0 + 4
	t = s + g
	e = 8 - g
	if uint32(l2) < uint32(e) {
		goto g
	}
	if e != 0 {
		goto h
	}
i:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	Q = m.G0
	c = Q - 144
	m.G0 = c
	v = l0 + 20
	w = l0 + 12
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	x = R
	y = S
	l = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = s + l
	h = *(*int32)(unsafe.Add(a, uint32(z+4)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 159
	T = x&A | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
	U = y&A | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	m.StepsLeft = b - 1
	Fn9291(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9292(m, w, c)
	a = m.M
	b = m.StepsLeft
	B = 1
	m.StepsLeft = b - 1
	Fn9293(m, c+136, c, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9291(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9292(m, v, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9293(m, c+128, c, B)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h ^ V
	W = *(*int32)(unsafe.Add(a, uint32(c)+128))
	C = i ^ W
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	X = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h ^ X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+136))
	D = i ^ Y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	E = l + 8
	if uint32(E) < 8 {
		x = C
		y = D
		l = E
		goto j
	}
	m.G0 = c + 144
	n = l1 + e
	o = l2 - e
	goto d
g:
	if l2 != 0 {
		goto k
	}
l:
	r = l2 + g
	goto b
k:
	base.MemoryCopy(m, t, l1, l2)
	goto l
h:
	base.MemoryCopy(m, t, l1, e)
	goto i
e:
	Z = m.G0
	d = Z - 144
	m.G0 = d
	F = l0 + 20
	G = l0 + 12
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	H = aa
	I = ab
	q = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = n + q
	j = *(*int32)(unsafe.Add(a, uint32(J+4)))
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 159
	ac = H&K | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ac)
	ad = I&K | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = j
	m.StepsLeft = b - 1
	Fn9291(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9292(m, G, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	m.StepsLeft = b - 1
	Fn9293(m, d+136, d, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9291(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9292(m, F, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9293(m, d+128, d, L)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j ^ ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+128))
	N = k ^ af
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	ag = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j ^ ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+136))
	O = k ^ ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	P = q + 8
	if uint32(P) < uint32(p) {
		H = N
		I = O
		q = P
		goto m
	}
	m.G0 = d + 144
	goto a
	goto a
}
func Fn11448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn11446(m, e, d, b, l0+128, l0+32, l0+256, l0+384, int32(uint32(p)>>(uint(h)%32))&h)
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
		Fn11446(m, n, l, g, l0+128, l0+32, l0+256, l0+384, int32(uint32(q)>>(uint(o)%32))&o)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, e, f, g, c, r, j, k, l, n, o, p, h, s, q int32
	var t int32
	d = l0 + 128
	i = *(*int32)(unsafe.Add(b, uint32(l0)+256))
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
				c = 1073741824
				r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
				j = 1
				m.StepsLeft = a - 1
				Fn9297(m, f, e, c, d, l0+32, int32(uint32(r)>>(uint(j)%32))&j)
				b = m.M
				a = m.StepsLeft
				k = e + c
				l = f + c
				n = g - c
				if g < c {
					e = k
					f = l
					g = n
					continue
				}
				break
				break
			}
			o = k
			p = l
			h = n
		} else {
			o = l1
			p = l2
			h = l3
		}
		if h != 0 {
			s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			q = 1
			m.StepsLeft = a - 1
			Fn9297(m, p, o, h, d, l0+32, int32(uint32(s)>>(uint(q)%32))&q)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, d, l0+32)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn11521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, n, f, o, g, p, h, q, r, i, s, t int32
	var u, j, v int32
	m.StepsLeft = a - 1
	c = Fn11760(m, 116, 9076941, 0)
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
	Fn11514(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8416358)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 15, 524303, j, j)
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
	d = Fn11771(m)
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
	e = Fn11771(m)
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
	f = Fn11771(m)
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
	g = Fn6266(m, l2, 7347, 7343)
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
	h = Fn6311(m, l0)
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
	Fn11514(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11578(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn11774(m, 57628796, 7408)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[73]))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[74]))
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
	Fn11763(m, c, 9076941, 0)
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
func Fn11641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, aK, e, S, aL, v, aM, w, T, aN, U, V, f, n, o int32
	var p, W, x, X, y, Y, z, A, B, Z, g, aO, l, C, aP, aQ int32
	var aa, aR, aS, D, aT, ab, aU, ac, ad, ae, q, af, ag, ah, ai, r int32
	var i, aj, ak, al, am, E, h, aV, F, aW, aX, aY, aZ, G, H, I int32
	var J, a0, an, ao, ap, s, aq, ar, as, at, au, t, j, av, aw, ax int32
	var ay, K, d, a1, L, a2, a3, a4, a5, N, O, P, k, a6, a7, Q int32
	var a8, a9, ba, az, bb, aA, bc, aB, aC, u, aD, aE, aF, aG, bd, aH int32
	var be, aI, bf, aJ int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	R = Fn8593(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if R <= 0 {
		goto h
	}
	e = R << 3
	S = 0
	if l0 == S {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = aL
j:
	if v == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = aM & 983047
l:
	if w == 2 {
		goto m
	}
	T = S
n:
	if l3|base.B2i32(uint32(w-3) < 4294967294) == 0 {
		goto o
	}
	U = 0
	if base.B2i32(l1 == U)|base.B2i32(c == U) != 0 {
		u = -1
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto p
	}
	if e == 128 {
		goto q
	}
	if e == 192 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(V&f, n) | base.I32_rotr(V, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = base.I32_rotr(W&f, n) | base.I32_rotr(W, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_rotr(X&f, n) | base.I32_rotr(X, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = base.I32_rotr(Y&f, n) | base.I32_rotr(Y, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if e == 128 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	af = 8
	ag = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ae&q, af) | base.I32_rotr(ae, ag)&q
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = base.I32_rotr(ah&q, af) | base.I32_rotr(ah, ag)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	if e == 192 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	aq = 8
	ar = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ap&s, aq) | base.I32_rotr(ap, ar)&s
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	at = base.I32_rotr(as&s, aq) | base.I32_rotr(as, ar)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	au = 0
	if e != 256 {
		u = au
		goto b
	}
	t = -192
	j = at
	av = x
	aw = y
	ax = p
	ay = z
	K = 10911104
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&L)+uint32(_consts[75]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&L)+uint32(_consts[76]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&L)+uint32(_consts[77]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[78]))))
	N = a1 ^ (a2 ^ (a3<<24 ^ ax ^ a4<<16 ^ a5<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = N
	O = av ^ N
	*(*int32)(unsafe.Add(a, uint32(d+228))) = O
	P = O ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+232))) = P
	k = P ^ ay
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		u = au
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[75]))))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	Q = 1020
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&Q)+uint32(_consts[76]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&Q)+uint32(_consts[77]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&Q)+uint32(_consts[78]))))
	az = a6 ^ (a7 ^ a8<<24 ^ a9<<16 ^ ba<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = az
	bb = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aA = bb ^ az
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aA
	bc = *(*int32)(unsafe.Add(a, uint32(d+216)))
	aB = bc ^ aA
	*(*int32)(unsafe.Add(a, uint32(d+248))) = aB
	aC = j ^ aB
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aC
	t = t + 32
	j = aC
	av = O
	aw = P
	ax = N
	ay = k
	K = K + 4
	goto u
d:
	m.StepsLeft = b
	return aJ
a:
	m.StepsLeft = b
	return 0
h:
	aG = 130
v:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aH = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, aH, 8403004)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, aG, aI, aI)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aJ = aH
	goto d
i:
	v = 0
	goto j
k:
	w = 0
	goto l
m:
	T = 4200
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aE
	if 0 <= aF {
		aJ = 1
		goto d
	}
	aG = 143
	goto v
o:
	m.StepsLeft = b - 1
	aN = Fn8945(m, l1, e, c)
	a = m.M
	b = m.StepsLeft
	aE = 4199
	aF = aN
	goto e
f:
	aE = 4198
	aF = aD
	goto e
b:
	aD = u
	goto f
p:
	aD = -2
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto c
g:
	u = 0
	goto b
s:
	A = 10911104
	B = -160
	Z = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + B
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	C = 1020
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&C)+uint32(_consts[76]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&C)+uint32(_consts[77]))))
	aa = 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[78]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&C)+uint32(_consts[75]))))
	D = aO ^ (aP<<24 ^ Z ^ aQ<<(uint(aa)%32) ^ aR<<8 ^ aS)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = D
	aT = *(*int32)(unsafe.Add(a, uint32(g+164)))
	ab = aT ^ D
	*(*int32)(unsafe.Add(a, uint32(g+180))) = ab
	aU = *(*int32)(unsafe.Add(a, uint32(g+168)))
	ac = aU ^ ab
	*(*int32)(unsafe.Add(a, uint32(g+184))) = ac
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ ac
	ad = B + aa
	if ad != 0 {
		A = A + 4
		B = ad
		Z = D
		goto w
	}
	goto g
t:
	r = -168
	i = ai
	aj = x
	ak = y
	al = p
	am = z
	E = 10911104
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&F)+uint32(_consts[75]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&F)+uint32(_consts[76]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&F)+uint32(_consts[77]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[78]))))
	G = aV ^ (aW ^ (aX<<24 ^ al ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = G
	H = aj ^ G
	*(*int32)(unsafe.Add(a, uint32(h+196))) = H
	I = H ^ ak
	*(*int32)(unsafe.Add(a, uint32(h+200))) = I
	J = I ^ am
	*(*int32)(unsafe.Add(a, uint32(h+204))) = J
	if r == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+184)))
	an = a0 ^ J
	*(*int32)(unsafe.Add(a, uint32(h+208))) = an
	ao = i ^ an
	*(*int32)(unsafe.Add(a, uint32(h+212))) = ao
	r = r + 24
	i = ao
	aj = H
	ak = I
	al = G
	am = J
	E = E + 4
	goto x
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Q, aC, e, R, S, f, o, p, q, T, v, U, w, V, x int32
	var y, z, W, g, aD, n, A, aE, aF, X, aG, aH, B, aI, Y, aJ int32
	var Z, aa, ab, r, ac, ad, ae, af, s, i, ag, ah, ai, aj, C, h int32
	var aK, D, aL, aM, aN, aO, E, F, G, H, aP, ak, al, am, t, an int32
	var ao, ap, aq, u, j, ar, as, at, au, I, d, aQ, J, aR, aS, aT int32
	var aU, K, L, N, k, aV, aW, O, aX, aY, aZ, av, a0, aw, a1, ax int32
	var ay, l, a2, a3, az, a4, a5, aA, a6, a7, aB, a8 int32
	var P int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		goto c
	}
	if l1 != 0 {
		goto g
	}
h:
	if l2 == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	aA = 15 - a5
	if aA != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 1
c:
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8403070)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 130, aB, aB)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Q = Fn8593(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if Q <= 0 {
		goto k
	}
	e = Q << 3
	R = 0
	if base.B2i32(l1 == R)|base.B2i32(c == R) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto d
	}
	if e == 128 {
		goto l
	}
	if e == 192 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	o = 8
	p = 24
	q = base.I32_rotr(S&f, o) | base.I32_rotr(S, p)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(T&f, o) | base.I32_rotr(T, p)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(U&f, o) | base.I32_rotr(U, p)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(V&f, o) | base.I32_rotr(V, p)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if e == 128 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 16711935
	ac = 8
	ad = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ab&r, ac) | base.I32_rotr(ab, ad)&r
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = base.I32_rotr(ae&r, ac) | base.I32_rotr(ae, ad)&r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	if e == 192 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 16711935
	an = 8
	ao = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(am&t, an) | base.I32_rotr(am, ao)&t
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = base.I32_rotr(ap&t, an) | base.I32_rotr(ap, ao)&t
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq
	if e != 256 {
		goto b
	}
	u = -192
	j = aq
	ar = v
	as = w
	at = q
	au = x
	I = 10911104
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = u + c
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[75]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[76]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[77]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[78]))))
	K = aQ ^ (aR ^ (aS<<24 ^ at ^ aT<<16 ^ aU<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = ar ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ au
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if u == 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[75]))))
	aW = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[76]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[77]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[78]))))
	av = aV ^ (aW ^ aX<<24 ^ aY<<16 ^ aZ<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = av
	a0 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aw = a0 ^ av
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aw
	a1 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	ax = a1 ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+248))) = ax
	ay = j ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+252))) = ay
	u = u + 32
	j = ay
	ar = L
	as = N
	at = K
	au = k
	I = I + 4
	goto p
a:
	m.StepsLeft = b
	return 0
d:
	l = c + 280
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = P
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 4198
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = P
	az = 56
	a4 = (a3-1)&7 | (a2<<2+az)&az
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 0
	goto h
b:
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto e
f:
	goto b
n:
	y = 10911104
	z = -160
	W = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + z
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	n = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>14)&A)+uint32(_consts[76]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&A)+uint32(_consts[77]))))
	X = 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[78]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>22)&A)+uint32(_consts[75]))))
	B = aD ^ (aE<<24 ^ W ^ aF<<(uint(X)%32) ^ aG<<8 ^ aH)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aI = *(*int32)(unsafe.Add(a, uint32(g+164)))
	Y = aI ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = Y
	aJ = *(*int32)(unsafe.Add(a, uint32(g+168)))
	Z = aJ ^ Y
	*(*int32)(unsafe.Add(a, uint32(g+184))) = Z
	*(*int32)(unsafe.Add(a, uint32(g+188))) = n ^ Z
	aa = z + X
	if aa != 0 {
		y = y + 4
		z = aa
		W = B
		goto q
	}
	goto f
o:
	s = -168
	i = af
	ag = v
	ah = w
	ai = q
	aj = x
	C = 10911104
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = s + c
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[75]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[76]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[77]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[78]))))
	E = aK ^ (aL ^ (aM<<24 ^ ai ^ aN<<16 ^ aO<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = ag ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ ah
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if s == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ak = aP ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = ak
	al = i ^ ak
	*(*int32)(unsafe.Add(a, uint32(h+212))) = al
	s = s + 24
	i = al
	ag = F
	ah = G
	ai = E
	aj = H
	C = C + 4
	goto r
i:
	base.MemoryCopy(m, l0+32, l2, aA)
	goto j
}
func Fn11852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, h, n, o, p, e, q, f, c, r, i, s, t, j, u int32
	var v, w, g, x, y, z, d int32
	_ = y
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if k <= 0 {
		d = 1
		goto a
	}
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = b - 1
	e = Fn6342(m, h, n+o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e <= 0 {
		d = e
		goto a
	}
	f = l1 + 52
	c = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	i = r - c
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i <= 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = s + c
	if l0 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = b - 1
	g = Fn6342(m, j, u+v, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 < g {
		c = g
		goto f
	}
	d = g
a:
	m.StepsLeft = b
	return d
d:
	h = 0
	goto e
b:
	m.StepsLeft = b
	return 0
g:
	if l2 != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	d = c
	goto a
h:
	j = 0
	goto i
j:
	m.StepsLeft = b - 1
	y = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+48, f, l1+60)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, e, r, s, f, t, g, u, d, v, w, h, x, i, y int32
	var j, z, k, A, B, C, D, E, l, n, F, G, H, o, I, p int32
	_ = v
	q = m.G0
	c = q - 16
	m.G0 = c
	e = c + 12
	if e != 0 {
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn6585(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6354(m, l1, 520)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8410084)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 131, o, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return p
b:
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(e))) = r
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	d = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn6345(m, d, 120, 0, c+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	i = x
i:
	y = *(*int32)(unsafe.Add(b, uint32(i)))
	if f != y {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn8466(m, l0, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
	goto f
l:
	if d == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)+44))
	l = E
n:
	m.StepsLeft = a - 1
	n = Fn6354(m, l, 520)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto g
	}
	goto e
h:
	i = 0
	goto i
j:
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	k = z
p:
	A = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if f != A {
		goto l
	}
	goto k
o:
	k = 0
	goto p
m:
	l = 0
	goto n
}
func Fn12027(m *base.Module, l0 int32, l1 int32) {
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
	f = 8994305
f:
	m.StepsLeft = b - 1
	c = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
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
	Fn691(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	n = Fn526(m, l, 8753136, 0)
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
func Fn12076(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var h, a, i, j, k, e, d, f, l, n, g, o, p int32
	h = m.G0
	a = h - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 9076941
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	m.StepsLeft = c - 1
	j = Fn730(m, i, 9025851, a)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	d = 0
	f = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if base.B2i32(e == d)|base.B2i32(d <= f) == d {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	m.StepsLeft = c - 1
	g = Fn11840(m, n, 0, e, f, 1)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn12019(m, l1, g, 1)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn700(m, 2, 8645620, 0)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn12263(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn24556(m, c-1)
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
	z = Fn24556(m, d)
	b = m.M
	a = m.StepsLeft
	l = d + z&1073741823 + 1
	if j-k == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	A = Fn24556(m, l)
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
func Fn12284(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, f, l, n, g, o, p, q, h, r, i, s, t int32
	var e int32
	var u int64
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d != 0 {
		goto e
	}
	i = 21
	m.StepsLeft = a - 1
	Fn12226(m, i, 8445870, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8942526
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 94981
	*(*int32)(unsafe.Add(b, uint32(c))) = 8679660
	m.StepsLeft = a - 1
	Fn12226(m, 21, 8820247, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	e = 0
	goto b
e:
	u = *(*int64)(unsafe.Add(b, uint32(l0)+136))
	if 0 < u {
		goto f
	}
g:
	m.StepsLeft = a - 1
	f = Fn12288(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12229(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	p = Fn12289(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = p
i:
	m.StepsLeft = a - 1
	Fn12302(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = h
	goto b
f:
	m.StepsLeft = a - 1
	Fn12287(m, d, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
h:
	g = 0
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+83)))
	if o == g {
		h = g
		goto i
	}
	goto c
	goto c
}
func Fn12300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, g, h, q, c, i, j, r, s, t, u, d, k, l int32
	var n, v, w, x, o int32
	e = 11117040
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
	Fn12298(m, g, h)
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
	t = Fn12244(m, c, 1)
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
	w = Fn12289(m, k, l)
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
func Fn12441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, n, o, g, p, h, d, c, q, i, r, j, s, t, u int32
	var k, v, w, l int32
	_ = s
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 3 <= uint32(e) {
		goto c
	}
	g = e
d:
	if g&255 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if h != 0 {
		goto f
	}
g:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	j = r & -33
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(j)
	k = j
h:
	if k&1 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn12439(m, l0, l1, l2, l3, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = v
j:
	m.StepsLeft = a
	return l
c:
	m.StepsLeft = a - 1
	f = Fn12442(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		l = f
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = o
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 4
b:
	m.StepsLeft = a - 1
	s = Fn12337(m, c, d, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	k = u
	goto h
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	c = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != c {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if i != 0 {
		c = i
		goto k
	}
	goto g
l:
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if q == d {
		goto b
	}
	goto m
i:
	m.StepsLeft = a
	return 8
}
func Fn12571(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	_, _ = o, q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(c) <= uint32(l1) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if !(uint32(l1) < uint32(f)) {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		*(*int32)(unsafe.Add(a, uint32(l1))) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
		m.StepsLeft = b
		return
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if h != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn12231(m, l0, l1)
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
e:
	j = *(*int32)(unsafe.Add(a, _consts[80]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[82]))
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
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 57636660
	p = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = p - l
	q = 57636696
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = r - 1
	goto h
}
func Fn12627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, e, n, f, g, o, p, q, r, s, t int32
	var u, h int32
	m.StepsLeft = b - 1
	d = Fn12621(m, l0)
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
	g = Fn12636(m, l0, base.I32_rotr(e, int32(24))&f|base.I32_rotr(e&f, int32(8)))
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
func Fn12756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, k, l, n, o, p int32
	var q, r, s, f int64
	g = m.G0
	c = g - 32
	m.G0 = c
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if uint64(q) <= uint64(r+base.I64_extend_i32_s(l0)) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	if 0 < l0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	p = Fn24556(m, o+base.I32_wrap_i64(f))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(p) + f
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	h = Fn12755(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	goto c
a:
	m.StepsLeft = b
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(d)
	e = j + base.I32_wrap_i64(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn12240(m, c+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(n)
	goto e
}
func Fn12820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, e, l, n, o, p, f, d, q, r, s, t int32
	var g, u int64
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l <= e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	f = l1 + e<<4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f+8))) = g
	*(*int64)(unsafe.Add(a, uint32(f+16))) = g
	d = l1
b:
	if base.B2i32(l3 == 0)&base.B2i32(l4 == -1) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+201)))
	if r != 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_rotl(u, int64(32))
	m.StepsLeft = b - 1
	Fn12290(m, l0, 9015146, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn12791(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn12798(m, i, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		d = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	o = Fn12867(m, n, l1, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn12966(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12232(m, f, d)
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
	s = Fn12856(m, e, l1, h, h)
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
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 7825
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 7826
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+24)) = uint16(k)
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	l = Fn12416(m, c+4, l1)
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
	q = Fn13012(m, l0, l1, l2)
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
	Fn12836(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, k, f, e, l, n, o, g, p, d, q, r, s int32
	var t int32
	_ = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i+l1<<4)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	f = k + 1
	e = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if l <= e {
		goto c
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e + g
	p = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = p + e*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 101
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn12855(m, q, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l1 == 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn12855(m, s, 1, 0, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	n = Fn12430(m, c, 101, l1, 1, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
}
func Fn13026(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var j, c, f, n, g, k, o, h, e, i, l, p, q, b, r int32
	j = 0
	c = l0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 2 <= uint32(f-173) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c = r
	goto b
d:
	m.StepsLeft = d
	return b
c:
	if f == 176 {
		goto e
	}
	g = f
f:
	switch g - 154 {
	case 0, 1, 2:
		b = j
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	case 14:
		goto h
	default:
	}
	if g == 118 {
		b = j
		goto a
	}
g:
	b = 1
a:
	goto d
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g = n
	goto f
h:
	k = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if o&32 != 0 {
		b = k
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if h == 0 {
		b = k
		goto a
	}
	e = 0
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if i < e {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l == 0 {
		b = e
		goto a
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(h)+34)))
	if p <= i {
		b = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l+i*12)+4)))
	m.StepsLeft = d
	return base.B2i32(q&15 == 0)
}
func Fn13035(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn12251(m, l0, base.I64_extend_i32_u(q<<2+4))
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
	s = Fn24556(m, g)
	b = m.M
	a = m.StepsLeft
	h = s + 1
	p = base.I64_extend_i32_u(h)
	if l0 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	v = Fn12237(m, p)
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
	t = Fn12251(m, l0, p)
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
func Fn13127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, u, o, p, f, q, r, c, d, g, h, v, s, e, i, w int32
	var t, j, k, l, x int32
	n = 0
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if u != 118 {
	} else {
		o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
		p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
		if p != 0 {
			f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+20)))
			if f != 0 {
				q = 95
			} else {
				q = 63
			}
			if f != 0 {
				r = 37
			} else {
				r = 42
			}
			c = o
			d = p
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = c + 1
				if f|base.B2i32(d != 91) == 0 {
					v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
					if v != 0 {
						s = c + 2
					} else {
						s = h
					}
					e = s
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						i = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
						if base.B2i32(i == 0)|base.B2i32(i == 93) != 0 {
							t = e
							j = i
							k = g
							break
						}
						e = e + 1
						continue
						break
					}
				} else {
					w = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
					t = h
					j = w
					k = g + base.B2i32(d != r)&base.B2i32(d != q)
				}
				if j != 0 {
					c = t
					d = j
					g = k
					continue
				}
				break
				break
			}
			l = k
		} else {
			l = n
		}
		x = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		if l <= x {
		} else {
			*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn13199(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, k, l, n, c, o, d, p, q, r, s int32
	var g, h, i, e float64
	var t int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = n
c:
	if c == 0 {
		e = float64(0)
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if o != 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+16))
	e = base.F64_convert_i64_s(t)
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if p&144 != 0 {
		goto e
	}
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(r)
f:
	if base.F64_eq(e, e) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	k = Fn12387(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
i:
	m.StepsLeft = b
	return
d:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if uint64(base.I64_reinterpret_f64(h)&9223372036854775807) < 9218868437227405312 {
		goto j
	}
	i = g
k:
	e = i
	goto a
j:
	i = base.F64_add(g, h)
	goto k
e:
	m.StepsLeft = b - 1
	Fn12295(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	goto f
g:
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(s)
	*(*float64)(unsafe.Add(a, uint32(d))) = e
	goto h
}
func Fn13240(m *base.Module, l0 int32) {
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
	k = Fn12387(m, l0, 24)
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
	Fn12295(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto i
g:
	m.StepsLeft = b - 1
	Fn12295(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn13257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, A, B, C, D, f, k, E, F, l, G, H, d, g, h int32
	var n, I, J, K, o, p, L, q, r, N, s, O, P, Q, R, S int32
	var t, u, T, U, i, V, W, X, j, Y, Z, aa int32
	var e, v, w, x, ab, y int64
	var ac float64
	z = m.G0
	b = z - 48
	m.G0 = b
	m.StepsLeft = c - 1
	A = Fn13255(m, l0, l1, l2, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if D == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l-10000) < 4294952583 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = G
	g = l
	h = H
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if n&1 == 0 {
		goto g
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	I = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(I)
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if U&4 != 0 {
		goto i
	}
	ab = base.I64_div_s(x, int64(1000))
	y = ab - 210866760000
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if Y&144 != 0 {
		goto j
	}
	aa = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(j))) = y
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
b:
	goto h
g:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(J)
	K = base.B2i32(d < 3)
	if d < 3 {
		goto k
	}
	o = d
l:
	p = 306001
	L = base.I32_div_s(o*p+p, int32(10000))
	q = g - K
	r = 100
	N = base.I32_div_u_s(q*36525+172251900, r)
	s = (q + 4800) & 65535
	O = base.I32_div_u_s(s, r)
	P = base.I32_div_u_s(s, int32(400))
	v = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(h+L+N-O+P+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+32))
	w = base.I64_extend_i32_s(R*60000+S*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ac, float64(1000)), float64(0.5))) + v)
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto b
	}
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	T = n&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b))) = w - base.I64_extend_i32_s(t*60000)
	goto b
e:
	f = 1
	k = 2000
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if E == 0 {
		d = f
		g = k
		h = f
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 24 {
		d = f
		g = k
		h = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = f
	g = k
	h = 2
	goto d
k:
	o = d + 12
	goto l
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if V&144 != 0 {
		goto m
	}
n:
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(X)
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_div(base.F64_convert_i64_s(x-210866760000000), float64(1000))
	goto a
m:
	m.StepsLeft = c - 1
	Fn12295(m, i)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto n
j:
	m.StepsLeft = c - 1
	Fn12293(m, j, y)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn13287(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn13277(m, l0, l1, l2, 2)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = 8740244
	m.StepsLeft = a - 1
	d = Fn12256(m, 8472579, c)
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
	i = Fn12294(m, h, d, -1, e, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[80]))
	if k != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(b, _consts[82]))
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
	l = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 57636660
	q = *(*int32)(unsafe.Add(b, _consts[83]))
	*(*int32)(unsafe.Add(b, _consts[83])) = q - n
	r = 57636696
	s = *(*int32)(unsafe.Add(b, _consts[84]))
	*(*int32)(unsafe.Add(b, _consts[84])) = s - 1
	goto e
}
func Fn13290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, h, i, j, b, f, k, l, n, o, p, q int32
	var d, r int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = j
d:
	if b != 0 {
		goto e
	}
f:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	h = Fn12387(m, l0, 128)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
b:
	m.StepsLeft = c
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto g
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(d) < 2 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(r) <= uint64(d) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d + 1
	o = 44
	*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(d)))) = uint8(o)
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	Fn13275(m, b, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto f
g:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	l = 23296
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	goto a
h:
	m.StepsLeft = c - 1
	Fn12757(m, b, 44)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, j, k, e, l, n, o, f, g, h, p, q, r, i, s int32
	d = l1 - 8
	if l2 == 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+52))
	f = l + n&(o-1)<<2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = g + 16
	if d != g {
		f = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q - 1
	m.StepsLeft = b - 1
	Fn13313(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 20
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	m.StepsLeft = b
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(j) <= uint32(k) {
		goto e
	}
	goto b
d:
	m.StepsLeft = b
	return
}
func Fn13327(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, f, g, l, n, h, o, c, d, p, i, q, r int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e-68)))
	if f == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e-72))))
	if n == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(b, _consts[32]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m)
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
	g = 0
	m.StepsLeft = a - 1
	Fn4525(m, g, 8772038, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	h = Fn12301(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn24556(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5034(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(q)
	m.StepsLeft = a
	return
e:
	base.MemoryCopy(m, i, h, c)
	goto f
}
func Fn13350(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, f, r, s, g, t, e, h, i, u, v, w int32
	var x, j, y, k, z, A, l, B, n, C, D, E int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 12
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto d
	}
e:
	g = 0
	m.StepsLeft = b - 1
	Fn4525(m, g, 8772038, g)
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
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	e = d - 16
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn12281(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if s != 0 {
		goto f
	}
	goto e
g:
	i = 0
	m.StepsLeft = b - 1
	Fn4525(m, i, 8771878, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y
j:
	m.StepsLeft = b - 1
	z = Fn12469(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B
l:
	m.StepsLeft = b - 1
	C = Fn12301(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn13319(m, x, z, 8522565, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	k = 0
	goto j
k:
	n = 0
	goto l
}
func Fn13439(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn730(m, n, 8807527, c)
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
	f = *(*int32)(unsafe.Add(a, _consts[85]))
	if f == 0 {
		goto f
	}
	h = f
g:
	i = 0
	m.StepsLeft = b - 1
	d = Fn13419(m, i, r, 8808683, e, i, h)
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
	g = Fn3217(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = g
	h = g
	goto g
h:
	m.StepsLeft = b - 1
	u = Fn3198(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn3174(m, d, 3)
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
func Fn13470(m *base.Module, l0 int32) {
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
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8782902
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8431398
	m.StepsLeft = a - 1
	Fn1420(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8975474
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8546087
	m.StepsLeft = a - 1
	Fn1420(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8675925
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8543435
	m.StepsLeft = a - 1
	Fn1420(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8949273
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8594711
	m.StepsLeft = a - 1
	Fn1420(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8949273
	*(*int32)(unsafe.Add(b, uint32(c))) = 8594728
	m.StepsLeft = a - 1
	Fn1420(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1419(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1473(m, l0)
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
func Fn13526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, h, q, d, r, s, i int32
	var t, u, v, w, x, y, z int32
	_, _ = v, y
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn4440(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn4588(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l0 - 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto b
	}
	d = g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+92))
	m.StepsLeft = b - 1
	v = Fn4592(m, e, u, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	y = Fn4599(m, e, 8713578, 5, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	m.StepsLeft = b - 1
	h = Fn13493(m, o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	d = h
	goto c
d:
	i = 6
	goto e
}
func Fn13582(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, c, p, f, q, g, h, i, d, r, j, k, l, s int32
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
	Fn13574(m, f, l1, 751, l, l)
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
	Fn692(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn693(m, 1, c, c, c, c)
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = r - 9
	k = 0
	if base.B2i32(23 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&8388639 == k) == k {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
g:
	d = d + 1
	goto e
}
func Fn13655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, n, o, p, q, r, g, h, s, f, t, u, i, v int32
	var j, w, x, y, k, z, d int32
	l = m.G0
	c = l - 32
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn13652(m, l1, c+31)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	if o == 1 {
		goto c
	}
	g = l0 - 72
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn13654(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	if e < k {
		d = k
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0-48)))
	d = base.B2i32(uint32(e) < uint32(z))
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	Fn4526(m, q, l1, 3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	goto b
d:
	h = c + 8
	m.StepsLeft = a - 1
	Fn13653(m, g, h, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4741(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if u == 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(i))) = j
	if j != 0 {
		d = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4701(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn13657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, j, k, l, n, f, o, g, c, d, p, h, q, r, s int32
	var t int32
	i = m.G0
	e = i - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn5521(m, k, 8480689, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn13649(m, l, e+15)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	g = 9076941
d:
	m.StepsLeft = a - 1
	c = Fn24556(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5034(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	if r == 1 {
		goto g
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	g = f
	goto d
e:
	base.MemoryCopy(m, h, g, c)
	goto f
g:
	s = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, d, j, k, r, c, h, s, l, t, n, f, u, o, p int32
	var v, i, w, x, y, z, A, B, g, C, D int32
	e = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	c = r
b:
	h = 0
	if base.B2i32(c == h)|base.B2i32(l1 < h) == h {
		goto f
	}
	g = e
g:
	m.StepsLeft = b - 1
	Fn13682(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn13687(m, d+4, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		i = l
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch t - 9 {
	case 0, 4:
		goto i
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	A = Fn14706(m, c, i, w, x, y, d+12, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = A
		goto g
	}
a:
	m.StepsLeft = b
	return
i:
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto e
	}
	f = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o != 0 {
		f = o
		goto j
	}
e:
	p = 0
l:
	i = p
	goto d
k:
	p = f
	goto l
h:
	m.StepsLeft = b - 1
	Fn13688(m, l0, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13716(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, k, d, l, c, n, i, o, p, e, f, q, r, s, j int32
	var t, u, v, w, x, y int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	k = *(*int32)(unsafe.Add(b, uint32(g)+20))
	d = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h+k*24 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4618(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4986(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	i = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+20))
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = p
	f = o << 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4618(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = d + 24
	goto c
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if q == 13 {
		goto g
	}
h:
	j = 16
	e = e + j
	f = f - j
	goto e
g:
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn4986(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
}
func Fn13720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, j, k, g, l, n, h, i, o, f, e, p, q, r, s int32
	_ = r
	d = m.G0
	c = d + -64
	m.G0 = c
	j = 29550
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(j)
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	g = Fn905(m, d+-48|2, 30, 8420451, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(l4))) = n + 1
	h = d + -48
	i = g + 2
	m.StepsLeft = a - 1
	o = Fn4556(m, l1, h, i)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto b
	}
	f = g + 3
	m.StepsLeft = a - 1
	e = Fn5034(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn13714(m, l0, e, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	m.StepsLeft = a - 1
	r = Fn4598(m, l1, e, i, d+-16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c - -64
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, e, h, f)
	goto d
}
func Fn13749(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, c, i, j, k, d, l, n, o, p, f, q, g, r, s int32
	_, _, _ = j, n, r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 5 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(h)+80))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g != 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return
d:
	if e != 18 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	goto b
j:
	m.StepsLeft = b - 1
	Fn13742(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn13739(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn13742(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn13739(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	goto h
i:
	m.StepsLeft = b - 1
	r = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, o, p, q, r, e, f, d, s, g, t, h, i, u, j int32
	var k, v, w, x, l, y, z, A, B, C int32
	_ = B
	m.StepsLeft = a - 1
	c = Fn13761(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn13775(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if q == l0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if e != 37 {
		goto e
	}
	f = 0
f:
	if 36 < uint32(e) {
		goto g
	}
	d = e*40 + 11150464
h:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if 17 <= uint32(g) {
		goto i
	}
	h = d
j:
	m.StepsLeft = a - 1
	i = Fn13738(m, s, h, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
k:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = j
	k = 56
	v = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	w = Fn2629(m, c+k, l1+k, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	l = -64
	y = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	z = Fn2629(m, c-l, l1-l, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	B = Fn13763(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	j = r
	goto k
e:
	f = e
	goto f
g:
	d = f
	goto h
i:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	h = t
	goto j
}
func Fn13981(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, B, f, C, e, l, D, g, h, n, o, p, E, q, r int32
	var s, F, t, u, G, i, j, v, w, x, H, y, z, k, c int32
	d = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch A - 3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	c = 0
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(k == 46)|base.B2i32(k == 86)|base.B2i32(k == 188) != 0 {
		c = 1
		goto a
	}
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 16 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn13750(m, l0, 8656161, 8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if f == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if e == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l == 9 {
		goto g
	}
	t = e
	u = l
h:
	if u != 21 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	i = G
	j = 8619826
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[86]))))
	x = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[86]))))
	if base.B2i32(v == x)|base.B2i32(w != y) == x {
		goto j
	}
	if y == w {
		goto c
	}
	c = d
	goto a
f:
	m.StepsLeft = b
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	g = D
	h = 8619961
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[86]))))
	p = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[86]))))
	if base.B2i32(n == p)|base.B2i32(o != q) == p {
		goto l
	}
	if q == o {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+60))
	F = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = F
	goto h
l:
	r = 1
	g = g + r
	h = h + r
	goto k
j:
	z = 1
	i = i + z
	j = j + z
	goto i
}
func Fn14006(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[87]))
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
func Fn14007(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, g, l, d, n, o, p, h, q, e, r, s, t, u, v int32
	var w, i, x, j, f int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	i = Fn2399(m, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i != 0 {
		goto i
	}
	j = 2
j:
	f = j
b:
	m.StepsLeft = c
	return f
c:
	m.StepsLeft = c - 1
	g = Fn13729(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	m.StepsLeft = c - 1
	d = Fn13730(m, g, 256)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		f = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o | 1
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	h = Fn13729(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = c - 1
	e = Fn13730(m, h, 256)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if e != 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s | 2
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v | 4
	goto h
i:
	j = 0
	goto j
}
func Fn14030(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, d, i, n, b, o, f, j, p, g, q, r, k, l int32
	var s int64
	e = 0
	h = m.G0
	d = h + -64
	m.G0 = d
	if l0 == e {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	b = n
a:
	if b == 0 {
		goto b
	}
	f = h + -60
	j = 0
	base.MemoryFill(m, f, j, int32(60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	m.StepsLeft = c - 1
	g = Fn14023(m, l0, f)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = s
	if g != 0 {
		goto d
	}
e:
	l = -1
f:
	m.G0 = d - -64
	m.StepsLeft = c
	return l
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = e
	goto f
b:
	m.StepsLeft = c - 1
	Fn13624(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto e
	}
c:
	m.StepsLeft = c
	return 0
g:
	k = 6
	goto h
}
func Fn14216(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn730(m, k, 8527735, c+16)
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
	h = Fn14211(m, e, g, r, s)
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
	v = Fn14217(m, g, h, u)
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
	Fn4525(m, 0, 8841004, c)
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
func Fn14256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, d, j, k, A, B, f, l, C, D, g int32
	var n, E, F, o, p, q, G, e, h, i, H, I, J, K, r, s int32
	var t, u, L, N, O, P, Q int32
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	m.StepsLeft = b - 1
	y = Fn730(m, w, 8861267, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 11 {
		goto f
	}
	f = j
g:
	if f == 10 {
		goto h
	}
	g = f
i:
	if g == 9 {
		goto j
	}
	o = g
k:
	p = -1
	if o != 8 {
		h = p
		goto d
	}
	q = 8
	m.StepsLeft = b - 1
	G = Fn4751(m, d+16, q, 8746911, q)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		h = p
		goto d
	}
	e = 4
c:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = e
	h = 0
d:
	if h != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn14258(m, l0, l1, O, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	k = 11
	m.StepsLeft = b - 1
	A = Fn4751(m, d+16, k, 8597252, k)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		e = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = B
	goto g
h:
	l = 10
	m.StepsLeft = b - 1
	C = Fn4751(m, d+16, l, 8597241, l)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		e = 2
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = D
	goto i
j:
	n = 9
	m.StepsLeft = b - 1
	E = Fn4751(m, d+16, n, 8747237, n)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		e = 3
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = F
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if H == 0 {
		goto m
	}
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(i-r)))
	if s != 0 {
		goto n
	}
e:
	u = 11323640
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	m.StepsLeft = b - 1
	Fn13624(m, r, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8841004, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto o
	}
	goto e
	goto e
}
func Fn14257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var B, C, D, d, e, f, g, V, W, E, F, h, X, i, G, H int32
	var j, k, l, n, Y, Z, I, J, o, aa, p, K, L, q, r, s int32
	var t, ab, ac, N, O, u, ad, P, Q, R, S, v, w, x, y, ae int32
	var af, T, U, z, c, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 11 {
		goto g
	}
	i = B
h:
	if i == 10 {
		goto i
	}
	p = i
j:
	if p == 9 {
		goto k
	}
	P = p
l:
	Q = -1
	if P != 8 {
		A = Q
		goto b
	}
	R = l1 + 16
	S = 8746911
	if R == S {
		goto m
	}
	v = R
	w = S
	x = 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto o
	}
	y = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[51]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[51]))))
	if T == U {
		v = v + y
		w = w + y
		x = x - y
		goto n
	}
	z = T - U
c:
	if z != 0 {
		A = Q
		goto b
	}
	c = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	A = 0
b:
	m.StepsLeft = b
	return A
g:
	C = l1 + 16
	D = 8597252
	if C == D {
		goto p
	}
	d = C
	e = D
	f = 11
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto r
	}
	g = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[51]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[51]))))
	if E == F {
		d = d + g
		e = e + g
		f = f - g
		goto q
	}
	h = E - F
d:
	if h == 0 {
		c = 1
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = X
	goto h
p:
	h = 0
	goto d
r:
	h = 0
	goto d
i:
	G = l1 + 16
	H = 8597241
	if G == H {
		goto s
	}
	j = G
	k = H
	l = 10
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto u
	}
	n = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[51]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[51]))))
	if I == J {
		j = j + n
		k = k + n
		l = l - n
		goto t
	}
	o = I - J
e:
	if o == 0 {
		c = 2
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = aa
	goto j
s:
	o = 0
	goto e
u:
	o = 0
	goto e
k:
	K = l1 + 16
	L = 8747237
	if K == L {
		goto v
	}
	q = K
	r = L
	s = 9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto x
	}
	t = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[51]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[51]))))
	if N == O {
		q = q + t
		r = r + t
		s = s - t
		goto w
	}
	u = N - O
f:
	if u == 0 {
		c = 3
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = ad
	goto l
v:
	u = 0
	goto f
x:
	u = 0
	goto f
m:
	z = 0
	goto c
o:
	z = 0
	goto c
}
func Fn14258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, e, f, n, o, p, g, h, i, q, r, s, t, j int32
	var k, u, v int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = g - 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	k = Fn14259(m, l2, t, e, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k == 0 {
		goto e
	}
	if 4294967293 < uint32(k) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14662(m, j, l1, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8841004, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8841004, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn14335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, n, c, o, i, j, g, d, e, p, k, l int32
	f = 0
	if l0 == f {
		c = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	c = n
b:
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(18 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&262150 == 0) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn24556(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5034(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b - 1
	Fn13624(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, k, g, d)
	goto f
}
func Fn14404(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, g, q, r, s, t, h, u, v, d int32
	var e, i, w, f, x, y int32
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	m.StepsLeft = a - 1
	l = Fn730(m, k, 8466399, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = 0
	m.StepsLeft = a - 1
	q = Fn24865(m, p, g, g)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+28))
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	h = Fn5460(m, 0, s, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	d = o - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	f = w
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn6235(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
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
	m.StepsLeft = a - 1
	Fn13624(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn13624(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn6239(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, d, n, e, o, f, p, q, g, r, h, s int32
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 20
	m.StepsLeft = a - 1
	k = Fn730(m, j, 8617482, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if d == 0 {
		goto c
	}
	if d < 0 {
		goto d
	}
	f = l0 + 16
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	g = Fn14467(m, f, l2, p, d, q, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != -1 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a - 1
	Fn14470(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	Fn705(m, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	m.StepsLeft = a - 1
	Fn24281(m, e, 2, 8645579, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	h = g
	goto f
}
func Fn14551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, r, j, s, e, g, t, h, f, k, l, n, u, o, p int32
	var v, d, i, w, x, y, z, A, B, C, D, E, F, G, H int32
	m.StepsLeft = a - 1
	c = Fn14552(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	e = l1 - 1
	m.StepsLeft = a - 1
	g = Fn14526(m, l0, e, l2, c+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	if l0 == h {
		d = h
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f <= 0 {
		d = h
		goto c
	}
	k = 1
	l = f - k
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != k {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = o
	p = n + l<<2
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	d = v
c:
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	A = Fn24556(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn14528(m, c, z, l0, g, e, i, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5575(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14527(m, c, g, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	F = Fn5595(m, 9076941)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5577(m, l0, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn14520(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	j = 0
	m.StepsLeft = a - 1
	Fn4525(m, j, 8442481, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(b, uint32(n+f<<2-8)))
	o = u
	goto g
h:
	m.StepsLeft = a - 1
	Fn4527(m, 8651585, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5575(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14527(m, c, g, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, c, l, n, g, o, d, e, p, i, j int32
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
	if n != 3 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn24556(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5034(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b - 1
	Fn13624(m, 11, 1)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, i, g, d)
	goto g
}
func Fn14639(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, g, p, q, r, s, h, t, u, v, d int32
	var e, i, w, f, x, y int32
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	m.StepsLeft = a - 1
	l = Fn730(m, k, 8466399, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = 0
	m.StepsLeft = a - 1
	p = Fn24865(m, o, g, g)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	h = Fn5465(m, 0, r, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = v - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	f = w
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn6235(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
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
	m.StepsLeft = a - 1
	Fn13624(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn13624(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn6239(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14756(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, F, Y, aC, Z, q, aD, aa, G, d, aE, aF, aG, e, H int32
	var aH, aI, I, J, ab, aJ, ac, ad, ae, K, L, aK, N, af, r, aL int32
	var l, n, O, ag, s, ah, P, ai, aj, t, ak, Q, al, am, u, an int32
	var R, ao, ap, aq, f, g, o, h, aM, v, w, S, T, ar, U, as int32
	var at, V, x, y, z, i, j, k, A, B, au, av, W, aw, ax, ay int32
	var C, D, aN, az, aO, aA int32
	var aP, X, aB, aQ, aR, E int64
	_, _ = aF, aO
	c = m.G0
	p = c + -64
	m.G0 = p
	if l3&2 != 0 {
		goto g
	}
	X = l2
h:
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = X
	if 253402318799 < X {
		goto c
	}
	if l3&1 != 0 {
		goto i
	}
	q = c + -56
	aR = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	m.StepsLeft = b - 1
	aD = Fn24418(m, aR, q)
	a = m.M
	b = m.StepsLeft
	if aD < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 56377014
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 0
	aa = q
k:
	G = aa
l:
	if G == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn24416(m, G, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto m
	}
	if d == 0 {
		goto c
	}
	aF = 9076890
	aG = m.G0
	e = aG - 32
	m.G0 = e
	H = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if H != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	aI = Fn24548(m, d, base.I32_extend8_s(H))
	a = m.M
	b = m.StepsLeft
	r = aI
d:
	m.G0 = e + 32
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(r-d+d))) = uint8(aL)
	aA = d
p:
	m.G0 = p - -64
	m.StepsLeft = b
	return aA
g:
	m.StepsLeft = b - 1
	Fn14751(m, c+-56, l2)
	a = m.M
	b = m.StepsLeft
	aP = *(*int64)(unsafe.Add(a, uint32(p)+8))
	X = aP
	goto h
c:
	l = 8981051
	if l1 == 0 {
		goto q
	}
	n = l1 - 1
	if (l0^l)&3 != 0 {
		goto r
	}
	O = 0
	if 0|base.B2i32(n == O) == O {
		goto s
	}
	f = l
	g = n
	o = base.B2i32(n != O)
	h = l0
b:
	if o == 0 {
		C = f
		D = h
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(aM == 0)|base.B2i32(uint32(g) < 4) != 0 {
		x = f
		y = h
		z = g
		goto f
	}
	v = f
	w = h
	S = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = -2139062144
	if (16843008-T|T)&ar != ar {
		i = v
		j = w
		k = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	U = 4
	as = w + U
	at = v + U
	V = S - U
	if 3 < uint32(V) {
		v = at
		w = as
		S = V
		goto t
	}
	x = at
	y = as
	z = V
f:
	if z == 0 {
		C = x
		D = y
		goto e
	}
	i = x
	j = y
	k = z
a:
	A = i
	B = j
	au = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(av)
	if av == 0 {
		C = A
		D = B
		goto e
	}
	W = 1
	aw = B + W
	ax = A + W
	ay = au - W
	if ay != 0 {
		A = ax
		B = aw
		au = ay
		goto u
	}
	C = ax
	D = aw
e:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aN)
	az = C
v:
	m.StepsLeft = b - 1
	aO = Fn24556(m, az)
	a = m.M
	b = m.StepsLeft
	aA = l0
	goto p
i:
	F = c + -56
	aB = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	if 18310926899920143615 <= uint64(aB-67908586878892801) {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[5])) = 61
	Z = 0
y:
	G = Z
	goto l
w:
	Y = 0
	m.StepsLeft = b - 1
	Fn24419(m, c+-24, c+-20, Y, c+-16)
	a = m.M
	b = m.StepsLeft
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(F)+36)))
	m.StepsLeft = b - 1
	aC = Fn24418(m, aB+aQ, F)
	a = m.M
	b = m.StepsLeft
	if Y <= aC {
		Z = F
		goto y
	}
	goto x
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 61
	aa = 0
	goto k
m:
	m.StepsLeft = b
	return 0
z:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	I = 9076891
	J = H
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = e + int32(uint32(J)>>3)&28
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = int32(int64(aJ) | int64(ac<<(uint(J)%32)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ad != 0 {
		I = I + ac
		J = ad
		goto A
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae == 0 {
		r = d
		goto d
	}
	K = d
	L = ae
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(L)>>3)&28)))
	if int32(uint32(aK)>>(uint(L)%32))&1 != 0 {
		r = K
		goto d
	}
	N = K + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if af != 0 {
		K = N
		L = af
		goto B
	}
	r = N
	goto d
n:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if aH != 0 {
		goto z
	}
	goto o
q:
	az = l
	goto v
r:
	x = l
	y = l0
	z = n
	goto f
s:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	if ag == 0 {
		goto C
	}
	s = l1 - 2
	ah = 0
	P = l0 + 1
	ai = 8981052
	if 1|base.B2i32(s == ah) != 0 {
		f = ai
		g = s
		o = base.B2i32(s != ah)
		h = P
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aj)
	if aj == 0 {
		i = ai
		j = P
		k = s
		goto a
	}
	t = l1 - 3
	ak = 0
	Q = l0 + 2
	al = 8981053
	if 0|base.B2i32(t == ak) != 0 {
		f = al
		g = t
		o = base.B2i32(t != ak)
		h = Q
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(am)
	if am == 0 {
		i = al
		j = Q
		k = t
		goto a
	}
	u = l1 - 4
	an = 0
	R = l0 + 3
	ao = 8981054
	if 0|base.B2i32(u == an) != 0 {
		f = ao
		g = u
		o = base.B2i32(u != an)
		h = R
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ap)
	if ap == 0 {
		i = ao
		j = R
		k = u
		goto a
	}
	aq = l1 - 5
	f = 8981055
	g = aq
	o = base.B2i32(aq != 0)
	h = l0 + 4
	goto b
C:
	i = l
	j = l0
	k = n
	goto a
}
func Fn14764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var j, e, k, r, l, s, g, n, a, c, h, i, t, o, p, q int32
	var f int32
	j = -1
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) <= uint32(e) {
		f = j
	} else {
		k = l0 + e
		r = int32(*(*int8)(unsafe.Add(b, uint32(k))))
		l = e + 1
		*(*int32)(unsafe.Add(b, uint32(l1))) = l
		s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
		g = s & 127
		if uint32(l2) <= uint32(l+g) {
			f = j
		} else {
			if 0 <= r {
				f = g
			} else {
				n = 0
				a = e + 2
				c = n
				h = n
				for {
					d--
					if d < 0 {
						d = base.StepsOut(m, d)
					}
					if uint32(h&255) < uint32(g) {
						*(*int32)(unsafe.Add(b, uint32(l1))) = a
						i = 1
						t = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a-i))))
						a = a + i
						c = t | c<<8
						h = h + i
						continue
					}
					break
					break
				}
				o = -1
				if uint32(l2) < uint32(a+c-1) {
					p = o
				} else {
					p = c
				}
				if uint32(0-a) < uint32(c) {
					q = o
				} else {
					q = p
				}
				f = q
			}
		}
	}
	m.StepsLeft = d
	return f
}
func Fn14818(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, d, h, e, i, j int32
	var f, a int64
	g = m.G0
	d = g - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if h&8 != 0 {
		a = l2
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+6)))
	switch e - 1 {
	case 0:
		goto b
	case 1, 6, 9:
		goto c
	case 2, 4, 12, 16, 17, 18, 19, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 60:
		a = l2
		goto a
	case 3, 5, 7, 8, 10, 11, 13, 14, 15, 20, 21, 22, 32, 33, 34, 54, 55, 56, 57, 58, 59:
		goto d
	default:
	}
	f = 4294967295
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+40)))
	if i&64 == 0 {
		a = f
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn14761(m, 9057459, d)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	a = f
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return a
d:
	a = base.I64_extend32_s(l2)
	goto a
c:
	a = base.I64_extend16_s(l2)
	goto a
b:
	a = base.I64_extend8_s(l2)
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn14889(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, e, s, c, t int32
	var f int32
	_, _ = j, p
	switch l0 {
	case 0:
		goto c
	case 1:
		c = 57641448
		goto a
	case 2:
		goto d
	default:
	case 4:
		goto e
	case 5:
		goto f
	}
	m.StepsLeft = a - 1
	Fn700(m, 1, 8447993, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if t == 7 {
		goto g
	}
	f = 0
h:
	m.StepsLeft = a
	return f
c:
	c = 57641432
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	if l == 1 {
		goto i
	}
j:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[96])))
	if r != 0 {
		goto k
	}
	e = 57655136
l:
	c = e
	goto a
f:
	d = 57641496
	g = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	if g != 1 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+292))
	m.StepsLeft = a - 1
	j = Fn4825(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = d
	goto a
d:
	c = 57641464
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	o = *(*int32)(unsafe.Add(b, uint32(n)+296))
	m.StepsLeft = a - 1
	p = Fn4825(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto j
k:
	e = 57641480
	goto l
g:
	f = c
	goto h
}
func Fn14954(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, k, g, d, n, l, e, f, o, p, q int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	i = *(*int32)(unsafe.Add(b, uint32(h)+64))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(h)+64)) = i - j
	if i <= j {
		goto d
	}
e:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if k == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if n == l0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l != 0 {
		d = l
		goto g
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
h:
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
j:
	if e != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
l:
	o = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, g, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14955(m, g, l0, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
i:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = e
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	goto l
a:
	m.StepsLeft = a
	return
}
func Fn14968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, k, l, n, e, o, f, p, c, q, g, h, i int32
	if l1|l2|l3 < 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	l = base.I32_div_u_s(int32(2147483647), l1)
	if l < l3 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	c = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1*l2, l1*l3, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	g = 64
j:
	*(*int32)(unsafe.Add(b, uint32(l5))) = g
	if c != 0 {
		goto k
	}
	h = l4
l:
	m.StepsLeft = a
	return h
c:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 6
	m.StepsLeft = a
	return l4
b:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l5))) = i
	m.StepsLeft = a
	return i
d:
	d = l1
	goto e
f:
	if l4 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 10
	m.StepsLeft = a
	return l4
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1*l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	f = 64
n:
	*(*int32)(unsafe.Add(b, uint32(l5))) = f
	m.StepsLeft = a
	return e
m:
	f = 0
	goto n
i:
	g = 0
	goto j
k:
	h = c
	goto l
}
func Fn14978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, i, e, j, f, k, l, g, n, o, p, c, h, q, r int32
	var s, t int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
	} else {
		b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
		i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
		if b != i {
		} else {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
			j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
			if base.B2i32(l0 == l1)|base.B2i32(e != j) != 0 {
			} else {
				if b != 0 {
					f = b << 3
					if f != 0 {
						k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						base.MemoryCopy(m, k, l, f)
					} else {
					}
					g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
					if g != 0 {
						n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
						o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						base.MemoryCopy(m, n, o, g)
					} else {
					}
					p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
					c = p
				} else {
					c = e
				}
				if c == 0 {
				} else {
					h = c << 1
					if h == 0 {
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
						r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						base.MemoryCopy(m, q, r, h)
					}
				}
				s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s&-2 | t&1
			}
		}
	}
	return
}
func Fn15159(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn14968(m, l, 4, n, o, d, c+12)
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
func Fn15237(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, i, j, k, l, n, o, p, q, r, s int32
	var d int64
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	if e != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	m.StepsLeft = b - 1
	Fn14912(m, l0, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+640)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+568))
	m.StepsLeft = b - 1
	Fn14912(m, l0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+568)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+576))
	m.StepsLeft = b - 1
	Fn14912(m, l0, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+576)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+588))
	m.StepsLeft = b - 1
	Fn14912(m, l0, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+588)) = 0
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+636))
	if g != 0 {
		goto f
	}
g:
	c = l1 + 604
	i = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	m.StepsLeft = b - 1
	Fn14912(m, f, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	goto e
f:
	m.StepsLeft = b - 1
	Fn14994(m, e, l1+636)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
}
func Fn15366(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15389(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, j, k, f, l, n, o, p, q, r, g int32
	var s, t int64
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	e = c + 12
	m.StepsLeft = b - 1
	i = Fn14915(m, l2, 4, d, l1, d, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	l = Fn14915(m, l2, 4, f, l1, f, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -2401053092612145152
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	s = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
	t = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t
	g = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn14912(m, l2, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = r
	goto c
}
func Fn15520(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	g := m.M
	var h, i, a, l, n, o, j, e, f, u, b, d, p, q, k, r int32
	var s, t, v int32
	_ = u
	h = *(*int32)(unsafe.Add(g, uint32(l0)+16))
	if h != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return 0
a:
	v = *(*int32)(unsafe.Add(g, uint32(t)+4))
	m.StepsLeft = c
	return v
b:
	i = *(*int32)(unsafe.Add(g, uint32(l0)+20))
	a = i + h<<2&-8
	l = 0
	n = i
	o = i + h<<3
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(g, uint32(a)))
	if l1 == j {
		goto e
	}
	e = j & 2147483647
	if l1 == e {
		goto f
	}
	f = l
g:
	u = base.B2i32(uint32(e) < uint32(l1))
	if uint32(e) < uint32(l1) {
		goto h
	}
	b = n
i:
	if uint32(e) < uint32(l1) {
		goto j
	}
	d = a
k:
	p = 3
	q = b + (d-b)>>4<<(uint(p)%32)
	k = a + (l1-j)<<(uint(p)%32)
	if uint32(k) < uint32(b) {
		goto l
	}
	r = k
m:
	if uint32(d) <= uint32(k) {
		goto n
	}
	s = r
o:
	if uint32(b) < uint32(d) {
		a = s
		l = f
		n = b
		o = d
		goto d
	}
	if f != 0 {
		t = f
		goto a
	}
	goto c
e:
	t = a
	goto a
f:
	f = a
	goto g
h:
	b = a + 8
	goto i
j:
	d = o
	goto k
l:
	r = q
	goto m
n:
	s = q
	goto o
}
func Fn15636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, f, n, g, o, p, h, q, r, i, s, t, u int32
	var v, d int32
	var j int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1330851634, l1, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	c = l0 + 388
	m.StepsLeft = a - 1
	f = Fn15005(m, l1, 22250560, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+484)) = g
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+476)) = j
	*(*int64)(unsafe.Add(b, uint32(l0)+468)) = j
	o = 65535
	*(*uint16)(unsafe.Add(b, uint32(l0)+488)) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+388)))
	if p == g {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn15005(m, l1, 22250736, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if uint32(r) < 2 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn15005(m, l1, 22250752, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if uint32(t) < 5 {
		d = 0
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn15005(m, l1, 22250784, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
}
func Fn15722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn15764(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, d, h, o, p, q, r, s, i, e, f, j, t, u int32
	var v, w, k, x, l, y, z int32
	g = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[99])))
	if s != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[100])))
	if k != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[101])))
	if l != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn4986(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	c = g
	d = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o <= c {
		goto k
	}
	p = *(*int32)(unsafe.Add(b, uint32(d+h)))
	m.StepsLeft = a - 1
	Fn4986(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = c + 1
	d = d + 4
	goto j
k:
	m.StepsLeft = a - 1
	Fn4986(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	i = 0
	e = i
	f = i
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[99])))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t <= e {
		goto m
	}
	u = *(*int32)(unsafe.Add(b, uint32(f+j)))
	m.StepsLeft = a - 1
	Fn4986(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e + 1
	f = f + 4
	goto l
m:
	m.StepsLeft = a - 1
	Fn4986(m, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn4986(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4986(m, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, h, j, d, k, l, e, f, n, o, g, p int32
	_ = r
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	c = q + 1
	r = base.B2i32(c == 4)
	if c == 4 {
		h = base.B2i32(i == 0)
	} else {
		h = i
	}
	if h == 0 {
	} else {
		j = base.I32_div_s(l6, int32(-2))
		if l7 != 0 {
			d = l2 + j
			k = l6 + d
			if d < k {
				l = k
			} else {
				l = d
			}
			e = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if l == e {
					break
				}
				m.StepsLeft = a - 1
				Fn15776(m, l0, l1, e, l3)
				b = m.M
				a = m.StepsLeft
				e = e + 1
				continue
				break
			}
		} else {
			f = l1 + j
			n = l6 + f
			if f < n {
				o = n
			} else {
				o = f
			}
			g = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if o == g {
					break
				}
				m.StepsLeft = a - 1
				Fn15776(m, l0, g, l2, l3)
				b = m.M
				a = m.StepsLeft
				g = g + 1
				continue
				break
			}
		}
	}
	if c == 4 {
		p = 0
	} else {
		p = c
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = p
	*(*int32)(unsafe.Add(b, uint32(l4))) = h
	m.StepsLeft = a
	return
}
func Fn15910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, a, b, g, c, d int32
	if base.B2i32(127 < uint32(l2))&base.B2i32(95 < uint32(l2-160)) == 0 {
		goto c
	}
	if uint32(l2-336) < 72 {
		goto d
	}
	if l2&-32 == 704 {
		goto e
	}
	if uint32(l2-8208) < 48 {
		goto f
	}
	if l2 == 8364 {
		d = 128
		goto a
	}
	if l2 == 8482 {
		goto g
	}
	e = 0
h:
	c = e
i:
	if c&255 != 0 {
		d = c
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(d)
	return 1
c:
	d = l2
	goto a
b:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l2+b+a))))
	c = g
	goto i
d:
	a = -336
	b = 22275808
	goto b
e:
	a = -704
	b = 22291312
	goto b
f:
	a = -8208
	b = 22292880
	goto b
g:
	e = -103
	goto h
}
func Fn15912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, b, c, g, d, a int32
	if uint32(l2) <= 127 {
		a = l2
		goto a
	}
	if l2&-32 == 160 {
		goto d
	}
	if l2 == 402 {
		goto e
	}
	if uint32(l2-896) < 80 {
		goto f
	}
	if uint32(l2-8208) < 48 {
		goto g
	}
	if l2 == 8482 {
		goto h
	}
	e = 0
i:
	if l2 != 8364 {
		d = e
		goto c
	}
	a = 128
a:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(a)
	return 1
c:
	if d&255 != 0 {
		a = d
		goto a
	}
	return -1
b:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l2+c+b))))
	d = g
	goto c
d:
	b = -160
	c = 22276144
	goto b
e:
	a = 131
	goto a
f:
	b = -896
	c = 22276176
	goto b
g:
	b = -8208
	c = 22276256
	goto b
h:
	e = -103
	goto i
}
func Fn15947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto a
	}
	if uint32(l2-160) < 96 {
		a = -160
		b = 22287296
		goto b
	}
	if l2 == 339 {
		goto c
	}
	if uint32(l2-896) < 80 {
		a = -896
		b = 22287392
		goto b
	}
	if uint32(l2-8208) < 40 {
		a = -8208
		b = 22287472
		goto b
	}
	if l2 == 8482 {
		goto d
	}
	if 31 < uint32(l2-8776) {
		goto e
	}
	a = -8776
	b = 22287520
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto a
	}
e:
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
c:
	c = 207
	goto a
d:
	c = 147
	goto a
}
func Fn15957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l2) <= 159 {
		a = l2
		goto a
	}
	if uint32(l2) < 256 {
		goto c
	}
	if uint32(l2-352) < 56 {
		goto d
	}
	if l2&-32 == 704 {
		goto e
	}
	if l2 == 8212 {
		goto f
	}
	if l2 != 9632 {
		goto g
	}
	a = 252
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(a)
	return 1
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+c+b))))
	if d != 0 {
		a = d
		goto a
	}
	return -1
c:
	b = -160
	c = 22289936
	goto b
d:
	b = -352
	c = 22290032
	goto b
e:
	b = -704
	c = 22290096
	goto b
f:
	a = 246
	goto a
h:
	a = 175
	goto a
g:
	if l2 == 8356 {
		goto h
	}
	return -1
}
func Fn15994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	e = 255
	if base.B2i32(uint32((b-33)&e) < 9)|base.B2i32(uint32((b-48)&e) <= 71) == 0 {
		goto b
	}
	if uint32(l3) < 2 {
		d = -2
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 93 < uint32((f-33)&255) {
		goto c
	}
	c = b*94 + f
	if 4544 < uint32(c) {
		goto d
	}
	if 3965 < uint32(c) {
		goto e
	}
	g = -6270
	h = 22359600
f:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+c<<1+g))))
	if i == 65533 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = 2
a:
	return d
b:
	return -1
c:
	return -1
d:
	g = -9090
	h = 22361264
	goto f
e:
	return -1
}
func Fn16037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, d, g, h, i, j, l, k, a int32
	c = -1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 77 < uint32((e-33)&255) {
		a = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if 93 < uint32((f-33)&255) {
		a = c
		goto a
	}
	d = e*94 + f
	if uint32(d) < 6049 {
		goto b
	}
	if 10432 < uint32(d) {
		a = c
		goto a
	}
	g = -12098
	h = 22756080
	i = 22764848
c:
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h+d<<1+g))))
	l = *(*int32)(unsafe.Add(b, uint32(i+int32(uint32(j)>>6)&1020)))
	k = j&255 | l
	if k == 65533 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	a = 2
a:
	return a
b:
	g = -6270
	h = 22749392
	i = 22755232
	goto c
}
func Fn16197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, g, h, o, i, p, q, d, r, s, t, u, j int32
	var v, e, w, x, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	m.StepsLeft = b - 1
	r = Fn16178(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	k = d
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	f = c + 12
	m.StepsLeft = b - 1
	Fn16171(m, l0, f, 4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto g
	}
	i = base.B2i32(g&2048 == 0)
h:
	if i == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	q = Fn2142(m, p, f, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
i:
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	i = base.B2i32(g&h != h)
	goto h
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto j
	}
k:
	k = 3
	goto f
j:
	*(*uint8)(unsafe.Add(a, uint32(l1)+43)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(t)
	if j != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x | 131072
b:
	goto k
l:
	m.StepsLeft = b - 1
	Fn16125(m, l0, 8473753)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, h, i, q, j, r, s, d, t, u, v, k, w int32
	var x, y, z, l, f, A, n, B, e int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	m.StepsLeft = b - 1
	t = Fn16178(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = d
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	k = v << 24
	if k < 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	l = x | y<<16 | z<<8 | k
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto f
	}
g:
	n = 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if B != 0 {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = l
	e = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	g = c + 12
	m.StepsLeft = b - 1
	Fn16171(m, l0, g, 4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if q&32 != 0 {
		goto h
	}
	j = base.B2i32(h&2048 == 0)
i:
	if j == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	s = Fn2142(m, r, g, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = s
j:
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	j = base.B2i32(h&i != i)
	goto i
e:
	m.StepsLeft = b - 1
	Fn16133(m, l0, 8753008)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = d
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A | 1
	goto g
}
func Fn16241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, e, b int32
	var f, i, g, j float64
	d = l1 - 1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+440)))
	if h == 8 {
		if uint32(d) <= 253 {
			f = float64(255)
			m.StepsLeft = a - 1
			i = Fn24475(m, base.F64_div(base.F64_convert_i32_u(l1), f), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			c = m.M
			a = m.StepsLeft
			e = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(i, f), float64(0.5))))
		} else {
			e = l1
		}
		b = e & 255
	} else {
		if 65533 < uint32(d) {
			b = l1
		} else {
			g = float64(65535)
			m.StepsLeft = a - 1
			j = Fn24475(m, base.F64_div(base.F64_convert_i32_u(l1), g), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			c = m.M
			a = m.StepsLeft
			b = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(j, g), float64(0.5))))
		}
	}
	m.StepsLeft = a
	return b & 65535
}
func Fn16266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, k, c, l, n, e, f, o, g, p int32
	if l3 == 0 {
		m.StepsLeft = b
		return -6
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = base.I32_rotr(l4, int32(24))&d | base.I32_rotr(l4&d, int32(8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0+i)+4)) = j
	if l4 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		base.MemoryCopy(m, l0+k+8, l3, l4)
	} else {
	}
	c = 0
	m.StepsLeft = b - 1
	l = Fn2141(m, c, c, c)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 4
	m.StepsLeft = b - 1
	f = Fn2141(m, l, l0+n+e, l4+e)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+o+l4)+8)) = base.I32_rotr(f, int32(24))&g | base.I32_rotr(f&g, int32(8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4 + p + 12
	m.StepsLeft = b
	return 0
}
func Fn16494(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, h, i, j, k, l, n, o, b, p, q, f int32
	var e int64
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	i = Fn730(m, 1, 8862327, d)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l-40)))
	o = m.G0
	b = o - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1077936128
	*(*int32)(unsafe.Add(a, uint32(b))) = 1069547520
	m.StepsLeft = c - 1
	p = Fn16372(m, n, b, float32(1), float32(127))
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 48
	if p == 1 {
		goto d
	}
	f = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	f = 3
	goto e
}
func Fn16800(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, t, i, u, j, d, v, w, k, x, l, n, y, o, f int32
	var z, A, B, C, p, e, D, g, h, q, E, r, F, G, H, I int32
	var J int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 1 {
		goto f
	}
	d = l0 + 48
	m.StepsLeft = a - 1
	v = Fn16774(m, d, c+12, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	k = 1
	x = *(*int32)(unsafe.Add(b, _consts[3]))
	if x != 0 {
		g = d
		h = k
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if l == 10 {
		goto h
	}
	o = d
	f = l
i:
	switch f {
	case 0:
		p = 8620815
		goto e
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = a - 1
	C = Fn688(m, f)
	b = m.M
	a = m.StepsLeft
	e = C
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn699(m, 1, 8599683, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = d
	h = k
d:
	q = 0
	m.StepsLeft = a - 1
	Fn693(m, 1, h, q, q, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	F = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if F < 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn16763(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn16659(m, I, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
f:
	i = 1
	m.StepsLeft = a - 1
	Fn692(m, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		g = j
		h = j
		goto d
	}
a:
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	o = n + 8
	f = y
	goto i
e:
	e = p
	goto b
k:
	p = 8667609
	goto e
j:
	e = 8681756
	goto b
l:
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+16))
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	e = B + 16
	goto b
m:
	m.StepsLeft = a - 1
	Fn700(m, 1, 8972761, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16804(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, j, x, k, d, y, z, l, A, n, o, B, p, f int32
	var C, D, E, F, q, e, G, g, h, r, H, s, i, I, J, K int32
	var t, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto e
	}
	d = l0 + 48
	m.StepsLeft = b - 1
	y = Fn16774(m, d, c+12, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
	l = 1
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A != 0 {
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
		q = 8620815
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
	F = Fn688(m, f)
	a = m.M
	b = m.StepsLeft
	e = F
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = d
	h = l
c:
	r = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, h, r, r, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if i <= 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	J = Fn16667(m, I, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = J
n:
	if t != 0 {
		goto o
	}
	u = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto l
e:
	j = 1
	m.StepsLeft = b - 1
	Fn692(m, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	f = B
	goto h
d:
	e = q
	goto b
j:
	q = 8667609
	goto d
i:
	e = 8681756
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = E + 16
	goto b
m:
	t = int32(uint32(i^-1) >> 31)
	goto n
o:
	u = 3
	goto p
}
func Fn16828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var bi, bX, bY, b8, bj, aF, bZ, b9, b, aG, W, p, b0, X, ca, bk int32
	var bl, bm, bn, bo, i, Y, aH, Z, k, aa, aI, ab, ac, bp, bq, br int32
	var bs, ad, ae, af, ag, bt, bu, bv, bw, ah, ai, aj, ak, bx, by, bz int32
	var al, q, r, d, s, aJ, t, l, u, aK, v, w, x, y, z, A int32
	var B, C, D, E, am, bA, bB, b1, e, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, bC, b2, an, cb, c, aZ, ao, F, b3 int32
	var ap, cc, bD, bE, bF, bG, bH, j, aq, a0, ar, n, as, a1, at, au int32
	var bI, bJ, bK, bL, av, aw, ax, ay, bM, bN, bO, bP, az, aA, aB, aC int32
	var bQ, bR, bS, aD, G, H, f, I, a2, J, o, K, a3, L, N, O int32
	var P, Q, R, S, T, U, V, aE, bT, bU, b4, g, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bV, b5, bW, b6, b7 int32
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = 3
	bY = bi + l2<<(uint(bX)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + base.B2i32(uint32(bY) < uint32(bi)) + int32(uint32(l2)>>29)
	bj = int32(uint32(bi)>>(uint(bX)%32)) & 63
	aF = 64 - bj
	if uint32(l2) < uint32(aF) {
		bW = 0
		b6 = bj
	} else {
		bZ = l0 + 24
		if aF != 0 {
			base.MemoryCopy(m, bj+bZ, l1, aF)
		} else {
		}
		b9 = m.G0
		b = b9 + -64
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
		X = 0
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if X != 64 {
				ca = *(*int32)(unsafe.Add(a, uint32(bZ+X)))
				*(*int32)(unsafe.Add(a, uint32(X+b))) = ca
				X = X + 4
				continue
			}
			break
			break
		}
		bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bn = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = 3
		Y = base.I32_rotl(bn+((W^aG)&p^aG+b0), i)
		aH = 7
		Z = base.I32_rotl(aG+bl+(Y&(p^W)^W), aH)
		k = 11
		aa = base.I32_rotl(W+bm+(Z&(Y^p)^p), k)
		aI = 19
		ab = base.I32_rotl(p+bk+(aa&(Y^Z)^Y), aI)
		ac = base.I32_rotl(bo+Y+(ab&(Z^aa)^Z), i)
		bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
		br = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ad = base.I32_rotl(Z+bs+(ac&(ab^aa)^aa), aH)
		ae = base.I32_rotl(aa+br+(ad&(ab^ac)^ab), k)
		af = base.I32_rotl(ab+bq+(ae&(ad^ac)^ac), aI)
		ag = base.I32_rotl(ac+bp+(af&(ae^ad)^ad), i)
		bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ah = base.I32_rotl(ad+bw+(ag&(ae^af)^ae), aH)
		ai = base.I32_rotl(ae+bv+(ah&(af^ag)^af), k)
		aj = base.I32_rotl(af+bu+(ai&(ah^ag)^ag), aI)
		ak = base.I32_rotl(ag+bt+(aj&(ah^ai)^ah), i)
		bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
		by = *(*int32)(unsafe.Add(a, uint32(b)+56))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
		al = base.I32_rotl(ah+bz+(ak&(ai^aj)^ai), aH)
		q = base.I32_rotl(ai+by+(al&(aj^ak)^aj), k)
		r = base.I32_rotl(aj+bx+(q&(ak^al)^ak), aI)
		d = 1518500249
		s = base.I32_rotl(bn+ak+(r&(q|al)|q&al)+d, i)
		aJ = 5
		t = base.I32_rotl(al+bo+(s&(q|r)|q&r)+d, aJ)
		l = 9
		u = base.I32_rotl(q+bp+(t&(s|r)|s&r)+d, l)
		aK = 13
		v = base.I32_rotl(r+bt+(u&(t|s)|t&s)+d, aK)
		w = base.I32_rotl(bl+s+(v&(t|u)|t&u)+d, i)
		x = base.I32_rotl(t+bs+(w&(v|u)|v&u)+d, aJ)
		y = base.I32_rotl(u+bw+(x&(v|w)|v&w)+d, l)
		z = base.I32_rotl(v+bz+(y&(x|w)|x&w)+d, aK)
		A = base.I32_rotl(bm+w+(z&(x|y)|x&y)+d, i)
		B = base.I32_rotl(x+br+(A&(z|y)|z&y)+d, aJ)
		C = base.I32_rotl(y+bv+(B&(z|A)|z&A)+d, l)
		D = base.I32_rotl(z+by+(C&(B|A)|B&A)+d, aK)
		E = base.I32_rotl(bk+A+(D&(B|C)|B&C)+d, i)
		am = base.I32_rotl(B+bq+(E&(D|C)|D&C)+d, aJ)
		bA = base.I32_rotl(C+bu+(am&(D|E)|D&E)+d, l)
		bB = base.I32_rotl(D+bx+(bA&(am|E)|am&E)+d, aK)
		b1 = bB ^ bA
		e = 1859775393
		aL = base.I32_rotl(bn+E+(b1^am)+e, i)
		aM = base.I32_rotl(am+bp+(aL^b1)+e, l)
		aN = base.I32_rotl(bA+bo+(aM^(aL^bB))+e, k)
		aO = 15
		aP = base.I32_rotl(bB+bt+(aM^aL^aN)+e, aO)
		aQ = base.I32_rotl(bm+aL+(aN^aM^aP)+e, i)
		aR = base.I32_rotl(aM+bv+(aN^aP^aQ)+e, l)
		aS = base.I32_rotl(aN+br+(aR^(aP^aQ))+e, k)
		aT = base.I32_rotl(aP+by+(aR^aQ^aS)+e, aO)
		aU = base.I32_rotl(bl+aQ+(aS^aR^aT)+e, i)
		aV = base.I32_rotl(aR+bw+(aS^aT^aU)+e, l)
		aW = base.I32_rotl(aS+bs+(aV^(aT^aU))+e, k)
		aX = base.I32_rotl(aT+bz+(aV^aU^aW)+e, aO)
		aY = base.I32_rotl(bk+aU+(aW^aV^aX)+e, i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = b0 + aY
		bC = base.I32_rotl(aV+bu+(aW^aX^aY)+e, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC + aG
		b2 = base.I32_rotl(aW+bq+(aX^aY^bC)+e, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + b2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(aX+bx+(bC^aY^b2)+e, aO) + p
		an = aF
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if uint32(l2) <= uint32(an+63) {
				break
			}
			cb = m.G0
			c = cb + -64
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
			ap = 0
			for {
				h--
				if h < 0 {
					h = base.StepsOut(m, h)
				}
				if ap != 64 {
					cc = *(*int32)(unsafe.Add(a, uint32(l1+an+ap)))
					*(*int32)(unsafe.Add(a, uint32(ap+c))) = cc
					ap = ap + 4
					continue
				}
				break
				break
			}
			bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
			bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
			bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
			bG = *(*int32)(unsafe.Add(a, uint32(c)))
			bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
			j = 3
			aq = base.I32_rotl(bG+((ao^aZ)&F^aZ+b3), j)
			a0 = 7
			ar = base.I32_rotl(aZ+bE+(aq&(F^ao)^ao), a0)
			n = 11
			as = base.I32_rotl(ao+bF+(ar&(aq^F)^F), n)
			a1 = 19
			at = base.I32_rotl(F+bD+(as&(aq^ar)^aq), a1)
			au = base.I32_rotl(bH+aq+(at&(ar^as)^ar), j)
			bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
			bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
			bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
			bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
			av = base.I32_rotl(ar+bL+(au&(at^as)^as), a0)
			aw = base.I32_rotl(as+bK+(av&(at^au)^at), n)
			ax = base.I32_rotl(at+bJ+(aw&(av^au)^au), a1)
			ay = base.I32_rotl(au+bI+(ax&(aw^av)^av), j)
			bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
			bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
			bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
			bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
			az = base.I32_rotl(av+bP+(ay&(aw^ax)^aw), a0)
			aA = base.I32_rotl(aw+bO+(az&(ax^ay)^ax), n)
			aB = base.I32_rotl(ax+bN+(aA&(az^ay)^ay), a1)
			aC = base.I32_rotl(ay+bM+(aB&(az^aA)^az), j)
			bQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
			bR = *(*int32)(unsafe.Add(a, uint32(c)+56))
			bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
			aD = base.I32_rotl(az+bS+(aC&(aA^aB)^aA), a0)
			G = base.I32_rotl(aA+bR+(aD&(aB^aC)^aB), n)
			H = base.I32_rotl(aB+bQ+(G&(aC^aD)^aC), a1)
			f = 1518500249
			I = base.I32_rotl(bG+aC+(H&(G|aD)|G&aD)+f, j)
			a2 = 5
			J = base.I32_rotl(aD+bH+(I&(G|H)|G&H)+f, a2)
			o = 9
			K = base.I32_rotl(G+bI+(J&(I|H)|I&H)+f, o)
			a3 = 13
			L = base.I32_rotl(H+bM+(K&(J|I)|J&I)+f, a3)
			N = base.I32_rotl(bE+I+(L&(J|K)|J&K)+f, j)
			O = base.I32_rotl(J+bL+(N&(L|K)|L&K)+f, a2)
			P = base.I32_rotl(K+bP+(O&(L|N)|L&N)+f, o)
			Q = base.I32_rotl(L+bS+(P&(O|N)|O&N)+f, a3)
			R = base.I32_rotl(bF+N+(Q&(O|P)|O&P)+f, j)
			S = base.I32_rotl(O+bK+(R&(Q|P)|Q&P)+f, a2)
			T = base.I32_rotl(P+bO+(S&(Q|R)|Q&R)+f, o)
			U = base.I32_rotl(Q+bR+(T&(S|R)|S&R)+f, a3)
			V = base.I32_rotl(bD+R+(U&(S|T)|S&T)+f, j)
			aE = base.I32_rotl(S+bJ+(V&(U|T)|U&T)+f, a2)
			bT = base.I32_rotl(T+bN+(aE&(U|V)|U&V)+f, o)
			bU = base.I32_rotl(U+bQ+(bT&(aE|V)|aE&V)+f, a3)
			b4 = bU ^ bT
			g = 1859775393
			a4 = base.I32_rotl(bG+V+(b4^aE)+g, j)
			a5 = base.I32_rotl(aE+bI+(a4^b4)+g, o)
			a6 = base.I32_rotl(bT+bH+(a5^(a4^bU))+g, n)
			a7 = 15
			a8 = base.I32_rotl(bU+bM+(a5^a4^a6)+g, a7)
			a9 = base.I32_rotl(bF+a4+(a6^a5^a8)+g, j)
			ba = base.I32_rotl(a5+bO+(a6^a8^a9)+g, o)
			bb = base.I32_rotl(a6+bK+(ba^(a8^a9))+g, n)
			bc = base.I32_rotl(a8+bR+(ba^a9^bb)+g, a7)
			bd = base.I32_rotl(bE+a9+(bb^ba^bc)+g, j)
			be = base.I32_rotl(ba+bP+(bb^bc^bd)+g, o)
			bf = base.I32_rotl(bb+bL+(be^(bc^bd))+g, n)
			bg = base.I32_rotl(bc+bS+(be^bd^bf)+g, a7)
			bh = base.I32_rotl(bD+bd+(bf^be^bg)+g, j)
			*(*int32)(unsafe.Add(a, uint32(l0))) = b3 + bh
			bV = base.I32_rotl(be+bN+(bf^bg^bh)+g, o)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bV + aZ
			b5 = base.I32_rotl(bf+bJ+(bg^bh^bV)+g, n)
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao + b5
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(bg+bQ+(bV^bh^b5)+g, a7) + F
			an = an - -64
			continue
			break
		}
		bW = an
		b6 = 0
	}
	b7 = l2 - bW
	if b7 != 0 {
		base.MemoryCopy(m, l0+b6+24, l1+bW, b7)
	} else {
	}
	m.StepsLeft = h
	return
}
func Fn16838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn16839(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn16839(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn16870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 24
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn16871(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn16871(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+24, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn16874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn16875(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn16875(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn16878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn16879(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn16879(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn16882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 48
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn16883(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn16883(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+48, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn16937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, c, d, e, f, g, h, i, j, k, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c & 3
	if d != 0 {
		e = int32(uint32(c) >> (uint(32-d<<3) % 32))
		f = b ^ (int32(uint32(e*-862048943)>>17)|e*380141568)*461845907
	} else {
		f = b
	}
	g = f ^ l
	h = 16
	i = (int32(uint32(g)>>(uint(h)%32)) ^ g) * -2048144789
	j = (int32(uint32(i)>>13) ^ i) * -1028477387
	k = int32(uint32(j)>>(uint(h)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(uint32(k) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(r)
	return
}
func Fn16943(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, o, f, g, h, p int32
	var i, j, k, l, n int64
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
	c = Fn4556(m, l1, 8785934, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == 10 {
		goto c
	}
	f = c
	g = d
d:
	if g == 4 {
		goto e
	}
	h = 0
	m.StepsLeft = b - 1
	Fn24281(m, h, 8192, 8973212, h)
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
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	f = e + 8
	g = o
	goto d
e:
	i = int64(*(*int32)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto a
f:
	m.StepsLeft = b
	return
}
func Fn17037(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, f, d, e, p, g, q, r, s int32
	var t int32
	_ = s
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	l = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	o = *(*int32)(unsafe.Add(a, uint32(k-16)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	d = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5034(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto c
	}
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4599(m, r, 8567018, 4, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, g, f, d)
	goto d
}
func Fn17116(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, n, E, d, F, G, c, f, e, s, H, t, g, I, o, J int32
	var K, L, N, O, p, h, P, u, v, w, x, y, i, j, z, k int32
	var Q, A, l, R, B, q, C, S, D, T, U int32
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	n = base.I32_extend16_s(r)
	if r&17 != 0 {
		d = 0
		goto a
	}
	if n&2 != 0 {
		d = l1 + 6
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = E
a:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n < 0 {
		goto f
	}
	c = n >> 5
g:
	f = d
	e = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = e - 1
	g = H
k:
	if uint32(g) <= 127 {
		goto l
	}
m:
	o = 0
c:
	if o == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	K = Fn17144(m, l0, c+J+1, 0, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto o
	}
	if K == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = N + O
	if c <= 0 {
		goto d
	}
	if c&1 != 0 {
		goto p
	}
	w = d
	x = p
	y = c
q:
	if c == 1 {
		goto d
	}
	i = w
	j = x
	z = y + 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(k) <= 127 {
		goto s
	}
t:
	A = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(A)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(l) <= 127 {
		goto v
	}
e:
	B = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(B)
	q = 2
	C = z - q
	if q < C {
		i = i + 4
		j = j + q
		z = C
		goto r
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = S + c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T+D))) = uint8(U)
b:
	m.StepsLeft = b
	return l0
f:
	c = G
	goto g
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if s != 0 {
		t = e
		g = s
		goto k
	}
	o = 1
	goto c
j:
	o = 1
	goto c
l:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[103])))
	if int32(uint32(I)>>(uint(g)%32))&1 != 0 {
		f = f + 2
		e = t
		goto h
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
	m.StepsLeft = b
	return l0
o:
	m.StepsLeft = b
	return 0
p:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(h) <= 127 {
		goto x
	}
y:
	u = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	v = 1
	w = d + 2
	x = p + v
	y = c - v
	goto q
x:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[103])))
	if int32(uint32(P)>>(uint(h)%32))&1 != 0 {
		u = h
		goto z
	}
	goto y
s:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[103])))
	if int32(uint32(Q)>>(uint(k)%32))&1 != 0 {
		A = k
		goto u
	}
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[103])))
	if int32(uint32(R)>>(uint(l)%32))&1 != 0 {
		B = l
		goto w
	}
	goto e
	goto e
}
func Fn17190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var t, d, u, e, v, a, f, i, j, k, g, l, h, n, w, o int32
	var p, q, r, s, x, y int32
	_ = x
	t = 2
	*(*uint16)(unsafe.Add(c, uint32(l0)+4)) = uint16(t)
	*(*int32)(unsafe.Add(c, uint32(l0))) = 23198628
	d = int32(*(*int16)(unsafe.Add(c, uint32(l1)+4)))
	if l2 < 0 {
		u = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		if d < 0 {
			e = u
		} else {
			e = d >> 5
		}
		g = e
		l = e
		h = e >> 31 & e
	} else {
		v = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		if d < 0 {
			a = v
		} else {
			a = d >> 5
		}
		if l2 < a {
			f = l2
		} else {
			f = a
		}
		if f < a {
			i = f
		} else {
			i = a
		}
		j = 0
		if j <= a {
			k = i
		} else {
			k = j
		}
		g = a - f
		l = a
		h = k
	}
	n = 0
	w = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	if d&2 != 0 {
		o = l1 + 6
	} else {
		o = w
	}
	p = l - h
	if g < p {
		q = g
	} else {
		q = p
	}
	r = 0
	if r <= g {
		s = q
	} else {
		s = r
	}
	m.StepsLeft = b - 1
	x = Fn17191(m, l0, n, n, o, h, s)
	c = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return l0
}
func Fn17221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, u, v, g, h, w, c, k, l, i, n, o, p, q int32
	var r, s, t, d int32
	e = 0
	f = -1
	if base.B2i32(l1 == e)|(base.B2i32(l3 == e)|base.B2i32(l2 < e)) != 0 {
		d = f
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if j&1 != 0 {
		d = f
		goto a
	}
	if l3 < 0 {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = base.I32_extend16_s(j)
	if g&2 != 0 {
		goto d
	}
	h = v
e:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g < 0 {
		goto f
	}
	c = g >> 5
g:
	if l4 < c {
		goto h
	}
	k = c
i:
	l = 0
	if l <= l4 {
		goto j
	}
	i = l
k:
	n = c - i
	if l5 < n {
		goto l
	}
	o = n
m:
	p = 0
	if p <= l5 {
		goto n
	}
	q = p
o:
	r = 1
	m.StepsLeft = a - 1
	s = Fn17119(m, h+i<<1, q, l1+l2<<(uint(r)%32), l3)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto p
	}
	t = -1
q:
	d = t
a:
	m.StepsLeft = a
	return d
b:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l1+l2<<1))))
	if u == 0 {
		d = f
		goto a
	}
	goto c
d:
	h = l0 + 6
	goto e
f:
	c = w
	goto g
h:
	k = l4
	goto i
j:
	i = k
	goto k
l:
	o = l5
	goto m
n:
	q = o
	goto o
p:
	t = (s - h) >> (uint(r) % 32)
	goto q
}
func Fn17249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var g, c, h, a, k, l, n, e, i, j, f int32
	if l1 <= 0 {
		f = l0
		goto a
	}
	g = 1
	c = l0
	h = l1 + g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a = int32(*(*uint16)(unsafe.Add(d, uint32(c))))
	if uint32(a) <= 255 {
		goto e
	}
	if uint32(a) < 8206 {
		goto b
	}
	if uint32(a) <= 12336 {
		goto f
	}
	if 264 < uint32((a+706)&65535) {
		goto b
	}
	e = base.B2i32(uint32((a+443)&65535) < 65275)
c:
	if e != 0 {
		f = c
		goto a
	}
b:
	i = 1
	j = h - i
	if i < j {
		c = c + 2
		h = j
		goto d
	}
	f = l0 + l1<<(uint(g)%32)
a:
	m.StepsLeft = b
	return f
e:
	k = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[104]))))
	e = k & 1
	goto c
f:
	l = int32(*(*uint8)(unsafe.Add(d, uint32(int32(uint32(a+-8192)>>5))+uint32(_consts[105]))))
	n = *(*int32)(unsafe.Add(d, uint32(l<<2)+uint32(_consts[106])))
	e = int32(uint32(n)>>(uint(a)%32)) & 1
	goto c
}
func Fn17256(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, d, s, f, g, n, h, b, o, i, t, p, q, u, j, k int32
	var r, l int32
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if f < e {
		goto b
	}
	g = f >> 5
c:
	if base.B2i32(g <= d)|base.B2i32(uint32(g) <= uint32(d)) != 0 {
		l = e
		goto a
	}
	n = 1
	h = d << (uint(n) % 32)
	b = d + n
	o = f
	i = e
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&2 != 0 {
		goto e
	}
	p = t
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+h))))
	if 9 < uint32((q-48)&65535) {
		l = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < 0 {
		goto g
	}
	k = j >> 5
h:
	r = i*10 + q - 48
	if base.B2i32(b < k)&base.B2i32(uint32(b) < uint32(k)) != 0 {
		h = h + 2
		b = b + 1
		o = j
		i = r
		goto d
	}
	l = r
a:
	m.StepsLeft = c
	return l
b:
	g = s
	goto c
e:
	p = l0 + 6
	goto f
g:
	k = u
	goto h
}
func Fn17259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, c, q, r, s, d, t, u, e, i, j, f, k, v, l int32
	var w, x, n, y, g, o, z, A int32
	_ = z
	h = 0
	p = m.G0
	c = p + -64
	m.G0 = c
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = c - -64
	m.StepsLeft = a
	return
b:
	q = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(b, uint32(c))) = 23198628
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	d = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if e < 0 {
		goto d
	}
	i = e >> 5
e:
	if 0 < i {
		goto f
	}
g:
	m.StepsLeft = a - 1
	z = Fn17194(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	i = u
	goto e
f:
	j = e
	f = h
	k = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if j&2 != 0 {
		goto i
	}
	l = v
j:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l+f))))
	m.StepsLeft = a - 1
	Fn17257(m, l0, w, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = k + 1
	y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if g < 0 {
		goto k
	}
	o = g >> 5
l:
	if n < o {
		j = g
		f = f + 2
		k = n
		goto h
	}
	goto g
i:
	l = d + 6
	goto j
k:
	o = y
	goto l
}
func Fn17388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, o, g, f, h, p, q, i, r, s, t, j, u, k, l, n int32
	var c, d, e int32
	b = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b < o {
		c = b
		d = b
		e = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = g & 268435455
	switch int32(uint32(g)>>28) - 8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	k = 0
	l = k
	n = k
d:
	c = l
	d = n
	e = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	j = t + f<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	l = j + 2
	n = u
	goto d
b:
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		i = q + f<<2
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		c = 0
		d = r
		e = i + 4
		goto a
	}
	h = 0
	c = h
	d = h
	e = b
	goto a
}
func Fn17517(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var j, k, p, c, b, l, d, n, e, f, o, g, h int32
	j = 0
	k = *(*int32)(unsafe.Add(i, uint32(l0)+4))
	if k == j {
		goto b
	}
	p = *(*int32)(unsafe.Add(i, uint32(l0)))
	c = p
	b = j
	l = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	if d != 45 {
		goto d
	}
	n = 0
	if 2 < uint32(b-4) {
		g = n
		h = b
		goto a
	}
	e = n
e:
	f = 1
	o = l - f
	if o != 0 {
		c = c + f
		b = e
		l = o
		goto c
	}
	g = f
	h = e
a:
	m.StepsLeft = a
	return g & base.B2i32(uint32(h-4) < 3)
b:
	m.StepsLeft = a
	return 0
d:
	if uint32((d-48)&255) < 10 {
		goto f
	}
	switch d - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		g = 0
		h = b
		goto a
	}
f:
	e = b + 1
	goto e
}
func Fn17555(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, e, b, j, g, k, h, l, f, n, d, o, p, q, r, s int32
	_ = q
	i = m.G0
	e = i - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = c - 1
	b = Fn17080(m, 168)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 55116764
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(b))) = 55117700
	f = b + 108
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 117
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d)
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	if base.B2i32(g == d)|base.B2i32(h == d)|base.B2i32(g < d) != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	q = Fn17149(m, f, h, g, e+12)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s + (k - h)
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
}
func Fn17558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, R, g, S, T, U, k, V, w, W, X, c, f, l, Y, x int32
	var r, s, y, Z, z, A, B, C, D, E, F, d, e, G, aa, H int32
	var ab, I, ac, J, ad, n, ae, af, ag, ah, K, ai, o, aj, L, h int32
	var ak, i, p, al, t, u, N, q, O, am, v, P, Q int32
	j = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S <= j {
		goto f
	}
	Q = j
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return Q
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	k = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, g+12, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		v = j
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < W {
		v = j
		goto b
	}
	if w < 0 {
		goto h
	}
	c = w
i:
	f = l0 + 4
	m.StepsLeft = b - 1
	l = Fn17198(m, f, c+1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	if c <= 0 {
		goto c
	}
	x = c & 7
	if x == 0 {
		goto k
	}
	r = k
	s = l
	y = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(Z)
	z = s + 2
	A = 1
	B = r + A
	C = y - A
	if C != 0 {
		r = B
		s = z
		y = C
		goto l
	}
	D = B
	E = z
	F = c & -8
m:
	if uint32(c) < 8 {
		goto c
	}
	d = D
	e = E
	G = F + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aa)
	H = 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+H))) = uint16(ab)
	I = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+H))))
	*(*uint16)(unsafe.Add(a, uint32(e+I))) = uint16(ac)
	J = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+J))) = uint16(ad)
	n = 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	*(*uint16)(unsafe.Add(a, uint32(e+n))) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(ah)
	K = G - n
	if n < K {
		d = d + n
		e = e + 16
		G = K
		goto n
	}
c:
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(l+c<<1))) = uint16(ai)
	if c < -1 {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if o&16 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = o & 2
	if L != 0 {
		goto o
	}
	h = aj
p:
	if c == -1 {
		goto q
	}
	if c < h {
		goto r
	}
	N = h
s:
	q = N
t:
	if q <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	O = o | -32
v:
	am = O & 65519
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(am)
d:
	v = f
b:
	P = v
w:
	Q = P
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	X = Fn24556(m, k)
	a = m.M
	b = m.StepsLeft
	c = X
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	P = 0
	goto w
k:
	D = k
	E = l
	F = c
	goto m
o:
	h = 29
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L != 0 {
		goto x
	}
	i = ak
y:
	if h <= 0 {
		u = i
		goto e
	}
	p = i
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if al == 0 {
		u = p
		goto e
	}
	t = p + 2
	if uint32(t) < uint32(i+h<<1) {
		p = t
		goto z
	}
	u = t
e:
	q = (u - i) >> 1
	goto t
x:
	i = l0 + 10
	goto y
r:
	N = c
	goto s
u:
	O = o&31 | q<<5
	goto v
}
func Fn17628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, e, p, f, g, c, h, i, q, d, j, k, r, l, s int32
	var n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if o != 0 {
		e = 128
	} else {
		e = 2040
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b+l1>>14<<1+e))))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(l1)>>8)&62+p<<1))))
	g = f & 65535
	c = int32(uint32(l1) >> 4)
	h = c & 31
	if 0 <= f {
		i = 1
		q = int32(*(*uint16)(unsafe.Add(a, uint32(b+h<<(uint(i)%32)+g<<(uint(i)%32)))))
		n = q
	} else {
		d = 1
		j = 2
		k = b + g&32767<<(uint(d)%32) + c&24<<(uint(d)%32) + int32(uint32(h)>>(uint(j)%32))&6
		r = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
		l = c & 7 << (uint(d) % 32)
		s = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+2)))
		n = r<<(uint(l+j)%32)&196608 | s
	}
	return n + l1&15
}
func Fn17698(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, e, j, k, v, f, g, w, h, c, l, d, i int32
	var n, x, y, z, o, A, B, p, C, q, D, E int32
	_ = D
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r|s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if t&1 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e < 0 {
		goto e
	}
	j = e >> 5
f:
	switch j - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn17691(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17082(m, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	D = Fn17659(m, l0, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto l
	}
	p = B
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	q = C
	goto d
h:
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f < k {
		goto n
	}
	g = f >> 5
o:
	if uint32(g) <= uint32(k) {
		d = 65535
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto p
	}
	h = w
q:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h+0))))
	if c&63488 != 55296 {
		d = c
		goto c
	}
	if c&1024 == 0 {
		goto r
	}
	d = c
c:
	i = d
s:
	if 65535 < i {
		q = i
		goto d
	}
	goto i
e:
	j = u
	goto f
n:
	g = v
	goto o
p:
	h = l1 + 6
	goto q
r:
	if 1 == g {
		d = c
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if l&64512 != 56320 {
		d = c
		goto c
	}
	i = c<<10 + l - 56613888
	goto s
j:
	m.StepsLeft = b - 1
	x = Fn17348(m, n, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto a
	}
	goto k
b:
	m.StepsLeft = b
	return
l:
	p = l1 + 6
	goto m
}
func Fn17774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, q, g, k, r, s, t, f, l, h, n, o, p, u int32
	var v, i, w, j int32
	d = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < q {
		j = d
		goto c
	}
	g = 0
	if l2|base.B2i32(l3 == g) != 0 {
		goto e
	}
	k = g
f:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn17573(m, e+-60, l0, e+-4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < s {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn17773(m, 8596097, l1, 55131356, 0, p, p, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
d:
	m.StepsLeft = b - 1
	Fn17562(m, e+-60)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
e:
	k = base.B2i32(g <= l3)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = d
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	i = d
	goto d
i:
	f = 0
	if base.B2i32(l4 == f)|0 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l {
		goto b
	}
	if f < l3 {
		goto j
	}
	if l3 == f {
		goto k
	}
	n = 15
l:
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
b:
	i = f
	goto d
j:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(h)
	if l == -124 {
		o = h
		goto m
	}
	goto b
k:
	n = -124
	goto l
}
func Fn17775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, q, g, k, r, s, t, f, l, h, n, o, p, u int32
	var v, i, w, j int32
	d = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < q {
		j = d
		goto c
	}
	g = 0
	if l2|base.B2i32(l3 == g) != 0 {
		goto e
	}
	k = g
f:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn17574(m, e+-60, l0, e+-4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < s {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn17773(m, 8657107, l1, 55131366, 0, p, p, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
d:
	m.StepsLeft = b - 1
	Fn17562(m, e+-60)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
e:
	k = base.B2i32(g <= l3)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = d
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	i = d
	goto d
i:
	f = 0
	if base.B2i32(l4 == f)|0 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l {
		goto b
	}
	if f < l3 {
		goto j
	}
	if l3 == f {
		goto k
	}
	n = 15
l:
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
b:
	i = f
	goto d
j:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(h)
	if l == -124 {
		o = h
		goto m
	}
	goto b
k:
	n = -124
	goto l
}
func Fn17803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, n, o, p, q, r, s, t, u, v int32
	var g, w, x, y, e, z, A, B, C, D, E, F, G, H, f int32
	_, _, _ = p, x, G
	h = m.G0
	c = h + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	m.StepsLeft = b - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l4)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
b:
	e = 0
	if l1 == e {
		f = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = e
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		f = E
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+60))
	m.StepsLeft = b - 1
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	x = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, G, H, d, I, J, l, n, o, p, K, e, q, f, r int32
	var s, t, L, g, u, v, w, N, h, O, P, Q, R, S, x, y int32
	var z, A, T, i, B, j, C, D, E, U, k int32
	_ = P
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(G)+32))
	m.StepsLeft = a - 1
	d = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 12
	o = c + n
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	K = *(*int32)(unsafe.Add(b, uint32(l)+28))
	e = p * n
	q = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = q + 1
	if K <= f {
		g = 0
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l)))
	s = 12
	t = e + s
	L = *(*int32)(unsafe.Add(b, uint32(r+e+s)))
	if L < 0 {
		e = t
		q = f
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = f
	g = t + r
e:
	if g == 0 {
		goto b
	}
	u = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if J&1 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	h = Fn17080(m, 64)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	Fn17312(m, v, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < S {
		goto b
	}
i:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	y = 12
	z = c + y
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	T = *(*int32)(unsafe.Add(b, uint32(x)+28))
	i = A * y
	B = A
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = B + 1
	if T <= j {
		k = 0
		goto k
	}
	C = *(*int32)(unsafe.Add(b, uint32(x)))
	D = 12
	E = i + D
	U = *(*int32)(unsafe.Add(b, uint32(C+i+D)))
	if U < 0 {
		i = E
		B = j
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(z))) = j
	k = E + C
k:
	if k != 0 {
		u = k
		goto f
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn17318(m, v, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
h:
	m.StepsLeft = a - 1
	P = Fn17188(m, h, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17855(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, n, o, f, p, q, r, g, s, h, t, u, i, v int32
	var w, j, k, x, y, z, A, e int32
	_ = o
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	if n == 2 {
		goto b
	}
	o = 57645040
	f = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if p == f {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, _consts[107]))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	if s != 1 {
		h = f
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	if 0 < j {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[110]))
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, k+16, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	e = z
	goto a
b:
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	if 0 < v {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = w
	goto d
i:
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn17850(m, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = t
	m.StepsLeft = b - 1
	Fn17098(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[111])) = 10917
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	*(*int32)(unsafe.Add(a, _consts[107])) = 2
	j = i
	goto d
f:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(q)
	goto g
c:
	goto i
h:
	g = 1
	*(*int32)(unsafe.Add(a, _consts[107])) = g
	h = g
	goto c
e:
	m.StepsLeft = b
	return 0
}
func Fn17886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, w, x, y, z, A, c, B, i, C, j, k, g, l, n int32
	var D, h, o, p, E, q, F, r, G, d, H, e, s, I, t, J int32
	var u, v int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(f)+32))
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			x = *(*int32)(unsafe.Add(a, uint32(b)))
			y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
			d = y + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				z = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if z <= l1 {
					A = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = A - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if B != 0 {
						i = 128
					} else {
						i = 2040
					}
					C = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+i))))
					j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+C<<1))))
					k = j & 65535
					g = int32(uint32(l1) >> 4)
					l = g & 31
					if 0 <= j {
						n = 1
						D = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
						r = D
					} else {
						h = 1
						o = 2
						p = c + k&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(l)>>(uint(o)%32))&6
						E = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
						q = g & 7 << (uint(h) % 32)
						F = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+2)))
						r = E<<(uint(q+o)%32)&196608 | F
					}
					d = r + l1&15
				}
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = G - 1
			}
		}
		H = int32(*(*uint16)(unsafe.Add(a, uint32(w+d<<1))))
		e = H
	} else {
		e = 1
	}
	s = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(I) <= uint32(e) {
		t = 2
	} else {
		t = 0
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	if uint32(e) < uint32(J) {
		u = s
	} else {
		u = t
	}
	if 65025 < uint32(e) {
		v = s
	} else {
		v = u
	}
	return v
}
func Fn17897(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, h, c, i, j, k, l, n, o, p, q, r, f, s int32
	var t, u, v, w, x, y, z, A int32
	_, _ = x, z
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55169116
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+296))
	if e != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+300))
	if c != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	m.StepsLeft = a - 1
	Fn17363(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+308))
	m.StepsLeft = a - 1
	Fn17405(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+312))
	m.StepsLeft = a - 1
	Fn17841(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+316))
	if f != 0 {
		goto i
	}
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	m.StepsLeft = a - 1
	Fn17305(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+324)) = 0
	m.StepsLeft = a - 1
	x = Fn17525(m, l0+88)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn17194(m, l0+24)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
c:
	m.StepsLeft = a - 1
	Fn17593(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn17095(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	s = Fn17666(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, d, k, l, n, o, p, f, q, r, s, g, t, h int32
	var i, u, v, w, x, y, z, A, B int32
	_ = x
	j = m.G0
	c = j - 176
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	e = l0 + 80
	m.StepsLeft = a - 1
	d = Fn18022(m, c+12, c+8, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	m.StepsLeft = a - 1
	n = Fn18024(m, d, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn18023(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = c + 176
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	f = Fn17188(m, c+112, l0+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17205(m, f, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(d)+32))
	h = int32(*(*int16)(unsafe.Add(b, uint32(d)+28)))
	if h < g {
		goto d
	}
	i = h >> 5
e:
	m.StepsLeft = a - 1
	u = Fn17232(m, r, d+24, g, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17698(m, p, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17194(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn18024(m, d, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	goto c
d:
	i = t
	goto e
}
func Fn18137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, d, l, n, e, f, g, o, p, b, q, r, h, c int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		c = -1
		goto b
	}
	switch l1 {
	case 0:
		b = 2048
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		c = 16
		goto b
	case 7:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return -1
b:
	return c
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if r&b != 0 {
		goto i
	}
	h = 16
j:
	c = h
	goto b
e:
	b = 1024
	goto a
h:
	b = 2
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	return p >> 12
f:
	b = 1
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = n & 768
	if e == 512 {
		goto k
	}
	f = 25
l:
	if e != 0 {
		goto m
	}
	g = 16
n:
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if k&12 != 0 {
		goto o
	}
	d = 21
p:
	return d
o:
	d = 20
	goto p
k:
	f = 24
	goto l
m:
	g = f
	goto n
i:
	h = 17
	goto j
}
func Fn18221(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[112]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[112]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[113]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[112]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[112]))))
	return int32(base.Ui32(int32(28672))>>(uint(i)%32)) & d
}
func Fn18224(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i, j int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[114]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[114]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 5364
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[115]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[114]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[114]))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[116])))
	return j & d
}
func Fn18355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[112]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[112]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4876
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[113]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[112]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[112]))))
	return int32(base.Ui32(int32(-323586))>>(uint(i)%32)) & d
}
func Fn18493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, k, e, l, n, o, p, f, g, q, h, i int32
	var r int64
	m.StepsLeft = b - 1
	c = Fn24556(m, l1)
	a = m.M
	b = m.StepsLeft
	if c <= 34 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn17080(m, c+12)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n != 0 {
		goto e
	}
f:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	f = d
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	m.StepsLeft = b - 1
	Fn18466(m, f, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h&1 != 0 {
		goto g
	}
	if h == 0 {
		goto h
	}
	i = 16
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
h:
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = 34
	goto b
a:
	m.StepsLeft = b
	return
d:
	f = e
	g = c
	goto b
e:
	m.StepsLeft = b - 1
	Fn17082(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	i = 65808
	goto i
}
func Fn18588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, f, i, j, k, l, n, o, p, g, e, q, r, s, t int32
	var h, u int32
	_ = n
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	c = l0 + 52
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 61
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	m.StepsLeft = b - 1
	n = Fn17149(m, c, k, l, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p <= 0 {
		goto a
	}
	g = 0
	e = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q+e)))
	m.StepsLeft = b - 1
	s = Fn18584(m, l0+4, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	h = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h < u {
		g = h
		e = e + 4
		goto c
	}
	goto a
	goto a
}
func Fn18612(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, e, n, o, p, f, q, g, d, r, s, t int32
	var u, h int32
	_ = l
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	if k == 2 {
		goto c
	}
	l = 57646788
	e = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if n == e {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	if p == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	if q != 1 {
		g = e
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[118]))
	if h <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto a
i:
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17098(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[119])) = 11368
	m.StepsLeft = b - 1
	d = Fn17443(m, 0, 8411667, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 55393480
	m.StepsLeft = b - 1
	Fn17428(m, d, 9076941, c+12, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d != 0 {
		goto j
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[118])) = u
	*(*int32)(unsafe.Add(a, _consts[117])) = 2
	goto a
f:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(o)
	goto g
d:
	goto i
h:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[117])) = f
	g = f
	goto d
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn17405(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn18635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, k, l, d, e, f, a, g, n, h, i, c int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l != 0 {
		goto b
	}
	d = l0 + 4
c:
	e = j<<1 + d
	f = e + l1<<1
	a = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if a&63488 != 55296 {
		c = a
		goto a
	}
	if a&1024 == 0 {
		goto d
	}
	if l1 <= 0 {
		c = a
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if i&64512 != 55296 {
		c = a
		goto a
	}
	c = a + i<<10 - 56613888
a:
	return c
b:
	d = k
	goto c
d:
	g = l1 + 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if g == n {
		c = a
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(e+g<<1))))
	if h&64512 != 56320 {
		c = a
		goto a
	}
	return a<<10 + h - 56613888
}
func Fn18661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, p, h, q, i, r, j, f, s, g, k, l, t, n, u int32
	var v, o, w, x, y, z, A, e int32
	d = 0
	m.StepsLeft = b - 1
	c = Fn17085(m, l1, 55393668, 55393752, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		e = d
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if h&1 != 0 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if i&1 != 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto d
	}
	f = j >> 5
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto f
	}
	k = g >> 5
g:
	if f != k {
		e = d
		goto a
	}
	l = l0 + 4
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g&2 != 0 {
		goto h
	}
	n = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if v&2 != 0 {
		goto j
	}
	o = u
k:
	m.StepsLeft = b - 1
	w = Fn24543(m, o, n, f<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(w == 0) == 0 {
		e = d
		goto a
	}
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if x != y {
		e = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+69)))
	e = base.B2i32(z == A)
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q&1 != 0 {
		goto l
	}
	e = d
	goto a
d:
	f = r
	goto e
f:
	k = s
	goto g
h:
	n = c + 10
	goto i
j:
	o = l0 + 10
	goto k
}
func Fn18695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, f, ai, u, C, aj, D, v, ak, al, w, x, am, y, E, c int32
	var F, G, H, h, I, p, J, b, K, an, ao, L, ap, aq, ar, k int32
	var l, N, O, d, q, P, Q, R, as, S, at, au, z, T, U, V int32
	var av, W, aw, ax, r, i, ay, X, az, aA, aB, n, o, Y, Z, e int32
	var s, aa, ab, ac, aC, ad, aD, aE, A, ae, af, ag, aF, ah, aG, aH int32
	var t, j, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if u < 0 {
		goto n
	}
	C = u >> 5
o:
	if uint32(C) <= uint32(g) {
		p = 65535
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u&2 != 0 {
		goto p
	}
	D = aj
q:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+D))))
	if v&64512 != 55296 {
		p = v
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak <= g+1 {
		p = v
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if w < 0 {
		goto r
	}
	x = w >> 5
s:
	if uint32(x) <= uint32(g) {
		h = 65535
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w&2 != 0 {
		goto t
	}
	y = am
u:
	E = y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if c&63488 != 55296 {
		h = c
		goto a
	}
	if c&1024 == 0 {
		goto v
	}
	if g <= 0 {
		h = c
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(E-2))))
	if H&64512 != 55296 {
		h = c
		goto a
	}
	h = c + H<<10 - 56613888
a:
	I = h
w:
	b = I
x:
	K = base.B2i32(b == l1)
	if b == l1 {
		B = K
		goto i
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if an&1 == 0 {
		B = K
		goto i
	}
	if uint32(b) <= 55295 {
		goto y
	}
	if uint32(b) <= 65535 {
		goto z
	}
	if 1114111 < uint32(b) {
		k = 3596
		goto d
	}
	if 919551 < uint32(b) {
		k = 13368
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[120]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aq<<1)+uint32(_consts[121]))))
	k = b&31 + ar<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[121]))))
	if l&8 == 0 {
		goto A
	}
	N = int32(uint32(l)>>3) & 8190
	O = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[122]))))
	if 0 <= O {
		goto j
	}
	if b == 73 {
		i = 305
		goto b
	}
	if b != 304 {
		goto j
	}
	i = 105
b:
	if uint32(l1) <= 55295 {
		goto B
	}
	if uint32(l1) <= 65535 {
		goto C
	}
	if 1114111 < uint32(l1) {
		n = 3596
		goto e
	}
	if 919551 < uint32(l1) {
		n = 13368
		goto e
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[120]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+aA<<1)+uint32(_consts[121]))))
	n = l1&31 + aB<<2
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[121]))))
	if o&8 == 0 {
		goto D
	}
	Y = int32(uint32(o)>>3) & 8190
	Z = int32(*(*int16)(unsafe.Add(a, uint32(Y)+uint32(_consts[122]))))
	if 0 <= Z {
		goto k
	}
	if l1 == 73 {
		j = 305
		goto c
	}
	if l1 != 304 {
		goto k
	}
	j = 105
c:
	B = base.B2i32(i == j)
i:
	return B
h:
	if p&63488 == 55296 {
		goto E
	}
	J = p
F:
	b = J
	goto x
n:
	C = ai
	goto o
p:
	D = f + 6
	goto q
r:
	x = al
	goto s
t:
	y = f + 6
	goto u
v:
	F = g + 1
	if F == x {
		h = c
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y+F<<1))))
	if G&64512 != 56320 {
		h = c
		goto a
	}
	I = c<<10 + G - 56613888
	goto w
E:
	J = -1
	goto F
f:
	i = r
	goto b
y:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[121]))))
	k = b&31 + ao<<2
	goto d
z:
	if uint32(b) < 56320 {
		goto G
	}
	L = 0
H:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+L)+uint32(_consts[121]))))
	k = b&31 + ap<<2
	goto d
G:
	L = 640
	goto H
A:
	if l&2 == 0 {
		r = b
		goto f
	}
	i = b + base.I32_extend16_s(l)>>7
	goto b
j:
	d = O & 65535
	if d&512 != 0 {
		r = b
		goto f
	}
	q = N + 55325154
	if d&16 != 0 {
		goto I
	}
	P = 0
J:
	if P == 0 {
		goto K
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[123]))))
	R = 0
	if d&256 == R {
		goto L
	}
	S = q + Q<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	z = at<<16 | au
M:
	if d&1024 != 0 {
		goto N
	}
	T = z
O:
	i = b + T
	goto b
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(U)%32))^int64(int32(-1)))&d)+uint32(_consts[123]))))
	if d&256 == 0 {
		goto P
	}
	W = q + V<<2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	r = aw<<16 | ax
	goto f
Q:
	if d&1 == 0 {
		r = b
		goto f
	}
	U = 0
	goto l
I:
	P = l & 2
	goto J
K:
	if d&2 == 0 {
		goto Q
	}
	U = 1
	goto l
L:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(q+Q<<1))))
	z = as
	goto M
N:
	T = R - z
	goto O
P:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(q+V<<1))))
	i = av
	goto b
g:
	j = t
	goto c
B:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[121]))))
	n = l1&31 + ay<<2
	goto e
C:
	if uint32(l1) < 56320 {
		goto R
	}
	X = 0
S:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+X)+uint32(_consts[121]))))
	n = l1&31 + az<<2
	goto e
R:
	X = 640
	goto S
D:
	if o&2 == 0 {
		t = l1
		goto g
	}
	j = l1 + base.I32_extend16_s(o)>>7
	goto c
k:
	e = Z & 65535
	if e&512 != 0 {
		t = l1
		goto g
	}
	s = Y + 55325154
	if e&16 != 0 {
		goto T
	}
	aa = 0
U:
	if aa == 0 {
		goto V
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[123]))))
	ac = 0
	if e&256 == ac {
		goto W
	}
	ad = s + ab<<2
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	A = aD<<16 | aE
X:
	if e&1024 != 0 {
		goto Y
	}
	ae = A
Z:
	j = l1 + ae
	goto c
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(af)%32))^int64(int32(-1)))&e)+uint32(_consts[123]))))
	if e&256 == 0 {
		goto aa
	}
	ah = s + ag<<2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	t = aG<<16 | aH
	goto g
ab:
	if e&1 == 0 {
		t = l1
		goto g
	}
	af = 0
	goto m
T:
	aa = o & 2
	goto U
V:
	if e&2 == 0 {
		goto ab
	}
	af = 1
	goto m
W:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s+ab<<1))))
	A = aC
	goto X
Y:
	ae = ac - A
	goto Z
aa:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ag<<1))))
	j = aF
	goto c
}
func Fn18757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, g, l, n, o, c, p, f, q, e, r, s, h, t, u int32
	var v, d, w, i int32
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn18755(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if n <= 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	j = Fn18754(m, l0, l1, l2)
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
d:
	o = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	c = Fn17080(m, 16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = 55395024
	m.StepsLeft = a - 1
	e = Fn18745(m, c, o)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < s {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+4))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = a - 1
	Fn17593(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = d
	goto e
f:
	f = 0
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f < q {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	d = f
	goto b
}
func Fn18768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, j, f, k, l, n, o, p, g, q, r, h, s, i, c int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55395128
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if d < e {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn17080(m, 16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	h = Fn18768(m, g, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i <= 0 {
		goto a
	}
	c = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
a:
	m.StepsLeft = b
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = 7
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn17080(m, 36)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	n = Fn18765(m, f, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = 7
	goto c
}
func Fn18782(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d float64
	var e, f, i, j, k int32
	var l, n, o, p int64
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	case 6:
		goto g
	case 7:
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return d
i:
	p = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	h = Fn24475(m, float64(10), base.F64_convert_i32_s(f))
	b = m.M
	a = m.StepsLeft
	d = base.F64_convert_i64_s(base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(h, base.F64_convert_i64_s(p)))))
	goto a
h:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a
	return base.F64_convert_i32_s(k)
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a
	return base.F64_convert_i32_s(j)
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a
	return base.F64_convert_i32_s(i)
e:
	o = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a
	return base.F64_convert_i64_s(o)
d:
	n = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a
	return base.F64_convert_i64_s(n)
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f != 0 {
		goto i
	}
	l = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a
	return base.F64_convert_i64_s(l)
b:
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn24475(m, float64(10), base.F64_convert_i32_s(e))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.F64_mul(g, c)
}
func Fn18798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, f, q, aa, ab, ac, ad, g, ae, af, ag, c, ah, h, ai, e int32
	var aj, i, r, s, ak, t, u, v, w, j, x, y, al, z, am, A int32
	var B, C, an, k, D, E, ao, F, ap, G, H, I, J, aq, K, ar int32
	var L, N, O, as, l, n, P, at, o, au, Q, R, S, av, p, T int32
	var U, aw, d, V, ax, ay, W, az, aA, X, aB, aC, aD, aE, aF, aG int32
	var Y int32
	_, _ = ax, az
	Z = m.G0
	f = Z - 128
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn18506(m, f, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn18710(m, l1+96, g, l3)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag <= 0 {
		goto e
	}
	W = 5
f:
	m.StepsLeft = b - 1
	az = Fn18504(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aB = Fn18536(m, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, X, aB, W)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Y = aF
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = Y
	m.G0 = f + 128
	m.StepsLeft = b
	return
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ab = Fn18536(m, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(aa+ab<<2)+108))
		Y = ad
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	c = f - -64
	m.StepsLeft = b - 1
	Fn18759(m, c, q, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	h = 5
	ai = m.G0
	e = ai - 32
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if i < 0 {
		goto h
	}
	r = i >> (uint(h) % 32)
i:
	switch r - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
c:
	d = -1
a:
	m.G0 = e + 32
	if d < 0 {
		goto o
	}
	V = d
p:
	m.StepsLeft = b - 1
	ax = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	W = V
	goto f
n:
	p = 0
	T = 5
	U = 55393640
	m.StepsLeft = b - 1
	aw = Fn17208(m, c, p, T, U, p, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	if aw == p {
		d = h
		goto a
	}
	goto c
m:
	l = 4
	n = 0
	P = 55393620
	m.StepsLeft = b - 1
	at = Fn17208(m, c, n, l, P, n, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	if at == n {
		d = l
		goto a
	}
	o = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if Q < o {
		goto q
	}
	R = Q >> 5
r:
	S = 55393630
	m.StepsLeft = b - 1
	av = Fn17208(m, c, o, R, S, 0, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	if av != 0 {
		goto c
	}
	d = o
	goto a
l:
	k = 0
	D = 3
	E = 55393596
	m.StepsLeft = b - 1
	ao = Fn17208(m, c, k, D, E, k, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	if ao == k {
		goto s
	}
	F = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if G < F {
		goto t
	}
	H = G >> 5
u:
	I = 55393604
	J = 0
	m.StepsLeft = b - 1
	aq = Fn17208(m, c, F, H, I, J, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	if aq == J {
		goto v
	}
	K = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if L < K {
		goto w
	}
	N = L >> 5
x:
	O = 55393612
	m.StepsLeft = b - 1
	as = Fn17208(m, c, K, N, O, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	if as != 0 {
		goto c
	}
	d = 3
	goto a
k:
	j = 0
	x = 2
	y = 55393584
	m.StepsLeft = b - 1
	al = Fn17208(m, c, j, x, y, j, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	if al == j {
		goto y
	}
	z = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if A < z {
		goto z
	}
	B = A >> 5
A:
	C = 55393590
	m.StepsLeft = b - 1
	an = Fn17208(m, c, z, B, C, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if an != 0 {
		goto c
	}
	d = 7
	goto a
j:
	s = 6
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i&2 != 0 {
		goto B
	}
	t = ak
C:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if u == 49 {
		goto D
	}
	v = -1
E:
	if u == 48 {
		goto F
	}
	w = v
G:
	d = w
	goto a
h:
	r = aj
	goto i
B:
	t = c + s
	goto C
D:
	v = 7
	goto E
F:
	w = s
	goto G
y:
	d = 6
	goto a
z:
	B = am
	goto A
s:
	d = 1
	goto a
t:
	H = ap
	goto u
v:
	d = 2
	goto a
w:
	N = ar
	goto x
q:
	R = au
	goto r
o:
	V = h
	goto p
}
func Fn18825(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, g, e, o, h, p, q, r, s, f, t, i int32
	var u, v, w, x, c int32
	if l0 == l1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch j - 1 {
	case 0, 1:
		goto e
	default:
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	switch g - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
c:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto c
g:
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == f {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn17080(m, 84)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i == 0 {
		c = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	w = Fn18267(m, i, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
	goto a
f:
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == e {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn17080(m, 2848)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	r = Fn18452(m, h, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
	goto a
}
func Fn18844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, i, d, j, k, f, c, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = g, q
	if l1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < i {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn17302(m, 11486, 11487, 0, l2<<1, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < k {
		goto b
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 10741
b:
	f = 0
	m.StepsLeft = a - 1
	c = Fn18846(m, l0, f, l2, f, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	if n <= 0 {
		goto f
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17305(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
d:
	e = 0
	m.StepsLeft = a - 1
	g = Fn18845(m, l0, e, l2, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+16))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, -1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+20))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var b, c, w, x, y, o, g, d, z, A, B, p, h, q, i, j int32
	var k, l, r, s, t, n, u, f, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= c {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+(c^-1)))))
	o = 1 - c
	g = x | y<<8
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= d {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b-d))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+(d^-1)))))
	p = 1 - d
	h = A | B<<8
e:
	q = g - h
	if q <= 0 {
		goto f
	}
	i = h
g:
	j = 0
	if i == j {
		f = j
		goto a
	}
	k = b + o
	l = b + p
	r = i
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == t {
		goto i
	}
	f = s - t
a:
	if f != 0 {
		goto j
	}
	v = q
k:
	m.StepsLeft = e
	return v
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	o = c + 1
	g = w
	goto c
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	p = d + 1
	h = z
	goto e
f:
	i = g
	goto g
i:
	n = 1
	u = r - n
	if u != 0 {
		k = k + n
		l = l + n
		r = u
		goto h
	}
	f = j
	goto a
j:
	v = f
	goto k
}
func Fn18879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, q, r, s, t, g, h, e, u, i, d, j, k, v, f, l int32
	var w, n, o, p int32
	m.StepsLeft = c - 1
	b = Fn17080(m, 32)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		s = *(*int32)(unsafe.Add(a, uint32(r)))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		g = *(*int32)(unsafe.Add(a, uint32(t+l1<<3)))
		h = g >> 31
		e = s + (g ^ h - h) + l2 + 1
		if l4 != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l4)+4))
			i = u
		} else {
			i = 0
		}
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b))) = 55397452
		j = l3*37 + i + 298634171
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		if base.B2i32(e == d)|base.B2i32(l3 <= d) == d {
			k = 32
			v = base.I32_div_s(l3-k, k)
			f = e
			l = d
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				n = w + l*37
				o = f + v + 1
				if uint32(o) < uint32(e+l3) {
					f = o
					l = n
					continue
				}
				break
				break
			}
			p = n
		} else {
			p = d
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + j*37
	} else {
	}
	m.StepsLeft = c
	return b
}
func Fn18939(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, d, s, c, t, k, l, e, n, o, u, p, v, w int32
	var f, q, x, y, z, A, B, g, r, C, D, E int32
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h < i {
		goto c
	}
d:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if C != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	j = i
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(s+d<<2)))
	if c != 0 {
		goto g
	}
	g = j
h:
	r = d + 1
	if r < g {
		j = g
		d = r
		goto f
	}
	goto d
g:
	m.StepsLeft = a - 1
	Fn17562(m, c+56)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < k {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if x != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = B
		goto h
	}
a:
	m.StepsLeft = a
	return
i:
	l = 0
	e = l
	n = k
	o = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(u+e)))
	if p != 0 {
		goto n
	}
	f = n
o:
	q = o + 1
	if q < f {
		e = e + 4
		n = f
		o = q
		goto m
	}
	goto j
n:
	m.StepsLeft = a - 1
	Fn17095(m, p)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = w
	goto o
k:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17082(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17082(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18988(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, E, e, f, p, F, ao, q, r, ap, g, G, H, s, I, J int32
	var K, L, N, O, t, P, c, aq, Q, h, d, u, ar, R, v, as int32
	var S, i, T, U, w, V, at, x, W, X, Y, y, j, Z, au, aa int32
	var ab, k, z, av, ac, ad, ae, A, B, af, aw, l, ag, ax, C, n int32
	var ah, ai, D, aj, ak, al, o, ay, am, az, aA int32
	_ = az
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < 0 {
		goto b
	}
	e = E >> 5
c:
	f = e >> 31 & e
	p = e - f
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if F&1 != 0 {
		t = -1
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = base.I32_extend16_s(F)
	if q&2 != 0 {
		goto e
	}
	r = ao
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q < 0 {
		goto g
	}
	g = q >> 5
h:
	if f < g {
		goto i
	}
	G = g
j:
	H = 0
	if H <= f {
		goto k
	}
	s = H
l:
	I = g - s
	if p < I {
		goto m
	}
	J = I
n:
	K = 0
	if K <= p {
		goto o
	}
	L = K
p:
	m.StepsLeft = b - 1
	N = Fn17119(m, r+s<<1, L, 55399632, 12)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto q
	}
	O = -1
r:
	t = O
d:
	if 0 <= t {
		goto s
	}
t:
	m.StepsLeft = b
	return
b:
	e = an
	goto c
e:
	r = l1 + 6
	goto f
g:
	g = ap
	goto h
i:
	G = f
	goto j
k:
	s = G
	goto l
m:
	J = p
	goto n
o:
	L = J
	goto p
q:
	O = (N - r) >> 1
	goto r
s:
	P = 47
	c = t + 12
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if Q < 0 {
		goto u
	}
	h = Q >> 5
v:
	if c < h {
		goto w
	}
	d = h
x:
	u = h - d
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if R&2 != 0 {
		goto y
	}
	v = ar
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = base.I32_extend16_s(R)
	if S < 0 {
		goto A
	}
	i = S >> 5
B:
	if d < i {
		goto C
	}
	T = i
D:
	U = 0
	if U <= d {
		goto E
	}
	w = U
F:
	V = 0
	at = m.G0
	x = at - 16
	m.G0 = x
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(P)
	W = i - w
	if u < W {
		goto G
	}
	X = W
H:
	Y = 0
	if Y <= u {
		goto I
	}
	y = Y
J:
	if y <= 0 {
		k = V
		goto a
	}
	j = v + w<<1
	Z = y << 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if P == au {
		goto L
	}
	aa = 2
	ab = Z - aa
	if ab != 0 {
		j = j + aa
		Z = ab
		goto K
	}
	k = V
a:
	m.G0 = x + 16
	if k != 0 {
		goto M
	}
	z = -1
N:
	if z < 0 {
		goto O
	}
	ae = z
P:
	A = ae - c
	B = l0 + 260
	af = 25
	aw = m.G0
	l = aw - 16
	m.G0 = l
	ag = 0
	if base.B2i32(B == ag)|0 == ag {
		goto Q
	}
R:
	m.G0 = l + 16
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(aA)
	goto t
u:
	h = aq
	goto v
w:
	d = c
	goto x
y:
	v = l1 + 6
	goto z
A:
	i = as
	goto B
C:
	T = d
	goto D
E:
	w = T
	goto F
G:
	X = u
	goto H
I:
	y = X
	goto J
L:
	k = j
	goto a
M:
	z = (k - v) >> 1
	goto N
O:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ac < 0 {
		goto S
	}
	ad = ac >> 5
T:
	ae = ad
	goto P
S:
	ad = av
	goto T
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < 0 {
		goto U
	}
	n = C >> 5
V:
	if c < n {
		goto W
	}
	ah = n
X:
	ai = 0
	if ai <= c {
		goto Y
	}
	D = ai
Z:
	aj = n - D
	if A < aj {
		goto aa
	}
	ak = aj
ab:
	al = 0
	if al <= A {
		goto ac
	}
	o = al
ad:
	if o <= af {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	m.StepsLeft = b - 1
	az = Fn17136(m, B, af, o, l+12)
	a = m.M
	b = m.StepsLeft
	goto R
U:
	n = ax
	goto V
W:
	ah = c
	goto X
Y:
	D = ah
	goto Z
aa:
	ak = A
	goto ab
ac:
	o = ak
	goto ad
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if C&2 != 0 {
		goto ag
	}
	am = ay
ah:
	m.StepsLeft = b - 1
	Fn17108(m, D<<1+am, B, o)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	am = l1 + 6
	goto ah
}
func Fn19033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, bI, c, aJ, aK, h, aL, s, t, aM, u, bJ, bK, aN, v, aO int32
	var w, x, aP, bL, y, z, A, i, B, bM, bN, aQ, aR, C, D, E int32
	var F, aS, G, aT, bO, aU, bP, bQ, aV, d, bR, bS, bT, H, bU, aW int32
	var aX, aY, aZ, j, a0, I, J, a1, K, bV, bW, a2, L, a3, N, O int32
	var a4, bX, P, Q, R, k, S, bY, bZ, a5, a6, T, U, V, W, a7 int32
	var X, a8, b0, a9, b1, b2, ba, e, bb, Y, bc, Z, aa, ab, l, bd int32
	var ac, ad, be, bf, bg, bh, n, bi, ae, af, bj, ag, b3, b4, bk, ah int32
	var bl, ai, aj, bm, b5, ak, al, am, o, an, b6, b7, bn, bo, ao, ap int32
	var aq, ar, bp, as, bq, b8, br, b9, ca, bs, f, bt, bu, bv, bw, p int32
	var bx, at, au, by, av, cb, cc, bz, aw, bA, ax, ay, bB, cd, az, aA int32
	var aB, q, aC, ce, cf, bC, bD, aD, aE, aF, aG, bE, aH, bF, cg, bG int32
	var ch, ci, bH, g, r int32
	var cj, ck, cl int64
	aI = 0
	bI = m.G0
	c = bI - 32
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ != 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP <= 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	z = aP
	A = aI
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(z+A) >> 1)
	B = *(*int32)(unsafe.Add(a, uint32(bL+i<<2)))
	if 0 <= B {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aQ = bN + B&2147483647
p:
	m.StepsLeft = b - 1
	aR = Fn24549(m, l2, aQ)
	a = m.M
	b = m.StepsLeft
	if aR < 0 {
		goto q
	}
	if aR == 0 {
		E = i
		F = y
		goto f
	}
	C = z
	D = i + 1
r:
	if D < C {
		z = C
		A = D
		goto n
	}
	d = 0
a:
	if d == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	m.StepsLeft = b - 1
	m.T0[bS].(func(*base.Module, int32, int32, int32))(m, c+8, l4, l5)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto t
	}
	cj = *(*int64)(unsafe.Add(a, uint32(c)+21))
	*(*int64)(unsafe.Add(a, uint32(l3)+13)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cl
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bU == 0 {
		goto g
	}
	aW = 1
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aY != 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if a4 <= 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Q = a4
	R = aX
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(uint32(Q+R) >> 1)
	S = *(*int32)(unsafe.Add(a, uint32(bX+k<<2)))
	if 0 <= S {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a5 = bZ + S&2147483647
y:
	m.StepsLeft = b - 1
	a6 = Fn24549(m, H, a5)
	a = m.M
	b = m.StepsLeft
	if a6 < 0 {
		goto z
	}
	if a6 == 0 {
		V = k
		W = P
		goto h
	}
	T = Q
	U = k + 1
A:
	if U < T {
		Q = T
		R = U
		goto w
	}
	e = 0
b:
	if e != 0 {
		r = aW
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if base.B2i32(Y == 0)|base.B2i32(Y != bc) != 0 {
		ac = Y
		ad = bc
		goto i
	}
	Z = bb + 1
	aa = 8665326
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if l == 0 {
		ac = l
		ad = ab
		goto i
	}
	bd = 1
	if l == ab {
		Z = Z + bd
		aa = aa + bd
		goto B
	}
	ac = l
	ad = ab
i:
	if ac-ad == 0 {
		goto g
	}
	be = 8665325
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bg != 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bm <= 0 {
		goto D
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	al = bm
	am = bf
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(uint32(al+am) >> 1)
	an = *(*int32)(unsafe.Add(a, uint32(b5+o<<2)))
	if 0 <= an {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bn = b7 + an&2147483647
G:
	m.StepsLeft = b - 1
	bo = Fn24549(m, be, bn)
	a = m.M
	b = m.StepsLeft
	if bo < 0 {
		goto H
	}
	if bo == 0 {
		aq = o
		ar = ak
		goto j
	}
	ao = al
	ap = o + 1
I:
	if ap < ao {
		al = ao
		am = ap
		goto E
	}
	f = 0
c:
	if f != 0 {
		r = aW
		goto e
	}
g:
	bt = 8820243
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bv != 0 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bB <= 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aA = bB
	aB = bu
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(uint32(aA+aB) >> 1)
	aC = *(*int32)(unsafe.Add(a, uint32(cd+q<<2)))
	if 0 <= aC {
		goto M
	}
	cf = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bC = cf + aC&2147483647
N:
	m.StepsLeft = b - 1
	bD = Fn24549(m, bt, bC)
	a = m.M
	b = m.StepsLeft
	if bD < 0 {
		goto O
	}
	if bD == 0 {
		aF = q
		aG = az
		goto k
	}
	aD = aA
	aE = q + 1
P:
	if aE < aD {
		aA = aD
		aB = aE
		goto L
	}
	g = 0
d:
	r = base.B2i32(g != 0)
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return r
f:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS != 0 {
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+E<<2)))
	aV = bQ
R:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aV
	d = 1
	goto a
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aK <= 0 {
		goto S
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = aK
	t = aI
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s + t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+aM&-2))))
	if u < aL {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = bK + u + (0 - aL)
V:
	v = int32(uint32(aM) >> 1)
	m.StepsLeft = b - 1
	aO = Fn24549(m, l2, aN)
	a = m.M
	b = m.StepsLeft
	if aO < 0 {
		goto W
	}
	if aO == 0 {
		E = v
		F = h
		goto f
	}
	w = s
	x = v + 1
X:
	if x < w {
		s = w
		t = x
		goto T
	}
	d = 0
	goto a
S:
	d = 0
	goto a
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = bJ + u
	goto V
W:
	w = v
	x = t
	goto X
m:
	d = 0
	goto a
o:
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aQ = bM + B
	goto p
q:
	C = i
	D = A
	goto r
Q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aS+E<<1))))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if aT <= G {
		goto Y
	}
	aU = G
Z:
	aV = aU | 1610612736
	goto R
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aU = bO + (G - aT)
	goto Z
s:
	r = 0
	goto e
t:
	m.StepsLeft = b
	return 0
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 != 0 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+V<<2)))
	ba = b2
ab:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ba
	e = 1
	goto b
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aZ <= 0 {
		goto ac
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = aZ
	J = aX
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = I + J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aY+a1&-2))))
	if K < a0 {
		goto ae
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = bW + K + (0 - a0)
af:
	L = int32(uint32(a1) >> 1)
	m.StepsLeft = b - 1
	a3 = Fn24549(m, H, a2)
	a = m.M
	b = m.StepsLeft
	if a3 < 0 {
		goto ag
	}
	if a3 == 0 {
		V = L
		W = j
		goto h
	}
	N = I
	O = L + 1
ah:
	if O < N {
		I = N
		J = O
		goto ad
	}
	e = 0
	goto b
ac:
	e = 0
	goto b
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = bV + K
	goto af
ag:
	N = L
	O = J
	goto ah
v:
	e = 0
	goto b
x:
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a5 = bY + S
	goto y
z:
	T = k
	U = R
	goto A
aa:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(a7+V<<1))))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if a8 <= X {
		goto ai
	}
	a9 = X
aj:
	ba = a9 | 1610612736
	goto ab
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	a9 = b0 + (X - a8)
	goto aj
j:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp != 0 {
		goto ak
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+aq<<2)))
	bs = ca
al:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bs
	f = 1
	goto c
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bh <= 0 {
		goto am
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ae = bh
	af = bf
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = ae + af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bg+bj&-2))))
	if ag < bi {
		goto ao
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = b4 + ag + (0 - bi)
ap:
	ah = int32(uint32(bj) >> 1)
	m.StepsLeft = b - 1
	bl = Fn24549(m, be, bk)
	a = m.M
	b = m.StepsLeft
	if bl < 0 {
		goto aq
	}
	if bl == 0 {
		aq = ah
		ar = n
		goto j
	}
	ai = ae
	aj = ah + 1
ar:
	if aj < ai {
		ae = ai
		af = aj
		goto an
	}
	f = 0
	goto c
am:
	f = 0
	goto c
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bk = b3 + ag
	goto ap
aq:
	ai = ah
	aj = af
	goto ar
D:
	f = 0
	goto c
F:
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bn = b6 + an
	goto G
H:
	ao = o
	ap = am
	goto I
ak:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bp+aq<<1))))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if bq <= as {
		goto as
	}
	br = as
at:
	bs = br | 1610612736
	goto al
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	br = b8 + (as - bq)
	goto at
k:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE != 0 {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+aF<<2)))
	bH = ci
av:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bH
	g = 1
	goto d
J:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if bw <= 0 {
		goto aw
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = bw
	au = bu
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = at + au
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv+by&-2))))
	if av < bx {
		goto ay
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = cc + av + (0 - bx)
az:
	aw = int32(uint32(by) >> 1)
	m.StepsLeft = b - 1
	bA = Fn24549(m, bt, bz)
	a = m.M
	b = m.StepsLeft
	if bA < 0 {
		goto aA
	}
	if bA == 0 {
		aF = aw
		aG = p
		goto k
	}
	ax = at
	ay = aw + 1
aB:
	if ay < ax {
		at = ax
		au = ay
		goto ax
	}
	g = 0
	goto d
aw:
	g = 0
	goto d
ay:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = cb + av
	goto az
aA:
	ax = aw
	ay = au
	goto aB
K:
	g = 0
	goto d
M:
	ce = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bC = ce + aC
	goto N
O:
	aD = q
	aE = aB
	goto P
au:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(bE+aF<<1))))
	bF = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	if bF <= aH {
		goto aC
	}
	bG = aH
aD:
	bH = bG | 1610612736
	goto av
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	bG = cg + (aH - bF)
	goto aD
}
func Fn19034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, k, c, l, f, j, n, o, p, q, r, d, s, t, u, v int32
	var w, e, g, x, y, z, A, B, h, C, D, E, F, G int32
	_, _, _, _ = q, v, A, F
	i = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(i)
	f = c + 24
	j = 8973735
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	m.StepsLeft = b - 1
	n = Fn24556(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	q = Fn17149(m, l3, o, p, l4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	v = Fn17149(m, l3, t, u, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = c + 8
	if l1 != 0 {
		goto d
	}
	g = 8432394
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn24556(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	A = Fn17149(m, l3, y, z, l4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l2 != 0 {
		goto h
	}
	h = 8465933
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn24556(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	F = Fn17149(m, l3, D, E, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto c
d:
	g = 8646500
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto g
h:
	h = 8465808
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto k
}
func Fn19064(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, e, i, d, j, k, l, n, o, f, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < g {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn17080(m, 56)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < o) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 7
		m.StepsLeft = b
		return 0
	}
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn17095(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17305(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < i {
		goto b
	}
	d = c + 4
	m.StepsLeft = b - 1
	Fn17303(m, d, 11636, 11637, 0, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10741
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 11638
	m.StepsLeft = b
	return c
}
func Fn19292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, o, i, j, p, c, k, q, l, r, n int32
	d = 1536
	if l1&d == d {
		b = 384
		goto a
	}
	if l1&1024 != 0 {
		b = 224
		goto a
	}
	e = 768
	if l1&e == e {
		b = 368
		goto a
	}
	if l1&512 != 0 {
		goto c
	}
	f = 216
d:
	if l1&256 != 0 {
		goto e
	}
	g = f
f:
	b = g
a:
	if l2 < 0 {
		goto b
	}
	h = l0 + b
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if o-i <= l2 {
		goto b
	}
	j = i + l2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if c < 0 {
		goto g
	}
	k = c >> 5
h:
	if uint32(j) < uint32(k) {
		goto i
	}
	n = 65535
j:
	return n & 65535
c:
	f = 376
	goto d
e:
	g = 208
	goto f
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = p
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&2 != 0 {
		goto k
	}
	l = q
l:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+l))))
	n = r
	goto j
k:
	l = l0 + 10
	goto l
}
func Fn19339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, g, y, j, k, z, l, d, c, A, h int32
	var n, B, o, i, C, D, e, p, f, E, F, G, q, H, I, J int32
	var r, K, L, N int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+28))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto e
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(w) < 32 {
		l = 0
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	m.StepsLeft = b - 1
	g = Fn18699(m, l1, l0+4, x)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if j < 0 {
		goto f
	}
	k = j >> 5
g:
	if g != k {
		l = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z + g
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
e:
	r = 0
i:
	m.StepsLeft = b
	return r
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if h < 0 {
		goto j
	}
	n = h >> 5
k:
	if uint32(n) <= uint32(d) {
		e = 65535
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h&2 != 0 {
		goto l
	}
	o = B
m:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+o))))
	if i&64512 != 55296 {
		e = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C <= d+1 {
		e = i
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn17211(m, c, d)
	a = m.M
	b = m.StepsLeft
	f = D
n:
	if f == -1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	F = Fn17679(m, E, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto d
	}
	if uint32(f) < 65536 {
		goto o
	}
	q = 2
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H + q
	goto h
f:
	k = y
	goto g
d:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = base.B2i32(I-J == l)
	goto i
a:
	if e&63488 == 55296 {
		goto q
	}
	p = e
r:
	f = p
	goto n
j:
	n = A
	goto k
l:
	o = c + 6
	goto m
q:
	p = -1
	goto r
o:
	q = 1
	goto p
}
func Fn19709(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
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
	b = Fn19707(m, l0, 480, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 55427420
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
	g = 55427416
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
func Fn19861(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, l, n, o, d, g, p, q, r, s, h, e, i, j, t int32
	var u, v, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == l {
		goto a
	}
	h = 1
	e = (f + h) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b+e<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+600)) = j
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b+e<<(uint(h)%32))+536)))
	*(*int32)(unsafe.Add(a, uint32(i)+604)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+656)))
	if v != 0 {
		goto c
	}
	k = u
d:
	m.StepsLeft = c
	return k
a:
	m.StepsLeft = c - 1
	n = Fn19745(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+4))
		g = 1
		p = n ^ g
		*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(p)
		q = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+600)) = q
		r = *(*int32)(unsafe.Add(a, uint32(b)+20))
		s = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<(uint(g)%32)+536))))
		*(*int32)(unsafe.Add(a, uint32(d)+604)) = s
		goto b
	}
	m.StepsLeft = c
	return 0
c:
	k = -1
	goto d
}
func Fn19895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, e, b, K, j, L, k, r, N, s, O, f, g, l, P, Q int32
	var t, n, h, u, v, i, w, x, y, o, z, A, B, d, C, D int32
	var R, E, F, G, H, I, J, S, p, T, U, V, W int32
	_ = V
	q = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(K+l1<<3)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if k < q {
		goto d
	}
	r = k >> 5
e:
	if uint32(j) < uint32(r) {
		goto f
	}
	f = 65535
g:
	g = l0 + 8
	l = j + 1
	P = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	n = base.I32_extend16_s(t)
	if n < 0 {
		goto h
	}
	h = n >> 5
i:
	if l < h {
		goto j
	}
	u = h
k:
	v = 0
	if v <= l {
		goto l
	}
	i = v
m:
	if t&17 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23198628
	C = e + -60
	D = g + i<<1 + 6
p:
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(R)
	E = 0
	G = E
	H = E
	I = D
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(P-16)+12)) = I
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if J&17 != 0 {
		p = q
		goto a
	}
	if J&2 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = S
a:
	m.StepsLeft = c - 1
	T = Fn19892(m, l0, p+l2<<1, l3)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	V = Fn17194(m, b)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return T
d:
	r = L
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k&2 != 0 {
		goto s
	}
	s = N
t:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+s))))
	f = O
	goto g
s:
	s = l0 + 14
	goto t
h:
	h = Q
	goto i
j:
	u = l
	goto k
l:
	i = u
	goto m
u:
	if uint32(d) <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	F = 65512
w:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(F)
	G = d
	H = o
	I = o
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23198628
	y = e + -60
	o = x + i<<1
	z = h - i
	if f < z {
		goto x
	}
	A = z
y:
	B = 0
	if B <= f {
		goto z
	}
	d = B
A:
	if 0 <= d {
		goto u
	}
	C = y
	D = o
	goto p
n:
	if n&2 != 0 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if w != 0 {
		x = w
		goto c
	}
	goto o
B:
	x = l0 + 14
	goto c
x:
	A = f
	goto y
z:
	d = A
	goto A
v:
	F = d<<5 | 8
	goto w
r:
	p = e + -58
	goto a
b:
	m.StepsLeft = c
	return 0
}
func Fn20032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, p, q, e, f, h, i, j, k, r, s, t, u int32
	var g, v, w, d int32
	var x, y int64
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < n {
		d = l5
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	p = Fn20001(m, o, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != l4 {
		goto c
	}
	if l4 <= 0 {
		d = l5
		goto a
	}
	e = c
	f = l3
	h = l4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int64)(unsafe.Add(b, uint32(f)))
	y = *(*int64)(unsafe.Add(b, uint32(e)))
	if x != y {
		goto c
	}
	i = 8
	j = h - 1
	if j != 0 {
		e = e + i
		f = f + i
		h = j
		goto d
	}
	d = l5
a:
	m.G0 = c + 256
	m.StepsLeft = a
	return d
c:
	if l5 == -1 {
		goto e
	}
	g = l5
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn19988(m, v, l1, l2, g, l6)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = g
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, l3, l4, l6)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = t
	goto f
}
func Fn20207(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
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
	p = int64(*(*int16)(unsafe.Add(q, uint32(l1<<1+c<<1)+uint32(_consts[125]))))
	return p + (base.I64_extend_i32_s(l2) + g - h) - 2440586
}
func Fn20209(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var k int32
	var f, b, c, g, d, h, i, j float64
	k = *(*int32)(unsafe.Add(e, uint32(l7)))
	if k <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	f = float64(8.64e+07)
	b = base.F64_floor(base.F64_div(l0, f))
	c = base.F64_sub(l0, base.F64_mul(b, f))
	if base.F64_lt(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ge(c, float64(8.64e+07)) == 0 {
		goto d
	}
	g = float64(1)
e:
	d = base.F64_add(b, g)
	if base.F64_eq(d, b) != 0 {
		goto f
	}
	h = base.F64_add(l0, base.F64_mul(d, float64(-8.64e+07)))
g:
	i = d
	j = h
h:
	*(*int32)(unsafe.Add(e, uint32(l6))) = base.I32_trunc_sat_f64_s(j)
	m.StepsLeft = a - 1
	Fn20208(m, base.I32_trunc_sat_f64_s(i), l1, l2, l3, l4, l5, l7)
	e = m.M
	a = m.StepsLeft
	goto b
c:
	g = float64(-1)
	goto e
d:
	i = b
	j = c
	goto h
f:
	h = float64(0)
	goto g
}
func Fn20243(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn17206(m, l0+4, t, g)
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
func Fn20244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, f, k, l, n, o, p, q, r, s, t, u, v, c, w, x int32
	var y, d, g, e, h, i int32
	var z, A float64
	if l0 == l1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	k = *(*int32)(unsafe.Add(a, uint32(j-f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n-f)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l != p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if q != r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if s != t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if u != v {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if c != w {
		goto a
	}
	if c <= 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d = y
	g = c
	e = x
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	A = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(z, A) != 0 {
		goto a
	}
	h = 8
	i = g - 1
	if i != 0 {
		d = d + h
		g = i
		e = e + h
		goto d
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 1
}
func Fn20270(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, i, t, u, v, c, w, x, y, j, d, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, k int32
	var l, Q, R, n, S int64
	var e, o, p, f, q, r, g float64
	_ = z
	h = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= h {
		goto h
	}
	k = h
i:
	m.StepsLeft = b
	return k
h:
	m.StepsLeft = b - 1
	i = Fn17080(m, 648)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	u = Fn17523(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn20770(m, i, l0, u, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+644)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 1582
	l = -4420782155791597568
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 2299161
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 55460912
	y = m.G0
	j = 16
	d = y - j
	m.G0 = d
	m.StepsLeft = b - 1
	z = Fn24353(m, d)
	a = m.M
	b = m.StepsLeft
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + j
	n = 1000
	S = base.I64_div_s(R, n)
	e = base.F64_convert_i64_s(Q*n + S)
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A <= 0 {
		goto k
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		goto l
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+48))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		k = K
		goto i
	}
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
k:
	o = float64(1.838821689216e+17)
	if base.F64_gt(e, o) != 0 {
		goto m
	}
	p = float64(-1.84303902528e+17)
	if base.F64_lt(e, p) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	D = Fn17156(m, e)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		f = e
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto f
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if B != 0 {
		f = o
		goto d
	}
	goto c
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if C != 0 {
		f = p
		goto d
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
l:
	q = float64(1.838821689216e+17)
	if base.F64_gt(l1, q) != 0 {
		goto o
	}
	r = float64(-1.84303902528e+17)
	if base.F64_lt(l1, r) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	H = Fn17156(m, l1)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		g = l1
		goto e
	}
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto g
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if F != 0 {
		g = q
		goto e
	}
	goto b
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if G != 0 {
		g = r
		goto e
	}
	goto b
	goto b
}
func Fn20399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, c, k, l, n, o, p, e, q, r, f, s, g, h, t int32
	var u, i, v, w, x, y, z int32
	_, _, _ = t, w, y
	d = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = d
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	n = Fn17771(m, k, l, l1, l2, l3, c+72, c+76)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if 0 < p {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if e <= 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+4)))
	if q&1 != 0 {
		goto c
	}
d:
	f = 0
	s = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l4)+4)))
	if g < f {
		goto e
	}
	h = g >> 5
f:
	m.StepsLeft = a - 1
	t = Fn17191(m, l4, f, h, n, 0, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn17186(m, c+8, l3, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn17176(m, l4, i, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn17194(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
c:
	r = 2
	*(*uint16)(unsafe.Add(b, uint32(l4)+4)) = uint16(r)
	goto d
e:
	h = s
	goto f
}
func Fn20509(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, b, n, o, e, f, g, h, i, p, d, q, j, r, s, t int32
	var u, k int32
	_, _ = r, t
	l = m.G0
	b = l - 80
	m.G0 = b
	m.StepsLeft = a - 1
	n = Fn20510(m, l0, b+76, b+72, b+68, b - -64)
	c = m.M
	a = m.StepsLeft
	if n == 0 {
		goto c
	}
	o = 2
	*(*uint16)(unsafe.Add(c, uint32(b)+4)) = uint16(o)
	*(*int32)(unsafe.Add(c, uint32(b))) = 23198628
	e = *(*int32)(unsafe.Add(c, uint32(b)+72))
	f = *(*int32)(unsafe.Add(c, uint32(b)+68))
	g = *(*int32)(unsafe.Add(c, uint32(b)+64))
	h = *(*int32)(unsafe.Add(c, uint32(b)+76))
	m.StepsLeft = a - 1
	i = Fn20511(m, e, f, g, int32(uint32(h)>>31), b)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn17080(m, 136)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
b:
	m.StepsLeft = a - 1
	t = Fn17194(m, i)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = d
e:
	m.G0 = b + 80
	m.StepsLeft = a
	return k
c:
	k = 0
	goto e
a:
	m.StepsLeft = a
	return 0
d:
	j = 60
	m.StepsLeft = a - 1
	r = Fn20256(m, d, h*((e*j+f)*j+g)*1000, i)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20531(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, i, j, k, d, l, e, f, n, o, p int32
	var g, q int64
	m.StepsLeft = c - 1
	b = Fn17080(m, 124)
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
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 55116764
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23198628
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 55445680
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
		p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l0)+116))
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = q
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = c - 1
	d = Fn17080(m, k<<2)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
		m.StepsLeft = c
		return b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	f = e << 2
	if f != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	m.StepsLeft = c
	return b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	base.MemoryCopy(m, d, n, f)
	goto e
}
func Fn20735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, c, j, e, k, l, g, n, o, p, q, r, s, t, u int32
	var d, h, v, b int32
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < j {
		b = f
		goto a
	}
	e = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	if k <= l {
		goto b
	}
	g = e
c:
	if g == 19 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if 0 < p {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if r <= 0 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = s
a:
	m.G0 = c + 16
	return b
b:
	g = 19
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if n <= 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = o
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if u <= 0 {
		goto h
	}
	d = t
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	h = d + -5500
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	if 1^base.B2i32(h < d) != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = v
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 1 {
		goto g
	}
	goto f
h:
	d = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
}
func Fn20786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, s, t, u int32
	var v, f, w, x, y, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < g {
		c = d
		goto a
	}
	if 24 <= uint32(l1) {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h == 0 {
		goto d
	}
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if s == 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+8))
	c = y
a:
	m.StepsLeft = b
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+124))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < l {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if n == 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(p)
j:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(q)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(r)
	goto e
b:
	m.StepsLeft = b
	return 0
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if o != 0 {
		goto j
	}
	goto i
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < w {
		c = f
		goto a
	}
	x = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(x)
	goto g
}
func Fn20922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, d, g, l, e, n, o, p, q, r, s, t, f, u int32
	var v, w, x, y, z, A, h, B, C, D, E, i, F int32
	_, _, _ = q, s, x
	j = 0
	k = m.G0
	c = k - 80
	m.G0 = c
	d = c + 24
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 33
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(g)
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	if l0 == g {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	q = Fn17149(m, d, o, p, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn17148(m, d, 95, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = c + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn24556(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	x = Fn17149(m, d, v, w, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	h = Fn17310(m, z, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	i = h
g:
	m.StepsLeft = b - 1
	Fn17562(m, c+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto e
f:
	C = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	D = Fn17310(m, C, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = D
	goto g
}
func Fn20958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, e, k, l, n, o, p, q, r, s, t int32
	var u, d, v, w, x, y int32
	m.StepsLeft = b - 1
	c = Fn19518(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+104))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn17085(m, c, 55424904, 55424524, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+92))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+120))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+264))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 55424732
	m.StepsLeft = b
	return d
}
func Fn21026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, f, g float64
	var k, d, h, l, n, c, o, i, p, q, r, s, t, u, v, w int32
	var x, y int32
	e = float64(0)
	k = m.G0
	d = k - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if h == 0 {
		g = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryFill(m, c+4, int32(0), int32(220))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if i == s {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	j = Fn20782(m, c, d+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u <= 0 {
		f = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i
	f = float64(0)
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f
b:
	m.StepsLeft = b - 1
	Fn18573(m, l2, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn21068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, l, n, d, o, p, q, e, r, s, t, u, v, i, w int32
	var j, c, f, x, y, z, g, A, B, C int32
	_ = u
	h = l0 + 320
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	n = Fn24549(m, k, l)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(n == 0) == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = 0
	m.StepsLeft = b - 1
	u = Fn17521(m, h, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	w = m.G0
	j = 16
	c = w - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 161
	m.StepsLeft = b - 1
	Fn18275(m, c+8, i, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if g != 0 {
		goto k
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = 0
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, f, i, j, c, k, d, e, l, n, o, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < g {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if h == 0 {
		goto f
	}
g:
	if l2 != 0 {
		e = l2
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn17080(m, 320)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	d = 0
	base.MemoryFill(m, c, d, int32(320))
	*(*uint8)(unsafe.Add(a, uint32(c)+161)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = 55388472
	*(*int32)(unsafe.Add(a, uint32(c))) = 55468172
	e = c
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	m.StepsLeft = b - 1
	Fn17314(m, l, l1, e, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	if l2 == 0 {
		goto c
	}
	goto d
f:
	m.StepsLeft = b - 1
	f = Fn17300(m, 11149, 10740, 13289, l3)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 10741
	goto g
a:
	m.StepsLeft = b
	return
i:
	if l2 == 0 {
		goto c
	}
	goto d
h:
	e = 0
	goto b
}
func Fn21143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, n, o, f, p, q, r, g, s, d, h, t int32
	var u, v, w, x, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn18197(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	p = Fn731(m, l, f, 8862327, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn18197(m, g-16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	i = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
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
	h = 0
	m.StepsLeft = b - 1
	Fn4525(m, h, 8696912, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = 3
	goto g
}
func Fn21145(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, k, l, n, f, o, p, q, g, r, d, h, s int32
	var t, u, v, w int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn18197(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn731(m, k, f, 8862327, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn18197(m, g-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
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
	h = 0
	m.StepsLeft = b - 1
	Fn4525(m, h, 8696912, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, k, l, n, f, o, p, q, g, r, d, h, s int32
	var t, u, v, w int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn18197(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	o = Fn731(m, k, f, 8862327, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn18197(m, g-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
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
	h = 0
	m.StepsLeft = b - 1
	Fn4525(m, h, 8696912, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21201(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, r, g, h, s int32
	var t int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn18197(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 31
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn731(m, k, e, 8810671, c)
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
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn18197(m, f-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+31)))
	*(*uint8)(unsafe.Add(a, uint32(g)+240)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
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
	Fn4525(m, h, 8558016, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21219(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, r, g, h, s int32
	var t float64
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn18197(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn731(m, k, e, 8862327, c)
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
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn18197(m, f-16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(g)+616))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
b:
	m.G0 = c + 16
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
	Fn4525(m, h, 8558016, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, j, k, l, n, e, o, p, q, f, g, r, s, h int32
	var t, u, v int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn18197(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn731(m, k, e, 8819613, c)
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
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	g = f - 32
	m.StepsLeft = b - 1
	Fn18197(m, g)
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
	m.StepsLeft = b - 1
	Fn21235(m, g, u, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	Fn4525(m, h, 8542427, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(b, _consts[131])) = B
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < C {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if base.B2i32(g == 0)|base.B2i32(g != u) != 0 {
		k = g
		l = u
		goto b
	}
	h = l4 + 1
	i = 8557346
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
	w = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if base.B2i32(n == 0)|base.B2i32(n != w) != 0 {
		r = n
		s = w
		goto c
	}
	o = l4 + 1
	p = 8409425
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
	I = Fn24556(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn742(m, l1, l4, I, c)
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
	z = Fn20786(m, l2, l3, f)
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
	Fn18205(m, l0, 8557648)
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
	E = Fn24556(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn742(m, l1, l4, E, c-1900)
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
	G = Fn24556(m, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn742(m, l1, l4, G, c-1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn21418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, R, c, d, r, b, e, f, S, s, t, T, u, g, v, w int32
	var l, x, y, z, A, n, B, C, D, U, E, o, F, h, i, V int32
	var G, H, W, I, j, J, K, p, L, N, O, P, q, Q, X int32
	k = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	r = l3 - 15
	if k < r {
		b = r
	} else {
		b = k
	}
	e = l3 - b
	f = d + 72
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if s&2 != 0 {
		t = l2 + 6
	} else {
		t = S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = base.I32_extend16_s(s)
	if u < 0 {
		g = T
	} else {
		g = u >> 5
	}
	if b < g {
		v = b
	} else {
		v = g
	}
	w = 0
	if w <= b {
		l = v
	} else {
		l = w
	}
	x = t + l<<1
	if f == x {
	} else {
		y = g - l
		if e < y {
			z = e
		} else {
			z = y
		}
		A = 0
		if A <= e {
			n = z
		} else {
			n = A
		}
		if n <= 0 {
		} else {
			B = n << 1
			if B == 0 {
			} else {
				base.MemoryCopy(m, f, x, B)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(f+e<<1))) = uint16(C)
	D = l3 + 15
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if E < C {
		o = U
	} else {
		o = E >> 5
	}
	if D < o {
		F = D
	} else {
		F = o
	}
	h = F - l3
	i = d + 104
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if G&2 != 0 {
		H = l2 + 6
	} else {
		H = V
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		j = W
	} else {
		j = I >> 5
	}
	if l3 < j {
		J = l3
	} else {
		J = j
	}
	K = 0
	if K <= l3 {
		p = J
	} else {
		p = K
	}
	L = H + p<<1
	if i == L {
	} else {
		N = j - p
		if h < N {
			O = h
		} else {
			O = N
		}
		P = 0
		if P <= h {
			q = O
		} else {
			q = P
		}
		if q <= 0 {
		} else {
			Q = q << 1
			if Q == 0 {
			} else {
				base.MemoryCopy(m, i, L, Q)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(i+h<<1))) = uint16(X)
	m.G0 = c + 16
	return l3
}
func Fn21720(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, e, l, n, d, o, p, q, r, s, f int32
	var t, u, v, w, x, y, z, A int32
	_, _ = v, y
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	i = Fn21722(m, h, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+-64)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	e = c + 8
	m.StepsLeft = a - 1
	l = Fn21609(m, k, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o <= 0 {
		goto c
	}
b:
	f = 0
	m.StepsLeft = a - 1
	Fn4525(m, f, 8542672, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	v = Fn21707(m, d, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	y = Fn21707(m, d, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4419(m, d - -64, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0-60)))
	m.StepsLeft = a - 1
	q = Fn21609(m, p, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = q
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if s <= 0 {
		goto e
	}
	goto b
	goto b
}
func Fn21803(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, l, d, f, n, g, o, p, q, r, s, t, u, v, h int32
	var w, i, j, x, y, k, z, A int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = 0
	if base.B2i32(c == l0+24)|base.B2i32(c == e) == e {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+1052))
	f = 0
	if base.B2i32(d == f)|base.B2i32(d == l0+1056) == f {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+3124))
	if g != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+3120))
	m.StepsLeft = a - 1
	Fn21796(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+3128))
	m.StepsLeft = a - 1
	Fn21796(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3132)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+3112))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn17096(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 0 {
		goto k
	}
	k = i
l:
	m.StepsLeft = a - 1
	Fn17082(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17082(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn17082(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn17082(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn21794(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn17096(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = y
	goto l
}
func Fn21889(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, f, o, p, d, e, q, h, r, i int32
	var j, k int64
	l = m.G0
	c = l - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= 11 {
		goto c
	}
	f = 8536140
d:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+16))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	o = Fn4502(m, 0, 8418747, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	i = o
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[134])))
	f = n
	goto d
a:
	m.StepsLeft = b - 1
	d = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5034(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto f
	}
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(r)
	i = e
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, h, f, d)
	goto g
}
func Fn21934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn21944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn22067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, f, e, a, g, i, h, j int32
	d = l0
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l2))))
	e = d & 64512
	a = l1
	g = base.B2i32(f == 0)
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	if e != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return a + 4
b:
	if e == 56320 {
		h = 1023
		*(*int32)(unsafe.Add(c, uint32(l1))) = d&h | f&h<<10 + 65536
		j = 0
		*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(j)
		m.StepsLeft = b
		return l1 + 4
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	i = 0
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(i)
	a = a + 4
	g = 1
	goto a
d:
	*(*int32)(unsafe.Add(c, uint32(a))) = d
	m.StepsLeft = b
	return a + 4
c:
	if e != 55296 {
		goto d
	}
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(d)
	m.StepsLeft = b
	return a
}
func Fn22249(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, s, g, t, c, u, v, h, i, w, j, k, l, n, x int32
	var o, p, y, z, A, q, d, r, B int32
	e = 0
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn710(m, c, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = c
	k = 9
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn693(m, k, l, 0, n, j)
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
	m.StepsLeft = a - 1
	p = Fn22198(m, o, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = z
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if q == 0 {
		goto b
	}
	d = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	if r == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn758(m, l1, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = d + 4
	goto g
d:
	g = 1
	m.StepsLeft = a - 1
	Fn692(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	o = v
	goto c
}
func Fn22297(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, d, s, h, i, j, t, f, k int32
	var u, e, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	o = Fn730(m, n, 8389957, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn22293(m, g, q, r, g, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h&65280 == 0 {
		e = d
		goto c
	}
	if h&255 == 10 {
		goto d
	}
	f = d
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	e = f
c:
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if t == 0 {
		e = j
		goto c
	}
	f = j
	goto e
}
func Fn22312(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	l = Fn730(m, e, 8899470, b)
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
	Fn22313(m, l0+16, f-56, q, i, base.B2i32(h == 1))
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
func Fn22378(m *base.Module, l0 int32, l1 int32) {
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
	Fn691(m)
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
	Fn4525(m, h, 8777378, h)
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
func Fn22409(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if p == -1 {
		goto c
	}
	h = d + -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4525(m, g, 8777378, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	e = d - 72
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	c = f
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
	goto g
}
func Fn22489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4483(m, l0, l1, l2)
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
	O = Fn24543(m, e+16, l1+16, w)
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
	Fn4525(m, q, 8399086, c)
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
	I = Fn4540(m, l1)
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
func Fn22591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn22592(m, l0, h, h)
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
	v = Fn5044(m, k+16, l)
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
	n = Fn3160(m, z, l1, l2, l3, l, v)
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
	Fn4702(m, l0+56)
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
	B = Fn3161(m)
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
func Fn22595(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, n, e, o, f, p, g, q, r, s int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-4060))))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d-4059))))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	f = *(*int32)(unsafe.Add(a, uint32(d-4056)))
	if f != -1 {
		goto c
	}
	g = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(g)
	m.StepsLeft = b - 1
	Fn758(m, l1, c+14)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn758(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn758(m, l1, c+10)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(p)
	g = f
	goto d
}
func Fn22604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, e, f, o, g, p, d, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn730(m, k, 8627461, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j-4128)))
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g <= 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn3181(m, e, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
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
	Fn4525(m, f, 8754959, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn700(m, 1, 8973373, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = 6
	goto g
}
func Fn22620(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, i, d, k, l, n, e, o, p, f, q, r, s, g, t int32
	var h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	i = j & 240
	if i != 0 {
		goto d
	}
	f = l0 + 72
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if q != 0 {
		h = f
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn22525(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn22528(m, g, c, g, g, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return h
e:
	h = l0 + 48
	goto a
d:
	if i != 32 {
		goto e
	}
	d = l0 + 72
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if k != 0 {
		h = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn22525(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if o&64 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = p + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 262
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 6
	m.StepsLeft = a
	return d
}
func Fn22744(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn22738(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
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
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	p = Fn526(m, o, 8716231, 0)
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
	Fn4685(m, d)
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
	Fn4701(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn22783(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, f, p, q, g, r, c, s, t, u, h, i, j, v int32
	var e, k, w, d, x int32
	var y int64
	_ = t
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o - 16
	m.StepsLeft = b - 1
	p = Fn22765(m, f, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if r != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	t = Fn526(m, s, 8564112, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h&65280 == 0 {
		d = c
		goto b
	}
	if h&255 == 10 {
		goto i
	}
	e = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto h
	}
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if v == 0 {
		d = j
		goto b
	}
	e = j
	goto j
}
func Fn22829(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, c, f, p, g, q, h, r, s, d, e, t, u, v int32
	var w, x, i, j, k int32
	_ = w
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[138]))
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	g = Fn4563(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[138]))
	r = *(*int32)(unsafe.Add(b, uint32(h)+20))
	s = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = s
	e = r * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if t != 0 {
		goto h
	}
b:
	i = 24
	d = d + i
	e = e - i
	goto f
d:
	m.StepsLeft = a - 1
	Fn691(m)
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	j = 7
	k = 10715036
	goto c
g:
	j = 775
	k = g
	goto c
h:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn793(m, u, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn4606(m, g, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22931(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, d, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, e, f, w, x, y int32
	_ = p
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if i&1 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	k = Fn22913(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = c - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	s = r & 239
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(s)
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if t&1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(u) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if f == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	m.StepsLeft = c - 1
	Fn4415(m, l0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn22933(m, b, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(j) {
		goto a
	}
	goto g
b:
	m.StepsLeft = c
	return
}
func Fn22941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, j, f, k, g, l, n, o, p, q, r, s, t int32
	var u, v, w, h int32
	_, _ = q, t
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if d&4 != 0 {
		goto d
	}
	f = 1
	if d&f != 0 {
		goto e
	}
	if d&2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn22940(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch g - 100 {
	case 0:
		h = f
		goto f
	case 1:
		goto g
	default:
	}
	if g == 1 {
		goto h
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Fn22950(m, v, l0, 8806714, 268)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	h = 0
f:
	m.StepsLeft = a
	return h
d:
	e = 0
	m.StepsLeft = a - 1
	Fn4525(m, e, 8646704, e)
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
e:
	k = d & 250
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(k)
	m.StepsLeft = a
	return 1
g:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	o = n | 2
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(o)
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	q = Fn12281(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	t = Fn12281(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, l, h, n, o, p, i, q, c, d, r, j, k, e, s int32
	var t, u int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g)+144)))
	h = l
c:
	if h <= l1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	i = Fn12395(m, p, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn24556(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(k)
	e = l1 * 12
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(t+e)+4)) = -1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(u+e)+8)) = k
	m.StepsLeft = b
	return 1
b:
	h = 0
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn22950(m, n, l0, 8806714, 280)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, j, i, c)
	goto f
}
func Fn22965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, g, e, j, k, l, n, o, p, q, r, s, t, h int32
	var u, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = 1
	m.StepsLeft = a - 1
	e = Fn5042(m, g, 12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(e))) = d
	*(*int32)(unsafe.Add(b, uint32(l2))) = 56319360
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+14)))
	l = k | 12
	*(*uint16)(unsafe.Add(b, uint32(l2)+14)) = uint16(l)
	m.StepsLeft = a - 1
	n = Fn22904(m, l3, 10, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	s = Fn12285(m, q, l1+16, r, e+4, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		f = g
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	Fn22950(m, l0, h, 8806890, 196)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	m.StepsLeft = a - 1
	Fn22950(m, l0, 0, 8806890, 187)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	goto b
}
func Fn23080(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, o, p, f, d, q, g, r, s, t, u, h int32
	var v, w, x, y, i, z, j int32
	_ = r
	k = m.G0
	c = k - 144
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = e - p
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if t&4 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	m.StepsLeft = b - 1
	v = Fn3211(m, u+16, h, c, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z&146 != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[139]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn547(m, q, g, 8461540, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x)+236)))
	if y&8 != 0 {
		goto i
	}
	i = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
i:
	i = 3
	goto j
g:
	j = 3
	goto h
}
func Fn23285(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, e, o, p, f, q, r, g, s, t, h int32
	var i, u int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if d == 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 1 {
		goto e
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	g = Fn23284(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto g
	}
	h = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	m.StepsLeft = b - 1
	Fn4525(m, f, 8462118, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	if o == p {
		goto a
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(i)>>32)) & -3
	goto f
g:
	h = 6
	goto h
}
func Fn23290(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn4560(m)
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
	Fn23288(m, l1, c+8)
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
	Fn691(m)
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
	f = *(*int32)(unsafe.Add(b, _consts[3]))
	if f != 0 {
		goto g
	}
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4525(m, g, 8462118, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	o = *(*int32)(unsafe.Add(b, uint32(f)+16))
	p = *(*int32)(unsafe.Add(b, _consts[140]))
	if o == p {
		goto a
	}
	goto c
	goto c
}
func Fn23320(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, d, g, l, n, h, o, e, p, q, r, s int32
	var t, u, v, w int32
	_ = t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn23248(m, v, e, 0, l1)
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
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4525(m, h, 8462118, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[140]))
	if l == n {
		goto a
	}
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f-12)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	t = Fn547(m, s, 0, 8687687, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23461(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, f, n, o, g, p, h, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	c = Fn24556(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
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
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4525(m, g, 8462118, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	if n == o {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn23474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, f, n, o, g, p, h, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	c = Fn24556(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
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
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4525(m, g, 8462118, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	if n == o {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn23556(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, o, e, f, p, q, g, r, s, t int32
	var u, v, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn730(m, j, 8851131, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[141]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, _consts[142]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[143])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 57653716, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8664226, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4525(m, f, 8547451, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = a - 1
	Fn24281(m, g, 2, 8605348, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	h = 2
	goto g
}
func Fn23559(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, o, e, f, p, q, g, r, s, t int32
	var u, v, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn730(m, j, 8851131, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[141]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, _consts[142]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[143])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 57653716, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4525(m, d, 8664226, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4525(m, f, 8547451, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = a - 1
	Fn24281(m, g, 2, 8589108, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
f:
	h = 2
	goto g
}
func Fn23663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, d, h, i, j, k, l, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn23660(m, e, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	if l4 != 0 {
		goto c
	}
d:
	if l5 == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if k == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if l&64 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l5
a:
	m.StepsLeft = b - 1
	Fn6235(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l2))) = c + 72
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if i&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
	goto h
e:
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = n + 1
	goto f
}
func Fn23673(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn730(m, n, 8810718, c)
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
	Fn4525(m, e, 8754723, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn23655(m, d, j)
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
	Fn23663(m, d, k, l1, 2, 0, t, u)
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
func Fn23675(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn730(m, n, 8810718, c)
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
	Fn4525(m, e, 8754723, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn23655(m, d, j)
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
	Fn23663(m, d, k, l1, 3, 0, t, u)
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
func Fn23761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, d, n, o, p, q, r, s, e int32
	var t, u, v, w, x int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn23760(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, u, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if h == 0 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	k = Fn4500(m, c+28, 0, 8909382, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, n, o, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn4986(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	m.StepsLeft = a - 1
	i = Fn4500(m, c+28, 0, 8909373, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn23878(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, j, e, g, k, c, l, n, h, o, b, p, q, r, s, i int32
	_, _, _ = l, p, r
	f = 0
	j = m.G0
	e = j - 32
	m.G0 = e
	m.StepsLeft = a - 1
	g = Fn5327(m, l0, f, f)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn23872(m, g)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(d, uint32(h)+16)) = 0
	i = h
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(d, uint32(e))) = 9051128
	c = 0
	m.StepsLeft = a - 1
	l = Fn5546(m, c, c, c, c, c, 25, 1516, 3, c, c, c, c, c, 8527715, e)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = f
	goto b
d:
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = 9074990
	b = 0
	m.StepsLeft = a - 1
	p = Fn5546(m, b, b, b, b, b, 25, 2, 3, b, b, b, b, b, 8527715, e+16)
	d = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5319(m, g)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = b
	goto b
}
func Fn23912(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = c - 1
	p = Fn731(m, l, e, 8810671, b)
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
	Fn4525(m, f, 8461498, f)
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
func Fn23956(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, h, n, d, e, o, i, p, q, r, f, s, t int32
	var g int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h == 8 {
		goto e
	}
	d = 0
f:
	m.StepsLeft = b - 1
	e = Fn23957(m, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = 2
		goto b
	}
	if h == 8 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	f = Fn1086(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = 776
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = n - 8
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	g = 3
	goto b
i:
	m.StepsLeft = b - 1
	Fn23879(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23974(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, k, s, l, f, t, g, n, u, v, o, c, p, q int32
	var w, x, r, d int32
	var h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto d
	}
	j = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if j != 0 {
		d = 0
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(k)
	m.StepsLeft = b - 1
	h = Fn23973(m, l0, k, 0, 2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	l = base.I32_wrap_i64(h >> 63)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn23974(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = base.B2i32(0 <= n)
	if 0 <= n {
		goto f
	}
	o = -1
g:
	if v|base.B2i32(h < 0) != 0 {
		d = o
		goto a
	}
	c = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	q = Fn23965(m, p)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = x
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
b:
	d = -1
a:
	m.StepsLeft = b
	return d
d:
	e = l0 + 12
	if e != 0 {
		goto j
	}
k:
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	goto k
c:
	m.StepsLeft = b
	return 0
e:
	if h < 0 {
		d = -1
		goto a
	}
	g = l0 + 12
	if g != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 20
	goto m
f:
	o = l
	goto g
h:
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	r = 0
	goto i
}
func Fn23985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, i, d, n, j, o, b, f, g int32
	var p, k, q, h int64
	_ = q
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	i = 8
	d = l0 + i
	m.StepsLeft = c - 1
	k = m.T0[l2].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l1, l3, e+i, 8, 14)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if k < 0 {
		goto d
	}
	m.StepsLeft = c - 1
	b = Fn24568(m, 72)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	m.StepsLeft = c - 1
	Fn14519(m, b+12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(f)
f:
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k & 9223372036854726911
	g = b
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return g
c:
	g = 0
	goto a
b:
	m.StepsLeft = c
	return 0
d:
	j = 0
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	q = m.T0[l2].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l1, l3, d, 12, 4)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = j
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	goto i
e:
	m.StepsLeft = c - 1
	Fn23970(m, d, 14, 0)
	a = m.M
	c = m.StepsLeft
	goto f
g:
	g = 0
	goto a
}
func Fn24048(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, f, d, h int32
	var e, g int64
	m.StepsLeft = c - 1
	a = Fn24568(m, 112)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		if l0 != 0 {
			base.MemoryCopy(m, a, l0, int32(112))
		} else {
			e = 0
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
			*(*int64)(unsafe.Add(b, uint32(a)+20)) = e
			*(*int32)(unsafe.Add(b, uint32(a)+16)) = -1
			f = 0
			*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(f)
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = 656191
			*(*int64)(unsafe.Add(b, uint32(a))) = 281474976710656
			*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
			*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
			*(*int64)(unsafe.Add(b, uint32(a+52))) = e
			d = 0
			*(*int32)(unsafe.Add(b, uint32(a)+96)) = d
			*(*uint16)(unsafe.Add(b, uint32(a)+92)) = uint16(d)
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
			g = 0
			*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
			*(*int32)(unsafe.Add(b, uint32(a)+72)) = -2118778880
			*(*uint16)(unsafe.Add(b, uint32(a)+68)) = uint16(d)
			*(*int64)(unsafe.Add(b, uint32(a)+60)) = g
		}
		h = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+5)) = uint8(h)
		*(*int32)(unsafe.Add(b, uint32(a))) = 0
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn24064(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, f, o, p, c, l int64
	var d, q, g, r, h, s, i, t, u, j, n, v, w int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(k == 0) == 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn24569(m, v)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn24569(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24569(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	d = 0
	e = k
	f = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if r != 1 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(o) <= uint64(f) {
		j = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(t+d)))
	if i == u {
		c = e
		goto a
	}
	j = i
b:
	m.StepsLeft = b - 1
	Fn24569(m, j)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = p
a:
	l = f + 1
	if uint64(l) < uint64(c) {
		d = d + 24
		e = c
		f = l
		goto i
	}
	goto f
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	j = s
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	goto h
}
func Fn24085(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, g, n, o, h, p, q, r, e, s, t int32
	var u, v, f, w int32
	var x, y, z int64
	i = m.G0
	c = i - 48
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if j != 0 {
		goto c
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(k)
	m.StepsLeft = b - 1
	x = Fn23990(m, l0, c+6, 10)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if x <= 9 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	q = Fn24080(m, p, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn24079(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+14))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	y = *(*int64)(unsafe.Add(a, uint32(c)+6))
	z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if base.I64_extend_i32_u(u^v)&65535|(y^z) == 0 {
		goto c
	}
	f = l1 + 32
	if f != 0 {
		goto g
	}
b:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(w)
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	d = l1 + 32
	if l0 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn23965(m, l0)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = o
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
d:
	goto b
h:
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	h = 0
	goto i
f:
	e = l1 + 32
	if e != 0 {
		goto j
	}
k:
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 20
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto b
}
func Fn24243(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, l, d, e, f, n, o, p, q, r, s, t int32
	var u, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	j = Fn730(m, i, 9025883, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l - 32
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn4529(m, 8461934, 0)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	o = Fn24206(m, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	t = Fn24222(m, f, q, r, s)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	g = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto e
	}
	goto d
f:
	g = 3
	goto g
}
func Fn24283(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3214(m, f+h, 8808683, l1|65536, c+12, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 15783
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15784
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 15785
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	p = o | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(p)
	m.StepsLeft = b - 1
	q = Fn3183(m, d, i, e, e)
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
func Fn24394(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, h, i, j, f, g, k, o, l, c int32
	n = m.G0
	d = n - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn24380(m, l0, d+12, 74432880, 74432884, 1)
	b = m.M
	a = m.StepsLeft
	h = -1
	if e != h {
		goto c
	}
	l = h
d:
	*(*int32)(unsafe.Add(b, _consts[5])) = 44
	c = l
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[145]))
	m.StepsLeft = a - 1
	f = Fn24377(m, e, j)
	b = m.M
	a = m.StepsLeft
	if f == i {
		c = i
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[5]))
	switch g - 44 {
	case 0, 19:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		c = f
		goto a
	default:
	}
	if g == 31 {
		goto b
	}
	if g != 2 {
		c = f
		goto a
	}
b:
	m.StepsLeft = a - 1
	k = Fn24378(m, e, j)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, _consts[5]))
	if o != 54 {
		c = k
		goto a
	}
	l = k
	goto d
}
func Fn24397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, e, f, g, h, n, o, p, i, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn24380(m, l0, c+8, 74432888, 74432892, 1)
	b = m.M
	a = m.StepsLeft
	if d == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	f = Fn24380(m, l1, c+12, 74432880, 74432884, 1)
	b = m.M
	a = m.StepsLeft
	if f == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[145]))
	h = 0
	m.StepsLeft = a - 1
	n = Fn24556(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn24556(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = m.Wasi_snapshot_preview1.Path_rename(m, d, e, n, f, g, o)
	b = m.M
	a = m.StepsLeft
	i = p & 65535
	if i == h {
		j = h
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[5])) = i
	j = -1
b:
	k = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
a:
	*(*int32)(unsafe.Add(b, _consts[5])) = 44
	k = -1
	goto c
}
func Fn24405(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, g, C, h, D, E, i, F, c, q, G, r, H, I, J, s int32
	var t, K, u, L, j, N, d, k, l, ab, ac, n, O, e, v, f int32
	var P, Q, w, o, x, y, R, S, z, T, U, V, W, X, Y, ad int32
	var Z, ae, p, A, aa int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if B == 0 {
		goto g
	}
	if B != 61 {
		goto h
	}
	k = l0
d:
	if l0 != k {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, _consts[5])) = 28
	m.StepsLeft = a
	return -1
k:
	ac = *(*int32)(unsafe.Add(b, _consts[7]))
	if ac == -1 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(b, _consts[7]))
	if n == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(b, uint32(n)))
	if O == 0 {
		goto c
	}
	e = n
	v = n
	f = O
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if P == 0 {
		goto p
	}
	Q = 1
	w = l0 + Q
	o = f
	x = l - Q
	y = P
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(x == R)|(base.B2i32(y != S)|base.B2i32(S == R)) != 0 {
		V = o
		W = y
		goto r
	}
	z = 1
	T = o + z
	U = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if U != 0 {
		w = w + z
		o = T
		x = x - z
		y = U
		goto q
	}
	V = T
	W = 0
r:
	X = V
	Y = W
s:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = Y - ad
t:
	if Z != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(f+l))))
	if ae != 61 {
		goto e
	}
	p = e
u:
	A = v + 4
	aa = *(*int32)(unsafe.Add(b, uint32(A)))
	if aa != 0 {
		e = p
		v = A
		f = aa
		goto n
	}
	if p == A {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
c:
	m.StepsLeft = a
	return 0
b:
	k = d
	goto d
a:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	G = -2139062144
	if (16843008-q|q)&G != G {
		u = c
		goto f
	}
	r = c
	H = q
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = H ^ 1027423549
	J = -2139062144
	if (16843008-I|I)&J != J {
		u = r
		goto f
	}
	s = r + 4
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	K = -2139062144
	if (16843008-t|t)&K == K {
		r = s
		H = t
		goto v
	}
	u = s
f:
	L = u - 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = L + 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if N == 0 {
		d = j
		goto b
	}
	if N != 61 {
		L = j
		goto w
	}
	d = j
	goto b
h:
	g = l0 + 1
	if g&3 == 0 {
		goto x
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(C == 0)|base.B2i32(C == 61) != 0 {
		d = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		goto y
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(D == 0)|base.B2i32(D == 61) != 0 {
		d = h
		goto b
	}
	E = 3
	i = l0 + E
	if i&E == 0 {
		goto z
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(F == 0)|base.B2i32(F == 61) != 0 {
		d = i
		goto b
	}
	c = l0 + 4
	goto a
g:
	k = l0
	goto d
x:
	c = g
	goto a
y:
	c = h
	goto a
z:
	c = i
	goto a
i:
	l = k - l0
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if ab == 0 {
		goto k
	}
	goto j
l:
	m.StepsLeft = a - 1
	Fn24382(m)
	b = m.M
	a = m.StepsLeft
	goto m
e:
	if e != v {
		goto A
	}
B:
	p = e + 4
	goto u
o:
	Z = 0
	goto t
p:
	X = f
	Y = 0
	goto s
A:
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	goto B
}
func Fn24484(m *base.Module, l0 float32) float32 {
	var i, d, U, y, z, V, a, F, W, v, X, Y, Z, o, aa, ab float32
	var G, ac, ad, ae, af, H, j, e, ag, A, B, ah, b, I, ai, w float32
	var aj, ak, al, p, am, an, J, ao, ap, aq, ar, K, g, f, as, C float32
	var D, at, c, L, au, x, av, aw, ax, q, ay, az, M, aA, aB, aC float32
	var aD, N, h, r, aE float32
	var E, O, s, aF, P, k, aG, Q, t, aH, R, l, aI, S, u, aJ int32
	var T, n, aK int32
	i = base.F32_abs(l0)
	E = base.I32_reinterpret_f32(i)
	if 1057791829 <= uint32(E) {
		goto n
	}
	if 1048757625 <= uint32(E) {
		goto o
	}
	if uint32(E) < 8388608 {
		r = i
		goto d
	}
	f = base.F32_mul(i, float32(-2))
	S = base.I32_reinterpret_f32(f)
	u = S & 2147483647
	if 1100331076 <= uint32(u) {
		goto p
	}
	if uint32(u) < 1051816473 {
		goto q
	}
	if 1065686417 < uint32(u) {
		goto e
	}
	if 0 <= S {
		goto r
	}
	T = -1
	C = float32(-9.058001e-06)
	D = base.F32_add(f, float32(0.6931381))
f:
	at = base.F32_sub(D, C)
	c = at
	n = T
	L = base.F32_sub(base.F32_sub(D, at), C)
s:
	au = base.F32_mul(c, float32(0.5))
	x = base.F32_mul(c, au)
	av = base.F32_add(base.F32_mul(x, base.F32_add(base.F32_mul(x, float32(0.001580717)), float32(-0.033333212))), float32(1))
	aw = base.F32_sub(float32(3), base.F32_mul(av, au))
	ax = base.F32_mul(x, base.F32_div(base.F32_sub(av, aw), base.F32_sub(float32(6), base.F32_mul(c, aw))))
	if n == 0 {
		goto t
	}
	q = base.F32_sub(base.F32_sub(base.F32_mul(c, base.F32_sub(ax, L)), L), x)
	switch n + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	aK = n << 23
	az = base.F32_reinterpret_i32(aK + 1065353216)
	if 57 <= uint32(n) {
		goto w
	}
	aB = float32(1)
	aC = base.F32_reinterpret_i32(1065353216 - aK)
	if uint32(n) <= 22 {
		goto x
	}
	aD = base.F32_add(base.F32_sub(c, base.F32_add(q, aC)), aB)
y:
	N = base.F32_mul(aD, az)
g:
	h = N
a:
	r = base.F32_div(base.F32_neg(h), base.F32_add(h, float32(2)))
d:
	if base.I32_reinterpret_f32(l0) < 0 {
		goto z
	}
	aE = r
A:
	return aE
n:
	if 1092616193 <= uint32(E) {
		goto B
	}
	d = base.F32_add(i, i)
	O = base.I32_reinterpret_f32(d)
	s = O & 2147483647
	if 1100331076 <= uint32(s) {
		goto C
	}
	if uint32(s) < 1051816473 {
		goto D
	}
	if 1065686417 < uint32(s) {
		goto h
	}
	if 0 <= O {
		goto E
	}
	P = -1
	y = float32(-9.058001e-06)
	z = base.F32_add(d, float32(0.6931381))
i:
	V = base.F32_sub(z, y)
	a = V
	k = P
	F = base.F32_sub(base.F32_sub(z, V), y)
F:
	W = base.F32_mul(a, float32(0.5))
	v = base.F32_mul(a, W)
	X = base.F32_add(base.F32_mul(v, base.F32_add(base.F32_mul(v, float32(0.001580717)), float32(-0.033333212))), float32(1))
	Y = base.F32_sub(float32(3), base.F32_mul(X, W))
	Z = base.F32_mul(v, base.F32_div(base.F32_sub(X, Y), base.F32_sub(float32(6), base.F32_mul(a, Y))))
	if k == 0 {
		goto G
	}
	o = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(Z, F)), F), v)
	switch k + 1 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	aG = k << 23
	ab = base.F32_reinterpret_i32(aG + 1065353216)
	if 57 <= uint32(k) {
		goto J
	}
	ad = float32(1)
	ae = base.F32_reinterpret_i32(1065353216 - aG)
	if uint32(k) <= 22 {
		goto K
	}
	af = base.F32_add(base.F32_sub(a, base.F32_add(o, ae)), ad)
L:
	H = base.F32_mul(af, ab)
j:
	j = H
b:
	r = base.F32_sub(float32(1), base.F32_div(float32(2), base.F32_add(j, float32(2))))
	goto d
B:
	r = base.F32_add(base.F32_div(float32(0), i), float32(1))
	goto d
D:
	if uint32(s) < 855638016 {
		H = d
		goto j
	}
	a = d
	k = 0
	F = float32(0)
	goto F
h:
	aF = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(d, float32(1.442695)), base.F32_copysign(float32(0.5), d)))
	U = base.F32_convert_i32_s(aF)
	P = aF
	y = base.F32_mul(U, float32(9.058001e-06))
	z = base.F32_add(d, base.F32_mul(U, float32(-0.6931381)))
	goto i
C:
	if 2139095040 < uint32(s) {
		H = d
		goto j
	}
	if O < 0 {
		goto M
	}
	if uint32(s) < 1118925336 {
		goto h
	}
	j = base.F32_mul(d, float32(1.7014118e+38))
	goto b
M:
	j = float32(-1)
	goto b
E:
	P = 1
	y = float32(9.058001e-06)
	z = base.F32_add(d, float32(-0.6931381))
	goto i
G:
	j = base.F32_sub(a, base.F32_sub(base.F32_mul(a, Z), v))
	goto b
I:
	if base.F32_lt(a, float32(-0.25)) != 0 {
		goto N
	}
	aa = base.F32_sub(a, o)
	j = base.F32_add(base.F32_add(aa, aa), float32(1))
	goto b
H:
	j = base.F32_add(base.F32_mul(base.F32_sub(a, o), float32(0.5)), float32(-0.5))
	goto b
N:
	j = base.F32_mul(base.F32_sub(o, base.F32_add(a, float32(0.5))), float32(-2))
	goto b
J:
	G = base.F32_add(base.F32_sub(a, o), float32(1))
	if k == 128 {
		goto O
	}
	ac = base.F32_mul(G, ab)
P:
	j = base.F32_add(ac, float32(-1))
	goto b
O:
	ac = base.F32_mul(base.F32_add(G, G), float32(1.7014118e+38))
	goto P
K:
	af = base.F32_add(base.F32_sub(ad, ae), base.F32_sub(a, o))
	goto L
o:
	e = base.F32_add(i, i)
	Q = base.I32_reinterpret_f32(e)
	t = Q & 2147483647
	if 1100331076 <= uint32(t) {
		goto Q
	}
	if uint32(t) < 1051816473 {
		goto R
	}
	if 1065686417 < uint32(t) {
		goto k
	}
	if 0 <= Q {
		goto S
	}
	R = -1
	A = float32(-9.058001e-06)
	B = base.F32_add(e, float32(0.6931381))
l:
	ah = base.F32_sub(B, A)
	b = ah
	l = R
	I = base.F32_sub(base.F32_sub(B, ah), A)
T:
	ai = base.F32_mul(b, float32(0.5))
	w = base.F32_mul(b, ai)
	aj = base.F32_add(base.F32_mul(w, base.F32_add(base.F32_mul(w, float32(0.001580717)), float32(-0.033333212))), float32(1))
	ak = base.F32_sub(float32(3), base.F32_mul(aj, ai))
	al = base.F32_mul(w, base.F32_div(base.F32_sub(aj, ak), base.F32_sub(float32(6), base.F32_mul(b, ak))))
	if l == 0 {
		goto U
	}
	p = base.F32_sub(base.F32_sub(base.F32_mul(b, base.F32_sub(al, I)), I), w)
	switch l + 1 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	aI = l << 23
	an = base.F32_reinterpret_i32(aI + 1065353216)
	if 57 <= uint32(l) {
		goto X
	}
	ap = float32(1)
	aq = base.F32_reinterpret_i32(1065353216 - aI)
	if uint32(l) <= 22 {
		goto Y
	}
	ar = base.F32_add(base.F32_sub(b, base.F32_add(p, aq)), ap)
Z:
	K = base.F32_mul(ar, an)
m:
	g = K
c:
	r = base.F32_div(g, base.F32_add(g, float32(2)))
	goto d
R:
	if uint32(t) < 855638016 {
		K = e
		goto m
	}
	b = e
	l = 0
	I = float32(0)
	goto T
k:
	aH = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(e, float32(1.442695)), base.F32_copysign(float32(0.5), e)))
	ag = base.F32_convert_i32_s(aH)
	R = aH
	A = base.F32_mul(ag, float32(9.058001e-06))
	B = base.F32_add(e, base.F32_mul(ag, float32(-0.6931381)))
	goto l
Q:
	if 2139095040 < uint32(t) {
		K = e
		goto m
	}
	if Q < 0 {
		goto aa
	}
	if uint32(t) < 1118925336 {
		goto k
	}
	g = base.F32_mul(e, float32(1.7014118e+38))
	goto c
aa:
	g = float32(-1)
	goto c
S:
	R = 1
	A = float32(9.058001e-06)
	B = base.F32_add(e, float32(-0.6931381))
	goto l
U:
	g = base.F32_sub(b, base.F32_sub(base.F32_mul(b, al), w))
	goto c
W:
	if base.F32_lt(b, float32(-0.25)) != 0 {
		goto ab
	}
	am = base.F32_sub(b, p)
	g = base.F32_add(base.F32_add(am, am), float32(1))
	goto c
V:
	g = base.F32_add(base.F32_mul(base.F32_sub(b, p), float32(0.5)), float32(-0.5))
	goto c
ab:
	g = base.F32_mul(base.F32_sub(p, base.F32_add(b, float32(0.5))), float32(-2))
	goto c
X:
	J = base.F32_add(base.F32_sub(b, p), float32(1))
	if l == 128 {
		goto ac
	}
	ao = base.F32_mul(J, an)
ad:
	g = base.F32_add(ao, float32(-1))
	goto c
ac:
	ao = base.F32_mul(base.F32_add(J, J), float32(1.7014118e+38))
	goto ad
Y:
	ar = base.F32_add(base.F32_sub(ap, aq), base.F32_sub(b, p))
	goto Z
q:
	if uint32(u) < 855638016 {
		N = f
		goto g
	}
	c = f
	n = 0
	L = float32(0)
	goto s
e:
	aJ = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(f, float32(1.442695)), base.F32_copysign(float32(0.5), f)))
	as = base.F32_convert_i32_s(aJ)
	T = aJ
	C = base.F32_mul(as, float32(9.058001e-06))
	D = base.F32_add(f, base.F32_mul(as, float32(-0.6931381)))
	goto f
p:
	if 2139095040 < uint32(u) {
		N = f
		goto g
	}
	if S < 0 {
		goto ae
	}
	if uint32(u) < 1118925336 {
		goto e
	}
	h = base.F32_mul(f, float32(1.7014118e+38))
	goto a
ae:
	h = float32(-1)
	goto a
r:
	T = 1
	C = float32(9.058001e-06)
	D = base.F32_add(f, float32(-0.6931381))
	goto f
t:
	h = base.F32_sub(c, base.F32_sub(base.F32_mul(c, ax), x))
	goto a
v:
	if base.F32_lt(c, float32(-0.25)) != 0 {
		goto af
	}
	ay = base.F32_sub(c, q)
	h = base.F32_add(base.F32_add(ay, ay), float32(1))
	goto a
u:
	h = base.F32_add(base.F32_mul(base.F32_sub(c, q), float32(0.5)), float32(-0.5))
	goto a
af:
	h = base.F32_mul(base.F32_sub(q, base.F32_add(c, float32(0.5))), float32(-2))
	goto a
w:
	M = base.F32_add(base.F32_sub(c, q), float32(1))
	if n == 128 {
		goto ag
	}
	aA = base.F32_mul(M, az)
ah:
	h = base.F32_add(aA, float32(-1))
	goto a
ag:
	aA = base.F32_mul(base.F32_add(M, M), float32(1.7014118e+38))
	goto ah
x:
	aD = base.F32_add(base.F32_sub(aB, aC), base.F32_sub(c, q))
	goto y
z:
	aE = base.F32_neg(r)
	goto A
}
func Fn24513(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, o, e, p, q, d, i, j, k, f, r, l, s, n, g int32
	var t, u, v, w int32
	h = l0
	c = h & 255
	o = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == o {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != p {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + 1
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
		m.StepsLeft = b
		return
	}
c:
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(c)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = j - 1 | j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f + r
	l = 0
f:
	if l != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = s
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n == g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+15, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if v != 1 {
		goto a
	}
	goto a
d:
	n = i
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k | 32
	l = -1
	goto f
h:
	m.StepsLeft = b
	return
}
func Fn24528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn24655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, d, p, c, q, r, s, i, t, u, j, v, e, w, k int32
	var l, n, f, x, y, g int32
	h = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	m.StepsLeft = a - 1
	c = Fn7430(m, d+12, l1, 1)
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
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	if r != l2 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(i == 28)|base.B2i32(i == 920) == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn8252(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(e)+84))
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = l + 1
	if k < l {
		goto f
	}
	n = k
g:
	f = n
c:
	m.StepsLeft = a - 1
	Fn8248(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		g = h
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l0))) = y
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
	Fn8248(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = h
	goto b
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8439282)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 128, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	goto c
f:
	n = e
	goto g
}
func Fn24738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[112]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[112]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[113]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[112]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[112]))))
	return base.B2i32(h&31 == l1)
}
func Fn24742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[147]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[147]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[148]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[147]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[147]))))
	return int32(uint32(h)>>(uint(l2)%32)) & l1
}
func Fn24744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[147]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[147]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[148]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[147]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[147]))))
	return int32(uint32(i)>>(uint(l1)%32)) & d
}
func Fn24771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, e, k, x, y, z, d, c, A, B, o, f, C, D, E int32
	var F, G, H, I, J, K, p, g, L, N, O, P, Q, R, S, T int32
	var U, V, W int32
	var X, Y, q, Z, aa, ab, r, ac int64
	var i, s, t, l, j, u, v, n, ad float64
	_, _, _, _ = C, H, L, V
	h = 0
	w = m.G0
	e = w - 832
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+828)) = h
	m.StepsLeft = b - 1
	k = Fn17529(m, e+4, l3, h, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn20513(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = e + 828
	m.StepsLeft = b - 1
	c = Fn20769(m, e+208, y, k, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	B = m.G0
	o = 16
	f = B - o
	m.G0 = f
	m.StepsLeft = b - 1
	C = Fn24353(m, f)
	a = m.M
	b = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, uint32(f)))
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + o
	q = 1000
	Z = base.I64_div_s(Y, q)
	i = base.F64_convert_i64_s(X*q + Z)
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D <= 0 {
		goto h
	}
f:
	m.StepsLeft = b - 1
	H = Fn17525(m, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+828))
	if J <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	V = Fn20771(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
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
	G = Fn17156(m, i)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if E != 0 {
		l = s
		goto d
	}
	goto c
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if F != 0 {
		l = t
		goto d
	}
	goto c
i:
	K = m.G0
	p = 16
	g = K - p
	m.G0 = g
	m.StepsLeft = b - 1
	L = Fn24353(m, g)
	a = m.M
	b = m.StepsLeft
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	r = 1000
	ac = base.I64_div_s(ab, r)
	j = base.F64_convert_i64_s(aa*r + ac)
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N <= 0 {
		goto m
	}
g:
	m.StepsLeft = b - 1
	Fn20800(m, c, 1, -80, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn20782(m, c, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ad
	m.StepsLeft = b - 1
	T = Fn20786(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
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
	Q = Fn17156(m, j)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if O != 0 {
		n = u
		goto e
	}
	goto b
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if P != 0 {
		n = v
		goto e
	}
	goto b
	goto b
}
func Fn24866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, e, i, j, k, l, n, f, o int32
	var d int64
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = c - 1
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = c
	return f
f:
	m.StepsLeft = c - 1
	Fn5447(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if l1 != 0 {
		goto g
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	f = b
	goto e
g:
	m.StepsLeft = c - 1
	e = Fn5078(m, l1)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn24879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, d, h, t, u, i, v, f, j, k, w, g, x, l, n int32
	var y, o, z, p, A, q, B, C, D, E, r, e int32
	c = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	h = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if h == c {
		goto d
	}
	o = h
e:
	if l0 != 0 {
		q = l0
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	p = Fn11569(m, z, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto c
	}
	e = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
d:
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if t == 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	i = Fn8857(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	j = 58
	m.StepsLeft = a - 1
	k = Fn24548(m, f, j)
	b = m.M
	a = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if w == j {
		goto f
	}
	g = 0
g:
	if g == 0 {
		goto h
	}
	l = g - f
i:
	if i == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn8861(m, i, f, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 0 {
		e = c
		goto b
	}
	o = n
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	g = k
	goto g
h:
	m.StepsLeft = a - 1
	x = Fn24556(m, f)
	b = m.M
	a = m.StepsLeft
	l = x
	goto i
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	C = Fn6401(m, q, o, B, l1, d+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if C != 0 {
		goto j
	}
	r = 0
k:
	e = r
	goto b
j:
	r = E
	goto k
}
