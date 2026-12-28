package p101

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p95"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, c, h, I, J, K, L, i, q, N, r, j int32
	var s, t, u, k, O, P, Q, R, e, v, l, w, x, n, S, T int32
	var U, V, o, y, p, W, X, Y, Z, z, aa, ab int32
	var ac, A, B, f, d, ad, C, ae, D int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if g != E {
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn24409(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
e:
	switch c - 43 {
	case 0, 2:
		goto f
	default:
	}
	r = c - 58
	j = c
	s = 0
g:
	if uint32(r) < 4294967286 {
		goto b
	}
	if 9 < uint32(j-48) {
		d = 0
		goto c
	}
	t = j
	u = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if k != O {
		goto i
	}
	m.StepsLeft = b - 1
	Q = Fn24409(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
j:
	v = 48
	l = t + u*10 - v
	w = e - v
	if base.B2i32(l < 214748364)&base.B2i32(uint32(w) <= 9) != 0 {
		t = e
		u = l
		goto h
	}
	A = base.I64_extend_i32_s(l)
	if 9 < uint32(w) {
		d = A
		goto c
	}
	x = e
	B = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n != S {
		goto l
	}
	m.StepsLeft = b - 1
	U = Fn24409(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
m:
	y = o - 48
	f = base.I64_extend_i32_u(x) + B*10 - 48
	if base.B2i32(uint32(y) <= 9)&base.B2i32(f < 92233720368547758) != 0 {
		x = o
		B = f
		goto k
	}
	if 9 < uint32(y) {
		d = f
		goto c
	}
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if p != W {
		goto o
	}
	m.StepsLeft = b - 1
	Y = Fn24409(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = Y
p:
	if uint32(z-48) < 10 {
		goto n
	}
	d = f
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if 0 <= ad {
		goto q
	}
r:
	if s != 0 {
		goto s
	}
	C = d
t:
	D = C
u:
	m.StepsLeft = b
	return D
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ae < 0 {
		D = int64(-9223372036854775807 - 1)
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab - 1
	m.StepsLeft = b
	return int64(-9223372036854775807 - 1)
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h != I {
		goto v
	}
	m.StepsLeft = b - 1
	K = Fn24409(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
w:
	q = i - 58
	if base.B2i32(l1 == 0)|base.B2i32(4294967285 < uint32(q)) != 0 {
		r = q
		j = i
		s = base.B2i32(c == 45)
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ac < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N - 1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = F
	goto e
a:
	m.StepsLeft = b
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = J
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = P
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = T
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = X
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa - 1
	goto r
s:
	C = 0 - d
	goto t
}
func Fn389(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, s, t, u, i, k, v, f, w, o, x, y, g, l, z int32
	var A, B, p, q, C, h, D, n, E, r, j, e, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab int32
	_ = S
	d = m.G0
	c = d + -64
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s&2 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = u
	k = t * 24
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	g = y
	l = x * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == q+C*24 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if D == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	if E&16 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if r == 0 {
		goto b
	}
	j = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+r)))
	if e != 0 {
		goto k
	}
l:
	j = j + 4
	goto j
m:
	W = *(*int32)(unsafe.Add(a, uint32(e)+108))
	X = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn4518(m, X, W, 8470298, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	S = Fn4821(m, R, d+-4, d+-8, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8469088, d+-48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8469785, d+-32)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(f)+108))
	H = *(*int32)(unsafe.Add(a, uint32(f)+104))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	m.StepsLeft = b - 1
	Fn4518(m, H, G, 8470298, d+-16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if v != 0 {
		goto p
	}
q:
	o = 24
	i = i + o
	k = k - o
	goto d
p:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if w&16 != 0 {
		goto o
	}
	goto q
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if z != 0 {
		goto r
	}
s:
	p = 24
	g = g + p
	l = l - p
	goto f
r:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+15)))
	if B&16 != 0 {
		goto n
	}
	goto s
b:
	h = h + 24
	goto h
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if F&16 != 0 {
		goto m
	}
	goto l
a:
	m.StepsLeft = b
	return
}
func Fn460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, an, d, H, ao, y, ap, aq, I, J, ar, f, as, K, L, N int32
	var at, O, P, Q, R, S, T, U, au, n, av, aw, ax, V, W, X int32
	var c, e, o, ay, Y, p, z, q, az, Z, r, A, s, aA, B, t int32
	var C, u, aB, aa, ab, g, h, k, aC, v, D, aD, ac, ad, ae, af int32
	var E, ag, F, i, j, w, ah, aE, ai, aj, x, aF, aG, aH, aI, aJ int32
	var aK, ak, aL, aM, aN, aO, al, aP, G, aQ, aR, aS, aT, aU, am int32
	l = 0
	an = m.G0
	d = an - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H&-2 != 2 {
		goto k
	}
	y = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 6 {
		goto l
	}
	I = 1
	m.StepsLeft = b - 1
	J = Fn708(m, y, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if J != 0 {
		f = J
		goto g
	}
	O = y
	P = I
	Q = 4
m:
	R = O
	S = P
	T = Q
	U = 9
n:
	m.StepsLeft = b - 1
	Fn691(m, U, S, 0, T, R)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av == 3 {
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(V) < 2 {
		goto f
	}
	W = f + 16
	X = V + W
	c = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X-2) < uint32(c) {
		goto f
	}
	e = X - 1 - c
	o = 0
	if base.B2i32(c&3 == o)|base.B2i32(e == o) == o {
		goto r
	}
	g = c
	h = e
	k = base.B2i32(e != o)
e:
	if k == 0 {
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(58 == aC)|base.B2i32(uint32(h) < 4) == 0 {
		goto s
	}
	ag = g
	F = h
t:
	if F == 0 {
		goto h
	}
	i = ag
	j = F
c:
	w = i
	ah = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 58 == aE {
		goto v
	}
	ai = 1
	aj = ah - ai
	if aj != 0 {
		w = w + ai
		ah = aj
		goto u
	}
h:
	x = 0
w:
	if x == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if aF != 58 {
		c = x + 1
		goto q
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8447898, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
x:
	n = base.B2i32(N != 0)
	goto d
y:
	n = 0
	goto d
k:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		R = l
		S = l
		T = l
		U = 1
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	if H == 2 {
		n = l
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch as - 2 {
	case 0:
		goto y
	case 1:
		n = 1
		goto d
	default:
	}
	K = 3
	L = l0 + 80
	m.StepsLeft = b - 1
	N = Fn712(m, L, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if N != 2 {
		goto x
	}
	O = L
	P = K
	Q = 2
	goto m
l:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	f = aq
	goto g
o:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8397632, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if ax != 0 {
		goto b
	}
	goto p
f:
	if n != 0 {
		goto z
	}
A:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aJ != 7 {
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if aK == 0 {
		goto i
	}
	ak = l0 - -64
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	aM = Fn461(m, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn462(m, d, ak)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2147483392
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aR&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	m.StepsLeft = b - 1
	aT = Fn420(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto D
	}
	am = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	goto b
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay == 58 {
		goto F
	}
	Y = 1
	p = e - Y
	z = 0
	q = c + Y
	if base.B2i32(q&3 == z)|base.B2i32(p == z) != 0 {
		g = q
		h = p
		k = base.B2i32(p != z)
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 58 {
		i = q
		j = p
		goto c
	}
	Z = 2
	r = e - Z
	A = 0
	s = c + Z
	if base.B2i32(s&3 == A)|base.B2i32(r == A) != 0 {
		g = s
		h = r
		k = base.B2i32(r != A)
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 58 {
		i = s
		j = r
		goto c
	}
	B = 3
	t = e - B
	C = 0
	u = c + B
	if base.B2i32(u&B == C)|base.B2i32(t == C) != 0 {
		g = u
		h = t
		k = base.B2i32(t != C)
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB == 58 {
		i = u
		j = t
		goto c
	}
	aa = 4
	ab = e - aa
	g = c + aa
	h = ab
	k = base.B2i32(ab != 0)
	goto e
F:
	i = c
	j = e
	goto c
s:
	v = g
	D = h
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = aD ^ 976894522
	ad = -2139062144
	if (16843008-ac|ac)&ad != ad {
		i = v
		j = D
		goto c
	}
	ae = 4
	af = v + ae
	E = D - ae
	if 3 < uint32(E) {
		v = af
		D = E
		goto G
	}
	ag = af
	F = E
	goto t
v:
	x = w
	goto w
z:
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8971459, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if aI != 0 {
		goto b
	}
	goto A
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if al&65280 == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
	goto j
B:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
	goto C
D:
	am = 3
	goto E
}
func Fn515(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, I, c, p, q, J, r, K, e, s, f, L, t, N, u, O int32
	var P, v, Q, R, d, g, S, T, w, U, V, x, W, y, h, X int32
	var z, Y, A, Z, aa, ab, i, ac, ad, B, ae, C, j, af, D, ag int32
	var k, ah, ai, aj, l, ak, E, F, al, n, G, am, an, ao, ap, aq int32
	var ar, as, H, at, au, av int32
	o = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	if base.B2i32(l0 == o)|base.B2i32(l1 == o) != 0 {
		goto a
	}
	if l0 == l1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(p == 57529452)|base.B2i32(p == 57529784) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 57529452 {
		goto c
	}
	if q != 57529784 {
		goto g
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K&-1008 == 0 {
		goto e
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4422(m, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn4683(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	e = c + 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if s != f {
		goto i
	}
	u = f
j:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+104))
	m.StepsLeft = b - 1
	v = Fn816(m, u, l1, P, 1, c+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	d = v
	g = base.B2i32(R != 10)
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 8 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == U {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if y != h {
		goto n
	}
	A = h
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	m.StepsLeft = b - 1
	i = Fn816(m, A, Z, ab, 1, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ad == 10 {
		goto p
	}
	B = i
q:
	d = B
	g = 1
	goto f
i:
	m.StepsLeft = b - 1
	L = Fn4771(m, s, f)
	a = m.M
	b = m.StepsLeft
	if L&1 != 0 {
		goto r
	}
	t = 57529428
s:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N
	goto j
r:
	t = 57529304
	goto s
b:
	m.StepsLeft = b
	return
p:
	d = i
	g = 0
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if C != j {
		goto t
	}
	k = j
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	m.StepsLeft = b - 1
	l = Fn816(m, k, ah, aj, 1, c+8)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E == 10 {
		goto v
	}
	n = l
	G = E
w:
	if G == 1 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if ar != l1 {
		e = n
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at&-1008 != 0 {
		goto a
	}
	goto e
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	B = S + 8
	goto q
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	if x == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W&-1008 == 0 {
		goto e
	}
	goto a
n:
	m.StepsLeft = b - 1
	X = Fn4771(m, y, h)
	a = m.M
	b = m.StepsLeft
	if X&1 != 0 {
		goto y
	}
	z = 57529428
z:
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Y
	goto o
y:
	z = 57529304
	goto z
t:
	m.StepsLeft = b - 1
	af = Fn4771(m, C, j)
	a = m.M
	b = m.StepsLeft
	if af&1 != 0 {
		goto A
	}
	D = 57529428
B:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	k = ag
	goto u
A:
	D = 57529304
	goto B
v:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	n = F + 8
	G = al
	goto w
x:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+104))
	m.StepsLeft = b - 1
	Fn807(m, k, am, ao, c+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq - 1
	goto a
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aa, c, i, D, d, j, f, E, k, g, F, G, e, l, H int32
	var h, I, n, ab, o, ac, ad, J, ae, K, L, N, af, O, p, ag int32
	var q, ah, ai, P, aj, Q, R, S, ak, al, am, an, r, T, s, ao int32
	var t, ap, aq, U, ar, V, W, X, as, at, au, u, av, v, aw, w int32
	var ax, ay, az, x, Y, aA, aB, aC, y, aD, z, aE, A, aF, aG, aH int32
	var B, Z, aI, aJ int32
	_, _, _, _, _ = ac, ah, ap, ax, aF
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if C != 256 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn625(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(aw) {
		x = v
		Y = u
		goto f
	}
	w = v
g:
	m.StepsLeft = b - 1
	ax = Fn5065(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = w
	Y = az
f:
	aA = 123
	*(*uint8)(unsafe.Add(a, uint32(x+Y+15))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = x
	m.StepsLeft = b - 1
	Fn634(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(aE) {
		B = z
		Z = y
		goto i
	}
	A = z
j:
	m.StepsLeft = b - 1
	aF = Fn5065(m, l0, A, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = A
	Z = aH
i:
	aI = 125
	*(*uint8)(unsafe.Add(a, uint32(B+Z+15))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = B
	m.StepsLeft = b
	return
d:
	if C != 64 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aa != 6 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = i + 16
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = 0
	if d == j {
		h = j
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = 255
	if base.B2i32(base.B2i32(f == 95)|base.B2i32(126 < uint32(f))|base.B2i32(229 < uint32((f-91)&E)) == 0)&base.B2i32(uint32((f-123)&E) < 230) != 0 {
		h = j
		goto b
	}
	k = i + 17
	g = d - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = base.B2i32(g == 0)
	if g == 0 {
		h = F
		goto b
	}
	G = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 255
	H = 229
	if base.B2i32(126 < uint32(e))|base.B2i32(245 < uint32((e-58)&l))|base.B2i32(e == 95)|(base.B2i32(uint32(H) < uint32((e-91)&l))|base.B2i32(uint32(H) < uint32((e-123)&l))) != 0 {
		k = k + G
		g = g - G
		goto k
	}
	h = F
b:
	if h != 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = O + 2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ag) {
		Q = p
		R = c
		S = O
		goto n
	}
	q = p
o:
	m.StepsLeft = b - 1
	ah = Fn5065(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = q
	R = P
	S = aj
n:
	ak = 10107
	*(*uint16)(unsafe.Add(a, uint32(R+S)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = Q
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn647(m, l0, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = T + 2
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(ao) {
		V = r
		W = s
		X = T
		goto q
	}
	t = s
r:
	m.StepsLeft = b - 1
	ap = Fn5065(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = U
	W = t
	X = ar
q:
	as = 32039
	*(*uint16)(unsafe.Add(a, uint32(V+X)+16)) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = W
	m.StepsLeft = b
	return
l:
	if c != 0 {
		goto s
	}
	o = d
t:
	m.StepsLeft = b - 1
	ac = Fn5065(m, l0, o, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = o
	L = J
	N = ae
u:
	if d != 0 {
		goto v
	}
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = K
	m.StepsLeft = b
	return
s:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = I + d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(ab) {
		K = n
		L = c
		N = I
		goto u
	}
	o = n
	goto t
a:
	m.StepsLeft = b
	return
v:
	base.MemoryCopy(m, L+N+16, D, d)
	goto w
m:
	q = 2
	goto o
p:
	t = 2
	goto r
e:
	w = 1
	goto g
h:
	A = 1
	goto j
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, Q, b, y, z, R, g, S, T, d, n, U, h, V, A, W int32
	var e, B, o, C, X, p, Y, q, Z, f, aa, ab, ac, D, E, i int32
	var ad, r, ae, af, F, s int32
	var G, ag, ah, ai, aj, H, ak, al, t, am, an, j, u, I, J, ao int64
	var ap, K, L, N, v, O, aq, P, k, w, x int64
	_, _, _, _ = R, U, aa, ad
	l = 0
	G = 0
	Q = m.G0
	b = Q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	m.StepsLeft = c - 1
	y = Fn24344(m, l0, 3, b+32)
	a = m.M
	c = m.StepsLeft
	z = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y | z
	m.StepsLeft = c - 1
	R = Fn24344(m, l0, z, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 52
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if l4 != 0 {
		goto g
	}
h:
	if g != 26 {
		goto i
	}
	if l1 != 0 {
		s = l
		goto c
	}
	if l2 != 0 {
		goto j
	}
	j = G
	u = G
	h = 0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = 12291
	A = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	B = -1
	if h == A {
		o = B
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	if 2147482 < uint64(I) {
		o = B
		goto d
	}
	J = 1000
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ap = base.I64_div_s(ao, J)
	o = base.I32_wrap_i64(I*J + ap)
d:
	m.StepsLeft = c - 1
	C = Fn24345(m, e+8, 1, o)
	a = m.M
	c = m.StepsLeft
	X = int32(*(*int16)(unsafe.Add(a, uint32(e)+14)))
	m.G0 = e + 16
	if 0 < C {
		goto k
	}
	p = C
l:
	if p < 0 {
		goto m
	}
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	ac = m.G0
	D = 32
	E = ac - D
	m.G0 = E
	*(*int32)(unsafe.Add(a, _consts[3])) = 50
	m.G0 = E + D
	i = -1
b:
	if l1 == 0 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l4 != 0 {
		goto q
	}
r:
	if r == 0 {
		s = i
		goto c
	}
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ae = Fn843(m, r)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto s
	}
	F = ae
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
e:
	s = -1
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	goto h
i:
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	S = Fn843(m, g)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		F = S
		goto t
	}
s:
	m.StepsLeft = c
	return 0
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	d = b + 56
	n = b + 72
	m.StepsLeft = c - 1
	U = Fn24350(m, d)
	a = m.M
	c = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(n)))
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	H = ai + aj
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = *(*int64)(unsafe.Add(a, uint32(n)+8))
	t = ak + al
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	if 1000000 <= t {
		goto u
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(b)+64))
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	j = an
	u = am
	h = n
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = H + 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t - 1000000
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	i = 0
	goto b
k:
	p = X
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	if Y != 27 {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	q = b + 40
	Z = m.G0
	f = Z - 16
	m.G0 = f
	if q != 0 {
		goto x
	}
y:
	m.G0 = f + 16
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if j == v {
		goto z
	}
	if j <= v {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	P = aq
A:
	k = u - P
	if k < 0 {
		goto B
	}
	w = k
C:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = j + k>>63 - v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	if 0 <= x {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w - 1000000
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x + 1
	goto a
w:
	i = -1
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = c - 1
	aa = Fn24361(m, 0, 1000, f+8)
	a = m.M
	c = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	L = 1000000000
	N = base.I64_div_u_s(K, L)
	*(*int64)(unsafe.Add(a, uint32(q))) = N
	ab = base.I32_div_u_s(base.I32_wrap_i64(K-N*L), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(ab)
	goto y
z:
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if O < u {
		P = O
		goto A
	}
	goto f
B:
	w = k + 1000000
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 73
	i = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	m.StepsLeft = c - 1
	ad = Fn24344(m, l0, 4, b)
	a = m.M
	c = m.StepsLeft
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto r
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, d, a0, al, am, S, a1, an, c, q, a2, e, g, w, a3, ao int32
	var x, T, y, a4, ap, z, U, A, a5, V, B, W, C, a6, aq, ar int32
	var h, i, r, a7, D, X, a8, as, at, au, av, Y, aw, Z, l, n int32
	var E, ax, a9, ay, az, F, s, f, G, ba, aA, H, aa, I, bb, aB int32
	var J, ab, K, bc, ac, L, ad, N, bd, aC, aD, j, k, t, be, O int32
	var ae, bf, aE, aF, aG, aH, af, aI, ag, o, p, P, aJ, bg, aK, aL int32
	var u, bh, aM, aN, ah, aO, aP, Q, bi, R, bj, bk, bl, bm, aQ, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, aR, aS, by, bz, aT, aU int32
	var ai, aV, aW, aj, bA, ak, v int32
	var aX, bB, aY int64
	_ = bi
	aZ = m.G0
	d = aZ - 16
	m.G0 = d
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if a0 != 0 {
		goto j
	}
	al = 57655228
k:
	aX = int64(*(*int32)(unsafe.Add(a, uint32(al))))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = am + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = S + a1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = an
	c = S
	q = an
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(c) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = c + a2
	g = q - e
	w = 0
	if base.B2i32(e&3 == w)|base.B2i32(g == w) == w {
		goto m
	}
	h = e
	i = g
	r = base.B2i32(g != w)
e:
	if r == 0 {
		goto h
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(38 == a7)|base.B2i32(uint32(i) < 4) == 0 {
		goto n
	}
	aw = h
	Z = i
o:
	if Z == 0 {
		goto h
	}
	l = aw
	n = Z
b:
	E = l
	ax = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 38 == a9 {
		goto q
	}
	ay = 1
	az = ax - ay
	if az != 0 {
		E = E + ay
		ax = az
		goto p
	}
h:
	F = 0
r:
	if F|l2 == 0 {
		goto s
	}
	if F != 0 {
		goto t
	}
	s = q
u:
	f = s - c
	G = 0
	if base.B2i32(c&3 == G)|base.B2i32(f == G) == G {
		goto v
	}
	j = c
	k = f
	t = base.B2i32(f != G)
f:
	if t == 0 {
		goto i
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(61 == be)|base.B2i32(uint32(k) < 4) == 0 {
		goto w
	}
	aI = j
	ag = k
x:
	if ag == 0 {
		goto i
	}
	o = aI
	p = ag
c:
	P = o
	aJ = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 61 == bg {
		goto z
	}
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		P = P + aK
		aJ = aL
		goto y
	}
i:
	u = 0
A:
	if u == 0 {
		goto B
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bh)
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = u + 1
	ah = aM
	aO = u - aM
	aP = aN
	Q = s - aN
C:
	m.StepsLeft = b - 1
	bi = Fn868(m, ah, ah, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn5042(m, aP, Q)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	if bk != 0 {
		goto D
	}
	if Q != 0 {
		goto E
	}
	aQ = 0
F:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 0, bn, d+12, aQ, d+8)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto G
	}
H:
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4984(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bv != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = s + base.B2i32(s != aR)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aY = bB + 1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aY
	if uint64(aX) < uint64(aY) {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	if bz == 0 {
		c = aS
		q = aR
		goto l
	}
J:
	v = -1
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
j:
	al = 57531848
	goto k
d:
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	if aT != 0 {
		goto K
	}
	aU = 0
L:
	if aT|l2 != 0 {
		v = aU
		goto g
	}
	ai = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = aV + 16
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aW == aj {
		v = ai
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = bA - aj
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = ak
	if ak == 0 {
		v = ai
		goto g
	}
	base.MemoryCopy(m, aW, aj, ak)
	v = ai
	goto g
m:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 == 38 {
		goto M
	}
	ao = 1
	x = g - ao
	T = 0
	y = e + ao
	if base.B2i32(y&3 == T)|base.B2i32(x == T) != 0 {
		h = y
		i = x
		r = base.B2i32(x != T)
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a4 == 38 {
		l = y
		n = x
		goto b
	}
	ap = 2
	z = g - ap
	U = 0
	A = e + ap
	if base.B2i32(A&3 == U)|base.B2i32(z == U) != 0 {
		h = A
		i = z
		r = base.B2i32(z != U)
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a5 == 38 {
		l = A
		n = z
		goto b
	}
	V = 3
	B = g - V
	W = 0
	C = e + V
	if base.B2i32(C&V == W)|base.B2i32(B == W) != 0 {
		h = C
		i = B
		r = base.B2i32(B != W)
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a6 == 38 {
		l = C
		n = B
		goto b
	}
	aq = 4
	ar = g - aq
	h = e + aq
	i = ar
	r = base.B2i32(ar != 0)
	goto e
M:
	l = e
	n = g
	goto b
n:
	D = h
	X = i
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	as = a8 ^ 640034342
	at = -2139062144
	if (16843008-as|as)&at != at {
		l = D
		n = X
		goto b
	}
	au = 4
	av = D + au
	Y = X - au
	if 3 < uint32(Y) {
		D = av
		X = Y
		goto N
	}
	aw = av
	Z = Y
	goto o
q:
	F = E
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = q - c
	goto d
t:
	s = F
	goto u
v:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ba == 61 {
		goto O
	}
	aA = 1
	H = f - aA
	aa = 0
	I = c + aA
	if base.B2i32(I&3 == aa)|base.B2i32(H == aa) != 0 {
		j = I
		k = H
		t = base.B2i32(H != aa)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bb == 61 {
		o = I
		p = H
		goto c
	}
	aB = 2
	J = f - aB
	ab = 0
	K = c + aB
	if base.B2i32(K&3 == ab)|base.B2i32(J == ab) != 0 {
		j = K
		k = J
		t = base.B2i32(J != ab)
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bc == 61 {
		o = K
		p = J
		goto c
	}
	ac = 3
	L = f - ac
	ad = 0
	N = c + ac
	if base.B2i32(N&ac == ad)|base.B2i32(L == ad) != 0 {
		j = N
		k = L
		t = base.B2i32(L != ad)
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bd == 61 {
		o = N
		p = L
		goto c
	}
	aC = 4
	aD = f - aC
	j = c + aC
	k = aD
	t = base.B2i32(aD != 0)
	goto f
O:
	o = c
	p = f
	goto c
w:
	O = j
	ae = k
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	aE = bf ^ 1027423549
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		o = O
		p = ae
		goto c
	}
	aG = 4
	aH = O + aG
	af = ae - aG
	if 3 < uint32(af) {
		O = aH
		ae = af
		goto P
	}
	aI = aH
	ag = af
	goto x
z:
	u = P
	goto A
B:
	ah = c
	aO = f
	aP = 9076928
	Q = 0
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn4984(m, R)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	bm = Fn868(m, R, R, Q)
	a = m.M
	b = m.StepsLeft
	aQ = bm
	goto F
G:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn880(m, br, bs, bt, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8977911, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto J
K:
	aU = -1
	goto L
}
func Fn1048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, af, ag, aQ, aR, aS, aT, u, aU, aV, aW, aX, aY, v, c, d int32
	var A, B, ah, C, aZ, ai, aj, a0, h, a1, ak, al, a2, i, a3, a4 int32
	var am, an, a5, ao, e, a6, ap, f, a7, a8, a9, j, D, ba, E, F int32
	var aq, bb, ar, as, at, G, H, bc, I, au, J, K, av, bd, k, be int32
	var bf, l, L, bg, N, O, aw, bh, ax, ay, az, P, Q, bi, R, aA int32
	var S, T, aB, bj, w, aC, U, V, W, aD, aE, aF, X, aG, x, aH int32
	var n, aI, bk, bl, bm, Y, o, aJ, bn, bo, bp, Z, p, aK, bq, br int32
	var bs, aa, q, aL, bt, bu, bv, ab, r, aM, bw, bx, by, ac, s, aN int32
	var bz, bA, bB, ad, t, aO, aP, bC, bD, bE, bF, bG, g, bH, bI int32
	var y, z int64
	_, _ = a8, be
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if af != 0 {
		goto j
	}
	if ae != 0 {
		goto k
	}
	ag = 0
l:
	m.StepsLeft = a
	return ag
m:
	if af == 35 {
		goto n
	}
	m.StepsLeft = a - 1
	aS = Fn1047(m, l0)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	u = aS
o:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aU == 35 {
		goto p
	}
	m.StepsLeft = a - 1
	aX = Fn1047(m, l1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = aX
q:
	c = v
	d = u
	A = u
	B = v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ah == 0 {
		goto d
	}
	C = 0
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(B == C)|(base.B2i32(aZ == C)|base.B2i32(A == C)) != 0 {
		goto d
	}
	ai = 46
	m.StepsLeft = a - 1
	aj = Fn24545(m, d, ai)
	b = m.M
	a = m.StepsLeft
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if a0 == ai {
		goto s
	}
	h = 0
t:
	if h != 0 {
		goto u
	}
v:
	ak = 46
	m.StepsLeft = a - 1
	al = Fn24545(m, c, ak)
	b = m.M
	a = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if a2 == ak {
		goto w
	}
	i = 0
x:
	if i != 0 {
		goto y
	}
z:
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	am = 48
	an = a4 - am
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((a5-am)&255) <= 9 {
		goto A
	}
	if uint32(an&255) < 10 {
		goto B
	}
	n = 9509744
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = *(*int32)(unsafe.Add(b, uint32(n)))
	if aI != 0 {
		goto D
	}
	Y = -1
E:
	o = 9509744
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(o)))
	if aJ != 0 {
		goto G
	}
	Z = -1
H:
	t = base.B2i32(Z < Y) - base.B2i32(Y < Z)
c:
	if t != 0 {
		g = t
		goto b
	}
	if i != 0 {
		goto I
	}
	aO = c
J:
	if h != 0 {
		goto K
	}
	aP = d
L:
	c = aO
	d = aP
	A = h
	B = i
	goto r
j:
	if ae != 0 {
		goto m
	}
	m.StepsLeft = a
	return 1
k:
	ag = -1
	goto l
n:
	m.StepsLeft = a - 1
	aQ = Fn5041(m, l0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		u = aQ
		goto o
	}
a:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	aV = Fn5041(m, l1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	v = aV
	goto q
b:
	m.StepsLeft = a - 1
	Fn4984(m, u)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, v)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
M:
	if A != 0 {
		goto N
	}
	if B == 0 {
		goto O
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32((bE-48)&255) < 10 {
		goto P
	}
	m.StepsLeft = a - 1
	bF = Fn1048(m, 9014423, c)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = bF
	goto b
d:
	goto M
s:
	h = aj
	goto t
u:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(a1)
	goto v
w:
	i = al
	goto x
y:
	a3 = 0
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(a3)
	goto z
B:
	r = 9509744
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = *(*int32)(unsafe.Add(b, uint32(r)))
	if aM != 0 {
		goto R
	}
	ac = -1
S:
	s = 9509744
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = *(*int32)(unsafe.Add(b, uint32(s)))
	if aN != 0 {
		goto U
	}
	ad = -1
V:
	t = base.B2i32(ad < ac) - base.B2i32(ac < ad)
	goto c
W:
	p = 9509744
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int32)(unsafe.Add(b, uint32(p)))
	if aK != 0 {
		goto Y
	}
	aa = -1
Z:
	q = 9509744
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = *(*int32)(unsafe.Add(b, uint32(q)))
	if aL != 0 {
		goto ab
	}
	ab = -1
ac:
	t = base.B2i32(ab < aa) - base.B2i32(aa < ab)
	goto c
A:
	if 9 < uint32(an&255) {
		goto W
	}
	ao = d - 1
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = ao + 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if a6 == 48 {
		ao = e
		goto ad
	}
	ap = c - 1
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = ap + 1
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if a7 == 48 {
		ap = f
		goto ae
	}
	a8 = 8927310
	a9 = m.G0
	j = a9 - 32
	y = 0
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = y
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = y
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(j))) = y
	D = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if D == 0 {
		goto af
	}
	ba = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	if ba != 0 {
		goto ag
	}
	K = 0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = K + 1
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(e+K))))
	if bd == D {
		K = av
		goto ah
	}
	k = av - 1
e:
	be = 8927310
	bf = m.G0
	l = bf - 32
	z = 0
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = z
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(l))) = z
	L = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	if L == 0 {
		goto ai
	}
	bg = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	if bg != 0 {
		goto aj
	}
	T = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = T + 1
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(f+T))))
	if bj == L {
		T = aB
		goto ak
	}
	w = aB - 1
f:
	if k != w {
		goto al
	}
	U = 0
	if k == U {
		x = U
		goto g
	}
	V = e
	W = f
	aD = k
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aE == aF {
		goto an
	}
	x = aE - aF
g:
	aH = 0
	t = base.B2i32(aH < x) - base.B2i32(x < aH)
	goto c
af:
	k = 0
	goto e
ag:
	E = 8927311
	F = D
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = j + int32(uint32(F)>>3)&28
	bb = *(*int32)(unsafe.Add(b, uint32(aq)))
	ar = 1
	*(*int32)(unsafe.Add(b, uint32(aq))) = int32(int64(bb) | int64(ar<<(uint(F)%32)))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if as != 0 {
		E = E + ar
		F = as
		goto ao
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if at == 0 {
		J = e
		goto h
	}
	G = e
	H = at
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = *(*int32)(unsafe.Add(b, uint32(j+int32(uint32(H)>>3)&28)))
	if int32(uint32(bc)>>(uint(H)%32))&1 == 0 {
		J = G
		goto h
	}
	I = G + 1
	au = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if au != 0 {
		G = I
		H = au
		goto ap
	}
	J = I
h:
	k = J - e
	goto e
ai:
	w = 0
	goto f
aj:
	N = 8927311
	O = L
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = l + int32(uint32(O)>>3)&28
	bh = *(*int32)(unsafe.Add(b, uint32(aw)))
	ax = 1
	*(*int32)(unsafe.Add(b, uint32(aw))) = int32(int64(bh) | int64(ax<<(uint(O)%32)))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ay != 0 {
		N = N + ax
		O = ay
		goto aq
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if az == 0 {
		S = f
		goto i
	}
	P = f
	Q = az
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = *(*int32)(unsafe.Add(b, uint32(l+int32(uint32(Q)>>3)&28)))
	if int32(uint32(bi)>>(uint(Q)%32))&1 == 0 {
		S = P
		goto i
	}
	R = P + 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aA != 0 {
		P = R
		Q = aA
		goto ar
	}
	S = R
i:
	w = S - f
	goto f
al:
	if uint32(k) < uint32(w) {
		goto as
	}
	aC = 1
at:
	g = aC
	goto b
as:
	aC = -1
	goto at
an:
	X = 1
	aG = aD - X
	if aG != 0 {
		V = V + X
		W = W + X
		aD = aG
		goto am
	}
	x = U
	goto g
au:
	n = n + 12
	goto C
D:
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(n+4))))
	m.StepsLeft = a - 1
	bl = Fn24555(m, d, aI, bk)
	b = m.M
	a = m.StepsLeft
	if bl != 0 {
		goto au
	}
	bm = *(*int32)(unsafe.Add(b, uint32(n+8)))
	Y = bm
	goto E
av:
	o = o + 12
	goto F
G:
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(o+4))))
	m.StepsLeft = a - 1
	bo = Fn24555(m, c, aJ, bn)
	b = m.M
	a = m.StepsLeft
	if bo != 0 {
		goto av
	}
	bp = *(*int32)(unsafe.Add(b, uint32(o+8)))
	Z = bp
	goto H
aw:
	p = p + 12
	goto X
Y:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(p+4))))
	m.StepsLeft = a - 1
	br = Fn24555(m, 9014423, aK, bq)
	b = m.M
	a = m.StepsLeft
	if br != 0 {
		goto aw
	}
	bs = *(*int32)(unsafe.Add(b, uint32(p+8)))
	aa = bs
	goto Z
ax:
	q = q + 12
	goto aa
ab:
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(q+4))))
	m.StepsLeft = a - 1
	bu = Fn24555(m, c, aL, bt)
	b = m.M
	a = m.StepsLeft
	if bu != 0 {
		goto ax
	}
	bv = *(*int32)(unsafe.Add(b, uint32(q+8)))
	ab = bv
	goto ac
ay:
	r = r + 12
	goto Q
R:
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(r+4))))
	m.StepsLeft = a - 1
	bx = Fn24555(m, d, aM, bw)
	b = m.M
	a = m.StepsLeft
	if bx != 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(b, uint32(r+8)))
	ac = by
	goto S
az:
	s = s + 12
	goto T
U:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(s+4))))
	m.StepsLeft = a - 1
	bA = Fn24555(m, 9014423, aN, bz)
	b = m.M
	a = m.StepsLeft
	if bA != 0 {
		goto az
	}
	bB = *(*int32)(unsafe.Add(b, uint32(s+8)))
	ad = bB
	goto V
I:
	aO = i + 1
	goto J
K:
	aP = h + 1
	goto L
N:
	if uint32((ah-48)&255) < 10 {
		goto aA
	}
	m.StepsLeft = a - 1
	bC = Fn1048(m, d, 9014423)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g = bC
	goto b
aA:
	g = 1
	goto b
O:
	g = 0
	goto b
P:
	g = -1
	goto b
}
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, i, f, g, j, k, l, n, o, r, p, s, h int32
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(e|32 == 120)
	if i == 0 {
		goto e
	}
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if i == 0 {
		goto a
	}
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 6) == 0 {
		goto b
	}
	if e|32 != 120 {
		goto a
	}
	l = 16
	n = f
f:
	m.StepsLeft = b - 1
	o = Fn24537(m, n, c+12, l)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(s != 59)|base.B2i32(1114111 < o) != 0 {
		h = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	h = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	h = -1
	goto c
d:
	if 9 < uint32((j-48)&255) {
		goto b
	}
	l = 10
	n = k
	goto f
e:
	j = e
	k = d
	goto d
a:
	j = g
	k = f
	goto d
g:
	m.StepsLeft = b
	return 0
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, d, B, g, h, C, k, D, E, F, l, G, H, n, o int32
	var p, I, J, K, c, L, N, i, q, O, P, Q, R, S, T, f int32
	var U, r, V, W, X, Y, s, e, t, Z, u, v, aa, ab, j, w int32
	var ac, x, y int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z == 6 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	m.StepsLeft = b - 1
	d = Fn4725(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&64 != 0 {
		goto f
	}
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 6 {
		goto h
	}
	c = o
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = N + p
	q = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 1 {
		goto c
	}
	if q&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn5037(m, c, 1, i, 24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U & -513
	j = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = ac + 1
	if x != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	h = Fn4982(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	k = h + 16
	if g != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(k+g))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	l = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, k, d+16, g)
	goto o
f:
	n = 6
	goto g
h:
	m.StepsLeft = b - 1
	Fn4718(m, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K
	goto i
c:
	r = i&-8 + 24
	if q&1 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn5032(m, r)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = 22
	e = X
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	t = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Z + t
	if u != 0 {
		goto r
	}
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		j = e
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab - 1
	j = e
	goto d
j:
	m.StepsLeft = b - 1
	Q = Fn5038(m, c, 1, i, 24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto k
p:
	m.StepsLeft = b - 1
	V = Fn4982(m, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 150
	e = V
	goto q
r:
	v = 16
	base.MemoryCopy(m, e+v, c+v, u)
	goto s
l:
	y = 16
	base.MemoryCopy(m, j+p+y, w+y, x)
	goto m
}
func Fn1678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, R, z, A, S, c, B, j, C, e, d, T, D, U, k, V int32
	var W, l, n, X, Y, Z, aa, g, ab, ac, E, ad, ae, af, ag, o int32
	var p, q, F, G, H, r, I, s, ah, ai, aj, ak, f, al, J, am int32
	var an, t, u, v, K, L, N, w, O, x, ao, ap, h, i, aq, P int32
	var ar, Q int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y == 1 {
		goto k
	}
	if uint32(y) < 255 {
		c = l1
		goto e
	}
	A = 0
	m.StepsLeft = b - 1
	Fn24279(m, A, 2, 8645630, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	B = 0
	j = c + 16
	if c != 0 {
		goto l
	}
	C = B
m:
	m.StepsLeft = b - 1
	e = Fn24446(m, l0, C)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto n
	}
	Q = B
o:
	m.StepsLeft = b
	return Q
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if R != 48 {
		goto p
	}
	z = 0
q:
	c = z
	goto e
p:
	z = l1
	goto q
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return c
l:
	C = j
	goto m
n:
	if c == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(T)
	if l0 != 0 {
		goto r
	}
	D = 0
s:
	if D == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != d {
		goto c
	}
	t = 0
	if d == t {
		x = t
		goto f
	}
	u = j
	v = e
	K = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L == N {
		goto v
	}
	x = L - N
f:
	if x != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
	goto b
c:
	m.StepsLeft = b - 1
	h = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn5032(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	P = i + 16
	if h != 0 {
		goto w
	}
x:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(h+P))) = uint8(ar)
	Q = i
	goto o
r:
	D = base.B2i32(l0 != 6)
	goto s
t:
	m.StepsLeft = b - 1
	U = Fn24428(m)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(U) {
		goto y
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(Z)
z:
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(aa)
g:
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	if g == 0 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ab&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ac - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	if d != 1 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae != 67 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b
	return af
y:
	m.StepsLeft = b - 1
	k = Fn24443(m, 14)
	a = m.M
	b = m.StepsLeft
	V = 1
	*(*uint16)(unsafe.Add(a, _consts[11])) = uint16(V)
	if k == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	W = Fn24553(m, k)
	a = m.M
	b = m.StepsLeft
	l = 10716272
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	X = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn4749(m, k, W, n, X)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		l = l + 4
		goto A
	}
	goto z
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != d {
		goto i
	}
	o = 0
	if d == o {
		s = o
		goto j
	}
	p = j
	q = e
	F = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G == H {
		goto C
	}
	s = G - H
j:
	if s != 0 {
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&64 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	goto b
i:
	m.StepsLeft = b - 1
	f = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 22
	J = f + 16
	if d != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[13])) = f
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(J+d))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	m.StepsLeft = b
	return f
C:
	r = 1
	I = F - r
	if I != 0 {
		p = p + r
		q = q + r
		F = I
		goto B
	}
	s = o
	goto j
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	goto E
F:
	base.MemoryCopy(m, J, e, d)
	goto G
v:
	w = 1
	O = K - w
	if O != 0 {
		u = u + w
		v = v + w
		K = O
		goto u
	}
	x = t
	goto f
w:
	base.MemoryCopy(m, P, e, h)
	goto x
}
func Fn1935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, f, y, o, z, j, A, p, U, h, V, W, g, d, X, Y int32
	var i, Z, aa, c, B, e, C, k, q, D, E, ab, r, ac, ad, l int32
	var F, s, G, H, ae, t, n, I, u, J, v, af, w, ag, ah, K int32
	var ai, x, L, N, O, aj, P, Q, ak, R, al, am, an, S, ao int32
	var ap, aq, ar int64
	_ = ag
	T = m.G0
	f = T - 32
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(y)+16))
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	if o == z {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 != 0 {
		c = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
b:
	B = f + 31
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e < 0 {
		goto f
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(ad)
	l = e
	F = B
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = F - 1
	G = 10
	H = base.I32_div_u_s(l, G)
	ae = l - H*G | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ae)
	if 9 < uint32(l) {
		l = H
		F = s
		goto g
	}
	t = s
h:
	n = B - t
	I = e + n + 6
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto i
	}
	w = I
j:
	m.StepsLeft = b - 1
	ag = Fn5065(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = K
	L = w
	N = ai
k:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	O = x + N
	aj = 14927
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(aj)
	P = O + 18
	if n != 0 {
		goto l
	}
m:
	Q = P + n
	ak = 8762
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(ak)
	R = Q + 2
	if e != 0 {
		goto n
	}
o:
	al = 14882
	*(*uint16)(unsafe.Add(a, uint32(R+e))) = uint16(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	S = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
d:
	m.G0 = f + 32
	m.StepsLeft = b
	return base.B2i32(o == z)
e:
	j = 0
	A = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if A == j {
		g = j
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4554(m, A, 8705299, 27)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		g = j
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if U != 6 {
		g = j
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if V&64 != 0 {
		g = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	g = h
a:
	if g != 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 94489280512
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		Y = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(Y)
		ap = *(*int64)(unsafe.Add(a, _consts[16]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
		aq = *(*int64)(unsafe.Add(a, _consts[17]))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
		ar = *(*int64)(unsafe.Add(a, _consts[18]))
		*(*int64)(unsafe.Add(a, uint32(d)+30)) = ar
		c = d
		goto b
	}
c:
	m.StepsLeft = b
	return 0
f:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(C)
	k = C - e
	q = f + 30
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 10
	E = base.I32_div_u_s(k, D)
	ab = k - E*D | 48
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	r = q - 1
	if 9 < uint32(k) {
		k = E
		q = r
		goto p
	}
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ac)
	t = r
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = J + I
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(af) {
		x = u
		L = v
		N = J
		goto k
	}
	w = v
	goto j
l:
	base.MemoryCopy(m, P, t, n)
	goto m
n:
	base.MemoryCopy(m, R, c+16, e)
	goto o
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, A, c, p, B, q, j, r, C, D, s, e, E, t, f, k int32
	var F, G, H, u, I, v, J, K, L, l, n, N, O, w, x, g int32
	var P, Q, R, S, d, T, o, U, V, W, y, X, z, Y, Z, aa int32
	var ab, ac, ad, h int32
	_ = V
	i = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, _consts[19]))
	if q == 0 {
		h = i
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn4554(m, q, l0, j)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	D = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn24541(m, l0, 46, D+1)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	e = Fn5035(m, j, 1, 3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = j + 1
	if t != 0 {
		goto i
	}
j:
	f = e + (s - l0)
	k = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = k
e:
	n = c + 16
	m.StepsLeft = a - 1
	N = Fn737(m, n, l)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		h = i
		goto b
	}
	w = 0
	x = 2
	m.StepsLeft = a - 1
	g = Fn1404(m, 9705216, w, w, x, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn763(m, n, 8700674, 10, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn761(m, c+16, 8494909, 6)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	m.StepsLeft = a - 1
	d = Fn5008(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+24)) = uint8(o)
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = 7310575183467867759
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	U = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	V = Fn3260(m, U, d, c, o, o)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if y&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)))
	z = X - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = z
	if z != 0 {
		goto c
	}
	if y&128 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch Z {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	m.StepsLeft = a - 1
	Fn4700(m, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 776
	ad = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = ad
	h = g
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return h
f:
	p = 0
	m.StepsLeft = a - 1
	Fn24279(m, p, 2, 8616620, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		h = i
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	C = *(*int32)(unsafe.Add(b, uint32(r)))
	l = C
	goto e
h:
	l = 0
	goto e
i:
	base.MemoryCopy(m, e, l0, t)
	goto j
k:
	F = 42
	*(*uint16)(unsafe.Add(b, uint32(f)+1)) = uint16(F)
	G = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	H = Fn24553(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	u = Fn4554(m, G, e, H)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		v = 0
		*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(v)
		m.StepsLeft = a - 1
		J = Fn24553(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		K = Fn24541(m, e, 46, J+1)
		b = m.M
		a = m.StepsLeft
		f = K
		k = v
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(u)))
	f = 0
	k = I
	goto d
l:
	m.StepsLeft = a - 1
	Fn760(m, n, 8494909, 6, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn24566(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
p:
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 0
	m.StepsLeft = a - 1
	Fn1406(m, g)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4700(m, c+16)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = 0
	goto b
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, n, o, y, I, j, J, z, A, K, B, k, C, L, N, f int32
	var D, E, c, p, O, P, Q, q, R, S, F, T, d, e, U, V int32
	var W, X, Y, G, Z, aa, l, ab, g, ac, ad, ae, h, af, ag, H int32
	var ah, ai, r, s, i, aj, ak, al, t, u, v, w, am int32
	x = 0
	if l2 != 0 {
		goto g
	}
	n = 3
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n) <= uint32(o-1) {
		goto i
	}
	j = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		k = B
		goto d
	}
	f = 0
k:
	if l2 != 0 {
		goto l
	}
	if o == 1 {
		goto m
	}
	D = 64
	E = 3
	c = l0 - -64
n:
	if uint32(E) <= uint32(o) {
		goto o
	}
	p = 0
p:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O == 0 {
		goto e
	}
	if c != 0 {
		goto q
	}
	H = p
r:
	m.StepsLeft = b - 1
	ah = Fn2195(m, l2, f+16, 0, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = H
	s = ah
s:
	if r == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aj != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4701(m, i+8)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m, t, w, 0, v, u)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = 2
	goto h
i:
	y = 1
	m.StepsLeft = b - 1
	Fn690(m, y, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		t = y
		u = 0
		v = x
		w = x
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	C = 16
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	N = Fn24553(m, k+C)
	a = m.M
	b = m.StepsLeft
	if L == N {
		f = k
		goto k
	}
	t = 9
	u = j
	v = C
	w = 1
	goto c
j:
	z = 1
	m.StepsLeft = b - 1
	A = Fn708(m, j, z)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if A != 0 {
		k = A
		goto d
	}
	t = 9
	u = j
	v = 16
	w = z
	goto c
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if R == 7 {
		goto u
	}
	m.StepsLeft = b - 1
	G = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa == 10 {
		goto v
	}
	g = c
w:
	m.StepsLeft = b - 1
	Fn4701(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	h = g
b:
	m.StepsLeft = b - 1
	af = Fn2195(m, 2, f+16, h, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = p
	s = af
	goto s
e:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != 0 {
		H = 0
		goto r
	}
	goto e
l:
	D = 48
	E = 2
	c = 0
	goto n
o:
	p = l0 + D + 16
	goto p
u:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 10 {
		goto x
	}
	d = q
	e = c
y:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(U) < 2 {
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4586(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		h = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - 1
	h = e
	goto b
x:
	F = q + 8
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	d = T
	e = F
	goto y
z:
	m.StepsLeft = b - 1
	ad = Fn803(m, l, G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto f
	}
	h = l + 8
	goto b
v:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ab != 0 {
		goto z
	}
	g = l + 8
	goto w
t:
	m.StepsLeft = b - 1
	Fn797(m, i, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2993(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, B, V, p, C, D, E, W, F, q, G, H, X, c, r int32
	var I, Y, J, K, L, Z, s, j, aa, e, f, ab, N, ac, ad, ae int32
	var af, ag, ah, k, O, t, ai, u, P, v, w, aj, Q, ak, R, g int32
	var l, h, i, al, S, am, n, an, T, U, x, y, z, A, ao int32
	d = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(o) {
		goto j
	}
	if o == 0 {
		goto c
	}
	p = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C != 6 {
		goto k
	}
	F = *(*int32)(unsafe.Add(b, uint32(p)))
	if F != 0 {
		q = F
		goto f
	}
	c = 0
	r = d
g:
	I = 0
	if o != 2 {
		s = I
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch Y - 2 {
	case 0:
		s = I
		goto h
	case 1:
		goto l
	default:
	}
	J = 2
	K = l0 - -64
	m.StepsLeft = a - 1
	L = Fn712(m, K, J)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if L == 2 {
		goto m
	}
	s = base.B2i32(L != 0)
h:
	if c == 0 {
		goto c
	}
	if s != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn1392(m, c, r)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn24553(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn5032(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	N = f + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(e+N))) = uint8(ac)
	m.StepsLeft = a - 1
	Fn4984(m, j)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn691(m, A, z, 0, y, x)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	B = 0
	m.StepsLeft = a - 1
	Fn690(m, B, 2)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		x = d
		y = B
		z = d
		A = 1
		goto e
	}
a:
	m.StepsLeft = a
	return
i:
	x = p
	y = 17
	z = U
	A = 9
	goto e
d:
	k = 0
	m.StepsLeft = a - 1
	Fn24378(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	O = Fn24545(m, c, 61)
	b = m.M
	a = m.StepsLeft
	if c == O {
		goto p
	}
	t = O - c
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(c+t))))
	if ai != 0 {
		g = k
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[20]))
	if u == 0 {
		g = k
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(u)))
	if P == 0 {
		g = k
		goto b
	}
	v = P
	w = u + 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn24555(m, c, v, t)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto r
	}
s:
	R = *(*int32)(unsafe.Add(b, uint32(w)))
	if R != 0 {
		v = R
		w = w + 4
		goto q
	}
	g = k
b:
	l = g
t:
	if l != 0 {
		goto u
	}
	n = 0
v:
	if n != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	ae = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = ae
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	ag = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[ag].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	G = *(*int32)(unsafe.Add(b, uint32(q)+12))
	H = q + 16
	m.StepsLeft = a - 1
	X = Fn24553(m, H)
	b = m.M
	a = m.StepsLeft
	if G == X {
		c = H
		r = G
		goto g
	}
	U = 1
	goto i
k:
	D = 1
	if C == D {
		c = d
		r = d
		goto g
	}
	m.StepsLeft = a - 1
	E = Fn708(m, p, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if E != 0 {
		q = E
		goto f
	}
	U = D
	goto i
l:
	if c != 0 {
		goto d
	}
	goto c
m:
	x = K
	y = J
	z = 2
	A = 9
	goto e
n:
	base.MemoryCopy(m, N, j, e)
	goto o
p:
	l = 0
	goto t
x:
	g = Q + 1
	goto b
r:
	Q = v + t
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ak == 61 {
		goto x
	}
	goto s
u:
	m.StepsLeft = a - 1
	h = Fn24553(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn5032(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 94489280513
	S = i + 16
	if h != 0 {
		goto y
	}
z:
	am = 0
	*(*uint8)(unsafe.Add(b, uint32(h+S))) = uint8(am)
	n = i
	goto v
y:
	base.MemoryCopy(m, S, l, h)
	goto z
w:
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	an = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if an&64 != 0 {
		goto A
	}
	T = 262
B:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = T
	m.StepsLeft = a
	return
A:
	T = 6
	goto B
}
func Fn3128(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aq, k, ar, N, as, l, at, O, P, au, Q, x, R, av, aw int32
	var y, ax, ay, S, T, az, U, V, W, z, A, B, C, aA, D, d int32
	var c, aB, n, aC, X, o, E, p, aD, Y, q, F, r, aE, G, s int32
	var H, t, aF, Z, aa, e, f, i, aG, u, I, aH, ab, ac, ad, ae int32
	var J, af, K, g, h, v, ag, aI, ah, ai, j, aj, L, ak, aJ, aK int32
	var aL, al, am, an, ao, ap, aM, aN, aO, aP, aQ, aR int32
	w = 0
	aq = m.G0
	k = aq - 32
	m.G0 = k
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto k
	}
	l = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at != 6 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != 0 {
		x = Q
		goto f
	}
m:
	y = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax == 6 {
		goto n
	}
	S = 2
	m.StepsLeft = b - 1
	T = Fn708(m, y, S)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if T != 0 {
		D = T
		goto g
	}
	U = y
	V = S
	W = 4
o:
	z = U
	A = V
	B = W
	C = 9
h:
	m.StepsLeft = b - 1
	Fn691(m, C, A, 0, B, z)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	m.G0 = k + 32
	m.StepsLeft = b
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	c = Fn5042(m, D+16, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = 0
	if base.B2i32(c&3 == n)|base.B2i32(d == n) == n {
		goto p
	}
	e = c
	f = d
	i = base.B2i32(d != n)
c:
	if i == 0 {
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(98 == aG)|base.B2i32(uint32(f) < 4) == 0 {
		goto q
	}
	af = e
	K = f
r:
	if K == 0 {
		goto j
	}
	g = af
	h = K
b:
	v = g
	ag = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 98 == aI {
		goto t
	}
	ah = 1
	ai = ag - ah
	if ai != 0 {
		v = v + ah
		ag = ai
		goto s
	}
j:
	j = 0
u:
	if j != 0 {
		goto v
	}
	L = d
w:
	if 2 < uint32(L) {
		goto e
	}
	switch L - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
d:
	*(*int32)(unsafe.Add(a, _consts[3])) = 52
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	if am == 0 {
		goto z
	}
	ao = am
A:
	if uint32(al) <= 76 {
		goto B
	}
	ap = 0
C:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[23]))))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	m.StepsLeft = b - 1
	aO = Fn24441(m, aM+56375288, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8527702, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
k:
	N = 2
	m.StepsLeft = b - 1
	Fn690(m, N, N)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		z = w
		A = w
		B = w
		C = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	R = 16
	av = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	aw = Fn24553(m, x+R)
	a = m.M
	b = m.StepsLeft
	if av == aw {
		goto m
	}
	z = l
	A = 1
	B = R
	C = 9
	goto h
l:
	O = 1
	m.StepsLeft = b - 1
	P = Fn708(m, l, O)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if P != 0 {
		x = P
		goto f
	}
	U = l
	V = O
	W = 16
	goto o
n:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	D = ay
	goto g
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aC == 98 {
		goto D
	}
	X = 1
	o = d - X
	E = 0
	p = c + X
	if base.B2i32(p&3 == E)|base.B2i32(o == E) != 0 {
		e = p
		f = o
		i = base.B2i32(o != E)
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aD == 98 {
		g = p
		h = o
		goto b
	}
	Y = 2
	q = d - Y
	F = 0
	r = c + Y
	if base.B2i32(r&3 == F)|base.B2i32(q == F) != 0 {
		e = r
		f = q
		i = base.B2i32(q != F)
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aE == 98 {
		g = r
		h = q
		goto b
	}
	G = 3
	s = d - G
	H = 0
	t = c + G
	if base.B2i32(t&G == H)|base.B2i32(s == H) != 0 {
		e = t
		f = s
		i = base.B2i32(s != H)
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aF == 98 {
		g = t
		h = s
		goto b
	}
	Z = 4
	aa = d - Z
	e = c + Z
	f = aa
	i = base.B2i32(aa != 0)
	goto c
D:
	g = c
	h = d
	goto b
q:
	u = e
	I = f
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = aH ^ 1650614882
	ac = -2139062144
	if (16843008-ab|ab)&ac != ac {
		g = u
		h = I
		goto b
	}
	ad = 4
	ae = u + ad
	J = I - ad
	if 3 < uint32(J) {
		u = ae
		I = J
		goto E
	}
	af = ae
	K = J
	goto r
t:
	j = v
	goto u
v:
	aj = d + c - j
	if aj != 0 {
		goto F
	}
G:
	L = d - 1
	goto w
F:
	base.MemoryCopy(m, j, j+1, aj)
	goto G
H:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto i
e:
	m.StepsLeft = b - 1
	Fn698(m, 2, 9022483, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto H
y:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aJ == 25202 {
		goto d
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aK == 25207 {
		goto d
	}
	goto e
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak == 114 {
		goto d
	}
	if ak != 119 {
		goto e
	}
	goto d
z:
	an = 74433188
	*(*int32)(unsafe.Add(a, _consts[22])) = an
	ao = an
	goto A
B:
	ap = al
	goto C
}
func Fn3548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, g, l, n, P, e, o, p, Q, q, r, s, t, u, R int32
	var S, h, v, T, w, x, U, V, y, W, X, i, Y, Z, aa, c int32
	var z, ab, ac, A, ad, ae, af, B, ag, ah, C, d, D, E, F, ai int32
	var j, G, aj, f, ak, H, I, J, al, k, am, K, an, L, ao, ap int32
	var aq int32
	var ar int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 12 {
		goto h
	}
	e = g
	o = l
i:
	switch o&255 - 8 {
	case 0:
		q = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3323(m, w, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 57623504
m:
	m.StepsLeft = b - 1
	Fn3541(m, e, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto b
	}
	d = 57623504
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&65280 == 0 {
		f = d
		goto e
	}
	if D&255 == 10 {
		goto o
	}
	j = d
p:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
	f = j
e:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+H))) = ar
	I = ak
	J = H
q:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = I
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if am == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4699(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 56
g:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	A = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, N, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	C = 0
	if base.B2i32(ah == C)|base.B2i32(A == C) != 0 {
		goto b
	}
	d = A
	goto n
r:
	m.StepsLeft = b - 1
	i = Fn4722(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		c = i
		z = i
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = 0
	J = aa
	goto q
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u == 0 {
		goto s
	}
	h = t
	v = u
t:
	if v&255 != 6 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	z = T
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if Q != 8 {
		goto k
	}
	q = p + 8
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	e = n
	o = P
	goto i
s:
	m.StepsLeft = b - 1
	Fn3323(m, s, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
		h = 57623504
		v = S
		goto t
	}
a:
	m.StepsLeft = b
	return 0
l:
	y = x
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if ai == 0 {
		f = F
		goto e
	}
	j = F
	goto p
}
func Fn3818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, d, ah, H, ai, n, aj, I, J, ak, K, al, L, e, h, am int32
	var an, f, u, v, ao, o, N, l, ap, w, x, O, P, i, p, aq int32
	var ar, Q, j, as, at, au, av, aw, c, R, ax, ay, y, z, az, S int32
	var A, T, q, r, aA, U, aB, aC, V, B, W, C, D, aD, k, aE int32
	var aF, aG, X, aH, Y, aI, Z, aa, s, aJ, aK, E, aL, F, aM, g int32
	var ab, ac, ad, aN, G, ae, aO, t, aP, af, aQ, aR int32
	var aS int64
	_ = ax
	ag = m.G0
	d = ag - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch aj - 7 {
	case 0:
		L = n
		goto g
	default:
		K = n
	case 3:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3813(m, K, H, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
p:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aR + 28
g:
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	h = H
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch am - 4 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn3318(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	switch at - 4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
h:
	g = 57623504
d:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ab&65280 == 0 {
		t = g
		goto i
	}
	if ab&255 == 10 {
		goto w
	}
	G = g
x:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO + 1
	t = G
i:
	aS = *(*int64)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + aP
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(af))) = aS
	goto p
n:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = I + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if ak == 7 {
		L = J
		goto g
	}
	K = J
	goto o
c:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aE&4 != 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = Y + (aI|k)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		goto A
	}
	s = aa + Y
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if k == aJ {
		goto B
	}
C:
	Z = s + 12
	goto z
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		goto D
	}
	y = R
E:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z+(az|y)<<2)))
	if S == -1 {
		goto j
	}
	A = S + z
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T == c {
		C = A
		goto k
	}
	q = A
	r = T
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aA != y) != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aB {
		goto l
	}
	m.StepsLeft = b - 1
	aC = Fn24540(m, r+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		C = q
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if V == -1 {
		goto j
	}
	B = V + z
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W != c {
		q = B
		r = W
		goto F
	}
	C = B
k:
	D = C
G:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3309(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	goto h
t:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	h = as + 8
	goto q
s:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto H
	}
I:
	o = f + 16
	N = d + 12
	l = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(ap == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto a
	}
	O = v - w
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= x) != 0 {
		j = l
		goto a
	}
	i = x - 48
	p = w + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	if v == p {
		goto K
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	Q = (ar - 48) & 255
	if 9 < uint32(Q) {
		j = l
		goto a
	}
	i = i*10 + Q
	p = p + 1
	goto J
r:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	goto e
H:
	if u != 45 {
		c = f
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ao-58)&255) < 246 {
		c = f
		goto b
	}
	goto I
L:
	if j != 0 {
		goto e
	}
	c = f
	goto b
a:
	goto L
K:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aq == 45 {
		goto M
	}
	if i < 0 {
		j = l
		goto a
	}
N:
	j = 1
	goto a
M:
	if i-1 < 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - i
	goto N
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	goto e
v:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	c = av
	goto b
D:
	m.StepsLeft = b - 1
	ax = Fn4538(m, c)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = ay
	goto E
j:
	D = 0
	goto G
f:
	m.StepsLeft = b - 1
	Fn3307(m, F)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	goto h
y:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aF) <= uint32(k) {
		F = k
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = aG + k<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aH == 0 {
		F = k
		goto f
	}
	g = X
	goto d
O:
	if E != 0 {
		g = E
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aL
	goto f
m:
	goto O
A:
	E = 0
	goto m
B:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aK == 0 {
		E = s
		goto m
	}
	goto C
w:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = ac + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aN == 0 {
		t = ad
		goto i
	}
	G = ad
	goto x
}
func Fn3972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, t, u, O, P, Q, v, w, R, S, x, T, U, V, W int32
	var n, d, i, X, y, z, o, p, A, B, Y, Z, C, j, D, k int32
	var E, aa, c, F, ab, ac, e, ad, ae, q, af, ag, ah, r, ai, G int32
	var H, aj, I, ak, l, h, al, J, am, an, ao, s, ap, K, aq, ar int32
	var as, at, L, au, av, f int32
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(P+Q&-2)))
	if v == 0 {
		goto j
	}
	n = t
	d = v
k:
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if d != i {
		goto l
	}
	c = n
m:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = F
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ad == 0 {
		s = e
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ae != 10 {
		l = e
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if af == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3327(m, e, g, 2, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = at + 28
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
g:
	m.StepsLeft = b - 1
	au = Fn3346(m, l0, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	f = au
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if O != 1 {
		f = u
		goto c
	}
	L = u
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn3272(m, R, S, 384)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(U+V&-2))) = x
		W = *(*int32)(unsafe.Add(a, _consts[0]))
		n = W
		d = x
		goto k
	}
b:
	m.StepsLeft = b
	return 0
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ap - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4683(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	J = al - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if an&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4683(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
o:
	I = q + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if ak == 0 {
		s = I
		goto e
	}
	l = I
	goto f
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ah&1 != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aj == 1 {
		L = H
		goto g
	}
	f = H
	goto c
l:
	if d == 0 {
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X&1 != 0 {
		goto s
	}
	C = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == d)
	if j == d {
		k = D
		goto d
	}
	if j != 0 {
		C = j
		goto t
	}
	k = D
d:
	E = k
u:
	if E == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aa
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y == 0 {
		goto v
	}
	z = y + 1
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z - 1
	A = 0
	B = base.B2i32(p != A)
	if p == A {
		k = B
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+288))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	if Z != d {
		z = p
		o = o + 4
		goto w
	}
	k = B
	goto d
v:
	E = 0
	goto u
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if ai == 149 {
		f = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = r
	G = 57624192
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	f = G
	goto c
q:
	m.StepsLeft = b - 1
	Fn4699(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
p:
	m.StepsLeft = b - 1
	Fn4422(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, K, L, N, O, P, k, l, s, Q, t, n, u, h, i int32
	var R, v, S, T, w, o, x, p, f, U, V, W, j, X, y, Y int32
	var Z, z, c, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, A, B int32
	var q, al, am, an, d, g, ao, ap, C, aq, D, E, ar, F, as, G int32
	var H, at, au int32
	var r, av, I float64
	_ = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if K&10 != 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if L&16 == 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = P
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l+(s|Q)<<2)))
	if t == -1 {
		goto d
	}
	n = t + l
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if u == e {
		p = n
		goto e
	}
	h = n
	i = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(R != s) != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != S {
		goto f
	}
	m.StepsLeft = b - 1
	T = Fn24540(m, i+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		p = h
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w == -1 {
		goto d
	}
	o = w + l
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x != e {
		h = o
		i = x
		goto m
	}
	p = o
e:
	f = p
n:
	if f == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 12 {
		goto p
	}
	j = f
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X&1 == 0 {
		goto r
	}
	c = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aa - 3 {
	case 0:
		goto b
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	}
A:
	d = 0
a:
	g = d ^ 1
g:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if ao != 0 {
		goto B
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C != 18 {
		goto C
	}
	if g&1 != 0 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ar != 1 {
		G = E
		goto h
	}
	H = E
E:
	m.StepsLeft = b - 1
	at = Fn3346(m, l0, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	m.StepsLeft = b
	return at
i:
	k = 57623672
	goto l
j:
	m.StepsLeft = b - 1
	N = Fn3274(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto k
	}
c:
	m.StepsLeft = b
	return 0
d:
	f = 0
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = U
	goto g
p:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	j = W
	goto q
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 10 {
		goto F
	}
	z = y
G:
	g = base.B2i32(1 < uint32(z&255))
	goto g
F:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	z = Z
	goto G
t:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(an != 0)
	goto a
b:
	d = 1
	goto a
u:
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(r, r) != 0 {
		goto H
	}
	I = r
I:
	if base.F64_ne(I, float64(0)) != 0 {
		goto b
	}
	goto A
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 1 < uint32(B) {
		goto b
	}
	q = 0
	if B == q {
		d = q
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if al == 48 {
		d = q
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	d = base.B2i32(ak != 0)
	goto a
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if ag == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn4740(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	d = ah
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = base.B2i32(ad != 0)
	goto a
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ab + 8
	goto s
H:
	m.StepsLeft = b - 1
	Fn4716(m, 18)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	I = av
	goto I
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap
h:
	m.StepsLeft = b
	return G
J:
	if g&1 == 0 {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if as == 1 {
		H = F
		goto E
	}
	G = F
	goto h
C:
	if C == 34 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto L
	}
	D = 2
M:
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = D
	m.StepsLeft = b
	return l1 + 28
L:
	D = 3
	goto M
D:
	m.StepsLeft = b
	return l1 + 56
K:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, q, r, H, I, s, h, J, K, L, t, d, u, v, N int32
	var i, w, x, j, O, P, f, k, y, l, Q, R, z, S, T, n int32
	var g, U, A, V, B, C, D, o, W, p, X, Y, e, E, Z, aa int32
	var ab, ac, ad, ae, af, ag, F int32
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if H != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3323(m, q, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 57623504
e:
	h = 0
	m.StepsLeft = b - 1
	J = Fn790(m, s, h, h, h, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	m.StepsLeft = b - 1
	Fn4525(m, 8526858, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4984(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ag
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return F
d:
	s = r
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if L != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&4194304 != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = 35652360
	k = P
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 2 {
		n = y
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto k
	}
	z = l
l:
	if z != 0 {
		n = 2
		goto c
	}
	m.StepsLeft = b - 1
	Fn3335(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = T
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+44))
	A = g + U + 3
	if n != 1 {
		goto m
	}
	D = A
n:
	o = D << 4
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(W-p) < uint32(o) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = p + o
	e = p
	E = f
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	F = l1 + 28
	goto h
i:
	v = d - 48
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto q
	}
	w = 37748736
r:
	if i != 0 {
		goto s
	}
	x = t
t:
	f = u&8388608 | w
	k = x
	goto b
q:
	w = 37749512
	goto r
s:
	x = i
	goto t
j:
	f = 33554432
	k = t
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	z = R
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)+60))
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(B) < uint32(g) {
		goto u
	}
	C = g
v:
	D = V + A - C
	goto n
u:
	C = B
	goto v
o:
	m.StepsLeft = b - 1
	X = Fn3278(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	E = f | 262144
	goto p
}
func Fn4390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, O, g, P, s, t, Q, u, R, S, k, T, v, U, w int32
	var l, V, c, d, W, X, Y, x, Z, aa, ab, n, ac, y, ad, z int32
	var A, ae, B, C, h, af, ag, o, e, D, E, F, ah, p, G, ai int32
	var i, aj, H, ak, al, q, am, I, an, J, ao, ap, aq, r, ar, K int32
	var as, L, j, at, au, av int32
	var aw int64
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch P - 7 {
	case 0:
		l = g
		goto e
	default:
		u = g
	case 3:
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3813(m, u, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if T == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	w = U - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto a
	}
	j = k
c:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4699(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return av + 28
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3809(m, l, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ac == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z == 0 {
		j = n
		goto c
	}
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if Q == 7 {
		l = t
		goto e
	}
	u = t
	goto j
b:
	m.StepsLeft = b
	return 0
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3307(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ar == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	L = as - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto a
	}
	j = r
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D&65280 == 0 {
		i = e
		goto g
	}
	if D&255 == 10 {
		goto l
	}
	p = e
m:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
	i = p
g:
	aw = *(*int64)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(H))) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J == 0 {
		j = q
		goto c
	}
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = A + (ae|c)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto p
	}
	h = C + A
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == af {
		goto q
	}
r:
	B = h + 12
	goto o
k:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(X) <= uint32(c) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = Y + c<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Z != 0 {
		e = x
		goto f
	}
	goto d
s:
	if o == 0 {
		goto d
	}
	e = o
	goto f
h:
	goto s
p:
	o = 0
	goto h
q:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ag == 0 {
		o = h
		goto h
	}
	goto r
l:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = E + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if ah == 0 {
		i = F
		goto g
	}
	p = F
	goto m
}
func Fn4921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, e, j, k, l, n, o, p int32
	_ = o
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn4557(m, l0, f, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(h)
	m.StepsLeft = a - 1
	Fn4924(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = l1 + 12
	e = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(e) < uint32(j) {
		goto c
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	m.StepsLeft = a - 1
	o = Fn4612(m, l0, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = d + 4
	e = e + 1
	goto b
}
func Fn4924(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, d, c, e, g, D, E, f, F, G, H, h, i, I, w, j int32
	var k, l, x, y, z, n, A, o, J, K, L, p, q, N, O, P int32
	var r, s, t, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, B, u, v, ae, af int32
	_, _ = J, T
	C = m.G0
	d = C - 48
	m.G0 = d
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if e == 256 {
		goto g
	}
	if e&128 != 0 {
		goto h
	}
	if e != 3 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+16))
	c = ad
	goto c
a:
	m.G0 = d + 48
	m.StepsLeft = a
	return
j:
	if e&64 != 0 {
		goto a
	}
	B = 8
	u = int32(uint32(e) >> (uint(B) % 32))
	v = c + B
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	Fn4924(m, l0, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	u = u - 1
	v = v + 4
	goto k
g:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	D = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if D != 64 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if E != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	F = Fn4823(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[2]))
	h = *(*int32)(unsafe.Add(b, uint32(H)+88))
	if f == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	I = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i == I {
		goto l
	}
m:
	m.StepsLeft = a - 1
	J = Fn4602(m, l0, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
d:
	L = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(L)
	c = g
	goto c
b:
	m.StepsLeft = a
	return
l:
	w = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = f + w
	l = h + w
	x = i
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if y == z {
		goto o
	}
	o = y - z
e:
	if o == 0 {
		goto a
	}
	goto m
o:
	n = 1
	A = x - n
	if A != 0 {
		k = k + n
		l = l + n
		x = A
		goto n
	}
	o = j
	goto e
h:
	p = 0
	q = c + 12
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(N) <= uint32(p) {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	Fn4924(m, l0, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	p = p + 1
	q = q + 4
	goto p
i:
	switch e - 69 {
	case 0:
		goto q
	default:
		goto j
	case 3:
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+24))
	W = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn4921(m, d, V, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+44)))
	if Y == 1 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if aa != 0 {
		goto t
	}
f:
	m.StepsLeft = a - 1
	Fn4616(m, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
q:
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if r == 0 {
		goto a
	}
	s = 0
	t = r + 12
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(Q) <= uint32(s) {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(t)))
	S = *(*int32)(unsafe.Add(b, uint32(R)+8))
	m.StepsLeft = a - 1
	T = Fn4602(m, l0, S)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	s = s + 1
	t = t + 4
	goto u
r:
	Z = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(Z)
	goto s
t:
	m.StepsLeft = a - 1
	Fn4624(m, l0, d, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, l, c, w, i, d, n, j, x, o, S, p, T, e, f, g int32
	var U, V, q, y, k, W, r, z, A, B, C, X, D, s, E, F int32
	var G, Y, H, I, J, Z, K, aa, ab, ac, ad, t, u, L, ae, N int32
	var O, af, ag, P, ah, ai, Q, h, R, aj int32
	_ = V
	v = 0
	l = -1
	if l1 == v {
		h = l
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c == 0 {
		h = l
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if w == 0 {
		h = l
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l2 == 0 {
		goto f
	}
	if d <= 0 {
		goto c
	}
	n = d + 1
	j = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = j << 2
	o = *(*int32)(unsafe.Add(a, uint32(c+n*i<<2+x+4)))
	if o <= 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if S < o {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(x+w)))
	if l2 != p {
		goto h
	}
i:
	H = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		t = c
		u = n
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if J == 0 {
		t = c
		u = n
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 2
	aa = *(*int32)(unsafe.Add(a, uint32(J+d*i<<(uint(K)%32)+j<<(uint(K)%32))))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32, int32))(m, Z, l2, aa, l3)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	t = ad
	u = ac + 1
e:
	L = 2
	ae = *(*int32)(unsafe.Add(a, uint32(t+H*u<<(uint(L)%32))))
	switch ae - L {
	case 0:
		h = 1
		goto b
	default:
	case 2:
		goto c
	}
	m.StepsLeft = b
	return 0
f:
	R = 2
	aj = *(*int32)(unsafe.Add(a, uint32(c+(d+1)*i<<(uint(R)%32))))
	m.StepsLeft = b
	return base.B2i32(aj == R)
b:
	m.StepsLeft = b
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	P = Fn5076(m, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = P
	if P != 0 {
		goto l
	}
	Q = -5
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	h = Q
	goto b
a:
	N = j + 1
	if N != d {
		j = N
		goto g
	}
	goto c
h:
	if p == 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	e = p
	f = l2
	g = T
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U != g {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	D = e
	s = X
	E = f + 1
o:
	F = D + 1
	if s != 0 {
		e = F
		f = E
		g = s
		goto m
	}
	G = F
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Y != 0 {
		goto a
	}
	goto i
n:
	V = base.B2i32(g == 42)
	if g == 42 {
		goto q
	}
	q = f
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y == 0 {
		goto a
	}
	if g == 42 {
		goto s
	}
	k = e
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if W != 42 {
		goto a
	}
	r = q
	z = y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 124
	if z == A {
		D = k
		s = A
		E = r
		goto o
	}
	B = r + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C != 0 {
		r = B
		z = C
		goto u
	}
	G = k + 1
	goto p
q:
	q = e
	goto r
s:
	k = f
	goto t
d:
	m.StepsLeft = b
	return 0
j:
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	goto k
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai
}
func Fn5193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, l, F, s, t, u, X, Y, G, Z, H, v, I, J, g int32
	var w, n, K, h, o, c, L, i, e, j, N, O, x, k, y, p int32
	var P, Q, z, R, S, A, q, f, T, U, V, aa, W, B, C, D int32
	var E, ab int32
	d = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(r == 67)|base.B2i32(r == 99) == 0 {
		goto g
	}
	l = d + 1
	F = 8455025
	if base.B2i32(l == F)|0 != 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	s = l
	t = F
	u = 5
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[31]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(G)+uint32(_consts[31]))))
	H = Y - Z
	if H != 0 {
		I = H
		goto j
	}
	if u == 0 {
		goto b
	}
	v = 1
	if G != 0 {
		s = s + v
		t = t + v
		u = u - v
		goto i
	}
b:
	I = 0
j:
	J = I
k:
	if J != 0 {
		d = l
		goto a
	}
	g = d + 7
	w = d + (9 - l0)
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(n != 32)&(base.B2i32(n == 11)|base.B2i32(uint32((n-14)&255) < 251)) == 0 {
		goto m
	}
	if n != 61 {
		d = g
		goto a
	}
	h = g + 1
	o = w
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(c != 32)&(base.B2i32(c == 11)|base.B2i32(uint32((c-14)&255) < 251)) == 0 {
		goto o
	}
	switch c - 34 {
	case 0, 5:
		goto p
	case 1, 2, 3, 4:
		goto q
	default:
	}
	if c == 0 {
		W = c
		goto c
	}
q:
	S = o - 1
	A = h
	q = S
	f = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 0
	if base.B2i32(base.B2i32(f == T)|base.B2i32(f == 32)|base.B2i32(f == 59) == T)&(base.B2i32(f == 11)|base.B2i32(uint32((f-14)&255) <= 250)) != 0 {
		goto s
	}
	B = A
	C = q
	D = S
	E = q
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a - 1
	ab = Fn24553(m, B)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ab + C
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return W
e:
	W = 0
	goto c
g:
	if r == 0 {
		goto e
	}
	d = d + 1
	goto a
h:
	J = -1
	goto k
m:
	K = 1
	g = g + K
	w = w + K
	goto l
o:
	L = 1
	h = h + L
	o = o + L
	goto n
p:
	i = h + 1
	e = o
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(j != 32)&(base.B2i32(j == 11)|base.B2i32(uint32((j-14)&255) < 251)) == 0 {
		goto u
	}
	if c == j {
		goto v
	}
	O = i
	x = e
	k = j
	y = e
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 32 {
		p = y
		goto f
	}
	if k == 0 {
		goto e
	}
	if base.B2i32(k != 11)&base.B2i32(250 < uint32((k-14)&255)) != 0 {
		p = y
		goto f
	}
	p = x + 1
f:
	P = 1
	Q = x + P
	z = O + P
	R = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if R != c {
		O = z
		x = Q
		k = R
		y = p
		goto w
	}
	B = z
	C = Q
	D = e
	E = p
	goto d
u:
	N = 1
	i = i + N
	e = e + N
	goto t
v:
	B = i
	C = e
	D = e
	E = e
	goto d
s:
	U = 1
	V = A + U
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	A = V
	q = q + U
	f = aa
	goto r
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, k, l, n, D, E, F, o, e, G, p, f, H, q, g int32
	var I, r, d, J, K, L, s, h, t, u, N, O, v, P, w, Q int32
	var R, i, S, x, j, T, y, z, A, B, U, V, W, X, Y, Z int32
	C = m.G0
	c = C - 80
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	m.StepsLeft = a - 1
	n = Fn5225(m, k, base.B2i32(l == 2), l1, l2, l3, l4, l5, c+76)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	switch n {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	switch n - 107 {
	case 0:
		goto f
	default:
	case 10:
		goto g
	}
d:
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	r = 1
	d = 0
	m.StepsLeft = a - 1
	Fn6065(m, l0, r, r, 3, d, d, d, d, 9037935, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return
c:
	if l4 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+76))
	L = *(*int32)(unsafe.Add(b, uint32(K)+64))
	if L != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = s<<2 - 4
	t = s + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = t - 1
	if 0 < u {
		goto i
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	w = P
j:
	m.StepsLeft = a - 1
	Q = Fn5219(m, l4, w, c+72)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if i == 0 {
		goto k
	}
	if i == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	y = Fn24553(m, i)
	b = m.M
	a = m.StepsLeft
	z = 0
	if z < y {
		goto m
	}
	A = z
n:
	B = A
o:
	if 2001 <= B {
		goto p
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+76))
	Z = *(*int32)(unsafe.Add(b, uint32(c)+72))
	*(*int32)(unsafe.Add(b, uint32(Y)+64)) = Z
	goto a
g:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l1
	q = 1
	g = 0
	m.StepsLeft = a - 1
	Fn6065(m, l0, q, 117, q, l1, g, g, g, 9005851, c - -64)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
f:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if F == 0 {
		goto a
	}
	if l == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l1
	p = 1
	f = 0
	m.StepsLeft = a - 1
	Fn6065(m, l0, p, 107, p, l1, f, f, f, 9040884, c+48)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = a - 1
	Fn6063(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
q:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
	o = 1
	e = 0
	m.StepsLeft = a - 1
	Fn6065(m, l0, o, 107, o, l1, e, e, e, 9040833, c+32)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	O = *(*int32)(unsafe.Add(b, uint32(N+h)))
	v = *(*int32)(unsafe.Add(b, uint32(O)+4))
	if v == 0 {
		h = h - 4
		t = u
		goto h
	}
	w = v
	goto j
k:
	if Q < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l4
	x = 1
	j = 0
	m.StepsLeft = a - 1
	Fn6065(m, l0, x, 91, x, l4, j, j, j, 9048093, c+16)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
r:
	m.StepsLeft = a - 1
	Fn6063(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
l:
	B = 0
	goto o
m:
	A = y
	goto n
p:
	m.StepsLeft = a - 1
	Fn6068(m, l0, 114, 8646444)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+72))
	W = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var k, p, v, w, O, q, a, c, e, P, x, Q, y, z, l, A int32
	var B, r, s, C, D, i, j, E, F, R, S, G, H, I, J, n int32
	var t, o, u, f, g, h, K, L, N int32
	_ = Q
	k = 0
	if base.B2i32(l4 == k)|(base.B2i32(l1 == k)|base.B2i32(l2 == k)) == k {
		goto c
	}
	N = -1
d:
	m.StepsLeft = d
	return N
c:
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l4)))
	if v <= 0 {
		o = l1
		u = l3
		goto b
	}
	w = v + l3
	O = *(*int32)(unsafe.Add(b, uint32(l2)))
	q = l1 + O&-2
	a = l1
	c = l3
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 0 <= e {
		goto g
	}
	x = e & 255
	if uint32(e) <= 4294967263 {
		goto h
	}
	Q = base.B2i32(uint32(e) < 4294967280)
	if uint32(e) < 4294967280 {
		goto i
	}
	y = 65536
j:
	if uint32(e) < 4294967280 {
		goto k
	}
	z = 4
l:
	l = z
	A = y
	B = x & 15
m:
	if w-c < l {
		o = a
		u = c
		goto b
	}
	r = B
	s = 1
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	C = -2
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c+s))))
	if D&192 != 128 {
		f = a
		g = c
		h = C
		goto a
	}
	i = r << 6
	j = i | D&63
	E = s + 1
	if l != E {
		r = j
		s = E
		goto n
	}
	if base.B2i32(uint32(j) < uint32(A))|base.B2i32(1114111 < uint32(i))|base.B2i32(r&67108832 == 864) != 0 {
		f = a
		g = c
		h = C
		goto a
	}
	if uint32(i) <= 65535 {
		goto o
	}
	if q-a < 4 {
		goto p
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(j)
	F = j - 65536
	R = int32(uint32(F) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(R)
	S = int32(uint32(F)>>18) | 216
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(S)
	G = 3
	H = G
	I = int32(uint32(i)>>8)&G | -36
	J = 4
q:
	*(*uint8)(unsafe.Add(b, uint32(a+H))) = uint8(I)
	n = c + l
	t = a + J
r:
	if uint32(n) < uint32(w) {
		a = t
		c = n
		goto f
	}
	o = t
	u = n
b:
	f = o
	g = u
	h = o - l1
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f - l1
	K = h
	L = g - l3
s:
	*(*int32)(unsafe.Add(b, uint32(l4))) = L
	N = K
	goto d
e:
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = p
	K = p
	L = p
	goto s
g:
	if !(uint32(q) <= uint32(a)) {
		P = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(P)
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(e)
		n = c + 1
		t = a + 2
		goto r
	}
	f = a
	g = c
	h = -3
	goto a
h:
	if !(uint32(e) < 4294967234) {
		l = 2
		A = 128
		B = x & 31
		goto m
	}
	f = a
	g = c
	h = -2
	goto a
i:
	y = 2048
	goto j
k:
	z = 3
	goto l
o:
	if !(uint32(q) <= uint32(a)) {
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(j)
		H = 1
		I = int32(uint32(i) >> 8)
		J = 2
		goto q
	}
	f = a
	g = c
	h = -3
	goto a
p:
	f = a
	g = c
	h = -3
	goto a
}
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, J, aF, i, e, r, aG, f, K, L, N, O, P, Q, R, s int32
	var S, t, T, U, u, V, W, X, Y, v, w, x, y, Z, aa, z int32
	var ab, ac, ad, d, A, ae, aH, af, aI, aJ, aK, aL, aM, ag, B, C int32
	var ah, aN, g, ai, aO, c, aP, aj, aQ, ak, j, al, am, n, an, o int32
	var aR, ao, ap, D, aq, aS, ar, as, aT, aU, aV, aW, aX, at, aY, E int32
	var au, aZ, a0, k, av, p, aw, q, a1, ax, ay, F, az, a2, aA, a3 int32
	var a4, G, aB, a5, a6, a7, a8, h, aC, H, a9, ba, I, aD, bb, bc int32
	var aE int64
	_ = aU
	l = 0
	if l2 != 0 {
		goto m
	}
n:
	J = 0
	if base.B2i32(l1 == J)|base.B2i32(l0 == J) != 0 {
		h = l
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aF == 0 {
		h = l
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		h = l
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if e == 0 {
		goto o
	}
	f = 0
	if base.B2i32(e == f)|base.B2i32(l1 == f) != 0 {
		g = f
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K == 0 {
		g = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = base.I32_rotl(L, int32(15))
	O = L ^ 15104
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 0 {
		goto p
	}
	u = O
	V = N
q:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = u * 81
	Y = 7
	v = 5
	w = base.I32_rotl(X+base.I32_rotl(V+u*9, Y)*v, Y) * v
	x = w ^ X + base.I32_rotl(w, int32(14))
	y = x ^ w + base.I32_rotl(x, int32(26))
	Z = y ^ x + base.I32_rotl(y, v)
	aa = Z ^ y + base.I32_rotl(Z, int32(24))
	z = K - 1
	ab = aa & z
	ac = W + ab*20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		g = f
		goto c
	}
	d = ac
	A = 0
	ae = ad
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != aa|-2147483648 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aH == 0)|base.B2i32(af != l1) != 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI != 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	aK = Fn24546(m, af, l1)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aM == 0 {
		goto h
	}
e:
	ag = A + (ab + 1)
	if ag&z != 0 {
		goto s
	}
	B = W
t:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		g = f
		goto c
	}
	ah = A + 1
	if uint32(ah) <= uint32((ag-C)&z) {
		d = B
		A = ah
		ae = C
		goto r
	}
	g = f
c:
	if g != 0 {
		h = l
		goto b
	}
	ai = e
u:
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	c = m.T0[aO].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if c == 0 {
		h = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	m.StepsLeft = b - 1
	aj = Fn5076(m, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	if aj == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ar == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if as == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	m.StepsLeft = b - 1
	aU = Fn5170(m, as, aT, 2899)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	aW = Fn5159(m, ai, l1, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	a8 = Fn5500(m, a7, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	h = 1
b:
	m.StepsLeft = b
	return h
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto n
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != 0 {
		goto z
	}
A:
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	a9 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC == 0 {
		goto d
	}
	H = aC
	goto f
o:
	m.StepsLeft = b - 1
	r = Fn5150(m, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = r
	if r != 0 {
		ai = r
		goto u
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
p:
	Q = P
	R = O
	s = l1 + 1
	S = N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = (R + Q&255) * 9
	T = base.I32_rotl(t+S, int32(7)) * 5
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if U != 0 {
		Q = U
		R = t
		s = s + 1
		S = T
		goto C
	}
	u = t
	V = T
	goto q
D:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aN
	goto c
h:
	goto D
s:
	B = d + 20
	goto t
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ak == 0 {
		goto B
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+80))
	if al == 0 {
		H = j
		goto f
	}
	am = -1
	if j == 0 {
		D = am
		goto j
	}
	n = al
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		D = am
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if an != 0 {
		goto F
	}
G:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ap != 0 {
		n = ap
		goto E
	}
	D = 0
j:
	aq = D
H:
	if aq != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aS
	goto f
F:
	o = an
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(o+20) {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(uint32(aR) < uint32(j)) {
		aq = 1
		goto H
	}
J:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if ao != 0 {
		o = ao
		goto I
	}
	goto G
w:
	if c != 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return -1
K:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if at != 0 {
		goto M
	}
	E = 0
N:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au != 0 {
		goto O
	}
P:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto k
	}
	if E != 0 {
		goto Q
	}
	aA = k
R:
	a3 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != 0 {
		goto S
	}
T:
	a5 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto L
M:
	aY = *(*int32)(unsafe.Add(a, uint32(at)+80))
	E = aY
	goto N
O:
	aZ = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto P
Q:
	av = -1
	if k == 0 {
		F = av
		goto l
	}
	p = E
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		F = av
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aw != 0 {
		goto V
	}
W:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ay != 0 {
		p = ay
		goto U
	}
	F = 0
l:
	az = F
X:
	if az != 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = a2
	goto R
V:
	q = aw
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(q+20) {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(uint32(a1) < uint32(k)) {
		az = 1
		goto X
	}
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if ax != 0 {
		q = ax
		goto Y
	}
	goto W
S:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = aB
	goto T
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto y
z:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = aD
	goto A
}
func Fn5691(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, j, k, y, q, O, r, z, s, t, P, A, Q, B int32
	var g, u, R, S, c, T, l, U, v, C, e, n, h, D, V, E int32
	var i, F, W, G, w, X, Y, Z, d, aa, o, ab, ac, ad, H, ae int32
	var af, p, x, I, ag int32
	var f, J int64
	K = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if K == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6060(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[34]))
	if N != 0 {
		goto d
	}
	j = 8849453
	k = 0
	m.StepsLeft = b - 1
	Fn24378(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn24545(m, j, 61)
	a = m.M
	b = m.StepsLeft
	if j == y {
		goto h
	}
	q = y - j
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	if O != 0 {
		g = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	if r == 0 {
		g = k
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if z == 0 {
		g = k
		goto b
	}
	s = z
	t = r + 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	P = Fn24555(m, j, s, q)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		s = B
		t = t + 4
		goto i
	}
	g = k
b:
	u = g
l:
	R = *(*int32)(unsafe.Add(a, _consts[36]))
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 10
	if u != 0 {
		goto n
	}
	v = 8644543
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if C != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[34])) = c
d:
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(ag)
	goto g
a:
	m.StepsLeft = b
	return
h:
	u = 0
	goto l
r:
	g = A + 1
	goto b
j:
	A = s + q
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Q == 61 {
		goto r
	}
	goto k
m:
	l = 0
	m.StepsLeft = b - 1
	Fn5534(m, l, l, l, 20, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
n:
	v = u
	goto o
p:
	e = v
	n = C
	h = c + 60
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch n {
	case 0:
		p = e
		x = h
		goto c
	default:
	case 9, 10, 13, 32:
		goto s
	}
	E = n
	i = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch E {
	case 0, 9, 10, 13, 32:
		goto u
	default:
	}
	F = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+i+F))))
	E = W
	i = i + F
	goto t
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I != 0 {
		e = p
		n = I
		h = x
		goto e
	}
	goto q
s:
	D = e + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	e = D
	n = V
	goto e
u:
	G = e + i
	m.StepsLeft = b - 1
	w = Fn5075(m, e, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	d = m.T0[Z].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	m.StepsLeft = b - 1
	ac = Fn5076(m, w)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	H = d
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = G
	x = H
	goto c
v:
	p = G
	x = h
	goto c
w:
	o = 0
	m.StepsLeft = b - 1
	Fn5534(m, o, o, o, 20, o)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = h
	goto x
}
func Fn5708(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, R, S, T, U, V, W, X, Y, Z, aa, v, ab, h, w, x int32
	var c, e, i, y, ac, f, ad, z, A, B, C, n, D, E, j, F int32
	var ae, af, o, k, G, H, I, ag, J, K, ah, d, p, ai, aj, ak int32
	var al, am, L, l, an, ao, g, q, N, O, P, r, s, ap, aq, ar int32
	var as, t, at, Q, au int32
	_, _ = ac, ad
	if l1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	U = Fn5593(m, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5575(m, l0, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5626(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa != 0 {
		goto e
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ab != 47 {
		goto e
	}
	h = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((w-48)&255) <= 9 {
		goto k
	}
	j = 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn5570(m, l0, 11)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if au == 47 {
		h = Q
		goto j
	}
e:
	m.StepsLeft = b
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R != 47 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if S == 49 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5707(m, l0, 1901, 9068484, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	x = 0
	c = x
	e = w
	i = h + 2
	y = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ac = base.B2i32(214748364 < c)
	if 214748364 < c {
		goto p
	}
	f = c * 10
q:
	ad = base.B2i32(-2147483601-e < f)
	if -2147483601-e < f {
		goto r
	}
	z = e - 48
s:
	A = z + f
	B = 1
	if -2147483601-e < f {
		goto t
	}
	C = y
u:
	if 214748364 < c {
		goto v
	}
	n = C
w:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((D-48)&255) < 10 {
		c = A
		e = D
		i = i + 1
		y = n
		goto o
	}
	if n != 0 {
		goto x
	}
	E = A
y:
	j = E
	goto l
p:
	f = c
	goto q
r:
	z = 0
	goto s
t:
	C = B
	goto u
v:
	n = B
	goto w
x:
	E = 0
	goto y
z:
	o = 0
	if l0 == o {
		d = o
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		d = o
		goto f
	}
	G = 1
	H = k - G
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != G {
		goto A
	}
	J = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	K = I + H<<2
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	d = ah
f:
	if j <= 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if ai == 1 {
		goto C
	}
g:
	m.StepsLeft = b - 1
	Fn5573(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn5585(m, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5575(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
m:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if ae == 1 {
		goto z
	}
	goto n
A:
	ag = *(*int32)(unsafe.Add(a, uint32(I+k<<2-8)))
	J = ag
	goto B
C:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if an == 18 {
		t = l
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = ao
	q = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = 0
	if base.B2i32(13 < uint32(N))|base.B2i32(int32(1)<<(uint(N)%32)&8706 == O) == O {
		goto E
	}
	r = q
F:
	s = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r <= j {
		g = s
		q = r
		goto D
	}
	if s != 0 {
		t = s
		goto d
	}
h:
	m.StepsLeft = b - 1
	Fn5573(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn5585(m, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5575(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	m.StepsLeft = b - 1
	Fn5575(m, l0, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
E:
	P = q + 1
	if P == j {
		t = g
		goto d
	}
	r = P
	goto F
}
func Fn5756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, I, J, f, o, K, L, g, h, N, p, O, q, P, i int32
	var Q, r, R, s, S, T, U, j, t, V, W, d, X, u, v, Y int32
	var w, Z, aa, ab, x, y, z, A, B, e, C, ac, ad, ae, c, af int32
	var ag, ah, ai, D, E, k, F, aj, ak, G, H, al int32
	l = 0
	if l0 == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&8 != 0 {
		goto b
	}
	if n&3 != 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if q == 0 {
		goto e
	}
	j = q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t < V {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn5563(m, j, 24, l0+52, 8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = 24
	z = d + x*y - y
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	A = d
	B = x
	e = z
i:
	if e == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac != ad {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == l1 {
		goto b
	}
c:
	c = A + B*24
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	D = 0
	E = l3
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = aj
	H = ak
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al + 1
b:
	m.StepsLeft = b
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if I != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	h = L
q:
	if h|g != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = N
s:
	m.StepsLeft = b - 1
	Fn5760(m, l0, l1, p, g, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn5759(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
p:
	o = 0
	g = o
	h = o
	goto q
r:
	p = h
	goto s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 34359738368
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	i = m.T0[P].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		j = i
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto t
	}
	s = l
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5534(m, r, s, T, 19, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = R
	goto u
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = j
	B = t
	e = W
	goto i
h:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == u {
		goto v
	}
	w = u
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5534(m, v, w, aa, 19, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Y
	goto w
j:
	m.StepsLeft = b - 1
	af = Fn5076(m, l2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	m.StepsLeft = b - 1
	ah = Fn5076(m, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 1
	E = ah
	goto k
l:
	F = 0
	G = F
	H = F
	goto m
}
func Fn5805(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, b, i, j, L, N, k, O, P, Q, E, R, l, S, T, n int32
	var U, V, W, X, Y, o, Z, aa, p, ab, ac, q, ad, ae, r, af int32
	var ag, ah, ai, h, F, aj, ak, s, al, am, t, an, ao, u, ap, aq int32
	var v, ar, G, as, at, au, w, av, H, I, e, aw, d, f, ax, J int32
	var ay, az, g, aA, x, aB, aC, y, aD, aE, z, aF, aG, A, aH, aI int32
	var aJ, B, aK, aL, C, K, aM, aN, aO int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if b == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = 0
	if b == j {
		k = j
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if L&3 != 0 {
		k = j
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = N
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(O+512) <= uint32(k) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 3 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
t:
	if i == 5 {
		goto a
	}
	x = 0
	if b == x {
		y = x
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aB&3 != 0 {
		y = x
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = aC
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = 0
	if b == z {
		A = z
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aF&3 != 0 {
		A = z
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	A = aG
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = c - 1
	aI = Fn6166(m, aE, A+aH, y-aD, 1)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	B = 0
	if b == B {
		C = B
		goto j
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aK&3 != 0 {
		C = B
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = aL
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = C
	if aI == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aM == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if aO != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
c:
	m.StepsLeft = c
	return -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aw - 1 {
	case 0:
		goto v
	default:
		goto a
	case 2:
		goto t
	}
k:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	e = H
	goto d
w:
	s = 0
	if b == s {
		t = s
		goto l
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if al&3 != 0 {
		t = s
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = am
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = 0
	if b == u {
		v = u
		goto m
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ap&3 != 0 {
		v = u
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	v = aq
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	G = t - an
	m.StepsLeft = c - 1
	as = Fn6166(m, ao, v+ar, G, 0)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = au + G
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	if as == 0 {
		e = w
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = w
	I = av
	goto k
e:
	o = 0
	if b == o {
		p = o
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if Z&3 != 0 {
		p = o
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = aa
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(ab+512) <= uint32(p) {
		goto x
	}
	goto w
y:
	if 0 <= E {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, uint32(W)+28))
	m.StepsLeft = c - 1
	Fn6064(m, V, X)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	E = Fn5339(m, Q, 4096)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if E != 0 {
		goto y
	}
	l = 0
	if b == l {
		n = l
		goto o
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if S&3 != 0 {
		n = l
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = T
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n != U {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto s
b:
	m.StepsLeft = c
	return 0
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 0
	if b == q {
		r = q
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ad&3 != 0 {
		r = q
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	r = ae
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = c - 1
	ag = Fn6166(m, ac, r+af, 512, 0)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = ai + 512
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag != 0 {
		H = h
		I = F
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aj == 0 {
		e = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak != -1 {
		e = h
		goto d
	}
	goto q
v:
	if uint32(e) < 81 {
		goto a
	}
	d = e - 80
	f = 0
	if base.B2i32(b == f)|base.B2i32(d == f) != 0 {
		g = f
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax&3 != 0 {
		g = f
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(J) < uint32(d) {
		g = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J - d
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + d
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az - d
	g = d
f:
	if g < 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aA - g
	goto a
u:
	m.StepsLeft = c
	return 0
}
func Fn5810(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, P, d, u, Q, R, S, n, T, U, V, W, X, Y, v, w int32
	var o, x, Z, c, y, p, z, A, i, B, j, aa, C, D, q, E int32
	var ab, F, ac, ad, ae, e, G, af, ag, f, g, H, k, I, l, ah int32
	var J, K, r, L, ai, N, aj, ak, al, s, h, O, am, an, ao int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t != 0 {
		goto k
	}
	d = 0
l:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	switch u - 2 {
	case 0:
		goto m
	default:
	case 12:
		goto n
	case 16:
		goto o
	}
	if u == 5 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if l1 == T {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 0
b:
	V = *(*int32)(unsafe.Add(b, _consts[37]))
	if V == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, _consts[38]))
	if W == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	m.T0[X].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if base.B2i32(20 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&1572866 == 0) != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if w == 0 {
		goto d
	}
	o = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a - 1
	Fn5813(m, l0, o)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != 0 {
		o = x
		goto r
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if c == l1+44 {
		goto e
	}
	y = 0
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if int32(1)<<(uint(p)%32)&1572898 != 0 {
		goto s
	}
	z = y
t:
	if base.B2i32(c == y)|z != 0 {
		e = p
		goto u
	}
	if d != 0 {
		goto v
	}
	F = c
w:
	ac = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = ae
u:
	if base.B2i32(int32(1)<<(uint(e)%32)&1572866 == 0)|base.B2i32(20 < uint32(e)) != 0 {
		f = e
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if G == 0 {
		f = e
		goto f
	}
	m.StepsLeft = a - 1
	Fn5442(m, G)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = ag
f:
	switch f - 3 {
	case 0, 5:
		s = f
		goto g
	default:
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if g == 0 {
		s = f
		goto g
	}
	if d != 0 {
		goto x
	}
	N = g
y:
	aj = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	m.T0[aj].(func(*base.Module, int32))(m, N)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
z:
	al = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	s = al
g:
	switch s - 1 {
	case 0, 2:
		goto A
	default:
	}
h:
	an = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	P = *(*int32)(unsafe.Add(b, uint32(t)+296))
	d = P
	goto l
m:
	m.StepsLeft = a - 1
	Fn5813(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn5440(m, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn5444(m, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
p:
	m.StepsLeft = a - 1
	Fn5814(m, l0, n)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
s:
	z = base.B2i32(uint32(p) <= 20)
	goto t
v:
	A = -1
	if c == 0 {
		q = A
		goto i
	}
	i = d
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		q = A
		goto i
	}
	B = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if B != 0 {
		goto C
	}
D:
	D = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if D != 0 {
		i = D
		goto B
	}
	q = 0
i:
	E = q
E:
	if E != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	F = ab
	goto w
C:
	j = B
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(j+20) {
		goto G
	}
	aa = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if !(uint32(aa) < uint32(c)) {
		E = 1
		goto E
	}
G:
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	if C != 0 {
		j = C
		goto F
	}
	goto D
x:
	H = -1
	if g == 0 {
		r = H
		goto j
	}
	k = d
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		r = H
		goto j
	}
	I = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if I != 0 {
		goto I
	}
J:
	K = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if K != 0 {
		k = K
		goto H
	}
	r = 0
j:
	L = r
K:
	if L != 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	N = ai
	goto y
I:
	l = I
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(l+20) {
		goto M
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if !(uint32(ah) < uint32(g)) {
		L = 1
		goto K
	}
M:
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	if J != 0 {
		l = J
		goto L
	}
	goto J
A:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(h)+368))
	if 99 < O {
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(h)+372))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = am
	*(*int32)(unsafe.Add(b, uint32(h)+372)) = l1
	*(*int32)(unsafe.Add(b, uint32(h)+368)) = O + 1
	m.StepsLeft = a
	return
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, A, o, p, B, aj, C, h, d, D, E, F, G, e, H, ak int32
	var c, al, I, q, r, J, am, K, i, L, N, s, t, O, an, P int32
	var j, Q, R, u, v, S, ao, T, k, U, V, w, x, W, ap, X int32
	var l, Y, Z, y, z, aa, aq, ab, n, ac, f, g, ar, as, ad, at int32
	var au, ae, af, ag, ah int32
	if l0 == 0 {
		goto m
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ai == 0 {
		goto n
	}
	A = 8622504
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
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B != aj {
		goto r
	}
	C = 1
	if B != 0 {
		o = o + C
		p = p + C
		goto q
	}
	h = 1
d:
	if h == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l2 != -1 {
		goto t
	}
	ae = 0
u:
	if l4 != -1 {
		goto v
	}
	af = 0
w:
	if l5 != -1 {
		goto x
	}
	ag = 0
y:
	ah = au | ae | af | ag | l3
	*(*int32)(unsafe.Add(b, uint32(l1))) = ah
	if l6 == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = ah | l6
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a
	return -1
n:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
o:
	h = 1
	goto d
p:
	h = 0
	goto d
r:
	h = 0
	goto d
s:
	d = l0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	E = D - 9
	if int32(1)<<(uint(E)%32)&8388627 != 0 {
		goto z
	}
	F = 0
A:
	if F != 0 {
		goto B
	}
	G = D
	e = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch G {
	case 0, 9, 10, 13, 32:
		goto D
	default:
	}
	H = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(d+e+H))))
	G = ak
	e = e + H
	goto C
z:
	F = base.B2i32(uint32(E) <= 23)
	goto A
B:
	d = d + 1
	goto k
D:
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn5075(m, d, e)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	I = 8595481
	if c == I {
		goto E
	}
	if c == 0 {
		goto F
	}
	q = c
	r = I
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if J != am {
		goto H
	}
	K = 1
	if J != 0 {
		q = q + K
		r = r + K
		goto G
	}
	i = 1
f:
	if i != 0 {
		goto I
	}
	N = 8581421
	if c == N {
		goto J
	}
	if c == 0 {
		goto K
	}
	s = c
	t = N
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if O != an {
		goto M
	}
	P = 1
	if O != 0 {
		s = s + P
		t = t + P
		goto L
	}
	j = 1
g:
	if j != 0 {
		goto N
	}
	R = 8574647
	if c == R {
		goto O
	}
	if c == 0 {
		goto P
	}
	u = c
	v = R
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if S != ao {
		goto R
	}
	T = 1
	if S != 0 {
		u = u + T
		v = v + T
		goto Q
	}
	k = 1
h:
	if k != 0 {
		goto S
	}
	V = 8428341
	if c == V {
		goto T
	}
	if c == 0 {
		goto U
	}
	w = c
	x = V
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W != ap {
		goto W
	}
	X = 1
	if W != 0 {
		w = w + X
		x = x + X
		goto V
	}
	l = 1
i:
	if l != 0 {
		goto X
	}
	Z = 8595981
	if c == Z {
		goto Y
	}
	if c == 0 {
		goto Z
	}
	y = c
	z = Z
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aa != aq {
		goto ab
	}
	ab = 1
	if aa != 0 {
		y = y + ab
		z = z + ab
		goto aa
	}
	n = 1
j:
	if base.B2i32(l6 == -1)|base.B2i32(n == 0) != 0 {
		g = 0
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ac&l6 != 0 {
		goto a
	}
	f = l6 | ac
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
a:
	g = 1
b:
	if c != 0 {
		goto ac
	}
ad:
	if g == 0 {
		goto ae
	}
	ad = d + e
	at = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if at != 0 {
		d = ad
		goto k
	}
	goto e
l:
	m.StepsLeft = a
	return 0
E:
	i = 1
	goto f
F:
	i = 0
	goto f
H:
	i = 0
	goto f
I:
	if l2 == -1 {
		goto af
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L&l2 != 0 {
		goto a
	}
	f = l2 | L
	goto c
af:
	g = 0
	goto b
J:
	j = 1
	goto g
K:
	j = 0
	goto g
M:
	j = 0
	goto g
N:
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q&l3 != 0 {
		goto a
	}
	f = l3 | Q
	goto c
O:
	k = 1
	goto h
P:
	k = 0
	goto h
R:
	k = 0
	goto h
S:
	if l4 == -1 {
		goto ag
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	if U&l4 != 0 {
		goto a
	}
	f = l4 | U
	goto c
ag:
	g = 0
	goto b
T:
	l = 1
	goto i
U:
	l = 0
	goto i
W:
	l = 0
	goto i
X:
	if l5 == -1 {
		goto ah
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Y&l5 != 0 {
		goto a
	}
	f = l5 | Y
	goto c
ah:
	g = 0
	goto b
Y:
	n = 1
	goto j
Z:
	n = 0
	goto j
ab:
	n = 0
	goto j
ac:
	ar = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	m.T0[ar].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	goto ad
ae:
	m.StepsLeft = a
	return 1
t:
	ae = l2
	goto u
v:
	af = l4
	goto w
x:
	ag = l5
	goto y
}
func Fn6021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, E, c, d, p, q, r, s, t, F, G, H, I, u, J int32
	var e, v, K, w, i, L, N, j, O, P, Q, R, S, T, U, x int32
	var k, y, V, W, X, Y, z, l, Z, aa, ab, A, B, f, C, ac int32
	var n, o, D, ad, ae, af, ag, ah int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if h == g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = h
	d = g
	p = g
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if base.B2i32(l1 != 1) == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	H = Fn5701(m, q, t, s, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = H
g:
	switch u + 1 {
	case 0:
		goto h
	case 1:
		f = d
		goto b
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v < e {
		goto i
	}
	if e <= 0 {
		goto j
	}
	if 536870911 < uint32(e) {
		goto k
	}
	w = 1
	i = int32(uint32(e+w)>>(uint(w)%32)) + e
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	j = m.T0[N].(func(*base.Module, int32, int32) int32)(m, L, i<<2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = j
	k = U
n:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k + y
	*(*int32)(unsafe.Add(a, uint32(x+k<<2))) = E + base.B2i32(l1 == 2)
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	switch V - y {
	case 0:
		goto o
	case 1:
		goto p
	default:
		f = d
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C == 0 {
		goto q
	}
	n = C
	o = p
r:
	if n != o {
		c = n
		d = f
		p = o
		goto e
	}
	D = f
s:
	m.StepsLeft = b
	return D
d:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5534(m, ae, af, ag, 17, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
h:
	m.StepsLeft = b - 1
	Fn5870(m, l0, 8674778, 9001410)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	m.StepsLeft = b - 1
	F = Fn5701(m, q, t, s, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = F
		goto g
	}
a:
	m.StepsLeft = b
	return 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = K
	k = v
	goto n
j:
	i = 5
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5534(m, Q, R, S, 17, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
p:
	if d != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if B&16 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = B | 16
c:
	f = d + 1
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	z = Y + 28
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	if l == 0 {
		f = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aa = Fn6020(m, l0, Z, l, 2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != -1 {
		z = l
		goto t
	}
	D = -1
	goto s
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = ac
	o = h
	goto r
}
func Fn6029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, u, c, v, g, w, o, d, x, y, e, z, A, B, p int32
	var q, C, j, r, D, k, E, F, G, H, h, I, J, s, l, K int32
	var L, N, O, n int32
	var i int64
	_ = G
	t = m.G0
	f = t - 32
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	c = m.T0[u].(func(*base.Module, int32) int32)(m, 120)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	base.MemoryFill(m, c+4, int32(0), int32(116))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8817691
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 6
	switch l1 - o {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 20, 27, 28, 42, 43:
		goto f
	default:
		s = 256
	case 18, 24, 26:
		goto g
	case 44, 45:
		l = l0
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	l = l0
c:
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	L = Fn5160(m, K, l, 8817691, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	n = c
d:
	m.G0 = f + 32
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
e:
	g = 0
	m.StepsLeft = b - 1
	Fn5534(m, g, g, g, 15, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	goto d
f:
	s = 16640
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 64
	m.StepsLeft = b - 1
	d = Fn5855(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1011
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	e = m.T0[y].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = 33
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	p = 0
	m.StepsLeft = b - 1
	q = Fn24520(m, p, p, 8971453, f+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	r = q + 1
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	k = m.T0[D].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	m.StepsLeft = b - 1
	G = Fn24520(m, k, r, 8971453, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q - 3
	h = d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I | 134217728
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = J
	goto c
j:
	h = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	goto b
l:
	m.StepsLeft = b - 1
	Fn5857(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	goto b
i:
	m.StepsLeft = b - 1
	Fn5858(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	goto d
}
func Fn6045(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var e, b, k, l, G, n, o, H, g, p, q, r, s, I, t, u int32
	var J, v, w, x, y, h, z, A, B, C, K, c int32
	var i, D, E, F, j, f float64
	e = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((k-58)&255) < 246 {
		c = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((l-58)&255) < 246 {
		c = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if G != 58 {
		c = e
		goto a
	}
	n = k*10 + l
	if 552 < uint32(n) {
		goto c
	}
	o = n << 9 & 15872
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o | H&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((p-58)&255) < 246 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32((q-58)&255) < 246 {
		c = e
		goto a
	}
	r = p*10 + q
	if 587 < uint32(r) {
		goto d
	}
	s = r<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s | g&-1032193
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if I != 58 {
		c = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32((t-58)&255) < 246 {
		c = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if uint32((u-58)&255) < 246 {
		c = e
		goto a
	}
	i = base.F64_convert_i32_u(t*10 + u - 528)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = i
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 46 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if 9 < uint32((v-48)&255) {
		c = e
		goto a
	}
	w = b + 9
	x = v
	D = i
	E = float64(1)
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	y = 48
	F = base.F64_div(E, float64(10))
	j = base.F64_add(base.F64_mul(base.F64_convert_i32_u(x-y), F), D)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = j
	h = w + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((z-y)&255) < 10 {
		w = h
		x = z
		D = j
		E = F
		goto f
	}
	A = h
	f = j
g:
	B = 0
	C = 12288
	if base.B2i32(base.B2i32(base.F64_ge(f, float64(0)) == B)|base.B2i32(g&C == C) == B)&base.F64_lt(f, float64(60)) != 0 {
		goto b
	}
	if o != 4096 {
		goto h
	}
	if s&1032192 != 0 {
		goto i
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto b
	}
	m.StepsLeft = d
	return 2
a:
	m.StepsLeft = d
	return c
c:
	m.StepsLeft = d
	return 2
d:
	m.StepsLeft = d
	return 2
e:
	A = b + 8
	f = i
	goto g
b:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 1680 < uint32(base.I32_extend16_s(K<<3)>>4+840) {
		c = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	c = 0
	goto a
h:
	m.StepsLeft = d
	return 2
i:
	m.StepsLeft = d
	return 2
}
func Fn6073(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b := m.M
	var B, g, i, C, q, r, D, E, l, n, s, c, d, j, f, t int32
	var u, v, F, G, o, H, w, I, J, x, K, p, L, N, y, a int32
	var h, O, k, P, Q, z, A int32
	_ = D
	B = m.G0
	g = B - 16
	m.G0 = g
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(i)+20))
	q = *(*int32)(unsafe.Add(b, uint32(i)+16))
	r = C - q
	if uint32(r) <= 249 {
		goto f
	}
	c = i
	d = q
	j = r
g:
	f = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	t = f & 255
	if 0 <= f {
		goto h
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = J + 1
	if uint32(j) < 2 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if x&192 != 128 {
		goto c
	}
	if uint32(f) <= 4294967263 {
		goto i
	}
	if j == 2 {
		goto c
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(d)+2)))
	if -65 < K {
		goto c
	}
	p = t<<8 | x
	if uint32(f) <= 4294967279 {
		goto j
	}
	if uint32(j) < 4 {
		goto c
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(d)+3)))
	if base.B2i32(uint32(p-62608) < 4294966272)|base.B2i32(-65 < L) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 4
b:
	m.G0 = g + 16
	m.StepsLeft = e
	return
f:
	m.StepsLeft = e - 1
	D = Fn6070(m, l0)
	b = m.M
	e = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	s = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if uint32(s) <= uint32(n) {
		goto b
	}
	c = l
	d = n
	j = s - n
	goto g
d:
	m.StepsLeft = e
	return
h:
	u = d + 1
	switch t - 10 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	I = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = I + 1
	goto b
l:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	o = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = o
	H = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = H + o
	if G == 10 {
		goto m
	}
	w = o
n:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + w
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	v = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = v
	F = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = F + v
	goto b
m:
	w = 2
	goto n
c:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if N&32 == 0 {
		goto o
	}
	z = c
	A = d
p:
	*(*int32)(unsafe.Add(b, uint32(z)+16)) = A + 1
	goto b
i:
	if uint32(f) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 2
	goto b
j:
	if base.B2i32(uint32(f) <= 4294967277)&base.B2i32(60831 < uint32(p))|base.B2i32(uint32(p) < 57504) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 3
	goto b
o:
	switch int32(80) {
	case 0:
		goto q
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		y = 8669693
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 24:
		goto E
	case 31:
		goto F
	case 32:
		goto G
	case 33:
		goto H
	case 35, 36:
		goto I
	case 37:
		goto J
	case 38:
		goto K
	case 42:
		goto L
	case 43:
		goto M
	case 45:
		goto N
	case 47:
		goto O
	case 48:
		goto P
	case 49:
		goto Q
	case 50:
		goto R
	case 51:
		goto S
	case 53:
		goto T
	case 54:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 59:
		goto Y
	case 60:
		goto Z
	case 61:
		goto aa
	case 63:
		goto ab
	case 66:
		goto ac
	case 68:
		goto ad
	case 69:
		goto ae
	case 70:
		goto af
	case 72:
		goto ag
	case 73:
		goto ah
	case 74:
		goto ai
	case 77:
		goto aj
	case 78:
		goto ak
	case 79:
		goto al
	case 80:
		goto am
	case 81:
		goto an
	case 82:
		goto ao
	case 83:
		goto ap
	case 84:
		goto aq
	case 85:
		goto ar
	case 87:
		goto as
	case 88:
		goto at
	case 91:
		goto au
	case 94:
		goto av
	case 95:
		goto aw
	case 109:
		goto ax
	case 113:
		goto ay
	case 114:
		goto e
	case 115:
		goto az
	case 116:
		goto aA
	case 117:
		goto aB
	default:
	}
	switch int32(-1419) {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8:
		goto aK
	case 9:
		goto aL
	case 10:
		goto aM
	case 11:
		goto aN
	case 12:
		goto aO
	case 13:
		goto aP
	case 14:
		goto aQ
	case 15:
		goto e
	case 16:
		goto aR
	case 17:
		goto aS
	case 18:
		goto aT
	case 19:
		goto aU
	case 20:
		goto aV
	case 21:
		goto aW
	case 22:
		goto aX
	case 23:
		goto aY
	case 24:
		goto aZ
	case 25:
		goto a0
	case 26:
		goto a1
	case 27:
		goto a2
	case 28:
		goto a3
	case 29:
		goto a4
	case 30:
		goto a5
	case 31:
		goto a6
	case 32:
		goto a7
	case 33:
		goto a8
	case 34:
		goto a9
	case 35:
		goto ba
	case 36:
		goto bb
	case 37:
		goto bc
	case 38:
		goto bd
	case 39:
		goto be
	case 40:
		goto bf
	case 41:
		goto bg
	case 42:
		goto bh
	case 43:
		goto bi
	case 44:
		goto bj
	case 45:
		goto bk
	case 46:
		goto bl
	case 47:
		goto bm
	case 48:
		goto bn
	case 49:
		goto bo
	case 50:
		goto bp
	case 51:
		goto bq
	case 52:
		goto br
	case 53:
		goto bs
	case 54:
		goto bt
	case 55:
		goto bu
	case 56:
		goto bv
	case 57:
		goto bw
	default:
	}
r:
	y = 8718081
u:
	a = y
a:
	h = 0
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(g))) = a
	m.StepsLeft = e - 1
	Fn6065(m, l0, 8, 81, 3, h, h, h, h, 9048604, g)
	b = m.M
	e = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(b, uint32(k)+52))
	*(*int32)(unsafe.Add(b, uint32(k)+52)) = P | 32
	Q = *(*int32)(unsafe.Add(b, uint32(k)+16))
	z = k
	A = Q
	goto p
bw:
	a = 8619413
	goto a
bv:
	a = 8400753
	goto a
bu:
	a = 8680400
	goto a
bt:
	a = 8680429
	goto a
bs:
	a = 8627969
	goto a
br:
	a = 8770411
	goto a
bq:
	a = 8765196
	goto a
bp:
	a = 8457584
	goto a
bo:
	a = 8537315
	goto a
bn:
	a = 8620842
	goto a
bm:
	a = 8423480
	goto a
bl:
	a = 8537393
	goto a
bk:
	a = 8537120
	goto a
bj:
	a = 8535879
	goto a
bi:
	a = 8391907
	goto a
bh:
	a = 8629092
	goto a
bg:
	a = 8423855
	goto a
bf:
	a = 8478919
	goto a
be:
	a = 8629725
	goto a
bd:
	a = 8614681
	goto a
bc:
	a = 8714956
	goto a
bb:
	a = 8695888
	goto a
ba:
	a = 8757966
	goto a
a9:
	a = 8478044
	goto a
a8:
	a = 8586621
	goto a
a7:
	a = 8761222
	goto a
a6:
	a = 8390645
	goto a
a5:
	a = 8394728
	goto a
a4:
	a = 8762652
	goto a
a3:
	a = 8738460
	goto a
a2:
	a = 8739902
	goto a
a1:
	a = 8711658
	goto a
a0:
	a = 8535531
	goto a
aZ:
	a = 8394459
	goto a
aY:
	a = 8738484
	goto a
aX:
	a = 8614608
	goto a
aW:
	a = 8646240
	goto a
aV:
	a = 8637222
	goto a
aU:
	a = 8496209
	goto a
aT:
	a = 8506957
	goto a
aS:
	a = 8394854
	goto a
aR:
	a = 8535168
	goto a
aQ:
	a = 8622074
	goto a
aP:
	a = 8477992
	goto a
aO:
	a = 8715399
	goto a
aN:
	a = 8478165
	goto a
aM:
	a = 8470286
	goto a
aL:
	a = 8536582
	goto a
aK:
	a = 8786806
	goto a
aJ:
	a = 8503296
	goto a
aI:
	a = 8781836
	goto a
aH:
	a = 8393506
	goto a
aG:
	a = 8718272
	goto a
aF:
	a = 8529831
	goto a
aE:
	a = 8711279
	goto a
aD:
	a = 8783341
	goto a
aC:
	a = 8538436
	goto a
x:
	a = 8545525
	goto a
F:
	a = 8655851
	goto a
aA:
	a = 8391938
	goto a
az:
	a = 8510417
	goto a
e:
	a = 8443174
	goto a
ay:
	a = 8787071
	goto a
am:
	a = 8655512
	goto a
ax:
	a = 8646339
	goto a
aw:
	a = 8593987
	goto a
ar:
	a = 8628688
	goto a
aq:
	a = 8787893
	goto a
t:
	a = 8443443
	goto a
s:
	a = 8390665
	goto a
aj:
	a = 9011068
	goto a
ak:
	a = 8703542
	goto a
G:
	a = 9025745
	goto a
H:
	a = 9014077
	goto a
ai:
	a = 9013054
	goto a
ah:
	a = 8744502
	goto a
Z:
	a = 8765374
	goto a
C:
	a = 9013071
	goto a
an:
	a = 8696688
	goto a
W:
	a = 8764912
	goto a
V:
	a = 8773235
	goto a
X:
	a = 8772100
	goto a
av:
	a = 8764544
	goto a
Y:
	a = 8455822
	goto a
aB:
	a = 8455962
	goto a
ao:
	a = 8764837
	goto a
ag:
	a = 9013041
	goto a
B:
	a = 8455901
	goto a
U:
	a = 8764991
	goto a
T:
	a = 8765029
	goto a
ad:
	a = 8764874
	goto a
S:
	a = 8764951
	goto a
R:
	a = 8587081
	goto a
ac:
	a = 8587041
	goto a
Q:
	a = 8586999
	goto a
au:
	a = 8755946
	goto a
ap:
	a = 8773119
	goto a
P:
	a = 8587542
	goto a
O:
	a = 8687224
	goto a
ab:
	a = 8704097
	goto a
N:
	a = 8702785
	goto a
al:
	a = 8987357
	goto a
af:
	a = 8648070
	goto a
ae:
	a = 8648221
	goto a
aa:
	a = 8440136
	goto a
M:
	a = 8765094
	goto a
L:
	a = 8765064
	goto a
J:
	a = 8500195
	goto a
K:
	a = 8765170
	goto a
as:
	a = 8455859
	goto a
I:
	a = 8765141
	goto a
at:
	a = 8561123
	goto a
E:
	a = 9013096
	goto a
D:
	a = 8703200
	goto a
A:
	a = 8644477
	goto a
z:
	a = 8644447
	goto a
y:
	a = 8443388
	goto a
q:
	a = 8536918
	goto a
w:
	a = 8670654
	goto a
v:
	a = 8669728
	goto a
}
func Fn6177(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, y, z, k, A, B, l, d, n, C, o, p, D, E, e, F int32
	var G, q, H, r, I, s, J, t, u, f, K, v, L, g, h, i int32
	var N, O, w, x, P, Q, j, R, S, T, U int32
	m.StepsLeft = c - 1
	b = Fn6095(m)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != 0 {
		goto h
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l1 & d
	n = int32(uint32(l1) >> (uint(d) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n & d
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(l1)>>7) & d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(l1)>>4) & d
	C = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = C&8087648 | l1&133921791
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n&6 | int32(uint32(l1)>>24)&o
	p = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(p)>>12) & d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(p)>>(uint(o)%32)) & d
i:
	if l0 == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 45 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if E != 0 {
		goto b
	}
	if b != 0 {
		goto j
	}
	w = 0
k:
	x = w
l:
	j = x
m:
	if j == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	S = Fn6176(m, b, j)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6094(m, b)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = c
		return S
	}
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c
	return 0
h:
	if b == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	k = l1 & 256
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = base.B2i32(int32(uint32(k)>>8) == 0)
	A = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = A&6889572 | l1&74000869
	if k != 0 {
		goto p
	}
q:
	if l1&524288 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if l == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5553(m, l, 0)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
o:
	goto i
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = 2862
	goto q
b:
	m.StepsLeft = c - 1
	P = Fn6083(m, b, l0)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = P
	goto m
j:
	m.StepsLeft = c - 1
	e = Fn5314(m, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 52
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	q = G - 2
	if uint32(q) <= 73 {
		goto r
	}
	r = 1500
s:
	if r != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	s = Fn6086(m, e, l0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s != 0 {
		goto u
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = -1
	t = 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if u != 0 {
		goto v
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if K != -554844497 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if v == 0 {
		goto e
	}
	g = v
	h = 4
	i = 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(h+b)))
	m.StepsLeft = c - 1
	Fn5534(m, g, i, N, 1, b+384)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 0
	goto l
u:
	w = s
	goto k
r:
	H = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[41])))
	r = H
	goto s
t:
	m.StepsLeft = c - 1
	Fn5315(m, e)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
v:
	g = u
	h = 500
	i = 0
	goto f
e:
	L = *(*int32)(unsafe.Add(a, uint32(f)+88))
	g = 0
	h = 4
	i = L
	goto f
n:
	m.StepsLeft = c - 1
	Fn6094(m, b)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
}
func Fn6492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, d, i, j, k, l, n, e, g, o, z, p int32
	var A, q, r, s, B, C, D, t, f, u, E, F, G, H, c int32
	h = 0
	if l1 == h {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b - 1
	s = Fn6493(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		c = s
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.B2i32(D == 0)
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	w = Fn6520(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return w
	}
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return c
c:
	if f != u {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn6517(m, l0, f+1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H+f<<2))) = t
	c = d
	goto a
f:
	d = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i <= 0 {
		t = l1
		f = h
		u = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = l1 + k
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	if uint32(k) <= uint32(l) {
		c = d
		goto a
	}
	n = 1
	e = n
	g = 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o <= e {
		t = n
		f = e
		u = o
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = z + g
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 1
	r = A + q
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	if r == 0 {
		e = e + q
		g = g + 4
		goto h
	}
	c = d
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn6493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, x, n, y, z, o, A, B, C, D, c, d, p, q, r, s int32
	var h, t, u, i, v, e, j, f, g, w, E, k int32
	l = 0
	if l1 == l {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(D != 1)|base.B2i32(uint32(l1) <= uint32(d)) == 0 {
		goto g
	}
	if uint32(l1) <= uint32(d) {
		e = l1
		j = c
		f = d
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d - l1
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q != 0 {
		goto h
	}
	s = 1
	h = c + 4
	t = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	u = t + 1
	i = h + 4
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		h = i
		t = u
		goto i
	}
	e = s
	j = i
	f = v
	g = u
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = f - e
	w = 1
	if e != f {
		k = w
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != E-1 {
		k = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return k
e:
	m.StepsLeft = b - 1
	n = Fn6520(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z != 0 {
		o = 1
		goto k
	}
	o = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	k = n
	goto a
c:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b - 1
	B = Fn6492(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	m.StepsLeft = b
	return B
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 - d
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	m.StepsLeft = b
	return p
h:
	r = 1
	e = r
	j = c + 4
	f = q
	g = r
	goto b
}
func Fn6725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, q, r, s, t, u, v, w, x, h, y, z, A, B, C int32
	var D, E, e, F, G, i, H, I, J, j, K, L, N, k, O, P int32
	var Q, l, R, n, S, o, T int32
	var p, f int64
	var d float64
	if l1 != 0 {
		goto e
	}
	g = 0
f:
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch q - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8956431)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 129, k, k)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 125, o, o)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 126, n, n)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8956431)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786690, l, l)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	g = l0
	goto f
i:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if E == 8 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8956431)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 130, j, j)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch x - 4 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	m.StepsLeft = a - 1
	C = Fn6726(m, l0, l1, 4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return C
h:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch r - 4 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
	m.StepsLeft = a - 1
	v = Fn6726(m, l0, l1, 4)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
n:
	p = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(p) <= 4294967295 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8956431)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
m:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return 1
o:
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(p)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
l:
	f = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(f) <= 4294967295 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8956431)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f < 0 {
		goto c
	}
	goto d
k:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if 0 <= h {
		goto q
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8956431)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return 1
p:
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(f)
	m.StepsLeft = a
	return 1
j:
	d = *(*float64)(unsafe.Add(b, uint32(c)))
	e = 0
	if base.B2i32(base.F64_ge(d, float64(0)) == e)|base.B2i32(base.F64_le(d, float64(4.294967295e+09)) == e)|base.F64_ne(d, base.F64_trunc(d)) == e {
		goto r
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8956431)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 123, i, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
r:
	*(*int32)(unsafe.Add(b, uint32(l1))) = base.I32_trunc_sat_f64_u(d)
	m.StepsLeft = a
	return 1
}
func Fn7066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, e, f, g, i, h, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, j, k int32
	var l, ax, ay, n, az, aA, aB, aC, aD, o, p, aE, aF, aG, aH, q int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, r, d int32
	c = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if s == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+132))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, t, l4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	A = Fn6485(m, f, h, y, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+132))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, f, l4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		d = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+128))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, G, H, l4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		d = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	O = Fn6489(m, e, e, 3, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		d = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	S = Fn6485(m, Q, f, e, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	W = Fn6483(m, i, h, U, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		d = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, Y, i, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		d = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	af = Fn6483(m, g, ad, g, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		d = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	aj = Fn6489(m, ah, g, 2, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		d = c
		goto a
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	an = Fn6923(m, al, am, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		d = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto c
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	at = Fn6923(m, ar, as, l4)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		d = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+144))
	if k != 0 {
		goto e
	}
	o = j
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+128))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, p, aE, l4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, q, aI, l4)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL == 0 {
		d = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aN, aO, aP, l4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS == 0 {
		d = c
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = r
	d = 1
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ax = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, l, l4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+144))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, n, n, l4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		d = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aD
	goto f
}
func Fn7279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, D, E, dC, bp, dD, F, p, bq, br, bs, G, bt, bu, H int32
	var I, bv, bw, J, K, bx, L, N, by, O, P, bz, bA, bB, bC, bD int32
	var bE, bF, bG, dE, Q, bH, bI, R, bJ, S, T, bK, U, V, bL, W int32
	var X, bM, bN, Y, dF, dG, bO, dH, j, Z, aa, ab, dI, bP, dJ, ac int32
	var q, bQ, bR, bS, ad, bT, bU, ae, af, bV, bW, ag, ah, bX, ai, aj int32
	var bY, ak, al, bZ, b0, b1, b2, b3, b4, b5, b6, dK, am, b7, b8, an int32
	var b9, ao, ap, ca, aq, ar, cb, as, at, cc, cd, au, dL, ce, dM, cf int32
	var dN, n, av, aw, ax, dO, cg, dP, ay, r, ch, ci, cj, az, ck, cl int32
	var aA, aB, cm, cn, aC, aD, co, aE, aF, cp, aG, aH, cq, cr, cs, ct int32
	var cu, cv, cw, cx, dQ, aI, cy, cz, aJ, cA, aK, aL, cB, aM, aN, cC int32
	var aO, aP, cD, cE, aQ, dR, dS, cF, dT, k, dU, e, dV, dW, i, dX int32
	var d, dY, cG, dZ, d0, cH, d1, d2, d3, d4, cI, d5, cJ, d6, d7, cK int32
	var cL, d8, d9, ea, eb, ec, ed, ee, cM, ef, eg, eh, ei, ej, ek, el int32
	var cN, aR, s, em, t, cO, u, cP, cQ, en, cR, eo, cS, cT, v, aS int32
	var cU, cV, aT, w, ep, x, cW, y, cX, cY, eq, cZ, er, c0, c1, z int32
	var aU, es, et, c2, eu, o, aV, aW, aX, ev, c3, ew, aY, A, c4, c5 int32
	var c6, aZ, c7, c8, a0, a1, c9, da, a2, a3, db, a4, a5, dc, a6, a7 int32
	var dd, de, df, dg, dh, di, dj, dk, ex, a8, dl, dm, a9, dn, ba, bb int32
	var do, bc, bd, dp, be, bf, dq, dr, bg, ds, ey, dt, du, c, f, g int32
	var ez, dv, eA, dw, bh, eB, B, bi, C, bj, dx, bk, dy, eC, eD, bl int32
	var bm, dz, bn, eE, eF, bo, eG, eH, dA, dB, eI int32
	_ = el
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = D - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dC&4 != 0 {
		goto p
	}
	if D == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(dE+E<<2)))
	bH = 0
	bI = 16
	R = int32(uint32(Q) >> (uint(bI) % 32))
	if R != 0 {
		goto r
	}
	bJ = bH
s:
	if R != 0 {
		goto t
	}
	S = Q
u:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto v
	}
	bK = 0
w:
	if T != 0 {
		goto x
	}
	U = S
y:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto z
	}
	bL = 0
A:
	if V != 0 {
		goto B
	}
	W = U
C:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto D
	}
	bM = 0
E:
	if X != 0 {
		goto F
	}
	bN = W
G:
	Y = E<<5 | base.B2i32(Q != bH) | bJ | bK | bL | bM + base.B2i32(1 < uint32(bN))
f:
	if 10001 <= Y {
		goto H
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j == 0 {
		goto g
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = aa - 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if dI&4 != 0 {
		goto I
	}
	if aa == 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(dK+ab<<2)))
	b7 = 0
	b8 = 16
	an = int32(uint32(am) >> (uint(b8) % 32))
	if an != 0 {
		goto K
	}
	b9 = b7
L:
	if an != 0 {
		goto M
	}
	ao = am
N:
	ap = int32(uint32(ao) >> 8)
	if ap != 0 {
		goto O
	}
	ca = 0
P:
	if ap != 0 {
		goto Q
	}
	aq = ao
R:
	ar = int32(uint32(aq) >> 4)
	if ar != 0 {
		goto S
	}
	cb = 0
T:
	if ar != 0 {
		goto U
	}
	as = aq
V:
	at = int32(uint32(as) >> 2)
	if at != 0 {
		goto W
	}
	cc = 0
X:
	if at != 0 {
		goto Y
	}
	cd = as
Z:
	au = ab<<5 | base.B2i32(am != b7) | b9 | ca | cb | cc + base.B2i32(1 < uint32(cd))
h:
	if au < 10001 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	ce = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, ce, 8403311)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cf = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 130, cf, cf)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	du = ce
aa:
	c = du
	f = h
	g = -1
b:
	m.StepsLeft = b - 1
	Fn6518(m, f)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if c != 0 {
		goto ab
	}
i:
	m.StepsLeft = b - 1
	Fn6446(m, c)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = b
	return g
p:
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < bp {
		goto ac
	}
	bF = h
ad:
	if D != 0 {
		goto ae
	}
	bG = 0
af:
	Y = bG
	goto f
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	F = dD
	p = E
	bq = h
	br = bp
	bs = h
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto ah
	}
	G = -1
ai:
	bt = 0
	bu = 16
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	I = int32(uint32(H) >> (uint(bu) % 32))
	if I != 0 {
		goto aj
	}
	bv = bt
ak:
	bw = 0
	if I != 0 {
		goto al
	}
	J = H
am:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto an
	}
	bx = bw
ao:
	if K != 0 {
		goto ap
	}
	L = J
aq:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto ar
	}
	by = 0
as:
	if N != 0 {
		goto at
	}
	O = L
au:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto av
	}
	bz = 0
aw:
	if P != 0 {
		goto ax
	}
	bA = O
ay:
	if p != 0 {
		goto az
	}
	bB = bv | base.B2i32(H != bw) | bx | by | bz + base.B2i32(1 < uint32(bA))
aA:
	bC = (G^-1)&32 + bq + bB
	bD = 1
	bE = br - bD
	if bE != 0 {
		F = F + 4
		p = p - bD
		bq = bC
		br = bE
		bs = G
		goto ag
	}
	bF = bC
	goto ad
ah:
	G = bs
	goto ai
aj:
	bv = bu
	goto ak
al:
	J = I
	goto am
an:
	bx = 8
	goto ao
ap:
	L = K
	goto aq
ar:
	by = 4
	goto as
at:
	O = N
	goto au
av:
	bz = 2
	goto aw
ax:
	bA = P
	goto ay
az:
	bB = bt
	goto aA
ae:
	bG = bF
	goto af
q:
	Y = 0
	goto f
r:
	bJ = bI
	goto s
t:
	S = R
	goto u
v:
	bK = 8
	goto w
x:
	U = T
	goto y
z:
	bL = 4
	goto A
B:
	W = V
	goto C
D:
	bM = 2
	goto E
F:
	bN = X
	goto G
H:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8403311)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bO = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 103, bO, bO)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH == 0 {
		du = h
		goto aa
	}
a:
	m.StepsLeft = b
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = aw - 1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dO&4 != 0 {
		goto aB
	}
	if aw == 0 {
		goto aC
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = *(*int32)(unsafe.Add(a, uint32(dQ+ax<<2)))
	cy = 0
	cz = 16
	aJ = int32(uint32(aI) >> (uint(cz) % 32))
	if aJ != 0 {
		goto aD
	}
	cA = cy
aE:
	if aJ != 0 {
		goto aF
	}
	aK = aI
aG:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		goto aH
	}
	cB = 0
aI:
	if aL != 0 {
		goto aJ
	}
	aM = aK
aK:
	aN = int32(uint32(aM) >> 4)
	if aN != 0 {
		goto aL
	}
	cC = 0
aM:
	if aN != 0 {
		goto aN
	}
	aO = aM
aO:
	aP = int32(uint32(aO) >> 2)
	if aP != 0 {
		goto aP
	}
	cD = 0
aQ:
	if aP != 0 {
		goto aR
	}
	cE = aO
aS:
	aQ = ax<<5 | base.B2i32(aI != cy) | cA | cB | cC | cD + base.B2i32(1 < uint32(cE))
j:
	if aQ <= 511 {
		goto aT
	}
	k = -1
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	m.StepsLeft = b - 1
	e = Fn6442(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if e == 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn6447(m, e)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6449(m, e)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6449(m, e)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if d == 0 {
		goto aV
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if cG == 0 {
		goto aW
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+76)))
	if d2&1 != 0 {
		goto aX
	}
	cK = h
	cL = cG
aY:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	m.StepsLeft = b - 1
	eb = m.T0[ea].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l2, d, l1, cL, d8, e, cK)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		goto aZ
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	eh = Fn6516(m, i, eg)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ej = Fn6493(m, i, 1)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto c
	}
	el = 57121464
	if d == 0 {
		goto a0
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aR != 0 {
		goto a1
	}
	s = 1
a2:
	em = *(*int32)(unsafe.Add(a, _consts[42]))
	if aR != em {
		v = s
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, _consts[43]))
	if cO < t {
		v = s
		goto d
	}
	if cO <= t {
		goto a3
	}
a4:
	if aR != 0 {
		goto a5
	}
	cT = -1
a6:
	v = cT
d:
	aS = v
k:
	if aS <= 0 {
		goto c
	}
	if i != 0 {
		goto a7
	}
	cU = 0
a8:
	if cU == 0 {
		goto a9
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aT != 0 {
		goto ba
	}
	w = 1
bb:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aT != ep {
		z = w
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cW < x {
		z = w
		goto e
	}
	if cW <= x {
		goto bc
	}
bd:
	if aT != 0 {
		goto be
	}
	c1 = -1
bf:
	z = c1
e:
	aU = z
l:
	if aU != 0 {
		goto bg
	}
c:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8403311)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	c2 = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 128, c2, c2)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	c = e
	f = d
	g = k
	goto b
I:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < bP {
		goto bh
	}
	b5 = Z
bi:
	if aa != 0 {
		goto bj
	}
	b6 = 0
bk:
	au = b6
	goto h
bh:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = dJ
	q = ab
	bQ = Z
	bR = bP
	bS = Z
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto bm
	}
	ad = -1
bn:
	bT = 0
	bU = 16
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = int32(uint32(ae) >> (uint(bU) % 32))
	if af != 0 {
		goto bo
	}
	bV = bT
bp:
	bW = 0
	if af != 0 {
		goto bq
	}
	ag = ae
br:
	ah = int32(uint32(ag) >> 8)
	if ah != 0 {
		goto bs
	}
	bX = bW
bt:
	if ah != 0 {
		goto bu
	}
	ai = ag
bv:
	aj = int32(uint32(ai) >> 4)
	if aj != 0 {
		goto bw
	}
	bY = 0
bx:
	if aj != 0 {
		goto by
	}
	ak = ai
bz:
	al = int32(uint32(ak) >> 2)
	if al != 0 {
		goto bA
	}
	bZ = 0
bB:
	if al != 0 {
		goto bC
	}
	b0 = ak
bD:
	if q != 0 {
		goto bE
	}
	b1 = bV | base.B2i32(ae != bW) | bX | bY | bZ + base.B2i32(1 < uint32(b0))
bF:
	b2 = (ad^-1)&32 + bQ + b1
	b3 = 1
	b4 = bR - b3
	if b4 != 0 {
		ac = ac + 4
		q = q - b3
		bQ = b2
		bR = b4
		bS = ad
		goto bl
	}
	b5 = b2
	goto bi
bm:
	ad = bS
	goto bn
bo:
	bV = bU
	goto bp
bq:
	ag = af
	goto br
bs:
	bX = 8
	goto bt
bu:
	ai = ah
	goto bv
bw:
	bY = 4
	goto bx
by:
	ak = aj
	goto bz
bA:
	bZ = 2
	goto bB
bC:
	b0 = al
	goto bD
bE:
	b1 = bT
	goto bF
bj:
	b6 = b5
	goto bk
J:
	au = 0
	goto h
K:
	b9 = b8
	goto L
M:
	ao = an
	goto N
O:
	ca = 8
	goto P
Q:
	aq = ap
	goto R
S:
	cb = 4
	goto T
U:
	as = ar
	goto V
W:
	cc = 2
	goto X
Y:
	cd = at
	goto Z
aB:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < cg {
		goto bG
	}
	cw = av
bH:
	if aw != 0 {
		goto bI
	}
	cx = 0
bJ:
	aQ = cx
	goto j
bG:
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = dP
	r = ax
	ch = av
	ci = cg
	cj = av
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto bL
	}
	az = -1
bM:
	ck = 0
	cl = 16
	aA = *(*int32)(unsafe.Add(a, uint32(ay)))
	aB = int32(uint32(aA) >> (uint(cl) % 32))
	if aB != 0 {
		goto bN
	}
	cm = ck
bO:
	cn = 0
	if aB != 0 {
		goto bP
	}
	aC = aA
bQ:
	aD = int32(uint32(aC) >> 8)
	if aD != 0 {
		goto bR
	}
	co = cn
bS:
	if aD != 0 {
		goto bT
	}
	aE = aC
bU:
	aF = int32(uint32(aE) >> 4)
	if aF != 0 {
		goto bV
	}
	cp = 0
bW:
	if aF != 0 {
		goto bX
	}
	aG = aE
bY:
	aH = int32(uint32(aG) >> 2)
	if aH != 0 {
		goto bZ
	}
	cq = 0
b0:
	if aH != 0 {
		goto b1
	}
	cr = aG
b2:
	if r != 0 {
		goto b3
	}
	cs = cm | base.B2i32(aA != cn) | co | cp | cq + base.B2i32(1 < uint32(cr))
b4:
	ct = (az^-1)&32 + ch + cs
	cu = 1
	cv = ci - cu
	if cv != 0 {
		ay = ay + 4
		r = r - cu
		ch = ct
		ci = cv
		cj = az
		goto bK
	}
	cw = ct
	goto bH
bL:
	az = cj
	goto bM
bN:
	cm = cl
	goto bO
bP:
	aC = aB
	goto bQ
bR:
	co = 8
	goto bS
bT:
	aE = aD
	goto bU
bV:
	cp = 4
	goto bW
bX:
	aG = aF
	goto bY
bZ:
	cq = 2
	goto b0
b1:
	cr = aH
	goto b2
b3:
	cs = ck
	goto b4
bI:
	cx = cw
	goto bJ
aC:
	aQ = 0
	goto j
aD:
	cA = cz
	goto aE
aF:
	aK = aJ
	goto aG
aH:
	cB = 8
	goto aI
aJ:
	aM = aL
	goto aK
aL:
	cC = 4
	goto aM
aN:
	aO = aN
	goto aO
aP:
	cD = 2
	goto aQ
aR:
	cE = aP
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8403311)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cF = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 126, cF, cF)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
aU:
	c = 0
	f = h
	g = k
	goto b
aV:
	c = e
	f = 0
	g = k
	goto b
aW:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8403311)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 100, cH, cH)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	c = e
	f = d
	g = k
	goto b
aX:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	cI = Fn6508(m, l2+80, d3, d4, e)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = d6 | 4
	if cI == 0 {
		c = e
		f = d
		g = k
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	cK = cI
	cL = d7
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8403311)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cM = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 524291, cM, cM)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	c = e
	f = d
	g = k
	goto b
bg:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = aW - 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ev&4 != 0 {
		goto b5
	}
	if aW == 0 {
		goto b6
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ex+aX<<2)))
	dl = 0
	dm = 16
	a9 = int32(uint32(a8) >> (uint(dm) % 32))
	if a9 != 0 {
		goto b7
	}
	dn = dl
b8:
	if a9 != 0 {
		goto b9
	}
	ba = a8
ca:
	bb = int32(uint32(ba) >> 8)
	if bb != 0 {
		goto cb
	}
	do = 0
cc:
	if bb != 0 {
		goto cd
	}
	bc = ba
ce:
	bd = int32(uint32(bc) >> 4)
	if bd != 0 {
		goto cf
	}
	dp = 0
cg:
	if bd != 0 {
		goto ch
	}
	be = bc
ci:
	bf = int32(uint32(be) >> 2)
	if bf != 0 {
		goto cj
	}
	dq = 0
ck:
	if bf != 0 {
		goto cl
	}
	dr = be
cm:
	bg = aX<<5 | base.B2i32(a8 != dl) | dn | do | dp | dq + base.B2i32(1 < uint32(dr))
m:
	ds = base.I32_div_s(bg+7, int32(8))
	if ds < 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	ey = Fn6524(m, d, l0, ds, 0, 1)
	a = m.M
	b = m.StepsLeft
	dt = ey
co:
	c = e
	f = d
	g = dt
	goto b
a0:
	if d != 0 {
		goto cp
	}
	cN = 1
cq:
	aS = cN
	goto k
cp:
	cN = -1
	goto cq
a1:
	s = -1
	goto a2
a3:
	u = t<<2 - 4
	cP = t + 1
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = cP - 1
	if cQ <= 0 {
		goto cs
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(en+u)))
	eo = *(*int32)(unsafe.Add(a, _consts[44]))
	cS = *(*int32)(unsafe.Add(a, uint32(eo+u)))
	if uint32(cS) < uint32(cR) {
		v = s
		goto d
	}
	if uint32(cS) <= uint32(cR) {
		u = u - 4
		cP = cQ
		goto cr
	}
	goto a4
cs:
	aS = 0
	goto k
a5:
	cT = 1
	goto a6
a7:
	cU = d
	goto a8
a9:
	if d != 0 {
		goto ct
	}
	cV = base.B2i32(i != 0)
cu:
	aU = cV
	goto l
ct:
	cV = -1
	goto cu
ba:
	w = -1
	goto bb
bc:
	y = x<<2 - 4
	cX = x + 1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = cX - 1
	if cY <= 0 {
		goto cw
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	cZ = *(*int32)(unsafe.Add(a, uint32(eq+y)))
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	c0 = *(*int32)(unsafe.Add(a, uint32(er+y)))
	if uint32(c0) < uint32(cZ) {
		z = w
		goto e
	}
	if uint32(c0) <= uint32(cZ) {
		y = y - 4
		cX = cY
		goto cv
	}
	goto bd
cw:
	aU = 0
	goto l
be:
	c1 = 1
	goto bf
b5:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < c3 {
		goto cx
	}
	dj = aV
cy:
	if aW != 0 {
		goto cz
	}
	dk = 0
cA:
	bg = dk
	goto m
cx:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = ew
	A = aX
	c4 = aV
	c5 = c3
	c6 = aV
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto cC
	}
	aZ = -1
cD:
	c7 = 0
	c8 = 16
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a1 = int32(uint32(a0) >> (uint(c8) % 32))
	if a1 != 0 {
		goto cE
	}
	c9 = c7
cF:
	da = 0
	if a1 != 0 {
		goto cG
	}
	a2 = a0
cH:
	a3 = int32(uint32(a2) >> 8)
	if a3 != 0 {
		goto cI
	}
	db = da
cJ:
	if a3 != 0 {
		goto cK
	}
	a4 = a2
cL:
	a5 = int32(uint32(a4) >> 4)
	if a5 != 0 {
		goto cM
	}
	dc = 0
cN:
	if a5 != 0 {
		goto cO
	}
	a6 = a4
cP:
	a7 = int32(uint32(a6) >> 2)
	if a7 != 0 {
		goto cQ
	}
	dd = 0
cR:
	if a7 != 0 {
		goto cS
	}
	de = a6
cT:
	if A != 0 {
		goto cU
	}
	df = c9 | base.B2i32(a0 != da) | db | dc | dd + base.B2i32(1 < uint32(de))
cV:
	dg = (aZ^-1)&32 + c4 + df
	dh = 1
	di = c5 - dh
	if di != 0 {
		aY = aY + 4
		A = A - dh
		c4 = dg
		c5 = di
		c6 = aZ
		goto cB
	}
	dj = dg
	goto cy
cC:
	aZ = c6
	goto cD
cE:
	c9 = c8
	goto cF
cG:
	a2 = a1
	goto cH
cI:
	db = 8
	goto cJ
cK:
	a4 = a3
	goto cL
cM:
	dc = 4
	goto cN
cO:
	a6 = a5
	goto cP
cQ:
	dd = 2
	goto cR
cS:
	de = a7
	goto cT
cU:
	df = c7
	goto cV
cz:
	dk = dj
	goto cA
b6:
	bg = 0
	goto m
b7:
	dn = dm
	goto b8
b9:
	ba = a9
	goto ca
cb:
	do = 8
	goto cc
cd:
	bc = bb
	goto ce
cf:
	dp = 4
	goto cg
ch:
	be = bd
	goto ci
cj:
	dq = 2
	goto ck
cl:
	dr = bf
	goto cm
cn:
	dt = -1
	goto co
ab:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dv != 0 {
		goto cW
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dw = eA - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dw
	bh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(eB+dw<<2)))
	if uint32(bh) <= uint32(B) {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = bh - B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi - C
	bj = 1
	dx = (bi - bj) & 15
	if C&bj == 0 {
		bl = C
		bm = dx
		goto o
	}
	bk = 1
	dy = C - bk
	if bi&15 != bk {
		bl = dy
		bm = dx - bk
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eD
	bl = dy
	bm = 15
o:
	if bh == B+bj {
		goto n
	}
	dz = bl
	bn = bm
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 0 {
		goto cY
	}
	bo = bn - 1
cZ:
	if bo != 0 {
		goto c0
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eH
	dA = 15
c1:
	dB = dz - 2
	if dB != 0 {
		dz = dB
		bn = dA
		goto cX
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	goto i
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dv - 1
	goto i
cY:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eF
	bo = 15
	goto cZ
c0:
	dA = bo - 1
	goto c1
}
func Fn7960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, w, e, l, n, g, x, y, z, A, B, C, D, E, F int32
	var G, o, H, I, J, K, p, L, N, O, P, h, i, q, j, Q int32
	var r, s, R, S, k, T, U, V, t, W, X, Y, Z, aa, ab, ac int32
	var u, ad, ae, af, ag, ah, ai, aj, v, ak, al, am, d int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == f {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = w
e:
	if c == 0 {
		d = f
		goto b
	}
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 3, 4, 5, 6, 7, 8:
		goto h
	case 9:
		goto i
	case 10:
		goto c
	case 11:
		goto j
	case 12:
		goto k
	default:
	}
	switch l1 - 101 {
	case 0:
		goto l
	default:
	case 12:
		goto m
	case 28:
		goto n
	}
h:
	m.StepsLeft = b - 1
	al = Fn6343(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = al
b:
	m.StepsLeft = b
	return d
d:
	e = 0
	goto e
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	v = Fn8573(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if v == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 1
	m.StepsLeft = b
	return v
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	m.StepsLeft = b
	return 1
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa & -16
	m.StepsLeft = b - 1
	ab = Fn6343(m, e, 101, l2, l3)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae | af&15
	m.StepsLeft = b
	return ab
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b
	return Z
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	h = O
	i = P
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != i {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	U = Fn6343(m, e, 11, l2, l3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X | Y&15
	m.StepsLeft = b
	return U
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = J - K
	if 0 < p {
		d = p
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn6343(m, e, 10, l2, l3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = F - G
	if 0 < o {
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn6343(m, e, 13, l2, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return H
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= 0 {
		d = 1
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn6343(m, e, 2, l2, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	l = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = 0
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	y = Fn8557(m, n, g, g, g, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn6343(m, e, 1, l2, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = b
		return A
	}
a:
	m.StepsLeft = b
	return 0
p:
	q = 0
	m.StepsLeft = b - 1
	j = Fn7958(m, l0, q, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j < 0 {
		d = j
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i-h != r-s {
		h = s
		i = r
		goto o
	}
	d = j
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	k = Fn8562(m, S, c+32, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if 0 < k {
		goto c
	}
	d = k
	goto b
}
func Fn8884(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var z, A, B, C, D, E, F, G, H, I, a, f, g, h, i, j int32
	var k, l, n, o, c, J, p, q, r, s, t, u, v, w, x, y int32
	var d int32
	z = *(*int32)(unsafe.Add(b, _consts[45]))
	A = *(*int32)(unsafe.Add(b, _consts[46]))
	B = *(*int32)(unsafe.Add(b, _consts[47]))
	C = *(*int32)(unsafe.Add(b, _consts[48]))
	D = *(*int32)(unsafe.Add(b, _consts[49]))
	E = *(*int32)(unsafe.Add(b, _consts[50]))
	F = *(*int32)(unsafe.Add(b, _consts[51]))
	G = *(*int32)(unsafe.Add(b, _consts[52]))
	H = *(*int32)(unsafe.Add(b, _consts[53]))
	I = *(*int32)(unsafe.Add(b, _consts[54]))
	a = l0
	f = z
	g = A
	h = B
	i = C
	j = D
	k = E
	l = F
	n = G
	o = H
	c = I
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	J = *(*int32)(unsafe.Add(b, uint32(a)))
	switch J {
	case 0:
		goto c
	default:
		d = c
	case 40:
		goto d
	case 41:
		goto e
	case 42:
		goto f
	case 43:
		goto g
	case 44:
		goto h
	case 45:
		goto i
	case 46:
		goto j
	case 48:
		goto k
	case 49:
		goto l
	case 50:
		goto m
	}
a:
	a = a + 8
	c = d
	goto b
c:
	m.StepsLeft = e
	return 1
j:
	if c != 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[54])) = y
	d = y
	goto a
i:
	if o != 0 {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[53])) = x
	a = a + 8
	o = x
	goto b
h:
	if n != 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[52])) = w
	a = a + 8
	n = w
	goto b
m:
	if l != 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[51])) = v
	a = a + 8
	l = v
	goto b
k:
	if k != 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[50])) = u
	a = a + 8
	k = u
	goto b
l:
	if j != 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[49])) = t
	a = a + 8
	j = t
	goto b
g:
	if i != 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[48])) = s
	a = a + 8
	i = s
	goto b
f:
	if h != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[47])) = r
	a = a + 8
	h = r
	goto b
e:
	if g != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[46])) = q
	a = a + 8
	g = q
	goto b
d:
	if f != 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[45])) = p
	a = a + 8
	f = p
	goto b
}
func Fn9057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, d, Q, n, f, o, R, p, q, e, S, T, r, U, s, V int32
	var t, u, W, v, X, w, Y, Z, aa, x, ab, y, ac, g, ad, ae int32
	var z, af, A, ag, B, h, C, ah, D, E, i, ai, aj, ak, F, al int32
	var G, am, j, an, H, k, I, ao, J, K, l, ap, aq, ar, as, L int32
	var at, N, au, O, av, c int32
	P = m.G0
	d = P - 16
	m.G0 = d
	if l1 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		goto i
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto d
	}
	f = l1
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn24546(m, 8658419, o)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto k
	}
	p = f + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		f = p
		o = q
		goto j
	}
d:
	e = 0
l:
	if e == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if S != 5 {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if t == 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if Z&2 != 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+784))
	if g != ad {
		goto p
	}
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+796, t, g)
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto e
	}
	h = l1
	C = B
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn24546(m, 8605788, C)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto r
	}
	D = h + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		h = D
		C = E
		goto q
	}
e:
	i = 0
s:
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ai = Fn6724(m, i, d+12)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(j-16) < 4294967281 {
		c = 0
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if an == j {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+776)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = j
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	if H == 0 {
		goto g
	}
	k = l1
	I = H
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ao = Fn24546(m, 8605781, I)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		goto v
	}
	J = k + 20
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	if K != 0 {
		k = J
		I = K
		goto u
	}
g:
	l = 0
w:
	if l == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	ap = Fn6724(m, l, d+8)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto y
	}
	L = 103
z:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, N, 8493233)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, L, O, O)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = N
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
h:
	c = 1
	goto b
i:
	c = 1
	goto b
k:
	e = f
	goto l
m:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, r, 8493233)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 103, s, s)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		c = r
		goto b
	}
a:
	m.StepsLeft = a
	return 0
n:
	u = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if !(17 <= uint32(u)) {
		*(*int32)(unsafe.Add(b, uint32(l0)+784)) = u
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, v, 8493233)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 118, w, w)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = v
	goto b
o:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, x, 8493233)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, y, y)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = x
	goto b
p:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, z, 8493233)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 118, A, A)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = z
	goto b
r:
	i = h
	goto s
t:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, F, 8493233)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 103, G, G)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = F
	goto b
v:
	l = k
	goto w
x:
	c = 1
	goto b
A:
	c = 1
	goto b
y:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	as = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if ar == as {
		goto A
	}
	L = 105
	goto z
}
func Fn9185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, w, c, d, f, q, x, r, k, s, l, t, g, n, y, e int32
	var z, A, B, C, D, E, F, G, u, v, h int32
	var H, o, i, j, I, J, K int64
	p = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l4 <= p {
		goto c
	}
	d = (l4 + 7) & -8
	if l1 != 0 {
		goto d
	}
	o = 2790873510
e:
	f = d - l4
	if d == 8 {
		goto f
	}
	if l4 != 0 {
		goto g
	}
h:
	if f != 0 {
		goto i
	}
j:
	if uint32(d+2147483647) < 2147483663 {
		h = 0
		goto a
	}
	r = l2 + 8
	if d != 0 {
		goto k
	}
l:
	j = base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(c))) = o | (j<<56 | j&65280<<40 | (j&16711680<<24 | j&4278190080<<8))
	k = 1
	s = int32(uint32(d-k)>>3) + k
	l = k
	t = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = r
	n = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, c, c, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = l + n
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	A = e ^ z
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(A)
	if 256 <= uint32(e) {
		goto o
	}
p:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	u = n + 1
	if s != u {
		g = g + 8
		n = u
		goto n
	}
	v = t + 1
	if v != 6 {
		l = l + s
		t = v
		goto m
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = K
	h = d + 8
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	h = 0
	goto a
d:
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	o = H
	goto e
f:
	q = l2 + 8
	if l4 != 0 {
		goto q
	}
r:
	i = base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(l2))) = o | (i<<56 | i&65280<<40 | (i&16711680<<24 | i&4278190080<<8))
	if f != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, l2, l2, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = 16
	goto a
q:
	base.MemoryCopy(m, q, l3, l4)
	goto r
s:
	base.MemoryFill(m, q+l4, int32(0), f)
	goto t
b:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, l2, l3, l4)
	goto h
i:
	base.MemoryFill(m, l2+l4, int32(0), f)
	goto j
k:
	base.MemoryCopy(m, r, l2, d)
	goto l
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	C = B ^ int32(uint32(e)>>8)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	E = D ^ int32(uint32(e)>>16)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = F ^ int32(uint32(e)>>24)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(G)
	goto p
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	a := m.M
	var n, o, A, p, B, q, C, ad, ae, af, ag, ah, D, c, E, F int32
	var G, H, I, J, K, L, e, r, s, N, f, g, O, t, u, P int32
	var v, Q, w, R, S, T int32
	var U, x, V, y, h, ai, aj, ak, W, b, X, Y, z, i, j, k int64
	var l, Z, aa, ab, ac int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = 2
	A = int32(uint32(n)>>(uint(o)%32)) + n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(uint32(p)>>(uint(o)%32)) + p
	U = base.I64_extend_i32_u(B)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = int32(uint32(q)>>(uint(o)%32)) + q
	x = base.I64_extend_i32_u(C)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = base.I64_extend_i32_u(p)
	y = base.I64_extend_i32_u(n)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = base.I64_extend_i32_u(D)
	c = l1
	E = l2
	F = ae
	G = ah
	H = af
	I = ad
	J = ag
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		ai = int64(*(*uint32)(unsafe.Add(a, uint32(c+12))))
		aj = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
		K = *(*int32)(unsafe.Add(a, uint32(c)))
		L = G + K
		ak = int64(*(*uint32)(unsafe.Add(a, uint32(c+4))))
		W = base.I64_extend_i32_u(base.B2i32(uint32(L) < uint32(K))) + (ak + base.I64_extend_i32_u(J))
		b = 32
		X = aj + base.I64_extend_i32_u(H) + int64(uint64(W)>>(uint(b)%64))
		Y = ai + base.I64_extend_i32_u(F) + int64(uint64(X)>>(uint(b)%64))
		e = base.I32_wrap_i64(int64(uint64(Y)>>(uint(b)%64))) + (l3 + I)
		z = 4294967295
		i = W & z
		j = base.I64_extend_i32_u(L)
		k = X & z
		l = Y & z
		Z = i*x + j*h + k*U + l*base.I64_extend_i32_u(A)
		aa = base.I64_extend_i32_u(e*A) + (i*h + j*y + k*x + l*U + int64(uint64(Z)>>(uint(b)%64)))
		ab = base.I64_extend_i32_u(e*B) + (i*y + j*V + k*h + l*x) + int64(uint64(aa)>>(uint(b)%64))
		ac = base.I64_extend_i32_u(e*C) + (i*V + j*base.I64_extend_i32_u(q) + k*y + l*h) + int64(uint64(ab)>>(uint(b)%64))
		r = e*D + base.I32_wrap_i64(int64(uint64(ac)>>(uint(b)%64)))
		s = int32(uint32(r)>>2) + r&-4
		N = base.I32_wrap_i64(Z)
		f = s + N
		g = 31
		O = base.I32_wrap_i64(aa)
		t = int32(uint32(f^s|(s^N)^f)>>(uint(g)%32)) + O
		u = -1
		P = base.I32_wrap_i64(ab)
		v = int32(uint32((t^u)&O)>>(uint(g)%32)) + P
		Q = base.I32_wrap_i64(ac)
		w = int32(uint32((v^u)&P)>>(uint(g)%32)) + Q
		R = int32(uint32((w^u)&Q)>>(uint(g)%32)) + r&3
		S = 16
		T = E - S
		if 15 < uint32(T) {
			c = c + S
			E = T
			F = w
			G = f
			H = v
			I = R
			J = t
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = d
	return
}
func Fn9715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ad, c, x, ae, d, af, y, g, z, ag, A, B, h, ah, f, i int32
	var ai, j, aj, C, D, ak, E, al, am, an, ao, ap, aq, F, ar, as int32
	var k, at, au, G, av, H, I, aw, ax, J, ay, az, aA, K, l, L int32
	var aB, N, O, n, P, aC, aD, aE, Q, aF, aG, R, o, S, aH, T int32
	var U, p, e, aI, aJ, V, aK, aL, q, aM, r, aN, s, aO, W, X int32
	var Y, aP, aQ, t, Z, u, aa, aR, ab, ac, v, w int32
	ad = m.G0
	c = ad - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(b, uint32(x)+4))
	d = ae
k:
	if l1 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	if af == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y == 0 {
		goto d
	}
	g = l1
	z = y
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = Fn24546(m, 8429822, z)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto m
	}
	A = g + 20
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if B != 0 {
		g = A
		z = B
		goto l
	}
d:
	h = 0
n:
	if h != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto e
	}
	l = l1
	L = K
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aB = Fn24546(m, 8457134, L)
	b = m.M
	a = m.StepsLeft
	if aB == 0 {
		goto r
	}
	N = l + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		l = N
		L = O
		goto q
	}
e:
	n = 0
s:
	if n != 0 {
		goto t
	}
u:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(b, uint32(l1)))
	if R == 0 {
		goto f
	}
	o = l1
	S = R
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aH = Fn24546(m, 8785921, S)
	b = m.M
	a = m.StepsLeft
	if aH == 0 {
		goto w
	}
	T = o + 20
	U = *(*int32)(unsafe.Add(b, uint32(T)))
	if U != 0 {
		o = T
		S = U
		goto v
	}
f:
	p = 0
x:
	if p == 0 {
		goto c
	}
	e = p
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if aI == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if aJ == 0 {
		goto g
	}
	V = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = V
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = V
	m.StepsLeft = a - 1
	aK = Fn6755(m, e, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	aM = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = q + aM
	if uint32(r) < uint32(q) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	s = Fn11762(m, aN, q, r, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = s
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	X = 0
	Y = base.B2i32(W == X)
	if Y|Y == X {
		goto z
	}
A:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = r
g:
	t = e + 20
	if base.B2i32(t == 0)|0 != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(b, uint32(t)))
	if Z == 0 {
		goto h
	}
	u = t
	aa = Z
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aR = Fn24546(m, 8785921, aa)
	b = m.M
	a = m.StepsLeft
	if aR == 0 {
		goto C
	}
	ab = u + 20
	ac = *(*int32)(unsafe.Add(b, uint32(ab)))
	if ac != 0 {
		u = ab
		aa = ac
		goto B
	}
h:
	v = 0
D:
	if v != 0 {
		e = v
		goto y
	}
c:
	w = 1
i:
	m.G0 = c + 32
	m.StepsLeft = a
	return w
j:
	d = 0
	goto k
b:
	w = 0
	goto i
m:
	h = g
	goto n
o:
	ah = *(*int32)(unsafe.Add(b, uint32(h)+8))
	f = ah
	i = 8965514
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	j = Fn6296(m, ai)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	C = Fn6296(m, aj)
	b = m.M
	a = m.StepsLeft
	if j != C {
		E = C
		goto F
	}
	D = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ak != 0 {
		f = f + D
		i = i + D
		goto E
	}
	E = j
F:
	if j-E == 0 {
		goto G
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn7030(m, ap)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = F
	m.StepsLeft = a - 1
	ar = Fn8903(m, l0+4, l1, 8901924, F, d)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
H:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	k = c + 16
	m.StepsLeft = a - 1
	at = Fn8900(m, k, l1, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(k)))
	if G == 0 {
		goto I
	}
	av = *(*int32)(unsafe.Add(b, uint32(G)+12))
	H = 1
	I = int32(uint32(av)>>(uint(H)%32)) & H
J:
	if I != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	Fn8897(m, c+16)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
G:
	m.StepsLeft = a - 1
	al = Fn8903(m, l0+4, l1, 8901924, 8942316, d)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	an = Fn8903(m, l0+8, l1, 8901924, 8965518, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto H
	}
	goto b
a:
	m.StepsLeft = a
	return 0
I:
	I = 0
	goto J
K:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8492944)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 183, J, J)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8897(m, k)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
r:
	n = l
	goto s
t:
	P = 0
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn11763(m, aC, aD, 9076928, P)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = Q
	m.StepsLeft = a - 1
	aF = Fn6739(m, n, l0+12, Q, l0+16)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		w = P
		goto i
	}
	goto u
w:
	p = o
	goto x
z:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+16))
	base.MemoryCopy(m, s+aP, aQ, W)
	goto A
C:
	v = u
	goto D
}
func Fn9778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, D, o, j, p, E, q, r, k, F, G, s, l, t, H, u int32
	var v, d, e, w, f, I, J, K, L, N, O, P, x, Q, R, S int32
	var T, n, U, V, y, W, X, Y, z, Z, aa, ab, A, ac, ad, ae int32
	var B, af, c, g int32
	var ag, ah, ai, C int64
	var h float64
	i = 1
	if l1 == 0 {
		g = i
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		g = i
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	j = l1
	p = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn24546(m, 8470422, p)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto h
	}
	q = j + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		j = q
		p = r
		goto g
	}
d:
	k = 0
i:
	if k != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto e
	}
	l = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn24546(m, 8624488, t)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto m
	}
	u = l + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		l = u
		t = v
		goto l
	}
e:
	d = 0
n:
	if d == 0 {
		g = i
		goto c
	}
	e = l0 + 112
	if e != 0 {
		goto o
	}
	w = 0
p:
	if w == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if f == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch I - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8947047)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 129, A, A)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = 0
b:
	if c != 0 {
		g = i
		goto c
	}
t:
	g = 0
c:
	m.StepsLeft = a
	return g
h:
	k = j
	goto i
j:
	m.StepsLeft = a - 1
	F = Fn6724(m, k, l0+100)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto t
	}
	goto k
a:
	m.StepsLeft = a
	return 0
m:
	d = l
	goto n
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8947047)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786690, B, B)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = 0
	goto b
o:
	w = d
	goto p
s:
	T = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if T == 8 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8947047)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 130, z, z)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 0
	goto b
r:
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	switch N - 4 {
	case 0:
		goto v
	default:
	case 4:
		goto w
	}
	m.StepsLeft = a - 1
	R = Fn6720(m, d, e, 8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
q:
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	switch J - 4 {
	case 0:
		goto x
	default:
	case 4:
		goto y
	}
	m.StepsLeft = a - 1
	K = Fn6720(m, d, e, 8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
y:
	ah = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(e))) = ah
	c = 1
	goto b
x:
	ag = int64(*(*int32)(unsafe.Add(b, uint32(f))))
	*(*int64)(unsafe.Add(b, uint32(e))) = ag
	c = 1
	goto b
w:
	C = *(*int64)(unsafe.Add(b, uint32(f)))
	if 0 <= C {
		goto z
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8947047)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 126, x, x)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = 0
	goto b
v:
	ai = int64(*(*uint32)(unsafe.Add(b, uint32(f))))
	*(*int64)(unsafe.Add(b, uint32(e))) = ai
	c = 1
	goto b
z:
	*(*int64)(unsafe.Add(b, uint32(e))) = C
	c = 1
	goto b
u:
	h = *(*float64)(unsafe.Add(b, uint32(f)))
	n = 0
	if base.B2i32(base.F64_ge(h, float64(-9.223372036854776e+18)) == n)|base.B2i32(base.F64_lt(h, float64(9.223372036854776e+18)) == n)|base.F64_ne(h, base.F64_trunc(h)) == n {
		goto A
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8947047)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 123, y, y)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = 0
	goto b
A:
	*(*int64)(unsafe.Add(b, uint32(e))) = base.I64_trunc_sat_f64_s(h)
	c = 1
	goto b
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, g, B, e, C, l, D, E, n, F, G, H, c, I, d int32
	var o, J, K, p, L, N, O, q, r, s, t, P, Q, R, u, v int32
	var S, h, w, x, T, U, V, W, j, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, f, ah, y, z, ai, k int32
	i = 0
	A = m.G0
	g = A - 16
	m.G0 = g
	if l0 == i {
		k = i
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn7318(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		k = i
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 2 {
		goto g
	}
	if uint32(l) < 3 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, n, 8606902)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	m.StepsLeft = b - 1
	Fn11755(m, 57, 786691, 8799775, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = n
b:
	m.StepsLeft = b - 1
	Fn7319(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = f
	z = 0
h:
	m.StepsLeft = b - 1
	Fn6549(m, y)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = z
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	m.StepsLeft = b - 1
	c = Fn6548(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	d = e + 8
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != -1 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t != 0 {
		goto p
	}
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Q&4 != 0 {
		goto r
	}
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Y == 1 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aa & -5
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab&3 != 0 {
		goto v
	}
f:
	y = c
	z = e
	goto h
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.B2i32(uint32(D) < 2048)
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5173
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto j
k:
	m.StepsLeft = b - 1
	J = Fn7209(m, d, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		f = c
		goto b
	}
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	N = Fn7203(m, d, p, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = c
		goto b
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	goto e
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	goto q
r:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.G0
	h = S - 16
	m.G0 = h
	w = e + 8
	x = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if R == 1 {
		goto w
	}
	m.StepsLeft = b - 1
	V = Fn7275(m, x, w, 0, u, v, h+12, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = V
x:
	if 0 < j {
		goto y
	}
z:
	m.G0 = h + 16
	if j <= 0 {
		f = c
		goto b
	}
	goto s
w:
	m.StepsLeft = b - 1
	T = Fn7276(m, x, w, u, v, h+12, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
	goto x
y:
	X = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = X + 1
	goto z
t:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Z | 4
	goto u
v:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		f = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == 0 {
		f = c
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	af = Fn8334(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		f = c
		goto b
	}
	goto f
	goto f
}
func Fn9956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Z, c, aa, ab, ac, ad, i, ae, af, ag, ah, f, ai, g, aj int32
	var ak, al, am, an, ao, d, ap, D, aq, E, ar, F, as, at, au, j int32
	var av, G, H, aw, ax, ay, az, e, r, I, aA, k, s, J, aB, aC int32
	var aD, aE, t, aF, aG, aH, aI, l, K, u, h, n, v, aJ, w, aK int32
	var L, N, aL, O, o, x, aM, y, aN, P, Q, aO, R, p, z, aP int32
	var A, aQ, S, T, aR, U, B, V, W, aS, aT, aU, aV, X, Y, C int32
	var aW int32
	q = 0
	if l0 == q {
		C = q
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn8131(m, Z, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		C = q
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ab == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto h
	}
	if g == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aj = Fn6320(m, g, 8770550)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	al = Fn6320(m, g, 8770827)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	an = Fn6320(m, g, 8751830)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto s
	}
	d = -1
c:
	if d < 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = d
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn8146(m, c, D)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = base.B2i32(0 < at)
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if av&3 == 0 {
		e = j
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if G == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if H == 0 {
		goto i
	}
	if j == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aw = Fn8137(m, c, G, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = base.B2i32(aw != 0)
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if r != -1 {
		goto w
	}
	u = e
x:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto y
	}
	Y = u
z:
	if Y == 0 {
		goto b
	}
	C = c
g:
	m.StepsLeft = b
	return C
b:
	m.StepsLeft = b - 1
	Fn8132(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	ac = Fn9957(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	goto b
n:
	if i == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ae = Fn6320(m, i, 8452119)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ag = Fn6320(m, i, 8663791)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto C
	}
	f = -1
e:
	if f < 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = f
	goto o
A:
	f = 1
	goto e
B:
	af = *(*int32)(unsafe.Add(a, _consts[55]))
	f = af
	goto e
C:
	ah = *(*int32)(unsafe.Add(a, _consts[56]))
	f = ah
	goto e
p:
	d = 4
	goto c
q:
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	d = ak
	goto c
r:
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	d = am
	goto c
s:
	ao = *(*int32)(unsafe.Add(a, _consts[59]))
	d = ao
	goto c
t:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, E, 8559726)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 177, F, F)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = E
	goto u
i:
	if j == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ay = Fn8135(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = base.B2i32(ay != 0)
	goto d
v:
	e = 0
	goto d
D:
	e = 0
	goto d
w:
	if e == 0 {
		goto b
	}
	I = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1 < uint32(r) {
		l = I
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if k == 0 {
		l = I
		goto f
	}
	s = 1
	J = 0
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aB != s {
		t = J
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 1 {
		t = J
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = base.B2i32(aE == 0)
j:
	if t != 0 {
		l = s
		goto f
	}
	if r == 1 {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aH & -4097
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aI + 1
	l = s
f:
	K = l
F:
	u = base.B2i32(K != 0)
	goto x
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF | 4096
	aG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG + 1
	K = 1
	goto F
y:
	if u == 0 {
		goto b
	}
	if h == 0 {
		goto G
	}
	n = h
	v = 8449433
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	w = Fn6296(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	m.StepsLeft = b - 1
	L = Fn6296(m, aK)
	a = m.M
	b = m.StepsLeft
	if w != L {
		O = L
		goto I
	}
	N = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aL != 0 {
		n = n + N
		v = v + N
		goto H
	}
	O = w
I:
	if w-O == 0 {
		B = 57185040
		goto k
	}
	o = h
	x = 8777220
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = b - 1
	y = Fn6296(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = b - 1
	P = Fn6296(m, aN)
	a = m.M
	b = m.StepsLeft
	if y != P {
		R = P
		goto K
	}
	Q = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aO != 0 {
		o = o + Q
		x = x + Q
		goto J
	}
	R = y
K:
	if y-R == 0 {
		B = 57185048
		goto k
	}
	p = h
	z = 8426473
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	m.StepsLeft = b - 1
	A = Fn6296(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	S = Fn6296(m, aQ)
	a = m.M
	b = m.StepsLeft
	if A != S {
		U = S
		goto M
	}
	T = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aR != 0 {
		p = p + T
		z = z + T
		goto L
	}
	U = A
M:
	if A-U != 0 {
		goto N
	}
	B = 57185056
k:
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V != -1 {
		W = V
		goto l
	}
N:
	X = 0
O:
	Y = base.B2i32(X != 0)
	goto z
l:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS & -24577
	aT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aT + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aU | W
	aV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aV + 1
	X = 1
	goto O
G:
	W = 0
	goto l
}
func Fn10288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, ab, c, ac, u, g, v, ad, w, x, h, ae, af, y, z, i int32
	var A, ag, B, C, j, ah, ai, aj, D, E, k, F, ak, G, H, l int32
	var I, J, K, al, am, L, n, N, an, O, P, o, ao, ap, aq, ar int32
	var as, f, at, au, Q, R, av, aw, S, ax, T, p, U, ay, V, W int32
	var q, az, aA, aB, X, r, Y, aC, Z, aa, s, t, aD, aE, aF, aG int32
	var aH, aI, d int32
	var aJ int64
	e = 0
	ab = m.G0
	c = ab - 192
	m.G0 = c
	base.MemoryFill(m, c+112, e, int32(80))
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = e
	if l0 == e {
		d = e
		goto a
	}
	if l1 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ac == 0 {
		goto l
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto d
	}
	g = l1
	v = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn24546(m, 8720489, v)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto n
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto m
	}
d:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto e
	}
	i = l1
	A = z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = Fn24546(m, 8688818, A)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		goto s
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto r
	}
e:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		goto f
	}
	k = l1
	F = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ak = Fn24546(m, 8429508, F)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto x
	}
	G = k + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		k = G
		F = H
		goto w
	}
f:
	l = 0
y:
	if l == 0 {
		goto g
	}
	I = c + 16
	J = 80
	base.MemoryFill(m, I, int32(0), J)
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = c + 112
	K = c + 108
	m.StepsLeft = a - 1
	al = Fn6737(m, l, K, J)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = I
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		goto h
	}
	n = l1
	N = L
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	an = Fn24546(m, 8487774, N)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		goto A
	}
	O = n + 20
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if P != 0 {
		n = O
		N = P
		goto z
	}
h:
	o = 0
B:
	if o != 0 {
		goto C
	}
D:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn8445(m, aq)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn8467(m, as, c+112, c+16)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
	if f == 0 {
		d = e
		goto a
	}
	if f == 0 {
		goto E
	}
	au = *(*int32)(unsafe.Add(b, uint32(f)+12))
	Q = 1
	R = int32(uint32(au)>>(uint(Q)%32)) & Q
F:
	if R == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8492924)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	S = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 183, S, S)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = e
a:
	m.G0 = c + 192
	m.StepsLeft = a
	return d
k:
	d = 1
	goto a
l:
	d = 1
	goto a
c:
	d = 0
	goto a
n:
	h = g
	goto o
p:
	m.StepsLeft = a - 1
	ae = Fn6719(m, h, c+16)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(y-2) < 4294967293 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = y
	goto q
b:
	m.StepsLeft = a
	return 0
s:
	j = i
	goto t
u:
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = c + 112
	m.StepsLeft = a - 1
	ah = Fn6737(m, j, c+108, 80)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		d = e
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c)+112)))
	if aj != 0 {
		goto G
	}
	D = 0
H:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = D
	goto v
G:
	aJ = *(*int64)(unsafe.Add(b, uint32(c)+112))
	if aJ != 19778338142173528 {
		d = e
		goto a
	}
	D = 1
	goto H
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if T == 0 {
		goto i
	}
	p = l1
	U = T
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ay = Fn24546(m, 8605858, U)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		goto J
	}
	V = p + 20
	W = *(*int32)(unsafe.Add(b, uint32(V)))
	if W != 0 {
		p = V
		U = W
		goto I
	}
i:
	q = 0
K:
	if q != 0 {
		goto L
	}
M:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(b, uint32(l1)))
	if X == 0 {
		goto j
	}
	r = l1
	Y = X
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aC = Fn24546(m, 8612126, Y)
	b = m.M
	a = m.StepsLeft
	if aC == 0 {
		goto O
	}
	Z = r + 20
	aa = *(*int32)(unsafe.Add(b, uint32(Z)))
	if aa != 0 {
		r = Z
		Y = aa
		goto N
	}
j:
	s = 0
P:
	if s == 0 {
		goto Q
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = t
	m.StepsLeft = a - 1
	aD = Fn6739(m, s, c+16, t, c+12)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		d = t
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11761(m, aF, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = aH
	aI = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = aI
	d = 1
	goto a
x:
	l = k
	goto y
A:
	o = n
	goto B
C:
	m.StepsLeft = a - 1
	ao = Fn6737(m, o, K, 80)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		d = e
		goto a
	}
	goto D
E:
	R = 0
	goto F
J:
	q = p
	goto K
L:
	m.StepsLeft = a - 1
	az = Fn6724(m, q, c+16)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = aB
	goto M
O:
	s = r
	goto P
Q:
	d = 1
	goto a
}
func Fn11116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, G, w, t, ad, A, f, ae, af, ag, ah, H, x, c, ai, B int32
	var C, e, g, aj, I, h, ak, J, i, al, K, u, am, L, v, an int32
	var N, y, ao, ap, aq, ar, as, O, D, z, at, au, E, F, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, j, k, l, n, o int32
	var p, q, r, s, av, aw, ac, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG int32
	d = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = 524292
	m.StepsLeft = a - 1
	t = Fn8693(m, d)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	f = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	ag = Fn6520(m, f, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto d
	}
	H = G + 4
	x = int32(uint32(l1+7) >> 3)
	m.StepsLeft = a - 1
	c = Fn6526(m, H, x, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	B = H + x
	C = 0
	if l2 == C {
		goto j
	}
	O = B
	D = d
k:
	z = 0
	m.StepsLeft = a - 1
	at = Fn8699(m, t, c, f, D)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		j = z
		k = z
		l = C
		n = z
		o = w
		p = z
		q = f
		r = c
		s = D
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = O
	m.StepsLeft = a
	return t
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8552823)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, o, ac, ac)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, q)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, r)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, l)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, j)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, k)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, p)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, n)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, s)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8694(m, t)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
h:
	A = 0
	j = A
	k = A
	l = A
	n = d
	o = w
	p = d
	q = d
	r = d
	s = d
	goto b
e:
	ab = 0
	j = W
	k = X
	l = Y
	n = ab
	o = Z
	p = ab
	q = f
	r = aa
	s = d
	goto b
f:
	W = S
	X = 0
	Y = T
	Z = U
	aa = V
	goto e
g:
	S = 0
	T = R
	U = P
	V = Q
	goto f
c:
	P = F
	Q = E
	R = 0
	goto g
d:
	E = d
	F = 524291
	goto c
i:
	E = 0
	F = 524291
	goto c
l:
	j = 0
	k = i
	l = C
	n = v
	o = w
	p = u
	q = f
	r = c
	s = y
	goto b
j:
	e = int32(uint32(l1+15) >> 4)
	m.StepsLeft = a - 1
	g = Fn6526(m, B, e, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if g == 0 {
		E = c
		F = 524291
		goto c
	}
	I = e + B
	m.StepsLeft = a - 1
	h = Fn6526(m, I, e, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if h == 0 {
		goto m
	}
	J = I + e
	m.StepsLeft = a - 1
	i = Fn6526(m, J, e, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	K = e + J
	m.StepsLeft = a - 1
	u = Fn6526(m, K, e, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	L = e + K
	m.StepsLeft = a - 1
	v = Fn6526(m, L, e, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if v == 0 {
		goto p
	}
	N = e + L
	m.StepsLeft = a - 1
	y = Fn6526(m, N, x, 0)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if y == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	ap = Fn8700(m, t, g, h)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	ar = Fn8701(m, t, i, u, v)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto l
	}
	O = N + x
	D = y
	goto k
m:
	P = 524291
	Q = c
	R = g
	goto g
n:
	S = h
	T = g
	U = 524291
	V = c
	goto f
o:
	W = h
	X = i
	Y = g
	Z = 524291
	aa = c
	goto e
p:
	j = h
	k = i
	l = g
	n = 0
	o = 524291
	p = u
	q = f
	r = c
	s = d
	goto b
q:
	j = h
	k = i
	l = g
	n = v
	o = 524291
	p = u
	q = f
	r = c
	s = 0
	goto b
r:
	j = h
	k = i
	l = g
	n = v
	o = w
	p = u
	q = f
	r = c
	s = y
	goto b
}
func Fn11354(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	a := m.M
	var R, c, q, S, T, r, U, s, V, t, W, u, X, v, Y, w int32
	var Z, x, aa, y, ab, z, ac, A, ad, B, ae, C, af, D, ag, E int32
	var i, j, k, l, n, o, h, p, b, d, e, f, F, G, H, I int32
	var J, K, L, N, O, P, Q int32
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 8
	q = R << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q | S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	r = T << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	s = r | U
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	t = V << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	u = t | W
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	v = X << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	w = v | Y
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = Z << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = x
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	y = x | aa
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = y
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	z = ab << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	A = z | ac
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	B = ad << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = B
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	C = B | ae
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = C
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	D = af << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	E = D | ag
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = E
	i = E
	j = s
	k = u
	l = w
	n = y
	o = A
	h = -160
	p = C
	for {
		g--
		if g < 0 {
			g = base.StepsOut(m, g)
		}
		b = l1 + h
		d = 9
		e = 7
		f = 65535
		F = (p<<(uint(d)%32) | int32(uint32(i)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+212))) = F
		G = (o<<(uint(d)%32) | int32(uint32(p)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+208))) = G
		H = (n<<(uint(d)%32) | int32(uint32(o)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+204))) = H
		I = (l<<(uint(d)%32) | int32(uint32(n)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+200))) = I
		J = (k<<(uint(d)%32) | int32(uint32(l)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+196))) = J
		*(*int32)(unsafe.Add(a, uint32(b+192))) = (j<<(uint(d)%32) | int32(uint32(k)>>(uint(e)%32))) & f
		if h != 0 {
			K = *(*int32)(unsafe.Add(a, uint32(b+160)))
			L = 9
			N = 7
			O = 65535
			P = (K<<(uint(L)%32) | int32(uint32(j)>>(uint(N)%32))) & O
			*(*int32)(unsafe.Add(a, uint32(b+220))) = P
			Q = (i<<(uint(L)%32) | int32(uint32(K)>>(uint(N)%32))) & O
			*(*int32)(unsafe.Add(a, uint32(b+216))) = Q
			i = P
			j = J
			k = I
			l = H
			n = G
			o = F
			h = h + 32
			p = Q
			continue
		}
		break
		break
	}
	m.StepsLeft = g
	return
}
func Fn11604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, N, d, e, W, X, aB, y, O, Y, z, A, n, Z, aC int32
	var aa, o, aD, aE, P, p, aF, B, aG, ab, aH, aI, ac, aJ, aK, ad int32
	var aL, aM, ae, f, j, af, ag, aN, C, Q, ah, D, E, q, ai, aO int32
	var aj, r, R, s, aP, F, aQ, ak, aR, aS, al, aT, aU, am, aV, aW int32
	var an, g, k, ao, ap, aX, G, S, aq, H, I, t, ar, aY, as, u int32
	var aZ, a0, a1, T, a2, U, at, a3, au, h, l, av, aw, a4, J, V int32
	var ax, K, L, v, ay, a5, az, w, x int32
	var i int64
	_ = aD
	aA = m.G0
	c = aA + -64
	m.G0 = c
	N = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	switch l1 - 22 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		x = N
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return x
h:
	if l2 != 13 {
		x = N
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
	T = a0 | a1<<8
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 == 0 {
		goto j
	}
	au = T
k:
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = au
	h = d + 444
	base.MemoryCopy(m, h, d+260, int32(92))
	l = 13
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = av + 104
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a4 + base.B2i32(uint32(aw) < uint32(av)) + 0
	J = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if J != 0 {
		goto l
	}
	L = l3
	v = l
m:
	ay = int32(uint32(v) >> 6)
	if ay != 0 {
		goto n
	}
	az = L
	w = v
o:
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = w
	if w == 0 {
		goto c
	}
	base.MemoryCopy(m, d+468, az, w)
c:
	x = 16
	goto a
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	if 65 <= l2 {
		goto p
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, c, l3, l2)
f:
	P = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = P + c
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	B = 54
	aG = aF ^ B
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aG)
	ab = p + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aI = aH ^ B
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aI)
	ac = p + 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aK = aJ ^ B
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aK)
	ad = p + 3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aM = aL ^ B
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aM)
	ae = P + 4
	if ae != 64 {
		P = ae
		goto q
	}
	f = d + 260
	base.MemoryFill(m, d+276, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(f))) = -1167088121787636991
	j = 64
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = af + 512
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN + base.B2i32(uint32(ag) < uint32(af)) + 0
	C = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if C != 0 {
		goto r
	}
	E = c
	q = j
s:
	ai = int32(uint32(q) >> 6)
	if ai != 0 {
		goto t
	}
	aj = E
	r = q
u:
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = r
	if r == 0 {
		goto d
	}
	base.MemoryCopy(m, d+284, aj, r)
d:
	R = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = R + c
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = 106
	aQ = aP ^ F
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aQ)
	ak = s + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aS = aR ^ F
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aS)
	al = s + 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	aU = aT ^ F
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aU)
	am = s + 3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aW = aV ^ F
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aW)
	an = R + 4
	if an != 64 {
		R = an
		goto v
	}
	g = d + 352
	base.MemoryFill(m, d+368, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(g))) = -1167088121787636991
	k = 64
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = ao + 512
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ap
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aX + base.B2i32(uint32(ap) < uint32(ao)) + 0
	G = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if G != 0 {
		goto w
	}
	I = c
	t = k
x:
	ar = int32(uint32(t) >> 6)
	if ar != 0 {
		goto y
	}
	as = I
	u = t
z:
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = u
	if u == 0 {
		goto e
	}
	base.MemoryCopy(m, d+376, as, u)
e:
	m.StepsLeft = b - 1
	Fn6422(m, c, 64)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	x = 1
	goto a
p:
	e = d + 260
	base.MemoryFill(m, d+276, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(e))) = -1167088121787636991
	if l2 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = W + l2<<3
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aB + base.B2i32(uint32(X) < uint32(W)) + int32(uint32(l2)>>29)
	y = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if y != 0 {
		goto A
	}
	A = l3
	n = l2
B:
	Z = int32(uint32(n) >> 6)
	if Z != 0 {
		goto C
	}
	aa = A
	o = n
D:
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = o
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, d+284, aa, o)
b:
	m.StepsLeft = b - 1
	aD = Fn7153(m, c, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
	goto f
C:
	m.StepsLeft = b - 1
	Fn7151(m, e, A, Z)
	a = m.M
	b = m.StepsLeft
	aa = A + n&-64
	o = n & 63
	goto D
E:
	if l2 != 0 {
		goto F
	}
G:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aC + l2
	goto b
A:
	O = d + 284
	Y = O + y
	if uint32(l2+y|l2) < 64 {
		goto E
	}
	z = 64 - y
	if z != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn7151(m, e, O, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, O, int32(0), int32(68))
	A = l3 + z
	n = l2 - z
	goto B
H:
	base.MemoryCopy(m, Y, l3, z)
	goto I
F:
	base.MemoryCopy(m, Y, l3, l2)
	goto G
g:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn7151(m, f, E, ai)
	a = m.M
	b = m.StepsLeft
	aj = E + q&-64
	r = q & 63
	goto u
J:
	base.MemoryCopy(m, ah, c, j)
	aO = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aO + j
	goto d
r:
	Q = d + 284
	ah = Q + C
	if uint32(j+C|j) < 64 {
		goto J
	}
	D = 64 - C
	if D != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn7151(m, f, Q, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, Q, int32(0), int32(68))
	E = c + D
	q = j - D
	goto s
K:
	base.MemoryCopy(m, ah, c, D)
	goto L
y:
	m.StepsLeft = b - 1
	Fn7151(m, g, I, ar)
	a = m.M
	b = m.StepsLeft
	as = I + t&-64
	u = t & 63
	goto z
M:
	base.MemoryCopy(m, aq, c, k)
	aY = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = aY + k
	goto e
w:
	S = d + 376
	aq = S + G
	if uint32(k+G|k) < 64 {
		goto M
	}
	H = 64 - G
	if H != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn7151(m, g, S, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, S, int32(0), int32(68))
	I = c + H
	t = k - H
	goto x
N:
	base.MemoryCopy(m, aq, c, H)
	goto O
j:
	if uint32(T) < 16 {
		x = N
		goto a
	}
	U = T - 16
	at = 8
	a3 = U<<(uint(at)%32) | int32(uint32(U&65280)>>(uint(at)%32))
	*(*uint16)(unsafe.Add(a, uint32(l3)+11)) = uint16(a3)
	au = U
	goto k
n:
	m.StepsLeft = b - 1
	Fn7151(m, h, L, ay)
	a = m.M
	b = m.StepsLeft
	az = L + v&-64
	w = v & 63
	goto o
P:
	base.MemoryCopy(m, ax, l3, l)
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = a5 + l
	goto c
l:
	V = d + 468
	ax = V + J
	if uint32(l+J|l) < 64 {
		goto P
	}
	K = 64 - J
	if K != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn7151(m, h, V, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, V, int32(0), int32(68))
	L = l3 + K
	v = l - K
	goto m
Q:
	base.MemoryCopy(m, ax, l3, K)
	goto R
}
func Fn12071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, w, x, y, o, z, p, A, B, j, C, D, q, E int32
	var r, F, G, H, d, I, J, k, K, s, L, l, n, N, O, P int32
	var t, e, Q, R, f, S, T, U, V, W, g, X, u, Y, Z, h int32
	var aa, ab, ac, ad int32
	_ = ab
	i = 0
	v = m.G0
	c = v - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	m.StepsLeft = b - 1
	x = Fn728(m, w, 9027355, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o < 0 {
		goto f
	}
	p = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	j = Fn11838(m, A, p, B, o, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	r = c + 52
	base.MemoryFill(m, r, int32(0), int32(60))
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	G = Fn11823(m, r, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		h = p
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn6328(m, 57163156)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if K == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if s != 0 {
		l = s
		n = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l = 57346328
	n = L
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	O = Fn10822(m, d, j, l, n, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn12042(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = d
b:
	m.StepsLeft = b - 1
	Fn8246(m, j)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn6329(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11825(m, c+52)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8645607, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
g:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	q = 0
	m.StepsLeft = b - 1
	Fn24279(m, q, 2, 8968235, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
h:
	m.StepsLeft = b - 1
	Fn12042(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	goto b
d:
	l = 0
	n = k
	goto e
i:
	t = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	m.StepsLeft = b - 1
	e = Fn6343(m, d, t, 0, c+28)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if S != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4701(m, f+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn5032(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	u = g + 16
	if e != 0 {
		goto m
	}
n:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	h = d
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn802(m, f, T, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = d
	goto b
m:
	base.MemoryCopy(m, u, W, e)
	goto n
}
func Fn12092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, t, u, v, w, j, i, x, y, k, z, l, f, A int32
	var B, C, D, E, F, G, n, H, I, J, K, o, e, L, p, N int32
	var O, P, Q, q, R, r, S, T, U, V, g, W, X, Y, Z, s int32
	var aa, ab, ac, ad int32
	h = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -20
	*(*int32)(unsafe.Add(a, uint32(d+-40))) = d + -28
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	u = Fn728(m, t, 9026149, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = 0
	m.StepsLeft = b - 1
	i = Fn11838(m, w, 1, j, j, 3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	m.StepsLeft = b - 1
	f = Fn8429(m, i, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn7964(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+52))
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	F = Fn12091(m, f, D, E, d+-32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	n = d + -36
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	J = Fn7967(m, f, 0, n, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	e = Fn5032(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	P = Fn7967(m, f, p, n, N, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if W != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4701(m, g+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
d:
	s = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn11991(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8425(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8246(m, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	k = 0
	m.StepsLeft = b - 1
	Fn24279(m, k, 2, 8405677, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
b:
	m.StepsLeft = b - 1
	Fn12042(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 2
	goto h
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	m.StepsLeft = b - 1
	Fn800(m, g, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, g, s, I, c, i, J, K, L, N, O, P, Q, t, R, S int32
	var T, U, u, l, v, V, W, X, n, Y, o, w, p, x, y, Z int32
	var j, aa, ab, q, ac, d, k, ad, ae, af, ag, ah, ai, aj, z, ak int32
	var al, am, an, ao, r, e, A, B, ap, h, aq, ar, as, at, C, au int32
	var av, D, E, aw, ax, ay, F, az, aA, G, aB, f int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = l0
	s = H
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[60]))))
	c = g + I
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch i - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto k
	case 1:
		goto l
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto e
	case 10, 11, 12, 14:
		goto e
	case 21, 26:
		goto m
	case 36, 38, 40, 42, 44:
		goto n
	case 49:
		goto o
	case 51, 52:
		goto e
	default:
	}
	if !(2 <= uint32(i-4)) {
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u == 139 {
		goto p
	}
	r = u
	e = c
q:
	A = r & 255
	switch A - 127 {
	case 0, 4:
		goto r
	case 1, 2, 3, 5, 7, 12:
		goto h
	case 6:
		goto s
	case 8, 9, 13, 14:
		goto t
	case 10, 11, 15, 16:
		goto u
	default:
	}
	B = A - 85
	if base.B2i32(9 < uint32(B))|base.B2i32(int32(1)<<(uint(B)%32)&515 == 0) != 0 {
		goto h
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ap != 12 {
		goto a
	}
	h = 0
	if h < l3 {
		f = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if aq&l1 != 0 {
		f = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if ar|l4 != 0 {
		f = h
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if as&128 == 0 {
		goto c
	}
	f = h
b:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
v:
	f = 1
	goto b
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))))
	c = c + U
	goto d
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c = S + (c + T)
	goto d
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if O != 149 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	t = P + (c + Q<<8)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if R != 121 {
		goto e
	}
	c = t + 3
	goto d
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c = L + (c + N<<8) + 4
	goto d
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c = J + (c + K<<8)
	goto d
p:
	l = c + 3
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch v - 118 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		o = l
		w = v
	}
y:
	p = 0
	x = w - 145
	if int32(1)<<(uint(x)%32)&262207 != 0 {
		goto z
	}
	y = p
A:
	if y != 0 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn12149(m, o, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		f = p
		goto b
	}
	j = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	q = aa + (j + ab<<8)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac == 120 {
		j = q
		goto B
	}
	d = q + 3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch k - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto C
	case 1:
		goto D
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto g
	case 10, 11, 12, 14:
		goto g
	case 21, 26:
		goto E
	case 36, 38, 40, 42, 44:
		goto F
	case 49:
		goto G
	case 51, 52:
		goto g
	default:
	}
	if !(2 <= uint32(k-4)) {
	}
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = ao
	e = d
	goto q
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n
	w = Y
	goto y
x:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	n = W + (l + X<<8)
	goto i
w:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	n = l + V
	goto i
z:
	y = base.B2i32(uint32(x) <= 18)
	goto A
C:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))))
	d = d + an
	goto f
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	d = al + (d + am)
	goto f
E:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ah != 149 {
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	z = ai + (d + aj<<8)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ak != 121 {
		goto g
	}
	d = z + 3
	goto f
G:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	d = af + (d + ag<<8) + 4
	goto f
D:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	d = ad + (d + ae<<8)
	goto f
c:
	F = 120
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	G = az + (g + aA<<8)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aB == F {
		g = G
		s = F
		goto j
	}
	goto v
h:
	if uint32((r-29)&255) < 254 {
		goto a
	}
	goto c
s:
	m.StepsLeft = b - 1
	ay = Fn12149(m, e, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	ax = Fn12149(m, e, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto a
	}
	goto c
u:
	C = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	D = au | av<<8
	if 32 <= uint32(D) {
		goto H
	}
	E = C << (uint(D) % 32)
I:
	m.StepsLeft = b - 1
	aw = Fn12149(m, e, E|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	at = Fn12149(m, e, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto c
	}
	goto a
H:
	E = C
	goto I
}
func Fn12232(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, n, f, o, p, j, q, d, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, k, g, J, e int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, l int32
	_, _, _, _ = C, E, W, Y
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
		goto d
	}
	i = l0 + l1*40
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if n == 0 {
		goto g
	}
	g = l0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if J == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(K) <= uint32(e) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(L) <= uint32(e) {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(O) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
b:
	l = g + 40
	if uint32(l) < uint32(i) {
		g = l
		goto h
	}
d:
	m.StepsLeft = b
	return
g:
	f = l0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	if o&144 != 0 {
		goto k
	}
	j = f + 24
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+32)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(r) <= uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(s) <= uint32(d) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(u) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
n:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(f+16))) = uint16(I)
l:
	k = f + 40
	if uint32(k) < uint32(i) {
		f = k
		goto j
	}
	goto d
k:
	m.StepsLeft = b - 1
	Fn12349(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if w != 0 {
		goto o
	}
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	if y != 0 {
		goto p
	}
q:
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto c
o:
	m.StepsLeft = b - 1
	Fn12229(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
p:
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 57636660
	D = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = D - A
	E = 57636696
	F = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = F - 1
	goto q
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if Q != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, _consts[62]))
	if S != 0 {
		goto s
	}
t:
	aa = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	goto b
r:
	m.StepsLeft = b - 1
	Fn12229(m, c, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
s:
	T = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 57636660
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = X - U
	Y = 57636696
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = Z - 1
	goto t
}
func Fn12565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, f, w, b, x, y, k, l, z, A, n, B, o, C, D, E int32
	var p, h, q, F, r, G, i, H, I, J, s, K, L, d, N, t int32
	var u, v, O, P, Q, R, e, S, g, T, U, V int32
	j = l2
	f = l3
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x != 0 {
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1:
		h = 0
		goto e
	default:
	}
	k = 2
	l = l1 - k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = base.I32_div_u_s(z, int32(5))
	n = 1
	B = base.I32_rem_u_s(l, A+n)
	o = l - B
	C = *(*int32)(unsafe.Add(a, _consts[67]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = base.I32_div_u_s(C, D)
	if o+n == E {
		goto f
	}
	p = k
g:
	h = p + o
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+220))
	m.StepsLeft = c - 1
	r = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, h, b+44, 0)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if r != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I != 0 {
		goto i
	}
	s = (l1 + (h ^ -1)) * 5
	if s < 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = L + s
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N == j {
		goto k
	}
l:
	m.StepsLeft = c - 1
	v = Fn12326(m, i)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	if v != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j)
	P = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(P)
	Q = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(Q)
	R = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(R)
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e == 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if S&32 != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn12281(m, e)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75232
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8575399
	m.StepsLeft = c - 1
	Fn12224(m, 11, 8820234, b+32)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 11
		goto a
	}
b:
	m.StepsLeft = c
	return
f:
	p = 3
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75245
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8575399
	m.StepsLeft = c - 1
	Fn12224(m, 11, 8820234, b+16)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75250
	*(*int32)(unsafe.Add(a, uint32(b))) = 8575399
	m.StepsLeft = c - 1
	Fn12224(m, 11, 8820234, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)+1))
	u = 16711935
	if base.I32_rotr(t&u, int32(8))|base.I32_rotr(t, int32(24))&u == f {
		goto c
	}
	goto l
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = U - 1
	goto a
}
func Fn12718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, y, z, A, B, k, C, D, E, e, F, G, H, I, J int32
	var f, K, L, N, g, O, P, Q, R, h, l, c, n, S, d, o int32
	var T, p, U, q, V, r, W, i, X int32
	var s, t, u, v, w int64
	_ = L
	m.StepsLeft = b - 1
	j = Fn12447(m, l0, 8994001)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	if A != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
h:
	if h != 0 {
		c = h
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	l = 7
i:
	m.StepsLeft = b
	return l
b:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	S = m.G0
	d = S - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if o == n {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(U)+18)) = uint8(p)
k:
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if W == 98 {
		goto l
	}
	i = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r+i)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(X == 116))
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	l = j
	goto i
f:
	m.StepsLeft = b - 1
	y = Fn12249(m, l0, 20)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto h
g:
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	k = m.T0[B].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(D) <= 19 {
		goto n
	}
o:
	s = *(*int64)(unsafe.Add(a, _consts[71]))
	if s <= 0 {
		goto d
	}
	t = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	u = base.I64_extend_i32_s(k)
	if s-u <= t {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
d:
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	e = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[65]))
	f = H + J
	*(*int32)(unsafe.Add(a, _consts[65])) = f
	K = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(K) < uint32(f) {
		goto q
	}
r:
	L = 57636696
	N = *(*int32)(unsafe.Add(a, _consts[66]))
	g = N + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	O = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(g) <= uint32(O) {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = g
	c = e
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[70])) = 20
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[72])) = 1
	v = *(*int64)(unsafe.Add(a, _consts[75]))
	if base.B2i32(v == 0)|base.B2i32(t < v-u) != 0 {
		goto d
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, _consts[73])) = f
	goto r
s:
	q = 21
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	m.StepsLeft = b - 1
	Fn12296(m, l0, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 167677
	*(*int32)(unsafe.Add(a, uint32(d))) = 8679647
	m.StepsLeft = b - 1
	Fn12224(m, 21, 8820234, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
l:
	i = 2
	goto m
}
func Fn12843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, B, t, h, c, C, u, v, i, j, D, w, l, n, o, x int32
	var E, F, y, k, p, z, G, H, q, r, I, J, K, L, d, f int32
	var A, e, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, s int32
	_, _ = Y, aa
	g = 0
	m.StepsLeft = b - 1
	B = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn24541(m, l1, 95, B+1)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		s = g
		goto c
	}
	h = t - l1
	m.StepsLeft = b - 1
	c = Fn12249(m, l0, base.I64_extend_i32_s(h)+1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		s = g
		goto c
	}
	if h != 0 {
		goto h
	}
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v <= u {
		e = g
		goto d
	}
	i = g
	j = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(D+i<<4)))
	if l2 == 0 {
		goto e
	}
	l = l2
	n = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if o == x {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[76]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[76]))))
	if E != F {
		goto m
	}
n:
	y = 1
	l = l + y
	n = n + y
	goto k
c:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, c, l1, h)
	goto i
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(N) <= uint32(c) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(O) <= uint32(c) {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(Q) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	m.StepsLeft = b
	return e
p:
	e = d
	goto d
b:
	A = i + 1
	if f <= A {
		e = d
		goto d
	}
	if d == 0 {
		i = A
		j = f
		goto j
	}
	goto p
e:
	q = 0
	m.StepsLeft = b - 1
	r = Fn12422(m, l0, c, w)
	a = m.M
	b = m.StepsLeft
	if r == q {
		d = q
		f = j
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+43)))
	if I != 1 {
		d = q
		f = j
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn12989(m, l0, r, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = J
	f = L
	goto b
m:
	if i != 0 {
		goto g
	}
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+k))))
	if p == z {
		goto r
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[76]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[76]))))
	if G != H {
		goto g
	}
s:
	k = k + 1
	goto q
l:
	if o != 0 {
		goto n
	}
	goto e
g:
	d = 0
	f = j
	goto b
r:
	if p == 0 {
		goto e
	}
	goto s
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if S != 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	if U != 0 {
		goto u
	}
v:
	ac = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = e
	goto c
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	m.StepsLeft = b
	return e
t:
	m.StepsLeft = b - 1
	Fn12229(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return e
u:
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 57636660
	Z = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = Z - W
	aa = 57636696
	ab = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = ab - 1
	goto v
}
func Fn12959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, F, l, n, c, G, o, H, y, p, q, g, e, d, f, I int32
	var t, u, J, K, L, r, v, N, O, P, Q, h, R, S, T, U int32
	var w, z, V, W, X, A, Y, Z, B, aa, C, D, x, s, ab, ac int32
	var ad, ae, af, i, j, E int32
	_ = O
	k = 0
	F = m.G0
	l = F - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if G&128 == k {
		p = k
		goto d
	}
	if n == 0 {
		goto e
	}
	o = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(o)+55)))
	if H&3 == 2 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != 0 {
		o = y
		goto h
	}
	p = k
d:
	if n == 0 {
		goto e
	}
	q = l4
	g = l3
	e = k
	d = n
	f = -1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l4 != 0 {
		goto k
	}
	if d == p {
		i = e
		j = f
		goto a
	}
l:
	if g == l5 {
		i = e
		j = f
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	u = Fn12982(m, l0, d, l2, t, 1, l+12, e, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l4 == 0 {
		r = t
		goto f
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	if K&2048 == 0 {
		r = t
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	r = L
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	N = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if N <= v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = v + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = Q + v*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+83)))
	if S != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+104))
	U = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = T + U*20
	z = w - 19
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != 0 {
		goto o
	}
	X = 250
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(w-4))) = d
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < A {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if C == 0 {
		goto c
	}
	D = C ^ -1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if ab+ac < 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+72))
	af = *(*int32)(unsafe.Add(a, uint32(x)+108))
	*(*int32)(unsafe.Add(a, uint32(ae+D<<2))) = af
c:
	i = d
	j = u
a:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if E != 0 {
		q = q + 4
		g = g + 1
		e = i
		d = E
		f = j
		goto j
	}
e:
	m.G0 = l + 16
	m.StepsLeft = b
	return
i:
	p = o
	goto d
k:
	if d == p {
		i = e
		j = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I != 0 {
		goto l
	}
	i = e
	j = f
	goto a
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	O = Fn12428(m, c, 142, g, u, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn12418(m, c, w-20, d, -6)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto g
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	if Z&8 != 0 {
		goto s
	}
	B = 52
t:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+B))))
	*(*uint16)(unsafe.Add(a, uint32(Y+A*20-18))) = uint16(aa)
	goto q
s:
	B = 50
	goto t
r:
	m.StepsLeft = b - 1
	Fn12980(m, s, x, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12990(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var e, v, l, b, n, o, p, q, r, s, t, f, g, w, c, d int32
	var x, y, u, i, k, z, A, B, C, D, E, j int32
	e = 0
	v = m.G0
	l = v - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if u&32768 != 0 {
		goto d
	}
	i = 0
	if u&4096 == i {
		j = i
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+35)))
	if z&16 == 0 {
		j = i
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+412))
	if A != 0 {
		j = i
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+220))
	if B != 0 {
		j = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+392))
	if C <= 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+416))
	if D == 0 {
		j = i
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	m.StepsLeft = h - 1
	Fn12288(m, l0, 8773869, l)
	a = m.M
	h = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	j = 1
c:
	m.G0 = l + 16
	m.StepsLeft = h
	return j
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n == 0 {
		goto h
	}
	if n&223 != 83 {
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 0 {
		goto j
	}
	if o&223 != 81 {
		goto k
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if p == 0 {
		goto l
	}
	if p&223 != 76 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if q == 0 {
		goto n
	}
	if q&223 != 73 {
		goto o
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r == 0 {
		goto p
	}
	if r&223 != 84 {
		goto q
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if s == 0 {
		goto r
	}
	if s&223 != 69 {
		goto s
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if t == 0 {
		goto t
	}
	if t == 95 {
		goto d
	}
	f = t + 11112448
	g = 8820010
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = g
	d = w
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[76]))))
	if d == y {
		goto d
	}
	goto f
h:
	c = 8820004
	d = e
	goto a
i:
	f = n + 11112448
	g = 8820004
	goto b
j:
	c = 8820005
	d = e
	goto a
k:
	f = o + 11112448
	g = 8820005
	goto b
l:
	c = 8820006
	d = e
	goto a
m:
	f = p + 11112448
	g = 8820006
	goto b
n:
	c = 8820007
	d = e
	goto a
o:
	f = q + 11112448
	g = 8820007
	goto b
p:
	c = 8820008
	d = e
	goto a
q:
	f = r + 11112448
	g = 8820008
	goto b
r:
	c = 8820009
	d = e
	goto a
s:
	f = s + 11112448
	g = 8820009
	goto b
t:
	c = 8820010
	d = e
	goto a
g:
	m.StepsLeft = h
	return 0
}
func Fn13039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var d, j, e, t, f, u, Q, v, w, x, y, z, c, A, R, S int32
	var B, T, U, C, D, g, V, k, W, X, Y, l, n, Z, aa, E int32
	var F, ab, G, ac, H, ad, o, p, I, q, h, J, K, ae, af, r int32
	var L, N, i, ag, s, ah int32
	var O, P int64
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if e != 0 {
		goto d
	}
	c = d
	A = d
e:
	if c < 2 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c-1))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[76]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))))
	U = base.I32_rem_u_s(S*3^T<<2^c, int32(127))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[78]))))
	if C == 0 {
		goto b
	}
	D = C
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = D & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))))
	if c != V {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[80]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))))
	if B&223 != W {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if X != Y&223 {
		goto a
	}
	if c == 2 {
		goto g
	}
	l = l2 + 2
	n = k + 11113074
	O = base.I64_extend_i32_u(c) - 2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z != aa&223 {
		goto a
	}
	E = 1
	P = O - 1
	if base.B2i32(P == 0) == 0 {
		l = l + E
		n = n + E
		O = P
		goto h
	}
g:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))))
	G = ab
i:
	if A|base.B2i32(c == 0) != 0 {
		goto c
	}
	if G == 60 {
		o = j
		p = e
		I = d
		goto j
	}
c:
	ac = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(ac)
	H = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = j + H
	p = ad
	I = H
j:
	if p != 0 {
		goto k
	}
	i = o
l:
	if I != 0 {
		goto m
	}
	s = i
n:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
d:
	t = e
	f = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))))
	v = 0
	w = base.B2i32(u != 95) & base.B2i32(Q&6 == v)
	if w == v {
		goto p
	}
	z = f
q:
	if 245 < uint32((e-58)&255) {
		goto c
	}
	c = z
	A = w
	goto e
p:
	x = f + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l2+1)))))
	if y != 0 {
		t = y
		f = x
		goto o
	}
	z = x
	goto q
b:
	G = 60
	goto i
a:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[85]))))
	if F != 0 {
		D = F
		goto f
	}
	goto b
k:
	q = l2
	h = o
	J = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(J)
	K = h + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ae != 34 {
		goto s
	}
	af = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+K))) = uint8(af)
	r = h + 2
t:
	L = q + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N != 0 {
		q = L
		h = r
		J = N
		goto r
	}
	i = r
	goto l
s:
	r = K
	goto t
m:
	ag = 34
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(ag)
	s = i + 1
	goto n
}
func Fn13059(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, f, c, I, J, K, t, L, i, N, O, P, e, Q int32
	var j, p, q, u, v, R, S, w, T, U, V, W, k, x, y, z int32
	var l, r, A, X, Y, B, s, C, Z, D, aa, n, ab, E, F, G int32
	var ac, ad, ae int32
	var o, H int64
	_ = V
	g = 0
	h = m.G0
	d = h + -64
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f == g {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if J&64 != 0 {
		e = g
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn13029(m, K, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t == 0 {
		e = g
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn12876(m, c, 7877, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		e = g
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if O == 0 {
		goto g
	}
h:
	e = i
d:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Q {
		goto i
	}
j:
	if e == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if ad != e {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ae
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = i
	goto h
i:
	j = h + -60
	p = h + -20
	q = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = f + 12 + q*24
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e != 0 {
		goto l
	}
	w = c
m:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+83)))
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn12705(m, l0, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if k == 0 {
		goto c
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	H = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 7852
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y <= x {
		goto c
	}
	z = k + 8
	l = y
	r = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A != 0 {
		goto o
	}
	if l < 2 {
		goto e
	}
p:
	l = l - 1
	r = r + 16
	goto n
l:
	m.StepsLeft = b - 1
	Fn12877(m, c, v, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	w = S
	goto m
c:
	G = q + 1
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if G < ac {
		q = G
		goto k
	}
	goto j
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B <= 0 {
		goto c
	}
	s = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = z + s<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if Z&3 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if D == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = D
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa == ab {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if E != 0 {
		n = E
		goto s
	}
f:
	F = s + 1
	if F != B {
		s = F
		goto r
	}
	goto c
e:
	goto q
o:
	m.StepsLeft = b - 1
	X = Fn12414(m, h+-28, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
	if 1 < l {
		goto p
	}
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto f
}
func Fn13076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, o, C, D, p, E, g, q, j, F, e, G, H, I, J int32
	var r, K, L, h, s, N, i, k, t, u, f, O, P, Q, R, d int32
	var S, v, T, U, l, V, W, w, X, Y, x, Z, y, n, aa, z int32
	var ab, ac, ad, ae, A, af, ag int32
	var ah int64
	_, _ = H, af
	B = m.G0
	c = B - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if o == 44 {
		goto c
	}
	g = l2
	q = o
d:
	switch q&255 - 45 {
	case 0, 9:
		goto e
	default:
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F != 168 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7825
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7826
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(G)
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	r = Fn12451(m, l0, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if r != 0 {
		goto h
	}
i:
	h = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	if h < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = N + h&65535*12
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if uint32(k) < 66 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn12935(m, e)
	a = m.M
	b = m.StepsLeft
	if t&255 != k {
		goto j
	}
	u = 0
k:
	if u != 0 {
		goto a
	}
	if l5 != 0 {
		goto l
	}
	if 62 < uint32(h) {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ah & base.I64_rotl(int64(-2), base.I64_extend_i32_u(h))
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	Fn13076(m, l0, l1, C, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		g = p
		q = E
		goto d
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	H = Fn12414(m, c+4, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if J == 0 {
		goto a
	}
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if L != 7828 {
		goto a
	}
	goto i
j:
	u = t
	goto k
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn12235(m, 24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = Q
n:
	if d == 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	if e != 0 {
		goto o
	}
	l = 0
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+30)))
	if V&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(k)
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(base.B2i32(S&72 != 0))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn12876(m, l0, 7904, l0+84)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
m:
	m.StepsLeft = b - 1
	O = Fn12249(m, f, 24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	d = O
	goto n
o:
	v = 0
	m.StepsLeft = b - 1
	T = Fn12854(m, f, e, v, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	l = T
	goto p
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if W&4 != 0 {
		goto s
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	x = int32(uint32(Y) >> 4)
	if x != 0 {
		goto t
	}
	y = 0
u:
	n = y
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	m.StepsLeft = b - 1
	aa = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	m.StepsLeft = b - 1
	z = Fn12805(m, f, 36, c+4, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	m.StepsLeft = b - 1
	Fn12807(m, f, z, l)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto r
s:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	X = Fn24553(m, w)
	a = m.M
	b = m.StepsLeft
	n = X + w + 1
	goto v
t:
	Z = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[86])))
	y = Z
	goto u
}
func Fn13112(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, d, q, e, i, j, g, k, r, s, f, c, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, l, n int32
	_, _, _, _ = F, H, X, Z
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < h {
		goto h
	}
i:
	m.StepsLeft = b
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = q
	i = h * 48
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = e + 10
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if g&1 == 0 {
		f = g
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		f = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn12230(m, d, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	f = s
c:
	if f&48 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn13112(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f&16 != 0 {
		goto k
	}
	if c == 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(L) <= uint32(c) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(N) <= uint32(c) {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(P) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
a:
	l = 48
	n = i - l
	if n != 0 {
		e = e + l
		i = n
		goto j
	}
	goto i
b:
	m.StepsLeft = b
	return
k:
	if c == 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(u) <= uint32(c) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(v) <= uint32(c) {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(x) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto a
f:
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	if B != 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12229(m, d, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
m:
	w = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
n:
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 57636660
	G = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = G - D
	H = 57636696
	I = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = I - 1
	goto o
d:
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	if T != 0 {
		goto p
	}
q:
	ab = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if R == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12229(m, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
p:
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = 57636660
	Y = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = Y - V
	Z = 57636696
	aa = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = aa - 1
	goto q
}
func Fn13172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, v, w, c, r, o, s, x int64
	var y, d, e, i, z, A, t, g, B, C, D, E, u, j, k, F int32
	var l, G, H, I, J, K, L, N, O, P, Q, R, S, T, h, U int32
	var V, W, X int32
	var p, Y, Z, f, aa, n float64
	_, _, _, _ = E, I, O, Q
	q = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	if l1 == 2 {
		goto f
	}
	u = 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&-6148914691236517206 != 0 {
		goto c
	}
	if k&8 != 0 {
		goto h
	}
	if k&36 != 0 {
		goto i
	}
	if k&18 == 0 {
		f = float64(0)
		goto d
	}
	m.StepsLeft = b - 1
	Z = Fn12241(m, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = Z
d:
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = f
	if base.F64_gt(base.F64_abs(f), float64(4.503599627370496e+15)) == 0 {
		goto j
	}
	n = f
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if U&144 != 0 {
		goto l
	}
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(W)
e:
	if base.F64_ne(n, n) != 0 {
		goto c
	}
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(X)
	*(*float64)(unsafe.Add(a, uint32(h))) = n
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(i))%64)&-6148914691236517206 != 0 {
		goto c
	}
	if i&36 != 0 {
		goto m
	}
	if i&8 != 0 {
		goto n
	}
	if i&18 == 0 {
		c = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 0 {
		c = q
		goto b
	}
	A = m.G0
	t = 16
	g = A - t
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = b - 1
	E = Fn12408(m, B, g+8, C, D)
	a = m.M
	b = m.StepsLeft
	w = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + t
	c = w
b:
	r = 0
	if r < c {
		goto o
	}
	o = r
p:
	if 30 <= o {
		goto q
	}
	s = o
r:
	u = base.I32_wrap_i64(s)
	goto g
m:
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	c = v
	goto b
n:
	p = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(p, float64(-9.223372036854775e+18)) != 0 {
		goto s
	}
	if base.F64_gt(p, float64(9.223372036854775e+18)) != 0 {
		goto t
	}
	c = base.I64_trunc_sat_f64_s(p)
	goto b
s:
	c = int64(-9223372036854775807 - 1)
	goto b
t:
	c = 9223372036854775807
	goto b
o:
	o = c
	goto p
q:
	s = 30
	goto r
h:
	Y = *(*float64)(unsafe.Add(a, uint32(j)))
	f = Y
	goto d
i:
	x = *(*int64)(unsafe.Add(a, uint32(j)))
	f = base.F64_convert_i64_s(x)
	goto d
a:
	m.StepsLeft = b
	return
j:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	m.StepsLeft = b - 1
	l = Fn12254(m, 8662032, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	I = Fn12486(m, l, d+24)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, _consts[62]))
	if J != 0 {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(d)+24))
	n = aa
	goto k
u:
	m.StepsLeft = b - 1
	Fn12364(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
v:
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 57636660
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = P - L
	Q = 57636696
	R = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = R - 1
	goto w
l:
	m.StepsLeft = b - 1
	Fn12293(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13306(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, f, e, h, l, w, n, o, g, x, p, c, y, z, i int32
	var q, r, A, B, C, s, D, E, t, F, G, u, H, j, I, J int32
	var K, L, N, O, P, Q, R, S, k, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	_, _, _, _, _, _, _ = w, N, P, X, Z, ah, aj
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 1
	l = int32(uint32(e) >> (uint(h) % 32))
	w = base.B2i32(uint32(f) < uint32(e))
	if uint32(f) < uint32(e) {
		goto c
	}
	n = l - h
d:
	if uint32(f) < uint32(e) {
		goto e
	}
	o = l
f:
	g = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = x + g<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c != 0 {
		goto i
	}
	if g != n {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		s = 1
		g = (C - s) & (g + s)
		goto g
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = D - E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = F - G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t - u + 10
	m.StepsLeft = b - 1
	Fn13308(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if k != 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	if ad != 0 {
		goto n
	}
o:
	al = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	n = f & (e - h)
	goto d
e:
	o = 0
	goto f
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = z - 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn13311(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = A - 1
	goto q
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	if I != 0 {
		goto r
	}
s:
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
r:
	J = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 57636660
	O = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = O - K
	P = 57636696
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = Q - 1
	goto s
l:
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	if T != 0 {
		goto t
	}
u:
	ab = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
t:
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 57636660
	Y = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = Y - V
	Z = 57636696
	aa = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = aa - 1
	goto u
n:
	ae = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 57636660
	ai = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = ai - af
	aj = 57636696
	ak = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = ak - 1
	goto o
}
func Fn13333(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, u, b, j, e, v, k, w, x, y, z, A, l, B, C, D int32
	var E, d, F, G, H, I, J, n, K, L, f, N, O, P, o, Q int32
	var p, q, h, R, i, S, T, r, U, V, W int32
	var s, t, X int64
	g = 0
	s = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	j = b + 56
	base.MemoryFill(m, j, g, int32(48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	k = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 108
	m.StepsLeft = c - 1
	w = Fn728(m, v, 8620099, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if z == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	d = Fn5040(m, 1, 76)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = e - 36
	G = *(*int32)(unsafe.Add(a, uint32(e-68)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = 0
	m.StepsLeft = c - 1
	K = Fn12462(m, G, H+16, I, J|1, d, 8157, n, n)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4984(m, d)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn727(m, b+32)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn727(m, k)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = c - 1
	Fn727(m, b+32)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = c - 1
	Fn4523(m, l, 8772025, l)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn727(m, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = X
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	if base.I32_wrap_i64(t) == 57624496 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i != 0 {
		goto m
	}
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	r = e + -64
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	goto h
i:
	m.StepsLeft = c - 1
	o = Fn5017(m)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = d + 12
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	base.MemoryCopy(m, o, q, int32(156))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	goto n
}
func Fn13530(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, c, i, G, e, H, I, j, k, J, l, f, K, L, n int32
	var o, N, p, q, g, O, r, P, Q, s, R, t, S, h, u, T int32
	var U, V, W, X, Y, Z, aa, v, ab, ac, ad, ae, af, ag, w, x int32
	var y, z, A, B, C, D, E, ah int32
	d = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto g
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn708(m, e, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		w = e
		x = j
		goto d
	}
	l = k
i:
	f = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto j
	}
	n = 2
	m.StepsLeft = b - 1
	o = Fn708(m, f, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		w = f
		x = n
		goto d
	}
	p = o
k:
	q = 57637780
	if i == 2 {
		h = q
		goto b
	}
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	r = 3
	m.StepsLeft = b - 1
	P = Fn715(m, g, c+284, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	y = g
	z = r
	A = 1
o:
	B = A
	C = y
	D = z
	E = 9
p:
	m.StepsLeft = b - 1
	Fn691(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = 0
		C = d
		D = d
		E = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = w
	z = x
	A = 4
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[87])) = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	T = Fn13531(m, c+280, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn13531(m, c+276, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	v = Fn13487(m, Z, aa, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = v
	m.StepsLeft = b - 1
	ac = Fn13491(m, v, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b - 1
	Fn13476(m, c+280)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+276)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+272)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	goto e
f:
	if 0 <= t {
		h = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800524, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+284))
	t = R
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = q
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = s
	t = s
	goto f
q:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, c, i, G, e, H, I, j, k, J, l, f, K, L, n int32
	var o, N, p, q, g, O, r, P, Q, s, R, t, S, h, u, T int32
	var U, V, W, X, Y, Z, aa, v, ab, ac, ad, ae, af, ag, w, x int32
	var y, z, A, B, C, D, E, ah int32
	d = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto g
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn708(m, e, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		w = e
		x = j
		goto d
	}
	l = k
i:
	f = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto j
	}
	n = 2
	m.StepsLeft = b - 1
	o = Fn708(m, f, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		w = f
		x = n
		goto d
	}
	p = o
k:
	q = 57637780
	if i == 2 {
		h = q
		goto b
	}
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	r = 3
	m.StepsLeft = b - 1
	P = Fn715(m, g, c+284, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	y = g
	z = r
	A = 1
o:
	B = A
	C = y
	D = z
	E = 9
p:
	m.StepsLeft = b - 1
	Fn691(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = 0
		C = d
		D = d
		E = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = w
	z = x
	A = 4
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[87])) = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	T = Fn13531(m, c+280, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn13531(m, c+276, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	v = Fn13492(m, Z, aa, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = v
	m.StepsLeft = b - 1
	ac = Fn13491(m, v, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b - 1
	Fn13476(m, c+280)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+276)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+272)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	goto e
f:
	if 0 <= t {
		h = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800524, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+284))
	t = R
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = q
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = s
	t = s
	goto f
q:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, c, i, G, e, H, I, j, k, J, l, f, K, L, n int32
	var o, N, p, q, g, O, r, P, Q, s, R, t, S, h, u, T int32
	var U, V, W, X, Y, Z, aa, v, ab, ac, ad, ae, af, ag, w, x int32
	var y, z, A, B, C, D, E, ah int32
	d = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto g
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn708(m, e, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		w = e
		x = j
		goto d
	}
	l = k
i:
	f = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto j
	}
	n = 2
	m.StepsLeft = b - 1
	o = Fn708(m, f, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		w = f
		x = n
		goto d
	}
	p = o
k:
	q = 57637780
	if i == 2 {
		h = q
		goto b
	}
	g = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	r = 3
	m.StepsLeft = b - 1
	P = Fn715(m, g, c+284, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	y = g
	z = r
	A = 1
o:
	B = A
	C = y
	D = z
	E = 9
p:
	m.StepsLeft = b - 1
	Fn691(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = 0
		C = d
		D = d
		E = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = w
	z = x
	A = 4
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	goto k
b:
	*(*int32)(unsafe.Add(a, _consts[87])) = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	T = Fn13531(m, c+280, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn13531(m, c+276, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	v = Fn13493(m, Z, aa, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = v
	m.StepsLeft = b - 1
	ac = Fn13491(m, v, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b - 1
	Fn13476(m, c+280)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+276)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+272)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	goto e
f:
	if 0 <= t {
		h = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800524, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+284))
	t = R
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = q
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = s
	t = s
	goto f
q:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13542(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, c, l, K, e, L, N, n, o, O, f, g, P, Q, p int32
	var q, R, h, r, i, S, s, T, U, t, V, u, W, j, v, w int32
	var X, k, x, Y, Z, aa, y, ab, z, ac, ad, ae, af, ag, ah, ai int32
	var aj, A, B, C, D, E, F, G, H, I, ak int32
	d = 0
	J = m.G0
	c = J - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto g
	}
	e = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto h
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, e, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o == 0 {
		A = e
		B = n
		goto d
	}
	f = o
i:
	g = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto j
	}
	p = 2
	m.StepsLeft = b - 1
	q = Fn708(m, g, p)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	h = q
k:
	r = 57637780
	if l == 2 {
		j = r
		goto b
	}
	i = l0 + 80
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch S - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	T = Fn715(m, i, c+284, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto n
	}
	C = i
	D = s
	E = 1
o:
	F = E
	G = C
	H = D
	I = 9
p:
	m.StepsLeft = b - 1
	Fn691(m, I, H, 0, F, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		F = 0
		G = d
		H = d
		I = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	C = A
	D = B
	E = 4
	goto o
h:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Q
	goto k
b:
	v = 16
	*(*int32)(unsafe.Add(a, _consts[87])) = c + v
	w = f + v
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = 0
	m.StepsLeft = b - 1
	Y = Fn13510(m, c+280, w, w+X, k, x, x)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto q
	}
	y = h + 16
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = 0
	m.StepsLeft = b - 1
	ac = Fn13510(m, c+276, y, y+ab, k, z, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ah = Fn13485(m, af, ag, k, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
c:
	m.StepsLeft = b - 1
	Fn13476(m, c+280)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+276)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	goto e
f:
	if 0 <= u {
		j = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800524, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = V
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	j = r
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, R, c, p, A, S, q, T, U, B, C, V, D, r, s, W int32
	var X, E, Y, Z, F, k, d, aa, t, l, ab, G, H, u, v, I int32
	var J, ac, ad, K, n, L, o, N, ae, af, w, ag, O, f, g, h int32
	var i, j, ah, x, P, Q, ai, y, z, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av int32
	e = 0
	R = m.G0
	c = R - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-4) <= 4294967292 {
		goto j
	}
	q = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto k
	}
	B = 1
	m.StepsLeft = b - 1
	C = Fn708(m, q, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto f
	}
	f = 9
	g = B
	h = q
	i = e
	j = 4
b:
	m.StepsLeft = b - 1
	Fn691(m, f, g, i, j, h)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	m.G0 = c + 272
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[87])) = c
	z = *(*int32)(unsafe.Add(a, _consts[88]))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c+260))) = z
	m.StepsLeft = b - 1
	ak = Fn13531(m, c+264, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+264))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+268))
	m.StepsLeft = b - 1
	ap = Fn13514(m, an, ao, y, c+260)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+260))
	m.StepsLeft = b - 1
	as = Fn13491(m, ar, ap)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
h:
	m.StepsLeft = b - 1
	Fn13476(m, c+264)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+260)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	goto g
d:
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(x-P)))
	if uint32(Q-1) < uint32(P) {
		y = Q
		goto c
	}
	m.StepsLeft = b - 1
	Fn698(m, 3, 8721315, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
j:
	A = 1
	m.StepsLeft = b - 1
	Fn690(m, A, 3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		f = A
		g = e
		h = e
		i = e
		j = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	r = 1
	if p == r {
		y = r
		goto c
	}
	s = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto m
	}
	E = 2
	m.StepsLeft = b - 1
	Y = Fn715(m, s, c+268, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto i
	}
	F = 0
	f = 9
	g = E
	h = s
	i = F
	j = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	D = U
	goto f
i:
	if p != 3 {
		y = r
		goto c
	}
	k = l0 + 80
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 8 {
		goto n
	}
	w = d
o:
	if w == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = 3
	f = O
	g = O
	h = k
	i = ag + 16
	j = 0
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = X
	goto i
n:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		x = t
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if l == d {
		x = t
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ab&1 != 0 {
		goto q
	}
	K = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(n == d)
	if n == d {
		o = L
		goto e
	}
	if n != 0 {
		K = n
		goto r
	}
	o = L
e:
	N = o
s:
	if N != 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, _consts[89]))
	w = af
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if G == 0 {
		goto u
	}
	H = G + 1
	u = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = H - 1
	I = 0
	J = base.B2i32(v != I)
	if v == I {
		o = J
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+u)))
	if ad != d {
		H = v
		u = u + 4
		goto v
	}
	o = J
	goto e
u:
	N = 0
	goto s
t:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	x = ae
	goto d
p:
	f = 9
	g = 3
	h = k
	i = 0
	j = 18
	goto b
l:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn13874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, x, y, z, A, c, h, B, C, D, E, F, e, G, H int32
	var n, I, i, J, o, K, L, N, O, p, P, Q, f, R, S, T int32
	var U, V, g, q, j, W, r, s, X, t, Y, u, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, k, ai, aj, v, d int32
	_ = W
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l)+28))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto f
	}
	m.StepsLeft = b - 1
	ai = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto g
	}
	v = c
h:
	d = v
b:
	m.StepsLeft = b
	return d
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h != 0 {
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if X == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	ac = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	ae = Fn13817(m, l0, 10640976, 3)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		d = l2
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, ag, c, 45)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = c
d:
	c = k + 1
	goto e
i:
	if h != 13 {
		goto k
	}
	f = c + 1
	if uint32(l2) <= uint32(f) {
		goto l
	}
	m.StepsLeft = b - 1
	T = Fn13818(m, l0, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		d = l2
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = 10
	*(*uint8)(unsafe.Add(a, uint32(V-1))) = uint8(g)
	q = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	W = base.B2i32(j == g)
	if j == g {
		goto m
	}
	r = f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = r
	if j == g {
		goto o
	}
	s = c
p:
	k = s
	goto d
k:
	switch h - 38 {
	case 0:
	case 1:
		goto q
	default:
		k = c
		goto d
	}
	p = c + 1
	m.StepsLeft = b - 1
	P = Fn13818(m, l0, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8602
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8619
	m.StepsLeft = b
	return p
q:
	m.StepsLeft = b - 1
	B = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = l2
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)+28))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(F)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = G - H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	i = Fn2410(m, I, n+1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	if i == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		goto s
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(L+N))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8620
	m.StepsLeft = b
	return c + 1
a:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, i, K, o)
	goto t
l:
	m.StepsLeft = b - 1
	R = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8602
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8566
	m.StepsLeft = b
	return f
m:
	r = q
	goto n
o:
	s = f
	goto p
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if Z != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, aa, t, 16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return l2
u:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	goto v
g:
	v = l2
	goto h
}
func Fn13885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, x, y, z, p, A, B, e, C, D, E, F, G, g int32
	var q, i, H, r, s, I, J, K, j, L, N, O, t, P, Q, R int32
	var S, h, T, U, V, W, X, k, Y, Z, aa, u, ab, ac, l, ad int32
	var ae, v, af, ag, ah, ai, aj, n, ak, al, w, d int32
	_ = H
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto f
	}
	m.StepsLeft = b - 1
	ak = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto g
	}
	w = c
h:
	d = w
b:
	m.StepsLeft = b
	return d
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	I = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		d = l2
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if K == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	ag = Fn13817(m, l0, 10640976, 3)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = l2
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, ai, c, 45)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = c
c:
	c = n + 1
	goto e
i:
	if f != 13 {
		goto k
	}
	e = c + 1
	if uint32(l2) <= uint32(e) {
		goto l
	}
	m.StepsLeft = b - 1
	E = Fn13818(m, l0, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = l2
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = 10
	*(*uint8)(unsafe.Add(a, uint32(G-1))) = uint8(g)
	q = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	H = base.B2i32(i == g)
	if i == g {
		goto m
	}
	r = e
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = r
	if i == g {
		goto o
	}
	s = c
p:
	n = s
	goto c
k:
	if f != 38 {
		goto q
	}
	p = c + 1
	m.StepsLeft = b - 1
	A = Fn13818(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8623
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8590
	m.StepsLeft = b
	return p
q:
	if f != 60 {
		n = c
		goto c
	}
	o = c + 1
	m.StepsLeft = b - 1
	x = Fn13818(m, l0, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = l2
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8624
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	C = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8623
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8566
	m.StepsLeft = b
	return e
m:
	r = q
	goto n
o:
	s = e
	goto p
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto r
	}
	t = j
s:
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = S
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if T == U {
		v = h
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if V&16 == 0 {
		goto t
	}
	k = h
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if Y&1 != 0 {
		goto v
	}
	u = k
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	if l != 0 {
		v = l
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ae != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
r:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = O
	goto s
d:
	base.MemoryFill(m, v, int32(0), int32(48))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	m.StepsLeft = b
	return l2
t:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = X
	goto u
v:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = aa
	goto w
g:
	w = l2
	goto h
}
func Fn14196(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, A, B, C, D, o, E, F, p, q, G, r, H, j int32
	var I, e, J, s, K, L, N, O, t, g, P, Q, R, u, S, T int32
	var v, U, V, w, W, x, X, Y, Z, aa, ab, ac, ad, ae, k, af int32
	var ag, ah, i, ai, y, aj, ak, al, h, l, z, am, n, an, ao int32
	f = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -36
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -32
	m.StepsLeft = b - 1
	B = Fn728(m, A, 8527705, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	o = 0
	m.StepsLeft = b - 1
	E = Fn24862(m, D, o, o)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if q != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	x = Fn5433(m, p, d+-20)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if Y != 0 {
		goto i
	}
	k = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	ag = Fn5464(m, k, k, af, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
j:
	if i == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if y != 0 {
		goto l
	}
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = al - 16
	l = 0
	if h == l {
		n = l
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == 0 {
		n = l
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	n = am
d:
	if n != 0 {
		goto n
	}
e:
	m.StepsLeft = b - 1
	Fn6233(m, h, i, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn13622(m, 5, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	r = Fn14714(m, p, d+-16, d+-20, q, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if r != 0 {
		g = 0
		goto c
	}
	j = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	e = Fn5464(m, j, j, I, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if s == 0 {
		g = e
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	L = Fn14717(m, e, s, d+-24, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = 1
	if uint32(t) < uint32(O-t) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = L
f:
	g = e
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if u != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if v == 0 {
		i = g
		goto j
	}
	if g != 0 {
		goto q
	}
	w = v
r:
	m.StepsLeft = b - 1
	Fn13622(m, w, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn5445(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = V
	goto r
i:
	Z = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13622(m, 14, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn5510(m, i, aj, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn6237(m, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14305(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, D, h, E, p, q, i, j, r, g, f, s, t, u, v, w int32
	var k, F, l, G, H, I, J, b, d, n, x, K, L, N, O, P int32
	var e, y, z, A, B, Q, C, R, S int32
	o = 0
	if l0 == o {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = c - 1
	h = m.T0[D].(func(*base.Module, int32) int32)(m, 1000)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if h != 0 {
		goto d
	}
	C = o
e:
	m.StepsLeft = c
	return C
c:
	m.StepsLeft = c
	return 0
f:
	R = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = c - 1
	m.T0[R].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		m.StepsLeft = c
		return 0
	}
b:
	m.StepsLeft = c
	return 0
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		goto g
	}
	q = base.B2i32(uint32(l1-1) < 2)
	i = l0
	j = h
	r = p
	g = h
	f = 1000
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = j - g
	if f-10 < s {
		goto i
	}
	b = j
	d = r
	n = g
	x = f
j:
	if q|base.B2i32(d != 60) == 0 {
		goto k
	}
	if base.B2i32(l1 != 3)|base.B2i32(d != 62) == 0 {
		goto l
	}
	if q|base.B2i32(d != 38) == 0 {
		goto m
	}
	if l1|base.B2i32(d != 34) == 0 {
		goto n
	}
	if l1|base.B2i32(d != 9) == 0 {
		goto o
	}
	if l1|base.B2i32(d != 10) == 0 {
		goto p
	}
	if d == 13 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	e = b + 1
a:
	y = i + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z != 0 {
		i = y
		j = e
		r = z
		g = n
		f = x
		goto h
	}
	A = e
	B = n
r:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Q)
	C = B
	goto e
g:
	A = h
	B = h
	goto r
i:
	if 0 < f {
		goto s
	}
	k = 1
t:
	F = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = c - 1
	l = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if l == 0 {
		goto u
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b = s + l
	d = J
	n = l
	x = k
	goto j
s:
	if 999999999 < uint32(f) {
		goto f
	}
	t = 1000000000
	u = 1
	v = int32(uint32(f+u) >> (uint(u) % 32))
	if uint32(t-v) < uint32(f) {
		goto v
	}
	w = v + f
w:
	k = w
	goto t
v:
	w = t
	goto w
u:
	H = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	m.StepsLeft = c
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 997485606
	e = b + 4
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 997484326
	e = b + 4
	goto a
m:
	K = 59
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b))) = 1886216486
	e = b + 5
	goto a
n:
	L = 15220
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b))) = 1869967654
	e = b + 6
	goto a
o:
	N = 59
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b))) = 964174630
	e = b + 5
	goto a
p:
	O = 59
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b))) = 1098392358
	e = b + 5
	goto a
q:
	P = 59
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b))) = 1148724006
	e = b + 5
	goto a
}
func Fn14749(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, R, c, S, l, u, g, v, w, e, j, n, T, U, x, o int32
	var y, p, V, W, z, A, h, k, X, B, i, q, C, Y, D, f int32
	var d, E, F, G, H, Z, I, J, aa, ab int32
	var K, L, ac, N, ad, ae, af, ag, ah, r, ai, O, P, Q, aj, ak int64
	var al, am, an, ao, ap, s int64
	t = 0
	R = m.G0
	c = R - 48
	m.G0 = c
	K = 10000000
	L = base.I64_div_s(l1, K)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_wrap_i64(l1-L*K) * 100
	ac = base.I64_div_s(l1, int64(600000000))
	N = 60
	ad = base.I64_rem_s(ac, N)
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(ad)
	ae = base.I64_rem_s(L, N)
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(ae)
	af = base.I64_div_s(l1, int64(36000000000))
	S = base.I32_rem_s(base.I32_wrap_i64(af), int32(24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	ag = base.I64_div_s(l1, int64(315360000000000))
	if l1 <= 2648708639999999999 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	l = 1601
	u = base.I32_wrap_i64(ag)
	g = u + l
	if g <= l {
		goto g
	}
	v = g
h:
	w = 1601
	e = t
	j = w
	n = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != v-w {
		goto j
	}
	p = 0
	V = base.I32_rem_s(g, int32(400))
	W = base.I32_rem_s(g, int32(100))
	z = base.B2i32(g&3 == p) & (base.B2i32(V == p) | base.B2i32(W != p))
	ah = base.I64_div_s(l1, int64(864000000000))
	A = base.I32_wrap_i64(ah) - n + 1
	h = -4
	k = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 44 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	B = X + z&base.B2i32(h == 0)
	if k < B {
		goto a
	}
	h = h + 4
	k = k - B
	goto k
g:
	v = l
	goto h
j:
	T = base.I32_div_u_s(j, int32(400))
	U = base.I32_div_u_s(j, int32(100))
	if (e+1601)&3 != 0 {
		o = 365
		goto b
	}
	if e != U*100-1601 {
		o = 366
		goto b
	}
	if T*400-1601 == e {
		goto l
	}
	x = 365
m:
	o = x
b:
	y = 1
	e = e + y
	j = j + y
	n = n + o
	goto i
l:
	x = 366
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	i = 0
	q = 11344288
	C = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 12 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	D = C - Y - z&base.B2i32(i == 1)
	if D <= 0 {
		goto c
	}
	i = i + 1
	q = q + 4
	C = D
	goto o
a:
	goto n
p:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 57399916
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u - 299
	f = m.G0
	d = f + -64
	m.G0 = d
	m.StepsLeft = b - 1
	ai = Fn24420(m, c)
	a = m.M
	b = m.StepsLeft
	E = f + -16
	F = f + -12
	G = f + -52
	H = f + -8
	m.StepsLeft = b - 1
	Fn24416(m, E, F, G, H)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+52))
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if J != aa {
		goto q
	}
	O = r
r:
	if 0 <= J {
		goto s
	}
	P = 0
t:
	Q = ai - (P + base.I64_extend_i32_s(I))
	m.StepsLeft = b - 1
	Fn24416(m, E, F, G, H)
	a = m.M
	b = m.StepsLeft
	aj = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	m.StepsLeft = b - 1
	ab = Fn24415(m, Q+aj, f+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 61
	s = -1
v:
	m.G0 = d - -64
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	if s != -1 {
		goto f
	}
	goto e
c:
	goto p
q:
	O = base.I64_extend_i32_s(Z - I)
	goto r
s:
	P = O
	goto t
u:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	s = Q
	goto v
}
func Fn15120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, u, v, V, W, d, X, w, x, Y, k, y, Z, c, aa, z int32
	var A, B, g, C, h, i, ab, l, ac, D, ad, E, ae, n, F, G int32
	var o, p, H, af, I, J, K, ag, L, e, f, N, O, ah, P, ai int32
	var aj, ak, Q, q, R, S, r, s, T, al, U, t int32
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if u == j {
		goto d
	}
	d = u
e:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k) < uint32(l1) {
		goto h
	}
	c = l1
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if aa != 0 {
		goto j
	}
	if c == 0 {
		goto a
	}
	K = c & 3
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if 4 <= uint32(c) {
		goto k
	}
	R = L
	S = j
l:
	r = R + 8
	s = l2 + S<<2
	T = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	U = T - 1
	if U != 0 {
		r = r + 24
		s = s + 4
		T = U
		goto m
	}
a:
	t = 0
b:
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	v = Fn15116(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if v != 0 {
		t = v
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	d = W
	goto e
c:
	m.StepsLeft = b
	return 0
f:
	w = 0
	m.StepsLeft = b - 1
	x = Fn15114(m, l0, w, w, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if x != 0 {
		t = x
		goto b
	}
	goto g
h:
	y = (l1 - k) << 2
	if y != 0 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	c = Z
	goto i
n:
	base.MemoryFill(m, l2+k<<2, int32(0), y)
	goto o
j:
	if c == 0 {
		goto a
	}
	z = c & 3
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = 0
	if 4 <= uint32(c) {
		goto p
	}
	F = B
q:
	G = F << 2
	o = A + G
	p = G + l2
	H = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	I = 4
	J = H - 1
	if J != 0 {
		o = o + I
		p = p + I
		H = J
		goto r
	}
	goto a
p:
	g = 0
	C = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + l2
	i = g + A
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	l = 4
	ac = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(h+l))) = ac
	D = 8
	ad = *(*int32)(unsafe.Add(a, uint32(i+D)))
	*(*int32)(unsafe.Add(a, uint32(h+D))) = ad
	E = 12
	ae = *(*int32)(unsafe.Add(a, uint32(i+E)))
	*(*int32)(unsafe.Add(a, uint32(h+E))) = ae
	n = C + l
	if c&-4 != n {
		g = g + 16
		C = n
		goto s
	}
	if z == 0 {
		goto a
	}
	F = n
	goto q
k:
	e = L
	f = l2
	N = j
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 8
	ah = *(*int32)(unsafe.Add(a, uint32(e+O)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	P = 4
	ai = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(f+P))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e+56)))
	*(*int32)(unsafe.Add(a, uint32(f+O))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e+80)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ak
	Q = e + 96
	q = N + P
	if c&-4 != q {
		e = Q
		f = f + 16
		N = q
		goto t
	}
	if K == 0 {
		goto a
	}
	R = Q
	S = q
	goto l
}
func Fn15807(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, J, s, h, t, K, u, v, w, x, y, c, i, j, z int32
	var L, N, k, O, P, Q, R, S, T, A, l, n, o, B, U, e int32
	var V, W, X, Y, C, D, p, q, E, Z, aa, ab, F, G, H, f int32
	var ac, ad, ae, af, ag, I, d int32
	g = 0
	if l0 == g {
		d = g
		goto b
	}
	r = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if J == r {
		d = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	t = Fn5045(m, h, 4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = t
	u = 0
	if t == u {
		d = u
		goto b
	}
	v = l0 + 2064
	w = l0 + 1040
	x = l0 + 16
	y = l0 + 6200
	c = g
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == h {
		goto d
	}
	k = c << 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(k+O)))
	m.StepsLeft = b - 1
	Q = Fn5044(m, s<<2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(S+k))) = Q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	A = *(*int32)(unsafe.Add(a, uint32(T+k)))
	if A != 0 {
		goto e
	}
	p = 0
	q = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if q == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p+E)))
	m.StepsLeft = b - 1
	Fn4984(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = p + 4
	q = q - 1
	goto f
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4984(m, E)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = I
	d = I
	goto b
h:
	m.StepsLeft = b - 1
	Fn4984(m, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = 4294967296
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if H < F {
		d = G
		goto b
	}
	f = H << 2 & 1020
	ac = *(*int32)(unsafe.Add(a, uint32(x+f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+y)))
	ae = *(*int32)(unsafe.Add(a, uint32(f+w)))
	af = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))) = ac<<16 + ad<<24 + ae<<8 + af
	m.StepsLeft = b
	return 1
d:
	i = 0
	j = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+z)))
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = i + 4
	j = j - 1
	goto i
e:
	l = s
	n = P
	o = A
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		c = c + 1
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if B != U {
		goto k
	}
	C = 2130706432
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	D = 1
	l = l - D
	n = n + D
	o = o + 4
	goto j
k:
	e = B << 2
	V = *(*int32)(unsafe.Add(a, uint32(x+e)))
	W = *(*int32)(unsafe.Add(a, uint32(e+y)))
	X = *(*int32)(unsafe.Add(a, uint32(e+w)))
	Y = *(*int32)(unsafe.Add(a, uint32(e+v)))
	C = V<<16 + W<<24 + X<<8 + Y
	goto l
}
func Fn15915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, l, r, s, d, f, g, t, n, o, p, u, y, h, q, z int32
	var v, A, B, w, C, D, i, j, k, x, e int32
	b = l2
	if uint32(b) <= 127 {
		goto e
	}
	if uint32(b-160) < 88 {
		goto f
	}
	if b == 402 {
		goto g
	}
	if b&-32 == 704 {
		goto h
	}
	if uint32(b-1456) < 72 {
		goto i
	}
	if uint32(b-8200) < 56 {
		goto j
	}
	switch b - 8362 {
	case 0:
		e = 164
		goto a
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	if b == 8482 {
		goto m
	}
k:
	l = -1
	if 49 < uint32(b-64285) {
		i = l
		goto c
	}
	r = 64313
	s = 16
	if b == r {
		h = s
		goto d
	}
	d = s
	f = 33
	g = 0
	t = r
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(b) < uint32(t) {
		goto o
	}
	if d == g {
		goto p
	}
	n = f
	o = d
q:
	p = int32(uint32(n+o) >> 1)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[95]))))
	if b != u {
		d = p
		f = n
		g = o
		t = u
		goto n
	}
	h = p
d:
	q = h << 3
	z = int32(*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[96]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[97]))))
	if uint32(h-6) <= 4294967293 {
		goto r
	}
	if uint32(l3) < 3 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(v)
	w = int32(*(*int16)(unsafe.Add(a, uint32(q)+uint32(_consts[98]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(w>>8)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_extend8_s(w))+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(D)
	i = 3
c:
	m.StepsLeft = c
	return i
e:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b)
	m.StepsLeft = c
	return 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
	m.StepsLeft = c
	return 1
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+k+j))))
	if x != 0 {
		e = x
		goto a
	}
	m.StepsLeft = c
	return -1
f:
	j = -160
	k = 22277072
	goto b
g:
	e = 131
	goto a
h:
	j = -704
	k = 22291312
	goto b
i:
	j = -1456
	k = 22277168
	goto b
j:
	j = -8200
	k = 22277248
	goto b
m:
	e = 153
	goto a
l:
	e = 128
	goto a
p:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[95]))))
	if b != y {
		i = l
		goto c
	}
	h = f
	goto d
o:
	if g != d {
		n = d
		o = g
		goto q
	}
	i = l
	goto c
r:
	if !(uint32(l3) < 2) {
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(v)
		A = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[98]))))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[99]))))
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(B)
		m.StepsLeft = c
		return 2
	}
	m.StepsLeft = c
	return -2
s:
	m.StepsLeft = c
	return -2
}
func Fn15921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, t, u, d, e, v, f, l, w, x, g, i, j, y, n, o int32
	var p, z, A, q, r, k, B, C, s, D, h int32
	a = l2
	if uint32(a) <= 127 {
		goto g
	}
	t = a & -32
	if t == 160 {
		goto h
	}
	if uint32(a-192) < 88 {
		goto i
	}
	if uint32(a-336) < 104 {
		goto j
	}
	if t == 704 {
		goto k
	}
	u = 22280176
	if uint32(a-768) < 40 {
		d = -768
		e = u
		goto a
	}
	if a&-2 == 832 {
		goto l
	}
	if uint32(a-8208) < 48 {
		goto m
	}
	switch a - 8363 {
	case 0:
		f = 254
		goto b
	case 1:
		goto n
	default:
	}
	if a != 8482 {
		goto d
	}
	f = 153
b:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(f)
	m.StepsLeft = c
	return 1
g:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	m.StepsLeft = c
	return 1
d:
	l = -1
	if 7994 < uint32(a-180) {
		h = l
		goto c
	}
	w = 7807
	x = 100
	if a == w {
		q = x
		goto e
	}
	g = x
	i = 0
	j = 200
	y = w
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(a) < uint32(y) {
		goto p
	}
	if g == i {
		goto q
	}
	n = g
	o = j
r:
	p = int32(uint32(n+o) >> 1)
	z = int32(*(*uint16)(unsafe.Add(b, uint32(p<<2)+uint32(_consts[100]))))
	if a != z {
		g = p
		i = n
		j = o
		y = z
		goto o
	}
	q = p
e:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[101]))))
	k = r & 4095
	if uint32(k) <= 255 {
		goto s
	}
	if uint32(k) <= 279 {
		goto t
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[102]))))
	s = C
f:
	if uint32(l3) < 2 {
		h = -2
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(s)
	D = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_extend16_s(r)>>12)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(D)
	h = 2
c:
	m.StepsLeft = c
	return h
h:
	f = a
	goto b
a:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a+e+d))))
	if v == 0 {
		goto d
	}
	f = v
	goto b
i:
	d = -192
	e = 22279968
	goto a
j:
	d = -336
	e = 22280064
	goto a
k:
	d = -704
	e = 22291312
	goto a
l:
	d = -832
	e = u
	goto a
m:
	d = -8208
	e = 22292880
	goto a
n:
	f = 128
	goto b
q:
	A = int32(*(*uint16)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[100]))))
	if a != A {
		h = l
		goto c
	}
	q = j
	goto e
p:
	if g != i {
		n = i
		o = g
		goto r
	}
	h = l
	goto c
s:
	s = r
	goto f
t:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[104]))))
	s = B
	goto f
}
func Fn16215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, z, c, o, A, B, p, q, C, D, E, F, l, G, H, h int32
	var I, g, J, r, s, K, t, L, N, u, O, P, v, i, Q, w int32
	var f, R, S, T, x, U, V, j, W, X, y, n, Y, Z, aa, ab int32
	var ac, k, ad, d int32
	_, _, _ = A, C, aa
	e = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+788))
	switch o {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
	p = 1
	q = o - p
	*(*int32)(unsafe.Add(b, uint32(l0)+788)) = q
	if q != p {
		goto d
	}
	m.StepsLeft = a - 1
	C = Fn16176(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8714646)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(F) < uint32(l2) {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	h = Fn16118(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	if l2 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = h
	g = h
l:
	m.StepsLeft = a - 1
	Fn16169(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	s = 768
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if K&32 != 0 {
		goto m
	}
	t = base.B2i32(r&2048 == 0)
n:
	if t == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	N = Fn2140(m, L, g, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = N
f:
	u = 0
	m.StepsLeft = a - 1
	O = Fn16176(m, l0, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = e
		goto b
	}
	v = 8741888
	if l2 == 0 {
		k = v
		goto c
	}
	i = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(i+g))))
	if Q == 0 {
		f = i
		goto p
	}
	w = i + 1
	if l2 != w {
		i = w
		goto o
	}
	f = l2
p:
	if uint32(f-80) < 4294967217 {
		k = v
		goto c
	}
	if uint32(l2) < uint32(f+3) {
		goto q
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(f+g)+1)))
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = -1
	x = f + 2
	m.StepsLeft = a - 1
	U = Fn16203(m, l0, l2, x, c+28)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 1 {
		goto s
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	k = X
c:
	m.StepsLeft = a - 1
	Fn16131(m, l0, k)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = e
	goto b
g:
	m.StepsLeft = a - 1
	A = Fn16176(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	aa = Fn16176(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8395762)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = e
	goto b
h:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(l2) <= uint32(G) {
		g = l
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn16115(m, l0, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	base.MemoryFill(m, h, int32(0), l2)
	goto k
m:
	t = base.B2i32(r&s != s)
	goto n
q:
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8766531)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = e
	goto b
r:
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8691424)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = e
	goto b
t:
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(x+(j+y)))) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j + f + 2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	m.StepsLeft = a - 1
	Y = Fn16140(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		k = 8395762
		goto c
	}
	d = 3
	goto b
s:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if j != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8466292)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn16438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, L, c, N, v, O, k, e, P, Q, l, R, w, x, p, q int32
	var y, z, S, T, A, n, B, o, C, U, r, D, V, s, W, X int32
	var E, Y, Z, t, aa, ab, F, ac, ad, u, G, ae, af, ag, ah, f int32
	var g, h, i, j, ai, H, aj, I, ak, J, al, am, an, K int32
	d = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 4 {
		goto i
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto j
	}
	r = e
k:
	D = 1
	if r == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = 0
	g = D
	h = k
	i = V + 16
	j = 3
b:
	m.StepsLeft = b - 1
	Fn691(m, j, g, i, f, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 256 <= uint32(H) {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 256 <= uint32(I) {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 256 <= uint32(J) {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(am-40)))
	m.StepsLeft = b - 1
	K = Fn15769(m, an, H, I, J, 0)
	a = m.M
	b = m.StepsLeft
	if K < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto c
i:
	v = 4
	m.StepsLeft = b - 1
	Fn690(m, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 0
		g = d
		h = d
		i = d
		j = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	s = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto q
	}
	E = 2
	m.StepsLeft = b - 1
	Y = Fn715(m, s, c+44, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	f = 0
	g = E
	h = s
	i = d
	j = 9
	goto b
j:
	if e == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == e {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if R&1 != 0 {
		goto r
	}
	A = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(n == e)
	if n == e {
		o = B
		goto e
	}
	if n != 0 {
		A = n
		goto s
	}
	o = B
e:
	C = o
t:
	if C != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[105]))
	r = U
	goto k
r:
	w = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if w == 0 {
		goto u
	}
	x = w + 1
	p = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = x - 1
	y = 0
	z = base.B2i32(q != y)
	if q == y {
		o = z
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+p)))
	if T != e {
		x = q
		p = p + 4
		goto v
	}
	o = z
	goto e
u:
	C = 0
	goto t
l:
	f = 18
	g = D
	h = k
	i = d
	j = 9
	goto b
g:
	t = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 4 {
		goto w
	}
	F = 3
	m.StepsLeft = b - 1
	ac = Fn715(m, t, c+40, F)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	f = 0
	g = F
	h = t
	i = d
	j = 9
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	goto g
h:
	u = l0 + 96
	G = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ae == G {
		goto x
	}
	m.StepsLeft = b - 1
	ag = Fn715(m, u, c+36, 4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto f
	}
	f = 0
	g = G
	h = u
	i = d
	j = 9
	goto b
w:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	goto h
x:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn698(m, 2, 8988614, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 255
	m.StepsLeft = b - 1
	Fn698(m, 3, 8988614, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 255
	m.StepsLeft = b - 1
	Fn698(m, 4, 8988614, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn16726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var f, s, g, t, h, i, W, l, X, u, Y, v, Z, n, w, x int32
	var o, p, y, aa, z, A, B, C, j, q, d, c, e, D, ab, ac int32
	var ad, E, F, G, ae, af, H, I, J, ag, ah, K, L, N, ai, aj int32
	var O, P, r, Q, k, R, S, ak, al, T, U, V int32
	_ = ad
	f = 0
	if l2 <= f {
		goto a
	}
	s = l2 & 3
	if 4 <= uint32(l2) {
		goto c
	}
	w = f
d:
	x = w << 2
	o = l1 + x
	p = l0 + x
	y = s
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	z = 4
	A = y - 1
	if A != 0 {
		o = o + z
		p = p + z
		y = A
		goto e
	}
a:
	if 2 <= l3 {
		goto f
	}
g:
	m.StepsLeft = b
	return
c:
	g = f
	t = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l0 + g
	i = l1 + g
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	l = 4
	X = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(h+l))) = X
	u = 8
	Y = *(*int32)(unsafe.Add(a, uint32(i+u)))
	*(*int32)(unsafe.Add(a, uint32(h+u))) = Y
	v = 12
	Z = *(*int32)(unsafe.Add(a, uint32(i+v)))
	*(*int32)(unsafe.Add(a, uint32(h+v))) = Z
	n = t + l
	if l2&2147483644 != n {
		g = g + 16
		t = n
		goto h
	}
	if s == 0 {
		goto a
	}
	w = n
	goto d
f:
	B = l2 & 3
	C = l2 << 2
	j = l1 + C
	q = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 <= 0 {
		goto b
	}
	d = l4 ^ q - 1
	if uint32(l2) < 4 {
		goto j
	}
	c = l0
	e = j
	D = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(d < 0)
	if d < 0 {
		goto l
	}
	E = ac
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = 4
	G = c + F
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = *(*int32)(unsafe.Add(a, uint32(e+F)))
	if d < 0 {
		goto n
	}
	H = ae
o:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = 8
	J = c + I
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	ah = *(*int32)(unsafe.Add(a, uint32(e+I)))
	if d < 0 {
		goto p
	}
	K = ag
q:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = 12
	N = c + L
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+L)))
	if d < 0 {
		goto r
	}
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 16
	r = D - 4
	if 0-l2&2147483644 != r {
		c = c + P
		e = e + P
		D = r
		goto k
	}
	if B == 0 {
		goto b
	}
	Q = 0 - r
t:
	k = Q << 2
	R = B
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = l0 + k
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	al = *(*int32)(unsafe.Add(a, uint32(j+k)))
	if d < 0 {
		goto v
	}
	T = ak
w:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = R - 1
	if U != 0 {
		k = k + 4
		R = U
		goto u
	}
b:
	V = q + 1
	if V != l3 {
		j = j + C
		q = V
		goto i
	}
	goto g
j:
	Q = 0
	goto t
l:
	E = ab
	goto m
n:
	H = af
	goto o
p:
	K = ah
	goto q
r:
	O = aj
	goto s
v:
	T = al
	goto w
}
func Fn16771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, T, c, f, p, U, d, V, W, X, y, q, Y, Z, z, aa int32
	var ab, A, B, ac, C, r, ad, ae, af, ag, D, g, E, ah, s, ai int32
	var F, G, aj, ak, al, H, I, h, i, j, J, am, k, an, ao, ap int32
	var l, aq, ar, t, K, L, as, n, N, O, u, at, P, au, v, o int32
	var w, av, Q, e, aw, R, S, ax, ay, az, aA, aB, aC int32
	x = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 17
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-4) <= 4294967292 {
		goto i
	}
	d = l0 + 48
	m.StepsLeft = b - 1
	V = Fn16772(m, d, c+12, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
	y = 17
	if p == 1 {
		k = y
		goto b
	}
	q = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto k
	}
	z = 2
	m.StepsLeft = b - 1
	aa = Fn715(m, q, c+28, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	H = q
	I = z
l:
	h = H
	i = 9
	j = I
d:
	J = 0
	m.StepsLeft = b - 1
	Fn691(m, i, j, J, J, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ao = Fn16770(m, an, k, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aq == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if t == 0 {
		goto n
	}
	K = t >> 31
	L = t ^ K - K
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = *(*int32)(unsafe.Add(a, uint32(as+L<<2-4)))
	if uint32(n) < 256 {
		goto o
	}
	N = 9
p:
	if uint32(n) < 16777216 {
		goto q
	}
	O = 25
r:
	if uint32(n) < 65536 {
		goto s
	}
	u = O
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(u)%32)))+uint32(_consts[106]))))
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	au = base.I32_div_u_s(L<<5+at+u-33+P-1, P)
	v = au
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(o) <= 536870911 {
		goto v
	}
g:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8987403, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	Fn690(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		h = x
		i = f
		j = x
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	if p != 3 {
		k = y
		goto b
	}
	s = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 4 {
		goto w
	}
	G = 3
	m.StepsLeft = b - 1
	aj = Fn715(m, s, c+24, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		H = s
		I = G
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = al
	goto b
x:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto y
	}
	C = d
	r = A
z:
	switch r {
	case 0:
		D = 8620802
		goto h
	default:
	case 2:
		goto A
	case 3:
		goto B
	case 8:
		goto C
	}
	m.StepsLeft = b - 1
	ag = Fn686(m, r)
	a = m.M
	b = m.StepsLeft
	g = ag
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	E = 1
	m.StepsLeft = b - 1
	Fn697(m, E, 8599670, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = d
	i = f
	j = E
	goto d
j:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if X == 0 {
		goto x
	}
	h = d
	i = f
	j = 1
	goto d
k:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	goto f
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	r = ac
	goto z
h:
	g = D
	goto e
B:
	D = 8667596
	goto h
A:
	g = 8681743
	goto e
C:
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	g = af + 16
	goto e
w:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	k = F
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ar = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	goto c
n:
	v = 1
	goto u
o:
	N = 1
	goto p
q:
	O = 17
	goto r
s:
	u = N
	goto t
D:
	Q = base.I32_div_u_s(v+w-1, w)
	m.StepsLeft = b - 1
	e = Fn5035(m, Q, o, 24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o * Q
	R = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	S = e + 16
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn16630(m, S, R, ax, ay, az, l)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(S+aB))) = uint8(aC)
	goto c
v:
	w = o << 3
	if uint32(v) <= uint32(0-w) {
		goto D
	}
	goto g
	goto g
}
func Fn16946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var C, q, D, r, d, E, n, s, F, G, H, e, f, g, I, J int32
	var K, L, N, O, h, t, P, Q, R, S, b, u, v, w, x, T int32
	var i, j, k, y, U, z, V, A, W, B, o, l, p int32
	if l1 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = C + l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D | base.B2i32(uint32(r) < uint32(l2|q))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(d+l2) <= uint32(r) {
		goto b
	}
	n = l1 + l2
	if d != 0 {
		goto c
	}
	h = l1
d:
	t = n - 16
	if uint32(h) <= uint32(t) {
		goto e
	}
	l = h
f:
	if uint32(n) <= uint32(l) {
		goto a
	}
	p = n - l
	if p != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
a:
	m.StepsLeft = c
	return
b:
	if l2 != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E + l2
	m.StepsLeft = c
	return
i:
	base.MemoryCopy(m, l0+d+24, l1, l2)
	goto j
c:
	s = 16 - d
	if s != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = -2048144777
	f = 13
	g = -1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotl(G+H*e, f) * g
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotl(I+J*e, f) * g
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.I32_rotl(K+L*e, f) * g
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_rotl(N+O*e, f) * g
	h = l1 - F + 16
	goto d
k:
	base.MemoryCopy(m, l0+24+d, l1, s)
	goto l
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = h
	u = P
	v = Q
	w = R
	x = S
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	i = -2048144777
	j = 13
	k = -1640531535
	y = base.I32_rotl(T*i+x, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = base.I32_rotl(U*i+w, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = base.I32_rotl(V*i+v, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = base.I32_rotl(W*i+u, j) * k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	o = b + 16
	if uint32(o) <= uint32(t) {
		b = o
		u = B
		v = A
		w = z
		x = y
		goto m
	}
	l = o
	goto f
g:
	base.MemoryCopy(m, l0+24, l, p)
	goto h
}
func Fn17293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, n, z, A, B, C, g, c, o, D, E, h, p, F, q int32
	var G, H, I, J, i, d, r, K, L, s, t, N, u, O, P, Q int32
	var R, j, e, v, S, T, k, w, f, l int32
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch x {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		f = 0
	}
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	m.StepsLeft = a
	return 1
m:
	if l2 < 0 {
		goto n
	}
	u = l2
o:
	if u != 2 {
		goto d
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(uint32((O&223-65)&255) < 26) == 0 {
		goto p
	}
q:
	Q = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if base.B2i32(uint32((Q&223-65)&255) < 26) == 0 {
		goto d
	}
	l = 1
	goto c
l:
	if l2 < 0 {
		goto r
	}
	q = l2
s:
	if q != 2 {
		goto e
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(uint32((G&223-65)&255) < 26) == 0 {
		goto t
	}
u:
	I = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((I&223-65)&255) < 26 {
		f = 1
		goto b
	}
e:
	if l2 < 0 {
		goto v
	}
	i = l2
w:
	if 5 < uint32(i-3) {
		goto a
	}
	d = l1
	r = i
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if uint32((K&223-65)&255) < 26 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((L-48)&255) <= 9 {
		goto f
	}
	goto a
k:
	if l2 < 0 {
		goto y
	}
	n = l2
z:
	if n != 2 {
		goto g
	}
	z = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(uint32((z&223-65)&255) < 26) == 0 {
		goto A
	}
B:
	B = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if base.B2i32(uint32((B&223-65)&255) < 26) != 0 {
		l = 1
		goto c
	}
g:
	if l2 < 0 {
		goto C
	}
	g = l2
D:
	if 5 < uint32(g-3) {
		goto a
	}
	c = l1
	o = g
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if uint32((D&223-65)&255) < 26 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32((E-48)&255) <= 9 {
		goto h
	}
	goto a
y:
	m.StepsLeft = a - 1
	y = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	n = y
	goto z
A:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 9 < uint32((A-48)&255) {
		goto g
	}
	goto B
C:
	m.StepsLeft = a - 1
	C = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	g = C
	goto D
F:
	f = h
	goto b
h:
	h = 1
	p = o - h
	if p != 0 {
		c = c + h
		o = p
		goto E
	}
	goto F
r:
	m.StepsLeft = a - 1
	F = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	q = F
	goto s
t:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 9 < uint32((H-48)&255) {
		goto e
	}
	goto u
v:
	m.StepsLeft = a - 1
	J = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	i = J
	goto w
G:
	l = 2
	goto c
f:
	s = 1
	t = r - s
	if t != 0 {
		d = d + s
		r = t
		goto x
	}
	goto G
d:
	if l2 < 0 {
		goto H
	}
	j = l2
I:
	if 5 < uint32(j-3) {
		goto a
	}
	e = l1
	v = j
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if uint32((S&223-65)&255) < 26 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if uint32((T-48)&255) <= 9 {
		goto i
	}
	goto a
n:
	m.StepsLeft = a - 1
	N = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	u = N
	goto o
p:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 9 < uint32((P-48)&255) {
		goto d
	}
	goto q
H:
	m.StepsLeft = a - 1
	R = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	j = R
	goto I
j:
	f = k
	goto b
i:
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		v = w
		goto J
	}
	goto j
	goto j
}
func Fn17390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, f, B, g, l, n, t, o, u, p, v, C, w, D, E int32
	var h, q, x, F, G, c, i, r, y, H, I, J, K, L, s, N int32
	var j, k, O, P, z, d int32
	e = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < B {
		d = e
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if 0 <= l3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = e
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		d = e
		goto a
	}
	if l3 < g {
		goto e
	}
	if 0 < g {
		goto f
	}
g:
	d = g
	goto a
d:
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	d = g
	goto a
f:
	l = l2
	n = 0
	t = g
	o = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+o)))
	h = E
j:
	if h&-268435456 == 1610612736 {
		goto k
	}
	if 268435455 < uint32(h) {
		goto l
	}
	if h != 0 {
		goto m
	}
	s = 55052832
n:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	j = s + 4
	k = N
b:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	m.StepsLeft = b - 1
	Fn17185(m, l, 1, f+12, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	z = t - 1
	if z != 0 {
		l = l - -64
		n = n + 2
		t = z
		o = o + 4
		goto h
	}
	goto g
i:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n+u))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v <= p {
		goto p
	}
	w = p
q:
	h = w | 1610612736
	goto j
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = C + (p - v)
	goto q
k:
	q = h & 268435455
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q < x {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = G + (q-x)<<1
s:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if i&64512 != 56320 {
		goto t
	}
	if uint32(i) <= 57326 {
		goto u
	}
	if uint32(i) <= 57342 {
		goto v
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	j = c + 6
	k = J | K<<16
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = F + q<<1
	goto s
t:
	r = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = r + 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+r))))
	if H != 0 {
		r = y
		goto w
	}
	j = c
	k = (y - 2) >> 1
	goto b
u:
	j = c + 2
	k = i & 1023
	goto b
v:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	j = c + 4
	k = I | i<<16 + 537985024
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	d = 0
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = L + h<<2
	goto n
o:
	m.StepsLeft = b
	return 0
}
func Fn17471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, r, s, h, k, t, u, l, v, w, x, y, z int32
	var A, i, B, C, D, j, n, J, E, F, o, K, p, G, H, q int32
	var L, I, b int32
	d = 0
	if l0 < d {
		b = d
		goto a
	}
	if uint32(l0) < 76 {
		e = 3
		f = 0
		goto b
	}
	if uint32(l0) < 4096 {
		b = d
		goto a
	}
	if uint32(l0) < 4123 {
		goto e
	}
	if uint32(l0) < 8192 {
		b = d
		goto a
	}
	if l0 == 8192 {
		goto f
	}
	if uint32(l0) < 12288 {
		b = d
		goto a
	}
	if l0 == 12288 {
		goto g
	}
	if uint32(l0) < 16384 {
		b = d
		goto a
	}
	if uint32(l0) < 16398 {
		goto h
	}
	if l0&2147483646 != 28672 {
		b = d
		goto a
	}
	e = 251
	f = -28672
b:
	g = *(*int32)(unsafe.Add(c, uint32((f+l0)<<3+e<<2)+uint32(_consts[109])))
	if g == 0 {
		goto c
	}
	r = 2
	s = g + r
	h = *(*int32)(unsafe.Add(c, uint32(g<<(uint(r)%32))+uint32(_consts[109])))
	if h <= 15 {
		goto i
	}
	A = s
	i = g<<2 + 55069000
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(c, uint32(i)))
	if l1 < B {
		goto c
	}
	if l1 == B {
		goto k
	}
	C = A + 1
	if C < g+h-14 {
		A = C
		i = i + 4
		goto j
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return b
e:
	e = 157
	f = -4096
	goto b
f:
	e = 213
	f = -8192
	goto b
g:
	e = 217
	f = -12288
	goto b
h:
	e = 221
	f = -16384
	goto b
d:
	j = 0
	n = *(*int32)(unsafe.Add(c, uint32(D)))
	if base.B2i32(n == j)|base.B2i32(l2 < j) != 0 {
		b = j
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(c, uint32(n)+uint32(_consts[110]))))
	if J <= l2 {
		b = j
		goto a
	}
	E = n + 55091073
	if l2 != 0 {
		goto l
	}
	q = E
m:
	L = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	if L != 0 {
		goto n
	}
	I = 0
o:
	b = I
	goto a
i:
	if h <= 0 {
		goto c
	}
	k = s
	t = h + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = k << 2
	l = *(*int32)(unsafe.Add(c, uint32(u)+uint32(_consts[111])))
	if l1 < l {
		goto c
	}
	v = 2
	w = k + v
	x = *(*int32)(unsafe.Add(c, uint32(u)+uint32(_consts[109])))
	if l1 < x {
		D = (w+l1-l)<<(uint(v)%32) + 55068992
		goto d
	}
	y = 1
	z = t - y
	if y < z {
		k = w - l + x
		t = z
		goto p
	}
	goto c
k:
	D = i + h<<2 + -64
	goto d
l:
	F = l2 + 1
	o = E
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn24553(m, o)
	c = m.M
	a = m.StepsLeft
	p = 1
	G = K + o + p
	H = F - p
	if uint32(p) < uint32(H) {
		F = H
		o = G
		goto q
	}
	q = G
	goto m
n:
	I = q
	goto o
}
func Fn17621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var J, j, k, s, l, b, t, K, h, L, N, O, n, o, p, u int32
	var e, g, v, w, x, c, P, y, i, z, Q, R, S, q, r, A int32
	var B, C, D, T, E, f, F, U, G, H, I int32
	if l2 != 0 {
		goto e
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	j = J
	k = l1 + 2
f:
	s = j + 1
	if 5 <= j {
		goto g
	}
	v = s
	w = k
h:
	x = v + 1
	c = w
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if P == l3 {
		goto j
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	E = T & 32767
	if uint32(E) < 16384 {
		f = c + 4
		goto b
	}
	if E != 32767 {
		f = c + 6
		goto b
	}
	f = c + 8
b:
	F = x - 1
	if 2 < F {
		x = F
		c = f
		goto i
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U == l3 {
		goto k
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	I = H
l:
	m.StepsLeft = d
	return I
e:
	j = l2
	k = l1
	goto f
g:
	l = s
	b = k
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t = int32(uint32(l) >> 1)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l3 < K {
		goto n
	}
	p = l - t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(u) < 64512 {
		goto o
	}
	if u == 65535 {
		goto p
	}
	e = p
	g = b + 6
a:
	if 5 < e {
		l = e
		b = g
		goto m
	}
	v = e
	w = g
	goto h
n:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(h) < 64512 {
		n = h
		o = b + 4
		goto c
	}
	if h == 65535 {
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	n = O | h<<16 + 67108864
	o = b + 6
c:
	e = t
	g = o + n<<1
	goto a
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	n = L | N<<16
	o = b + 8
	goto c
o:
	e = p
	g = b + 4
	goto a
p:
	e = p
	g = b + 8
	goto a
j:
	y = c + 2
	i = int32(*(*int16)(unsafe.Add(a, uint32(y))))
	if i < 0 {
		goto r
	}
	z = i & 65535
	if uint32(i) < 16384 {
		q = z
		r = c + 4
		goto d
	}
	if i != 32767 {
		goto s
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = R | S<<16
	r = c + 8
d:
	A = 1
	B = r + q<<(uint(A)%32)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if 64 <= uint32(C) {
		goto t
	}
	D = A
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	m.StepsLeft = d
	return D
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	m.StepsLeft = d
	return 2
s:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = Q | z<<16 - 1073741824
	r = c + 6
	goto d
t:
	D = int32(uint32(C)>>15) ^ 3
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(G) < 64 {
		I = 1
		goto l
	}
	m.StepsLeft = d
	return int32(uint32(G)>>15) ^ 3
}
func Fn17721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, f, ae, E, F, g, l, af, G, i, ag, j, n, ah int32
	var t, u, H, o, I, ai, v, J, K, aj, ak, w, x, L, p, al int32
	var N, am, an, O, ao, y, ap, aq, P, z, A, ar, as, Q, at, B int32
	var q, au, C, k, av, R, S, c, T, aw, h, ax, ay, az, aA, aB int32
	var aC, aD, r, U, V, W, s, X, D, Y, aE, Z, d, aF, aG, aa int32
	var ab, aH int32
	e = l2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac <= 1 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = l1&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(ap)
	aq = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aq)
	P = y + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	if uint32(e) < 2 {
		ab = P
		goto e
	}
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH - 2
	m.StepsLeft = b
	return 1
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = ae - E
	g = F >> 1
	if g < -1 {
		goto g
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if l&16 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = l & 2
	if G != 0 {
		goto m
	}
	i = af
n:
	if g == -1 {
		goto o
	}
	if g < i {
		goto p
	}
	H = i
q:
	o = H
r:
	if o <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	I = l | -32
t:
	ai = I & 65519
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ai)
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 2
	K = g + J
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if ak&J != 0 {
		goto u
	}
	w = aj << 1
v:
	if w < K {
		goto w
	}
	x = w
x:
	if x <= 256 {
		goto y
	}
	L = x
z:
	m.StepsLeft = b - 1
	p = Fn17196(m, v, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + (ad - E)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(N)+12))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if an&2 != 0 {
		goto C
	}
	O = am
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O - g
	goto j
m:
	i = 29
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if G != 0 {
		goto E
	}
	j = ag
F:
	if i <= 0 {
		u = j
		goto h
	}
	n = j
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ah == 0 {
		u = n
		goto h
	}
	t = n + 2
	if uint32(t) < uint32(j+i<<1) {
		n = t
		goto G
	}
	u = t
h:
	o = (u - j) >> 1
	goto r
E:
	j = f + 6
	goto F
p:
	H = g
	goto q
s:
	I = l&31 | o<<5
	goto t
u:
	w = 58
	goto v
w:
	x = K
	goto x
y:
	L = 256
	goto z
A:
	m.StepsLeft = b
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return 0
C:
	O = 29
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	goto f
H:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	A = z - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if ar&64512 != 56320 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) <= uint32(as) {
		goto a
	}
	Q = z - 4
	at = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if at&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(q) <= uint32(au) {
		s = B
		goto b
	}
	C = q - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	k = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if k&64512 != 56320 {
		c = k
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) <= uint32(av) {
		c = k
		goto c
	}
	R = q - 4
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if S&64512 != 55296 {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	c = k + S<<10 - 56613888
c:
	if c&-1024 == 55296 {
		s = B
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if uint32(c) < uint32(aw) {
		s = B
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(T)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(c) <= 65535 {
		goto I
	}
	if uint32(c) <= 1114111 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = aD - 1
d:
	U = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ax+r<<(uint(U)%32)))))
	if 64511 < uint32(V) {
		goto K
	}
	W = 0
L:
	s = W
b:
	if uint32(e) < uint32(s&255) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l1) < 65536 {
		goto M
	}
	D = 2
N:
	Y = D << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X + Y
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = Z - 2
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(d+Y))) = uint16(aF)
	if d != aE {
		Z = d
		goto O
	}
	if 65535 < l1 {
		goto P
	}
	aa = l1
Q:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aa)
	if 1 < uint32(e) {
		goto f
	}
	ab = d + D<<1
	goto e
k:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(e) < uint32(ao) {
		goto H
	}
	goto l
I:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay+int32(uint32(c)>>5)&134217726))))
	r = az + c&63
	goto d
J:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if !(aA <= c) {
		m.StepsLeft = b - 1
		aC = Fn17626(m, h, c)
		a = m.M
		b = m.StepsLeft
		r = aC
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = aB - 2
	goto d
K:
	W = int32(uint32(V) >> (uint(U) % 32))
	goto L
M:
	D = 1
	goto N
P:
	aG = l1&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(aG)
	aa = int32(uint32(l1)>>10) - 10304
	goto Q
}
func Fn17800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, g, L, N, O, r, P, Q, R, S, T, U, V, W, s, c int32
	var X, t, Y, i, Z, aa, u, v, j, w, k, l, ab, ac, ad, h int32
	var ae, af, ag, ah, x, y, ai, f, aj, z, ak, al, A, d, am, an int32
	var e, ao, ap, B, C, D, E, aq, n, F, o, G, H, I, ar, p int32
	var q, as, at, au, av, aw, ax, J, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG int32
	_ = U
	K = m.G0
	g = K - 16
	m.G0 = g
	m.StepsLeft = b - 1
	Fn17333(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		goto j
	}
k:
	m.G0 = g + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 10741
	r = 57644828
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[112]))
	if Q != 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if R == 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, _consts[112]))
	if T != 0 {
		goto c
	}
	U = 57644176
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = r
	*(*int32)(unsafe.Add(a, _consts[115])) = V
	*(*int32)(unsafe.Add(a, _consts[112])) = r
c:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		d = 0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s != 0 {
		d = s
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn17078(m, 56)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = A
	d = A
b:
	if d == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+52))
	m.StepsLeft = b - 1
	e = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ap {
		goto f
	}
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = 12
	D = g + C
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+28))
	n = E * C
	F = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = F + 1
	if aq <= o {
		p = 0
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	H = 12
	I = n + H
	ar = *(*int32)(unsafe.Add(a, uint32(G+n+H)))
	if ar < 0 {
		n = I
		F = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	p = I + G
q:
	if p == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e != 0 {
		goto r
	}
s:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	m.StepsLeft = b - 1
	J = m.T0[ax].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if J != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < az {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	m.StepsLeft = b - 1
	Fn17338(m, l1, J, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
t:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB <= 0 {
		goto o
	}
f:
	if e == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aF {
		goto u
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = O
	goto k
l:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	S = 1
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(S)
	goto m
n:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < Y {
		goto v
	}
	i = c + 4
	m.StepsLeft = b - 1
	Fn17301(m, i, 10863, 10742, 0, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(0 < aa) {
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 10741
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u == 0 {
		d = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 0 < v {
		goto w
	}
	f = c
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj <= 0 {
		d = f
		goto b
	}
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn17093(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
w:
	j = v + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = j - 2
	l = 0
	if k < l {
		h = l
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ab <= k {
		h = l
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+k<<2)))
	h = ad
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, h, ae, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = 1
	y = j - x
	if uint32(x) < uint32(y) {
		j = y
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn17303(m, z)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto z
r:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+32))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, e, q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto t
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn17333(m, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn18287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, i, v, w, x, d, e, j, k, b, g, l, n, o, y, p int32
	var z, A, h, q, r, s, B, t, C, D, f, c int32
	if uint32(l0) <= 55295 {
		goto f
	}
	if uint32(l0) <= 65535 {
		goto g
	}
	if 1114111 < uint32(l0) {
		d = 3596
		goto c
	}
	if 919551 < uint32(l0) {
		d = 13368
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[117]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+w<<1)+uint32(_consts[116]))))
	d = l0&31 + x<<2
c:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[116]))))
	if e&8 == 0 {
		goto h
	}
	j = int32(uint32(e)>>3) & 8190
	k = int32(*(*int16)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))))
	if 0 <= k {
		goto d
	}
	if l1&7 == 0 {
		goto i
	}
	if l0 == 73 {
		c = 305
		goto a
	}
	if l0 != 304 {
		goto d
	}
	c = 105
a:
	return c
b:
	c = f
	goto a
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[116]))))
	d = l0&31 + u<<2
	goto c
g:
	if uint32(l0) < 56320 {
		goto j
	}
	i = 0
k:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+i)+uint32(_consts[116]))))
	d = l0&31 + v<<2
	goto c
j:
	i = 640
	goto k
h:
	if e&2 == 0 {
		f = l0
		goto b
	}
	c = l0 + base.I32_extend16_s(e)>>7
	goto a
d:
	b = k & 65535
	if b&512 != 0 {
		f = l0
		goto b
	}
	g = j + 55325154
	if b&16 != 0 {
		goto l
	}
	l = 0
m:
	if l == 0 {
		goto n
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[119]))))
	o = 0
	if b&256 == o {
		goto o
	}
	p = g + n<<2
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	h = z<<16 | A
p:
	if b&1024 != 0 {
		goto q
	}
	q = h
r:
	c = l0 + q
	goto a
i:
	if l0 == 73 {
		c = 105
		goto a
	}
	if l0 == 304 {
		f = l0
		goto b
	}
	goto d
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(r)%32))^int64(int32(-1)))&b)+uint32(_consts[119]))))
	if b&256 == 0 {
		goto s
	}
	t = g + s<<2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	f = C<<16 | D
	goto b
t:
	if b&1 == 0 {
		f = l0
		goto b
	}
	r = 0
	goto e
l:
	l = e & 2
	goto m
n:
	if b&2 == 0 {
		goto t
	}
	r = 1
	goto e
o:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g+n<<1))))
	h = y
	goto p
q:
	q = o - h
	goto r
s:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g+s<<1))))
	c = B
	goto a
}
func Fn18396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aP, bw, p, bx, aQ, aR, U, H, aS, aT, aU, aV, V, W, by, X int32
	var aW, Y, Z, aX, aY, aa, bz, bA, bB, bC, ab, e, w, ac, I, f int32
	var ad, x, aZ, ae, af, y, a0, a1, a2, a3, ag, ah, J, ai, aj, a4 int32
	var a5, bD, ak, al, K, bE, am, bF, a6, an, a7, ao, L, bG, z, A int32
	var a8, ap, a9, aq, N, bH, B, C, ba, ar, bb, as, O, bI, q, g int32
	var P, bc, D, at, c, d, r, bd, be, bf, s, bg, bJ, bK, bh, Q int32
	var E, au, t, bi, bL, F, av, bj, bk, bl, u, bm, bM, bN, bn, R int32
	var G, aw, ax, ay, bo, az, aA, aB, aC, aD, aE, bp, S, aF, aG, bq int32
	var br, bs, aH, aI, bt, bu, bv, aJ, aK, aL, T, aM, v, h, i, j int32
	var k, l, n, o, bO, aN, bP, aO int32
	_ = by
	aP = 0
	bw = m.G0
	p = bw - 160
	m.G0 = p
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = l0 + bx
	aR = aQ + 2
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if uint32(U) <= 1 {
		goto l
	}
	H = int32(uint32(l1) >> 5)
	aS = U
	aT = aP
	aU = U
	aV = aP
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(uint32(aT+aU) >> 1)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aR+V*6))))
	by = base.B2i32(uint32(H) < uint32(W))
	if uint32(H) < uint32(W) {
		goto n
	}
	X = aS
o:
	aW = X & 65535
	if uint32(H) < uint32(W) {
		goto p
	}
	Y = V
q:
	Z = Y & 65535
	if Z < aW-1 {
		aS = X
		aT = Z
		aU = aW
		aV = Y
		goto m
	}
	aX = H
	aY = Z * 6
r:
	aa = aY + aR
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bz == aX {
		goto s
	}
	aN = 0
	if l4 == aN {
		aO = aN
		goto d
	}
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bP)
	aO = aN
d:
	m.G0 = p + 160
	m.StepsLeft = b
	return aO
l:
	aX = int32(uint32(l1) >> 5)
	aY = 0
	goto r
n:
	X = V
	goto o
p:
	Y = aV
	goto q
s:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	ab = 0
	e = p + 80
	w = ab
	ac = ab
	I = ab
	f = p
	ad = bA + (l0 + bB + bC<<16)
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 12 <= uint32(ac&65535) {
		goto u
	}
	if 191 < uint32(x) {
		goto v
	}
	ae = int32(uint32(x&240) >> 4)
w:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ae)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	af = w + ae
	y = x & 15
	if 11 < uint32(y) {
		goto x
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(af)
	a1 = 4
	ag = af + y
	ah = y
	J = I + 2
	ai = f + a1
	aj = e + a1
e:
	a4 = ad + 1
	if uint32(J&65535) < 32 {
		e = aj
		w = ag
		ac = ah
		I = J
		f = ai
		ad = a4
		goto t
	}
	a5 = l1 << 1 & 62
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(a5+(p+80)))))
	ak = a4 + bD
	al = int32(*(*uint16)(unsafe.Add(a, uint32(a5+p))))
	K = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if l2&-3 == K {
		q = ak
		g = al
		goto a
	}
	if uint32(am) < 60 {
		goto f
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if bF == 65535 {
		goto f
	}
	l = l3
	n = l4
	o = K
b:
	if n&65535 != 0 {
		goto y
	}
z:
	aO = o & 65535
	goto d
v:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	a2 = x&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a2)
	a3 = 2
	ag = w + a2
	ah = 0
	J = I + 1
	ai = f + a3
	aj = e + a3
	goto e
u:
	aZ = 4
	ae = ac<<(uint(aZ)%32)&48 | int32(uint32(x&240)>>(uint(aZ)%32)) + 12
	goto w
x:
	a0 = 2
	ag = af
	ah = y
	J = I + 1
	ai = f + a0
	aj = e + a0
	goto e
a:
	if g&65535 == 0 {
		l = l3
		n = l4
		o = K
		goto b
	}
	P = l0 + 18
	bc = l0 + bE
	D = q
	at = g
	c = l3
	d = l4
	r = K
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 1
	be = D + bd
	bf = at - bd
	s = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32(am) <= uint32(s) {
		goto B
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(P+s<<1))))
	if bg == 65534 {
		goto C
	}
	Q = be
	E = bf
	au = bg
D:
	if au != 65535 {
		goto E
	}
	if s != 59 {
		goto F
	}
	if r&65535|base.B2i32(l2 != 2) != 0 {
		l = c
		n = d
		o = r
		goto b
	}
	t = 0
	bi = 65535
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if base.B2i32(E&bi == t)|base.B2i32(bL != bi) != 0 {
		l = c
		n = d
		o = t
		goto b
	}
	F = Q
	av = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 1
	bk = F + bj
	bl = av - bj
	u = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32(am) <= uint32(u) {
		aJ = bk
		aK = bl
		aL = u
		T = t
		goto g
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(P+u<<1))))
	if bm == 65534 {
		goto H
	}
	R = bk
	G = bl
	aw = bm
I:
	if aw != 65535 {
		aB = R
		aC = G
		aD = t
		aE = aw
		goto h
	}
	if u != 59 {
		ax = R
		ay = G
		bo = u
		az = t
		goto i
	}
	if G&65535 != 0 {
		F = R
		av = G
		goto G
	}
	l = c
	n = d
	o = t
	goto b
f:
	if al == 0 {
		goto J
	}
	a6 = al
	an = ak
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 1
	ao = an + a7
	L = a6 - a7
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bG == 59 {
		z = ao
		A = L
		goto j
	}
	if L&65535 != 0 {
		a6 = L
		an = ao
		goto K
	}
	z = ao
	A = L
j:
	if l2 < 2 {
		q = z
		g = A
		goto a
	}
	if A&65535 == 0 {
		goto L
	}
	a8 = A
	ap = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	aq = ap + a9
	N = a8 - a9
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bH == 59 {
		B = aq
		C = N
		goto k
	}
	if N&65535 != 0 {
		a8 = N
		ap = aq
		goto M
	}
	B = aq
	C = N
k:
	if l2 == 2 {
		q = B
		g = C
		goto a
	}
	if C&65535 == 0 {
		goto N
	}
	ba = C
	ar = B
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 1
	as = ar + bb
	O = ba - bb
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bI == 59 {
		q = as
		g = O
		goto a
	}
	if O&65535 != 0 {
		ba = O
		ar = as
		goto O
	}
	q = as
	g = O
	goto a
J:
	z = ak
	A = 0
	goto j
L:
	B = z
	C = 0
	goto k
N:
	q = B
	g = 0
	goto a
P:
	l = i
	n = j
	o = k
	goto b
c:
	if h&65535 != 0 {
		D = v
		at = h
		c = i
		d = j
		r = k
		goto A
	}
	goto P
g:
	if aL == 59 {
		l = c
		n = d
		o = T
		goto b
	}
	if d&65535 == 0 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aL)
	aM = 1
	v = aJ
	h = aK
	i = c + aM
	j = d - aM
	k = T + aM
	goto c
B:
	aJ = be
	aK = bf
	aL = s
	T = r
	goto g
C:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(P+s<<9+bJ<<1))))
	bh = 2
	Q = D + bh
	E = at - bh
	au = bK
	goto D
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aE+bc))))
	if bp == 0 {
		v = aB
		h = aC
		i = c
		j = d
		k = aD
		goto c
	}
	S = c
	aF = d
	aG = aE + (bc + 1)
	bq = bp
	br = aD
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF&65535 != 0 {
		goto S
	}
	aH = S
	aI = 0
T:
	bt = 1
	bu = br + bt
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bv != 0 {
		S = aH
		aF = aI
		aG = aG + bt
		bq = bv
		br = bu
		goto R
	}
	v = aB
	h = aC
	i = aH
	j = aI
	k = bu
	goto c
E:
	aB = Q
	aC = E
	aD = r
	aE = au
	goto h
i:
	if d&65535 == 0 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bo)
	aA = 1
	v = ax
	h = ay
	i = c + aA
	j = d - aA
	k = az + aA
	goto c
F:
	ax = Q
	ay = E
	bo = s
	az = r
	goto i
H:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(P+u<<9+bM<<1))))
	bn = 2
	R = F + bn
	G = av - bn
	aw = bN
	goto I
U:
	v = ax
	h = ay
	i = c
	j = 0
	k = az + 1
	goto c
S:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bq)
	bs = 1
	aH = S + bs
	aI = aF - bs
	goto T
Q:
	v = aJ
	h = aK
	i = c
	j = 0
	k = T + 1
	goto c
y:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bO)
	goto z
}
func Fn18401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, l, c, I, J, K, L, at, n, N, O, P, d, e, o, Q int32
	var p, R, q, au, S, r, av, T, U, s, t, f, g, h, u, v int32
	var i, w, V, W, X, Y, Z, x, aw, aa, ab, ac, j, ad, ae, af int32
	var y, ag, k, z, ah, ai, A, B, aj, ak, al, am, C, D, E, F int32
	var ax, ay, an, ao, G, az, ap, aq, ar, as, aA int32
	H = 0
	l = l1 - 1
	c = l & 65535
	if c == H {
		s = l3
		t = 0
	} else {
		if l&1 == 0 {
			n = l3
			N = l
			O = c
		} else {
			I = 1
			J = c << (uint(I) % 32)
			K = int32(*(*uint16)(unsafe.Add(b, uint32(l0+J))))
			L = base.I32_div_u_s(l3, K)
			at = l3 - L*K
			*(*uint16)(unsafe.Add(b, uint32(l4+J))) = uint16(at)
			n = L
			N = l1 - 2
			O = c - I
		}
		if l1 == 2 {
			s = n
			t = c
		} else {
			P = O<<1 - 2
			d = l0 + P
			e = P + l4
			o = n
			Q = N
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = 2
				R = int32(*(*uint16)(unsafe.Add(b, uint32(d+p))))
				q = base.I32_div_u_s(o, R)
				au = o - q*R
				*(*uint16)(unsafe.Add(b, uint32(e+p))) = uint16(au)
				S = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
				r = base.I32_div_u_s(q, S)
				av = q - r*S
				*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(av)
				T = 4
				U = Q - p
				if U&65535 != 0 {
					d = d - T
					e = e - T
					o = r
					Q = U
					continue
				}
				break
				break
			}
			s = r
			t = c
		}
	}
	*(*uint16)(unsafe.Add(b, uint32(l4))) = uint16(s)
	f = l2
	g = l5
	h = l6
	u = l7
	v = l8
	i = 0
	w = H
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if g != 0 {
			*(*int32)(unsafe.Add(b, uint32(g))) = f
			V = g + 4
		} else {
			V = 0
		}
		W = i << 1
		X = l4 + W
		Y = int32(*(*uint16)(unsafe.Add(b, uint32(X))))
		if Y != 0 {
			Z = Y
			x = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				aw = Fn24553(m, x)
				b = m.M
				a = m.StepsLeft
				aa = 1
				ab = aw + x + aa
				ac = Z - aa
				if ac&65535 != 0 {
					Z = ac
					x = ab
					continue
				}
				break
				break
			}
			j = ab
		} else {
			j = f
		}
		if h != 0 {
			*(*int32)(unsafe.Add(b, uint32(h))) = j
			ad = h + 4
		} else {
			ad = 0
		}
		ae = j + 1
		af = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
		if af == 0 {
			C = ae
			D = u
			E = v
			F = w
		} else {
			y = ae
			ag = af
			k = u
			z = v
			ah = w
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if z&65535 != 0 {
					*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(ag)
					ai = 1
					A = k + ai
					B = z - ai
				} else {
					A = k
					B = 0
				}
				aj = 1
				ak = ah + aj
				al = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
				am = y + aj
				if al != 0 {
					y = am
					ag = al
					k = A
					z = B
					ah = ak
					continue
				}
				break
				break
			}
			C = am
			D = A
			E = B
			F = ak
		}
		if i != t {
			ax = int32(*(*uint16)(unsafe.Add(b, uint32(l0+W))))
			ay = int32(*(*uint16)(unsafe.Add(b, uint32(X))))
			an = ax + (ay ^ -1)
			if an&65535 != 0 {
				ao = an
				G = C
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					m.StepsLeft = a - 1
					az = Fn24553(m, G)
					b = m.M
					a = m.StepsLeft
					ap = 1
					aq = az + G + ap
					ar = ao - ap
					if ar&65535 != 0 {
						ao = ar
						G = aq
						continue
					}
					break
					break
				}
				as = aq
			} else {
				as = C
			}
			f = as
			g = V
			h = ad
			u = D
			v = E
			i = i + 1
			w = F
			continue
		}
		break
		break
	}
	if E&65535 != 0 {
		aA = 0
		*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aA)
	} else {
	}
	m.StepsLeft = a
	return F & 65535
}
func Fn18924(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, R, S, f, A, T, g, U, V, W, k, l, n, B, C int32
	var D, o, E, p, F, X, G, Y, h, Z, aa, ab, q, r, s, H int32
	var I, J, t, K, u, v, w, i, L, x, y, ac int32
	var ad, ae, N, O, P, af, ag, c, j, ah, ai, aj, ak, al, am, an float64
	var ao, z, d float64
	Q = m.G0
	e = Q - 16
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if R == 0 {
		goto e
	}
	f = e + 8
	A = 8432423
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	m.StepsLeft = b - 1
	T = Fn24553(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if g != U {
		c = l1
		goto b
	}
	if g != 0 {
		goto f
	}
g:
	if base.F64_lt(l1, float64(0)) != 0 {
		goto h
	}
	N = l1
i:
	O = base.F64_add(N, float64(0.5))
	if base.F64_gt(O, float64(17)) != 0 {
		goto j
	}
	P = O
k:
	F = base.I32_trunc_sat_f64_s(P) << 3
	af = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	ag = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	c = base.F64_mul(base.F64_add(af, ag), float64(0.5))
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if X != 0 {
		goto l
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+352))
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+344))
	d = base.F64_div(base.F64_mul(c, aj), ak)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
m:
	al = *(*float64)(unsafe.Add(a, uint32(l0)+360))
	am = *(*float64)(unsafe.Add(a, uint32(l0)+344))
	an = *(*float64)(unsafe.Add(a, uint32(l0)+352))
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+368))
	z = base.F64_sub(base.F64_mul(base.F64_add(l1, al), base.F64_div(am, an)), ao)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+376)))
	if ac != 1 {
		d = z
		goto a
	}
	if base.F64_eq(z, float64(0)) != 0 {
		goto n
	}
	d = base.F64_div(float64(1), z)
	goto a
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if S == 0 {
		goto m
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l0)+344))
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+352))
	c = base.F64_div(base.F64_mul(l1, ad), ae)
	goto b
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	k = 0
	if g == k {
		p = k
		goto c
	}
	l = V
	n = W
	B = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if C == D {
		goto p
	}
	p = C - D
c:
	if p != 0 {
		c = l1
		goto b
	}
	goto g
p:
	o = 1
	E = B - o
	if E != 0 {
		l = l + o
		n = n + o
		B = E
		goto o
	}
	p = k
	goto c
h:
	N = base.F64_neg(l1)
	goto i
j:
	P = float64(17)
	goto k
l:
	G = 8432423
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	m.StepsLeft = b - 1
	Y = Fn24553(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if h != Z {
		d = c
		goto a
	}
	if h != 0 {
		goto q
	}
r:
	if base.F64_lt(c, float64(0)) != 0 {
		goto s
	}
	j = c
t:
	if base.F64_ge(j, float64(55.8)) != 0 {
		d = float64(17)
		goto a
	}
	v = 18
	w = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(v+w) >> 1)
	ah = *(*float64)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[120])))
	if base.F64_lt(j, ah) == 0 {
		goto v
	}
	x = i
	y = w
w:
	if y < x {
		v = x
		w = y
		goto u
	}
x:
	d = base.F64_convert_i32_u(i)
	goto a
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	q = 0
	if h == q {
		u = q
		goto d
	}
	r = aa
	s = ab
	H = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if I == J {
		goto z
	}
	u = I - J
d:
	if u != 0 {
		d = c
		goto a
	}
	goto r
z:
	t = 1
	K = H - t
	if K != 0 {
		r = r + t
		s = s + t
		H = K
		goto y
	}
	u = q
	goto d
s:
	j = base.F64_neg(c)
	goto t
v:
	L = i + 1
	ai = *(*float64)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[120])))
	if base.F64_gt(j, ai) == 0 {
		goto x
	}
	x = v
	y = L
	goto w
n:
	d = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
}
func Fn18925(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, z, S, f, A, T, g, U, V, W, k, l, n, B, C int32
	var D, o, E, p, F, X, G, Y, h, Z, aa, ab, q, r, s, H int32
	var I, J, t, K, u, v, w, i, L, x, y, ac int32
	var N, O, P, ad, ae, af, ag, c, j, ah, ai, aj, ak, Q, al, am float64
	var an, ao, e float64
	R = m.G0
	d = R - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if z|S != 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+376)))
	if ac == 1 {
		goto f
	}
	Q = l1
g:
	al = *(*float64)(unsafe.Add(a, uint32(l0)+368))
	am = *(*float64)(unsafe.Add(a, uint32(l0)+352))
	an = *(*float64)(unsafe.Add(a, uint32(l0)+344))
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+360))
	e = base.F64_sub(base.F64_mul(base.F64_add(Q, al), base.F64_div(am, an)), ao)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
e:
	if z != 0 {
		goto h
	}
	af = *(*float64)(unsafe.Add(a, uint32(l0)+344))
	ag = *(*float64)(unsafe.Add(a, uint32(l0)+352))
	c = base.F64_div(base.F64_mul(l1, af), ag)
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if X != 0 {
		goto i
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+352))
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+344))
	e = base.F64_div(base.F64_mul(c, aj), ak)
	goto a
h:
	f = d + 8
	A = 8432423
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	m.StepsLeft = b - 1
	T = Fn24553(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if g != U {
		c = l1
		goto b
	}
	if g != 0 {
		goto j
	}
k:
	if base.F64_lt(l1, float64(0)) != 0 {
		goto l
	}
	N = l1
m:
	O = base.F64_add(N, float64(0.5))
	if base.F64_gt(O, float64(17)) != 0 {
		goto n
	}
	P = O
o:
	F = base.I32_trunc_sat_f64_s(P) << 3
	ad = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	ae = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	c = base.F64_mul(base.F64_add(ad, ae), float64(0.5))
	goto b
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	k = 0
	if g == k {
		p = k
		goto c
	}
	l = V
	n = W
	B = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if C == D {
		goto q
	}
	p = C - D
c:
	if p != 0 {
		c = l1
		goto b
	}
	goto k
q:
	o = 1
	E = B - o
	if E != 0 {
		l = l + o
		n = n + o
		B = E
		goto p
	}
	p = k
	goto c
l:
	N = base.F64_neg(l1)
	goto m
n:
	P = float64(17)
	goto o
i:
	G = 8432423
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	Y = Fn24553(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if h != Z {
		e = c
		goto a
	}
	if h != 0 {
		goto r
	}
s:
	if base.F64_lt(c, float64(0)) != 0 {
		goto t
	}
	j = c
u:
	if base.F64_ge(j, float64(55.8)) != 0 {
		e = float64(17)
		goto a
	}
	v = 18
	w = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(v+w) >> 1)
	ah = *(*float64)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[120])))
	if base.F64_lt(j, ah) == 0 {
		goto w
	}
	x = i
	y = w
x:
	if y < x {
		v = x
		w = y
		goto v
	}
y:
	e = base.F64_convert_i32_u(i)
	goto a
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	if h == q {
		u = q
		goto d
	}
	r = aa
	s = ab
	H = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if I == J {
		goto A
	}
	u = I - J
d:
	if u != 0 {
		e = c
		goto a
	}
	goto s
A:
	t = 1
	K = H - t
	if K != 0 {
		r = r + t
		s = s + t
		H = K
		goto z
	}
	u = q
	goto d
t:
	j = base.F64_neg(c)
	goto u
w:
	L = i + 1
	ai = *(*float64)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[120])))
	if base.F64_gt(j, ai) == 0 {
		goto y
	}
	x = v
	y = L
	goto x
f:
	if base.F64_eq(l1, float64(0)) == 0 {
		Q = base.F64_div(float64(1), l1)
		goto g
	}
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
}
func Fn19009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, e, E, F, G, d, H, n, I, f, o, J, K, L int32
	var N, O, P, j, p, Q, k, q, R, r, s, S, T, U, V, g int32
	var h, t, W, X, Y, Z, aa, u, v, ab, ac, ad, ae, w, af, ag int32
	var l, ah, x, ai, i, y, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, z, A, au, av, aw, ax, ay, az int32
	var B int64
	_, _, _, _, _, _, _ = N, U, Z, ab, am, ao, aw
	C = m.G0
	c = C - 112
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	e = Fn17420(m, 8450058, D, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < F {
		goto e
	}
	d = c + 56
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 65
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(n)
	f = c + 48
	o = 8475232
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	m.StepsLeft = b - 1
	J = Fn24553(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	N = Fn17147(m, d, K, L, l4)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch P {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	g = c + 56
	h = c + 24
	t = 8973952
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	m.StepsLeft = b - 1
	W = Fn24553(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Z = Fn17147(m, g, X, Y, l4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_wrap_i64(B)
	v = base.I32_wrap_i64(int64(uint64(B) >> 32))
	m.StepsLeft = b - 1
	ab = Fn17147(m, g, u, v, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = c + 16
	m.StepsLeft = b - 1
	af = Fn17421(m, e, ae, w, c+20)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l <= 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ah == 1 {
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = x
	ai = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(x)
	i = c + 8
	y = 8973942
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	m.StepsLeft = b - 1
	aj = Fn24553(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	am = Fn17147(m, g, ak, al, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn17147(m, g, u, v, l4)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	ar = Fn17421(m, e, aq, w, l4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = at
	A = ar
i:
	if 0 < z {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aw = Fn17180(m, l0, A, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn17560(m, c+56)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	if e != 0 {
		goto m
	}
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	goto l
d:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	U = Fn17147(m, d, S, T, l4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
g:
	k = c + 32
	q = 8432417
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	m.StepsLeft = b - 1
	R = Fn24553(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	r = c + 36
	s = k
	goto d
f:
	j = c + 40
	p = 8414934
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	m.StepsLeft = b - 1
	Q = Fn24553(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	r = c + 44
	s = j
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	z = l
	A = af
	goto i
j:
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	goto k
m:
	m.StepsLeft = b - 1
	Fn17403(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, E, b, F, e, n, o, i, G, H, I, f, p, J, K, q int32
	var L, N, j, r, s, t, u, k, O, P, v, Q, w, R, S, x int32
	var T, y, l, d, z, A, B, C, D, h int32
	var U, V, W int64
	g = 0
	E = m.G0
	b = E - 2064
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+2052)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+2056)) = l1
	if l5 == g {
		h = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < F {
		h = g
		goto a
	}
	e = 0
	if l3|base.B2i32(l4 == e) != 0 {
		goto d
	}
	n = 1
e:
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 11668 {
		goto g
	}
h:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(f)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	q = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if q != 0 {
		goto i
	}
j:
	if l4 == -1 {
		goto k
	}
	j = l4
l:
	if j <= 0 {
		goto m
	}
	r = l3 + j
	if l2 != 0 {
		goto n
	}
	k = 0
o:
	m.StepsLeft = c - 1
	Fn19131(m, l0, b+2056, l1+k<<1, b+2052, r, l5)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	v = (P - l1) >> 1
	Q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Q == 15 {
		goto p
	}
	y = v
q:
	l = k
	d = y
r:
	z = 0
	if base.B2i32(l5 == z)|base.B2i32(d < z) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < A {
		goto c
	}
	if d < l {
		goto s
	}
	if l == d {
		goto t
	}
	C = 15
u:
	D = C
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
c:
	h = d
a:
	m.G0 = b + 2064
	m.StepsLeft = c
	return h
d:
	n = base.B2i32(l0 == e) | base.B2i32(l2 < e) | (base.B2i32(l1 == e)&base.B2i32(l2 != e) | base.B2i32(l4 < -1))
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	h = g
	goto a
g:
	U = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2060)) = i
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	V = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, H, b, i, i, 3, b+2060)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto h
	}
b:
	m.StepsLeft = c
	return 0
i:
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto j
k:
	m.StepsLeft = c - 1
	N = Fn24553(m, l3)
	a = m.M
	c = m.StepsLeft
	j = N
	goto l
m:
	l = l2
	d = 0
	goto r
n:
	if 2147483648 < uint32(l1) {
		goto w
	}
	s = l1 + 2147483647
x:
	t = int32(uint32(s-l1) >> 1)
	if uint32(l2) < uint32(t) {
		goto y
	}
	u = t
z:
	k = u
	goto o
w:
	s = -1
	goto x
y:
	u = l2
	goto z
p:
	w = v
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2056)) = b
	m.StepsLeft = c - 1
	Fn19131(m, l0, b+2056, b+2048, b+2052, r, l5)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	x = (S-b)>>1 + w
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if T == 15 {
		w = x
		goto A
	}
	y = x
	goto q
s:
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+d<<1))) = uint16(B)
	if A == -124 {
		D = B
		goto v
	}
	goto c
t:
	C = -124
	goto u
}
func Fn19147(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, O, b, g, h, P, p, Q, R, i, q, r, s, S, t, u int32
	var v, j, k, w, T, l, x, y, z, A, B, d, e, U, C, V int32
	var D, W, E, X, F, Y, G, Z, H, aa, I, ab, J, K, ac, ad int32
	var ae, L, n, o, N int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if 8 <= O {
		goto d
	}
	N = -9
e:
	m.StepsLeft = c
	return N
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g) <= uint32(b) {
		goto f
	}
	h = b + 2
	if uint32(g) < uint32(h) {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = R | i<<8
	if i&248 == 216 {
		goto h
	}
	L = q
i:
	n = L
	o = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	N = n
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	m.StepsLeft = c
	return 65535
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(P)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + p
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(p)
	m.StepsLeft = c
	return 65535
h:
	if i&4 != 0 {
		goto b
	}
	r = b + 4
	if uint32(r) <= uint32(g) {
		goto j
	}
	t = g - b
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(t)
	u = f + 37
	v = t & 7
	if v == 0 {
		goto k
	}
	j = u
	k = b
	w = v
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(T)
	l = 1
	x = j + l
	y = k + l
	z = w - l
	if z != 0 {
		j = x
		k = y
		w = z
		goto l
	}
	A = x
	B = y
m:
	if uint32(b-g) <= 4294967288 {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	n = 65535
	o = g
	goto a
b:
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	L = 65535
	goto i
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s&252 != 220 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	n = S | s<<8 + q<<10 - 56613888
	o = r
	goto a
k:
	A = u
	B = b
	goto m
n:
	d = A
	e = B
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(U)
	C = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+C))))
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(V)
	D = 2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+D))))
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(W)
	E = 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+E))))
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(X)
	F = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+F))))
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(Y)
	G = 5
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(Z)
	H = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+H))))
	*(*uint8)(unsafe.Add(a, uint32(d+H))) = uint8(aa)
	I = 7
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	*(*uint8)(unsafe.Add(a, uint32(d+I))) = uint8(ab)
	J = 8
	K = e + J
	if K != g {
		d = d + J
		e = K
		goto o
	}
	goto c
	goto c
}
func Fn19151(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, O, b, g, h, P, p, Q, R, i, q, r, s, S, t, u int32
	var v, j, k, w, T, l, x, y, z, A, B, d, e, U, C, V int32
	var D, W, E, X, F, Y, G, Z, H, aa, I, ab, J, K, ac, ad int32
	var ae, L, n, o, N int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if 8 <= O {
		goto d
	}
	N = -9
e:
	m.StepsLeft = c
	return N
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g) <= uint32(b) {
		goto f
	}
	h = b + 2
	if uint32(g) < uint32(h) {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = R | i<<8
	if i&248 == 216 {
		goto h
	}
	L = q
i:
	n = L
	o = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	N = n
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8
	m.StepsLeft = c
	return 65535
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(P)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + p
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(p)
	m.StepsLeft = c
	return 65535
h:
	if i&4 != 0 {
		goto b
	}
	r = b + 4
	if uint32(r) <= uint32(g) {
		goto j
	}
	t = g - b
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(t)
	u = f + 37
	v = t & 7
	if v == 0 {
		goto k
	}
	j = u
	k = b
	w = v
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(T)
	l = 1
	x = j + l
	y = k + l
	z = w - l
	if z != 0 {
		j = x
		k = y
		w = z
		goto l
	}
	A = x
	B = y
m:
	if uint32(b-g) <= 4294967288 {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	n = 65535
	o = g
	goto a
b:
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f)+37)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+38)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	L = 65535
	goto i
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if s&252 != 220 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = S | s<<8 + q<<10 - 56613888
	o = r
	goto a
k:
	A = u
	B = b
	goto m
n:
	d = A
	e = B
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(U)
	C = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+C))))
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(V)
	D = 2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+D))))
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(W)
	E = 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+E))))
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(X)
	F = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+F))))
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(Y)
	G = 5
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(Z)
	H = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+H))))
	*(*uint8)(unsafe.Add(a, uint32(d+H))) = uint8(aa)
	I = 7
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	*(*uint8)(unsafe.Add(a, uint32(d+I))) = uint8(ab)
	J = 8
	K = e + J
	if K != g {
		d = d + J
		e = K
		goto o
	}
	goto c
	goto c
}
func Fn19406(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, e, h, i, j, k, l, n, f, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p, r, t, v, x, z, B, D, F, H, J, L, O, Q, S, U
	_, _, _, _, _, _, _, _, _, _ = W, Y, aa, ac, ae, ag, ai, ak, am, ao
	m.StepsLeft = a - 1
	Fn19401(m, l0+2944)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l0 + d
	e = c + 2888
	*(*int32)(unsafe.Add(b, uint32(e))) = 55424116
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+2928))))
	if h != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(e))) = 55422968
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+2900))))
	if k != 0 {
		goto f
	}
b:
	f = d - 52
	if f != -624 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1188)) = 55422796
	m.StepsLeft = a - 1
	Fn17560(m, l0+1972)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn17192(m, l0+1908)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17192(m, l0+1844)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn17192(m, l0+1780)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn17192(m, l0+1716)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17192(m, l0+1652)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn17192(m, l0+1588)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn17192(m, l0+1524)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn17192(m, l0+1460)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn17192(m, l0+1396)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn17192(m, l0+1332)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn17192(m, l0+1264)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn17192(m, l0+1200)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+752)) = 55423768
	m.StepsLeft = a - 1
	O = Fn17192(m, l0+1124)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn17192(m, l0+1060)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+988)) = 55421848
	m.StepsLeft = a - 1
	S = Fn17192(m, l0+992)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn19403(m, l0+820)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn17192(m, l0+756)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn19403(m, l0+584)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+508)) = 55421848
	m.StepsLeft = a - 1
	aa = Fn17192(m, l0+512)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+436)) = 55421848
	m.StepsLeft = a - 1
	ac = Fn17192(m, l0+440)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+364)) = 55421848
	m.StepsLeft = a - 1
	ae = Fn17192(m, l0+368)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+292)) = 55421848
	m.StepsLeft = a - 1
	ag = Fn17192(m, l0+296)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = 55421848
	m.StepsLeft = a - 1
	ai = Fn17192(m, l0+224)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+144)) = 55421848
	m.StepsLeft = a - 1
	ak = Fn17192(m, l0+148)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = 55421848
	m.StepsLeft = a - 1
	am = Fn17192(m, l0+76)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55421848
	m.StepsLeft = a - 1
	ao = Fn17192(m, l0+4)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(c+2920)))
	m.StepsLeft = a - 1
	Fn17080(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	l = *(*int32)(unsafe.Add(b, uint32(c+2892)))
	m.StepsLeft = a - 1
	Fn17080(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19616(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, c, d, g, F, q, r, G, i, H, s, t, j, k, u int32
	var v, I, J, K, L, N, w, x, O, f, e, P, l, Q, y, z int32
	var n, o, A, B, R, S, T, U, V, p, C, W, h int32
	D = l3
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < E {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G <= c {
		goto g
	}
h:
	if 32767 < c {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	w = N
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = x + 1
	*(*float64)(unsafe.Add(a, uint32(w+x<<3))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < O {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P <= f {
		goto k
	}
	p = f
	C = e
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = p + 1
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	h = W + p<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = 13
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	g = Fn17078(m, 80)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	q = 8
	base.MemoryFill(m, g+q, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	r = g + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	w = r
	goto j
g:
	if c <= 0 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn17078(m, c<<4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c < t {
		goto n
	}
	j = t
o:
	k = c << 1
	if j < k {
		goto p
	}
	u = k
q:
	v = u << 3
	if v != 0 {
		goto r
	}
s:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I != 0 {
		goto t
	}
u:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto h
n:
	j = c
	goto o
p:
	u = j
	goto q
r:
	base.MemoryCopy(m, i, s, v)
	goto s
t:
	m.StepsLeft = b - 1
	Fn17080(m, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto u
k:
	if f <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn17078(m, f<<5)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f < z {
		goto v
	}
	n = z
w:
	o = f << 1
	if n < o {
		goto x
	}
	A = o
y:
	B = A << 4
	if B != 0 {
		goto z
	}
A:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R != 0 {
		goto B
	}
e:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	p = U
	C = V
	goto l
v:
	n = f
	goto w
x:
	A = n
	goto y
z:
	base.MemoryCopy(m, l, y, B)
	goto A
B:
	m.StepsLeft = b - 1
	Fn17080(m, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn19699(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, p, f, A, B, C, D, E, F, G, H, I, J, j, g int32
	var q, r, K, L, N, O, P, s, Q, i, t, R, u, c, S, T int32
	var U, V, W, k, X, Y, Z, aa, ab, ac, l, v, n, w, ad, ae int32
	var af, ag, ah, ai, aj, ak, o, x, al int32
	var am, an, y, ao, ap, aq, d, ar, as, e int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < h {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(h == 0)&base.B2i32(y == 0) != 0 {
		e = 0
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int64, int32) int32)(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if I == 0 {
		c = j
		goto c
	}
	g = j - 1
	q = j
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(r+g<<1))))
	if K&64512 != 56320 {
		goto f
	}
	if q <= 1 {
		goto g
	}
	i = g
	t = r
h:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(t+i<<1-2))))
	if R&64512 != 55296 {
		goto i
	}
	u = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u
	c = u
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= S {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	m.StepsLeft = b - 1
	aq = m.T0[U].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = W
	d = aq
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if X <= k {
		goto l
	}
	l = k
m:
	v = 1
	n = l + v
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(w+l<<(uint(v)%32)))))
	if ad&64512 != 55296 {
		e = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ae <= n {
		goto n
	}
	o = n
	x = w
o:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(x+o<<1))))
	if al&64512 != 56320 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o + 1
	e = d
b:
	m.StepsLeft = b
	return e
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = 1
	f = h - p
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z+f<<(uint(p)%32)))))
	if A&64512 == 56320 {
		g = f
		q = h
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	m.StepsLeft = b - 1
	an = m.T0[D].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F + 1
	m.StepsLeft = b
	return an
p:
	am = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b
	return am + base.I64_extend_i32_u(f)
a:
	m.StepsLeft = b
	return 0
f:
	c = g
	goto c
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int64, int32) int32)(m, l0, ao, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if O != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		i = s
		t = Q
		goto h
	}
	c = s
	goto c
i:
	c = i
	goto c
j:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	k = c
	d = ap + base.I64_extend_i32_s(c)
	goto k
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int64, int32) int32)(m, l0, ar, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		e = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = ac
	goto m
n:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int64, int32) int32)(m, l0, as, 1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = ak
	x = aj
	goto o
}
func Fn19766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, r, ah, C, ai, aj, ak, al, am, f, an, D, k, E, ao, s int32
	var l, t, F, G, H, g, ap, I, n, aq, u, v, J, K, w, L int32
	var x, N, O, P, Q, R, h, S, ar, as, at, T, au, y, z, av int32
	var A, d, U, i, B, V, aw, ax, ay, c, W, az, X, Y, aA, o int32
	var Z, aB, aC, aD, e, aE, aF, aG, aa, aH, aI, aJ, j, aK, ab, aL int32
	var p, aM, ac, aN, aO, aP, aQ, aR, aS, aT, ad, ae, aU, q, af, aV int32
	var aW, aX, aY int32
	var aZ, a0 int64
	_ = aF
	ag = m.G0
	r = ag - 16
	m.G0 = r
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	m.StepsLeft = b - 1
	C = Fn17308(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	if l3 != 0 {
		c = l3
		goto c
	}
	f = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < f {
		goto i
	}
	k = D >> 5
j:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if E&1 != 0 {
		h = 255
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = base.I32_extend16_s(E)
	if s < 0 {
		goto k
	}
	l = s >> 5
l:
	if f < l {
		goto m
	}
	t = l
n:
	F = l - t
	if k < F {
		goto o
	}
	G = F
p:
	H = 0
	if H <= k {
		goto q
	}
	g = H
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 55428078
	m.StepsLeft = b - 1
	n = Fn17119(m, 55428078)
	a = m.M
	b = m.StepsLeft
	aq = base.B2i32(g < n)
	u = base.B2i32(n < g) - aq
	if g < n {
		goto s
	}
	v = n
t:
	if v <= 0 {
		h = u
		goto d
	}
	if s&2 != 0 {
		goto u
	}
	J = ap
v:
	K = t<<1 + J
	if K == I {
		h = u
		goto d
	}
	w = K
	L = v + 1
	x = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if N == O {
		goto x
	}
	h = int32(uint32(N-O)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 55428078
	if base.I32_extend8_s(h) == 0 {
		goto y
	}
	T = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < T {
		goto z
	}
	z = y >> 5
A:
	if uint32(z) <= uint32(T) {
		i = 65535
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto B
	}
	A = av
C:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(A+0))))
	if d&63488 != 55296 {
		i = d
		goto e
	}
	if d&1024 == 0 {
		goto D
	}
	i = d
e:
	B = i
E:
	m.StepsLeft = b - 1
	V = Fn17078(m, 152)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if V == 0 {
		c = f
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn17653(m, V, B, B)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
c:
	m.StepsLeft = b - 1
	W = Fn17078(m, 120)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if W == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	e = Fn19746(m, W, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = e
	m.StepsLeft = b - 1
	aF = Fn17198(m, e+24, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	Fn17337(m, aH, e, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn17078(m, 8)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ab != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn17080(m, j)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if c != 0 {
		goto I
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 0 < aU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 7
	q = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if q == 0 {
		goto b
	}
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+40)) = uint16(af)
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(af)
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(q))) = a0
b:
	m.G0 = r + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	if l3 != 0 {
		goto J
	}
K:
	am = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am
	goto b
J:
	m.StepsLeft = b - 1
	aj = Fn17664(m, l3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto K
i:
	k = an
	goto j
k:
	l = ao
	goto l
m:
	t = f
	goto n
o:
	G = k
	goto p
q:
	g = G
	goto r
s:
	v = g
	goto t
u:
	J = l1 + 6
	goto v
x:
	P = 2
	Q = 1
	R = L - Q
	if Q < R {
		w = w + P
		L = R
		x = x + P
		goto w
	}
	h = u
	goto d
y:
	m.StepsLeft = b - 1
	S = Fn17078(m, 152)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if S == 0 {
		c = f
		goto c
	}
	m.StepsLeft = b - 1
	as = Fn17653(m, S, 0, 1114111)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	goto c
z:
	z = au
	goto A
B:
	A = l1 + 6
	goto C
D:
	if 1 == z {
		i = d
		goto e
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if U&64512 != 56320 {
		i = d
		goto e
	}
	B = d<<10 + U - 56613888
	goto E
F:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 < aA {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 7
	o = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if o == 0 {
		goto g
	}
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+40)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(Z)
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(o))) = aZ
g:
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn17664(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	m.StepsLeft = b - 1
	Fn17310(m, aV, p, j, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	p = Fn17186(m, ab, l1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if j != 0 {
		goto M
	}
	ac = 0
N:
	if ac != 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto H
M:
	ac = c
	goto N
I:
	m.StepsLeft = b - 1
	aR = Fn17664(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn19861(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, f, Q, R, S, T, s, U, V, t, b, d, u, W, X, g int32
	var e, v, w, h, x, y, i, j, z, A, B, C, D, l, Y, k int32
	var n, E, F, Z, aa, o, ab, p, ac, G, ad, ae, af, q, H, ag int32
	var ah, ai, I, r, J, K, L, aj, ak, al, N, O int32
	var am int64
	_ = Y
	P = m.G0
	f = P - 16
	m.G0 = f
	if l1 < 0 {
		goto f
	}
	s = l0 + 480
	m.StepsLeft = c - 1
	Fn19698(m, s, base.I64_extend_i32_u(l1))
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	am = Fn19697(m, s)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	b = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	d = base.I32_wrap_i64(am)
	u = f + 12
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if t < W {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == X {
		goto c
	}
	g = b + 24
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = g + e<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if d < w {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = g + h<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < d {
		goto d
	}
	if d == w {
		goto g
	}
	if d == y {
		goto h
	}
	if e != h {
		goto i
	}
	E = e
j:
	F = (E - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	o = g + F<<2
e:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+656)) = uint8(ac)
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == ad {
		goto k
	}
	I = 1
	r = (G + I) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	J = *(*int32)(unsafe.Add(a, uint32(b+r<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+600)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = p
	L = b + r<<(uint(I)%32) + 536
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	*(*int32)(unsafe.Add(a, uint32(K)+604)) = aj
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+656)))
	if al != 0 {
		goto m
	}
	N = ak
n:
	O = N
o:
	m.G0 = f + 16
	m.StepsLeft = c
	return O
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		O = S
		goto o
	}
a:
	m.StepsLeft = c
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	o = x
	goto e
d:
	m.StepsLeft = c - 1
	Z = Fn19742(m, b, d, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = v
	goto e
i:
	i = e
	j = h
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(g+D<<(uint(A)%32))))
	Y = base.B2i32(d < l)
	if d < l {
		goto s
	}
	k = (B + 1) & C
t:
	if d < l {
		goto u
	}
	n = j
v:
	if k != n {
		i = k
		j = n
		goto p
	}
	E = k
	goto j
q:
	z = 128
	goto r
s:
	k = i
	goto t
u:
	n = D
	goto v
k:
	m.StepsLeft = c - 1
	ae = Fn19743(m, b)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 1
	ag = ae ^ H
	*(*uint8)(unsafe.Add(a, uint32(q)+656)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+600)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = q
	L = b + ai<<(uint(H)%32) + 536
	goto l
m:
	N = -1
	goto n
}
func Fn19902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, F, G, H, I, J, K, L, u, N, o, O, h int32
	var P, Q, v, R, p, S, T, f, j, q, k, U, V, W, X, Y int32
	var Z, d, w, aa, ab, x, ac, ad, ae, af, ag, y, ah, ai, z, aj int32
	var i, ak, A, al, l, am, B, an, r, ao, ap, n int32
	var aq, s, g, e, t, ar int64
	_, _, _ = J, aa, ao
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	Fn19698(m, D, base.I64_extend_i32_s(l1))
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	G = Fn19695(m, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 32 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	u = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	aq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	o = -1
	s = -1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	h = Fn19695(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h != -1 {
		goto h
	}
	w = o
	t = s
i:
	m.StepsLeft = b - 1
	aa = Fn17465(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if t < 0 {
		n = 0
		goto c
	}
	x = 1
	switch w - x {
	case 0:
		goto j
	case 1:
		n = x
		goto c
	default:
	}
k:
	n = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	J = Fn19694(m, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
h:
	if 65536 <= h {
		goto l
	}
	v = h
m:
	m.StepsLeft = b - 1
	R = Fn17622(m, c, v)
	a = m.M
	b = m.StepsLeft
	p = R
n:
	if p < 2 {
		d = o
		e = s
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	g = Fn19697(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	q = j & 65535
	if j < 0 {
		goto o
	}
	if uint32(j) <= 16447 {
		goto p
	}
	if uint32(j) <= 32703 {
		goto q
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	d = Y | Z<<16
	e = g
b:
	if p&1 != 0 {
		o = d
		s = e
		goto g
	}
	w = d
	t = e
	goto i
l:
	m.StepsLeft = b - 1
	Q = Fn17622(m, c, (int32(uint32(h)>>10)+55232)&65535)
	a = m.M
	b = m.StepsLeft
	if Q&1 == 0 {
		p = 0
		goto n
	}
	v = h&1023 | 56320
	goto m
o:
	k = q & 32767
	if uint32(k) < 16384 {
		d = k
		e = g
		goto b
	}
	if k == 32767 {
		V = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
		W = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
		d = V | W<<16
		e = g
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	d = U | k<<16 - 1073741824
	e = g
	goto b
p:
	d = int32(uint32(q)>>6) - 1
	e = g
	goto b
q:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	d = X | q<<10&33488896 - 16842752
	e = g
	goto b
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	Fn19698(m, ae, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	y = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ar = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	z = Fn19694(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if z == -1 {
		goto r
	}
	i = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 65536 <= i {
		goto t
	}
	A = i
u:
	m.StepsLeft = b - 1
	al = Fn17622(m, c, A)
	a = m.M
	b = m.StepsLeft
	l = al
v:
	if l&1 == 0 {
		r = l
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	m.StepsLeft = b - 1
	B = Fn19694(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if B != -1 {
		i = B
		goto s
	}
	r = l
d:
	m.StepsLeft = b - 1
	ao = Fn17465(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = base.B2i32(r != 0)
	goto c
r:
	r = 3
	goto d
t:
	m.StepsLeft = b - 1
	ak = Fn17622(m, c, (int32(uint32(i)>>10)+55232)&65535)
	a = m.M
	b = m.StepsLeft
	if ak&1 == 0 {
		l = 0
		goto v
	}
	A = i&1023 | 56320
	goto u
}
func Fn20137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, f, y, p, q, z, A, r, B, C, D, E, F, G, H, s int32
	var i, I, J, e, K, L, N, g, d, c, O, h, k, P, t, l int32
	var u, v, Q, R, S, T, U, V, w, W, X, Y, n, Z, aa, o int32
	var ab, j, ac, ad, ae int32
	x = m.G0
	f = x - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto h
	}
	r = p
i:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(B)
	m.StepsLeft = b - 1
	C = Fn17309(m, r, l1, f+15)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if E == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	s = H + C*12
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	if l2 <= 0 {
		goto k
	}
	if i != 0 {
		g = i
		goto c
	}
l:
	m.StepsLeft = b - 1
	e = Fn17531(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	if e != 0 {
		j = e
		goto d
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
h:
	if l2 <= 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn17298(m, 12516, 12517, 10740, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < A {
		goto a
	}
	r = q
	goto i
b:
	m.StepsLeft = b
	return
d:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == O {
		goto o
	}
	w = d
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn17315(m, W, g, w, l3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Y {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = aa + n*12
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	if 999 < uint32(l2) {
		goto a
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	goto a
j:
	if 0 < l2 {
		goto l
	}
	goto a
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn17316(m, I, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if i != 0 {
		j = i
		goto d
	}
	goto a
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+200)))
	if L == 0 {
		g = e
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	if N != 0 {
		g = e
		goto c
	}
	goto n
e:
	j = g
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
o:
	if d < 50 {
		goto r
	}
	h = d << 2
s:
	m.StepsLeft = b - 1
	k = Fn17078(m, h*12)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if k == 0 {
		goto q
	}
	if d <= 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d < t {
		goto t
	}
	l = t
u:
	if l < h {
		goto v
	}
	u = h
w:
	v = u * 12
	if v == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, k, Q, v)
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 0 {
		goto x
	}
g:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = V
	goto p
r:
	h = 100
	goto s
t:
	l = d
	goto u
v:
	u = l
	goto w
x:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn17080(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn20149(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, D, p, E, g, F, q, r, G, s, H, h, t, u, I int32
	var i, j, k, l, J, v, w, x, K, f, e, L, y, N, c, O int32
	var P, Q, R, S, T, U, z, V, W, X, A, d, Y, Z, aa, ab int32
	var ac, ad, ae, B, C, af int32
	var ag, ah, ai, aj int64
	_, _ = R, ab
	n = 0
	o = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != o {
		goto f
	}
	g = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		h = s
		goto d
	}
	H = *(*int32)(unsafe.Add(a, 12))
	v = H
	w = 0
h:
	if v == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+35)) = uint8(Z)
	ai = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	aa = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(d)+31)) = aa
	m.StepsLeft = b - 1
	ab = Fn335(m, d, w)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto b
	}
	C = d
j:
	m.StepsLeft = b - 1
	Fn4984(m, C)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m, j, i, 0, l, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	p = 1
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		i = 0
		j = o
		k = n
		l = n
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	t = 16
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	I = Fn24553(m, h+t)
	a = m.M
	b = m.StepsLeft
	if u == I {
		v = u
		w = h
		goto h
	}
	i = 1
	j = 9
	k = g
	l = t
	goto c
g:
	q = 1
	m.StepsLeft = b - 1
	r = Fn708(m, g, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto d
	}
	i = q
	j = 9
	k = g
	l = 16
	goto c
i:
	m.StepsLeft = b - 1
	x = Fn17520(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn24553(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	y = e + 16
	if f != 0 {
		goto k
	}
l:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(N)
	m.StepsLeft = b - 1
	c = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(P)
	ag = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	Q = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(c)+31)) = Q
	m.StepsLeft = b - 1
	R = Fn335(m, c, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	z = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A == 0 {
		C = e
		goto j
	}
	goto b
k:
	base.MemoryCopy(m, y, x, f)
	goto l
}
func Fn20588(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, c, g, q, h, r, s, t, u, v float64
	var w, d, x, y, e, z, f, A float64
	var B, C, D, E, F, G, H, I, J int32
	if l4 != 0 {
		goto b
	}
	i = float64(-6.283185307179586)
c:
	j = base.F64_mul(l3, float64(8.64e+07))
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	k = m.T0[C].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = base.F64_sub(l2, k)
	n = float64(6.283185307179586)
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = base.F64_div(base.F64_mul(j, base.F64_add(i, base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(l, n)), float64(-6.283185307179586)), l))), n)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(o, base.F64_ceil(p))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(E)
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = c
	g = p
	q = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	h = m.T0[G].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = float64(3.141592653589793)
	s = base.F64_add(base.F64_sub(h, q), r)
	t = float64(6.283185307179586)
	u = float64(-6.283185307179586)
	v = float64(-3.141592653589793)
	w = base.F64_add(base.F64_sub(l2, h), r)
	d = base.F64_mul(base.F64_abs(base.F64_div(g, base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(s, t)), u), s), v))), base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(w, t)), u), w), v))
	if base.F64_gt(base.F64_abs(d), base.F64_abs(g)) != 0 {
		goto f
	}
	z = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(z, base.F64_ceil(d))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(J)
	f = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = f
	if base.F64_gt(base.F64_abs(d), float64(60000)) != 0 {
		g = d
		q = h
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A
b:
	i = float64(0)
	goto c
a:
	m.StepsLeft = b
	return float64(0)
f:
	x = base.F64_ceil(base.F64_mul(j, float64(0.125)))
	if l4 != 0 {
		goto g
	}
	y = base.F64_neg(x)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(o, y)
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(I)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = e
	goto d
g:
	y = x
	goto h
}
func Fn21079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aM, r, U, s, V, aN, o, aO, t, u, c, aP, aQ, aR, v int32
	var W, w, aS, x, j, aT, y, z, X, Y, Z, aa, ab, A, ac, B int32
	var C, ad, D, ae, af, ag, f, p, E, d, ah, ai, aj, F, ak, g int32
	var al, e, am, aU, aV, aW, an, aX, G, H, aY, I, J, aZ, k, ao int32
	var K, ap, a0, L, q, aq, ar, N, as, at, au, h, a1, av, O, a2 int32
	var l, a3, P, Q, aw, ax, R, ay, S, az, aA, aB, aC, aD, n, aE int32
	var a4, a5, a6, i, a7, a8, a9, ba, bb, aF, aG, bc, bd, be, bf, bg int32
	var bh, aH, bi, aI, aJ, bj, aK, bk, aL int32
	T = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T < aM {
		goto c
	}
	r = 0
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	s = base.I32_extend16_s(U)
	V = -2
	if U&17 != 0 {
		o = r
		goto f
	}
	if s&2 != 0 {
		o = l1 + 6
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aN
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s < 0 {
		goto n
	}
	t = s >> 5
o:
	if t <= 0 {
		w = r
		goto g
	}
	u = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(c) <= 255 {
		goto q
	}
	if uint32(c) < 8206 {
		goto h
	}
	if uint32(c) <= 12336 {
		goto r
	}
	if 264 < uint32((c+706)&65535) {
		goto h
	}
	v = base.B2i32(uint32((c+443)&65535) < 65275)
i:
	if v != 0 {
		w = r
		goto g
	}
h:
	W = u + 2
	if uint32(W) < uint32(o+t<<1) {
		u = W
		goto p
	}
	w = 1
g:
	if w == 0 {
		f = V
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if x < 0 {
		goto s
	}
	j = x >> 5
t:
	if j <= 0 {
		f = V
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x&2 != 0 {
		goto u
	}
	y = aT
v:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if z == 48 {
		goto w
	}
	if 8 < uint32((z-49)&65535) {
		f = -1
		goto b
	}
	Z = z - 48
	if j == 1 {
		f = Z
		goto b
	}
	aa = 0
	ab = Z
x:
	A = j - 1
	ac = aa
	B = y + 2
	C = ab
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto z
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if 9 < uint32((ad-48)&65535) {
		goto A
	}
	if 214748363 < C {
		goto B
	}
	D = ac
C:
	ae = C*10 + ad - 48
	af = A - 1
	if af != 0 {
		A = af
		ac = D
		B = B + 2
		C = ae
		goto y
	}
	if D&255 != 0 {
		goto D
	}
	ag = ae
E:
	f = ag
b:
	p = f
j:
	if p < -1 {
		goto F
	}
	E = l0 + 532
	d = T
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if d != 0 {
		goto G
	}
	F = 0
H:
	ak = F
	g = ah + F<<4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	e = ak + al
	am = g + 16
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	switch aU - al {
	case 0:
	default:
		ak = e
		g = am
		goto I
	case 4:
		goto J
	}
c:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL
	goto c
n:
	t = aO
	goto o
q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))))
	v = aP & 1
	goto i
r:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+-8192)>>5))+uint32(_consts[130]))))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[131])))
	v = int32(uint32(aR)>>(uint(c)%32)) & 1
	goto i
s:
	j = aS
	goto t
u:
	y = l1 + 6
	goto v
w:
	X = 1
	Y = 0
	if j != X {
		aa = X
		ab = Y
		goto x
	}
	f = Y
	goto b
z:
	p = -1
	goto j
A:
	p = -1
	goto j
B:
	D = 1
	goto C
D:
	ag = -2
	goto E
F:
	aL = 1
	goto k
G:
	ai = *(*int32)(unsafe.Add(a, uint32(ah+d<<4)+12))
	if d < ai {
		goto K
	}
	aj = d
L:
	F = aj
	goto H
K:
	aj = ai
	goto L
J:
	if e-1 < -1 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aV {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aW == 8 {
		goto M
	}
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(g+42))))
	if p != a4 {
		d = e
		goto d
	}
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	m.StepsLeft = b - 1
	i = m.T0[a6].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if i == 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a8 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if aF != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	aG = Fn17298(m, 11149, 10740, 13289, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = aG
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bd {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 10741
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	aH = bh
R:
	m.StepsLeft = b - 1
	Fn17312(m, aH, e, i, l3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if aI == 0 {
		goto S
	}
	aK = aI
T:
	m.StepsLeft = b - 1
	Fn17314(m, aK, e, 1, l3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = e
	goto d
M:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if an&1 != 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+36)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g+40))))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = base.I32_extend16_s(an)
	if I&2 != 0 {
		goto V
	}
	J = aY
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I < 0 {
		goto X
	}
	k = I >> 5
Y:
	ao = 0
	if ao < k {
		goto Z
	}
	K = ao
aa:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if ap&1 != 0 {
		n = 255
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	L = base.I32_extend16_s(ap)
	if L < 0 {
		goto ab
	}
	q = L >> 5
ac:
	if G < q {
		goto ad
	}
	aq = q
ae:
	ar = 0
	if ar <= G {
		goto af
	}
	N = ar
ag:
	as = q - N
	if H < as {
		goto ah
	}
	at = as
ai:
	au = 0
	if au <= H {
		goto aj
	}
	h = au
ak:
	if J == 0 {
		goto al
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	av = k >> 31 & k << 1
	O = J + av
	if K < 0 {
		goto am
	}
	l = K
an:
	a3 = base.B2i32(h < l)
	P = base.B2i32(l < h) - a3
	if h < l {
		goto ao
	}
	Q = l
ap:
	if Q <= 0 {
		n = P
		goto e
	}
	if L&2 != 0 {
		goto aq
	}
	aw = a1
ar:
	ax = N<<1 + aw
	if ax == O {
		n = P
		goto e
	}
	R = ax
	ay = Q + 1
	S = O
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if az == aA {
		goto at
	}
	n = int32(uint32(az-aA)>>15) | 1
e:
	aE = base.I32_extend8_s(n)
au:
	if aE != 0 {
		d = e
		goto d
	}
	goto l
U:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+536)))
	if (aX^-1)&1 != 0 {
		d = e
		goto d
	}
	goto l
V:
	J = l1 + 6
	goto W
X:
	k = aZ
	goto Y
Z:
	K = k
	goto aa
ab:
	q = a0
	goto ac
ad:
	aq = G
	goto ae
af:
	N = aq
	goto ag
ah:
	at = H
	goto ai
aj:
	h = at
	goto ak
al:
	aE = base.I32_extend8_s(base.B2i32(h != 0))
	goto au
am:
	m.StepsLeft = b - 1
	a2 = Fn17119(m, O+av)
	a = m.M
	b = m.StepsLeft
	l = a2
	goto an
ao:
	Q = h
	goto ap
aq:
	aw = l0 + 538
	goto ar
at:
	aB = 2
	aC = 1
	aD = ay - aC
	if aC < aD {
		R = R + aB
		ay = aD
		S = S + aB
		goto as
	}
	n = P
	goto e
a:
	m.StepsLeft = b
	return
N:
	aL = 7
	goto k
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto m
P:
	aH = aF
	goto R
Q:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto m
S:
	m.StepsLeft = b - 1
	aJ = Fn17298(m, 11149, 10740, 0, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = aJ
	aK = aJ
	goto T
}
func Fn21721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, i, B, d, e, C, n, D, E, o, p, f, F, q, G int32
	var H, r, s, I, g, J, t, u, v, K, h, L, N, j, O, P int32
	var k, Q, R, l, w, S, T, U, V, x, W, y, X, Y, z, Z int32
	var aa, ab, ac int32
	A = m.G0
	c = A - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[108]))
	o = E
	p = 6
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if l2 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	r = H
	s = 6
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	g = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	u = 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if K&u == t {
		k = v
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, h, N, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if O&64 != 0 {
		k = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	k = h
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = c - -64
	w = 0
	m.StepsLeft = b - 1
	Fn3258(m, k, Q, R, l, 4, c, w, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if T != 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if x != 10 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if X != 4 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = Y
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = z
c:
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = B - i
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto l
	}
m:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(D)
	o = e
	p = 262
	goto e
a:
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, n, i, d)
	goto m
f:
	m.StepsLeft = b - 1
	f = Fn5032(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = f + 16
	if l3 != 0 {
		goto n
	}
o:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+q))) = uint8(G)
	r = f
	s = 262
	goto g
n:
	base.MemoryCopy(m, q, l2, l3)
	goto o
h:
	m.StepsLeft = b - 1
	Fn21723(m, l, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
j:
	if x != 4 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+48))
	z = W
	goto k
}
func Fn21987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	i := m.StepsLeft
	d := m.M
	var p, w, j, f, g, q, h, r, n, s, x, e, t, y, z, a int32
	var u, k, v, o, l, b, c int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)))
	w = *(*int32)(unsafe.Add(d, uint32(l1)))
	j = p + w
	f = p
	g = l2
d:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if base.B2i32(uint32(l2+l3<<2) <= uint32(g))|base.B2i32(uint32(j) <= uint32(f)) == 0 {
		goto e
	}
	n = f
	s = g
f:
	*(*int32)(unsafe.Add(d, uint32(l1))) = j - n
	*(*int32)(unsafe.Add(d, uint32(l0))) = n
	m.StepsLeft = i
	return (s - l2) >> 2
a:
	*(*int32)(unsafe.Add(d, uint32(g))) = c
	f = b
	g = g + 4
	goto d
b:
	b = q
	c = l
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(d, uint32(f)+1)))
	e = f + 2
	t = 1
	y = int32(*(*uint16)(unsafe.Add(d, uint32(x<<(uint(t)%32))+uint32(_consts[132]))))
	z = int32(*(*uint16)(unsafe.Add(d, uint32(h<<(uint(t)%32))+uint32(_consts[133]))))
	a = y + z
	if uint32(a) <= 137 {
		goto h
	}
	if uint32(a-1128) <= 93 {
		k = a<<1 + 55591312
		goto c
	}
	if 7807 < uint32(a) {
		goto i
	}
j:
	k = a<<1 + 55510128
c:
	v = int32(*(*uint16)(unsafe.Add(d, uint32(k))))
	if v != 0 {
		b = e
		c = v
		goto a
	}
k:
	o = -1
	if base.B2i32(h == 160)|base.B2i32(uint32(h-253) < 3) != 0 {
		l = o
		goto b
	}
	if h != 128 {
		b = e
		c = o
		goto a
	}
	l = o
	goto b
e:
	q = f + 1
	h = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	r = base.I32_extend8_s(h)
	if 0 <= r {
		goto l
	}
	if uint32((r+95)&255) <= 62 {
		goto m
	}
	if q != j {
		goto g
	}
	*(*int32)(unsafe.Add(d, uint32(g))) = -1
	n = j
	s = g + 4
	goto f
l:
	l = h
	goto b
m:
	l = h + 65216
	goto b
n:
	if 1880 <= uint32(a-8836) {
		goto k
	}
	b = e
	c = a + 48508
	goto a
i:
	u = a << 1
	if uint32(a-8272) <= 375 {
		k = u + 55577552
		goto c
	}
	if 387 < uint32(a-10716) {
		goto n
	}
	k = u + 55573416
	goto c
h:
	switch a - 31 {
	case 0:
		b = e
		c = 65340
		goto a
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	switch a - 80 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if a == 60 {
		goto s
	}
	if a != 137 {
		goto j
	}
	b = e
	c = 65506
	goto a
r:
	b = e
	c = 65505
	goto a
q:
	b = e
	c = 65504
	goto a
s:
	b = e
	c = 65293
	goto a
p:
	b = e
	c = 8741
	goto a
o:
	b = e
	c = 65374
	goto a
}
func Fn22002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, u, p, v, w, l, n, i, d, j, f, e, o, x int32
	var y, z, A, B, C, D, g, q, E, F, G, H, h, I, r, J int32
	var K, L, k, N, O int32
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	p = l1 << 1
	m.StepsLeft = c - 1
	v = Fn21896(m, l2, b+12, b+8, p)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto d
	}
	l = l0
	n = l1
	i = p + 2
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = O
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) <= 969 {
		goto g
	}
	j = d << 2
	if uint32(d+-8192) <= 1602 {
		f = j + 55962240
		goto b
	}
	if uint32(d-12032) <= 1237 {
		f = j + 55953296
		goto b
	}
	if uint32(d-19712) <= 21157 {
		f = j + 55927536
		goto b
	}
	if 485 < uint32(d-65024) {
		goto h
	}
	f = j + 55830928
b:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e != 0 {
		goto i
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
	m.StepsLeft = c - 1
	Fn22143(m, d, 14048, l2)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	m.StepsLeft = c - 1
	C = Fn21896(m, l2, b+12, b+8, i-4)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
k:
	l = l + 4
	n = n - 1
	i = i - 2
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto k
i:
	if uint32(e) <= 131071 {
		goto l
	}
	m.StepsLeft = c - 1
	G = Fn21896(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = 142
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(I)
	r = 128
	J = e | r
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(J)
	K = int32(uint32(e)>>16) - 96
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(K)
	L = int32(uint32(e)>>8) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(L)
	k = h + 4
	goto c
g:
	f = d<<2 + 55991120
	goto b
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(x)
	k = o + 1
	goto c
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint32(e) <= 127) {
		q = 128
		E = e | q
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(E)
		F = int32(uint32(e)>>8) | q
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(F)
		k = g + 2
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	k = g + 1
	goto c
}
func Fn22145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, f, w, x, i, y, z, A, j, B, l, C, D int32
	var d, n, E, o, F, p, q, r, g, h, k, s, G, e, H, I int32
	var J int32
	var K, L int64
	t = m.G0
	c = t - 48
	m.G0 = c
	u = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if u == 0 {
		goto g
	}
	if uint32(l0) <= 2 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
	if l0 != 3 {
		goto a
	}
	d = l1
i:
	if d == 0 {
		goto a
	}
	if l0 == 2 {
		r = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[135]))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	o = Fn5042(m, n+16, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l0 != 3 {
		goto j
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = q
	g = d
	h = o
	k = q
d:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	L = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	m.StepsLeft = b - 1
	e = Fn22146(m, c+8, c+32, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = e
	if e != 0 {
		goto k
	}
	if k != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4984(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
e:
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn886(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[141])) = 0
	g = r
	h = 56190156
	k = 1
	goto d
h:
	m.StepsLeft = b - 1
	f = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = 775
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	m.StepsLeft = b - 1
	Fn1372(m, c+32)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[144])) = 775
	*(*int32)(unsafe.Add(a, _consts[145])) = f
	j = *(*int32)(unsafe.Add(a, _consts[146]))
	if j == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn5041(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	r = l
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[147])) = 775
	*(*int32)(unsafe.Add(a, _consts[148])) = f
	i = *(*int32)(unsafe.Add(a, _consts[149]))
	if i == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn5041(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = z
	goto i
j:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = p
	g = d
	h = o
	k = p
	goto d
k:
	switch l0 - 2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = e
	goto f
o:
	*(*int32)(unsafe.Add(a, _consts[136])) = e
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[141])) = e
	goto e
}
func Fn22982(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, c, H, l, n, I, o, J, p, q, K, L, i, r, s int32
	var t, u, v, w, x, N, y, z, O, P, Q, R, S, e, d, T int32
	var f, U, A, V, W, X, Y, g, Z, B, aa, ab, ac, ad, ae, C int32
	var af, D, j, ag, k, ah int32
	var E, ai, F int64
	h = 0
	G = m.G0
	c = G - 80
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	l = 1
	if H != l {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 1 {
		goto g
	}
	q = l0 + 48
	m.StepsLeft = b - 1
	K = Fn726(m, q, c+32, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto h
	}
	r = 9
i:
	if i != 0 {
		goto j
	}
	s = 13
k:
	t = q
	u = r
	v = i
	w = 1
	x = s
l:
	m.StepsLeft = b - 1
	Fn691(m, u, w, v, x, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y-8)))
	O = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if O == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = e + 28
	T = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if T != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	ai = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	F = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	if base.I32_wrap_i64(F) == 57624496 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if j != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if k == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	goto b
f:
	n = 1
	m.StepsLeft = b - 1
	Fn690(m, n, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		o = 0
		t = o
		u = l
		v = h
		w = h
		x = o
		goto l
	}
a:
	m.StepsLeft = b
	return
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	goto e
h:
	r = 11
	goto i
j:
	s = 0
	goto k
m:
	P = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8754682, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn727(m, c+12)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	f = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if f == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	A = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4683(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn727(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if g == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	B = Z - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ab&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4683(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	goto o
t:
	m.StepsLeft = b - 1
	Fn4422(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
u:
	m.StepsLeft = b - 1
	Fn4422(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	C = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, C, D, int32(156))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	goto s
}
func Fn23004(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, f, c, H, I, J, g, K, L, t, N, O, P, u, Q int32
	var R, S, T, U, V, v, W, w, x, X, Y, Z, aa, h, e, ab int32
	var y, ac, i, j, k, ad, z, l, n, o, A, B, C, p, D, q int32
	var E, ae, af, ag, r, F, ah, ai, aj, ak, al, am, s int32
	_ = al
	G = m.G0
	d = G - 48
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn5020(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.MemoryCopy(m, c, f, int32(240))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+236)))
	J = I & 65279
	*(*uint16)(unsafe.Add(a, uint32(c)+236)) = uint16(J)
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if K&64 == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn23177(m, c+208)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4557(m, d, 112, 14874, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4624(m, d, f+36, 14875)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4622(m, d, 14876, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.MemoryCopy(m, c+36, d, int32(44))
	v = 0
	m.StepsLeft = b - 1
	Fn4557(m, c+124, 4, v, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = c + 80
	x = 0
	m.StepsLeft = b - 1
	Fn4557(m, w, 4, x, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4624(m, w, f+80, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[151]))
	aa = *(*int32)(unsafe.Add(a, _consts[152]))
	h = Z * 24
	e = aa
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	af = Fn4589(m, 57653052, ae, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		s = -1
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[153])) = 0
	r = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == r {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	ai = Fn4596(m, 57653100, ah, F, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	al = Fn4612(m, 57653052, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = -1
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	O = Fn5042(m, t, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	goto i
j:
	m.StepsLeft = b - 1
	Q = Fn5041(m, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = Q
	goto k
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if ab == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != j {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(y))) = c
b:
	E = 24
	h = h - E
	e = e + E
	goto l
n:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != ad {
		goto b
	}
	z = 16
	l = 0
	if k == l {
		q = l
		goto e
	}
	n = i + z
	o = j + z
	A = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto q
	}
	q = B - C
e:
	if q != 0 {
		goto b
	}
	goto o
q:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto p
	}
	q = l
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	s = r
	goto c
}
func Fn23789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, c, ab, J, ac, ad, g, l, ae, n, K, o, p, q, r int32
	var af, ag, L, N, s, O, ah, t, u, v, P, w, x, y, z, ai int32
	var aj, Q, R, A, S, ak, T, U, B, V, C, D, E, F, al, am int32
	var W, X, G, an, ao, f, ap, aq, ar, as, h, Y, e, at, i, d int32
	var au, av, aw, H, j, ax, ay, az, aA, aB, I, aC, Z, aD int32
	_ = ar
	k = 0
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	if l2 != 0 {
		goto i
	}
	J = 9027404
j:
	m.StepsLeft = b - 1
	ac = Fn728(m, ab, J, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[155]))
	f = ao
b:
	if l2 == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ap != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8927027
d:
	aq = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	ar = Fn737(m, l1, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	e = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = 0
	base.MemoryFill(m, e, i, int32(60))
	m.StepsLeft = b - 1
	d = Fn6170(m, 56354616, e, i, i, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d == 0 {
		goto l
	}
	if d == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aw != 0 {
		goto m
	}
	H = 1
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = 1048578
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = H
e:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 0
	if Y != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB)+108)) = 1
o:
	I = e
p:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(h-8))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(h-276))) = f
	Z = h - 280
	*(*int32)(unsafe.Add(a, uint32(Z))) = I
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(h-10))) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Z
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	J = 8527719
	goto j
a:
	m.StepsLeft = b
	return
k:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l != 10 {
		goto q
	}
	n = 8968130
	K = g + 16
	if K == n {
		goto r
	}
	o = K
	p = n
	q = 10
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto t
	}
	r = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[157]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[157]))))
	if L == N {
		o = o + r
		p = p + r
		q = q - r
		goto s
	}
	s = L - N
f:
	if s == 0 {
		f = n
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = O
	u = ah
u:
	if u == 5 {
		goto v
	}
	T = t
	U = u
w:
	if U == 8 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8655782, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
q:
	if l != 0 {
		t = g
		u = l
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, _consts[155]))
	f = ae
	goto b
r:
	s = 0
	goto f
t:
	s = 0
	goto f
v:
	v = 8932481
	P = t + 16
	if P == v {
		goto z
	}
	w = P
	x = v
	y = 5
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto B
	}
	z = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[157]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[157]))))
	if Q == R {
		w = w + z
		x = x + z
		y = y - z
		goto A
	}
	A = Q - R
g:
	if A == 0 {
		f = v
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S
	U = ak
	goto w
z:
	A = 0
	goto g
B:
	A = 0
	goto g
x:
	B = 8876140
	V = T + 16
	if V == B {
		goto C
	}
	C = V
	D = B
	E = 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto E
	}
	F = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[157]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[157]))))
	if W == X {
		C = C + F
		D = D + F
		E = E - F
		goto D
	}
	G = W - X
h:
	if G == 0 {
		f = B
		goto b
	}
	goto y
C:
	G = 0
	goto h
E:
	G = 0
	goto h
l:
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = 0
	goto p
m:
	m.StepsLeft = b - 1
	Fn5281(m, d, 1048578)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	m.StepsLeft = b - 1
	ay = Fn5041(m, Y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	goto o
}
func Fn24149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, h, D, E, ah, o, e, F, t, j, u, k, v, G, ai, aj int32
	var w, H, I, J, x, y, ak, al, am, K, L, p, f, an, q, N int32
	var z, g, ao, ap, aq, ar, as, O, P, c, at, Q, R, au, av, S int32
	var aw, ax, ay, r, az, aA, A, B, aB, aC, T, aD, U, V, C, W int32
	var X, aE, Y, s, aF, l, aG, Z, aH, aI, aa, ab, ac, aJ, n, aK int32
	var ad, aL, aM, aN, i, aO, aP, ae, af, aQ, d int32
	_ = aM
	ag = m.G0
	h = ag - 4112
	m.G0 = h
	D = 35
	m.StepsLeft = a - 1
	E = Fn24545(m, l1, D)
	b = m.M
	a = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ah == D {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	e = 0
	F = int32(*(*uint8)(unsafe.Add(b, _consts[158])))
	if F != 0 {
		goto k
	}
	J = l1
l:
	x = J
	y = 0
f:
	m.StepsLeft = a - 1
	ak = Fn24439(m, y)
	b = m.M
	a = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	m.StepsLeft = a - 1
	am = Fn24439(m, al)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn24553(m, o)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		d = e
		goto b
	}
	if ak-am != 0 {
		goto m
	}
	L = 6
n:
	p = l1 + L
	m.StepsLeft = a - 1
	f = Fn24553(m, p)
	b = m.M
	a = m.StepsLeft
	if 4095 < uint32(f) {
		d = e
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if an != 114 {
		d = e
		goto b
	}
	q = f - K
	if q != 0 {
		goto o
	}
p:
	N = h + 16
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(N+q))) = uint8(z)
	m.StepsLeft = a - 1
	g = Fn1612(m, p, q, z, z)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn1446(m, N)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto q
	}
	P = 16
	m.StepsLeft = a - 1
	c = Fn24134(m, h+P, P, h+12)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		i = e
		goto c
	}
	if l5 == 0 {
		goto d
	}
	Q = 8562830
	R = 8742083
	au = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	m.StepsLeft = a - 1
	av = Fn24553(m, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn4554(m, au, Q, av)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(b, uint32(S)))
	m.StepsLeft = a - 1
	ax = Fn24553(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn4554(m, aw, R, ax)
	b = m.M
	a = m.StepsLeft
	r = ay
s:
	if r == 0 {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(r)+8)))
	if az == 6 {
		goto t
	}
u:
	X = 0
	m.StepsLeft = a - 1
	Fn24279(m, X, 2, 8741971, X)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	Y = 0
	m.StepsLeft = a - 1
	s = Fn24143(m, c, o+1, Y)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if s != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	aM = Fn24109(m, c)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = Y
c:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if aO&64 != 0 {
		d = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(b, uint32(g)))
	ae = aP - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = ae
	if ae != 0 {
		d = i
		goto b
	}
	af = i
w:
	m.StepsLeft = a - 1
	Fn4984(m, g)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = af
b:
	m.G0 = h + 4112
	m.StepsLeft = a
	return d
h:
	o = E
	goto i
j:
	d = 0
	goto b
k:
	t = 8975432
	j = l1
	u = 5
	k = F
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	G = 0
	if base.B2i32(v == G)|base.B2i32(u == G) != 0 {
		x = j
		y = k
		goto f
	}
	if k != v {
		goto y
	}
z:
	w = 1
	H = j + w
	I = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if I != 0 {
		t = t + w
		j = H
		u = u - w
		k = I
		goto x
	}
	J = H
	goto l
y:
	m.StepsLeft = a - 1
	ai = Fn24439(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aj = Fn24439(m, v)
	b = m.M
	a = m.StepsLeft
	if ai != aj {
		x = j
		y = k
		goto f
	}
	goto z
m:
	L = 0
	goto n
o:
	base.MemoryCopy(m, h+16, p, q)
	goto p
a:
	m.StepsLeft = a
	return 0
q:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if ar&64 != 0 {
		d = e
		goto b
	}
	as = *(*int32)(unsafe.Add(b, uint32(g)))
	O = as - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = O
	if O == 0 {
		af = e
		goto w
	}
	d = e
	goto b
r:
	r = 0
	goto s
t:
	aA = *(*int32)(unsafe.Add(b, uint32(r)))
	A = aA + 16
	if c == 0 {
		C = -1
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if B != 0 {
		goto A
	}
	T = 0
B:
	m.StepsLeft = a - 1
	Fn24566(m, T)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aD == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	U = Fn24549(m, A)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = U
	if U != 0 {
		C = 0
		goto e
	}
	m.StepsLeft = a - 1
	Fn23968(m, c+8, 14, 0)
	b = m.M
	a = m.StepsLeft
	W = -1
C:
	if W == 0 {
		goto d
	}
	goto u
e:
	W = C
	goto C
A:
	m.StepsLeft = a - 1
	aB = Fn24553(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn24538(m, B, aB)
	b = m.M
	a = m.StepsLeft
	aC = *(*int32)(unsafe.Add(b, uint32(c)+28))
	T = aC
	goto B
g:
	V = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = V
	C = V
	goto e
v:
	m.StepsLeft = a - 1
	l = Fn5007(m)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(l))) = c
	Z = 0
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = Z
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 0
	if s == Z {
		goto D
	}
	aH = *(*int32)(unsafe.Add(b, uint32(s)+12))
	aI = *(*int32)(unsafe.Add(b, uint32(aH)+24))
	aa = int32(uint32(aI)>>6) & 1
E:
	if 0 < aa {
		goto F
	}
	ab = 56365180
G:
	m.StepsLeft = a - 1
	ac = Fn3170(m, ab, l, 0, l2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l4 == 0 {
		i = ac
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn5032(m, (f+24)&8184)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 94489280513
	ad = n + 16
	if f != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(b, uint32(l4))) = n
	aL = 0
	*(*uint8)(unsafe.Add(b, uint32(ad+f))) = uint8(aL)
	i = ac
	goto c
D:
	aa = -1
	goto E
F:
	ab = 56365144
	goto G
H:
	base.MemoryCopy(m, ad, p, f)
	goto I
}
func Fn24581(m *base.Module, l0 int64, l1 int64) float64 {
	b := m.M
	var E, a, f, F, G, p, c, u, g, v, H int32
	var h, i, n, w, j, x, y, d, z, q, r, I, J, A, s, t int64
	var K, B, o, C, e, D, k, l int64
	_ = G
	E = m.G0
	a = E - 32
	m.G0 = a
	h = l1 & 281474976710655
	i = int64(uint64(l1)>>48) & 32767
	f = base.I32_wrap_i64(i)
	if uint32(f-15361) <= 2045 {
		n = h<<4 | int64(uint64(l0)>>60)
		w = l0 & 1152921504606846975
		if 576460752303423489 <= uint64(w) {
			j = n + 1
		} else {
			if w != 576460752303423488 {
				j = n
			} else {
				j = n&1 + n
			}
		}
		F = base.B2i32(4503599627370495 < uint64(j))
		if 4503599627370495 < uint64(j) {
			x = 0
		} else {
			x = j
		}
		k = x
		l = base.I64_extend_i32_u(F) + base.I64_extend_i32_u(f-15360)
	} else {
		if base.B2i32(l0|h == 0)|base.B2i32(i != 32767) == 0 {
			k = h<<4 | int64(uint64(l0)>>60) | 2251799813685248
			l = 2047
		} else {
			if 17406 < uint32(f) {
				k = 0
				l = 2047
			} else {
				G = base.B2i32(i == 0)
				if i == 0 {
					p = 15360
				} else {
					p = 15361
				}
				c = p - f
				if 112 < c {
					y = 0
					k = y
					l = y
				} else {
					if i == 0 {
						d = h
					} else {
						d = h | 281474976710656
					}
					if f != p {
						u = a + 16
						g = 128 - c
						if g&64 != 0 {
							q = 0
							r = l0 << (uint(base.I64_extend_i32_u(g+-64)) % 64)
						} else {
							if g == 0 {
								q = l0
								r = d
							} else {
								z = base.I64_extend_i32_u(g)
								q = l0 << (uint(z) % 64)
								r = d<<(uint(z)%64) | int64(uint64(l0)>>(uint(base.I64_extend_i32_u(64-g))%64))
							}
						}
						*(*int64)(unsafe.Add(b, uint32(u))) = q
						*(*int64)(unsafe.Add(b, uint32(u)+8)) = r
						I = *(*int64)(unsafe.Add(b, uint32(a)+16))
						J = *(*int64)(unsafe.Add(b, uint32(a)+24))
						v = base.B2i32(I|J != 0)
					} else {
						v = 0
					}
					if c&64 != 0 {
						s = int64(uint64(d) >> (uint(base.I64_extend_i32_u(c+-64)) % 64))
						t = 0
					} else {
						if c == 0 {
							s = l0
							t = d
						} else {
							A = base.I64_extend_i32_u(c)
							s = d<<(uint(base.I64_extend_i32_u(64-c))%64) | int64(uint64(l0)>>(uint(A)%64))
							t = int64(uint64(d) >> (uint(A) % 64))
						}
					}
					*(*int64)(unsafe.Add(b, uint32(a))) = s
					*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
					K = *(*int64)(unsafe.Add(b, uint32(a)+8))
					B = *(*int64)(unsafe.Add(b, uint32(a)))
					o = K<<4 | int64(uint64(B)>>60)
					C = base.I64_extend_i32_u(v) | B&1152921504606846975
					if 576460752303423489 <= uint64(C) {
						e = o + 1
					} else {
						if C != 576460752303423488 {
							e = o
						} else {
							e = o&1 + o
						}
					}
					H = base.B2i32(4503599627370495 < uint64(e))
					if 4503599627370495 < uint64(e) {
						D = e ^ 4503599627370496
					} else {
						D = e
					}
					k = D
					l = base.I64_extend_i32_u(H)
				}
			}
		}
	}
	m.G0 = a + 32
	return base.F64_reinterpret_i64(l1&int64(-9223372036854775807-1) | l<<52 | k)
}
func Fn24644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, c, t, N, u, O, n, P, v, Q, R, w, x, y, z int32
	var S, A, T, B, U, V, W, C, o, X, Y, Z, aa, d, ab, ac int32
	var h, D, e, E, F, ad, ae, p, q, af, r, ag, ah int32
	var g, f, i, j, k, G, l, H, I, J float64
	var K int64
	s = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	t = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != t {
		goto h
	}
	n = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P&254 == 4 {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	Q = Fn719(m, n, c+28, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	w = 9
	x = n
	y = v
	z = 22
j:
	m.StepsLeft = b - 1
	Fn691(m, w, y, 0, z, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto k
	}
	B = T
l:
	m.StepsLeft = b - 1
	U = Fn737(m, c+8, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = W - 8
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if X == 4 {
		goto m
	}
	g = *(*float64)(unsafe.Add(a, uint32(o)))
	aa = m.G0
	d = aa - 32
	m.G0 = d
	f = base.F64_trunc(g)
	if base.F64_ne(f, f)|base.F64_gt(f, float64(2.147483647e+09))|base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_s(f)
	i = base.F64_mul(base.F64_copysign(base.F64_sub(g, f), g), float64(1e+06))
	K = base.I64_reinterpret_f64(i)
	D = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if uint32(D) <= 1074 {
		goto o
	}
	I = i
p:
	J = I
q:
	e = base.I32_trunc_sat_f64_s(J)
	E = e >> 31
	if e^E-E == 1000000 {
		goto r
	}
	if 0 <= e {
		p = e
		q = h
		goto d
	}
	if h == -2147483648 {
		goto s
	}
	p = e + 1000000
	q = h - 1
d:
	m.StepsLeft = b - 1
	Fn1147(m, C, q, p)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = 1
e:
	m.G0 = d + 32
	if r != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
h:
	u = 1
	m.StepsLeft = b - 1
	Fn690(m, u, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		w = t
		x = s
		y = s
		z = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	goto c
k:
	B = A
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1147(m, C, Y, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = g
	ab = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	Fn701(m, ab, 1, 8602801, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	goto e
o:
	if uint32(D) <= 1021 {
		goto t
	}
	j = base.F64_abs(i)
	k = base.F64_sub(base.F64_add(base.F64_add(j, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), j)
	if base.F64_gt(k, float64(0.5)) != 0 {
		goto u
	}
	G = base.F64_add(j, k)
	if base.F64_le(k, float64(-0.5)) == 0 {
		l = G
		goto g
	}
	l = base.F64_add(G, float64(1))
g:
	if K < 0 {
		goto v
	}
	H = l
w:
	I = H
	goto p
t:
	J = base.F64_mul(i, float64(0))
	goto q
u:
	l = base.F64_add(base.F64_add(j, k), float64(-1))
	goto g
v:
	H = base.F64_neg(l)
	goto w
r:
	if e <= 0 {
		goto x
	}
	F = 1
y:
	p = 0
	q = F + h
	goto d
x:
	F = -1
	goto y
s:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = g
	ad = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	Fn701(m, ad, 1, 8602801, d+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = 0
	goto e
}
func Fn24826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, f, H, o, I, J, h, K, i, p, L, N, n, O, P int32
	var Q, q, R, r, j, S, g, T, U, d, V, W, s, X, Y, e int32
	var Z, aa, ab, ac, ad, ae, af, ag, t, u, v, w, x, y, k, z int32
	var A, ah, ai, aj, ak, B, C, D, al, E, am, an, F, ao, c int32
	_, _, _ = V, Z, ae
	l = 0
	G = m.G0
	f = G - 32
	m.G0 = f
	if l0 == l {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
h:
	if h == 0 {
		goto i
	}
	if h == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = K
k:
	if i == 0 {
		j = l
		goto c
	}
	p = -1
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch L {
	case 0, 8:
		j = l
		goto c
	default:
		c = p
	case 7:
		goto l
	}
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return c
d:
	c = -1
	goto a
e:
	c = -1
	goto a
f:
	c = -1
	goto a
g:
	h = 0
	goto h
i:
	c = -1
	goto a
c:
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	g = m.T0[S].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if g == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	s = Fn5076(m, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ae = Fn5373(m, ad, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag != 0 {
		goto o
	}
	D = j
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	E = Fn5341(m, al, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if E < 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	F = Fn5341(m, an, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if F < 0 {
		c = -1
		goto a
	}
	c = E + D + F
	goto a
j:
	i = 0
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5341(m, N, 8820946)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if n < 0 {
		c = p
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P != 0 {
		goto r
	}
	r = n
s:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8
	j = r
	goto c
b:
	m.StepsLeft = b
	return 0
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn5341(m, Q, 9076877)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if !(q < 0) {
		r = q + n
		goto s
	}
	c = -1
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f))) = l4
	d = 0
	m.StepsLeft = b - 1
	V = Fn5544(m, d, d, d, U, d, 25, 2, 3, d, d, d, d, d, 8527702, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = -1
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l4
	e = 0
	m.StepsLeft = b - 1
	Z = Fn5544(m, e, e, e, Y, e, 25, 2, 3, e, e, e, e, e, 8527702, f+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = -1
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto u
	}
	k = x
v:
	if k <= 0 {
		goto w
	}
	if k != 1 {
		goto x
	}
	C = 0
y:
	D = C + j
	goto p
t:
	k = -1
	goto v
w:
	c = -1
	goto a
x:
	z = k - 1
	A = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aj = Fn5341(m, ah, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == -1 {
		c = -1
		goto a
	}
	B = A - 1
	if B != 0 {
		A = B
		goto z
	}
	C = z
	goto y
q:
	c = -1
	goto a
}
