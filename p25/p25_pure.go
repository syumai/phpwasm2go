package p25

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p19"
	"math"
	"unsafe"
)

func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, h, W, i, X, s, j, Y, l, f, t, u, v, w, n, x int32
	var y, z, o, A, B, Z, g, C, aa, d, ab, ac, e, ad, ae, af int32
	var ag, ah, D, ai, aj, ak, E, F, al, G, am, an, ao, ap, aq, ar int32
	var as, H, p, at, au, I, J, k, q, av, K, aw, ax, ay, az, L int32
	var N, c, aA, r, aB, aC, O, P, aD, Q, R, aE, aF, S, T, aG int32
	var U, aH int32
	var aI int64
	_, _, _ = ag, ao, ar
	if l1&3 == 0 {
		f = l1
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V == 0 {
		goto h
	}
	h = l1 + 1
	if h&3 == 0 {
		f = h
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if W == 0 {
		g = h
		goto c
	}
	i = l1 + 2
	if i&3 == 0 {
		f = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if X == 0 {
		g = i
		goto c
	}
	s = 3
	j = l1 + s
	if j&s == 0 {
		f = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Y == 0 {
		g = j
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		g = l
		goto c
	}
	f = l
b:
	t = f - 5
	u = f - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto i
	}
	z = w
	o = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z != 0 {
		z = B
		o = o + A
		goto j
	}
	g = B
c:
	C = g - l1
k:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	d = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l1, C, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if l2 != 0 {
		goto l
	}
	H = 104
m:
	p = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	I = au<<(uint(p)%32)&8 ^ 24
	J = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	k = at + I*(J-p)
	q = J
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		L = p
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if av != 0 {
		goto o
	}
p:
	k = k + (0 - I)
	q = q - 1
	goto n
h:
	C = 0
	goto k
a:
	m.StepsLeft = b
	return
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ad != 6 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if af&64 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ag = Fn4648(m, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if D == 0 {
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai != 2 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+D)))
	E = ak + 12
q:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al&64 != 0 {
		goto r
	}
	G = 262
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 4 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ar = Fn4439(m, F, aq, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
u:
	H = 128
	goto m
f:
	E = l0 + 312
	goto q
r:
	G = 6
	goto s
t:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ao = Fn4450(m, F, an, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 11
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4825(m, H)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	r = 64
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1028
	*(*int64)(unsafe.Add(a, uint32(c))) = 940597837825
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 32
	aB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC&r != 0 {
		goto w
	}
	O = 262
x:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = O
	if aB&64 != 0 {
		goto y
	}
	P = 262
z:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	if l2 != 0 {
		goto A
	}
	Q = 0
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	R = Fn767(m, l0, d, e, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = 64
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aF | S
	m.G0 = e + 16
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&S != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aG - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto g
	}
	if T&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return
d:
	goto v
D:
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	L = az + 1
	goto d
o:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aw&64 != 0 {
		goto D
	}
	goto p
w:
	O = 6
	goto x
y:
	P = 6
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aD
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aI
	Q = c + 104
	goto B
C:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, ad, o, j, H, I, ae, af, J, p, ag, ah, k, f, ai, K int32
	var aj, q, ak, al, r, s, L, N, am, O, P, v, Q, l, t, c int32
	var R, an, ao, g, ap, S, w, aq, T, ar, x, as, at, U, y, au int32
	var V, av, W, aw, d, h, ax, X, z, A, B, C, ay, az, Y, Z int32
	var D, aA, aB, e, E, aC, aD, aE, aF, aG, F, aa, i, n, ab, ac int32
	var G int32
	var aH int64
	u = 0
	ad = m.G0
	o = ad - 16
	m.G0 = o
	j = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	H = j & 256
	if H == u {
		goto g
	}
	m.StepsLeft = a - 1
	I = Fn345(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if I == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn385(m, I, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	G = 2
h:
	m.G0 = o + 16
	m.StepsLeft = a
	return G
g:
	J = int32(uint32(H) >> 8)
	if j&4096 == 0 {
		k = J
		f = u
		goto i
	}
	m.StepsLeft = a - 1
	p = Fn345(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if p == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(b, _consts[2]))
	if p == ah {
		goto p
	}
	k = J
	f = p
i:
	if j&32768 == 0 {
		r = k
		s = f
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if ai&32 == 0 {
		r = k
		s = f
		goto d
	}
	if f != 0 {
		q = f
		goto j
	}
	m.StepsLeft = a - 1
	K = Fn345(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if K != 0 {
		q = K
		goto j
	}
	r = 1
	s = 0
d:
	if j&4194304 != 0 {
		goto q
	}
	O = l3
	P = l3 + 8
r:
	v = j & 524288
	Q = l1 + 16
	l = O
	t = r
	c = s
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(l+4)))
	if R&524288 != 0 {
		goto t
	}
	if R&16777216 == 0 {
		goto u
	}
	g = *(*int32)(unsafe.Add(b, uint32(l)))
	ap = *(*int32)(unsafe.Add(b, _consts[3]))
	S = *(*int32)(unsafe.Add(b, uint32(ap)+264))
	w = *(*int32)(unsafe.Add(b, uint32(S)+12))
	aq = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if w != aq {
		goto e
	}
	T = 16
	m.StepsLeft = a - 1
	ar = Fn4594(m, g+T, w, S+T, w)
	b = m.M
	a = m.StepsLeft
	if ar != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+18)))
	if as&2 != 0 {
		W = x
		goto k
	}
	d = x
f:
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h == ax {
		goto v
	}
w:
	if c == 0 {
		goto x
	}
	e = c
y:
	m.StepsLeft = a - 1
	E = Fn345(m, l2, d)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(E == 0) != 0 {
		i = 1
		n = e
		goto b
	}
	m.StepsLeft = a - 1
	aD = Fn346(m, e, E)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		aa = e
		goto l
	}
	m.StepsLeft = a - 1
	Fn385(m, e, l1)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn385(m, E, d)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = e
m:
	if v != 0 {
		i = t
		n = F
		goto b
	}
	goto c
a:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn385(m, p, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
o:
	k = 1
	f = u
	goto i
j:
	if l0 != q {
		r = k
		s = q
		goto d
	}
	m.StepsLeft = a - 1
	Fn385(m, q, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
q:
	L = *(*int32)(unsafe.Add(b, uint32(l3)))
	N = L + 4
	am = *(*int32)(unsafe.Add(b, uint32(L)))
	O = N
	P = N + am<<3
	goto r
z:
	if i&1 != 0 {
		goto A
	}
	ac = int32(uint32(v) >> 18)
B:
	G = ac
	goto h
b:
	ab = l + 8
	if uint32(ab) < uint32(P) {
		l = ab
		t = i
		c = n
		goto s
	}
	goto z
l:
	if v == 0 {
		i = t
		n = aa
		goto b
	}
	G = 0
	goto h
t:
	aH = *(*int64)(unsafe.Add(b, uint32(l)))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = aH
	m.StepsLeft = a - 1
	an = Fn349(m, l0, l1, l2, o+8)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	switch an {
	case 0:
		aa = c
		goto l
	case 1:
	case 2:
		F = c
		goto m
	default:
		i = 1
		n = c
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = t
	n = c
	goto b
k:
	aw = *(*int32)(unsafe.Add(b, uint32(W)+4))
	d = aw
	goto f
e:
	at = *(*int32)(unsafe.Add(b, _consts[3]))
	U = *(*int32)(unsafe.Add(b, uint32(at)+260))
	y = *(*int32)(unsafe.Add(b, uint32(U)+12))
	au = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if y != au {
		d = g
		goto f
	}
	V = 16
	m.StepsLeft = a - 1
	av = Fn4594(m, g+V, y, U+V, y)
	b = m.M
	a = m.StepsLeft
	if av != 0 {
		d = g
		goto f
	}
	W = l2
	goto k
v:
	X = d + 16
	if Q == X {
		goto C
	}
	z = Q
	A = X
	B = h
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto E
	}
	C = 1
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[4]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[4]))))
	if Y == Z {
		z = z + C
		A = A + C
		B = B - C
		goto D
	}
	D = Y - Z
n:
	if D == 0 {
		F = c
		goto m
	}
	goto w
C:
	D = 0
	goto n
E:
	D = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto n
x:
	m.StepsLeft = a - 1
	aA = Fn345(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
	goto y
A:
	ac = -1
	goto B
}
func Fn367(m *base.Module, l0 int32) {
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
	Fn4366(m, X, W, 8414292, c)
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
	S = Fn4664(m, R, d+-4, d+-8, 0)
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
	Fn4367(m, 64, 8413749, d+-48)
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
	Fn4367(m, 64, 8413825, d+-32)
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
	Fn4366(m, H, G, 8414292, d+-16)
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
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, d, N, O, u, v, w, x, y, o, p, z, P, A, k int32
	var Q, l, B, f, e, i, n, R, C, S, D, g, T, U, E, j int32
	var F, V, G, W, q, H, X, Y, r, s, Z, aa, ab, ac, I, ad int32
	var ae, J, K, af, ag, ah, t, c int32
	var ai, aj, ak, al int64
	h = 0
	L = m.G0
	d = L - 32
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(N) < uint32(O) {
		c = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 4096
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if w&v != 0 {
		goto h
	}
	x = 1
i:
	if x == 0 {
		c = h
		goto a
	}
	y = 16384
	o = u & y
	p = w & y
	if p != 0 {
		goto j
	}
	z = 1
k:
	if z == 0 {
		c = h
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	A = 14
	k = P + int32(uint32(p)>>(uint(A)%32))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = Q + int32(uint32(o)>>(uint(A)%32))
	if uint32(l) < uint32(k) {
		goto l
	}
	B = l
m:
	f = h
	e = 2
	i = h
	n = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != B {
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if Z&32 == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aa&32 == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = 16
	ak = *(*int64)(unsafe.Add(a, uint32(ae-J)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(ad-J)))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	m.StepsLeft = b - 1
	K = Fn343(m, l1, d+8, l3, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	switch K {
	case 0:
		goto q
	default:
		c = K
	case 2:
		goto c
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
h:
	x = u & v
	goto i
j:
	z = o
	goto k
l:
	B = k
	goto m
b:
	c = t
	goto a
o:
	if uint32(i) < uint32(k) {
		goto r
	}
	C = 0
	if p == C {
		g = C
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	D = 20
	g = S + k*D - D
e:
	if uint32(i) < uint32(l) {
		goto s
	}
	if o == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = 20
	j = U + l*E - E
u:
	if g == 0 {
		r = f
		s = e
		goto f
	}
	if j == 0 {
		c = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(F&33554431 == 0)|base.B2i32(F&262143 == 1022) != 0 {
		q = e
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V&33554431 == 0 {
		c = f
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	m.StepsLeft = b - 1
	G = Fn343(m, l3, d+24, l1, d+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	switch G {
	case 0:
		c = G
		goto a
	default:
	case 2:
		q = e
		goto g
	}
	q = -1
g:
	H = 0
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if (X^Y)&100663296 != 0 {
		c = H
		goto a
	}
	r = H
	s = q
f:
	f = r
	e = s
	i = i + 1
	n = n + 20
	goto n
r:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	g = R + n
	goto e
t:
	if g == 0 {
		r = f
		s = e
		goto f
	}
	t = f
	goto b
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = T + n
	goto u
d:
	m.StepsLeft = b
	return 0
c:
	t = e
	goto b
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab-9))))
	if ac&32 == 0 {
		t = f
		goto b
	}
	if e == 2 {
		goto v
	}
	I = e
w:
	c = I
	goto a
v:
	I = 1
	goto w
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(ag-12)))
	c = int32(uint32(ah)>>29) & 1
	goto a
}
func Fn424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, p, q, r, h, e, d, s, t, u, v, w, x, y, z int32
	var A, f, B, i, j, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y int32
	var k, l, n, o, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	g = m.G0
	c = g + -64
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = m.G0
	h = 16
	e = r - h
	m.G0 = e
	d = g + -56
	s = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	A = m.G0
	f = A - h
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	i = Fn6234(m, B, 1, f+8)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	l = *(*int64)(unsafe.Add(a, uint32(f)+8))
	n = 1000000000
	o = base.I64_div_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	Z = l - o*n
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(Z)
d:
	m.G0 = f + 16
	aa = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	ac = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa + ab*1000000000 - ac
	ad = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = af
	j = 16
	m.G0 = e + j
	m.StepsLeft = b - 1
	C = Fn4409(m, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	m.StepsLeft = b - 1
	Fn712(m, l1, 8472681, 7, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	m.StepsLeft = b - 1
	Fn712(m, l1, 8503326, 9, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	Fn712(m, l1, 8463163, 4, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8420702, 4, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8503707, 9, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8499461, 9, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8475841, 11, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8414596, 5, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn713(m, l1, 8485867, 16, base.F64_div(base.F64_convert_i64_u(ag), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn713(m, l1, 8485833, 14, base.F64_div(base.F64_convert_i64_u(ah), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn713(m, l1, 8485817, 15, base.F64_div(base.F64_convert_i64_u(ai), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn713(m, l1, 8485884, 9, base.F64_div(base.F64_convert_i64_u(aj), float64(1e+09)))
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[14])) = i
	goto d
}
func Fn434(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn678(m, y, I)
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
	Fn661(m, U, S, 0, T, R)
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
	Fn668(m, 1, 8406136, 0)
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
	Fn660(m, 2, 3)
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
	N = Fn682(m, L, K)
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
	Fn4365(m, 8192, 8391405, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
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
	aM = Fn435(m, aL)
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
	Fn436(m, d, ak)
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
	aT = Fn398(m, d)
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
	Fn4365(m, 2, 8563876, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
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
func Fn489(m *base.Module, l0 int32, l1 int32) {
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
	if base.B2i32(p == 11201324)|base.B2i32(p == 11201656) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 11201324 {
		goto c
	}
	if q != 11201656 {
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
	Fn4270(m, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn4530(m, l1)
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
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if s != f {
		goto i
	}
	u = f
j:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+104))
	m.StepsLeft = b - 1
	v = Fn777(m, u, l1, P, 1, c+8)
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
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	if y != h {
		goto n
	}
	A = h
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	m.StepsLeft = b - 1
	i = Fn777(m, A, Z, ab, 1, c+8)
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
	L = Fn4616(m, s, f)
	a = m.M
	b = m.StepsLeft
	if L&1 != 0 {
		goto r
	}
	t = 11201300
s:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N
	goto j
r:
	t = 11201176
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
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	if C != j {
		goto t
	}
	k = j
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	m.StepsLeft = b - 1
	l = Fn777(m, k, ah, aj, 1, c+8)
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
	X = Fn4616(m, y, h)
	a = m.M
	b = m.StepsLeft
	if X&1 != 0 {
		goto y
	}
	z = 11201300
z:
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Y
	goto o
y:
	z = 11201176
	goto z
t:
	m.StepsLeft = b - 1
	af = Fn4616(m, C, j)
	a = m.M
	b = m.StepsLeft
	if af&1 != 0 {
		goto A
	}
	D = 11201300
B:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	k = ag
	goto u
A:
	D = 11201176
	goto B
v:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	n = F + 8
	G = al
	goto w
x:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+104))
	m.StepsLeft = b - 1
	Fn768(m, k, am, ao, c+32)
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
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, O, P, Q, w, R, x, S, y, z, T, e, A, B, U int32
	var V, n, o, C, W, X, f, Y, Z, aa, d, ab, p, ac, D, ad int32
	var E, ae, af, F, q, G, c, H, g, h, ag, i, I, J, ah, ai int32
	var K, L, aj, ak, r, j, al, s, am, N, an, k, ao, ap, t, aq int32
	var ar int32
	var l int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if v != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn539(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		t = -1
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	w = Q
j:
	if w&255 != 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto e
	}
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(S)
	y = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if y < 0 {
		goto l
	}
	z = y
m:
	T = m.G0
	e = T - 32
	m.G0 = e
	m.StepsLeft = b - 1
	A = Fn6235(m, z, e+8)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		n = A
		goto c
	}
	B = 59
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U != 2 {
		n = B
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if V&36 != 0 {
		n = B
		goto c
	}
	o = 1
n:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 248
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 249
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 250
	C = o
o:
	if C != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = m.T0[X].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch f + 1 {
	case 0:
		t = f
		goto b
	case 1:
		goto f
	default:
	}
	m.StepsLeft = b - 1
	Z = Fn4876(m, 1, f, 32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	d = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	p = Fn544(m, l0, d+ab, f-d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < p {
		d = p + d
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= p {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return -1
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4827(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return t
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	t = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
i:
	w = v
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = R
	goto o
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8
	z = -1
	goto m
c:
	*(*int32)(unsafe.Add(a, _consts[14])) = n
	o = 0
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if r == 0 {
		goto s
	}
	N = j
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = N + an
	l = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(k))) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	goto g
f:
	E = 4096
	m.StepsLeft = b - 1
	ae = Fn4865(m, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	q = ae
	G = E
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	c = F
	H = q
	g = G
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn544(m, l0, c+H, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h <= 0 {
		goto w
	}
	i = c + h
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = g - h
	if J != 0 {
		c = i
		H = I
		g = J
		goto v
	}
	m.StepsLeft = b - 1
	ah = Fn4877(m, I, i, 2, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = i
	q = ah
	G = i
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	r = d
	j = D
	goto d
w:
	if h < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 0)|base.B2i32(31 < uint32(g)) != 0 {
		r = c
		j = K
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn4877(m, K, c, 1, 32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = ak
	j = L
	goto d
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4874(m, al, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	N = s
	goto t
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn596(m, l0, l1, 0, l2)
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
	ax = Fn4905(m, l0, w, 0)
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
	Fn605(m, l0, l1, 0, l2)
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
	aF = Fn4905(m, l0, A, 0)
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
	ah = Fn4905(m, l0, q, 0)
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
	Fn618(m, l0, am)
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
	ap = Fn4905(m, l0, t, 0)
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
	ac = Fn4905(m, l0, o, 0)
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
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	y = Fn6219(m, l0, 3, b+32)
	a = m.M
	c = m.StepsLeft
	z = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y | z
	m.StepsLeft = c - 1
	R = Fn6219(m, l0, z, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = 52
	g = *(*int32)(unsafe.Add(a, _consts[14]))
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
	C = Fn6220(m, e+8, 1, o)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = 50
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
	ae = Fn804(m, r)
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
	S = Fn804(m, g)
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
	U = Fn6225(m, d)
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
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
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
	aa = Fn6234(m, 0, 1000, f+8)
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
	ad = Fn6219(m, l0, 4, b)
	a = m.M
	c = m.StepsLeft
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto r
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if a0 != 0 {
		goto j
	}
	al = 11299204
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
	bi = Fn829(m, ah, ah, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn4882(m, aP, Q)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	if bk != 0 {
		goto D
	}
	if Q != 0 {
		goto E
	}
	aQ = 0
F:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, _consts[23]))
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
	bv = *(*int32)(unsafe.Add(a, _consts[22]))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4827(m, bw)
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
	bz = *(*int32)(unsafe.Add(a, _consts[22]))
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
	al = 11203680
	goto k
d:
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aP = 8593637
	Q = 0
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn4827(m, R)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	bm = Fn829(m, R, R, Q)
	a = m.M
	b = m.StepsLeft
	aQ = bm
	goto F
G:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn841(m, br, bs, bt, l0)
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
	Fn6150(m, 0, 2, 8565831, d)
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
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, c, o, b, g, C, p, q, r, e, D, h, E, F, f, G int32
	var s, t, u, v, H, I, k, w, x, y, i, j, J, z, K, A int32
	var L, N, B, O, P, Q, l int32
	n = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&1 != 0 {
		l = n
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o&4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	p = g
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = q & 64
	e = l2 + p
	if uint32(g) < uint32(e) {
		goto h
	}
	if r == 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = d - 1
	j = Fn4873(m, i&-8+24)
	a = m.M
	d = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	z = j + 16
	if i != 0 {
		goto k
	}
l:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(K)
	A = j
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
c:
	if l2 == 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(B+O)+16)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q + l2
	l = l2
a:
	m.StepsLeft = d
	return l
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = C
	goto g
h:
	if r != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 1 {
		goto d
	}
	m.StepsLeft = d - 1
	h = Fn4889(m, b, 1, e, 24)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if h == 0 {
		l = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F & -513
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(w) <= uint32(g) {
		goto c
	}
	x = w - g
	if x == 0 {
		goto c
	}
	base.MemoryFill(m, k+g+16, int32(0), x)
	goto c
d:
	m.StepsLeft = d - 1
	f = Fn4884(m, e&-8+24)
	a = m.M
	d = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if f == 0 {
		l = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(s) {
		goto q
	}
	t = s
r:
	u = t + 1
	if u != 0 {
		goto s
	}
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		k = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I - 1
	k = f
	goto e
b:
	m.StepsLeft = d
	return 0
q:
	t = e
	goto r
s:
	v = 16
	base.MemoryCopy(m, f+v, b+v, u)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q & -577
	A = b
	goto m
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(y) < 2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y - 1
	goto j
k:
	base.MemoryCopy(m, z, b+16, i)
	goto l
n:
	m.StepsLeft = d
	return 0
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, L+N+16, l1, l2)
	goto p
}
func Fn951(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var aU, S, f, x, aV, T, U, aW, V, y, aX, aY, aZ, a0, a1, W int64
	var g, z, a2, X, Y, a3, Z, A, a4, a5, a6, a7, a8, aa, h, B int64
	var a9, ab, ac, ba, ad, C, bb, bc, bd, be, bf, ae, i, D, bg, af int64
	var ag, bh, ah, E, bi, bj, bk, bl, ai, q, F, bm, aj, ak, bn, al int64
	var G, bo, bp, bq, br, am, bs, bt, an, H, ao, ap, j, bu, bv, aq int64
	var bw, I, ar, bx, by, as, at, au, av, aw, ax, bz, ay, az, bA, bB int64
	var r, aA, aB, aC, aD, s, J, bC, aE, aF, bD, aG, K, bE, bF, bG int64
	var bH, k, bI, bJ, bK, t, l, L, N, bL, aH, bM, bN, aI, n, O int64
	var aJ, aK, aL, u, P, bO, aM, aN, bP, aO, Q, bQ, bR, bS, bT int64
	var o, v, p, d, e, w, b, aP, R, aQ, bU, aR, aS, aT int32
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aU != -9999999 {
		goto f
	}
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a1 == -9999999 {
		goto a
	}
	W = 0
	g = 60
	p = l0 + 40
	d = l0 + 32
	z = *(*int64)(unsafe.Add(a, uint32(p)))
	if z < W {
		goto h
	}
	A = z
i:
	if g <= A {
		goto j
	}
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a8 == -9999999 {
		goto a
	}
	aa = 0
	h = 60
	e = l0 + 24
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	if B < aa {
		goto l
	}
	C = B
m:
	if h <= C {
		goto n
	}
o:
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if bf == -9999999 {
		goto a
	}
	ae = 0
	i = 24
	w = l0 + 16
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	if D < ae {
		goto p
	}
	E = D
q:
	if i <= E {
		goto r
	}
a:
	ai = 1
	q = 12
	b = l0 + 8
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	if F < ai {
		goto s
	}
	G = F
t:
	if 13 <= G {
		goto u
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	if am != 1970 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	if bs != 1 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	an = bt - 1
	H = an + 719468
	if H < 0 {
		goto w
	}
	ao = H
x:
	ap = base.I64_div_s(ao, int64(146097))
	j = ap*-146097 + H
	bu = base.I64_div_u_s(j, int64(36524))
	bv = base.I64_div_u_s(j, int64(146096))
	aq = 1460
	bw = base.I64_div_u_s(j, aq)
	I = bu + j - (bv + bw)
	ar = base.I64_div_u_s(I, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar + ap*400
	bx = base.I64_div_u_s(I, aq)
	by = base.I64_div_u_s(I, int64(36500))
	as = j - bx + by + ar*-365
	at = 5
	au = 2
	av = as*at + au
	aw = 153
	ax = base.I64_div_u_s(av, aw)
	bz = base.I64_div_u_s(ax*aw+au, at)
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = as - bz + 1
	if uint64(av) < 1530 {
		goto y
	}
	ay = -9
z:
	az = ay + ax
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA + base.I64_extend_i32_u(base.B2i32(az < 3))
	m.StepsLeft = c
	return
f:
	S = 0
	f = 1000000
	o = l0 + 48
	v = l0 + 40
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if x < S {
		goto A
	}
	y = x
B:
	if f <= y {
		goto C
	}
D:
	goto g
A:
	aV = *(*int64)(unsafe.Add(a, uint32(v)))
	T = -1
	U = base.I64_div_s(S+(x^T), f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aV + (U ^ T)
	aW = *(*int64)(unsafe.Add(a, uint32(o)))
	V = aW + (U+1)*f
	*(*int64)(unsafe.Add(a, uint32(o))) = V
	y = V
	goto B
C:
	aX = *(*int64)(unsafe.Add(a, uint32(v)))
	aY = base.I64_div_u_s(y, f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aX + aY
	aZ = *(*int64)(unsafe.Add(a, uint32(o)))
	a0 = base.I64_rem_s(aZ, f)
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	goto D
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	X = -1
	Y = base.I64_div_s(W+(z^X), g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a2 + (Y ^ X)
	a3 = *(*int64)(unsafe.Add(a, uint32(p)))
	Z = a3 + (Y+1)*g
	*(*int64)(unsafe.Add(a, uint32(p))) = Z
	A = Z
	goto i
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	a5 = base.I64_div_u_s(A, g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a4 + a5
	a6 = *(*int64)(unsafe.Add(a, uint32(p)))
	a7 = base.I64_rem_s(a6, g)
	*(*int64)(unsafe.Add(a, uint32(p))) = a7
	goto k
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	ab = -1
	ac = base.I64_div_s(aa+(B^ab), h)
	*(*int64)(unsafe.Add(a, uint32(e))) = a9 + (ac ^ ab)
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = ba + (ac+1)*h
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	C = ad
	goto m
n:
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	bc = base.I64_div_u_s(C, h)
	*(*int64)(unsafe.Add(a, uint32(e))) = bb + bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	be = base.I64_rem_s(bd, h)
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	goto o
p:
	bg = *(*int64)(unsafe.Add(a, uint32(w)))
	af = -1
	ag = base.I64_div_s(ae+(D^af), i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bg + (ag ^ af)
	bh = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = bh + (ag+1)*i
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	E = ah
	goto q
r:
	bi = *(*int64)(unsafe.Add(a, uint32(w)))
	bj = base.I64_div_u_s(E, i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bi + bj
	bk = *(*int64)(unsafe.Add(a, uint32(e)))
	bl = base.I64_rem_s(bk, i)
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	goto a
s:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	aj = -1
	ak = base.I64_div_s(ai+(F^aj), q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm + (ak ^ aj)
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	al = bn + (ak+1)*q
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	G = al
	goto t
u:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	bp = base.I64_div_u_s(G, q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo + bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	br = base.I64_rem_s(bq, q)
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	goto v
c:
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	r = bB
	aA = am
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(r-146097) <= 18446744073709259422 {
		goto F
	}
G:
	aD = 1
	s = 12
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	if J < aD {
		goto H
	}
	K = J
I:
	if 13 <= K {
		goto J
	}
K:
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(k&3 == 0) == 0 {
		R = 9024592
		goto d
	}
	bI = base.I64_rem_s(k, int64(100))
	if base.B2i32(bI == 0) == 0 {
		R = 9024528
		goto d
	}
	bJ = base.I64_rem_s(k, int64(400))
	if bJ == 0 {
		goto L
	}
	aP = 9024592
M:
	R = aP
d:
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	t = bK
	aQ = 1
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < t {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	if l <= 0 {
		goto e
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l - L
	bU = base.B2i32(l == L)
	if l == L {
		goto O
	}
	aR = base.I32_wrap_i64(l) - 1
P:
	N = k - base.I64_extend_i32_u(bU)
	if N&3 == 0 {
		goto Q
	}
R:
	aS = 9024592
S:
	bN = int64(*(*int32)(unsafe.Add(a, uint32(aR<<2+aS))))
	aI = t + bN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	t = aI
	aQ = 0
	goto N
w:
	ao = an + 573372
	goto x
y:
	ay = 3
	goto z
T:
	aL = 1
	u = 12
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	if P < aL {
		goto U
	}
	Q = P
V:
	if 13 <= Q {
		goto W
	}
X:
	m.StepsLeft = c
	return
F:
	aB = 146097
	aC = base.I64_div_s(r, aB)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r - aC*aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA + aC*400
	goto G
H:
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	aE = -1
	aF = base.I64_div_s(aD+(J^aE), s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC + (aF ^ aE)
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	aG = bD + (aF+1)*s
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	K = aG
	goto I
J:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	bF = base.I64_div_u_s(K, s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE + bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	bH = base.I64_rem_s(bG, s)
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	goto K
L:
	aP = 9024528
	goto M
Y:
	n = t
	aT = aQ
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n <= 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	if 12 < O {
		goto b
	}
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(R+base.I32_wrap_i64(O)<<2))))
	if n <= aJ {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O + 1
	aK = n - aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	n = aK
	aT = 0
	goto Z
e:
	goto Y
O:
	aR = 12
	goto P
Q:
	bL = base.I64_rem_s(N, int64(400))
	aH = 0
	bM = base.I64_rem_s(N, int64(100))
	if base.B2i32(bL == aH)|base.B2i32(bM != aH) != 0 {
		aS = 9024528
		goto S
	}
	goto R
aa:
	if aT == 0 {
		r = n
		aA = k
		goto E
	}
	goto T
b:
	goto aa
U:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aM = -1
	aN = base.I64_div_s(aL+(P^aM), u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO + (aN ^ aM)
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	aO = bP + (aN+1)*u
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Q = aO
	goto V
W:
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bR = base.I64_div_u_s(Q, u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ + bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)))
	bT = base.I64_rem_s(bS, u)
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	goto X
}
func Fn1008(m *base.Module, l0 int32, l1 int32) int32 {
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
	aS = Fn1007(m, l0)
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
	aX = Fn1007(m, l1)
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
	aj = Fn6385(m, d, ai)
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
	al = Fn6385(m, c, ak)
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
	n = 9025904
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
	o = 9025904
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
	aQ = Fn4881(m, l0)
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
	aV = Fn4881(m, l1)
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
	Fn4827(m, u)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, v)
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
	bF = Fn1008(m, 8574388, c)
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
	r = 9025904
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
	s = 9025904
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
	p = 9025904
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
	q = 9025904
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
	a8 = 8558669
	a9 = m.G0
	j = a9 - 32
	y = 0
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = y
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = y
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = y
	*(*int64)(unsafe.Add(b, uint32(j))) = y
	D = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	if D == 0 {
		goto af
	}
	ba = int32(*(*uint8)(unsafe.Add(b, _consts[25])))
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
	be = 8558669
	bf = m.G0
	l = bf - 32
	z = 0
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = z
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(l))) = z
	L = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	if L == 0 {
		goto ai
	}
	bg = int32(*(*uint8)(unsafe.Add(b, _consts[25])))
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
	E = 8558670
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
	N = 8558670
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
	bl = Fn6395(m, d, aI, bk)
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
	bo = Fn6395(m, c, aJ, bn)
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
	br = Fn6395(m, 8574388, aK, bq)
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
	bu = Fn6395(m, c, aL, bt)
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
	bx = Fn6395(m, d, aM, bw)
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
	bA = Fn6395(m, 8574388, aN, bz)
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
	bC = Fn1008(m, d, 8574388)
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
func Fn1010(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, K, g, L, N, k, l, O, n, h, P, Q, o, p, R int32
	var q, i, r, s, t, S, T, d, u, e, U, V, W, X, v, c int32
	var Y, Z, w, aa, x, ab, ac, y, ad, ae, z, af, ag, ah, A, ai int32
	var B, C, D, E, F, G, H, I, J, aj int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto k
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto l
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn678(m, g, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		B = g
		C = k
		goto d
	}
	n = l
m:
	h = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto n
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn678(m, h, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p == 0 {
		B = h
		C = o
		goto d
	}
	q = p
o:
	if j == 2 {
		d = f
		goto b
	}
	i = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 6 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	d = T
b:
	u = 16
	m.StepsLeft = b - 1
	e = Fn1008(m, n+u, q+u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8435923, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn661(m, J, I, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		G = f
		H = f
		I = f
		J = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	G = D
	H = F
	I = E
	J = 9
	goto f
d:
	D = B
	E = C
	F = 4
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	n = N
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = Q
	goto o
p:
	if r == 1 {
		d = f
		goto b
	}
	s = 3
	m.StepsLeft = b - 1
	t = Fn678(m, i, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	D = i
	E = s
	F = 5
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
t:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af == 15649 {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag == 15932 {
		goto h
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah != 25966 {
		goto e
	}
h:
	if e != 0 {
		goto u
	}
	A = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	m.StepsLeft = b
	return
c:
	if e != 0 {
		goto w
	}
	z = 3
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
y:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ab != 15678 {
		goto z
	}
A:
	if e == -1 {
		goto B
	}
	y = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return
i:
	if e == 1 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
F:
	c = d + 16
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Y != 15676 {
		goto G
	}
H:
	if e == 1 {
		goto I
	}
	w = 3
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
j:
	if e == -1 {
		goto K
	}
	v = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	m.StepsLeft = b
	return
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if X != 29804 {
		goto F
	}
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch W - 60 {
	case 0:
		goto j
	case 1:
		goto c
	case 2:
		goto i
	default:
		goto e
	}
K:
	v = 3
	goto L
M:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aa != 29799 {
		goto y
	}
	goto i
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Z != 25964 {
		goto M
	}
	goto H
I:
	w = 2
	goto J
D:
	x = 3
	goto E
N:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ad == 15677 {
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 29029 {
		goto t
	}
	goto c
z:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ac != 25959 {
		goto N
	}
	goto A
B:
	y = 2
	goto C
w:
	z = 2
	goto x
u:
	A = 3
	goto v
}
func Fn1012(m *base.Module, l0 int32, l1 int32) int64 {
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
	G = Fn6271(m, l0)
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
	Q = Fn6271(m, l0)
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
	U = Fn6271(m, l0)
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
	Y = Fn6271(m, l0)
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
	K = Fn6271(m, l0)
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
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, X, c, Y, n, Z, o, aa, A, p, ab, s, g, B, C, D int32
	var E, t, F, G, H, u, I, J, ac, j, d, ad, h, K, q, L int32
	var ae, r, af, N, ag, v, w, O, e, i, P, ah, x, ai, Q, y int32
	var aj, R, ak, f, S, al, am, k, T, an, ao, U, ap, aq, V, l int32
	var W int64
	z = 0
	X = m.G0
	c = X - 4112
	m.G0 = c
	if l1&3 == z {
		g = l1
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 0 {
		goto h
	}
	n = l1 + 1
	if n&3 == 0 {
		g = n
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 0 {
		j = n
		goto b
	}
	o = l1 + 2
	if o&3 == 0 {
		g = o
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa == 0 {
		j = o
		goto b
	}
	A = 3
	p = l1 + A
	if p&A == 0 {
		g = p
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 0 {
		j = p
		goto b
	}
	s = l1 + 4
	if s&3 != 0 {
		j = s
		goto b
	}
	g = s
a:
	B = g - 5
	C = g - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto i
	}
	H = E
	u = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != 0 {
		H = J
		u = u + I
		goto j
	}
	j = J
b:
	d = j - l1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if uint32(d-4095) <= 4294963201 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ad != 47 {
		goto m
	}
	w = 1
	O = d + w
	if O == 0 {
		e = d
		i = w
		goto c
	}
	base.MemoryCopy(m, c+16, l1, O)
	e = d
	i = w
c:
	if l2 == 2 {
		x = 0
		goto e
	}
	P = 0
	if e == P {
		x = P
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+c+15))))
	x = base.B2i32(ah == 47)
e:
	ai = *(*int32)(unsafe.Add(a, _consts[26]))
	if ai != 0 {
		goto n
	}
	W = -1
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	Q = 0
	m.StepsLeft = b - 1
	y = Fn1381(m, c+16, i, e, c+12, c, l2, Q, Q)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	if y == -1 {
		goto p
	}
	R = 0
	if i|base.B2i32(y != R) == R {
		goto q
	}
	f = y
r:
	if base.B2i32(f == 0)|(x^1) != 0 {
		k = f
		goto g
	}
	S = c + 16 + f
	al = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	if al == 47 {
		k = f
		goto g
	}
	if 4094 < uint32(f) {
		l = -1
		goto d
	}
	am = 47
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(am)
	k = f + 1
g:
	T = c + 16
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(T+k))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	U = Fn4874(m, ao, k+1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = aq + 1
	if V != 0 {
		goto s
	}
t:
	l = 0
d:
	m.G0 = c + 4112
	m.StepsLeft = b
	return l
h:
	d = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	l = 1
	goto d
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto u
	}
	q = 1
	L = d + h
	if uint32(L+q) <= 4094 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 37
	l = q
	goto d
u:
	K = d + 1
	if K != 0 {
		goto w
	}
x:
	e = d
	i = z
	goto c
w:
	base.MemoryCopy(m, c+16, l1, K)
	goto x
v:
	if h != 0 {
		goto y
	}
z:
	r = c + 16 + h
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if af == 47 {
		goto A
	}
	ag = 47
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ag)
	v = d + 1
	if v != 0 {
		goto B
	}
C:
	e = v + h
	i = q
	goto c
y:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c+16, ae, h)
	goto z
A:
	N = d + 1
	if N != 0 {
		goto D
	}
E:
	e = L
	i = q
	goto c
D:
	base.MemoryCopy(m, r, l1, N)
	goto E
B:
	base.MemoryCopy(m, r+1, l1, v)
	goto C
n:
	W = 0
	goto o
f:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[14])) = 44
	l = 1
	goto d
q:
	ak = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ak)
	f = 1
	goto r
s:
	base.MemoryCopy(m, U, T, V)
	goto t
}
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	m.StepsLeft = b - 1
	d = Fn4570(m, l1)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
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
	S = Fn4877(m, c, 1, i, 24)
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
	h = Fn4825(m, g&-8+24)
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
	Fn4827(m, d)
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
	Fn4563(m, l2)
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
	X = Fn4873(m, r)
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
	Q = Fn4878(m, c, 1, i, 24)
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
	V = Fn4825(m, r)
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
func Fn1479(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var i, F, e, f, c, j, k, G, r, s, t, l, u, v, w, H int32
	var x, I, y, g, h, z, J, A, B, K, d, n, o, p, C, D int32
	var q, L, E, N int32
	i = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == i {
		e = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = l0 + e
			if e == 908 {
				break
			}
			w = f + 8
			H = *(*int32)(unsafe.Add(a, uint32(f+1596)))
			x = *(*int32)(unsafe.Add(a, uint32(f+12)))
			I = *(*int32)(unsafe.Add(a, uint32(w)))
			y = 1
			*(*int32)(unsafe.Add(a, uint32(w))) = H ^ int32(uint32(x&2147483646|I&-2147483648)>>(uint(y)%32)) ^ (0-x&y)&-1727483681
			e = e + 4
			continue
			break
		}
		c = f + 12
		j = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = c - 4
			G = *(*int32)(unsafe.Add(a, uint32(k)))
			r = G & -2147483648
			s = *(*int32)(unsafe.Add(a, uint32(c-912)))
			if j != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				l = 1
				*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(r|t&2147483646)>>(uint(l)%32)) ^ (0-t&l)&-1727483681 ^ s
				c = c + 4
				j = j + l
				continue
			}
			break
			break
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		v = 1
		*(*int32)(unsafe.Add(a, uint32(k))) = int32(uint32(u&2147483646|r)>>(uint(v)%32)) ^ (0-u&v)&-1727483681 ^ s
	} else {
		g = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = l0 + g
			if g != 908 {
				z = h + 8
				J = *(*int32)(unsafe.Add(a, uint32(h+1596)))
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = 1
				K = *(*int32)(unsafe.Add(a, uint32(h+12)))
				*(*int32)(unsafe.Add(a, uint32(z))) = J ^ (0-A&B)&-1727483681 ^ int32(uint32(K&2147483646|A&-2147483648)>>(uint(B)%32))
				g = g + 4
				continue
			}
			break
			break
		}
		d = h + 12
		n = -396
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = d - 4
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			C = p & -2147483648
			D = *(*int32)(unsafe.Add(a, uint32(d-912)))
			if n != 0 {
				q = 1
				L = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&q)&-1727483681 ^ int32(uint32(L&2147483646|C)>>(uint(q)%32)) ^ D
				d = d + 4
				n = n + q
				continue
			}
			break
			break
		}
		E = 1
		N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(o))) = (0-p&E)&-1727483681 ^ int32(uint32(N&2147483646|C)>>(uint(E)%32)) ^ D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
}
func Fn1501(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, l, d, e, q, A, n, f, r, B, g, J, K, s, L, N int64
	var O, P, Q, R, o, t, h, S, T, u, U, V, W, X, Y, v int64
	var i, Z, aa, w, ab, ac, ad, ae, af, ag, p, C, D, E, ah, ai int64
	var aj, ak, al, am, an, aK, ao, aL, aM, aN, aO, aP, aQ, F, aR, j int64
	var ap, aq, x, ar, as, at, au, av, aw, ax, aS int64
	var G, aT, k, aU, y, ay, aV, az, aW, H, aX, aA, aB, aY, aZ, aC int32
	var aD, aE, aF, a0, a1, I, a2, a3, b, aG, aH, a4, aI, aJ int32
	_ = a4
	z = 0
	G = 0
	aT = m.G0
	k = aT - 16
	m.G0 = k
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(aU-4)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	ay = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aV != ay {
		goto d
	}
	H = l0 + 48
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aX == 4 {
		goto e
	}
	aB = 1
	m.StepsLeft = c - 1
	aY = Fn685(m, H, k+12, aB)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto f
	}
	aC = H
	aD = 9
	aE = aB
g:
	aF = 0
	m.StepsLeft = c - 1
	Fn661(m, aD, aE, aF, aF, aC)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = k + 16
	m.StepsLeft = c
	return
c:
	if I < 0 {
		goto h
	}
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	l = 2549297995355413924
	d = 4865540595714422341
	e = 1
	q = base.I64_extend_i32_u(I)
	A = 6364136223846793005
	n = 1442695040888963407
	f = z
	r = z
	B = z
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(q == 0) == 0 {
		goto j
	}
	F = *(*int64)(unsafe.Add(a, uint32(y)))
	aR = *(*int64)(unsafe.Add(a, uint32(y)+8))
	j = 32
	ap = int64(uint64(e) >> (uint(j) % 64))
	aq = int64(uint64(F) >> (uint(j) % 64))
	x = 4294967295
	ar = e & x
	as = F & x
	at = ar * as
	au = int64(uint64(at)>>(uint(j)%64)) + ar*aq
	av = as*ap + au&x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F*B + aR*e + ap*aq + int64(uint64(au)>>(uint(j)%64)) + int64(uint64(av)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = at&x | av<<(uint(j)%64)
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	ax = aw + f
	*(*int64)(unsafe.Add(a, uint32(y))) = ax
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(ax) < uint64(aw))) + (aS + r)
	m.G0 = b + 80
	goto b
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = a1
	goto c
d:
	az = 1
	m.StepsLeft = c - 1
	Fn660(m, az, az)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		aC = G
		aD = ay
		aE = G
		goto g
	}
a:
	m.StepsLeft = c
	return
e:
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aA
	I = aA
	goto c
h:
	m.StepsLeft = c - 1
	Fn668(m, 1, 8564229, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
j:
	aG = b - -64
	g = 32
	J = int64(uint64(d) >> (uint(g) % 64))
	K = int64(uint64(f) >> (uint(g) % 64))
	s = 4294967295
	L = d & s
	N = f & s
	O = L * N
	P = int64(uint64(O)>>(uint(g)%64)) + L*K
	Q = N*J + P&s
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = f*l + r*d + J*K + int64(uint64(P)>>(uint(g)%64)) + int64(uint64(Q)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(aG))) = O&s | Q<<(uint(g)%64)
	aH = b + 16
	R = 1
	o = q & R
	a4 = base.B2i32(o == 0)
	if o == 0 {
		goto k
	}
	t = d
l:
	h = 32
	S = int64(uint64(t) >> (uint(h) % 64))
	T = int64(uint64(e) >> (uint(h) % 64))
	u = 4294967295
	U = t & u
	V = e & u
	W = U * V
	X = int64(uint64(W)>>(uint(h)%64)) + U*T
	Y = V*S + X&u
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = e*((0-o)&l) + B*t + S*T + int64(uint64(X)>>(uint(h)%64)) + int64(uint64(Y)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(aH))) = W&u | Y<<(uint(h)%64)
	aI = b + 32
	v = d + 1
	i = 32
	Z = int64(uint64(v) >> (uint(i) % 64))
	aa = int64(uint64(n) >> (uint(i) % 64))
	w = 4294967295
	ab = v & w
	ac = n & w
	ad = ab * ac
	ae = int64(uint64(ad)>>(uint(i)%64)) + ab*aa
	af = ac*Z + ae&w
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = n*(l+base.I64_extend_i32_u(base.B2i32(v == 0))) + A*v + Z*aa + int64(uint64(ae)>>(uint(i)%64)) + int64(uint64(af)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(aI))) = ad&w | af<<(uint(i)%64)
	aJ = b + 48
	ag = d * l
	p = 32
	C = int64(uint64(d) >> (uint(p) % 64))
	D = 4294967295
	E = d & D
	ah = E * E
	ai = E * C
	aj = int64(uint64(ah)>>(uint(p)%64)) + ai
	ak = ai + aj&D
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = ag + ag + C*C + int64(uint64(aj)>>(uint(p)%64)) + int64(uint64(ak)>>(uint(p)%64))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ah&D | ak<<(uint(p)%64)
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	am = al + n
	if o == 0 {
		goto m
	}
	an = am
n:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto o
	}
	ao = base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + (aK + A)
p:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	l = aL
	d = aM
	e = aO
	q = int64(uint64(q) >> 1)
	A = aP
	n = aQ
	f = an
	r = ao
	B = aN
	goto i
k:
	t = R
	goto l
m:
	an = f
	goto n
o:
	ao = r
	goto p
}
func Fn1552(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, p, K, q, L, r, j, N, O, s, t, P, u, v, w int32
	var x, Q, d, R, S, k, y, g, T, l, U, f, V, W, c, X int32
	var z, Y, Z, n, A, B, h, C, D, E, aa, ab, ac, ad, F, G int32
	var H, i, ae, I, af, o, ag, ah int32
	J = m.G0
	e = J - 32
	m.G0 = e
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn678(m, j, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto c
	}
	u = s
	v = j
	w = 9
	x = 4
j:
	m.StepsLeft = b - 1
	Fn661(m, w, u, 0, x, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto k
	}
	k = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = base.B2i32(uint32(k+y) <= uint32(g))
	if uint32(k+y) <= uint32(g) {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(uint32((l-123)&255) < 181)|base.B2i32(uint32(l-58) < 7) != 0 {
		goto d
	}
	if 5 < uint32(l-91) {
		g = g + 1
		goto l
	}
d:
	if T == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if V != 48 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	m.StepsLeft = b - 1
	Fn668(m, 1, 8490996, e+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	q = 1
	m.StepsLeft = b - 1
	Fn660(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		u = r
		v = 0
		w = p
		x = r
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	d = O
	goto c
k:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8419107, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = c + 16
	if f != 0 {
		goto n
	}
o:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = c + n
	B = A + 15
	h = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if h == 48 {
		goto q
	}
	if base.B2i32(h != 97)&base.B2i32(h != 65) != 0 {
		goto r
	}
	C = h + 25
s:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = n - 1
	if D != 0 {
		n = D
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != 1 {
		G = E
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn668(m, 1, 8490996, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, z, d+16, f)
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
f:
	H = G - 1
	m.StepsLeft = b - 1
	i = Fn4873(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	I = i + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = af - 1
	if o != 0 {
		goto t
	}
u:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(I+o))) = uint8(ag)
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
r:
	ac = h - 1
	*(*uint8)(unsafe.Add(a, uint32(A+15))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ad != 48 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= 1 {
		goto g
	}
	G = F
	goto f
q:
	C = 57
	goto s
t:
	base.MemoryCopy(m, I, c+17, o)
	goto u
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, c, D, bk, ac, bl, bm, bn, aB, bo, E, aC, bp, bq, F, h int32
	var G, br, ad, bs, bt, bu, aD, bv, aE, bw, bx, ae, w, aF, x, g int32
	var e, d, p, H, by, I, af, J, bz, K, ag, L, bA, aG, N, ah int32
	var O, bB, aH, j, k, y, aI, bC, P, ai, bD, aJ, aK, aL, aM, aj int32
	var aN, ak, q, r, Q, aO, bE, aP, aQ, aR, al, aS, aT, aU, aV, bF int32
	var f, s, i, R, bG, aW, S, am, T, bH, aX, U, an, V, bI, ao int32
	var W, ap, X, bJ, aY, aZ, l, n, z, a0, bK, Y, aq, bL, a1, a2 int32
	var a3, a4, ar, a5, as, t, u, Z, a6, bM, a7, a8, v, bN, at, au int32
	var av, a9, ba, bb, aw, bc, ax, bO, A, aa, ab, ay, bP, bd, be, o int32
	var B, bQ, bR, bS, bT, bf, C, bg, az, bh, bi, bU, aA, bV int32
	bj = m.G0
	c = bj - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk == 6 {
		F = l1
		h = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	if ac&65280 != 0 {
		goto p
	}
	aB = ac
q:
	if aB&255 == 6 {
		goto r
	}
	E = c + 16
	m.StepsLeft = b - 1
	aC = Fn691(m, E, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aC != 0 {
		F = E
		h = aC
		goto g
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, E)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bh = E
	bi = l2
s:
	m.StepsLeft = b - 1
	Fn4547(m, bh)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = bi
t:
	if aA == c {
		goto u
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if br == 6 {
		ae = l2
		w = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	if ad&65280 != 0 {
		goto v
	}
	aD = ad
w:
	if aD&255 == 6 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn691(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aE != 0 {
		ae = c
		w = aE
		goto h
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	az = c
y:
	if F != c+16 {
		aA = az
		goto t
	}
	bh = F
	bi = az
	goto s
p:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aB = bn
	goto q
r:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = c + 16
	h = bo
	goto g
a:
	m.StepsLeft = b
	return
h:
	aF = 16
	x = w + aF
	g = h + aF
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch d {
	case 0:
		C = g
		goto b
	case 1:
		goto z
	default:
	}
	if uint32(e) < uint32(d) {
		goto i
	}
	al = g + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto A
	}
	bO = m.G0
	A = bO - 1024
	m.G0 = A
	if uint32(al-g) <= uint32(d-1) {
		goto j
	}
	aa = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa+A))) = d + 1
	aa = aa + 4
	goto B
v:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bt + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aD = bu
	goto w
x:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = c
	w = bv
	goto h
b:
	if C != 0 {
		goto D
	}
	bg = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	az = ae
	goto y
z:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	H = 0
	if base.B2i32(g&3 == H)|base.B2i32(e == H) == H {
		goto F
	}
	j = g
	k = e
	y = base.B2i32(e != H)
e:
	if y == 0 {
		goto l
	}
	aI = p & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aI == bC)|base.B2i32(uint32(k) < 4) == 0 {
		goto G
	}
	aN = j
	ak = k
H:
	if ak == 0 {
		goto l
	}
	q = aN
	r = ak
c:
	Q = q
	aO = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if p&255 == bE {
		goto J
	}
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		Q = Q + aP
		aO = aQ
		goto I
	}
l:
	aR = 0
K:
	C = aR
	goto b
F:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by == p&255 {
		goto L
	}
	I = e - 1
	af = 0
	J = h + 17
	if base.B2i32(J&3 == af)|base.B2i32(I == af) != 0 {
		j = J
		k = I
		y = base.B2i32(I != af)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bz == p&255 {
		q = J
		r = I
		goto c
	}
	K = e - 2
	ag = 0
	L = h + 18
	if base.B2i32(L&3 == ag)|base.B2i32(K == ag) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ag)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bA == p&255 {
		q = L
		r = K
		goto c
	}
	aG = 3
	N = e - aG
	ah = 0
	O = h + 19
	if base.B2i32(O&aG == ah)|base.B2i32(N == ah) != 0 {
		j = O
		k = N
		y = base.B2i32(N != ah)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB == p&255 {
		q = O
		r = N
		goto c
	}
	aH = e - 4
	j = h + 20
	k = aH
	y = base.B2i32(aH != 0)
	goto e
L:
	q = g
	r = e
	goto c
G:
	P = j
	ai = k
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = bD ^ aI*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		q = P
		r = ai
		goto c
	}
	aL = 4
	aM = P + aL
	aj = ai - aL
	if 3 < uint32(aj) {
		P = aM
		ai = aj
		goto M
	}
	aN = aM
	ak = aj
	goto H
J:
	aR = Q
	goto K
i:
	C = 0
	goto b
A:
	aS = d - 2
	aT = al - d
	aU = 1
	aV = d - aU
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+aV))))
	f = g
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aT) < uint32(f) {
		goto i
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aT + aU - f
	R = 0
	if base.B2i32(f&3 == R)|base.B2i32(i == R) == R {
		goto O
	}
	l = f
	n = i
	z = base.B2i32(i != R)
f:
	if z == 0 {
		goto m
	}
	a0 = s & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a0 == bK)|base.B2i32(uint32(n) < 4) == 0 {
		goto P
	}
	a5 = l
	as = n
Q:
	if as == 0 {
		goto m
	}
	t = a5
	u = as
d:
	Z = t
	a6 = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if s&255 == bM {
		goto S
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		Z = Z + a7
		a6 = a8
		goto R
	}
m:
	v = 0
T:
	if v == 0 {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(v+aV))))
	if bN == bF {
		goto U
	}
V:
	f = v + 1
	goto N
O:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG == s&255 {
		goto W
	}
	aW = 1
	S = i - aW
	am = 0
	T = f + aW
	if base.B2i32(T&3 == am)|base.B2i32(S == am) != 0 {
		l = T
		n = S
		z = base.B2i32(S != am)
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bH == s&255 {
		t = T
		u = S
		goto d
	}
	aX = 2
	U = i - aX
	an = 0
	V = f + aX
	if base.B2i32(V&3 == an)|base.B2i32(U == an) != 0 {
		l = V
		n = U
		z = base.B2i32(U != an)
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI == s&255 {
		t = V
		u = U
		goto d
	}
	ao = 3
	W = i - ao
	ap = 0
	X = f + ao
	if base.B2i32(X&ao == ap)|base.B2i32(W == ap) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ap)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bJ == s&255 {
		t = X
		u = W
		goto d
	}
	aY = 4
	aZ = i - aY
	l = f + aY
	n = aZ
	z = base.B2i32(aZ != 0)
	goto f
W:
	t = f
	u = i
	goto d
P:
	Y = l
	aq = n
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = bL ^ a0*16843009
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		t = Y
		u = aq
		goto d
	}
	a3 = 4
	a4 = Y + a3
	ar = aq - a3
	if 3 < uint32(ar) {
		Y = a4
		aq = ar
		goto X
	}
	a5 = a4
	as = ar
	goto Q
S:
	v = Z
	goto T
U:
	at = 0
	if aS == at {
		ax = at
		goto n
	}
	au = w + 17
	av = v + 1
	a9 = aS
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ba == bb {
		goto Z
	}
	ax = ba - bb
n:
	if ax == 0 {
		C = v
		goto b
	}
	goto V
Z:
	aw = 1
	bc = a9 - aw
	if bc != 0 {
		au = au + aw
		av = av + aw
		a9 = bc
		goto Y
	}
	ax = at
	goto n
aa:
	C = bf
	goto b
o:
	m.G0 = A + 1024
	goto aa
j:
	bf = 0
	goto o
C:
	ab = d
	ay = x
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto ac
	}
	be = al - d
	o = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) < uint32(o) {
		goto j
	}
	B = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == B {
		bf = o
		goto o
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bQ == bR {
		B = B + 1
		goto ae
	}
	if o == be {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	bT = *(*int32)(unsafe.Add(a, uint32(A+bS<<2)))
	o = o + bT
	goto ad
ac:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(A+bP<<2))) = ab
	bd = 1
	ab = ab - bd
	ay = ay + bd
	goto ab
D:
	bg = 3
	goto E
u:
	m.StepsLeft = b - 1
	Fn4547(m, aA)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, at, bb, d, W, e, t, bc, au, u, X, v, bd, av, w, Y int32
	var x, be, Z, y, aa, z, bf, aw, ax, g, h, q, ay, bg, A, ab int32
	var bh, az, aA, aB, aC, ac, aD, ad, l, n, B, aE, bi, aF, aG, ae int32
	var aH, aI, bj, aJ, C, af, bk, bl, i, aK, bm, bn, bo, aL, aM, D int32
	var bp, bq, aN, ag, br, E, aO, aP, aQ, ah, bs, F, G, r, aR, bt int32
	var ai, c, H, aS, f, I, bu, aT, J, aj, K, bv, aU, L, ak, N int32
	var bw, al, O, am, P, bx, aV, aW, j, k, s, aX, by, Q, an, bz int32
	var aY, aZ, a0, a1, ao, a2, ap, o, p, R, a3, bA, a4, a5, S, aq int32
	var a6, a7, a8, a9, ba, T, U, ar, as, bB int32
	V = 0
	if l4 != 0 {
		goto l
	}
	aI = l0 + 16
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l1&255)+uint32(_consts[4]))))
	C = aI
	af = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI+bj) <= uint32(C) {
		i = af
		aK = aJ
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+uint32(_consts[4]))))
	C = C + 1
	af = af + base.B2i32(bl == aJ)
	goto m
e:
	if i == 0 {
		goto n
	}
	if l5 != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aN = bq - i
	m.StepsLeft = a - 1
	ag = Fn4873(m, aN&-8+24)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ag))) = 94489280513
	E = ag
	aO = aN
r:
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = aO
	aP = 16
	aQ = E + aP
	ah = l0 + aP
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	F = ah + bs
	if l4 == 0 {
		goto s
	}
	c = ah
	H = aQ
	aS = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = F - c
	I = 0
	if base.B2i32(c&3 == I)|base.B2i32(f == I) == I {
		goto u
	}
	j = c
	k = f
	s = base.B2i32(f != I)
c:
	if s == 0 {
		goto g
	}
	aX = l1 & 255
	by = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aX == by)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	a2 = j
	ap = k
w:
	if ap == 0 {
		goto g
	}
	o = a2
	p = ap
a:
	R = o
	a3 = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if l1&255 == bA {
		goto y
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		R = R + a4
		a3 = a5
		goto x
	}
g:
	S = 0
z:
	if S != 0 {
		goto A
	}
	T = c
	U = H
B:
	if uint32(F) <= uint32(T) {
		as = U
		goto h
	}
	ar = F - T
	if ar != 0 {
		goto C
	}
D:
	as = ar + U
h:
	bB = 0
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bB)
	m.StepsLeft = a
	return E
l:
	at = l0 + 16
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = at
	W = V
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = at + bb - d
	t = 0
	if base.B2i32(d&3 == t)|base.B2i32(e == t) == t {
		goto F
	}
	g = d
	h = e
	q = base.B2i32(e != t)
d:
	if q == 0 {
		goto i
	}
	ay = l1 & 255
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bg)|base.B2i32(uint32(h) < 4) == 0 {
		goto G
	}
	aD = g
	ad = h
H:
	if ad == 0 {
		goto i
	}
	l = aD
	n = ad
b:
	B = l
	aE = n
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if l1&255 == bi {
		goto J
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		B = B + aF
		aE = aG
		goto I
	}
i:
	ae = 0
K:
	if ae == 0 {
		i = W
		aK = V
		goto e
	}
	aH = 1
	d = ae + aH
	W = W + aH
	goto E
F:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bc == l1&255 {
		goto L
	}
	au = 1
	u = e - au
	X = 0
	v = d + au
	if base.B2i32(v&3 == X)|base.B2i32(u == X) != 0 {
		g = v
		h = u
		q = base.B2i32(u != X)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bd == l1&255 {
		l = v
		n = u
		goto b
	}
	av = 2
	w = e - av
	Y = 0
	x = d + av
	if base.B2i32(x&3 == Y)|base.B2i32(w == Y) != 0 {
		g = x
		h = w
		q = base.B2i32(w != Y)
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if be == l1&255 {
		l = x
		n = w
		goto b
	}
	Z = 3
	y = e - Z
	aa = 0
	z = d + Z
	if base.B2i32(z&Z == aa)|base.B2i32(y == aa) != 0 {
		g = z
		h = y
		q = base.B2i32(y != aa)
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bf == l1&255 {
		l = z
		n = y
		goto b
	}
	aw = 4
	ax = e - aw
	g = d + aw
	h = ax
	q = base.B2i32(ax != 0)
	goto d
L:
	l = d
	n = e
	goto b
G:
	A = g
	ab = h
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = *(*int32)(unsafe.Add(b, uint32(A)))
	az = bh ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		l = A
		n = ab
		goto b
	}
	aB = 4
	aC = A + aB
	ac = ab - aB
	if 3 < uint32(ac) {
		A = aC
		ab = ac
		goto M
	}
	aD = aC
	ad = ac
	goto H
J:
	ae = B
	goto K
j:
	m.StepsLeft = a
	return l0
n:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bn + 1
	goto j
o:
	bo = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = bo + i
	goto p
q:
	aL = l3 - 1
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	D = Fn4886(m, i, aL, aM&-8+24)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(D))) = 94489280513
	E = D
	aO = aM + aL*i
	goto r
f:
	m.StepsLeft = a
	return 0
N:
	m.StepsLeft = a
	return 0
s:
	G = ah
	r = aQ
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(F) <= uint32(G) {
		as = r
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[4]))))
	if bt == aK {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(aR)
	ai = 1
k:
	G = G + 1
	r = r + ai
	goto O
P:
	if l3 == 0 {
		ai = l3
		goto k
	}
	base.MemoryCopy(m, r, l2, l3)
	ai = l3
	goto k
u:
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bu == l1&255 {
		goto Q
	}
	aT = 1
	J = f - aT
	aj = 0
	K = c + aT
	if base.B2i32(K&3 == aj)|base.B2i32(J == aj) != 0 {
		j = K
		k = J
		s = base.B2i32(J != aj)
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bv == l1&255 {
		o = K
		p = J
		goto a
	}
	aU = 2
	L = f - aU
	ak = 0
	N = c + aU
	if base.B2i32(N&3 == ak)|base.B2i32(L == ak) != 0 {
		j = N
		k = L
		s = base.B2i32(L != ak)
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bw == l1&255 {
		o = N
		p = L
		goto a
	}
	al = 3
	O = f - al
	am = 0
	P = c + al
	if base.B2i32(P&al == am)|base.B2i32(O == am) != 0 {
		j = P
		k = O
		s = base.B2i32(O != am)
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bx == l1&255 {
		o = P
		p = O
		goto a
	}
	aV = 4
	aW = f - aV
	j = c + aV
	k = aW
	s = base.B2i32(aW != 0)
	goto c
Q:
	o = c
	p = f
	goto a
v:
	Q = j
	an = k
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(Q)))
	aY = bz ^ aX*16843009
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		o = Q
		p = an
		goto a
	}
	a0 = 4
	a1 = Q + a0
	ao = an - a0
	if 3 < uint32(ao) {
		Q = a1
		an = ao
		goto R
	}
	a2 = a1
	ap = ao
	goto w
y:
	S = R
	goto z
A:
	aq = S - c
	if aq != 0 {
		goto S
	}
T:
	a6 = H + aq
	if l3 != 0 {
		goto U
	}
V:
	a7 = 1
	a8 = S + a7
	a9 = l3 + a6
	ba = aS - a7
	if ba != 0 {
		c = a8
		H = a9
		aS = ba
		goto t
	}
	T = a8
	U = a9
	goto B
S:
	base.MemoryCopy(m, H, c, aq)
	goto T
U:
	base.MemoryCopy(m, a6, l2, l3)
	goto V
C:
	base.MemoryCopy(m, U, T, ar)
	goto D
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, g, N, r, O, P, Q, w, R, h, x, S, T, i, j int32
	var k, U, s, V, W, X, y, Y, l, z, Z, aa, d, n, o, ab int32
	var t, ac, ad, ae, A, af, B, ag, ah, p, q, ai, aj, C, D, E int32
	var F, G, ak, al, H, e, f, I, J, K, am, u, v, an, ao int32
	L = m.G0
	b = L - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 6 {
		i = l1
		j = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	if r&65280 != 0 {
		goto g
	}
	w = r
h:
	if w&255 == 6 {
		goto i
	}
	h = b + 32
	m.StepsLeft = c - 1
	x = Fn691(m, h, 1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		i = h
		j = x
		goto b
	}
	m.StepsLeft = c - 1
	Fn666(m, 1, 4, h)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	I = h
	J = l2
	K = l3
j:
	m.StepsLeft = c - 1
	Fn4547(m, I)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = J
	v = K
k:
	if b+16 == u {
		goto l
	}
m:
	if v == b {
		goto n
	}
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 6 {
		d = l2
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if s&65280 != 0 {
		goto o
	}
	y = s
p:
	if y&255 == 6 {
		goto q
	}
	l = b + 16
	m.StepsLeft = c - 1
	z = Fn691(m, l, 2)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z != 0 {
		d = l
		n = z
		goto c
	}
	m.StepsLeft = c - 1
	Fn666(m, 2, 4, l)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = l
	f = l3
d:
	if i != b+32 {
		u = e
		v = f
		goto k
	}
	I = i
	J = e
	K = f
	goto j
g:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	w = Q
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = b + 32
	j = R
	goto b
a:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ab == 6 {
		p = l3
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if t&65280 != 0 {
		goto r
	}
	A = t
s:
	if A&255 == 6 {
		goto t
	}
	m.StepsLeft = c - 1
	B = Fn691(m, b, 3)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		goto e
	}
	m.StepsLeft = c - 1
	Fn666(m, 3, 4, b)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	f = b
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	y = X
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	n = Y
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ai == 0 {
		goto u
	}
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(D) < uint32(E) {
		goto v
	}
	F = E
w:
	m.StepsLeft = c - 1
	G = Fn1591(m, j, n+C, q+C, F)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al&64 != 0 {
		goto x
	}
	H = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	e = d
	f = p
	goto d
r:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	A = ae
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	p = b
	q = af
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	e = d
	f = p
	goto d
v:
	F = D
	goto w
x:
	H = 6
	goto y
l:
	m.StepsLeft = c - 1
	Fn4547(m, u)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn4547(m, v)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, j, d, u, q, v, n, k, b, f, w, x, o, y, z, A int32
	var B, C, D, E, r, p, F, G, H, e, I, g, J, K, i, L int32
	var N, h, O, s, P, Q, l int32
	t = m.G0
	j = t - 256
	m.G0 = j
	m.StepsLeft = c - 1
	d = Fn4876(m, 4, l1, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = c - 1
	Fn1530(m, l2, l3, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = d + 16
	k = l0
	b = n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(l0+l1) {
		goto f
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	g = b - n
	if uint32(q) <= uint32(g) {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	i = Fn4877(m, d, 1, g, 24)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N & -513
	l = i
c:
	m.G0 = j + 256
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c
	return 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
	if w != 0 {
		goto h
	}
	o = b
i:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	e = o + 1
a:
	k = k + 1
	b = e
	goto e
j:
	switch f - 7 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	default:
	}
	r = 7
	p = 48
	F = f&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(F)
	G = int32(uint32(f)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	H = int32(uint32(f)>>3)&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	e = b + 4
	goto a
h:
	x = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	if uint32((f-127)&255) <= 160 {
		goto j
	}
	o = b + 1
	goto i
p:
	E = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	e = b + 2
	goto a
l:
	D = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	e = b + 2
	goto a
o:
	C = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	e = b + 2
	goto a
k:
	B = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	e = b + 2
	goto a
q:
	A = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = b + 2
	goto a
m:
	z = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	e = b + 2
	goto a
n:
	y = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	e = b + 2
	goto a
g:
	l = d
	goto c
d:
	m.StepsLeft = c - 1
	h = Fn4873(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = g + 1
	if s != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		l = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q - 1
	l = h
	goto c
r:
	base.MemoryCopy(m, h+16, n, s)
	goto s
}
func Fn1603(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, x, n, o, t, d, p, k, y, z, c, A, l, e, h, i int32
	var B, C, D, q, u, v, E, F, f, G, H, j, I, J, g, K int32
	var w, L, N, r int32
	s = 0
	if l0 == s {
		goto d
	}
	n = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = n + o
	d = s
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = d + n
	if uint32(p) < uint32(t) {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&64 != 0 {
		r = l0
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	m.StepsLeft = b
	return l0
d:
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b
	return x
a:
	m.StepsLeft = b
	return r
g:
	m.StepsLeft = b - 1
	c = Fn4876(m, 2, o-d, d&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o<<1 - d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if d != 0 {
		goto h
	}
i:
	e = d + l
	h = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(t) {
		goto k
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = e - l
	if 17 <= uint32(F-f) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	r = c
	goto a
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(k == 0)|base.B2i32(k == 34)|(base.B2i32(k == 39)|base.B2i32(k == 92)) != 0 {
		goto g
	}
	d = d + 1
	goto e
b:
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, l, n, d)
	goto i
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(i == 92)|base.B2i32(i == 34)|base.B2i32(i == 39) == 0 {
		goto m
	}
	C = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = e + 1
	u = D
n:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(u)
	v = q + 1
o:
	e = v
	h = h + 1
	goto j
m:
	if i != 0 {
		q = e
		u = i
		goto n
	}
	B = 12380
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	v = e + 2
	goto o
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn4877(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J & -513
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b - 1
	g = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = f + 1
	if w != 0 {
		goto p
	}
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		r = g
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N - 1
	m.StepsLeft = b
	return g
p:
	base.MemoryCopy(m, g+16, l, w)
	goto q
}
func Fn1617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aE, Q, R, aF, d, S, u, T, c, aG, o, aH, p, aI, U int32
	var q, aJ, v, f, V, W, X, Y, w, Z, aa, ab, x, ac, ad, aK int32
	var j, e, aL, ae, af, ag, ah, aM, y, aN, aO, z, A, aP, aQ, aR int32
	var aS, k, aT, aU, ai, aV, aW, aX, aY, B, C, D, aj, ak, al, E int32
	var am, F, aZ, a0, a1, a2, g, a3, an, a4, a5, G, H, I, ao, ap int32
	var aq, J, ar, K, a6, a7, a8, r, a9, s, ba, as, t, bb, L, h int32
	var at, au, av, aw, N, ax, ay, az, O, aA, aB, bc, l, i, n, bd int32
	var aC, be, aD int32
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P == 1 {
		goto o
	}
	if uint32(P) < 255 {
		d = l1
		goto i
	}
	R = 0
	m.StepsLeft = b - 1
	Fn6150(m, R, 2, 8469908, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	S = 0
	u = d + 16
	if d != 0 {
		goto p
	}
	T = S
q:
	m.StepsLeft = b - 1
	c = Fn6305(m, l0, T)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto r
	}
	aD = S
s:
	m.StepsLeft = b
	return aD
o:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aE != 48 {
		goto t
	}
	Q = 0
u:
	d = Q
	goto i
t:
	Q = l1
	goto u
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
p:
	T = u
	goto q
r:
	if d == 0 {
		goto g
	}
	if c&3 == 0 {
		f = c
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG == 0 {
		goto v
	}
	o = c + 1
	if o&3 == 0 {
		f = o
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aH == 0 {
		j = o
		goto d
	}
	p = c + 2
	if p&3 == 0 {
		f = p
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aI == 0 {
		j = p
		goto d
	}
	U = 3
	q = c + U
	if q&U == 0 {
		f = q
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aJ == 0 {
		j = q
		goto d
	}
	v = c + 4
	if v&3 != 0 {
		j = v
		goto d
	}
	f = v
c:
	V = f - 5
	W = f - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 4
	Y = V + X
	w = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = w
		goto w
	}
	ab = Y
	x = w
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	ad = ab + ac
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aK != 0 {
		ab = ad
		x = x + ac
		goto x
	}
	j = ad
d:
	e = j - c
y:
	aL = 1
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(aL)
	if l0 != 0 {
		goto z
	}
	ae = 0
A:
	if ae == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 != e {
		goto g
	}
	G = 0
	if e == G {
		K = G
		goto j
	}
	H = u
	I = c
	ao = e
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap == aq {
		goto D
	}
	K = ap - aq
j:
	if K != 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a6&64 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
	goto b
g:
	if c&3 == 0 {
		h = c
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 == 0 {
		goto E
	}
	r = c + 1
	if r&3 == 0 {
		h = r
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a9 == 0 {
		l = r
		goto f
	}
	s = c + 2
	if s&3 == 0 {
		h = s
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ba == 0 {
		l = s
		goto f
	}
	as = 3
	t = c + as
	if t&as == 0 {
		h = t
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bb == 0 {
		l = t
		goto f
	}
	L = c + 4
	if L&3 != 0 {
		l = L
		goto f
	}
	h = L
e:
	at = h - 5
	au = h - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	N = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = N
		goto F
	}
	az = aw
	O = N
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bc != 0 {
		az = aB
		O = O + aA
		goto G
	}
	l = aB
f:
	i = l - c
H:
	m.StepsLeft = b - 1
	n = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aC = n + 16
	if i != 0 {
		goto I
	}
J:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aC))) = uint8(be)
	aD = n
	goto s
v:
	e = 0
	goto y
z:
	ae = base.B2i32(l0 != 6)
	goto A
B:
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	if af != 0 {
		goto K
	}
	ag = 28076628
	*(*int32)(unsafe.Add(a, _consts[30])) = ag
	ah = ag
L:
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aM != 0 {
		goto M
	}
	aR = 0
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(aR)
N:
	aS = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(aS)
k:
	k = *(*int32)(unsafe.Add(a, _consts[33]))
	if k == 0 {
		goto h
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aT&64 != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = aU - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	if e != 1 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW != 67 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b
	return aX
K:
	ah = af
	goto L
M:
	m.StepsLeft = b - 1
	y = Fn6303(m, 14)
	a = m.M
	b = m.StepsLeft
	aN = 1
	*(*uint16)(unsafe.Add(a, _consts[31])) = uint16(aN)
	if y == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aO = Fn6393(m, y)
	a = m.M
	b = m.StepsLeft
	z = 10216800
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aP = Fn6393(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aQ = Fn4594(m, y, aO, A, aP)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		z = z + 4
		goto O
	}
	goto N
l:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aY != e {
		goto m
	}
	B = 0
	if e == B {
		F = B
		goto n
	}
	C = u
	D = c
	aj = e
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak == al {
		goto Q
	}
	F = ak - al
n:
	if F != 0 {
		goto m
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aZ&64 == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a1&64 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
	goto b
m:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 22
	an = g + 16
	if e != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[33])) = g
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(an+e))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	m.StepsLeft = b
	return g
Q:
	E = 1
	am = aj - E
	if am != 0 {
		C = C + E
		D = D + E
		aj = am
		goto P
	}
	F = B
	goto n
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
	goto S
T:
	base.MemoryCopy(m, an, c, e)
	goto U
D:
	J = 1
	ar = ao - J
	if ar != 0 {
		H = H + J
		I = I + J
		ao = ar
		goto C
	}
	K = G
	goto j
E:
	i = 0
	goto H
I:
	base.MemoryCopy(m, aC, c, i)
	goto J
}
func Fn1620(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, e, K, q, L, k, N, O, r, s, P, c, l, Q, t int32
	var u, R, S, v, w, x, y, z, A, B, T, U, f, V, n, W int32
	var X, Y, d, Z, C, i, aa, D, E, g, o, F, ab, G, h, H int32
	var I, j, ac int32
	p = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 2 {
		goto g
	}
	k = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn678(m, k, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if s != 0 {
		c = s
		goto d
	}
	y = 9
	z = k
	A = r
	B = 4
i:
	m.StepsLeft = b - 1
	Fn661(m, y, A, 0, B, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	if f < 0 {
		goto j
	}
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = U
	goto e
f:
	y = x
	z = v
	A = w
	B = 0
	goto i
g:
	q = 2
	m.StepsLeft = b - 1
	Fn660(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		v = p
		w = p
		x = 1
		goto f
	}
b:
	m.StepsLeft = b
	return
d:
	l = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto n
	}
	u = 2
	m.StepsLeft = b - 1
	R = Fn685(m, l, e+12, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto m
	}
	v = l
	w = u
	x = 9
	goto f
h:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	c = O
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	f = t
	goto e
j:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
o:
	if f == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	d = Fn4886(m, n, f, 24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	C = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f * n
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa&512 | 22
	D = 16
	E = c + D
	g = d + D
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = i * o
	if i == C {
		goto q
	}
	if i != 0 {
		goto r
	}
s:
	G = g + F
	h = i + g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) <= uint32(h) {
		goto c
	}
	H = h - g
	I = G - h
	if H < I {
		goto u
	}
	j = I
v:
	if j != 0 {
		goto w
	}
x:
	h = h + j
	goto t
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto o
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(d+F)+16)) = uint8(ac)
	goto a
q:
	if o == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	base.MemoryFill(m, g, ab, o)
	goto c
r:
	base.MemoryCopy(m, g, E, i)
	goto s
u:
	j = H
	goto v
w:
	base.MemoryCopy(m, h, g, j)
	goto x
}
func Fn1786(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, S, c, A, T, B, U, o, V, C, D, E, F, W, X, Y int32
	var Z, aa, p, ab, ac, G, q, e, j, ad, ae, af, d, r, H, I int32
	var s, J, ag, t, K, ah, ai, u, aj, ak, al, am, an, ao, v, L int32
	var h, w, x, ap, k, N, i, aq, y, z, O, P, f, l, ar, as int32
	var Q, g, at, au, av, aw, ax, R, ay int32
	_, _, _ = al, au, aw
	n = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	A = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != A {
		goto g
	}
	o = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 7 {
		goto h
	}
	C = o
	D = 1
	E = 9
	F = 6
i:
	m.StepsLeft = b - 1
	Fn661(m, E, D, 0, F, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	m.StepsLeft = b - 1
	Z = Fn4409(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = 0
	q = ab
	e = ac
	j = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ad&4 != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = ae
	r = af
	H = j
	I = e + 24
m:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 0 {
		goto c
	}
	if s == 10 {
		goto n
	}
	t = e
	K = s
o:
	switch K&255 - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	R = 0
	m.StepsLeft = b - 1
	Fn6150(m, R, 2, 8508023, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	G = d
	q = q - 1
	e = I
	j = H
	goto k
g:
	B = 1
	m.StepsLeft = b - 1
	Fn660(m, B, B)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		C = n
		D = n
		E = A
		F = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
l:
	d = G
	r = j
	H = j + 1
	I = e + 16
	goto m
q:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	v = 4
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if w <= 47 {
		goto s
	}
t:
	k = h + 16
	N = c + 28
	i = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = base.B2i32(aq == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(k+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		g = i
		goto b
	}
	O = x - y
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= z) != 0 {
		g = i
		goto b
	}
	f = z - 48
	l = y + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	if x == l {
		goto v
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	Q = (as - 48) & 255
	if 9 < uint32(Q) {
		g = i
		goto b
	}
	f = f*10 + Q
	l = l + 1
	goto u
p:
	if d != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	u = 4
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	al = Fn4453(m, aj, ak, c+8)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	t = J + 8
	K = ag
	goto o
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		u = 6
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	u = 262
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 != 0 {
		v = 6
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	v = 262
	goto e
d:
	m.StepsLeft = b - 1
	aw = Fn4437(m, L, h, c+8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
s:
	if w != 45 {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ap-58)&255) < 246 {
		goto d
	}
	goto t
x:
	if g == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	au = Fn4453(m, L, at, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	goto x
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar == 45 {
		goto y
	}
	if f < 0 {
		g = i
		goto b
	}
z:
	g = 1
	goto b
y:
	if f-1 < 0 {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - f
	goto z
}
func Fn1832(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, n, H, o, I, p, q, J, r, s, t, u, K, e, L int32
	var v, N, O, P, d, h, w, x, Q, i, j, y, z, R, S, T int32
	var U, V, A, B, W, C, f, X, Y, Z, aa, k, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, D, E, ao, F, g, ap, aq int32
	var ar, as, l, at int32
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	n = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != n {
		goto h
	}
	q = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	r = 1
	s = 9
	t = q
	u = 6
j:
	m.StepsLeft = b - 1
	Fn661(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L == v {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	w = d + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch x - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if x == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4571(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto p
	}
	F = d
	g = D
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn656(m, g)
	a = m.M
	b = m.StepsLeft
	l = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8451075
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8431026, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	o = 1
	m.StepsLeft = b - 1
	Fn660(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		p = 0
		r = p
		s = n
		t = 0
		u = p
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, z, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto v
	}
	C = d
	f = A
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn656(m, f)
	a = m.M
	b = m.StepsLeft
	k = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8451075
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8431026, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = j + i
	if base.B2i32(i < 0) == base.B2i32(y < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4571(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	f = W
	goto w
x:
	k = 8463158
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4571(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4571(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	g = ao
	goto q
r:
	l = 8463158
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto f
}
func Fn1833(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, k, H, l, I, n, o, J, p, q, r, s, K, e, L int32
	var N, O, P, d, h, t, u, Q, v, w, x, y, R, S, T, U int32
	var V, z, A, W, B, f, X, Y, Z, aa, i, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, C, D, ao, E, g, ap, aq, ar int32
	var as, j, at int32
	var F int64
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	k = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != k {
		goto h
	}
	o = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	p = 6
	q = o
	r = 9
	s = 1
j:
	m.StepsLeft = b - 1
	Fn661(m, r, s, 0, p, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	t = d + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch u - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if u == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4576(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 10 {
		goto p
	}
	E = d
	g = C
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn656(m, g)
	a = m.M
	b = m.StepsLeft
	j = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 8452955
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8431026, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	l = 1
	m.StepsLeft = b - 1
	Fn660(m, l, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, y, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto v
	}
	B = d
	f = z
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn656(m, f)
	a = m.M
	b = m.StepsLeft
	i = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8452955
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8431026, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.I64_extend_i32_s(v) * base.I64_extend_i32_s(w)
	x = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) == x>>31 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i32_s(v), base.F64_convert_i32_s(w))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4576(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	f = W
	goto w
x:
	i = 8463158
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4576(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4576(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	g = ao
	goto q
r:
	j = 8463158
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	j = ar + 16
	goto f
}
func Fn1873(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[35]))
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
	ag = Fn4905(m, l0, w, 0)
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
	Fn4827(m, c)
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
	p = Fn4402(m, A, 8487799, 27)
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
	d = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 94489280512
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		Y = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(Y)
		ap = *(*int64)(unsafe.Add(a, _consts[36]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
		aq = *(*int64)(unsafe.Add(a, _consts[37]))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
		ar = *(*int64)(unsafe.Add(a, _consts[38]))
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
func Fn2052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, aL, c, k, e, t, Y, aM, aN, E, aO, aP, aQ, j, aR, Z int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, aa, a1, a2, a3, a4, ab, a5 int32
	var l, u, a6, F, G, H, a7, v, a8, ac, a9, d, ba, bb, ad, bc int32
	var w, bd, x, be, y, bf, I, n, ae, af, ag, ah, J, ai, aj, ak int32
	var K, al, am, bg, q, z, an, f, L, r, h, ao, bh, bi, bj, bk int32
	var bl, bm, bn, bo, i, ap, o, bp, aq, N, bq, ar, O, br, as, P int32
	var bs, at, Q, bt, au, R, bu, av, aw, bv, S, ax, bw, ay, az, A int32
	var bx, T, by, bz, aA, bA, B, bB, C, bC, D, bD, U, p, aB, aC int32
	var aD, aE, V, aF, aG, aH, W, aI, aJ, bE, s, aK, bF, bG, bH, bI int32
	var g int32
	_ = ba
	X = 0
	aL = m.G0
	c = aL - 48
	m.G0 = c
	k = X
	e = X
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k&1 == 0 {
		goto h
	}
	t = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Y == -1 {
		g = e
		goto b
	}
	if Y != 255 {
		goto r
	}
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = t
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8440322, c+16)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	switch E - 192 {
	case 0, 1, 2, 3, 5, 6, 7, 9, 10, 11, 13, 14, 15:
		goto s
	case 4, 8, 12, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 28, 29, 30, 31, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto t
	case 25, 26:
		g = e
		goto b
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47:
		goto u
	case 63:
		goto h
	default:
	}
	if E == -1 {
		g = e
		goto b
	}
t:
	m.StepsLeft = a - 1
	aP = Fn2058(m, l0)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		k = 1
		goto c
	}
	g = e
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
r:
	t = t + 1
	goto q
u:
	if l1 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	bH = Fn2058(m, l0)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		k = 1
		goto c
	}
	g = e
	goto b
s:
	if e == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	a3 = Fn2058(m, l0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		k = 1
		goto c
	}
	g = e
	goto b
w:
	m.StepsLeft = a - 1
	j = Fn4880(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn2059(m, l0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = aT
	m.StepsLeft = a - 1
	aV = Fn2059(m, l0)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = aV
	m.StepsLeft = a - 1
	aX = Fn2059(m, l0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = aX
	m.StepsLeft = a - 1
	aZ = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+20)) = aZ
	if base.B2i32(l1 == 0)|base.B2i32(uint32(Z) < 8) != 0 {
		g = j
		goto b
	}
	aa = 1
	m.StepsLeft = a - 1
	a1 = Fn3042(m, l0, Z-8, aa)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		k = aa
		e = j
		goto c
	}
	g = j
	goto b
v:
	m.StepsLeft = a - 1
	ab = Fn2059(m, l0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if uint32(ab) < 2 {
		g = e
		goto b
	}
	l = ab - 2
	m.StepsLeft = a - 1
	u = Fn4873(m, l)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	F = 0
	G = u
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn3029(m, l0, G, l-F)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	v = H + F
	a8 = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	if base.B2i32(l == v)|base.B2i32(uint32(a8) <= uint32(H)) == 0 {
		goto y
	}
	if uint32(v) < uint32(l) {
		F = v
		G = G + H
		goto x
	}
	ac = v
z:
	if ac != l {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = E - 224
	d = c + 32
	m.StepsLeft = a - 1
	ba = Fn864(m, d, 16, 8516105, c)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d&3 == 0 {
		n = d
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bc == 0 {
		goto B
	}
	w = c + 33
	if w&3 == 0 {
		n = w
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bd == 0 {
		q = w
		goto e
	}
	x = c + 34
	if x&3 == 0 {
		n = x
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if be == 0 {
		q = x
		goto e
	}
	y = c + 35
	if y&3 == 0 {
		n = y
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bf == 0 {
		q = y
		goto e
	}
	I = c + 36
	if I&3 != 0 {
		q = I
		goto e
	}
	n = I
d:
	ae = n - 5
	af = n - 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 4
	ah = ae + ag
	J = af + ag
	ai = *(*int32)(unsafe.Add(b, uint32(J)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = J
		goto C
	}
	ak = ah
	K = J
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 1
	am = ak + al
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bg != 0 {
		ak = am
		K = K + al
		goto D
	}
	q = am
e:
	z = q - d
E:
	an = 0
	f = 5381
	L = an
	r = an
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = d + L
	ao = z + r
	if 8 <= uint32(ao) {
		goto G
	}
	o = d - r
	switch ao - 1 {
	case 0:
		goto H
	case 1:
		au = f
		R = o
		goto j
	case 2:
		goto I
	case 3:
		as = f
		P = o
		goto k
	case 4:
		goto J
	case 5:
		aq = f
		N = o
		goto l
	case 6:
		goto K
	default:
		S = f
	}
L:
	ax = *(*int32)(unsafe.Add(b, uint32(ad)+16))
	bw = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	ay = ax + (bw|S)<<2
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = *(*int32)(unsafe.Add(b, uint32(ay)))
	if az == -1 {
		goto N
	}
	A = az + ax
	bx = *(*int32)(unsafe.Add(b, uint32(A)+16))
	if bx != S|-2147483648 {
		goto i
	}
	T = *(*int32)(unsafe.Add(b, uint32(A)+20))
	if T == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(b, uint32(T)+12))
	if by != z {
		goto i
	}
	m.StepsLeft = a - 1
	bz = Fn6380(m, T+16, d, z)
	b = m.M
	a = m.StepsLeft
	if bz == 0 {
		aA = A
		goto m
	}
i:
	ay = A + 12
	goto M
y:
	ac = 0
	goto z
A:
	m.StepsLeft = a - 1
	Fn4827(m, u)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = e
	goto b
B:
	z = 0
	goto E
O:
	if aA == 0 {
		goto P
	}
Q:
	m.StepsLeft = a - 1
	Fn4827(m, u)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = 1
	goto c
G:
	bh = int32(*(*int8)(unsafe.Add(b, uint32(h+7))))
	bi = int32(*(*int8)(unsafe.Add(b, uint32(h+6))))
	bj = int32(*(*int8)(unsafe.Add(b, uint32(h+5))))
	bk = int32(*(*int8)(unsafe.Add(b, uint32(h+4))))
	bl = int32(*(*int8)(unsafe.Add(b, uint32(h+3))))
	bm = int32(*(*int8)(unsafe.Add(b, uint32(h+2))))
	bn = int32(*(*int8)(unsafe.Add(b, uint32(h+1))))
	bo = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	i = 33
	ap = 8
	f = bh + (bi+(bj+(bk+(bl+(bm+(bn+(bo+f*i)*i)*i)*i)*i)*i)*i)*i
	L = L + ap
	r = r - ap
	goto F
n:
	bv = int32(*(*int8)(unsafe.Add(b, uint32(aw))))
	S = bv + av*33
	goto L
j:
	bu = int32(*(*int8)(unsafe.Add(b, uint32(R))))
	av = bu + au*33
	aw = R + 1
	goto n
o:
	bt = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	au = bt + at*33
	R = Q + 1
	goto j
k:
	bs = int32(*(*int8)(unsafe.Add(b, uint32(P))))
	at = bs + as*33
	Q = P + 1
	goto o
p:
	br = int32(*(*int8)(unsafe.Add(b, uint32(O))))
	as = br + ar*33
	P = O + 1
	goto k
l:
	bq = int32(*(*int8)(unsafe.Add(b, uint32(N))))
	ar = bq + aq*33
	O = N + 1
	goto p
K:
	bp = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	aq = bp + f*33
	N = d - r + 1
	goto l
H:
	av = f
	aw = o
	goto n
I:
	at = f
	Q = o
	goto o
J:
	ar = f
	O = o
	goto p
m:
	goto O
N:
	aA = 0
	goto m
P:
	if d&3 == 0 {
		p = d
		goto f
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bA == 0 {
		goto R
	}
	B = c + 33
	if B&3 == 0 {
		p = B
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bB == 0 {
		s = B
		goto g
	}
	C = c + 34
	if C&3 == 0 {
		p = C
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bC == 0 {
		s = C
		goto g
	}
	D = c + 35
	if D&3 == 0 {
		p = D
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bD == 0 {
		s = D
		goto g
	}
	U = c + 36
	if U&3 != 0 {
		s = U
		goto g
	}
	p = U
f:
	aB = p - 5
	aC = p - 4
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 4
	aE = aB + aD
	V = aC + aD
	aF = *(*int32)(unsafe.Add(b, uint32(V)))
	aG = -2139062144
	if (16843008-aF|aF)&aG == aG {
		aB = aE
		aC = V
		goto S
	}
	aH = aE
	W = V
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = 1
	aJ = aH + aI
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bE != 0 {
		aH = aJ
		W = W + aI
		goto T
	}
	s = aJ
g:
	aK = s - d
U:
	m.StepsLeft = a - 1
	Fn716(m, l1, d, aK, u, l)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto Q
R:
	aK = 0
	goto U
}
func Fn2054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, i, Z, aa, r, s, ab, t, ac, ad, j, ae, af, ag, ah int32
	var u, v, w, x, k, ai, y, aj, ak, z, d, l, e, c, A, al int32
	var B, am, C, D, E, an, F, ao, ap, G, H, I, aq, J, ar, K int32
	var L, N, as, O, at, P, Q, R, au, S, T, U, V, av, W, f int32
	var X, n, o, aw, q, p, ax, ay, g int32
	h = 0
	Y = m.G0
	i = Y - 16
	m.G0 = i
	m.StepsLeft = b - 1
	Z = Fn3029(m, l0, i+12, 4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 4 {
		g = h
		goto b
	}
	if l1 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ab
h:
	m.StepsLeft = b - 1
	ac = Fn3042(m, l0, t-8, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn4848(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn3029(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 2 {
		goto i
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 != u)))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 == u)))))
	x = (v | w<<8) * 12
	m.StepsLeft = b - 1
	k = Fn4874(m, j, x+6)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = x + 4
	m.StepsLeft = b - 1
	aj = Fn3029(m, l0, k+2, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == y {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = h
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 16711935
	t = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
	goto h
i:
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = h
	goto b
j:
	z = 0
	d = z
	l = h
	e = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != w*3072+v*12 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = 0
	if base.B2i32(d == q)|base.B2i32(e == q) != 0 {
		g = q
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn4880(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	g = p
	goto b
l:
	c = l + k
	if l1 != 0 {
		goto m
	}
	A = 3
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if l1 != 0 {
		goto o
	}
	B = 2
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	C = c + 4
	D = c + 5
	if l1 != 0 {
		goto q
	}
	E = D
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l1 != 0 {
		goto s
	}
	F = C
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch an<<8 | ao - 1 {
	case 0, 5:
		goto u
	default:
		n = d
		o = e
	case 2:
		goto v
	case 3:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	}
d:
	d = n
	l = l + 12
	e = o
	goto k
m:
	A = 2
	goto n
o:
	B = 3
	goto p
c:
	X = am | al<<8
	switch X - 256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch X - 40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		n = d
		o = e
		goto d
	}
y:
	T = c + 10
	if l1 != 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	W = av
A:
	f = W
	goto c
w:
	P = c + 10
	if l1 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	S = au
C:
	f = S
	goto c
x:
	K = c + 10
	L = c + 11
	if l1 != 0 {
		goto D
	}
	N = L
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if l1 != 0 {
		goto F
	}
	O = K
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	f = base.I32_extend16_s(as<<8 | at)
	goto c
v:
	G = c + 10
	H = c + 11
	if l1 != 0 {
		goto H
	}
	I = H
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l1 != 0 {
		goto J
	}
	J = G
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f = aq<<8 | ar
	goto c
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	f = ap
	goto c
q:
	E = C
	goto r
s:
	F = D
	goto t
H:
	I = G
	goto I
J:
	J = H
	goto K
D:
	N = K
	goto E
F:
	O = L
	goto G
B:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	goto C
z:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 16711935
	W = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
	goto A
f:
	n = d
	o = f
	goto d
e:
	n = f
	o = e
	goto d
}
func Fn2062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, k, T, U, V, o, E, p, q, u, F, W, X, v, d int32
	var g, w, Y, Z, G, x, y, H, I, c, f, e, z, J, A, B int32
	var K, L, r, N, O, C, D, P, Q, R, aa, ab, h, i, j, l int32
	var n, ac, ad, s int32
	t = 0
	S = m.G0
	k = S + -8192
	m.G0 = k
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if T != 123 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if U != 125 {
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if V == 0 {
		goto e
	}
d:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if 123 == E {
		p = o
		goto i
	}
	if E != 0 {
		o = o + 2
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto e
	}
	q = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = q + k
	F = l0 + q
	if p != F {
		goto k
	}
	X = 0
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(X)
	v = p + 2
	d = v
	g = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch w - 123 {
	case 0:
		goto m
	case 1:
		l = d
		n = g
		goto b
	case 2:
		goto n
	default:
	}
	if w != 91 {
		goto o
	}
	G = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = G + 2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if y != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		G = x
		goto p
	}
	if y != 0 {
		goto s
	}
	I = d
t:
	l = I
	n = g
b:
	d = l + 2
	g = n
	goto l
c:
	m.G0 = k - -8192
	m.StepsLeft = a
	return s
e:
	m.StepsLeft = a - 1
	ac = Fn2063(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	s = ac
	goto c
k:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(W)
	q = q + 2
	goto j
n:
	if g == 0 {
		goto u
	}
	l = d
	n = g - 1
	goto b
m:
	l = d
	n = g + 1
	goto b
o:
	if w != 0 {
		l = d
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	Y = Fn2063(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		s = Y
		goto c
	}
f:
	m.StepsLeft = a
	return 0
q:
	H = base.B2i32(y != 93)
	goto r
s:
	I = x
	goto t
u:
	c = v
	f = v
	e = t
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(c) {
		goto w
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch z - 123 {
	case 0:
		goto x
	case 1:
		h = c
		i = f
		j = e
		goto a
	case 2:
		goto y
	default:
	}
	if z == 44 {
		goto z
	}
	if z != 91 {
		h = c
		i = f
		j = e
		goto a
	}
	J = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = J + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if B != 0 {
		goto B
	}
	K = 0
C:
	if K != 0 {
		J = A
		goto A
	}
	if B != 0 {
		goto D
	}
	L = c
E:
	h = L
	i = f
	j = e
a:
	c = h + 2
	f = i
	e = j
	goto v
w:
	s = 0
	goto c
g:
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = r + u
	O = r + f
	if uint32(c) <= uint32(O) {
		goto G
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	*(*uint16)(unsafe.Add(b, uint32(N))) = uint16(ab)
	r = r + 2
	goto F
z:
	if e != 0 {
		h = c
		i = f
		j = e
		goto a
	}
	goto g
y:
	if e == 0 {
		goto g
	}
	h = c
	i = f
	j = e - 1
	goto a
x:
	h = c
	i = f
	j = e + 1
	goto a
B:
	K = base.B2i32(B != 93)
	goto C
D:
	L = A
	goto E
H:
	h = c
	i = c + 2
	j = e
	goto a
G:
	C = N
	D = d + 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	Q = 2
	if P != 0 {
		C = C + Q
		D = D + Q
		goto I
	}
	m.StepsLeft = a - 1
	R = Fn2062(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	switch R + 3 {
	case 0, 3:
	default:
		s = R
		goto c
	}
J:
	goto H
	goto J
}
func Fn2091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, t, u, H, ac, n, ad, I, J, ae, K, c, L, af, o, ag int32
	var p, ah, q, ai, r, aj, v, e, N, O, P, Q, w, R, S, T int32
	var x, U, V, ak, h, W, i, X, Y, d, y, al, am, an, z, ao int32
	var ap, Z, aq, f, g, ar, as, at, au, av, aa, aw, ax, s, ay, j int32
	var az, aA, aB, k, aC, aD, ab, aE, aF, A, B, l, aG, aH, aI, C int32
	var D, E, F, aJ int32
	G = 0
	if l2 != 0 {
		goto i
	}
	t = 3
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) <= uint32(u-1) {
		goto k
	}
	n = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 6 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if K != 0 {
		c = K
		goto f
	}
	i = 0
m:
	if l2 != 0 {
		goto n
	}
	if u == 1 {
		goto o
	}
	X = 64
	Y = 3
	d = l0 - -64
p:
	if uint32(Y) <= uint32(u) {
		goto q
	}
	y = 0
r:
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if al == 0 {
		goto g
	}
	if d != 0 {
		goto s
	}
	ab = y
t:
	m.StepsLeft = b - 1
	aE = Fn2087(m, l2, i+16, 0, l1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = ab
	B = aE
u:
	if A == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4548(m, l+8)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
h:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, C, F, 0, E, D)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	t = 2
	goto j
k:
	H = 1
	m.StepsLeft = b - 1
	Fn660(m, H, t)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		C = H
		D = 0
		E = G
		F = G
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	L = 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c + L
	if o&3 == 0 {
		e = o
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag == 0 {
		goto w
	}
	p = c + 17
	if p&3 == 0 {
		e = p
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah == 0 {
		h = p
		goto c
	}
	q = c + 18
	if q&3 == 0 {
		e = q
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai == 0 {
		h = q
		goto c
	}
	r = c + 19
	if r&3 == 0 {
		e = r
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aj == 0 {
		h = r
		goto c
	}
	v = c + 20
	if v&3 != 0 {
		h = v
		goto c
	}
	e = v
b:
	N = e - 5
	O = e - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto x
	}
	T = Q
	x = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != 0 {
		T = V
		x = x + U
		goto y
	}
	h = V
c:
	W = h - o
z:
	if af == W {
		i = c
		goto m
	}
	C = 9
	D = n
	E = L
	F = 1
	goto e
l:
	I = 1
	m.StepsLeft = b - 1
	J = Fn678(m, n, I)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if J != 0 {
		c = J
		goto f
	}
	C = 9
	D = n
	E = 16
	F = I
	goto e
w:
	W = 0
	goto z
s:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ao == 7 {
		goto A
	}
	m.StepsLeft = b - 1
	aa = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ax == 10 {
		goto B
	}
	j = d
C:
	m.StepsLeft = b - 1
	Fn4548(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	k = j
d:
	m.StepsLeft = b - 1
	aC = Fn2087(m, 2, i+16, k, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	A = y
	B = aC
	goto u
g:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if am != 0 {
		ab = 0
		goto t
	}
	goto g
n:
	X = 48
	Y = 2
	d = 0
	goto p
q:
	y = l0 + X + 16
	goto r
A:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ap == 10 {
		goto D
	}
	f = z
	g = d
E:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ar) < 2 {
		k = g
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn4433(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if au&64 != 0 {
		k = g
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = av - 1
	k = g
	goto d
D:
	Z = z + 8
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aq
	g = Z
	goto E
F:
	m.StepsLeft = b - 1
	aA = Fn764(m, s, aa)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == -1 {
		goto h
	}
	k = s + 8
	goto d
B:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ay != 0 {
		goto F
	}
	j = s + 8
	goto C
v:
	m.StepsLeft = b - 1
	Fn758(m, l, B)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, v, w, x, y, c, k, e, f, z, A, l, B, C, D int32
	var E, F, G, H, I, J, g, n, o, d, p, K, L, N, h, q int32
	var O, P, Q, R, S, T, i, r, s, U, V, t, W, X int32
	var Y, Z, aa, ab, ac, ad int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u - 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ad
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2277(m, S, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = l1
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	m.StepsLeft = b
	return k
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2277(m, x, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return w
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return k
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto m
	}
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aa
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2277(m, I, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = l1
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	m.StepsLeft = b
	return k
m:
	if f != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2277(m, C, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return k
r:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l1 == z {
		goto s
	}
	l = f
t:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = A
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2277(m, F, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = H
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	goto q
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2277(m, W, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	goto c
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = h
	if h == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = V
	goto e
h:
	d = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		d = p
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h != 0 {
		t = l1
		goto e
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn2277(m, P, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = R
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	goto l
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ac, n, b, o, ad, ae, y, af, p, z, ag, ah, ai, A, e, q int32
	var r, aj, g, s, B, ak, C, D, E, al, F, am, G, t, an, ao int32
	var ap, H, h, f, i, aq, d, j, k, ar, I, J, K, l, L, u int32
	var v, as, w, N, O, P, at, Q, x, au, R, S, T, U, V, av int32
	var W, aw, X, Y, Z, ax, aa, ay, az, aA, ab int32
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = ac
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(n) {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(b) <= 127 {
		goto i
	}
	if b == 58853 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 65510 < uint32(b) {
		g = 65535
		goto a
	}
	if uint32(b) <= 40891 {
		goto k
	}
	if uint32(b) < 57344 {
		g = 65535
		goto a
	}
	if b == 65510 {
		g = 65535
		goto a
	}
	q = 11123280
	r = -114688
e:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(r+(q+b<<1)))))
	g = aj
a:
	s = g & 65535
	if s != 65535 {
		goto l
	}
	if uint32(A) < uint32(e+4) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 0
	if b != 59335 {
		goto m
	}
	w = 7457
n:
	N = 12600
	O = base.I32_div_u_s(w, N)
	P = 127
	at = O - P
	*(*uint8)(unsafe.Add(a, uint32(ap+e))) = uint8(at)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q + x
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = w - O*N
	S = 65535
	T = 1260
	U = base.I32_div_u_s(R&S, T)
	V = 48
	av = U | V
	*(*uint8)(unsafe.Add(a, uint32(Q+au))) = uint8(av)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + x
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = R - U*T
	Y = 10
	Z = base.I32_div_u_s(X&S, Y)
	ax = Z - P
	*(*uint8)(unsafe.Add(a, uint32(W+aw))) = uint8(ax)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = X - Z*Y | V
	*(*uint8)(unsafe.Add(a, uint32(aa+ay))) = uint8(az)
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aA + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	n = ab
	goto g
o:
	m.StepsLeft = c
	return 15
h:
	m.StepsLeft = c
	return 0
b:
	goto o
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == ad {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ae+o))) = uint8(b)
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(af) < uint32(p+z) {
		goto b
	}
	if p != 0 {
		goto q
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + ai
	goto c
p:
	m.StepsLeft = c
	return 1
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+z, y, p)
	goto r
k:
	if uint32(b-164) < 942 {
		goto s
	}
	if uint32(b) <= 7742 {
		g = 65535
		goto a
	}
	q = 11056976
	r = -15486
	goto e
s:
	q = 11055088
	r = -328
	goto e
l:
	if uint32(A) < uint32(e+2) {
		goto b
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = 65535
	D = 190
	E = base.I32_div_u_s(s&C, D)
	al = E - 127
	*(*uint8)(unsafe.Add(a, uint32(ak+e))) = uint8(al)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + B
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = F + am
	t = s - E*D
	if !(uint32(t&C) <= 62) {
		ao = t + 65
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
		goto c
	}
	an = t | 64
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(an)
	goto c
m:
	h = 207
	f = H
	i = H
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) <= uint32(i) {
		goto t
	}
	d = int32(uint32(h-i)>>1) + i
	j = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[39])))
	if uint32(j) < uint32(b) {
		goto u
	}
	if uint32(b) < uint32(j) {
		goto v
	}
	I = d
	J = j
w:
	u = J
	v = I
f:
	as = *(*int32)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[40])))
	w = as + b - u
	goto n
v:
	K = 0
	l = d - 1
	if l == K {
		h = K
		f = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[39])))
	if uint32(b) < uint32(L) {
		h = l
		f = d
		goto d
	}
	u = L
	v = l
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[39])))
	I = f
	J = aq
	goto w
u:
	k = d + 1
	if uint32(h) <= uint32(k) {
		f = d
		i = k
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[39])))
	if uint32(ar) <= uint32(b) {
		f = d
		i = k
		goto d
	}
	u = j
	v = d
	goto f
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, I, c, p, J, i, K, L, q, N, r, O, s, P int32
	var t, j, Q, R, u, k, S, v, e, l, n, w, T, U, x, V int32
	var y, z, A, B, C, D, E, F, W, d, o, X, Y, Z, aa, h int32
	var ab, f int32
	G = m.G0
	g = G - 16
	m.G0 = g
	m.StepsLeft = b - 1
	H = Fn2470(m, l1)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	c = I << 3
	if c+9995600 == 9995600 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if p == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	if uint32(l4) < uint32(J&127) {
		goto b
	}
	if l4 == 0 {
		goto f
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	u = R<<2 + 10036656
	k = p
g:
	m.StepsLeft = b - 1
	Fn2472(m, l0, l2, l3, k)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		goto d
	}
	e = v
	l = u
	n = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		f = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	T = Fn2470(m, w)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	x = 4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U<<3)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(V)
	e = e + 8
	l = l + x
	n = n - 1
	goto h
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
d:
	f = 0
	goto a
b:
	if uint32(l1-44032) <= 11171 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2472(m, l0, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ab)
	f = h + 8
	goto a
f:
	i = g + 12
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	if K < 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if s != 0 {
		goto k
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	j = t
e:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = j
	k = Q
	goto g
j:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	q = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	r = L<<(uint(q)%32) + N<<(uint(q)%32)
	O = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	j = r + 10036660
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	j = P<<2 + 10036656
	goto e
c:
	m.StepsLeft = b
	return 0
i:
	y = l1 + 21504
	z = 65535
	A = y & z
	B = 28
	C = base.I32_div_u_s(A, B)
	D = y - C*B
	E = D & z
	if E != 0 {
		goto l
	}
	F = 2
m:
	m.StepsLeft = b - 1
	Fn2472(m, l0, l2, l3, F)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto d
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(o)
	X = base.I32_rem_u_s(C, int32(21))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X + 4449
	Y = base.I32_div_u_s(A, int32(588))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y | 4352
	if E == o {
		goto n
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = (D + 4519) & 65535
	f = d + 24
	goto a
l:
	F = 3
	goto m
n:
	f = d + 16
	goto a
}
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d := m.M
	var h, f, i, j, k, l, n, o, c, g, a, b, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _ = j, A
	h = m.G0
	f = h - 32
	m.G0 = f
	i = *(*int32)(unsafe.Add(d, _consts[46]))
	m.StepsLeft = e - 1
	j = Fn707(m, f+16, i)
	d = m.M
	e = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, _consts[46]))
	n = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn775(m, l, n, 8398704, 7, l2)
	d = m.M
	e = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = 1
	switch l1 - c {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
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
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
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
	case 26:
		goto D
	case 27:
		goto E
	default:
		a = 8467755
		b = c
	}
a:
	*(*int32)(unsafe.Add(d, uint32(l3))) = a
	p = *(*int32)(unsafe.Add(d, _consts[47]))
	m.StepsLeft = e - 1
	q = Fn267(m, p, a)
	d = m.M
	e = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(d, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(d, uint32(f))) = q
	s = *(*int32)(unsafe.Add(d, _consts[46]))
	t = *(*int32)(unsafe.Add(d, uint32(f)+16))
	u = *(*int32)(unsafe.Add(d, _consts[3]))
	v = *(*int32)(unsafe.Add(d, uint32(u)+20))
	m.StepsLeft = e - 1
	Fn768(m, s, t, v, f)
	d = m.M
	e = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(d, _consts[46]))
	y = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn772(m, x, y, 8482160, 7, b)
	d = m.M
	e = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = e - 1
	A = Fn4451(m, l0, f+16)
	d = m.M
	e = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = f + 32
		m.StepsLeft = e
		return b
	}
c:
	m.StepsLeft = e
	return 0
b:
	a = g
	b = 0
	goto a
E:
	g = 8399733
	goto b
D:
	g = 8438447
	goto b
C:
	a = 8499924
	b = c
	goto a
B:
	a = 8491372
	b = c
	goto a
A:
	a = 8470496
	b = c
	goto a
z:
	g = 8422310
	goto b
y:
	g = 8413437
	goto b
x:
	a = 8462178
	b = c
	goto a
w:
	g = 8413459
	goto b
v:
	g = 8407098
	goto b
u:
	a = 8414512
	b = c
	goto a
t:
	a = 8402655
	b = c
	goto a
s:
	a = 8403950
	b = c
	goto a
r:
	a = 8427250
	b = c
	goto a
q:
	a = 8427274
	b = c
	goto a
p:
	a = 8403956
	b = c
	goto a
o:
	a = 8453599
	b = c
	goto a
n:
	a = 8427256
	b = c
	goto a
m:
	a = 8453623
	b = c
	goto a
l:
	a = 8507055
	b = c
	goto a
k:
	a = 8402680
	b = c
	goto a
j:
	g = 8402636
	goto b
i:
	a = 8402699
	b = c
	goto a
h:
	a = 8414495
	b = c
	goto a
g:
	g = 8402608
	goto b
f:
	a = 8403906
	b = c
	goto a
e:
	a = 8403927
	b = c
	goto a
d:
	g = 8492602
	goto b
}
func Fn2712(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, G, s, H, j, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, t, c, Y, f, Z, k, aa, l, ab, n, ac int32
	var o, d, u, v, w, x, p, y, z, A, q, B, C, ad, g, e int32
	var h, ae, D, af, ag, ah, ai, aj, E, ak, al, r, am, an, ao, ap int32
	var aq, ar int32
	F = m.G0
	i = F - 16
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 1 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch J - 1 {
	case 0:
		goto f
	case 1, 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	default:
	}
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	s = 1
	m.StepsLeft = b - 1
	Fn660(m, s, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	j = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	E = Fn4475(m, 11199636, aj)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	r = al
o:
	if r != 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+192))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = *(*int32)(unsafe.Add(a, uint32(X)+16))
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if Y&4 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
k:
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto a
j:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	goto a
i:
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+220))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	goto a
h:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	goto a
g:
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto a
f:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+248))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto a
q:
	f = c + 16
	if f&3 == 0 {
		d = f
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Z == 0 {
		goto s
	}
	k = c + 17
	if k&3 == 0 {
		d = k
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aa == 0 {
		g = k
		goto c
	}
	l = c + 18
	if l&3 == 0 {
		d = l
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 0 {
		g = l
		goto c
	}
	n = c + 19
	if n&3 == 0 {
		d = n
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ac == 0 {
		g = n
		goto c
	}
	o = c + 20
	if o&3 != 0 {
		g = o
		goto c
	}
	d = o
b:
	u = d - 5
	v = d - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	p = v + w
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = p
		goto t
	}
	A = x
	q = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 0 {
		A = C
		q = q + B
		goto u
	}
	g = C
c:
	e = g - f
v:
	m.StepsLeft = b - 1
	h = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = h + 16
	if e != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(af)
	goto a
s:
	e = 0
	goto v
w:
	base.MemoryCopy(m, D, f, e)
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
n:
	r = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	m.StepsLeft = b - 1
	am = Fn4348(m, 0, 8569033, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto a
}
func Fn2714(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, p, q, r, F, s, k, G, t, u, H, I, v, w, x int32
	var y, J, K, e, l, z, L, N, O, A, h, f, c, n, i, B int32
	var o, j, P, Q, R, S, g, T, U, C, D, V, W, X, Y, Z int32
	E = m.G0
	d = E - 16
	m.G0 = d
	p = 10
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto e
	}
	if q == 1 {
		e = p
		goto d
	}
	k = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto f
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn685(m, k, d+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	v = 9
	w = k
	x = u
h:
	y = 0
	m.StepsLeft = b - 1
	Fn661(m, v, x, y, y, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if base.B2i32(z == 6)&base.B2i32(e != 10) == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if e&-3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	n = -2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+16))))
	if base.B2i32(i != 32)&base.B2i32(4 < uint32((i-9)&255))|base.B2i32(c == f) == 0 {
		goto k
	}
	if uint32(f-c) < 3 {
		goto c
	}
	o = base.B2i32((i-43)&253 == 0)
	j = h + o + c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if P != 48 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	if Q|32 != 98 {
		goto c
	}
	if i != 45 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn4873(m, c^-1+f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	C = f - o - c - 2
	if C != 0 {
		goto m
	}
n:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+n))) = uint8(D)
	m.StepsLeft = b - 1
	V = Fn6377(m, g, D, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = K
	goto d
e:
	r = 1
	m.StepsLeft = b - 1
	Fn660(m, r, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		s = 0
		v = r
		w = s
		x = s
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto d
i:
	if z == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	N = Fn4559(m, l, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = N
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	A = L
	goto p
c:
	m.StepsLeft = b - 1
	Y = Fn6377(m, h+16, 0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto b
k:
	B = 1
	c = c + B
	n = n - B
	goto j
l:
	m.StepsLeft = b - 1
	R = Fn6377(m, j+18, 0, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
m:
	base.MemoryCopy(m, g+o, j+18, C)
	goto n
}
func Fn2770(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, af, c, y, ag, z, ah, A, r, ai, aj, B, C, ak, D, E int32
	var F, G, al, k, H, e, g, I, am, an, J, h, l, K, d, ao int32
	var ap, aq, L, N, ar, as, at, O, P, s, Q, au, t, R, S, av int32
	var aw, ax, T, ay, U, i, az, n, aA, o, aB, p, aC, u, f, V int32
	var W, X, Y, v, Z, aa, ab, w, ac, ad, aD, j, ae, q, aE, aF int32
	var aG, aH, aI int32
	_ = av
	x = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	y = 1
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ag != y {
		goto h
	}
	r = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ai == 6 {
		goto i
	}
	B = 1
	m.StepsLeft = a - 1
	C = Fn678(m, r, B)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto e
	}
	D = B
	E = r
	F = 9
	G = 4
j:
	m.StepsLeft = a - 1
	Fn661(m, F, D, 0, G, E)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
e:
	H = k + 16
	e = *(*int32)(unsafe.Add(b, uint32(k)+12))
	g = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == e {
		goto l
	}
	I = g + k
	am = int32(*(*uint8)(unsafe.Add(b, uint32(I+16))))
	if am == 28 {
		goto m
	}
n:
	g = g + 1
	goto k
h:
	z = 1
	m.StepsLeft = a - 1
	Fn660(m, z, z)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		A = 0
		D = A
		E = x
		F = y
		G = A
		goto j
	}
a:
	m.StepsLeft = a
	return
i:
	aj = *(*int32)(unsafe.Add(b, uint32(r)))
	k = aj
	goto e
o:
	h = J
	l = x
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) <= uint32(h) {
		goto b
	}
	K = h + 5
	if uint32(e) <= uint32(K) {
		goto b
	}
	d = h + H
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ao != 28 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(d+2))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(d+1))))
	L = int32(*(*int8)(unsafe.Add(b, uint32(d+3))))
	if L < 0 {
		goto q
	}
	P = L << 8
	s = K
	Q = 4
r:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(Q+d))))
	t = au | P
	if uint32(e) < uint32(t) {
		goto b
	}
	R = t + s
	if uint32(e) < uint32(R) {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(b, uint32(c))) = aq
	S = 16
	m.StepsLeft = a - 1
	av = Fn864(m, c+S, S, 8515940, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l != 0 {
		goto s
	}
	m.StepsLeft = a - 1
	T = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = T
	U = T
t:
	i = c + 16
	if i&3 == 0 {
		f = i
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if az == 0 {
		goto u
	}
	n = c + 17
	if n&3 == 0 {
		f = n
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aA == 0 {
		j = n
		goto d
	}
	o = c + 18
	if o&3 == 0 {
		f = o
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aB == 0 {
		j = o
		goto d
	}
	p = c + 19
	if p&3 == 0 {
		f = p
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aC == 0 {
		j = p
		goto d
	}
	u = c + 20
	if u&3 != 0 {
		j = u
		goto d
	}
	f = u
c:
	V = f - 5
	W = f - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 4
	Y = V + X
	v = W + X
	Z = *(*int32)(unsafe.Add(b, uint32(v)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = v
		goto v
	}
	ab = Y
	w = v
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 1
	ad = ab + ac
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aD != 0 {
		ab = ad
		w = w + ac
		goto w
	}
	j = ad
d:
	ae = j - i
x:
	m.StepsLeft = a - 1
	q = Fn4447(m, U, i, ae)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(q)+8)))
	if aF == 1 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	Fn724(m, q, s+H, t)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	h = R
	l = l - 1
	goto p
g:
	goto o
l:
	J = e
	goto g
m:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(I+17))))
	if uint32((an-1)&255) < 2 {
		J = g
		goto g
	}
	goto n
A:
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
b:
	goto A
q:
	N = h + 9
	if uint32(e) <= uint32(N) {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(d+6))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(d+5))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(d+7))))
	O = 8
	P = ar<<16 | as<<24 | at<<(uint(O)%32)
	s = N
	Q = O
	goto r
s:
	ax = *(*int32)(unsafe.Add(b, uint32(l1)))
	U = ax
	goto t
u:
	ae = 0
	goto x
y:
	m.StepsLeft = a - 1
	aG = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(q))) = aG
	goto z
}
func Fn2771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, V, c, n, W, X, Y, o, p, g, q, r, h, s, F, d int32
	var Z, i, aa, ab, G, ac, t, H, u, v, w, I, e, x, f, y int32
	var J, z, j, A, ad, K, L, k, N, O, l, P, Q, R, S, ae int32
	var af, T, U, B, C, ag, ah, ai, aj, D int32
	E = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	m.StepsLeft = b - 1
	X = Fn698(m, W, 8463231, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = base.B2i32(g == s) & base.B2i32(h == s) & base.B2i32(uint32(r) < uint32(p))
	if F != 0 {
		goto f
	}
	d = o
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	i = Fn4886(m, Z+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	G = Fn4886(m, ab+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
d:
	D = p * g
	goto c
e:
	D = r * h
	goto c
f:
	d = q
	goto g
h:
	if F != 0 {
		goto i
	}
	t = q
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = -1
	v = i
	w = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	u = u + 1
	v = v + 4
	w = w + g
	goto k
i:
	t = o
	goto j
l:
	I = 16
	x = i
	y = G
	z = H
	A = E
	e = x
	f = y
	J = z
	j = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(j) < uint32(ad) {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+J<<2)))
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = ag
	goto c
n:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K + h
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	k = 0
	N = K
	O = L
	l = 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if !(uint32(k) < uint32(P)) {
		x = f
		y = e
		z = P
		A = j + 1
		e = x
		f = y
		J = z
		j = A
		goto m
	}
	Q = O + g
	R = *(*int32)(unsafe.Add(a, uint32(e+l)))
	S = R + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+(t+I)))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+(d+I)))))
	if ae != af {
		goto p
	}
	T = 0
q:
	U = T + N
	if S < U {
		goto r
	}
	B = U
s:
	if Q < B {
		goto t
	}
	C = B
u:
	*(*int32)(unsafe.Add(a, uint32(f+l))) = C
	k = k + 1
	N = R
	O = C
	l = l + 4
	goto o
p:
	T = s
	goto q
r:
	B = S
	goto s
t:
	C = Q
	goto u
}
func Fn2847(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, F, ab, aX, G, ac, ad, ae, aY, af, f, ag, n, aZ, u, a0 int32
	var v, a1, w, a2, H, g, ah, ai, aj, ak, I, al, am, an, J, ao int32
	var ap, a3, o, aq, e, K, ar, a4, as, at, au, a5, L, c, a6, a7 int32
	var x, a8, y, a9, av, z, ba, N, h, aw, ax, ay, az, O, aA, aB int32
	var aC, P, aD, aE, bb, p, i, q, bc, aF, bd, be, bf, bg, bh, bi int32
	var A, aG, Q, bj, R, aH, S, T, bk, aI, bl, aJ, r, d, bm, B int32
	var bn, C, bo, aK, D, bp, U, j, aL, aM, aN, aO, V, aP, aQ, aR int32
	var W, aS, aT, bq, s, k, t, br, aU, bs, E, bt, aV, aW, X, Y int32
	var Z, aa, bu int32
	l = 0
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(F) {
		goto p
	}
	if F == 0 {
		goto i
	}
	G = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ac != 6 {
		goto q
	}
	af = *(*int32)(unsafe.Add(b, uint32(G)))
	if af != 0 {
		f = af
		goto l
	}
	e = 0
	K = l
m:
	ar = 0
	if F != 2 {
		L = ar
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch a4 - 2 {
	case 0:
		L = ar
		goto n
	case 1:
		goto r
	default:
	}
	as = 2
	at = l0 - -64
	m.StepsLeft = a - 1
	au = Fn682(m, at, as)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if au == 2 {
		goto s
	}
	L = base.B2i32(au != 0)
n:
	if e == 0 {
		goto i
	}
	if L != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	c = Fn1338(m, e, K)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if c&3 == 0 {
		h = c
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a7 == 0 {
		goto t
	}
	x = c + 1
	if x&3 == 0 {
		h = x
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if a8 == 0 {
		p = x
		goto c
	}
	y = c + 2
	if y&3 == 0 {
		h = y
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a9 == 0 {
		p = y
		goto c
	}
	av = 3
	z = c + av
	if z&av == 0 {
		h = z
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ba == 0 {
		p = z
		goto c
	}
	N = c + 4
	if N&3 != 0 {
		p = N
		goto c
	}
	h = N
b:
	aw = h - 5
	ax = h - 4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 4
	az = aw + ay
	O = ax + ay
	aA = *(*int32)(unsafe.Add(b, uint32(O)))
	aB = -2139062144
	if (16843008-aA|aA)&aB == aB {
		aw = az
		ax = O
		goto u
	}
	aC = az
	P = O
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 1
	aE = aC + aD
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bb != 0 {
		aC = aE
		P = P + aD
		goto v
	}
	p = aE
c:
	i = p - c
w:
	m.StepsLeft = a - 1
	q = Fn4873(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	aF = q + 16
	if i != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	bd = 0
	*(*uint8)(unsafe.Add(b, uint32(i+aF))) = uint8(bd)
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn661(m, aa, Z, 0, Y, X)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = a
	return
p:
	ab = 0
	m.StepsLeft = a - 1
	Fn660(m, ab, 2)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		X = l
		Y = ab
		Z = l
		aa = 1
		goto k
	}
a:
	m.StepsLeft = a
	return
o:
	X = G
	Y = 17
	Z = aW
	aa = 9
	goto k
j:
	A = 0
	m.StepsLeft = a - 1
	Fn6246(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aG = Fn6385(m, e, 61)
	b = m.M
	a = m.StepsLeft
	if e == aG {
		goto z
	}
	Q = aG - e
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(e+Q))))
	if bj != 0 {
		r = A
		goto d
	}
	R = *(*int32)(unsafe.Add(b, _consts[48]))
	if R == 0 {
		r = A
		goto d
	}
	aH = *(*int32)(unsafe.Add(b, uint32(R)))
	if aH == 0 {
		r = A
		goto d
	}
	S = aH
	T = R + 4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bk = Fn6395(m, e, S, Q)
	b = m.M
	a = m.StepsLeft
	if bk == 0 {
		goto B
	}
C:
	aJ = *(*int32)(unsafe.Add(b, uint32(T)))
	if aJ != 0 {
		S = aJ
		T = T + 4
		goto A
	}
	r = A
d:
	d = r
D:
	if d != 0 {
		goto E
	}
	E = 0
F:
	if E != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	bf = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = bf
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	bh = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	m.T0[bh].(func(*base.Module, int32))(m, l1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	ag = *(*int32)(unsafe.Add(b, uint32(f)+12))
	n = f + 16
	if n&3 == 0 {
		g = n
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aZ == 0 {
		goto H
	}
	u = f + 17
	if u&3 == 0 {
		g = u
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if a0 == 0 {
		o = u
		goto f
	}
	v = f + 18
	if v&3 == 0 {
		g = v
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if a1 == 0 {
		o = v
		goto f
	}
	w = f + 19
	if w&3 == 0 {
		g = w
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a2 == 0 {
		o = w
		goto f
	}
	H = f + 20
	if H&3 != 0 {
		o = H
		goto f
	}
	g = H
e:
	ah = g - 5
	ai = g - 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 4
	ak = ah + aj
	I = ai + aj
	al = *(*int32)(unsafe.Add(b, uint32(I)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = I
		goto I
	}
	an = ak
	J = I
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 1
	ap = an + ao
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if a3 != 0 {
		an = ap
		J = J + ao
		goto J
	}
	o = ap
f:
	aq = o - n
K:
	if ag == aq {
		e = n
		K = ag
		goto m
	}
	aW = 1
	goto o
q:
	ad = 1
	if ac == ad {
		e = l
		K = l
		goto m
	}
	m.StepsLeft = a - 1
	ae = Fn678(m, G, 1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ae != 0 {
		f = ae
		goto l
	}
	aW = ad
	goto o
H:
	aq = 0
	goto K
r:
	if e != 0 {
		goto j
	}
	goto i
s:
	X = at
	Y = as
	Z = 2
	aa = 9
	goto k
t:
	i = 0
	goto w
x:
	base.MemoryCopy(m, aF, c, i)
	goto y
z:
	d = 0
	goto D
L:
	r = aI + 1
	goto d
B:
	aI = S + Q
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bl == 61 {
		goto L
	}
	goto C
E:
	if d&3 == 0 {
		j = d
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bm == 0 {
		goto M
	}
	B = d + 1
	if B&3 == 0 {
		j = B
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bn == 0 {
		s = B
		goto h
	}
	C = d + 2
	if C&3 == 0 {
		j = C
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bo == 0 {
		s = C
		goto h
	}
	aK = 3
	D = d + aK
	if D&aK == 0 {
		j = D
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bp == 0 {
		s = D
		goto h
	}
	U = d + 4
	if U&3 != 0 {
		s = U
		goto h
	}
	j = U
g:
	aL = j - 5
	aM = j - 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = 4
	aO = aL + aN
	V = aM + aN
	aP = *(*int32)(unsafe.Add(b, uint32(V)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = V
		goto N
	}
	aR = aO
	W = V
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = 1
	aT = aR + aS
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bq != 0 {
		aR = aT
		W = W + aS
		goto O
	}
	s = aT
h:
	k = s - d
P:
	m.StepsLeft = a - 1
	t = Fn4873(m, k&-8+24)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(t))) = 94489280513
	aU = t + 16
	if k != 0 {
		goto Q
	}
R:
	bs = 0
	*(*uint8)(unsafe.Add(b, uint32(k+aU))) = uint8(bs)
	E = t
	goto F
M:
	k = 0
	goto P
Q:
	base.MemoryCopy(m, aU, d, k)
	goto R
G:
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	bt = *(*int32)(unsafe.Add(b, uint32(E)+4))
	if bt&64 != 0 {
		goto S
	}
	aV = 262
T:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aV
	m.StepsLeft = a
	return
S:
	aV = 6
	goto T
}
func Fn2866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, B, c, C, D, E, F, r, G, s, i, H, j, I, t, u int32
	var J, K, f, k, L, N, l, v, n, w, O, P, o, x, Q, g int32
	var R, e, y, z, S, A, T, U, h, V, W, X, Y, Z, d, aa int32
	var ab, ac, ad, ae int32
	var p, af, ag, ah int64
	q = 0
	B = m.G0
	c = B - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	m.StepsLeft = b - 1
	D = Fn698(m, C, 8566943, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto d
	}
e:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F == 11296320 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if j != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto b
	}
	u = 0
	m.StepsLeft = b - 1
	J = Fn4876(m, t, 16, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	f = 8
	k = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(L) <= uint32(k) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = N + f
	v = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-v)))
	w = 4
	O = *(*int32)(unsafe.Add(a, uint32(l-w)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = P + f
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o-w))) = O
	*(*int32)(unsafe.Add(a, uint32(o-v))) = n
	if x&65280 != 0 {
		goto m
	}
n:
	f = f + 16
	k = k + 1
	goto l
f:
	m.StepsLeft = b - 1
	r = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, r, s, int32(156))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	goto g
h:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	goto k
b:
	g = c + 32
	R = m.G0
	e = R - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	if y == 0 {
		goto o
	}
	h = y
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if V&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
r:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	af = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	ab = Fn4451(m, h, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ad&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	goto e
m:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	goto n
o:
	m.StepsLeft = b - 1
	z = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = z
	A = 0
	m.StepsLeft = b - 1
	Fn4405(m, z, A, 1142, A)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[50]))
	h = U
	goto p
q:
	m.StepsLeft = b - 1
	W = Fn4825(m, 28)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto r
s:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2869(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aw, D, N, O, ax, q, ay, P, Q, az, R, d, S, aA, r int32
	var aB, s, aC, t, aD, u, aE, E, g, T, U, V, W, F, X, Y int32
	var Z, G, aa, ab, aF, l, ac, h, ad, aG, ae, af, ag, aH, v, w int32
	var x, y, aI, n, e, aJ, aK, aL, aM, ah, aN, i, H, aO, aP, aQ int32
	var aR, aS, ai, aT, f, aU, z, aV, A, aW, B, aX, I, j, aj, ak int32
	var al, am, J, an, ao, ap, K, aq, ar, aY, o, k, p, aZ, as, a0 int32
	var at, c, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, au, bs, av int32
	var L, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH int64
	_, _, _, _ = bc, bv, bx, bz
	C = 0
	aw = m.G0
	D = aw - 32
	m.G0 = D
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-3) <= 4294967293 {
		goto m
	}
	q = l0 + 48
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay != 6 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != 0 {
		d = R
		goto i
	}
	h = 0
o:
	ad = 1
	if N == ad {
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aG - 2 {
	case 0:
		goto j
	case 1:
		n = ad
		goto g
	default:
	}
	ae = 2
	af = l0 - -64
	m.StepsLeft = b - 1
	ag = Fn682(m, af, ae)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if ag != 2 {
		goto p
	}
	v = 9
	w = ae
	x = af
	y = 2
h:
	m.StepsLeft = b - 1
	Fn661(m, v, y, 0, w, x)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	m.G0 = D + 32
	m.StepsLeft = b
	return
g:
	e = h + 16
	m.StepsLeft = b - 1
	aJ = Fn1387(m, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto q
	}
	if n == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aL = Fn1295(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto k
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn4371(m, ah, 8440259, ah)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
p:
	n = base.B2i32(ag != 0)
	goto g
j:
	n = 0
	goto g
m:
	O = 1
	m.StepsLeft = b - 1
	Fn660(m, O, 2)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		v = O
		w = C
		x = C
		y = C
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	S = 16
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = d + S
	if r&3 == 0 {
		g = r
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB == 0 {
		goto r
	}
	s = d + 17
	if s&3 == 0 {
		g = s
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aC == 0 {
		l = s
		goto d
	}
	t = d + 18
	if t&3 == 0 {
		g = t
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aD == 0 {
		l = t
		goto d
	}
	u = d + 19
	if u&3 == 0 {
		g = u
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aE == 0 {
		l = u
		goto d
	}
	E = d + 20
	if E&3 != 0 {
		l = E
		goto d
	}
	g = E
c:
	T = g - 5
	U = g - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	F = U + V
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = F
		goto s
	}
	Z = W
	G = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aF != 0 {
		Z = ab
		G = G + aa
		goto t
	}
	l = ab
d:
	ac = l - r
u:
	if aA == ac {
		h = d
		goto o
	}
	v = 9
	w = S
	x = q
	y = 1
	goto h
n:
	P = 1
	m.StepsLeft = b - 1
	Q = Fn678(m, q, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if Q != 0 {
		d = Q
		goto i
	}
	v = 9
	w = 16
	x = q
	y = P
	goto h
r:
	ac = 0
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	i = D + 12
	H = 17
	m.StepsLeft = b - 1
	aO = Fn320(m, 8405203, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aO
	m.StepsLeft = b - 1
	aP = Fn320(m, 8406771, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aP
	m.StepsLeft = b - 1
	aQ = Fn320(m, 8462624, 14)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	m.StepsLeft = b - 1
	aR = Fn320(m, 8496581, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aR
	m.StepsLeft = b - 1
	aS = Fn320(m, 8471040, 16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aS
	ai = 0
	aT = m.G0
	f = aT - 176
	m.G0 = f
	base.MemoryFill(m, f, ai, int32(40))
	if e != 0 {
		goto v
	}
	at = ai
w:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	c = f + 40
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	a7 = 11202028
	bB = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bC
	m.StepsLeft = b - 1
	Fn407(m, a7, 4)
	a = m.M
	b = m.StepsLeft
	bD = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bD
	a8 = 11202064
	bE = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bE
	m.StepsLeft = b - 1
	Fn407(m, a8, 8)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a9
	bF = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bG
	m.StepsLeft = b - 1
	Fn523(m)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bb
	bc = 11294908
	bH = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(bH, int64(32))
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bd
	be = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = be
	bf = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bm
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	bn = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bn
	m.StepsLeft = b - 1
	bo = Fn635(m, f)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == -1 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn626(m, i)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	if au == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4827(m, au)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = av
	L = av
l:
	m.StepsLeft = b - 1
	Fn545(m, f)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn628(m, f+40)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.G0 = f + 176
	if L == -1 {
		goto z
	}
	if n != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
v:
	if e&3 == 0 {
		j = e
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aU == 0 {
		goto B
	}
	z = h + 17
	if z&3 == 0 {
		j = z
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aV == 0 {
		o = z
		goto f
	}
	A = h + 18
	if A&3 == 0 {
		j = A
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aW == 0 {
		o = A
		goto f
	}
	B = h + 19
	if B&3 == 0 {
		j = B
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aX == 0 {
		o = B
		goto f
	}
	I = h + 20
	if I&3 != 0 {
		o = I
		goto f
	}
	j = I
e:
	aj = j - 5
	ak = j - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 4
	am = aj + al
	J = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = J
		goto C
	}
	ap = am
	K = J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	ar = ap + aq
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aY != 0 {
		ap = ar
		K = K + aq
		goto D
	}
	o = ar
f:
	k = o - e
E:
	m.StepsLeft = b - 1
	p = Fn4873(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	as = p + 16
	if k != 0 {
		goto F
	}
G:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+as))) = uint8(a0)
	at = p
	goto w
B:
	k = 0
	goto E
F:
	base.MemoryCopy(m, as, e, k)
	goto G
x:
	m.StepsLeft = b - 1
	Fn4358(m, 3, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = -1
	goto l
y:
	L = 0
	goto l
z:
	if n != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	m.StepsLeft = b - 1
	bv = Fn1290(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto I
A:
	m.StepsLeft = b - 1
	bx = Fn1294(m, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn1293(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, E, af, F, i, u, v, ag, o, j, ah, w, x, G int32
	var H, f, p, ai, aj, I, g, ak, al, am, an, ao, h, J, ap, K int32
	var L, k, aq, ar, N, O, l, as, n, at, au, av, P, aw, Q, ax int32
	var R, S, q, ay, az, r, aA, aB, aC, aD, aE, e, T, U, aF, aG int32
	var y, z, aH, V, A, W, s, t, aI, X, aJ, aK, Y, B, Z, C int32
	var D, aL, aM, aN, aO, aP, aQ, d, aR, aS, aa, aT, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, ac, a2, a3, a4, a5, a6, a7, a8 int32
	_, _, _, _, _ = al, an, aF, a4, a7
	ad = m.G0
	c = ad - 16
	m.G0 = c
	switch l3 - 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
o:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(J) <= 1 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if K == 48 {
		e = h
		goto f
	}
	L = K
q:
	if 57 < base.I32_extend8_s(L) {
		e = h
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	aq = Fn4553(m, h+16, J, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 4 {
		e = N
		goto f
	}
	O = 0
	m.StepsLeft = b - 1
	l = Fn6376(m, N+16, O, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if at&4 != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = Q + (ax|l)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto g
	}
	q = S + Q
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if l == ay {
		goto t
	}
u:
	R = q + 12
	goto s
n:
	if l1 == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae != 0 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u <= 47 {
		goto x
	}
y:
	o = i + 16
	j = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(ah == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		g = j
		goto c
	}
	G = v - w
	H = 10
	if base.B2i32(H < G)|base.B2i32(G == H)&base.B2i32(51 <= x) != 0 {
		g = j
		goto c
	}
	f = x - 48
	p = w + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if v == p {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	I = (aj - 48) & 255
	if 9 < uint32(I) {
		g = j
		goto c
	}
	f = f*10 + I
	p = p + 1
	goto z
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	goto w
d:
	m.StepsLeft = b - 1
	an = Fn4437(m, F, i, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
x:
	if u != 45 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ag-58)&255) < 246 {
		goto d
	}
	goto y
B:
	if g == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	al = Fn4453(m, F, ak, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
c:
	goto B
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 45 {
		goto C
	}
	if f < 0 {
		g = j
		goto c
	}
D:
	g = 1
	goto c
C:
	if f-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto D
a:
	m.StepsLeft = b
	return
e:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aR != 7 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a1 != 0 {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a4 = Fn4451(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
f:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto K
	}
	y = U
L:
	z = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if V == -1 {
		goto i
	}
	A = V + z
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == e {
		C = A
		goto j
	}
	s = A
	t = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aI != y) != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aJ {
		goto k
	}
	m.StepsLeft = b - 1
	aK = Fn6380(m, t+16, e+16, X)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		C = s
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Y == -1 {
		goto i
	}
	B = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != e {
		s = B
		t = Z
		goto M
	}
	C = B
j:
	D = C
N:
	if D != 0 {
		d = D
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn4439(m, aN, aO, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto e
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	L = ap
	goto q
O:
	if r != 0 {
		d = r
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	aD = Fn4450(m, aC, l, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto e
h:
	goto O
g:
	r = 0
	goto h
r:
	au = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(au) <= uint32(l) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = av + l<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aw != 0 {
		r = P
		goto h
	}
	goto g
t:
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if az == 0 {
		r = q
		goto h
	}
	goto u
K:
	m.StepsLeft = b - 1
	aF = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aG
	goto L
i:
	D = 0
	goto N
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aS == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aT - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	aW = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	goto F
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a7 = Fn725(m, a6, l2, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
G:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY != 6 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if a0 != 0 {
		goto m
	}
	goto H
I:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
	goto J
}
func Fn2979(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, aJ, o, aK, W, aL, p, aM, X, Y, aN, Z, e, aa, aO, q int32
	var aP, r, aQ, s, aR, t, aS, E, h, ab, ac, ad, ae, F, af, ag int32
	var ah, G, ai, aj, aT, k, ak, H, aU, aV, al, am, aW, an, ao, ap int32
	var I, J, K, L, aX, N, d, c, aY, u, aZ, aq, v, O, w, a0 int32
	var ar, x, P, y, a1, Q, z, R, A, a2, as, at, f, g, l, a3 int32
	var B, S, a4, au, av, aw, ax, T, ay, U, i, j, C, az, a5, aA int32
	var aB, n, aC, V, aD, a6, a7, a8, aE, aF, aG, aH, aI, a9, ba, bb int32
	var bc, bd, be int32
	D = 0
	aJ = m.G0
	o = aJ - 32
	m.G0 = o
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aK != 2 {
		goto m
	}
	p = l0 + 48
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aM != 6 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(b, uint32(p)))
	if Z != 0 {
		e = Z
		goto h
	}
o:
	H = l0 - -64
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aU == 6 {
		goto p
	}
	al = 2
	m.StepsLeft = a - 1
	am = Fn678(m, H, al)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if am != 0 {
		N = am
		goto i
	}
	an = H
	ao = al
	ap = 4
q:
	I = an
	J = ao
	K = ap
	L = 9
j:
	m.StepsLeft = a - 1
	Fn661(m, L, J, 0, K, I)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	m.G0 = o + 32
	m.StepsLeft = a
	return
i:
	d = *(*int32)(unsafe.Add(b, uint32(N)+12))
	m.StepsLeft = a - 1
	c = Fn4882(m, N+16, d)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	u = 0
	if base.B2i32(c&3 == u)|base.B2i32(d == u) == u {
		goto r
	}
	f = c
	g = d
	l = base.B2i32(d != u)
c:
	if l == 0 {
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(98 == a3)|base.B2i32(uint32(g) < 4) == 0 {
		goto s
	}
	ay = f
	U = g
t:
	if U == 0 {
		goto l
	}
	i = ay
	j = U
b:
	C = i
	az = j
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if 98 == a5 {
		goto v
	}
	aA = 1
	aB = az - aA
	if aB != 0 {
		C = C + aA
		az = aB
		goto u
	}
l:
	n = 0
w:
	if n != 0 {
		goto x
	}
	V = d
y:
	if 2 < uint32(V) {
		goto g
	}
	switch V - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	*(*int32)(unsafe.Add(b, _consts[14])) = 52
	aE = *(*int32)(unsafe.Add(b, _consts[14]))
	aF = *(*int32)(unsafe.Add(b, _consts[30]))
	if aF == 0 {
		goto B
	}
	aH = aF
C:
	if uint32(aE) <= 76 {
		goto D
	}
	aI = 0
E:
	a9 = int32(*(*uint16)(unsafe.Add(b, uint32(aI<<1)+uint32(_consts[78]))))
	ba = *(*int32)(unsafe.Add(b, uint32(aH)+20))
	m.StepsLeft = a - 1
	bb = Fn6301(m, a9+10453308, ba)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(o))) = bb
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, o)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto k
m:
	W = 2
	m.StepsLeft = a - 1
	Fn660(m, W, W)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		I = D
		J = D
		K = D
		L = 1
		goto j
	}
a:
	m.StepsLeft = a
	return
h:
	aa = 16
	aO = *(*int32)(unsafe.Add(b, uint32(e)+12))
	q = e + aa
	if q&3 == 0 {
		h = q
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aP == 0 {
		goto F
	}
	r = e + 17
	if r&3 == 0 {
		h = r
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aQ == 0 {
		k = r
		goto f
	}
	s = e + 18
	if s&3 == 0 {
		h = s
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aR == 0 {
		k = s
		goto f
	}
	t = e + 19
	if t&3 == 0 {
		h = t
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aS == 0 {
		k = t
		goto f
	}
	E = e + 20
	if E&3 != 0 {
		k = E
		goto f
	}
	h = E
e:
	ab = h - 5
	ac = h - 4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 4
	ae = ab + ad
	F = ac + ad
	af = *(*int32)(unsafe.Add(b, uint32(F)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = F
		goto G
	}
	ah = ae
	G = F
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 1
	aj = ah + ai
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aT != 0 {
		ah = aj
		G = G + ai
		goto H
	}
	k = aj
f:
	ak = k - q
I:
	if aO == ak {
		goto o
	}
	I = p
	J = 1
	K = aa
	L = 9
	goto j
n:
	X = 1
	m.StepsLeft = a - 1
	Y = Fn678(m, p, X)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if Y != 0 {
		e = Y
		goto h
	}
	an = p
	ao = X
	ap = 16
	goto q
F:
	ak = 0
	goto I
p:
	aV = *(*int32)(unsafe.Add(b, uint32(H)))
	N = aV
	goto i
r:
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aZ == 98 {
		goto J
	}
	aq = 1
	v = d - aq
	O = 0
	w = c + aq
	if base.B2i32(w&3 == O)|base.B2i32(v == O) != 0 {
		f = w
		g = v
		l = base.B2i32(v != O)
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a0 == 98 {
		i = w
		j = v
		goto b
	}
	ar = 2
	x = d - ar
	P = 0
	y = c + ar
	if base.B2i32(y&3 == P)|base.B2i32(x == P) != 0 {
		f = y
		g = x
		l = base.B2i32(x != P)
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a1 == 98 {
		i = y
		j = x
		goto b
	}
	Q = 3
	z = d - Q
	R = 0
	A = c + Q
	if base.B2i32(A&Q == R)|base.B2i32(z == R) != 0 {
		f = A
		g = z
		l = base.B2i32(z != R)
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if a2 == 98 {
		i = A
		j = z
		goto b
	}
	as = 4
	at = d - as
	f = c + as
	g = at
	l = base.B2i32(at != 0)
	goto c
J:
	i = c
	j = d
	goto b
s:
	B = f
	S = g
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(B)))
	au = a4 ^ 1650614882
	av = -2139062144
	if (16843008-au|au)&av != av {
		i = B
		j = S
		goto b
	}
	aw = 4
	ax = B + aw
	T = S - aw
	if 3 < uint32(T) {
		B = ax
		S = T
		goto K
	}
	ay = ax
	U = T
	goto t
v:
	n = C
	goto w
x:
	aC = d + c - n
	if aC != 0 {
		goto L
	}
M:
	V = d - 1
	goto y
L:
	base.MemoryCopy(m, n, n+1, aC)
	goto M
N:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto k
g:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8575636, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto N
A:
	a6 = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if a6 == 25202 {
		goto d
	}
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if a7 == 25207 {
		goto d
	}
	goto g
z:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aD == 114 {
		goto d
	}
	if aD != 119 {
		goto g
	}
	goto d
B:
	aG = 28076628
	*(*int32)(unsafe.Add(b, _consts[30])) = aG
	aH = aG
	goto C
D:
	aI = aE
	goto E
}
func Fn2990(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, aj, d, o, E, ak, p, al, F, G, am, H, c, I, an, q int32
	var ao, r, ap, s, aq, t, ar, x, e, J, K, L, N, y, O, P int32
	var Q, z, R, S, as, j, T, U, A, B, at, au, V, av, aw, ax int32
	var W, X, Y, ay, k, Z, aa, ab, ac, f, g, h, i, az, aA, aB int32
	var aC, l, ad, ae, aD, u, C, aE, aF, n, af, D, aG, ag, ah, aH int32
	var aI, v, ai, aJ int32
	w = 0
	aj = m.G0
	d = aj - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 511
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o-5) <= 4294967291 {
		goto k
	}
	p = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if al != 6 {
		goto l
	}
	H = *(*int32)(unsafe.Add(b, uint32(p)))
	if H != 0 {
		c = H
		goto h
	}
	U = 0
m:
	A = 0
	if o == 1 {
		l = A
		goto c
	}
	B = l0 - -64
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if at == 4 {
		goto n
	}
	V = 2
	m.StepsLeft = a - 1
	av = Fn685(m, B, d+12, V)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto i
	}
	f = 9
	g = B
	h = A
	i = V
b:
	m.StepsLeft = a - 1
	Fn661(m, f, i, 0, h, g)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
o:
	m.G0 = d + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+12))
	n = 0
	af = U + 16
	m.StepsLeft = a - 1
	D = Fn3058(m, af, n, n)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if D == 0 {
		v = n
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(D)))
	if ag == 0 {
		v = n
		goto g
	}
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+32))
	if ah == 0 {
		v = n
		goto g
	}
	m.StepsLeft = a - 1
	aH = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, D, af, aF, C|8, u)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	v = aH
g:
	if v != 0 {
		goto p
	}
	ai = 2
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ai
	m.StepsLeft = a - 1
	Fn2954(m, u)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto o
c:
	ad = *(*int32)(unsafe.Add(b, _consts[79]))
	if ad != 0 {
		u = ad
		C = l
		goto f
	}
	m.StepsLeft = a - 1
	ae = Fn3065(m)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[79])) = ae
	u = ae
	C = l
	goto f
r:
	aA = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	aB = Fn84(m, aa, 8398808, aA)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = aB
	C = k
	goto f
k:
	E = 1
	m.StepsLeft = a - 1
	Fn660(m, E, 4)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		f = E
		g = w
		h = w
		i = w
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	I = 16
	an = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = c + I
	if q&3 == 0 {
		e = q
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ao == 0 {
		goto s
	}
	r = c + 17
	if r&3 == 0 {
		e = r
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ap == 0 {
		j = r
		goto e
	}
	s = c + 18
	if s&3 == 0 {
		e = s
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aq == 0 {
		j = s
		goto e
	}
	t = c + 19
	if t&3 == 0 {
		e = t
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ar == 0 {
		j = t
		goto e
	}
	x = c + 20
	if x&3 != 0 {
		j = x
		goto e
	}
	e = x
d:
	J = e - 5
	K = e - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	y = K + L
	O = *(*int32)(unsafe.Add(b, uint32(y)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = y
		goto t
	}
	Q = N
	z = y
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	as = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if as != 0 {
		Q = S
		z = z + R
		goto u
	}
	j = S
e:
	T = j - q
v:
	if an == T {
		U = c
		goto m
	}
	f = 9
	g = p
	h = I
	i = 1
	goto b
l:
	F = 1
	m.StepsLeft = a - 1
	G = Fn678(m, p, F)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if G != 0 {
		c = G
		goto h
	}
	f = 9
	g = p
	h = 16
	i = F
	goto b
s:
	T = 0
	goto v
i:
	if uint32(o) < 3 {
		l = A
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch ax - 2 {
	case 0:
		goto w
	case 1:
		k = 1
		goto j
	default:
	}
	W = 3
	X = l0 + 80
	m.StepsLeft = a - 1
	Y = Fn682(m, X, W)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if Y == 2 {
		goto x
	}
	k = base.B2i32(Y != 0)
j:
	Z = 4
	if o != Z {
		l = k
		goto c
	}
	aa = l0 + 96
	ab = 9
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if ac == ab {
		goto r
	}
	if ac == 1 {
		l = k
		goto c
	}
	f = ab
	g = aa
	h = 15
	i = Z
	goto b
n:
	au = *(*int32)(unsafe.Add(b, uint32(B)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = au
	goto i
w:
	k = 0
	goto j
x:
	f = 9
	g = X
	h = 2
	i = W
	goto b
p:
	ai = 3
	goto q
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, c, R, S, T, U, V, W, X, Y, Z, aa, j, y, z int32
	var ab, k, l, A, B, ac, n, ad, ae, af, ag, ah, ai, C, o, D int32
	var E, g, F, p, G, aj, q, ak, H, r, al, am, I, an, s, ao int32
	var ap, aq, t, h, J, K, L, N, i, ar, O, u, v, e, w, as int32
	var P, x, d int32
	_ = aq
	f = 0
	Q = m.G0
	c = Q - 8240
	m.G0 = c
	if l2 == f {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 9230104 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == 9230104 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if T != U {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if V != W {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aa != 0 {
		goto a
	}
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y == j {
		k = j
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if z == 0 {
		k = j
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	k = base.B2i32(ab != 0)
f:
	if k != 0 {
		goto a
	}
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if A == l {
		n = l
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if B == 0 {
		n = l
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	n = base.B2i32(ac != 0)
g:
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn887(m, l0, 4, c+48, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn887(m, l1, 4, c+16, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ah != 1 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ai != 1 {
		goto e
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	o = l1 + 66
	D = -1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch E - 114 {
	case 0:
		F = 1
		p = C
		goto h
	case 1, 2, 3, 4:
		r = D
		goto i
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
	switch E - 97 {
	case 0:
		goto m
	default:
		r = D
	case 2:
		goto n
	}
i:
	if r != 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if al&1 != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	am = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	I = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+48, c+16, l2, c+12)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s + ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = s + ap
	if l3 == 0 {
		d = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	d = I
b:
	m.G0 = c + 8240
	m.StepsLeft = b
	return d
j:
	if l3 == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	d = f
	goto b
a:
	aq = base.B2i32(l2 != -1)
	if l2 != -1 {
		goto o
	}
	t = 0
p:
	h = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 8192
	K = t - h
	if uint32(J) <= uint32(K) {
		goto r
	}
	L = K
s:
	if l2 != -1 {
		goto t
	}
	N = 8192
u:
	m.StepsLeft = b - 1
	i = Fn3029(m, l0, c+48, N)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if i <= 0 {
		goto v
	}
	u = i + h
	v = c + 48
	e = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto x
	}
	if base.B2i32(l2 == -1)|base.B2i32(u != t) != 0 {
		h = u
		goto q
	}
	x = 0
	if l3 == x {
		d = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	d = x
	goto b
c:
	m.StepsLeft = b
	return 0
h:
	if F != 0 {
		goto y
	}
	G = p | 268435456
z:
	m.StepsLeft = b - 1
	aj = Fn6384(m, o, 43)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto A
	}
	q = G
B:
	m.StepsLeft = b - 1
	ak = Fn6384(m, o, 110)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto C
	}
	H = q
D:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = H
	r = 0
	goto i
d:
	F = 0
	p = g
	goto h
n:
	g = 4096
	goto d
l:
	g = 20480
	goto d
m:
	g = 4097
	goto d
k:
	g = 36864
	goto d
y:
	G = 67108864
	goto z
A:
	q = p | 335544320
	goto B
C:
	H = q | 4
	goto D
o:
	t = l2
	goto p
r:
	L = J
	goto s
t:
	N = L
	goto u
v:
	if l3 != 0 {
		goto E
	}
F:
	if i != 0 {
		goto G
	}
	O = 0
H:
	d = O
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto F
G:
	O = -1
	goto H
x:
	m.StepsLeft = b - 1
	w = Fn3033(m, l1, v, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if !(w <= 0) {
		v = v + w
		e = e - w
		goto w
	}
	P = -1
	if l3 == 0 {
		d = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u - e
	d = P
	goto b
}
func Fn3078(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ax, e, O, P, ay, r, az, Q, R, aA, S, f, T, aB, s int32
	var aC, t, aD, u, aE, v, aF, F, h, U, V, W, X, G, Y, Z int32
	var aa, H, ab, ac, aG, k, ad, ae, aH, af, ag, ah, aI, w, x, y int32
	var z, aJ, A, ai, B, aK, l, g, aL, i, I, aj, aM, J, ak, al int32
	var n, aN, K, o, aO, am, L, aP, aQ, aR, aS, d, c, p, an, ao int32
	var N, aT, ap, C, aq, aU, aV, ar, as, at, au, av, aW, aX, aY, aZ int32
	var D, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, j, bi, bj, q, bk, aw, bl int32
	var bm, bn int64
	_, _, _, _ = aN, aR, aU, aX
	E = 0
	ax = m.G0
	e = ax - 1200
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(O-3) <= 4294967293 {
		goto i
	}
	r = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az != 6 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S != 0 {
		f = S
		goto h
	}
	ae = 0
k:
	if O == 1 {
		A = 0
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aH - 2 {
	case 0:
		goto l
	case 1:
		A = 1
		goto b
	default:
	}
	af = 2
	ag = l0 - -64
	m.StepsLeft = b - 1
	ah = Fn682(m, ag, af)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if ah != 2 {
		goto m
	}
	w = 9
	x = ag
	y = 2
	z = af
f:
	m.StepsLeft = b - 1
	Fn661(m, w, y, 0, z, x)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
c:
	m.G0 = e + 1200
	m.StepsLeft = b
	return
b:
	ai = 0
	m.StepsLeft = b - 1
	B = Fn3062(m, ae+16, 8519340, 8, ai, ai)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if B == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = e + 176
	m.StepsLeft = b - 1
	g = Fn3029(m, B, l, 1024)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if 0 < g {
		goto p
	}
	m.StepsLeft = b - 1
	aP = Fn3031(m, B)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn3023(m, B, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = e + 160
	c = e + 8
	p = e + 32
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = 63
	N = an & ao
	aT = 128
	*(*uint8)(unsafe.Add(a, uint32(p+N))) = uint8(aT)
	ap = N + 1
	C = N ^ ao
	if 7 < uint32(C) {
		goto q
	}
	if C != 0 {
		goto r
	}
s:
	aq = 64
	m.StepsLeft = b - 1
	aU = Fn3077(m, c, p, aq)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 0
	as = aq
	at = aV
t:
	au = as - 8
	if au != 0 {
		goto u
	}
v:
	av = at << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aW
	m.StepsLeft = b - 1
	aX = Fn3077(m, c, p, 64)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = 8
	a0 = int32(uint32(aZ) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = int32(uint32(a4) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(a5)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = int32(uint32(a9) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ba)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = int32(uint32(be) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bf)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bh)
	m.StepsLeft = b - 1
	Fn6378(m, c, 152)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto w
	}
	if A != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	q = Fn4854(m)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aw = 16
	m.StepsLeft = b - 1
	Fn4388(m, q+aw, e+160, aw)
	a = m.M
	b = m.StepsLeft
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(q+48))) = uint8(bl)
	goto c
m:
	A = base.B2i32(ah != 0)
	goto b
l:
	A = 0
	goto b
i:
	P = 1
	m.StepsLeft = b - 1
	Fn660(m, P, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		w = P
		x = E
		y = E
		z = E
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	T = 16
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = f + T
	if s&3 == 0 {
		h = s
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aC == 0 {
		goto y
	}
	t = f + 17
	if t&3 == 0 {
		h = t
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aD == 0 {
		k = t
		goto e
	}
	u = f + 18
	if u&3 == 0 {
		h = u
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aE == 0 {
		k = u
		goto e
	}
	v = f + 19
	if v&3 == 0 {
		h = v
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aF == 0 {
		k = v
		goto e
	}
	F = f + 20
	if F&3 != 0 {
		k = F
		goto e
	}
	h = F
d:
	U = h - 5
	V = h - 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 4
	X = U + W
	G = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = G
		goto z
	}
	aa = X
	H = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = aa + ab
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aG != 0 {
		aa = ac
		H = H + ab
		goto A
	}
	k = ac
e:
	ad = k - s
B:
	if aB == ad {
		ae = f
		goto k
	}
	w = 9
	x = r
	y = 1
	z = T
	goto f
j:
	Q = 1
	m.StepsLeft = b - 1
	R = Fn678(m, r, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if R != 0 {
		f = R
		goto h
	}
	w = 9
	x = r
	y = Q
	z = 16
	goto f
y:
	ad = 0
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	i = e + 8
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = (I + g) & 536870911
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aM + base.B2i32(uint32(aj) < uint32(I)) + int32(uint32(g)>>29)
	J = I & 63
	if J != 0 {
		goto C
	}
	K = l
	o = g
D:
	if uint32(o) < 64 {
		goto E
	}
	m.StepsLeft = b - 1
	aO = Fn3077(m, i, K, o&-64)
	a = m.M
	b = m.StepsLeft
	am = aO
	L = o & 63
F:
	if L == 0 {
		goto g
	}
	base.MemoryCopy(m, e+32, am, L)
g:
	goto o
C:
	ak = e + 32
	al = ak + J
	n = 64 - J
	if uint32(g) < uint32(n) {
		goto G
	}
	if n != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	aN = Fn3077(m, i, ak, 64)
	a = m.M
	b = m.StepsLeft
	K = l + n
	o = g - n
	goto D
G:
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, al, l, g)
	goto g
H:
	base.MemoryCopy(m, al, l, n)
	goto I
E:
	am = K
	L = o
	goto F
q:
	ar = ap
	as = C
	at = an
	goto t
r:
	base.MemoryFill(m, ap+p, int32(0), C)
	goto s
u:
	base.MemoryFill(m, ar+p, int32(0), au)
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
x:
	m.StepsLeft = b - 1
	j = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bm = *(*int64)(unsafe.Add(a, uint32(e)+160))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(e)+168))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bn
	goto c
}
func Fn3393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, g, n, o, K, e, p, q, L, r, s, N, h, O, P int32
	var i, Q, R, S, T, U, V, c, t, W, X, u, Y, Z, aa, v int32
	var ab, ac, w, d, x, y, z, ad, j, A, ae, f, af, B, C, D int32
	var ag, k, ah, E, ai, F, aj, ak, al, l, am, G, an, H, ao, ap int32
	var aq int32
	var ar int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if n == 12 {
		goto i
	}
	e = g
	p = n
j:
	switch p&255 - 8 {
	case 0:
		r = e
		goto d
	default:
	case 2:
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, e, l0+T, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	d = 11295328
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x&65280 == 0 {
		f = d
		goto e
	}
	if x&255 == 10 {
		goto n
	}
	j = d
o:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
	f = j
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+B))) = ar
	C = B
	D = af
p:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = D
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ah == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ai - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if am == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 56
h:
	W = *(*int32)(unsafe.Add(a, uint32(s)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	m.StepsLeft = b - 1
	u = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, I, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	w = 0
	if base.B2i32(ac == w)|base.B2i32(u == w) != 0 {
		goto b
	}
	d = u
	goto m
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if O == 6 {
		goto q
	}
	m.StepsLeft = b - 1
	i = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		c = i
		t = i
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = S
	D = 0
	goto p
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if L != 8 {
		goto l
	}
	r = q + 8
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	e = o
	p = K
	goto j
q:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	t = P
	goto h
a:
	m.StepsLeft = b
	return 0
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = y + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ad == 0 {
		f = z
		goto e
	}
	j = z
	goto o
}
func Fn3395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, K, L, d, o, p, N, O, f, P, q, Q, r, s, R int32
	var i, S, T, j, U, V, W, X, Y, Z, t, c, aa, ab, u, ac int32
	var ad, v, ae, af, ag, w, ah, ai, x, e, y, z, A, aj, k, B int32
	var ak, g, al, C, D, E, am, l, an, F, ao, G, ap, aq, ar, n int32
	var as, H, at, I, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 12 {
		goto i
	}
	d = h
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N == 0 {
		goto k
	}
	f = p
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P - 8 {
	case 0:
		r = d
		goto d
	default:
	case 2:
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, d, l0+X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	e = 11295328
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&65280 == 0 {
		g = e
		goto e
	}
	if y&255 == 10 {
		goto p
	}
	k = e
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	g = k
e:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = ax
	D = al
	E = C
r:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = D
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = L
	goto j
k:
	m.StepsLeft = b - 1
	Fn3171(m, o, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 11295328
		goto l
	}
a:
	m.StepsLeft = b
	return 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 10 {
		goto s
	}
	u = f
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(ai == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	e = v
	goto o
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn4567(m, i)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		t = j
		c = j
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	E = W
	goto r
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if Q != 8 {
		goto n
	}
	r = q + 8
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	t = T
	c = 0
	goto h
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ab + 8
	goto t
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = z + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aj == 0 {
		g = A
		goto e
	}
	k = A
	goto q
}
func Fn3396(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, w, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 11295328
m:
	m.StepsLeft = b - 1
	Fn3389(m, e, y, l1, l0)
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
	d = 11295328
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
	Fn4546(m, ao)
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
	Fn4827(m, c)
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
	i = Fn4567(m, h)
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
	Fn3171(m, s, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
		h = 11295328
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
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, h, P, Q, d, n, o, R, S, f, T, p, U, q, r, s int32
	var t, u, V, W, i, v, X, w, x, Y, Z, y, aa, ab, j, ac int32
	var ad, ae, z, c, af, ag, A, ah, ai, B, aj, ak, al, C, am, an int32
	var D, e, E, F, G, ao, k, H, ap, g, aq, I, J, K, ar, l int32
	var as, L, at, N, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P == 12 {
		goto h
	}
	d = h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + n
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if R == 0 {
		goto j
	}
	f = o
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch T - 8 {
	case 0:
		q = d
		goto d
	default:
	case 2:
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3171(m, w, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 11295328
o:
	m.StepsLeft = b - 1
	Fn3389(m, d, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	e = 11295328
p:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E&65280 == 0 {
		g = e
		goto e
	}
	if E&255 == 10 {
		goto q
	}
	k = e
r:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
	g = k
e:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+I))) = ax
	J = I
	K = aq
s:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = K
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if as == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
h:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Q
	goto i
j:
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		f = 11295328
		goto k
	}
a:
	m.StepsLeft = b
	return 0
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if af == 10 {
		goto t
	}
	A = f
u:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	m.StepsLeft = b - 1
	B = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, A, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	D = 0
	if base.B2i32(an == D)|base.B2i32(B == D) != 0 {
		goto b
	}
	e = B
	goto p
v:
	m.StepsLeft = b - 1
	j = Fn4567(m, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j != 0 {
		z = j
		c = j
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad&6 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = ae
	K = 0
	goto s
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3171(m, s, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	i = 11295328
	v = W
x:
	if v&255 != 6 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	z = X
	c = 0
	goto g
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if U != 8 {
		goto m
	}
	q = p + 8
	goto d
w:
	i = t
	v = u
	goto x
n:
	y = x
	goto o
t:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	A = ag + 8
	goto u
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ao == 0 {
		g = G
		goto e
	}
	k = G
	goto r
}
func Fn3412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, e, H, n, I, o, p, J, g, K, L, h, N, O, i int32
	var P, q, Q, r, R, S, T, U, V, W, X, s, c, Y, Z, t int32
	var aa, ab, ac, u, ad, ae, v, d, w, x, y, af, j, z, ag, f int32
	var ah, A, ai, aj, k, ak, B, al, C, am, an, ao, l, ap, D, aq int32
	var E, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H - 8 {
	case 0:
		o = e
		goto d
	default:
	case 2:
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, e, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto e
	}
	d = 11295328
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&65280 == 0 {
		f = d
		goto f
	}
	if w&255 == 10 {
		goto m
	}
	j = d
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(A))) = au
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ak == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ap == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aq - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
h:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	m.StepsLeft = b - 1
	t = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, s, l0+F, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ac - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	v = 0
	if base.B2i32(ae == v)|base.B2i32(t == v) != 0 {
		goto e
	}
	d = t
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if K == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	h = Fn4567(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h != 0 {
		s = h
		c = h
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if P == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if I != 8 {
		goto k
	}
	o = n + 8
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	s = L
	c = 0
	goto h
a:
	m.StepsLeft = b
	return 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if af == 0 {
		f = y
		goto f
	}
	j = y
	goto n
}
func Fn3415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, e, L, l, N, n, o, p, q, r, O, P, g, s, Q int32
	var t, u, R, S, v, T, U, h, V, W, i, X, w, Y, x, Z int32
	var aa, ab, ac, y, c, ad, ae, z, af, ag, ah, A, ai, aj, B, d int32
	var C, D, E, ak, j, F, al, f, am, G, an, ao, k, ap, H, aq int32
	var I, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch L - 8 {
	case 0:
		n = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3171(m, t, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 11295328
l:
	m.StepsLeft = b - 1
	Fn3389(m, e, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto e
	}
	d = 11295328
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto f
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + am
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(G))) = au
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	z = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+J, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(aj == B)|base.B2i32(z == B) != 0 {
		goto e
	}
	d = z
	goto m
p:
	m.StepsLeft = b - 1
	h = Fn4567(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		y = h
		c = h
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3171(m, p, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	g = 11295328
	s = P
r:
	if s&255 != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Q
	c = 0
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if N != 8 {
		goto j
	}
	n = l + 8
	goto d
q:
	g = q
	s = r
	goto r
a:
	m.StepsLeft = b
	return 0
k:
	v = u
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ak == 0 {
		f = E
		goto f
	}
	j = E
	goto o
}
func Fn3417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, o, C, D, E, p, F, q, r, s, t, G, H, I, J int32
	var d, u, h, v, K, L, N, O, P, i, Q, R, S, T, U, w int32
	var V, j, W, e, k, X, x, Y, f, Z, l, aa, ab, n, y, ac int32
	var g, ad, z, ae, af, ag, ah, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
c:
	s = c + 12
	m.StepsLeft = b - 1
	t = Fn3169(m, s, o, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t != 0 {
		d = t
		u = s
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = J
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return A
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	K = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if K&33554431 != 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if O == 0 {
		e = d
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 10 {
		goto n
	}
	j = d
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	e = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if x&65280 == 0 {
		f = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	f = e
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ab
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if y&65280 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ah + 56
	goto l
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = F + o
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 0 {
		goto c
	}
	d = r
	u = q + 8
	goto f
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = 1
	if uint32(p) < uint32(E&15-p) {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 0
	goto k
m:
	m.StepsLeft = b - 1
	L = Fn3390(m, v, d, h, c+8, 1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if Q != 0 {
		goto q
	}
	w = i + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if V == 0 {
		e = w
		goto g
	}
	j = w
	goto o
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	T = Fn3174(m, d, h, 1, int32(uint32(S)>>31), c+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
	goto d
p:
	m.StepsLeft = b - 1
	Fn4546(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, r, i, s, D, E, c, t, u, F, v, j, w, G int32
	var H, k, I, J, h, K, x, l, y, L, N, O, P, Q, R, d int32
	var n, S, T, U, V, W, X, e, Y, o, Z, aa, p, z, ab, ac int32
	var ad, ae, q, af, A, ag, B, ah, ai, aj int32
	_ = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if i&6 != 0 {
		goto j
	}
	if i != 8 {
		goto k
	}
	s = l0 + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if D != 0 {
		c = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn3171(m, g, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 11295328
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch t - 8 {
	case 0:
		v = f
		goto g
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if t != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3389(m, f, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ad&6 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if af == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aj + 56
j:
	c = l0 + g
	goto c
k:
	if i != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3441(m, j, w, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + aa
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if n == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if S&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3440(m, n, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = G + H
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, w, 2, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x == 15 {
		goto n
	}
	if x != 10 {
		d = h
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = l + 8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		d = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3421(m, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = y
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if F != 8 {
		goto d
	}
	v = u + 8
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[83])))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn3521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, G, d, H, I, J, K, L, N, O, P, e, f, Q, R int32
	var j, S, u, k, l, n, v, w, x, o, y, p, T, U, V, h int32
	var i, q, W, z, X, A, Y, Z, aa, ab, B, C, ac, ad, D, E int32
	var ae, F, af, ag, ah, r int32
	var ai, aj, ak, al, s, t float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch H - 4 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
b:
	m.StepsLeft = b - 1
	aa = Fn3520(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = aa
g:
	m.StepsLeft = b
	return r
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
h:
	m.StepsLeft = b - 1
	af = Fn3194(m, l0, F)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return af
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D != 34 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if ae != 1 {
		r = E
		goto g
	}
	F = E
	goto h
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B != 34 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(s, t) != 0 {
		goto c
	}
	goto d
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto q
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if Q <= 57 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j != S {
		goto t
	}
	u = 16
	k = 0
	if j == k {
		p = k
		goto i
	}
	l = e + u
	n = f + u
	v = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w == x {
		goto v
	}
	p = w - x
i:
	h = base.B2i32(p == 0)
	i = g
f:
	q = l0 + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if W == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	if h != 0 {
		goto c
	}
	goto d
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch N - 4 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		goto b
	}
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I - 4 {
	case 0:
		goto y
	case 1:
	default:
		goto b
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	s = ai
	t = base.F64_convert_i32_s(L)
	goto e
y:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != K {
		goto d
	}
	goto c
w:
	al = *(*float64)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	s = base.F64_convert_i32_s(O)
	t = al
	goto e
x:
	aj = *(*float64)(unsafe.Add(a, uint32(c)))
	ak = *(*float64)(unsafe.Add(a, uint32(d)))
	s = aj
	t = ak
	goto e
q:
	h = 1
	i = g
	goto f
z:
	m.StepsLeft = b - 1
	T = Fn4630(m, e, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = T
	i = V
	goto f
r:
	R = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if R < 58 {
		goto z
	}
	goto s
t:
	h = 0
	i = g
	goto f
v:
	o = 1
	y = v - o
	if y != 0 {
		l = l + o
		n = n + o
		v = y
		goto u
	}
	p = k
	goto i
a:
	m.StepsLeft = b
	return 0
p:
	if B != 18 {
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 2
		m.StepsLeft = b
		return l1 + 28
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if ac == 1 {
		F = C
		goto h
	}
	r = C
	goto g
o:
	if D != 18 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
}
func Fn3549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, B, e, C, i, D, E, F, G, H, I, J, j, K, t, L int32
	var u, N, O, P, k, l, Q, f, R, S, v, T, U, V, W, n int32
	var o, p, g, w, X, Y, Z, d, aa, x, y, q, r, h, ab, c int32
	var z, ac, ad, ae, A, af, ag int32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+I<<2))) = G
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if K == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	if P == 0 {
		goto c
	}
	k = s
	l = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(k) <= uint32(Q) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = e
	o = W + 1
	p = 512
	g = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	y = l0 + Z
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 22
	q = x
	r = e
	h = d + 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(q) <= uint32(ab) {
		goto l
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ag)
	m.StepsLeft = b
	return l1 + 28
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e+E<<2))) = F
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if R&64 != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	k = k + 1
	l = l + 4
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = n + 4
	o = o - 1
	p = p & Y & 512
	g = X + g
	goto i
l:
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto m
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	q = q + 1
	r = r + 4
	h = ac + h
	goto k
m:
	base.MemoryCopy(m, h, c+16, z)
	goto n
}
func Fn3582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, C, D, E, q, F, G, c, H, h, I, J, K, L int32
	var k, N, d, g, O, r, s, l, P, Q, t, R, S, n, i, T int32
	var u, U, V, v, w, x, o, W, p, X, Y, e, y, z, Z, j int32
	var aa int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	m.StepsLeft = b - 1
	D = Fn707(m, f, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+64))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if I != 60 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 56
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s != 2 {
		n = s
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto h
	}
	t = l
i:
	if t != 0 {
		n = 2
		goto d
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = S
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = i + T + 3
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if n != 1 {
		goto j
	}
	x = u
k:
	o = x << 4
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(W-p) < uint32(o) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = p + o
	e = p
	y = 2097928
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	j = e
	goto b
n:
	k = h<<4 + 48
	N = *(*int32)(unsafe.Add(a, _consts[85]))
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(N-d) < uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10191168
	j = d
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto e
c:
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	if K == 0 {
		goto n
	}
	goto e
o:
	m.StepsLeft = b - 1
	g = Fn3126(m, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10191168
	j = g
	goto b
h:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	t = Q
	goto i
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(v) < uint32(i) {
		goto p
	}
	w = i
q:
	x = V + u - w
	goto k
p:
	w = v
	goto q
l:
	m.StepsLeft = b - 1
	X = Fn3126(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	y = 2360072
	goto m
}
func Fn3583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, q, C, D, e, E, F, r, G, H, c, I, h, J, K, L int32
	var N, k, O, d, g, P, s, t, l, Q, R, u, S, T, n, i int32
	var U, v, V, W, w, x, y, o, X, p, Y, Z, f, z, A, aa int32
	var j, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	q = Fn3118(m, 0, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + D
	if q == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	E = Fn707(m, e, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if J != 60 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 56
a:
	m.StepsLeft = b
	return 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 2 {
		n = t
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto i
	}
	u = l
j:
	if u != 0 {
		n = 2
		goto e
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = T
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = i + U + 3
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 1 {
		goto k
	}
	y = v
l:
	o = y << 4
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(X-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = p + o
	f = p
	z = 2097928
n:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
	j = f
	goto b
o:
	k = h<<4 + 48
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(O-d) < uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10191168
	j = d
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto c
d:
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	if L == 0 {
		goto o
	}
	goto c
p:
	m.StepsLeft = b - 1
	g = Fn3126(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10191168
	j = g
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	u = R
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) < uint32(i) {
		goto q
	}
	x = i
r:
	y = W + v - x
	goto l
q:
	x = w
	goto r
m:
	m.StepsLeft = b - 1
	Y = Fn3126(m, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	z = 2360072
	goto n
}
func Fn3663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, d, ag, I, ah, t, ai, e, h, aj, ak, f, u, v, al, n int32
	var J, l, am, w, x, K, L, i, o, an, ao, N, j, ap, aq, ar int32
	var as, at, au, c, O, av, aw, y, z, ax, P, A, Q, p, q, ay int32
	var R, az, aA, S, B, T, C, D, aB, k, aC, aD, aE, U, aF, V int32
	var aG, W, X, r, aH, aI, E, aJ, F, aK, g, Y, Z, aa, aL, G int32
	var ab, aM, s, aN, ac, aO, aP, H, aQ, ad, aR, ae, aS, aT, aU int32
	var aV int64
	_ = av
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ai == 7 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3661(m, t, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aQ == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aR - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4546(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
h:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aU + 28
d:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Y&65280 == 0 {
		s = g
		goto i
	}
	if Y&255 == 10 {
		goto p
	}
	G = g
q:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	s = G
i:
	aV = *(*int64)(unsafe.Add(a, uint32(s)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + aN
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(ac))) = aV
	goto o
e:
	g = 11295328
	goto d
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aC&4 != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = V + (aG|k)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto t
	}
	r = X + V
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if k == aH {
		goto u
	}
v:
	W = r + 12
	goto s
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto w
	}
	y = O
x:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z+(ax|y)<<2)))
	if P == -1 {
		goto j
	}
	A = P + z
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Q == c {
		C = A
		goto k
	}
	p = A
	q = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(ay != y) != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != az {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn6380(m, q+16, c+16, R)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		C = p
		goto k
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if S == -1 {
		goto j
	}
	B = S + z
	T = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if T != c {
		p = B
		q = T
		goto y
	}
	C = B
k:
	D = C
z:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3157(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto e
n:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	h = I
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch aj - 4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	m.StepsLeft = b - 1
	aq = Fn3166(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	switch aq - 4 {
	case 0:
		goto E
	default:
		goto e
	case 2:
		goto F
	}
D:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	h = ap + 8
	goto A
C:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto G
	}
H:
	n = f + 16
	J = d + 12
	l = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(am == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto a
	}
	K = v - w
	L = 10
	if base.B2i32(L < K)|base.B2i32(K == L)&base.B2i32(51 <= x) != 0 {
		j = l
		goto a
	}
	i = x - 48
	o = w + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	if v == o {
		goto J
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	N = (ao - 48) & 255
	if 9 < uint32(N) {
		j = l
		goto a
	}
	i = i*10 + N
	o = o + 1
	goto I
B:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	goto f
G:
	if u != 45 {
		c = f
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((al-58)&255) < 246 {
		c = f
		goto c
	}
	goto H
K:
	if j != 0 {
		goto f
	}
	c = f
	goto c
a:
	goto K
J:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if an == 45 {
		goto L
	}
	if i < 0 {
		j = l
		goto a
	}
M:
	j = 1
	goto a
L:
	if i-1 < 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0 - i
	goto M
E:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	goto f
F:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	c = as
	goto c
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	av = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aw
	goto x
j:
	D = 0
	goto z
g:
	m.StepsLeft = b - 1
	Fn3155(m, F)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto e
r:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aD) <= uint32(k) {
		F = k
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = aE + k<<4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aF == 0 {
		F = k
		goto g
	}
	g = U
	goto d
N:
	if E != 0 {
		g = E
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aJ
	goto g
m:
	goto N
t:
	E = 0
	goto m
u:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aI == 0 {
		E = r
		goto m
	}
	goto v
p:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = Z + 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aL == 0 {
		s = aa
		goto i
	}
	G = aa
	goto q
}
func Fn3666(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3661(m, K, H, l1, l0)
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
	at = Fn3166(m, e, h, d, l0)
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
	g = 11295328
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
	aC = Fn6380(m, r+16, c+16, U)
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
	Fn3157(m, c)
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
	ax = Fn4386(m, c)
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
	Fn3155(m, F)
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
func Fn3698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, A, B, c, g, h, C, q, D, r, i, E, F int32
	var s, G, e, k, H, I, l, J, K, L, f, N, O, j, P, Q int32
	var R, S, T, n, t, o, U, V, W, X, u, Y, Z, aa, p, ab int32
	var v, ac, w, ad, ae, af int32
	var ag int64
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + A
	g = l0 + z
	h = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch C - 8 {
	case 0:
		r = h
		goto d
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3389(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ab == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ac - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return af + 28
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	s = Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = s
	k = s
j:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	m.StepsLeft = b - 1
	l = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 1, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 15 {
		n = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if D != 8 {
		goto h
	}
	r = q + 8
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	t = y & 3
	if t == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if U&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, n, o, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = F
	goto j
b:
	m.StepsLeft = b
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(i)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	f = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if c == f {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	if S == 0 {
		n = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O != 10 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P != 1 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = ag
	m.StepsLeft = b - 1
	Fn4869(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, z, d, Q, R, S, f, T, o, g, U, e, A, B, V int32
	var p, W, X, Y, Z, aa, q, ab, r, ac, C, ad, ae, af, ag, h int32
	var D, ah, ai, E, F, aj, s, j, t, G, ak, H, u, I, k, l int32
	var al, J, am, an, K, v, L, w, x, N, ao, ap, y, aq, ar, as int32
	var i, at, au, n, av, aw, ax, ay, az, O, aA int32
	var aB int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + P
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = R + S
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == T {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	m.StepsLeft = b - 1
	y = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, 2, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if y == 0 {
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if az != 15 {
		O = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= o {
		goto k
	}
	if 0 < o {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(D) {
		goto l
	}
	s = h
m:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(G|ak)<<2)))
	if H == -1 {
		goto e
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == j {
		w = u
		goto f
	}
	k = u
	l = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(al != G) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != am {
		goto g
	}
	m.StepsLeft = b - 1
	an = Fn6380(m, l+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto e
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != j {
		k = v
		l = L
		goto n
	}
	w = v
f:
	x = w
o:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto a
k:
	g = o + d
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&7296 == 0 {
		goto a
	}
	if A&128 == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 8 {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
p:
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	if B == 0 {
		goto u
	}
	p = B
v:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p == W {
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if X&8 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aa = Fn4293(m, Z, p)
	a = m.M
	b = m.StepsLeft
	q = aa
h:
	if q != 0 {
		goto a
	}
	goto q
u:
	m.StepsLeft = b - 1
	V = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	p = V
	goto v
w:
	q = 1
	goto h
x:
	q = 0
	goto h
r:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if C&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	goto a
s:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto t
	}
b:
	m.StepsLeft = b
	return 0
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D - 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = ai
z:
	m.StepsLeft = b - 1
	F = Fn4433(m, E)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	s = F
	goto m
y:
	E = h
	goto z
e:
	x = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, 2, f, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if c == i {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	if ay == 0 {
		O = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b - 1
	Fn4869(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, o, E, p, q, F, h, G, H, i, I, J, K, r int32
	var d, L, N, O, c, P, Q, R, s, S, T, t, u, v, U, j int32
	var w, V, f, W, x, X, Y, e, y, Z, aa, k, l, ab, z, ac int32
	var ad, n, ae, A, af, B, ag, ah, ai int32
	var aj, ak int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch D - 8 {
	case 0:
		p = g
		goto d
	default:
	case 2:
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 1
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ae == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 28
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	c = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, r, 3, 0, l0+L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+T != c {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if z&65280 == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if i != 0 {
		r = i
		d = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if E != 8 {
		goto i
	}
	p = o + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	r = H
	d = 0
	goto f
b:
	m.StepsLeft = b
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto g
	}
	if t&255 == 10 {
		goto m
	}
	j = c
n:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	f = j
g:
	aj = *(*int64)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(x))) = aj
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if U == 0 {
		f = v
		goto g
	}
	j = v
	goto n
k:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, n, F, o, p, q, r, s, G, H, h, t, I, J int32
	var K, L, N, i, O, P, u, d, Q, R, S, c, T, U, V, v int32
	var W, X, w, x, y, Y, j, z, Z, f, aa, A, ab, ac, e, B int32
	var ad, ae, k, l, af, C, ag, ah int32
	var ai, aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch E - 8 {
	case 0:
		o = g
		goto d
	default:
	case 2:
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if K == 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != c {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if C&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto a
m:
	m.StepsLeft = b - 1
	i = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if i != 0 {
		u = i
		d = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3171(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	h = 11295328
	t = H
o:
	if t&255 != 6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	u = I
	d = 0
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto h
	}
	o = n + 8
	goto d
n:
	h = r
	t = s
	goto o
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		f = c
		goto f
	}
	if w&255 == 10 {
		goto p
	}
	j = c
q:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	f = j
f:
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(A))) = ai
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Y == 0 {
		f = y
		goto f
	}
	j = y
	goto q
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3808(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var w, c, x, j, H, I, g, J, K, L, k, h, e, l, n, o int32
	var N, p, q, r, y, z, A, s, B, t, O, P, Q, R, u, S int32
	var T, C, b, D, U, v, V, f, i, E, W, F, X, G, Y, Z int32
	var aa, ab int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = x | 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = H + I
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == J {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = 0
	l = x
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e != h {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&16384 == 0 {
		v = w
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch S - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	b = h
a:
	D = b + 1
	if D != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = U
k:
	V = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = V & 2147483647
b:
	m.StepsLeft = d
	return l1 + 28
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(D) <= 12 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(F) <= uint32(b) {
		goto p
	}
	G = b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+G*20)+11)))
	if Z&6 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa | -2147483648
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = K
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != k {
		goto r
	}
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		b = e
		goto a
	}
f:
	e = e + 1
	l = l + 20
	goto i
r:
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != N {
		goto f
	}
	p = 0
	if o == p {
		t = p
		goto g
	}
	q = k + 16
	r = n + 16
	y = o
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z == A {
		goto w
	}
	t = z - A
g:
	if t != 0 {
		goto f
	}
	goto s
w:
	s = 1
	B = y - s
	if B != 0 {
		q = q + s
		r = r + s
		y = B
		goto v
	}
	t = p
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	b = e
	goto a
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if R&8 != 0 {
		b = e
		goto a
	}
	goto c
u:
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if Q&64 == 0 {
		goto c
	}
	b = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	b = C
	goto a
l:
	if u&524288 != 0 {
		b = h
		goto a
	}
	goto d
m:
	if u&4194304 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if T == 0 {
		goto d
	}
	b = h
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if int32(uint32(W)>>(uint(b<<1)%32))&768 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = E & 2147483647
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E | -2147483648
	goto b
e:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab & 2147483647
	goto b
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if X&64 == 0 {
		goto e
	}
	G = F
	goto q
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, _consts[19])) = F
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
	Fn3175(m, e, g, 2, 1)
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
	au = Fn3194(m, l0, L)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	x = Fn3121(m, R, S, 384)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(U+V&-2))) = x
		W = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn4530(m, c)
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
	Fn4530(m, h)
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
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	aa = *(*int32)(unsafe.Add(a, _consts[19]))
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
	*(*int32)(unsafe.Add(a, _consts[88])) = r
	G = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	f = G
	goto c
q:
	m.StepsLeft = b - 1
	Fn4546(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
p:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, e, H, h, I, q, J, K, i, L, r, N, s, O, P, f int32
	var t, Q, R, S, c, T, U, V, W, X, Y, j, Z, u, aa, v int32
	var ab, ac, ad, k, ae, af, w, ag, ah, l, ai, x, aj, y, ak, al int32
	var am, an, z, n, g, ao, A, ap, aq, B, C, D, o, ar, p, as int32
	var at, d, E, au, av, F int32
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+60))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, e+12, Q, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 2 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto g
	}
	w = k
h:
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&16 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	z = t
	n = 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = g + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 1 {
		goto k
	}
	D = A
l:
	o = D << 4
	ar = *(*int32)(unsafe.Add(a, _consts[85]))
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(ar-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = p + o
	d = p
	E = n
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	F = l1 + 28
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return F
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av
	goto o
e:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8472083, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	if U == 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn3158(m, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
g:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+k)))
	w = af
	goto h
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = an
	n = 776
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) < uint32(g) {
		goto r
	}
	C = g
s:
	D = aq + A - C
	goto l
r:
	C = B
	goto s
m:
	m.StepsLeft = b - 1
	as = Fn3126(m, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	E = n | 262144
	goto n
}
func Fn3851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, U, V, x, W, X, Y, y, c, z, A, l, B int32
	var C, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, D, al int32
	var n, am, an, E, ao, e, ap, aq, F, G, g, ar, H, I, o, p int32
	var J, K, as, at, L, h, N, i, O, au, q, j, k, av, P, aw int32
	var ax, Q, R, S, r, ay, s, az, aA, aB, aC, f, T, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	m.StepsLeft = b - 1
	x = Fn3121(m, U, V, 512)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = X
	c = x
	z = Y
i:
	A = *(*int32)(unsafe.Add(a, uint32(z+y+4)))
	if A != 0 {
		e = A
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if C != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ab = Fn4330(m, c, B, l+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
k:
	if d == 0 {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ag&12 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if ai&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aj + ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = c
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 2 {
		e = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto m
	}
	E = n
n:
	if E != 0 {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = d
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ap&16 != 0 {
		q = c
		j = 0
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aq != 8 {
		goto g
	}
	F = 776
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c == g {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar&1 != 0 {
		goto p
	}
	L = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(h == c)
	if h == c {
		i = N
		goto d
	}
	if h != 0 {
		L = h
		goto q
	}
	i = N
d:
	O = i
r:
	if O == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = au
	j = F
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+44))
	P = k + av + 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 1 {
		goto s
	}
	S = P
t:
	r = S << 4
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(r) <= uint32(ay-s) {
		goto u
	}
	m.StepsLeft = b - 1
	az = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = az
	T = j | 262144
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
u:
	*(*int32)(unsafe.Add(a, _consts[86])) = s + r
	f = s
	T = j
	goto v
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
h:
	y = u
	c = v
	z = t
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Z = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3158(m, c, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(am+n)))
	E = an
	goto n
g:
	m.StepsLeft = b - 1
	Fn3159(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
o:
	q = G
	j = F
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if H == 0 {
		goto w
	}
	I = H + 1
	o = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = I - 1
	J = 0
	K = base.B2i32(p != J)
	if p == J {
		i = K
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+288))
	at = *(*int32)(unsafe.Add(a, uint32(as+o)))
	if at != c {
		I = p
		o = o + 4
		goto x
	}
	i = K
	goto d
w:
	O = 0
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Q) < uint32(k) {
		goto y
	}
	R = k
z:
	S = ax + P - R
	goto t
y:
	R = Q
	goto z
}
func Fn3854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, u, v, T, U, k, V, W, X, d, Y, l, w, x, Z int32
	var n, y, z, aa, ab, ac, ad, c, ae, af, ag, ah, o, ai, aj, A int32
	var ak, al, am, B, C, f, an, D, E, p, q, F, G, ao, ap, H int32
	var g, I, h, J, aq, r, i, j, ar, K, as, at, L, N, O, s int32
	var au, t, av, aw, e, P, ax, ay, az, aA, Q, aB, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(R+S)))
	if u == 0 {
		goto j
	}
	d = u
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Y
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch w - 6 {
	case 0:
		n = l
		goto e
	case 1, 2, 3:
		goto c
	case 4:
		goto l
	default:
	}
	if w == 0 {
		goto m
	}
c:
	Q = 0
	m.StepsLeft = b - 1
	Fn4371(m, Q, 8472083, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	k = Fn3121(m, T, U, 512)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = k
	d = k
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[19]))
	if aA != 0 {
		goto b
	}
	goto c
f:
	if c == 0 {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto o
	}
	A = o
p:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&16 != 0 {
		r = d
		i = 0
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto i
	}
	B = 776
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if d == f {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 != 0 {
		goto r
	}
	H = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(g == d)
	if g == d {
		h = I
		goto d
	}
	if g != 0 {
		H = g
		goto s
	}
	h = I
d:
	J = h
t:
	if J == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = aq
	i = B
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = j + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 1 {
		goto u
	}
	O = K
v:
	s = O << 4
	au = *(*int32)(unsafe.Add(a, _consts[85]))
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(au-t) < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = t + s
	e = t
	P = i
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
y:
	m.StepsLeft = b - 1
	ac = Fn4330(m, d, y, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if z == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if Z != 6 {
		goto c
	}
	n = x + 8
	goto e
n:
	ae = *(*int32)(unsafe.Add(a, _consts[19]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3158(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
	goto p
i:
	m.StepsLeft = b - 1
	Fn3159(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
q:
	r = C
	i = B
	goto h
r:
	D = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if D == 0 {
		goto z
	}
	E = D + 1
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = E - 1
	F = 0
	G = base.B2i32(q != F)
	if q == F {
		h = G
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+288))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+p)))
	if ap != d {
		E = q
		p = p + 4
		goto A
	}
	h = G
	goto d
z:
	J = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(j) {
		goto B
	}
	N = j
C:
	O = at + K - N
	goto v
B:
	N = L
	goto C
w:
	m.StepsLeft = b - 1
	av = Fn3126(m, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	P = i | 262144
	goto x
}
func Fn3859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, u, U, V, n, v, w, W, X, Y, Z, d int32
	var aa, ab, ac, ad, ae, af, ag, ah, x, ai, o, aj, ak, y, al, e int32
	var am, an, z, A, i, ao, B, C, p, q, D, E, ap, aq, F, j int32
	var G, k, H, ar, as, r, at, I, J, au, av, h, g, l, aw, K int32
	var ax, ay, L, N, O, s, az, t, aA, aB, f, P, aC, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn3118(m, 0, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = S + T
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == U {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if w != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn4330(m, c, v, n+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
i:
	if d == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ad&12 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if af&2 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ag + ah
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai != 2 {
		e = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto k
	}
	y = o
l:
	if y != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = d
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&16 == 0 {
		goto m
	}
	r = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(at&15-I) {
		h = c
		g = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if au != 8 {
		h = J
		g = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+16))
	h = av
	g = r
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = l + aw + 3
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax != 1 {
		goto n
	}
	O = K
o:
	s = O << 4
	az = *(*int32)(unsafe.Add(a, _consts[85]))
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(az-t) < uint32(s) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = s + t
	f = t
	P = g
q:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aD
a:
	m.StepsLeft = b
	return 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e = V
	goto d
h:
	m.StepsLeft = b - 1
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, _consts[19]))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3158(m, c, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	y = ak
	goto l
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if an != 8 {
		goto r
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if c == i {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ao&1 != 0 {
		goto t
	}
	F = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto u
	}
	k = G
e:
	H = k
v:
	if H != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = ar
		g = z
		goto c
	}
r:
	m.StepsLeft = b - 1
	Fn3159(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
s:
	h = A
	g = z
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if B == 0 {
		goto w
	}
	C = B + 1
	p = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		k = E
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	if aq != c {
		C = q
		p = p + 4
		goto x
	}
	k = E
	goto e
w:
	H = 0
	goto v
n:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(L) < uint32(l) {
		goto y
	}
	N = l
z:
	O = ay + K - N
	goto o
y:
	N = L
	goto z
p:
	m.StepsLeft = b - 1
	aA = Fn3126(m, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	P = g | 262144
	goto q
}
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, S, T, l, u, v, U, n, w, x, V, W, X, Y, c int32
	var Z, aa, ab, ac, o, ad, ae, y, af, ag, ah, z, A, h, ai, B int32
	var C, p, q, D, E, aj, ak, F, i, G, j, H, al, am, r, an int32
	var I, J, ao, ap, g, f, k, aq, K, ar, as, L, N, O, s, at int32
	var t, au, av, e, P, aw, ax, ay, Q, az, aA int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3118(m, 0, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch u - 6 {
	case 0:
		n = l
		goto f
	case 1, 2, 3:
		goto d
	case 4:
		goto i
	default:
	}
	if u == 0 {
		goto j
	}
d:
	Q = 0
	m.StepsLeft = b - 1
	Fn4371(m, Q, 8472083, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	if ay != 0 {
		goto b
	}
	goto d
g:
	if c == 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	y = o
m:
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&16 == 0 {
		goto n
	}
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(an&15-I) {
		g = d
		f = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ao != 8 {
		g = J
		f = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ap
	f = r
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = k + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 1 {
		goto o
	}
	O = K
p:
	s = O << 4
	at = *(*int32)(unsafe.Add(a, _consts[85]))
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(at-t) < uint32(s) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = t + s
	e = t
	P = f
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
s:
	m.StepsLeft = b - 1
	X = Fn4330(m, d, w, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if x == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto d
	}
	n = v + 8
	goto f
k:
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3158(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	y = ae
	goto m
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 8 {
		goto t
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if d == h {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto v
	}
	F = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == d)
	if i == d {
		j = G
		goto e
	}
	if i != 0 {
		F = i
		goto w
	}
	j = G
e:
	H = j
x:
	if H != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = al
		f = z
		goto c
	}
t:
	m.StepsLeft = b - 1
	Fn3159(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	g = A
	f = z
	goto c
v:
	B = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if B == 0 {
		goto y
	}
	C = B + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	if ak != d {
		C = q
		p = p + 4
		goto z
	}
	j = E
	goto e
y:
	H = 0
	goto x
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto A
	}
	N = k
B:
	O = as + K - N
	goto p
A:
	N = L
	goto B
q:
	m.StepsLeft = b - 1
	au = Fn3126(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	P = f | 262144
	goto r
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn6380(m, i+16, e+16, v)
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
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if ar != 1 {
		G = E
		goto h
	}
	H = E
E:
	m.StepsLeft = b - 1
	at = Fn3194(m, l0, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	m.StepsLeft = b
	return at
i:
	k = 11295496
	goto l
j:
	m.StepsLeft = b - 1
	N = Fn3122(m)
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
	ah = Fn4585(m, c)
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
	Fn4562(m, 18)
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
func Fn3891(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, q, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 11295328
e:
	h = 0
	m.StepsLeft = b - 1
	J = Fn753(m, s, h, h, h, c+12, c+8)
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
	Fn4373(m, 8432524, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4827(m, ae)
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
	L = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn3183(m, d)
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
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(W-p) < uint32(o) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = p + o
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
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	X = Fn3126(m, o)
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
func Fn3916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, x, e, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, l, n, L, o, g, N, O, P, Q, i, p, R, c, S, j int32
	var T, q, U, r, V, W, X, s, Y, h, Z, aa, t, ab, ac, ad int32
	var ae, af, d, k, ag, ah, ai, u, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, v int32
	_, _, _, _, _ = af, ak, am, aq, as
	w = m.G0
	f = w - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch y - 6 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 10 {
		goto k
	}
	o = e
	g = l
l:
	if g == 0 {
		goto m
	}
	if g == 8 {
		goto n
	}
	m.StepsLeft = b - 1
	Q = Fn656(m, g)
	a = m.M
	b = m.StepsLeft
	i = Q
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	p = 0
	m.StepsLeft = b - 1
	Fn4371(m, p, 8489543, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = p
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if T == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	r = U - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, _consts[19]))
	if X != 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ax + 28
p:
	m.G0 = f + 16
	m.StepsLeft = b
	return v
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = Fn3915(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = Fn3918(m, D, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = Fn3917(m, z, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		c = B
		goto c
	}
a:
	m.StepsLeft = b
	return 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	g = L
	goto l
m:
	i = 8463158
	goto d
n:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = P + 16
	goto d
o:
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if Y&4 != 0 {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ae&4 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = c
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = av
	goto p
q:
	h = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4323(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
s:
	af = 11295640
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[86])) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[85])) = ah
	*(*int32)(unsafe.Add(a, _consts[89])) = k
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = ai - d
	if u == 16384 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, _consts[90]))
	if 31 < uint32(ao) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[91]))
	if u == ap {
		aq = 11296748
		ar = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
		*(*int32)(unsafe.Add(a, _consts[92])) = d
		as = 11296752
		at = *(*int32)(unsafe.Add(a, _consts[90]))
		*(*int32)(unsafe.Add(a, _consts[90])) = at + 1
		goto b
	}
g:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	aj = *(*int32)(unsafe.Add(a, _consts[93]))
	if 31 < uint32(aj) {
		goto g
	}
	ak = 11296756
	al = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	am = 11296760
	an = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = an + 1
	goto b
}
func Fn3921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, u, i, v, w, x, y, j, e, k, z, l, A, n int32
	var B, C, o, f, D, E, F, d, g, G, H, I, p, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, h, X, q, r int32
	_, _, _, _, _ = F, K, N, R, T
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(s)+56))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, c, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if x == 1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[95])) = l0
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f&134479872 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = c
b:
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if W != 0 {
		goto j
	}
	r = l1 + 28
k:
	m.StepsLeft = b
	return r
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	e = c + 48
	k = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if z == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	o = k - 1
	if o != 0 {
		e = e + 16
		k = o
		goto l
	}
	goto h
i:
	if f&134217728 != 0 {
		goto m
	}
n:
	if f&262144 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto n
o:
	F = 11295640
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[86])) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, _consts[85])) = H
	*(*int32)(unsafe.Add(a, _consts[89])) = g
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = I - d
	if p == 16384 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	if 31 < uint32(P) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[91]))
	if p == Q {
		R = 11296748
		S = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
		*(*int32)(unsafe.Add(a, _consts[92])) = d
		T = 11296752
		U = *(*int32)(unsafe.Add(a, _consts[90]))
		*(*int32)(unsafe.Add(a, _consts[90])) = U + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	if 31 < uint32(J) {
		goto d
	}
	K = 11296756
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	N = 11296760
	O = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = O + 1
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if X == 149 {
		r = h
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = h
	q = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b
	return q
}
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, n, d, g, B, C, e, D, E, F, G int32
	var f, o, h, i, H, p, I, J, K, q, L, r, N, O, s, j int32
	var k, P, l, Q, R, t, u, S, T, U, v int32
	var V, W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	o = g
h:
	if o&255 == 10 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 != 0 {
		goto j
	}
	t = l
k:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= S {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	x = Fn4002(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return x
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	s = O
	goto d
f:
	if g == 10 {
		goto n
	}
	if g == 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	e = Fn4851(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	s = e
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto p
g:
	m.StepsLeft = c - 1
	Fn3171(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	f = 11295328
	o = G
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = R
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto m
}
func Fn4058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, l, n, A, B, C, o, D, p, E, F, G, f, q, r int32
	var i, s, H, I, c, J, K, L, t, u, j, N, O, P, Q, R int32
	var S, T, U, V, W, X, d, e, Y, Z, v, aa, w, x, ab, ac int32
	var ad, g int32
	var k, ae, y float64
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = l & -2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto h
	case 1:
		goto g
	default:
	}
f:
	m.StepsLeft = b - 1
	E = Fn3169(m, h+12, n, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = E
	q = G
i:
	r = 1
	if q&r == 0 {
		goto j
	}
	if f == 0 {
		e = r
		goto b
	}
	c = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch J - 3 {
	case 0:
		goto c
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	default:
	}
s:
	d = 0
a:
	e = d ^ 1
b:
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	if Y != 0 {
		goto t
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto u
	}
	if e != 0 {
		g = l1 + 56
		goto d
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if ab != 1 {
		g = x
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn3194(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	g = ac
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(D+n+4)))
	if p != 0 {
		f = p
		q = l
		goto i
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(C&15-o) {
		goto f
	}
	goto g
e:
	m.StepsLeft = b
	return 0
j:
	i = 0
	if f == i {
		e = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(s) < 2 {
		e = i
		goto b
	}
	if s != 10 {
		e = 1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	e = base.B2i32(I != 1)
	goto b
w:
	d = 1
	goto a
c:
	goto w
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	c = X + 8
	goto k
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = base.B2i32(W != 0)
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if S == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	d = T
	goto a
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	d = base.B2i32(P != 0)
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto c
	}
	j = 0
	if u == j {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if N == 48 {
		d = j
		goto a
	}
	goto c
m:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(k, k) != 0 {
		goto x
	}
	y = k
y:
	if base.F64_ne(y, float64(0)) != 0 {
		goto c
	}
	goto s
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(K != 0)
	goto a
x:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	y = ae
	goto y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Z
	goto d
z:
	if e == 0 {
		g = l1 + 56
		goto d
	}
	goto v
u:
	if v == 34 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto A
	}
	w = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = w
	g = l1 + 28
	goto d
A:
	w = 3
	goto B
}
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, e, u, f, v, w, ab, o, G, k, ac, x, y, H, I int32
	var h, p, ad, ae, J, i, af, ag, ah, ai, aj, ak, al, l, am, an int32
	var ao, K, ap, L, aq, ar, as, at, au, av, aw, d, N, ax, ay, z int32
	var A, az, O, B, P, q, r, aA, Q, aB, aC, R, C, S, D, T int32
	var aD, n, j, aE, aF, aG, U, aH, V, aI, W, X, s, aJ, aK, E int32
	var t int32
	var c, Y, F, Z float64
	_ = ax
	aa = m.G0
	g = aa - 16
	m.G0 = g
	e = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch u - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
	case 7:
		goto v
	case 8:
		goto w
	}
	if 1 < uint32(u) {
		goto x
	}
	if u == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513308, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
z:
	aw = *(*int32)(unsafe.Add(a, _consts[28]))
	d = aw
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto A
	}
	z = N
B:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A+(az|z)<<2)))
	if O == -1 {
		goto i
	}
	B = O + A
	P = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if P == d {
		D = B
		goto j
	}
	q = B
	r = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aA != z) != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != aB {
		goto k
	}
	m.StepsLeft = b - 1
	aC = Fn6380(m, r+16, d+16, Q)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		D = q
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if R == -1 {
		goto i
	}
	C = R + A
	S = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if S != d {
		q = C
		r = S
		goto C
	}
	D = C
j:
	T = D
D:
	t = base.B2i32(T != 0)
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE&4 != 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aI|j)<<2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto g
	}
	s = X + V
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j == aJ {
		goto G
	}
l:
	W = s + 12
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	j = n
	goto f
m:
	t = 0
	goto e
x:
	m.StepsLeft = b - 1
	Fn3619(m, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
v:
	m.StepsLeft = b - 1
	Fn3162(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	n = at
	goto d
r:
	n = 1
	goto d
q:
	n = 0
	goto d
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ai&64 == 0 {
		goto H
	}
I:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto J
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto K
	}
	l = base.I32_trunc_sat_f64_s(c)
n:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(l)) == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&64 != 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	if K != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4465(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto m
w:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ah + 8
	goto p
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	n = ag
	goto d
u:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		d = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= 47 {
		goto N
	}
O:
	o = f + 16
	G = g + 12
	k = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = base.B2i32(ac == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(o+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		i = k
		goto b
	}
	H = w - x
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= y) != 0 {
		i = k
		goto b
	}
	h = y - 48
	p = x + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	if w == p {
		goto Q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	J = (ae - 48) & 255
	if 9 < uint32(J) {
		i = k
		goto b
	}
	h = h*10 + J
	p = p + 1
	goto P
N:
	if v != 45 {
		d = f
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ab-58)&255) < 246 {
		d = f
		goto c
	}
	goto O
R:
	if i == 0 {
		d = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = af
	goto f
b:
	goto R
Q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad == 45 {
		goto S
	}
	if h < 0 {
		i = k
		goto b
	}
T:
	i = 1
	goto b
S:
	if h-1 < 0 {
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0 - h
	goto T
H:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj + 1
	goto I
J:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		l = 0
		goto n
	}
a:
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Y)), c)
	if base.F64_lt(F, float64(0)) != 0 {
		goto U
	}
	Z = F
V:
	l = base.I32_trunc_sat_f64_u(Z)
	goto n
U:
	Z = base.F64_add(base.F64_ceil(F), Y)
	goto V
L:
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto M
o:
	L = 0
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	if aq == L {
		j = l
		goto f
	}
	t = L
	goto e
y:
	m.StepsLeft = b - 1
	Fn3165(m, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	ax = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = ay
	goto B
i:
	T = 0
	goto D
W:
	t = base.B2i32(E != 0)
	goto e
h:
	goto W
g:
	E = 0
	goto h
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aF) <= uint32(j) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aG + j<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aH != 0 {
		E = U
		goto h
	}
	goto g
G:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aK == 0 {
		E = s
		goto h
	}
	goto l
	goto l
}
func Fn4237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, g, P, s, t, Q, u, R, v, S, T, k, U, w, V int32
	var x, l, W, d, e, X, Y, Z, y, aa, ab, ac, n, ad, z, ae int32
	var A, B, af, C, D, h, ag, ah, o, f, E, F, G, ai, p, H int32
	var aj, i, ak, I, al, am, q, an, J, ao, K, ap, aq, ar, r, as int32
	var L, at, N, j, au, av, aw int32
	var ax int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 1 {
		goto k
	}
	v = 0
l:
	m.StepsLeft = b - 1
	Fn3661(m, u, c+v, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	j = k
c:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == 4 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3657(m, l, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ad == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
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
k:
	v = 16
	goto l
b:
	m.StepsLeft = b
	return 0
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3155(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if as == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto a
	}
	j = r
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E&65280 == 0 {
		i = f
		goto g
	}
	if E&255 == 10 {
		goto n
	}
	p = f
o:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	i = p
g:
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(I))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if an == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K == 0 {
		j = q
		goto c
	}
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = B + (af|d)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto r
	}
	h = D + B
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == ag {
		goto s
	}
t:
	C = h + 12
	goto q
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if X&4 == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(Y) <= uint32(d) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = Z + d<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aa != 0 {
		f = y
		goto f
	}
	goto d
u:
	if o == 0 {
		goto d
	}
	f = o
	goto f
h:
	goto u
r:
	o = 0
	goto h
s:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ah == 0 {
		o = h
		goto h
	}
	goto t
n:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = F + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ai == 0 {
		i = G
		goto g
	}
	p = G
	goto o
}
func Fn4238(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3661(m, u, f, l1, l0)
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
	Fn4546(m, at)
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
	Fn3657(m, l, f, 14, l1, l0)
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
	Fn3155(m, c)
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
func Fn4289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, i, l, w, x, e, y, n, z, A, B, C, g, D, E int32
	var F, G, o, h, H, p, f, q, I, J, j, k, r, K, L, N int32
	var s, t, O, P, Q, R, S, T, U, V, u, W, X, Y, Z, aa int32
	var ab, ac, ad, d int32
	var ae int64
	v = m.G0
	c = v - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(i)+228))
	if l == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = b - 1
	Fn3107(m, l, l0, i, c+16, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if p == 10 {
		goto e
	}
	s = p
f:
	t = s & 255
	if t != 7 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if S == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(W) <= 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Y
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(w) < 1073741824 {
		goto j
	}
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y&-1073741824 == 1073741824 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b - 1
	F = Fn4287(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
l:
	m.G0 = e + 16
	d = o
	goto b
k:
	m.StepsLeft = b - 1
	n = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if A&64 != 0 {
		goto m
	}
	g = l0
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	m.StepsLeft = b - 1
	Fn4443(m, n, 8495311, 8, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		o = n
		goto l
	}
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	B = Fn4273(m, l0)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8394414, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if r&65280 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	s = N
	goto f
p:
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	m.StepsLeft = b - 1
	Fn4869(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	if t != 1 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8512314, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	Q = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	U = Fn4433(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = u
	goto b
}
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, j, y, e, R, aE, aF, z, A, aG, S, B, T, p, q, aH int32
	var U, aI, aJ, V, C, W, D, E, aK, X, aL, d, aM, Y, F, G int32
	var Z, aN, k, aO, aP, aa, ab, ac, r, l, ad, aQ, ae, aR, aS, aT int32
	var H, f, aU, aV, I, aW, aX, aY, g, n, aZ, af, ag, J, K, ah int32
	var ai, a0, a1, aj, s, ak, t, al, a2, am, a3, an, ao, ap, a4, a5 int32
	var a6, a7, L, h, a8, a9, N, ba, bb, bc, i, o, bd, aq, ar, O int32
	var P, as, at, be, bf, au, u, av, v, aw, bg, ax, bh, ay, az, aA int32
	var bi, c, bj, bk, aB, bl, bm, bn, bo, bp, Q, bq, w, br, bs, aC int32
	var bt, bu, x int32
	_ = aE
	aD = m.G0
	j = aD - 16
	m.G0 = j
	y = l0 + 44
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	X = Fn4403(m, y, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if X == 0 {
		goto l
	}
	d = X
x:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aM&1 != 0 {
		goto e
	}
	Y = 11295648
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(Y)))
	if F == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G != 0 {
		goto A
	}
B:
	Y = F + 32
	goto y
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return x
f:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bj&64 != 0 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if bl&2 == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8407402, j)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	if bp == 0 {
		goto m
	}
n:
	Q = 0
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bq&4 == Q {
		x = Q
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if br&64 != 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = bs - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, w)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn4323(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	x = Q
	goto b
e:
	c = d
	goto f
g:
	x = 0
	goto b
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if a6 == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[95]))
	L = 0
	h = a7
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		i = L
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if a8 == 8 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N != 0 {
		goto F
	}
G:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = bc
	goto D
w:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R == 0 {
		goto H
	}
	z = R
I:
	A = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A+(aG|z)<<2)))
	if S == -1 {
		goto p
	}
	B = S + A
	T = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if T == e {
		D = B
		goto q
	}
	p = B
	q = T
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aH != z) != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U != aI {
		goto r
	}
	m.StepsLeft = b - 1
	aJ = Fn6380(m, q+16, e+16, U)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		D = p
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V == -1 {
		goto p
	}
	C = V + A
	W = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if W != e {
		p = C
		q = W
		goto J
	}
	D = C
q:
	E = D
K:
	if E == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	d = aK
	goto x
H:
	m.StepsLeft = b - 1
	aE = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = aF
	goto I
p:
	E = 0
	goto K
a:
	m.StepsLeft = b
	return 0
L:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == aO {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aP&4 == 0 {
		goto M
	}
N:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if aS == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, _consts[95]))
	H = 0
	f = aT
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		g = H
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aU == 8 {
		goto P
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I != 0 {
		goto Q
	}
R:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	f = aY
	goto O
s:
	goto L
z:
	k = 0
	goto s
A:
	Z = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Z|base.B2i32(aN != 1) != 0 {
		k = Z
		goto s
	}
	goto B
M:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa != 0 {
		goto S
	}
	ab = d
T:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = ac
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto V
	}
	if k != r {
		goto W
	}
	ae = 1
X:
	if ae != 0 {
		goto e
	}
	goto N
S:
	ab = aa
	goto T
W:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = aR
	goto U
V:
	l = k
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	if base.B2i32(l == ad)|base.B2i32(ac == l) != 0 {
		ae = base.B2i32(l != ad)
		goto X
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	l = aQ
	goto Y
t:
	m.StepsLeft = b - 1
	Fn4327(m, d, l1, k)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto g
u:
	m.StepsLeft = b - 1
	ap = Fn4322(m, ao, l1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ap != 0 {
		c = ap
		goto f
	}
	goto t
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if an == 0 {
		goto t
	}
	ao = an
	goto u
Z:
	if g == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l0 != n {
		goto aa
	}
	am = n
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+216))
	ao = a3
	goto u
d:
	goto Z
P:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aV
	goto d
Q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aW != 1 {
		g = H
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aX != 0 {
		g = H
		goto d
	}
	goto R
aa:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aZ&1 != 0 {
		goto ac
	}
	aj = n
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(s == l0)
	if s == l0 {
		t = ak
		goto j
	}
	if s != 0 {
		aj = s
		goto ad
	}
	t = ak
j:
	al = t
ae:
	if al == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = a2
	goto ab
ac:
	af = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if af == 0 {
		goto af
	}
	ag = af + 1
	J = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = ag - 1
	ah = 0
	ai = base.B2i32(K != ah)
	if K == ah {
		t = ai
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+288))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+J)))
	if a1 != l0 {
		ag = K
		J = J + 4
		goto ag
	}
	t = ai
	goto j
af:
	al = 0
	goto ae
v:
	m.StepsLeft = b - 1
	aA = Fn4322(m, az, l1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aA != 0 {
		c = aA
		goto f
	}
	goto g
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ay == 0 {
		goto g
	}
	az = ay
	goto v
ah:
	if i == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if l0 != o {
		goto ai
	}
	ax = o
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(ax)+216))
	az = bh
	goto v
c:
	goto ah
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = a9
	goto c
F:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ba != 1 {
		i = L
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bb != 0 {
		i = L
		goto c
	}
	goto G
ai:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bd&1 != 0 {
		goto ak
	}
	au = o
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(u == l0)
	if u == l0 {
		v = av
		goto k
	}
	if u != 0 {
		au = u
		goto al
	}
	v = av
k:
	aw = v
am:
	if aw == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ax = bg
	goto aj
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if aq == 0 {
		goto an
	}
	ar = aq + 1
	O = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ar - 1
	as = 0
	at = base.B2i32(P != as)
	if P == as {
		v = at
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)+288))
	bf = *(*int32)(unsafe.Add(a, uint32(be+O)))
	if bf != l0 {
		ar = P
		O = O + 4
		goto ao
	}
	v = at
	goto k
an:
	aw = 0
	goto am
m:
	x = c
	goto b
C:
	m.StepsLeft = b - 1
	Fn4328(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, A, B, c, C, D, E, F, G, e, H, I, J, K, L int32
	var N, O, g, P, Q, l, R, S, T, U, V, W, n, o, p, f int32
	var X, q, Y, Z, aa, r, s, ab, t, u, v, w, h, i, x, y int32
	var z, ac, d, ad, ae, af int32
	_, _, _, _, _ = A, D, F, R, V
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 != 0 {
		goto g
	}
	if j&8 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(U) {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	f = o + p
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (X | l1) << 2
	Y = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z+q))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa <= l1 {
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	m.StepsLeft = b
	return d
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l1 << 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(v) {
		goto d
	}
	w = v << 4
	h = u - w
	i = t + w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	x = 16
	h = h - x
	i = i + x
	goto l
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(k) {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(C) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn4412(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	A = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	if uint32(c) <= uint32(k) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	F = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto o
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto p
	}
	m.StepsLeft = b - 1
	R = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&128 != 0 {
		goto q
	}
	if e == 8 {
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn4873(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
f:
	P = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - Q<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto c
q:
	m.StepsLeft = b - 1
	I = Fn4825(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto f
r:
	m.StepsLeft = b - 1
	K = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
i:
	r = l1 + 1
	if r < l1 {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto j
s:
	s = 2147483647
	goto t
d:
	y = 1
	z = l1 + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + y
	d = t + u
	goto k
}
func Fn4452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, x, y, z, A, B, C, f, D, E, F, G, H int32
	var I, J, h, K, L, k, N, O, P, Q, R, S, l, n, o, e int32
	var T, p, U, V, W, q, r, X, Y, Z, aa, s, t, ab, ac, ad int32
	var ae, u, af, g, v, w int32
	_, _, _, _ = y, B, N, R
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != -2147483648 {
		goto f
	}
	c = 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 != 0 {
		goto h
	}
	if j&8 != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P) < uint32(Q) {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l * 24
	e = n + o
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = (T | c) << 2
	U = *(*int32)(unsafe.Add(a, uint32(n+p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(V+p))) = o
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if W <= c {
		goto j
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	g = e
	v = Y
	w = Z
l:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	m.StepsLeft = b
	return g
f:
	c = i
	goto g
c:
	s = 1
	t = c + s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + s
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = ae + c<<4
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	g = u
	v = ad
	w = ac
	goto l
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(x) <= uint32(int32(uint32(d)>>1)) {
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn4412(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) <= uint32(A) {
		goto m
	}
n:
	m.StepsLeft = b - 1
	B = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto n
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto o
	}
	m.StepsLeft = b - 1
	N = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if D&128 != 0 {
		goto p
	}
	if f == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	I = Fn4873(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = I
e:
	K = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = h - L<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(k-8))) = -1
	goto c
p:
	m.StepsLeft = b - 1
	E = Fn4825(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto e
q:
	m.StepsLeft = b - 1
	G = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto e
j:
	q = c + 1
	if q < c {
		goto r
	}
	r = q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	goto k
r:
	r = 2147483647
	goto s
}
func Fn4454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, v, w, x, y, z, A, f, B, C, D, E, F int32
	var G, H, g, I, J, l, K, L, N, O, P, Q, n, o, p, e int32
	var R, q, S, T, U, r, s, V, W, h, t, u, X, Y, i, Z int32
	var aa, ab int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != -2147483648 {
		goto g
	}
	c = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto i
	}
	if k&8 != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N) < uint32(O) {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn4440(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		h = -1
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	e = o + p
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (R | c) << 2
	S = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(T+q))) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U <= c {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	h = e
c:
	m.StepsLeft = b
	return h
g:
	c = j
	goto h
d:
	t = 1
	u = c + t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + t
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Y + c<<4
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
	m.StepsLeft = b
	return i
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto d
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(v) <= uint32(int32(uint32(d)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn4412(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	h = -1
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) <= uint32(y) {
		goto m
	}
n:
	m.StepsLeft = b - 1
	z = Fn4419(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto n
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn4418(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto b
	}
	h = -1
	goto c
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 != 0 {
		goto p
	}
	if f == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	G = Fn4884(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
f:
	if g == 0 {
		goto r
	}
	I = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - J<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto d
p:
	m.StepsLeft = b - 1
	C = Fn4825(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto f
q:
	m.StepsLeft = b - 1
	E = Fn4884(m, 136)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto f
r:
	m.StepsLeft = b
	return -1
k:
	r = c + 1
	if r < c {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto l
s:
	s = 2147483647
	goto t
}
func Fn4459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, f, v, U, w, h, x, V, y, i, z, j, c, d, W int32
	var k, X, l, n, o, A, B, C, p, D, q, E, Y, F, Z, G int32
	var aa, ab, ac, ad, H, I, J, ae, e, r, af, ag, K, L, ah, ai int32
	var aj, s, g, ak, N, O, P, Q, al, am, R, an, ao, S, t int32
	var ap int64
	u = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == u {
		goto g
	}
	h = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = x + (V|h)<<2
	i = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = -1
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == z {
		t = z
		goto b
	}
	c = x + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l1 != d {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	if E&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+(ab|ac)<<2))) = G
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad - H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = I - H
	ae = base.I32_div_u_s(j, int32(24))
	if J != ae {
		goto d
	}
	e = J
	r = I*24 - 40
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if ag == 0 {
		e = e - 1
		r = r - 24
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(K) < uint32(e) {
		goto q
	}
	L = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ah == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[96]))
	aj = *(*int32)(unsafe.Add(a, _consts[97]))
	s = ai * 12
	g = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == ak {
		goto t
	}
u:
	Q = 12
	s = s - Q
	g = g + Q
	goto s
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn4387(m, l1+16, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	h = w
	goto h
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return t
v:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	t = S
	goto b
a:
	y = c + 12
	i = c
	goto i
j:
	if d == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != X {
		goto a
	}
	l = 0
	if k == l {
		q = l
		goto f
	}
	n = d + 16
	o = l1 + 16
	A = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto x
	}
	q = B - C
f:
	if q != 0 {
		goto a
	}
	goto k
x:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto w
	}
	q = l
	goto f
l:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	goto n
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if al == 0 {
		goto v
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	t = R
	goto b
q:
	L = K
	goto r
t:
	N = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) < uint32(e) {
		goto y
	}
	P = e
z:
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	goto u
y:
	P = O
	goto z
}
func Fn4494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, d, ae, af, K, v, w, x, ag, k, y, z, ah, o, L, l int32
	var ai, A, B, N, O, e, p, aj, ak, P, f, C, al, am, an, ao int32
	var ap, D, aq, ar, as, c, E, Q, R, at, g, S, T, h, U, F int32
	var au, V, av, q, W, aw, r, G, H, ax, s, X, n, ay, I, J int32
	var Y, Z, i, t, az, aA, aa, j, aB, ab, aC, aD, aE, aF, ac, u int32
	_, _ = aC, aE
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae&4 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = af * 24
	w = K
	x = K + 20
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ag == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if k == 0 {
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y <= 47 {
		goto l
	}
m:
	o = k + 16
	L = d + 12
	l = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = base.B2i32(ai == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(o+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		f = l
		goto b
	}
	N = z - A
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= B) != 0 {
		f = l
		goto b
	}
	e = B - 48
	p = A + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	if z == p {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	P = (ak - 48) & 255
	if 9 < uint32(P) {
		f = l
		goto b
	}
	e = e*10 + P
	p = p + 1
	goto n
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return u
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	D = Fn4409(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = as
	E = ar * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if Q == 12 {
		goto s
	}
	g = c
	S = Q
t:
	if S&255 == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	h = *(*int32)(unsafe.Add(a, uint32(c+20)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U&65280 == 0 {
		r = g
		goto i
	}
	if U&255 != 10 {
		q = g
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if au != 1 {
		q = g
		goto j
	}
	V = F + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if av == 0 {
		r = V
		goto i
	}
	q = V
j:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	r = q
i:
	if h != 0 {
		goto u
	}
	ab = T
v:
	m.StepsLeft = b - 1
	aC = Fn4453(m, D, ab, r)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
h:
	ac = 24
	c = c + ac
	E = E - ac
	goto q
g:
	if l1 != 0 {
		goto w
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&64 != 0 {
		u = l0
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
	u = l0
	goto d
a:
	C = 24
	v = v - C
	w = w + C
	x = x + C
	goto k
l:
	if y != 45 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((ah-58)&255) < 246 {
		goto a
	}
	goto m
x:
	if f != 0 {
		goto p
	}
	goto a
b:
	goto x
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 45 {
		goto y
	}
	if e < 0 {
		f = l
		goto b
	}
z:
	f = 1
	goto b
y:
	if e-1 < 0 {
		f = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - e
	goto z
w:
	m.StepsLeft = b - 1
	al = Fn4433(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		u = al
		goto d
	}
f:
	m.StepsLeft = b
	return 0
r:
	u = D
	goto d
s:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	g = R
	S = at
	goto t
e:
	m.StepsLeft = b - 1
	aE = Fn4437(m, D, h, r)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	goto h
u:
	G = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G <= 47 {
		goto A
	}
B:
	s = h + 16
	X = d + 12
	n = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	I = base.B2i32(ay == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(s+I))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(H)) != 0 {
		j = n
		goto c
	}
	Y = H - I
	Z = 10
	if base.B2i32(Z < Y)|base.B2i32(Y == Z)&base.B2i32(51 <= J) != 0 {
		j = n
		goto c
	}
	i = J - 48
	t = I + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	if H == t {
		goto D
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	aa = (aA - 48) & 255
	if 9 < uint32(aa) {
		j = n
		goto c
	}
	i = i*10 + aa
	t = t + 1
	goto C
A:
	if G != 45 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ax-58)&255) < 246 {
		goto e
	}
	goto B
E:
	if j == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = aB
	goto v
c:
	goto E
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if az == 45 {
		goto F
	}
	if i < 0 {
		j = n
		goto c
	}
G:
	j = 1
	goto c
F:
	if i-1 < 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0 - i
	goto G
}
func Fn4560(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, d, v, w, x, h, y, z, A, B int32
	var i, C, D, E, F, G, H, I, J, K, L, j, N, e, k, O int32
	var P, f, g, Q, l, R int32
	var S, n, T, o float64
	var U int64
	p = m.G0
	c = p - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch q - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto a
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
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if l&65280 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, i, c+16, 5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	j = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	T = *(*float64)(unsafe.Add(a, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if N == j {
		goto n
	}
	o = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	if A != 0 {
		goto p
	}
	n = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	S = Fn286(m, d+16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(u)
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(s)
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
b:
	m.StepsLeft = b
	return
p:
	n = float64(1)
	goto q
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430418, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto m
n:
	o = T
	goto o
k:
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4563(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, u, v, g, w, x, h, y, z int32
	var A, B, C, D, E, i, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, j, d, k, T, U, e, f, V, l, W, X int32
	var Y float64
	var Z, aa int64
	n = m.G0
	c = n - 48
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch o - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto b
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if l&65280 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, i, c+32, 6)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	if L == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	j = 6
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto b
g:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8453808, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	goto b
f:
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn4565(m, Y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn4564(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x&64 != 0 {
		goto p
	}
	h = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	s = Fn4348(m, 0, 8516335, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
a:
	m.StepsLeft = b
	return
p:
	h = 6
	goto q
l:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = K
	goto o
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8471266, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
k:
	aa = *(*int64)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn4869(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4568(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, k, x, y, z, A, B, e, C, l, D, E int32
	var F, g, c, G, n, H, I, J, K, h, L, N, O, P, Q, o int32
	var R, S, f, p, T, U, i, j, V, q, W, X, Y, r, Z, aa int32
	var ab, ac, ad int32
	var ae int64
	var s float64
	_ = aa
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch t - 1 {
	case 0:
		goto e
	default:
	case 6:
		goto d
	case 7:
		goto i
	case 9:
		goto j
	}
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if X != 5 {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(s, s) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4562(m, 7)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	r = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn4450(m, r, 0, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	ac = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	m.StepsLeft = b
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p - 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if q&65280 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == v {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if y != 253 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z&-1073741824 == 1073741824 {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn4285(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.StepsLeft = b
	return
c:
	g = 1
	m.StepsLeft = b - 1
	c = Fn4341(m, l0, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I != 0 {
		h = g
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J != 10206340 {
		h = g
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = int32(uint32(K&32) >> 5)
h:
	m.StepsLeft = b - 1
	L = Fn4494(m, c, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4465(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.StepsLeft = b - 1
	Fn4869(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, f, i, l, n, o, d, p, E, F, q, G, H, I, J, K int32
	var L, r, j, N, e, s, k, t, u, v, g, w, O, P, x, Q int32
	var R, S, T, U, V, y, z, W, h, X, A, Y, Z, aa, B, ab int32
	var ac, C, ad, c, ae int32
	_ = ab
	D = m.G0
	f = D - 16
	m.G0 = f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		j = l1
		goto c
	}
	if i == 10 {
		goto k
	}
	d = l1
	p = i
l:
	if p != 8 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	q = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = 0
		goto b
	}
d:
	m.StepsLeft = b - 1
	I = Fn4554(m, d, f+15)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if K != 1 {
		e = d
		s = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8558288, d, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = -1
	if l0 == d {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = r
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8442112, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k == 4 {
		z = l2
		goto g
	}
	if k == 10 {
		goto m
	}
	g = l2
	w = k
n:
	if w != 8 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	x = *(*int32)(unsafe.Add(a, uint32(P)+92))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Q = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, e, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = 0
		goto b
	}
h:
	m.StepsLeft = b - 1
	S = Fn4554(m, g, f+14)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if U != 1 {
		h = S
		goto i
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8558288, e, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = -1
	if l0 == e {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = y
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	e = j
	s = N
	goto e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if o == 4 {
		j = n
		goto c
	}
	d = n
	p = o
	goto l
a:
	m.StepsLeft = b
	return 0
i:
	if 32 <= uint32(h) {
		goto o
	}
	if l0 == e {
		goto p
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = s << (uint(h) % 32)
	c = 0
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	h = W
	goto i
m:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 4 {
		z = u
		goto g
	}
	g = u
	w = v
	goto n
o:
	if 0 < h {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, _consts[95]))
	if Y == 0 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if Z&1 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
	B = 0
	m.StepsLeft = b - 1
	ab = Fn519(m, aa, B, 8442112, B)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = -1
	if l0 == e {
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = C
	goto b
q:
	if l0 == e {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	c = A
	goto b
r:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
p:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, i, n, o, p, d, q, D, E, r, F, G, H, I, J int32
	var K, s, j, L, e, k, l, t, u, v, g, w, N, O, x, P int32
	var Q, R, S, T, U, y, z, V, h, W, X, Y, Z, A, aa, ab int32
	var B, ac, c, ad int32
	_ = aa
	C = m.G0
	f = C - 16
	m.G0 = f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		j = l1
		goto c
	}
	if i == 10 {
		goto k
	}
	d = l1
	q = i
l:
	if q != 8 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	r = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	F = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = 0
		goto b
	}
d:
	m.StepsLeft = b - 1
	H = Fn4554(m, d, f+15)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if J != 1 {
		e = d
		k = H
		goto e
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8557833, d, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = -1
	if l0 == d {
		c = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = s
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8442112, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l == 4 {
		z = l2
		goto g
	}
	if l == 10 {
		goto m
	}
	g = l2
	w = l
n:
	if w != 8 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	x = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	P = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, e, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = 0
		goto b
	}
h:
	m.StepsLeft = b - 1
	R = Fn4554(m, g, f+14)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if T != 1 {
		h = R
		goto i
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8557833, e, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = -1
	if l0 == e {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = y
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	e = j
	k = L
	goto e
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = n + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if p == 4 {
		j = o
		goto c
	}
	d = o
	q = p
	goto l
a:
	m.StepsLeft = b
	return 0
i:
	if 32 <= uint32(h) {
		goto o
	}
	if l0 == e {
		goto p
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k >> (uint(h) % 32)
q:
	c = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	h = V
	goto i
m:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 4 {
		z = u
		goto g
	}
	g = u
	w = v
	goto n
o:
	if 0 < h {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, _consts[95]))
	if X == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if Y&1 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[101]))
	A = 0
	m.StepsLeft = b - 1
	aa = Fn519(m, Z, A, 8442112, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = -1
	if l0 == e {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = B
	goto b
r:
	if l0 == e {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k >> 31
	goto q
s:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto t
p:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, h, g, n, z, o, i, A, B, d, C, D, E, j int32
	var p, k, F, G, e, H, I, q, r, J, K, L, N, O, P, l int32
	var Q, R, S, T, U, V, W, X, s, Y, Z, aa, ab, t, ac, ad int32
	var ae, af, c int32
	var ag, ah, u, ai, aj, v, ak, al, w float64
	f = 0
	if base.B2i32(l0 != 53)&base.B2i32(l0 != 8) == f {
		goto g
	}
	if base.B2i32(int32(1)<<(uint(l0)%32)&7934 == 0)|base.B2i32(12 < uint32(l0)) != 0 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 7 {
		goto h
	}
	if l0 != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto c
	}
	c = f
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 7 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b
	return base.B2i32(y == 7)
e:
	if j == 6 {
		goto i
	}
j:
	q = l0 & 14
	if base.B2i32(q != 6)&base.B2i32(2 < uint32(n)) == 0 {
		goto k
	}
l:
	switch l0 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 != 12 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	aj = Fn4569(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	v = aj
q:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae == 5 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4569(m, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = al
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto c
	}
d:
	c = 0
	goto a
f:
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	m.StepsLeft = b - 1
	C = Fn4553(m, i+16, B, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = o
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j = E
	goto e
t:
	if h != 6 {
		j = g
		goto e
	}
	goto f
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 7 {
		goto c
	}
	n = l0 - 9
	if 2 < uint32(n) {
		goto t
	}
	if h != 6 {
		j = g
		goto e
	}
	if g != 6 {
		goto f
	}
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	p = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < F {
		c = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = 0
	m.StepsLeft = b - 1
	H = Fn4553(m, k+16, G, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = p
		goto a
	}
	goto j
k:
	r = 1
	m.StepsLeft = b - 1
	J = Fn4679(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = r
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4679(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = r
		goto a
	}
	goto l
n:
	l = 1
	m.StepsLeft = b - 1
	Q = Fn4679(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = l
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn4679(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4559(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	s = W
v:
	if s != 0 {
		goto d
	}
	c = l
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 5 {
		goto w
	}
	m.StepsLeft = b - 1
	ah = Fn4569(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = ah
x:
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	goto d
w:
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = ag
	goto x
u:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = V
	goto v
o:
	if q != 6 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn4559(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = aa
z:
	if t < 0 {
		goto c
	}
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Z
	goto z
p:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = ai
	goto q
r:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = ak
	goto s
}
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, V, W, X, s, Y, aT, aU, aV, g, t, Z, aW, aa, aX, aY int32
	var aZ, j, ab, ac, a0, ad, a1, ae, h, u, af, f, a2, ag, ah, ai int32
	var v, w, x, y, a3, a4, aj, ak, z, a5, A, B, a6, al, a7, a8 int32
	var C, am, an, ao, ap, a9, ba, D, E, bb, aq, F, ar, k, l, bc int32
	var as, bd, be, at, G, au, H, I, av, bf, bg, aw, bh, ax, ay, bi int32
	var bj, J, K, bk, az, L, aA, n, o, bl, aB, bm, bn, aC, N, aD int32
	var O, P, aE, bo, d, e, bp, Q, R, bq, aF, i, S, br, bs, aG int32
	var bt, aH, T, bu, aI, aJ, aK, aL, p, bv, aM, q, bw, bx, aN, aO int32
	var aP, aQ, aR, by, c, U, bz, aS int32
	_, _ = a9, bi
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+260))
	s = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if V == s {
		goto r
	}
	g = V
	t = W
s:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aW == g {
		goto t
	}
	j = g
	ab = t
u:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if a0 != j {
		goto v
	}
	ad = 16
	m.StepsLeft = b - 1
	a1 = Fn4594(m, l1+ad, j, ac+ad, j)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto w
	}
	ae = 3
x:
	h = ae
b:
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	if u != 0 {
		goto y
	}
	if h != 0 {
		c = r
		goto a
	}
d:
	av = 0
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bf&64 != 0 {
		c = av
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	aw = Fn4403(m, bg, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	if aw == 0 {
		c = av
		goto a
	}
	ax = aw + 132
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto z
	}
	J = ay
A:
	K = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(K+(bk|J)<<2)))
	if az == -1 {
		goto e
	}
	L = az + K
	aA = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aA == l2 {
		O = L
		goto f
	}
	n = L
	o = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(bl != J) != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aB != bm {
		goto g
	}
	m.StepsLeft = b - 1
	bn = Fn6380(m, o+16, l2+16, aB)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		O = n
		goto f
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aC == -1 {
		goto e
	}
	N = aC + K
	aD = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aD != l2 {
		n = N
		o = aD
		goto B
	}
	O = N
f:
	P = O
C:
	if P == 0 {
		goto h
	}
	aE = P
D:
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = bo
E:
	e = 0
	if d == e {
		c = e
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[103]))
	if bp&256 != 0 {
		c = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q&2048 != 0 {
		c = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bq&2 != 0 {
		c = e
		goto a
	}
	if Q&1 != 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, _consts[102]))
	if Q&4 == 0 {
		goto F
	}
	if R != aF {
		c = e
		goto a
	}
i:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aH) <= 6 {
		goto G
	}
	if aH != 7 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = m.G0
	aM = 16
	q = bv - aM
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 50
	m.StepsLeft = b - 1
	bw = Fn4763(m, p, q+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + aM
	if bw == 0 {
		c = e
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aO = 1
	if aN&65280 == 0 {
		c = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aP&15 != 8 {
		goto H
	}
	aQ = 0
I:
	if aQ != 0 {
		aR = aO
		goto j
	}
	U = p
J:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz + aS
	m.StepsLeft = b
	return aS
r:
	Y = 16
	m.StepsLeft = b - 1
	aT = Fn4594(m, l1+Y, s, X+Y, s)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[3]))
		aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = aV
		t = aU
		goto s
	}
	h = 1
	goto b
t:
	aa = 16
	m.StepsLeft = b - 1
	aX = Fn4594(m, l1+aa, g, Z+aa, g)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[3]))
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = aZ
		ab = aY
		goto u
	}
	h = 2
	goto b
v:
	h = 0
	goto b
w:
	ae = 0
	goto x
a:
	m.StepsLeft = b
	return c
h:
	d = 0
	goto E
y:
	switch h {
	case 0:
		goto K
	case 1:
		goto L
	default:
		c = r
		goto a
	}
k:
	ao = an + 132
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto M
	}
	D = ap
N:
	E = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(E+(bb|D)<<2)))
	if aq == -1 {
		goto l
	}
	F = aq + E
	ar = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ar == l2 {
		H = F
		goto m
	}
	k = F
	l = ar
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bc != D) != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if as != bd {
		goto n
	}
	m.StepsLeft = b - 1
	be = Fn6380(m, l+16, l2+16, as)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		H = k
		goto m
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if at == -1 {
		goto l
	}
	G = at + E
	au = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if au != l2 {
		k = G
		l = au
		goto O
	}
	H = G
m:
	I = H
P:
	if I != 0 {
		aE = I
		goto D
	}
	goto h
L:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[105]))
	if B == A {
		C = A
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if a6&64 != 0 {
		C = A
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[102]))
	if al == 0 {
		goto Q
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	C = base.B2i32(a8&2 == 0)
o:
	am = C
R:
	if am == 0 {
		c = r
		goto a
	}
	an = u
	goto k
K:
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != a2 {
		goto d
	}
	ag = 16
	ah = l1 + ag
	ai = af + ag
	if ah == ai {
		goto S
	}
	v = ah
	w = ai
	x = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto U
	}
	y = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto T
	}
	z = aj - ak
p:
	if z != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[102]))
	an = a5
	goto k
S:
	z = 0
	goto p
U:
	z = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto p
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	am = base.B2i32(a7 != 0)
	goto R
M:
	m.StepsLeft = b - 1
	a9 = Fn4386(m, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = ba
	goto N
l:
	I = 0
	goto P
c:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	bi = Fn4386(m, l2)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = bj
	goto A
e:
	P = 0
	goto C
F:
	i = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aF {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if S == 0 {
		c = e
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if br&2 != 0 {
		i = S
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	aG = Fn4403(m, bs, S)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if aG != 0 {
		i = aG
		goto q
	}
	c = e
	goto a
j:
	m.StepsLeft = b - 1
	Fn4551(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	c = aR
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	aJ = 1
	if aI&65280 == 0 {
		c = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aK&15 != 8 {
		goto V
	}
	aL = 0
W:
	if aL != 0 {
		aR = aJ
		goto j
	}
	U = T
	goto J
V:
	aL = aK & 128
	goto W
H:
	aQ = aP & 128
	goto I
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, c, e, f, B, k, C, D, l, E, n, s, F, t, G int32
	var g, u, H, I, j, J, o, K, L, v, N, O, h, P, w, Q int32
	var R, x, S, T, U, V, W, X, Y, y, Z, aa, d, ab, ac, p int32
	var q, r, z, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	_, _, _, _, _, _ = Q, S, Z, ag, al, ap
	i = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if B != 256 {
		g = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if C != 64 {
		g = i
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if D != 6 {
		g = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if l == n {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if s != F {
		g = i
		goto b
	}
	t = 16
	m.StepsLeft = b - 1
	G = Fn6380(m, l+t, n+t, s)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(G == 0)
b:
	u = g
i:
	if u == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8422715, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8398468, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8532154, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4718(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4725(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J != 256 {
		h = j
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if K != 64 {
		h = j
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if L != 6 {
		h = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N != 7 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn6380(m, v+16, 8532209, 7)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(O == 0)
c:
	if h != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[106]))
	w = 1
	m.StepsLeft = b - 1
	Q = Fn4780(m, c+56, f, w, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	S = Fn4726(m, c+32, e, x, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U == 256 {
		goto m
	}
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X == 67 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if Y == 8 {
		goto d
	}
	y = c + 32
	m.StepsLeft = b - 1
	Z = Fn4673(m, y, 140, y, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	d = Fn4781(m, P)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ac != 4 {
		goto o
	}
p:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(uint32(q-768) < 3) | base.B2i32(q == 516) | base.B2i32(q == 550)
	if d == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if z != 174 {
		goto q
	}
	ai = 33
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj&-2 | r
	if l0 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(ak)
s:
	m.StepsLeft = b - 1
	al = Fn4751(m, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	if l0 == 0 {
		goto e
	}
	switch l2 {
	case 0, 3:
		goto t
	default:
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W == 64 {
		goto d
	}
	goto n
o:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(p-768) < 3)|base.B2i32(p == 516)|base.B2i32(p == 550) != 0 {
		goto k
	}
	goto p
f:
	m.StepsLeft = b - 1
	an = Fn4673(m, l0, 30, c+56, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	goto g
q:
	if z != 85 {
		goto f
	}
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae&-2 | r
	if l0 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(af)
v:
	m.StepsLeft = b - 1
	ag = Fn4751(m, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
u:
	au = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto v
r:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto s
t:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	ap = Fn4728(m, l0, 31, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, L, c, e, d, N, j, O, P, k, Q, l, p, R, q, S int32
	var f, r, T, U, V, W, s, t, X, u, Y, Z, aa, ab, ac, ad int32
	var v, ae, af, ag, ah, ai, aj, ak, w, al, x, am, an, ao, ap, aq int32
	var ar, as, y, at, z, au, av, aw, ax, ay, az, aA, A, aB, B, aC int32
	var aD, aE, C, n, h, o, aF, i, D, aG, aH, E, F, G, aI, aJ int32
	var H, aK, I, aL, aM, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV, aW int32
	var K, aX, aY, aZ, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = Y, ab, af, ai, an, aq, av, ay, aD, aL, aN, aS, aU
	g = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	N = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if N != 256 {
		f = g
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	O = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if O != 64 {
		f = g
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	if P != 6 {
		f = g
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(b, _consts[3]))
	l = *(*int32)(unsafe.Add(b, uint32(Q)+88))
	if k == l {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)+12))
	R = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if p != R {
		f = g
		goto c
	}
	q = 16
	m.StepsLeft = a - 1
	S = Fn6380(m, k+q, l+q, p)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(S == 0)
c:
	r = f
f:
	if r == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4367(m, 64, 8422715, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = a - 1
	Fn4367(m, 64, 8478650, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 1
	goto f
g:
	m.StepsLeft = a - 1
	Fn4718(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if U == 512 {
		goto i
	}
	s = 0
j:
	if s == 0 {
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(b, _consts[106]))
	u = c + 24
	m.StepsLeft = a - 1
	Y = Fn4780(m, u, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4711(m, c, e)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn4781(m, X)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if ad&65534 == 64 {
		goto m
	}
	v = 4
n:
	ae = *(*int32)(unsafe.Add(b, uint32(d+v)))
	*(*int32)(unsafe.Add(b, _consts[107])) = ae
	m.StepsLeft = a - 1
	af = Fn4728(m, l0, 22, u, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
o:
	C = 0
	n = d + 12
	h = C
	o = C
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(o) < uint32(aF) {
		goto q
	}
	if h != 0 {
		goto r
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if aP == 256 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn4711(m, c, e)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	if l2 != 0 {
		goto t
	}
	K = l0
u:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	m.StepsLeft = a - 1
	Fn4744(m, K, d, c, aX, l3)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	aZ = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aZ)
	goto b
v:
	ax = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	ay = Fn4784(m, l0, d, 1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4711(m, c, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn4781(m, ax)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 2
	*(*uint8)(unsafe.Add(b, uint32(A)+27)) = uint8(B)
	aC = 24
	*(*uint8)(unsafe.Add(b, uint32(A)+24)) = uint8(aC)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(B)
	m.StepsLeft = a - 1
	aD = Fn4751(m, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	ap = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	aq = Fn4782(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4783(m, c, e, d)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4781(m, ap)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 2
	*(*uint8)(unsafe.Add(b, uint32(y)+27)) = uint8(z)
	au = 23
	*(*uint8)(unsafe.Add(b, uint32(y)+24)) = uint8(au)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(z)
	m.StepsLeft = a - 1
	av = Fn4751(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
x:
	ah = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	ai = Fn4780(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4711(m, c, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn4781(m, ah)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 2
	*(*uint8)(unsafe.Add(b, uint32(w)+27)) = uint8(x)
	am = 25
	*(*uint8)(unsafe.Add(b, uint32(w)+24)) = uint8(am)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(x)
	m.StepsLeft = a - 1
	an = Fn4751(m, c)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	V = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	W = Fn4785(m, V)
	b = m.M
	a = m.StepsLeft
	s = W
	goto j
k:
	t = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch t - 512 {
	case 0:
		goto w
	case 1, 2:
		goto v
	case 3:
		goto x
	default:
	}
	if t == 129 {
		goto o
	}
	goto l
m:
	v = 20
	goto n
q:
	i = *(*int32)(unsafe.Add(b, uint32(n)))
	if i != 0 {
		goto y
	}
	G = h
z:
	n = n + 4
	h = G
	o = o + 1
	goto p
y:
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if aG != 129 {
		goto A
	}
	m.StepsLeft = a - 1
	E = Fn4742(m, D)
	b = m.M
	a = m.StepsLeft
	*(*uint16)(unsafe.Add(b, uint32(i)+2)) = uint16(E)
	F = E
B:
	G = base.B2i32((F|h)&65535 != 0)
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(i)+2)))
	F = aH
	goto B
r:
	m.StepsLeft = a - 1
	aI = Fn4731(m, e)
	b = m.M
	a = m.StepsLeft
	if aI != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	aJ = Fn4730(m, e)
	b = m.M
	a = m.StepsLeft
	H = aJ
D:
	if H == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4725(m, e)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 1
	m.StepsLeft = a - 1
	aL = Fn4726(m, c, e, I, I)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn4673(m, c, 140, c, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
C:
	H = 1
	goto D
s:
	m.StepsLeft = a - 1
	aQ = Fn4713(m, c+24, e, 0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto E
	}
	m.StepsLeft = a - 1
	aU = Fn4728(m, c, 31, c+24, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
E:
	J = 0
	m.StepsLeft = a - 1
	aS = Fn4720(m, c, e, J, J)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
t:
	K = 0
	goto u
}
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4405(m, l0, f, c, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(h)
	m.StepsLeft = a - 1
	Fn4767(m, l0, l2)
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
	o = Fn4459(m, l0, n)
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
func Fn4767(m *base.Module, l0 int32, l1 int32) {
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
	Fn4767(m, l0, ae)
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
	F = Fn4666(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[3]))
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
	J = Fn4449(m, l0, f)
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
	Fn4767(m, l0, O)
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
	Fn4764(m, d, V, W)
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
	Fn4463(m, d)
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
	T = Fn4449(m, l0, S)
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
	Fn4471(m, l0, d, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, g, i, l, s, n, H, t, I, J, u, v, w, o, x int32
	var p, q, c, e, f, y, z, K, h, L, N, O, P, Q, R, S int32
	var T, A, B, C, r, U, V, d, D, E, F, G int32
	_ = I
	j = l1
	k = l2
	g = l2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto f
	}
	t = g
g:
	m.StepsLeft = b - 1
	I = Fn4905(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = v + g
	o = u
	x = v
i:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	p = l1
	q = l2
	c = o + x + 16
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto k
	}
	m.StepsLeft = b
	return
b:
	G = 1
	j = j + G
	k = k - G
	g = F
	goto d
c:
	F = g + 1
	goto b
l:
	if i == 92 {
		goto c
	}
	if uint32((i-127)&255) < 161 {
		goto m
	}
	E = g
n:
	F = E
	goto b
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(27 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&134233600 == 0) != 0 {
		goto l
	}
	goto c
f:
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = s + g
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(H) {
		w = n
		o = l
		x = s
		goto i
	}
	t = n
	goto g
h:
	m.StepsLeft = b
	return
k:
	e = c + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	y = base.B2i32(f == 92)
	z = 0
	if base.B2i32(y == z)&base.B2i32(160 < uint32((f-127)&255)) == z {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	d = e
a:
	D = 1
	p = p + D
	q = q - D
	c = d
	goto j
o:
	K = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(K)
	h = c + 2
	switch f - 9 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
	if f == 27 {
		goto u
	}
	if y != 0 {
		L = 92
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(L)
		d = h
		goto a
	}
	T = 120
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(T)
	A = int32(uint32(f) >> 4)
	if uint32(f) < 160 {
		goto v
	}
	B = A + 55
w:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(B)
	C = c + 4
	r = f & 15
	if uint32(r) <= 9 {
		goto x
	}
	V = r + 55
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(V)
	d = C
	goto a
u:
	S = 101
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(S)
	d = h
	goto a
r:
	R = 118
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	d = h
	goto a
s:
	Q = 102
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	d = h
	goto a
p:
	P = 116
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	d = h
	goto a
t:
	O = 114
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
	d = h
	goto a
q:
	N = 110
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(N)
	d = h
	goto a
v:
	B = A | 48
	goto w
x:
	U = r | 48
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(U)
	d = C
	goto a
m:
	E = g + 3
	goto n
}
func Fn4938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var I, g, h, b, s, J, t, u, K, L, N, v, O, P, n, Q int32
	var R, S, i, w, T, x, U, y, V, z, W, A, c, e, X, Y int32
	var Z, f, B, o, C, p, j, q, aa, r, k, l, ab, ac, ad, D int32
	var E, ae, af, F, ag, ah, ai, G, H, aj, ak int32
	I = m.G0
	g = I - 16
	m.G0 = g
	h = l0 + 20
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = h + int32(uint32(b)>>3)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = 1
	u = b & 7
	K = int32(int64(J) | int64(t<<(uint(u)%32)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
	if base.B2i32(l3 == 0)|base.B2i32(uint32(b) < 192) != 0 {
		c = b
		e = l1 + t
		goto a
	}
	if b&32 == 0 {
		goto c
	}
	if b&16 == 0 {
		goto d
	}
	if b&8 == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = 63
	w = S & i
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	x = T & i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	y = U & i
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	z = V & i
	if b&4 == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	A = 6
	c = W&63 | (b<<30&1073741824 | z<<24 | y<<18 | x<<12 | w<<(uint(A)%32))
	e = l1 + A
a:
	if l2 == 0 {
		goto b
	}
	if l3|l4 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ai+c)+256)))
	H = h + int32(uint32(G)>>3)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ak = int32(int64(aj) | int64(int32(1)<<(uint(G&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
b:
	m.G0 = g + 16
	m.StepsLeft = d
	return e
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b<<6&1984 | L&63
	e = l1 + 2
	goto a
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	v = 63
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = N&v | (b<<12&61440 | O&v<<6)
	e = l1 + 3
	goto a
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	n = 63
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	c = P&n | (Q&n<<12 | u<<18 | R&n<<6)
	e = l1 + 4
	goto a
f:
	c = b<<24&50331648 | z<<18 | y<<12 | x<<6 | w
	e = l1 + 5
	goto a
g:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[108]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8+10263568+c&127<<1))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y*12)+uint32(_consts[109])))
	f = Z + c
	if l3 != 0 {
		goto h
	}
	if 255 < uint32(f) {
		goto b
	}
	F = h + int32(uint32(f)>>3)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = int32(int64(ag) | int64(int32(1)<<(uint(f&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ah)
	goto b
h:
	B = g + 10
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	if o < C {
		goto i
	}
	p = o
j:
	j = o
	q = 10219280
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if j != p {
		goto l
	}
	r = p
m:
	k = f
	l = r
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 0 < l {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[111])))
	ad = ac | k
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	E = h + int32(uint32(D)>>3)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(int64(ae) | int64(int32(1)<<(uint(D&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(af)
	goto b
i:
	p = C
	goto j
p:
	j = j + 1
	q = q + 4
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa < f {
		goto p
	}
	r = j
	goto m
o:
	ab = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(B+l))) = uint8(ab)
	k = int32(uint32(k) >> 6)
	l = l - 1
	goto n
}
func Fn4953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[112]))))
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
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[112]))))
	c = c + U
	goto d
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[112]))))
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
	Z = Fn4953(m, o, l1, l2, l3, 1)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	n = l + V
	goto i
z:
	y = base.B2i32(uint32(x) <= 18)
	goto A
C:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[112]))))
	d = d + an
	goto f
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[112]))))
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
	ay = Fn4953(m, e, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	ax = Fn4953(m, e, l1, l2, l3, 1)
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
	aw = Fn4953(m, e, E|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	at = Fn4953(m, e, l1, l2, l3, l4)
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
func Fn5141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, o, w, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, b, f, g, h, i, j, k, l, c int64
	var N, J, d, O, K, q, L int32
	r = 0
	N = m.G0
	J = 16
	d = N - J
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = l1 + J
	t = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q = base.I32_wrap_i64(t) & 15
	if q != 0 {
		L = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(K)))
		if 9 <= uint32(q) {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-L)) % 64))
			o = u
			w = n ^ (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459
		} else {
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-L)) % 64))
			w = n
		}
		x = w
		y = (o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103 ^ s
	} else {
		x = n
		y = s
	}
	z = base.I64_extend_i32_u(O)
	A = z ^ x
	p = y ^ z + A
	B = p + A
	e = 33
	C = -49064778989728563
	D = (int64(uint64(B)>>(uint(e)%64)) ^ B) * C
	E = -4265267296055464877
	F = (int64(uint64(D)>>(uint(e)%64)) ^ D) * E
	G = int64(uint64(F)>>(uint(e)%64)) ^ F
	H = (int64(uint64(p)>>(uint(e)%64)) ^ p) * C
	I = (int64(uint64(H)>>(uint(e)%64)) ^ H) * E
	b = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b + G
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&i<<(uint(j)%64) | b&k<<(uint(l)%64)) | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))&i | (int64(uint64(b)>>(uint(h)%64))&g | int64(uint64(b)>>(uint(f)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&i<<(uint(j)%64) | c&k<<(uint(l)%64)) | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))&i | (int64(uint64(c)>>(uint(h)%64))&g | int64(uint64(c)>>(uint(f)%64))))
	m.G0 = d + 16
	return
}
func Fn5144(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aB, d, z, A, S, g, e, o, T, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, i, U, l, aK, V, B, aL, W, C, aM, X, D, aN, Y int32
	var E, aO, Z, F, aP, aa, ab, aQ, G, ac, aR, ad, ae, u, aS, H int32
	var aT, aU, p, aV, aW, k, I, J, af, h, f, q, ag, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, j, ah, n, a5, ai, K, a6, aj, L, a7, ak int32
	var N, a8, al, O, a9, am, P, ba, an, ao, bb, Q, ap, bc, aq, ar int32
	var v, bd, R, be, bf, r, bg, as, bh, bi, bj, bk, bl, s, bm, bn int32
	var at, bo, bp, t, bq, br, au, bs, c, w, av, bt, aw, bu, bv, ax int32
	var bw, x, ay, az, bx, aA, by, bz, bA, bB int32
	var bC int64
	_, _, _ = bj, bz, bB
	y = 0
	aB = m.G0
	d = aB - 48
	m.G0 = d
	base.MemoryFill(m, l0, y, int32(576))
	if l1 == y {
		goto c
	}
	z = 8510750
	A = 4
	S = 0
	g = 5381
	e = S
	o = S
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = A + o
	if 8 <= uint32(T) {
		goto y
	}
	l = z - o
	switch T - 1 {
	case 0:
		goto z
	case 1:
		Z = g
		F = l
		goto i
	case 2:
		goto A
	case 3:
		X = g
		D = l
		goto j
	case 4:
		goto B
	case 5:
		V = g
		B = l
		goto k
	case 6:
		goto C
	default:
		G = g
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = ac + (aR|G)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == -1 {
		goto F
	}
	u = ae + ac
	aS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aS != G|-2147483648 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aT != A {
		goto d
	}
	m.StepsLeft = b - 1
	aU = Fn6380(m, H+16, z, A)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		p = u
		goto l
	}
d:
	ad = u + 12
	goto E
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	bB = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto b
e:
	I = 8408554
	J = 6
	af = 0
	h = 5381
	f = af
	q = af
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = J + q
	if 8 <= uint32(ag) {
		goto H
	}
	n = I - q
	switch ag - 1 {
	case 0:
		goto I
	case 1:
		am = h
		P = n
		goto m
	case 2:
		goto J
	case 3:
		ak = h
		N = n
		goto n
	case 4:
		goto K
	case 5:
		ai = h
		K = n
		goto o
	case 6:
		goto L
	default:
		Q = h
	}
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = ap + (bc|Q)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == -1 {
		goto O
	}
	v = ar + ap
	bd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bd != Q|-2147483648 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if R == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if be != J {
		goto f
	}
	m.StepsLeft = b - 1
	bf = Fn6380(m, R+16, I, J)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		r = v
		goto p
	}
f:
	aq = v + 12
	goto N
P:
	if p == 0 {
		k = y
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aV != 10 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	k = aW + 8
	goto e
y:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))))
	i = 33
	U = 8
	g = aC + (aD+(aE+(aF+(aG+(aH+(aI+(aJ+g*i)*i)*i)*i)*i)*i)*i)*i
	e = e + U
	o = o - U
	goto x
q:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	G = aQ + aa*33
	goto D
i:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	aa = aP + Z*33
	ab = F + 1
	goto q
r:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	Z = aO + Y*33
	F = E + 1
	goto i
j:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	Y = aN + X*33
	E = D + 1
	goto r
s:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	X = aM + W*33
	D = C + 1
	goto j
k:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	W = aL + V*33
	C = B + 1
	goto s
C:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))))
	V = aK + g*33
	B = z - o + 1
	goto k
z:
	aa = g
	ab = l
	goto q
A:
	Y = g
	E = l
	goto r
B:
	W = g
	C = l
	goto s
l:
	goto P
F:
	p = 0
	goto l
Q:
	k = p
	goto e
R:
	if r == 0 {
		goto S
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bk == 10 {
		goto T
	}
	s = r
U:
	if k != 0 {
		goto V
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bn != 6 {
		goto W
	}
X:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bq&64 != 0 {
		c = t
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = br + 1
	c = t
t:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= 135 {
		goto Y
	}
	if 257 <= uint32(w) {
		goto Z
	}
	x = w
aa:
	ay = l0 + 576
	if x != 0 {
		goto ab
	}
ac:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az&64 != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bx - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto g
	}
	if az&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	bz = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l0, ay, x)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
H:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[128]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))))
	j = 33
	ah = 8
	h = aX + (aY+(aZ+(a0+(a1+(a2+(a3+(a4+h*j)*j)*j)*j)*j)*j)*j)*j
	f = f + ah
	q = q - ah
	goto G
u:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	Q = bb + an*33
	goto M
m:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	an = ba + am*33
	ao = P + 1
	goto u
v:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	am = a9 + al*33
	P = O + 1
	goto m
n:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	al = a8 + ak*33
	O = N + 1
	goto v
w:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ak = a7 + aj*33
	N = L + 1
	goto n
o:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aj = a6 + ai*33
	L = K + 1
	goto w
L:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))))
	ai = a5 + h*33
	K = I - q + 1
	goto o
I:
	an = h
	ao = n
	goto u
J:
	al = h
	O = n
	goto v
K:
	aj = h
	L = n
	goto w
p:
	goto R
O:
	r = 0
	goto p
S:
	if k == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bg != 4 {
		goto ae
	}
af:
	bC = int64(*(*int32)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	bj = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, bC)
	a = m.M
	b = m.StepsLeft
	goto b
ae:
	as = 0
	m.StepsLeft = b - 1
	Fn6150(m, as, 8192, 8507330, as)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bi != 4 {
		goto c
	}
	goto af
a:
	m.StepsLeft = b
	return
T:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	s = bl + 8
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8451771, d+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	au = Fn4567(m, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	c = au
	goto t
W:
	at = 0
	m.StepsLeft = b - 1
	Fn6150(m, at, 8192, 8422826, at)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bp != 6 {
		goto ag
	}
	goto X
Y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av&64 != 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = bt - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto h
	}
	if av&128 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8506405, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
ah:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
Z:
	ax = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8510765, d+16)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	x = ax
	goto aa
ab:
	base.MemoryCopy(m, ay, c+16, x)
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, c, o, Y, Z, B, p, q, C, D, E, r, i, F, e int32
	var G, H, I, J, K, L, N, O, s, t, u, v, w, x, P, aa int32
	var d, Q, f, j, R, ab, ac, g, ad, S, ae, af, ag, ah, y, k int32
	var l, ai, T, aj, ak, al, am, an, ao, ap, U, V, W, n, aq, z int32
	var ar, as, at, au, h, av int64
	_, _, _ = ag, aj, am
	A = 0
	X = m.G0
	c = X - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == A {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	B = l2
	p = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if q != 0 {
		goto l
	}
m:
	z = 0
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return z
f:
	z = -1
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = aq
	p = n
	goto k
l:
	if q != 46 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = (U - 1) & p
	if V != 0 {
		goto o
	}
	W = 0
p:
	if ap != W+p {
		z = -1
		goto g
	}
	goto m
n:
	C = c + 44
	D = c + 40
	E = c + 36
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch i - 73 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	F = 2
	switch i - 81 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	switch i - 105 {
	case 0, 3:
		goto h
	case 1, 2:
		goto b
	default:
	}
	switch i - 113 {
	case 0:
		goto i
	case 1:
		goto b
	case 2:
		e = F
		goto c
	default:
	}
	e = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(D)))
	I = H & (e - 1)
	if I != 0 {
		goto q
	}
	J = G
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = J + H
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(e) < uint32(K) {
		goto s
	}
	L = e
t:
	*(*int32)(unsafe.Add(a, uint32(E))) = L
	N = r + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 9 < uint32((O-48)&255) {
		goto u
	}
	t = G
	v = N
	x = O
	s = t
	u = v
	w = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((w-48)&255) {
		d = s
		Q = u
		goto j
	}
	P = u + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	t = s*10 + w - 48
	v = P
	x = aa
	s = t
	u = v
	w = x
	goto v
w:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = d*f + j
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if uint32(ac) < uint32(R) {
		goto f
	}
	if uint32((q-65)&255) < 26 {
		n = R
		goto d
	}
	if base.B2i32(f != 1)|base.B2i32(uint32(d) < 2) == 0 {
		goto x
	}
	y = d
	k = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto z
	}
	l = k + o
	switch f - 2 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	h = au
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(h)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = c + 16
	m.StepsLeft = b - 1
	aj = Fn4451(m, ai, T)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f == 8 {
		goto D
	}
E:
	y = y - 1
	k = f + k
	goto y
b:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = 8
	goto c
h:
	e = 4
	goto c
q:
	J = e - I
	goto r
s:
	L = K
	goto t
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	goto w
u:
	d = 1
	Q = N
	goto j
x:
	m.StepsLeft = b - 1
	g = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	S = g + 16
	if d != 0 {
		goto F
	}
G:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn4451(m, af, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = d + j
	goto d
F:
	base.MemoryCopy(m, S, j+o, d)
	goto G
z:
	n = k
	goto d
C:
	at = *(*int64)(unsafe.Add(a, uint32(l)))
	h = at
	goto e
B:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	h = as
	goto e
A:
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(l))))
	h = ar
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	av = int64(uint64(h) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(av)
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	am = Fn4451(m, al, T)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto E
o:
	W = U - V
	goto p
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var z, av, c, aw, A, O, B, e, C, P, Q, R, D, t, S, d int32
	var T, U, V, W, X, Y, Z, aa, E, F, G, H, I, J, ab, ax int32
	var f, ac, j, k, ad, ay, az, l, aA, aB, aC, ae, aD, af, aE, ag int32
	var ah, u, aF, aG, n, aH, ai, aI, K, h, g, o, aJ, aK, aL, aj int32
	var aM, ak, aN, al, am, v, aO, aP, p, aQ, q, w, r, aR, aS, aT int32
	var an, aU, ao, aV, ap, aq, x, aW, aX, s, aY, L, ar, aZ, a0, as int32
	var at, au, y, N, a1, i int32
	var a2 int64
	z = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aw != 7 {
		i = -1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = l2
	B = z
	e = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if C != 0 {
		goto r
	}
s:
	i = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
t:
	i = -999
	goto a
l:
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = a1
	B = y
	e = N
	goto q
r:
	if C != 46 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = (as - 1) & B
	if at != 0 {
		goto v
	}
	au = 0
w:
	if a0 != au+B {
		goto l
	}
	goto s
u:
	P = c + 12
	Q = c + 8
	R = c + 4
	D = *(*int32)(unsafe.Add(a, uint32(P)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch t - 73 {
	case 0, 3:
		goto m
	case 1, 2:
		goto b
	default:
	}
	S = 2
	switch t - 81 {
	case 0:
		goto n
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	switch t - 105 {
	case 0, 3:
		goto m
	case 1, 2:
		goto b
	default:
	}
	switch t - 113 {
	case 0:
		goto n
	case 1:
		goto b
	case 2:
		d = S
		goto c
	default:
	}
	d = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(Q)))
	V = U & (d - 1)
	if V != 0 {
		goto x
	}
	W = T
y:
	*(*int32)(unsafe.Add(a, uint32(Q))) = W + U
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(d) < uint32(X) {
		goto z
	}
	Y = d
A:
	*(*int32)(unsafe.Add(a, uint32(R))) = Y
	Z = D + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if 9 < uint32((aa-48)&255) {
		goto B
	}
	F = T
	H = Z
	J = aa
	E = F
	G = H
	I = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((I-48)&255) {
		f = E
		ac = G
		goto o
	}
	ab = G + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	F = E*10 + I - 48
	H = ab
	J = ax
	E = F
	G = H
	I = J
	goto C
D:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = f*j + k
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if uint32(az) < uint32(ad) {
		goto l
	}
	if uint32((C-65)&255) < 26 {
		goto E
	}
	if base.B2i32(j != 1)|base.B2i32(uint32(f) < 2) == 0 {
		goto F
	}
	K = f
	h = k
	g = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		y = h
		N = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aJ&4 != 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	al = ak + (aN|g)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == -1 {
		goto e
	}
	v = am + ak
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if g == aO {
		goto J
	}
K:
	al = v + 12
	goto I
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = 8
	goto c
m:
	d = 4
	goto c
x:
	W = d - V
	goto y
z:
	Y = X
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = ac
	goto D
B:
	f = 1
	ac = Z
	goto o
E:
	y = ad
	N = e
	goto d
F:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA&4 != 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = af + (aE|e)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto f
	}
	u = ah + af
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if e == aF {
		goto N
	}
O:
	ag = u + 12
	goto M
P:
	if f != 0 {
		goto Q
	}
R:
	y = f + k
	N = e + 1
	goto d
g:
	i = -1000 - k
	goto a
S:
	if n == 0 {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aH != 6 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aI == f {
		goto P
	}
	goto g
h:
	goto S
f:
	n = 0
	goto h
L:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aB) <= uint32(e) {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = aC + e<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aD != 0 {
		n = ae
		goto h
	}
	goto f
N:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aG == 0 {
		n = u
		goto h
	}
	goto O
Q:
	base.MemoryCopy(m, k+A, ai+16, f)
	goto R
T:
	q = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if j == 8 {
		goto U
	}
	L = h + A
	switch j - 2 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(w)
p:
	ar = q
X:
	K = K - 1
	h = h + j
	g = ar
	goto G
Y:
	if p != 0 {
		goto Z
	}
aa:
	i = -1000 - h
	goto a
i:
	goto Y
e:
	p = 0
	goto i
H:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(aK) <= uint32(g) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = aL + g<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if aM != 0 {
		p = aj
		goto i
	}
	goto e
J:
	aP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aP == 0 {
		p = v
		goto i
	}
	goto K
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aQ == 4 {
		goto T
	}
	goto aa
U:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aR&4 != 0 {
		goto ab
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = ao + (aV|q)<<2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto j
	}
	x = aq + ao
	aW = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if q == aW {
		goto ad
	}
ae:
	ap = x + 12
	goto ac
af:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(h+A))) = base.I64_extend_i32_u(w) | a2<<32
	ar = g + 2
	goto X
ag:
	if s != 0 {
		goto ah
	}
ai:
	i = -1000 - h
	goto a
k:
	goto ag
j:
	s = 0
	goto k
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(aS) <= uint32(q) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	an = aT + q<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aU != 0 {
		s = an
		goto k
	}
	goto j
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aX == 0 {
		s = x
		goto k
	}
	goto ae
ah:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aY == 4 {
		goto af
	}
	goto ai
W:
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	goto p
V:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(w)
	goto p
v:
	au = as - at
	goto w
}
func Fn5220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, T, c, z, U, k, d, V, s, l, W, A, B, t, u, C int32
	var D, X, Y, E, n, F, o, G, Z, p, H, aa, ab, v, ac, ad int32
	var ae, af, I, J, K, ag, w, L, ah, ai, x, aj, ak, N, al, am int32
	var O, f, g, h, i, j, an, P, ao, ap, aq, q, y, Q, R, r int32
	var ar, as, at, au, av, aw, S int32
	e = 0
	T = m.G0
	c = T - 1040
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto i
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[130]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto j
	}
	w = d
k:
	L = 1
	if w == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = L
	g = 0
	h = 3
	i = k
	j = ah + 16
b:
	m.StepsLeft = b - 1
	Fn661(m, h, f, j, g, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	m.G0 = c + 1040
	m.StepsLeft = b
	return
c:
	P = p - 12
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	q = aq
	y = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto f
	}
	Q = 1024
	if uint32(Q) <= uint32(q) {
		goto o
	}
	R = q
p:
	m.StepsLeft = b - 1
	r = Fn3029(m, ai, c, R)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if r <= 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	at = *(*int32)(unsafe.Add(a, uint32(p-16)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32))(m, as, c, r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	S = aw - r
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = S
	q = S
	y = r + y
	goto n
i:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		f = 0
		g = e
		h = 1
		i = e
		j = e
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if z == 2 {
		goto c
	}
	x = l0 + 80
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aj == 4 {
		goto q
	}
	N = 3
	m.StepsLeft = b - 1
	al = Fn685(m, x, c+1036, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	O = 0
	f = N
	g = O
	h = 9
	i = x
	j = O
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		p = s
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == d {
		p = s
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if W&1 != 0 {
		goto r
	}
	E = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == d)
	if n == d {
		o = F
		goto d
	}
	if n != 0 {
		E = n
		goto s
	}
	o = F
d:
	G = o
t:
	if G == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	p = Z
h:
	H = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 9 {
		goto v
	}
w:
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	if I != 0 {
		goto x
	}
	J = 9
y:
	if I != 0 {
		goto z
	}
	K = 14
A:
	f = 2
	g = K
	h = J
	i = H
	j = e
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, _consts[130]))
	w = ag
	goto k
r:
	A = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if A == 0 {
		goto B
	}
	B = A + 1
	t = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = B - 1
	C = 0
	D = base.B2i32(u != C)
	if u == C {
		o = D
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+t)))
	if Y != d {
		B = u
		t = t + 4
		goto C
	}
	o = D
	goto d
B:
	G = 0
	goto t
v:
	ab = *(*int32)(unsafe.Add(a, _consts[131]))
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ab == ac {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[132]))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad == ae {
		goto g
	}
	m.StepsLeft = b - 1
	Fn667(m, 2, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
x:
	J = 1
	goto y
z:
	K = 0
	goto A
l:
	f = L
	g = 18
	h = 9
	i = k
	j = e
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = ak
	goto c
m:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8398712, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto e
f:
	goto D
o:
	R = Q
	goto p
}
func Fn5222(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, c, A, B, C, D, E, k, e, F, G, d, H, f, g int32
	var I, r, h, J, K, L, N, O, i, P, Q, l, R, s, S, T int32
	var U, V, W, X, Y, Z, t, aa, ab, ac, ad, u, ae, af, ag, ah int32
	var ai, aj, ak, al, am, v, an, ao, ap, aq, ar, as, at, j, au, w int32
	var x, n, o, p, av, aw, q, ax, ay, az, aA int32
	y = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(y)
	B = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	C = Fn698(m, A, 8519183, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	e = k - 12
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 0 {
		goto c
	}
	d = k - 16
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(H)+32))
	m.StepsLeft = b - 1
	g = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	h = g + 16
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, h, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k-8))))
	if O&1 != 0 {
		goto d
	}
e:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5211(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if at == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn4876(m, f, 2, 24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = f << 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	x = j + 16
	n = x
	o = h
	p = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto h
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(w+x))) = uint8(az)
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8398712, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	i = k - 4
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	l = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != Q {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, U, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+32))
	af = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, ad, h, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, h, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if v != 0 {
		goto k
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4827(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto e
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	s = R + l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = S ^ 106
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(T)
	l = l + 1
	goto i
k:
	base.MemoryFill(m, al, int32(0), v)
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>4))+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	q = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax&15)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(n+q))) = uint8(ay)
	n = n + 2
	o = o + q
	p = p - q
	goto g
}
func Fn5268(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, d, h, v, O, i, P, Q, w, x, R, j, y, k, S int32
	var T, z, U, V, l, W, A, B, X, Y, Z, n, aa, o, C, D int32
	var ab, ac, f, E, c, p, ad, F, G, ae, af, ag, ah, ai, g, aj int32
	var H, I, J, q, r, s, t, ak int32
	var K, L, al, am, an, ao, ap, u int64
	_, _ = ad, af
	e = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-4) <= 4294967292 {
		goto g
	}
	i = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 6 {
		goto h
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn678(m, i, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		j = x
		goto d
	}
	q = 9
	r = i
	s = w
	t = 4
e:
	m.StepsLeft = b - 1
	Fn661(m, q, s, 0, t, r)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	v = 1
	m.StepsLeft = b - 1
	Fn660(m, v, 3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		q = v
		r = e
		s = e
		t = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if h == 1 {
		o = e
		goto c
	}
	k = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto i
	}
	z = 2
	m.StepsLeft = b - 1
	U = Fn685(m, k, d+12, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		I = k
		J = z
		goto f
	}
j:
	if h != 3 {
		o = e
		goto c
	}
	l = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto k
	}
	B = 3
	m.StepsLeft = b - 1
	X = Fn685(m, l, d+8, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		I = l
		J = B
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = Z
l:
	if n&-1048577 == 0 {
		o = n
		goto c
	}
	m.StepsLeft = b - 1
	Fn668(m, 3, 8571118, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Q
	goto d
f:
	q = 9
	r = I
	s = J
	t = 0
	goto e
c:
	if y == 0 {
		goto m
	}
	L = 0
	*(*int64)(unsafe.Add(a, _consts[134])) = L
	C = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = C
	*(*int64)(unsafe.Add(a, _consts[136])) = L
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D <= C {
		goto n
	}
	ac = m.G0
	f = ac - 144
	m.G0 = f
	E = 16
	c = f + E
	p = j + E
	ad = 10414872
	F = 0
	base.MemoryFill(m, c, F, int32(128))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + y
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	al = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = al
	am = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = am
	an = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = ao
	m.StepsLeft = b - 1
	G = Fn5249(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G != 0 {
		goto o
	}
p:
	m.G0 = f + 144
	if G != 0 {
		goto q
	}
	H = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	n = A
	goto l
m:
	K = 0
	*(*int64)(unsafe.Add(a, _consts[141])) = K
	*(*int32)(unsafe.Add(a, _consts[135])) = 4
	*(*int64)(unsafe.Add(a, _consts[142])) = K
	*(*int32)(unsafe.Add(a, _consts[143])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
o:
	af = 11297216
	ag = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, _consts[135])) = ag
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, _consts[134])) = ap
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = ai
	u = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(g) < uint32(ah)) {
		*(*int64)(unsafe.Add(a, _consts[136])) = u
		goto p
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	g = g + 1
	u = u + base.I64_extend_i32_u(base.B2i32(-65 < aj))
	goto s
q:
	H = 2
	goto r
}
func Fn5412(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, e, p, q, r, L, h, N, s, t, u, v, O, w, x, P int32
	var i, j, Q, y, z, R, A, B, C, D, S, c, d, T, f, U int32
	var V, E, W, F, X, Y, Z, G, aa, k, l, H, n, ab, ac, ad int32
	var ae, af, I, g, ag, ah, J, o int32
	_ = ae
	K = m.G0
	e = K - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != 0 {
		goto g
	}
	w = 1
	if p != w {
		goto h
	}
	j = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch Q - 6 {
	case 0:
		goto i
	default:
	case 2:
		goto d
	}
	y = 1
	m.StepsLeft = b - 1
	z = Fn678(m, j, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z != 0 {
		G = z
		goto e
	}
	A = y
	B = j
	C = 9
	D = 34
j:
	m.StepsLeft = b - 1
	Fn661(m, C, A, 0, D, B)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(o-8))) = 0
	goto b
f:
	m.StepsLeft = b - 1
	n = Fn3112(m, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	J = 262
m:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(k-16))) = n
	o = k
	goto c
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = aa
	l = G
	H = l0 + 16
	goto f
i:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	G = Z
	goto e
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if U&64 != 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	E = 262
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c-16))) = W
	if l1 == 0 {
		o = c
		goto c
	}
	F = c - 32
	m.StepsLeft = b - 1
	Fn4547(m, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	o = c
	goto c
g:
	q = 1
	if p != q {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto d
	}
	s = 1
	t = l0 + 48
	u = 9
	v = 18
r:
	m.StepsLeft = b - 1
	Fn661(m, u, s, 0, v, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
q:
	r = 1
	m.StepsLeft = b - 1
	Fn660(m, r, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		h = 0
		s = h
		t = h
		u = q
		v = h
		goto r
	}
a:
	m.StepsLeft = b
	return
h:
	x = 1
	m.StepsLeft = b - 1
	Fn660(m, x, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	A = i
	B = i
	C = w
	D = i
	goto j
n:
	k = c
	l = 0
	H = l0 + 16
	goto f
o:
	E = 6
	goto p
k:
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	ad = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	ae = Fn519(m, ad, -1, 8400389, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
l:
	J = 6
	goto m
}
func Fn5509(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, f, F, ab, ac, G, ad, H, ae, I, af, o, g, h, d int32
	var ag, p, i, ah, J, K, q, r, L, N, ai, aj, O, j, P, k int32
	var Q, ak, al, s, R, am, t, u, v, w, x, an, y, c, ao, ap int32
	var aq, ar, S, l, as, at, T, au, U, av, z, A, aw, ax, ay, az int32
	var B, aA, V, aB, aC, W, X, e, aD, aE, n, C, aF, Y, aG, aH int32
	var aI, Z, aJ, aa, aK int32
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if f == D {
		goto h
	}
	H = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != H {
		goto i
	}
	g = l0 + 48
	h = E - 12
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 8 {
		goto j
	}
	s = d
k:
	R = 1
	if s == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = am + 16
	u = 3
	v = R
	w = g
	x = 0
e:
	m.StepsLeft = b - 1
	Fn661(m, u, v, t, x, w)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	if F != 0 {
		goto m
	}
n:
	G = 0
	m.StepsLeft = b - 1
	Fn4371(m, G, 8410174, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.StepsLeft = b
	return
m:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = *(*int32)(unsafe.Add(a, _consts[144]))
	if ab == ac {
		goto a
	}
	goto n
b:
	m.StepsLeft = b
	return
c:
	c = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao&-1073741824 == 1073741824 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at == T {
		z = l
		goto f
	}
	if l != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	U = Fn4404(m, T+88, as)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	z = av
f:
	A = z
t:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	ay = Fn5507(m, A, aw, ax, c, 8452227)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == -1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+19)))
	if aA&2 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)+176))
	if V == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+V)))
	W = aC
u:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	e = c + X
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aD&4 == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	n = aE + (X-32)&-16
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if Y&65280 != 0 {
		goto v
	}
w:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= aI {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn4273(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	aa = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(Z)+44)) = aa
	if base.B2i32(aa == 0) == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4281(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
i:
	I = 1
	m.StepsLeft = b - 1
	Fn660(m, I, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	o = 0
	t = o
	u = H
	v = o
	w = D
	x = o
	goto e
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		y = p
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if i == d {
		y = p
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ah&1 != 0 {
		goto x
	}
	O = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(j == d)
	if j == d {
		k = P
		goto d
	}
	if j != 0 {
		O = j
		goto y
	}
	k = P
d:
	Q = k
z:
	if Q != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	s = al
	goto k
x:
	J = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if J == 0 {
		goto B
	}
	K = J + 1
	q = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = K - 1
	L = 0
	N = base.B2i32(r != L)
	if r == L {
		k = N
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+q)))
	if aj != d {
		K = r
		q = q + 4
		goto C
	}
	k = N
	goto d
B:
	Q = 0
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ak
	goto c
l:
	t = 0
	u = 9
	v = R
	w = g
	x = 18
	goto e
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ap&64 != 0 {
		goto D
	}
	S = c
E:
	c = S
	goto o
D:
	m.StepsLeft = b - 1
	aq = Fn4273(m, c)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	S = ar
	goto E
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if au&4 != 0 {
		z = l
		goto f
	}
	goto r
s:
	A = 0
	goto t
g:
	W = B + 32
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aG + 1
	goto w
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, u, d, L, N, v, w, x, O, y, P, Q, R, S, z int32
	var f, A, T, U, p, q, V, B, r, C, j, k, W, D, X, Y int32
	var E, s, F, t, h, Z, i, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, l, am, an, ao, G, ap, H, aq, I, J, n, ar, as int32
	var o, at, au, av, aw, ax, ay, az, g, aA, e int32
	_ = T
	K = m.G0
	c = K - 128
	m.G0 = c
	u = 11295328
	m.StepsLeft = b - 1
	d = Fn5601(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l2 == 0 {
		e = u
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	v = 0
	if base.B2i32(N == v)|base.B2i32(d == v) != 0 {
		e = u
		goto b
	}
	w = 1
	x = l3 - w
	if uint32(w) < uint32(x) {
		goto h
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if O == 0 {
		goto h
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4371(m, y, 8503093, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 11295344
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Q = Fn5602(m, c+116, l0, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if f != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+120))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if am&4 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = H + (aq|l)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto e
	}
	n = J + H
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l == ar {
		goto r
	}
s:
	I = n + 12
	goto q
n:
	m.StepsLeft = b - 1
	Fn4372(m, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(x) < 2 {
		goto t
	}
	z = 11295328
u:
	e = z
	goto b
t:
	z = 11295344
	goto u
c:
	m.StepsLeft = b - 1
	Fn5603(m, c+116)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = g
	goto b
d:
	g = 11295328
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto v
	}
	p = A
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(q+(V|p)<<2)))
	if B == -1 {
		goto i
	}
	r = B + q
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C == f {
		t = r
		goto j
	}
	j = r
	k = C
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(W != p) != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != X {
		goto k
	}
	m.StepsLeft = b - 1
	Y = Fn6380(m, k+16, f+16, D)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		t = j
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == -1 {
		goto i
	}
	s = E + q
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if F != f {
		j = s
		k = F
		goto x
	}
	t = s
j:
	h = t
y:
	if h != 0 {
		goto z
	}
	switch l3 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	case 3, 5:
		goto d
	default:
		g = 0
		goto c
	}
v:
	m.StepsLeft = b - 1
	T = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = U
	goto w
i:
	h = 0
	goto y
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Z != 12 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa != 0 {
		g = i
		goto c
	}
	switch l3 {
	case 0:
		goto C
	case 1:
	case 2:
		goto D
	case 3, 5:
		goto d
	default:
		g = i
		goto c
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	g = i
	goto c
D:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8575731, c+80)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto E
C:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8575731, c - -64)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	ak = Fn4437(m, d, aj, c+96)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = ak
	goto c
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8575731, c+48)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8575731, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
F:
	if o != 0 {
		e = o
		goto b
	}
	switch l3 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	case 3, 5:
		goto f
	default:
		e = 0
		goto b
	}
g:
	goto F
e:
	o = 0
	goto g
p:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(an) <= uint32(l) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = ao + l<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ap != 0 {
		o = G
		goto g
	}
	goto e
r:
	as = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if as == 0 {
		o = n
		goto g
	}
	goto s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	ay = Fn4453(m, d, ax, c+96)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto b
H:
	av = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8516351, c+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
f:
	e = 11295328
	goto b
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8516351, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5965(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aF, d, ac, ad, aG, ae, k, e, aH, H, l, aI, af, ag, I int32
	var J, ah, ai, aJ, aK, aj, n, ak, o, al, aL, p, K, aM, aN, L int32
	var am, aO, an, ao, aP, aQ, q, r, s, t, u, aR, aS, v, N, ap int32
	var aT, aq, aU, ar, as, at, aV, c, au, av, aw, w, ax, x, aW, O int32
	var y, aX, aY, P, z, aZ, a0, A, Q, f, R, a1, ay, B, S, a2 int32
	var a3, C, T, a4, a5, D, az, E, aA, aB, a6, a7, a8, a9, ba, bb int32
	var g, h, U, bc, aC, F, V, bd, be, G, W, bf, bg, i, X, Y int32
	var aD, bh, bi, Z, aa, aE, bj, bk, ab, bl, bm, bn, bo, bp int32
	_, _, _ = ba, bl, bo
	j = 0
	aF = m.G0
	d = aF - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ac-3) <= 4294967293 {
		goto u
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aH == 8 {
		goto v
	}
	L = e
w:
	am = 1
	if L == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = 3
	r = k
	s = am
	t = aO + 16
	u = 0
c:
	m.StepsLeft = b - 1
	Fn661(m, q, s, t, u, r)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
i:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bo = Fn5933(m, bn+-64, p, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	w = au - 16
	ax = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW&4 != 0 {
		goto y
	}
	P = 8
	z = ax
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == x {
		A = x
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+P))))
	if a0 != 0 {
		goto A
	}
	P = P + 24
	z = z + 1
	goto z
k:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = at
	au = as
	av = aV
	aw = 4
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = ar
	at = ar + -64
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = N + -64
	if v == 0 {
		as = N
		at = ap
		goto k
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aT&64 != 0 {
		goto C
	}
	aq = 262
D:
	c = ap
	au = N
	av = v
	aw = aq
	goto j
E:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = aS
	goto l
u:
	ad = 1
	m.StepsLeft = b - 1
	Fn660(m, ad, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		ae = 0
		q = ad
		r = j
		s = ae
		t = j
		u = ae
		goto c
	}
a:
	m.StepsLeft = b
	return
F:
	ao = 2
	m.StepsLeft = b - 1
	aP = Fn692(m, K, d+12, d+8, ao)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto E
	}
	q = 9
	r = K
	s = ao
	t = j
	u = 29
	goto c
G:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	v = an
	goto l
v:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		p = H
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if l == e {
		p = H
		goto m
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aI&1 != 0 {
		goto H
	}
	aj = l
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(n == e)
	if n == e {
		o = ak
		goto e
	}
	if n != 0 {
		aj = n
		goto I
	}
	o = ak
e:
	al = o
J:
	if al == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	p = aL
m:
	if ac == 1 {
		goto i
	}
	K = l0 - -64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aM - 1 {
	case 0:
		goto i
	default:
		goto F
	case 3:
		goto B
	case 5:
		goto G
	}
K:
	aN = *(*int32)(unsafe.Add(a, _consts[145]))
	L = aN
	goto w
H:
	af = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if af == 0 {
		goto L
	}
	ag = af + 1
	I = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = ag - 1
	ah = 0
	ai = base.B2i32(J != ah)
	if J == ah {
		o = ai
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+288))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+I)))
	if aK != e {
		ag = J
		I = I + 4
		goto M
	}
	o = ai
	goto e
L:
	al = 0
	goto J
x:
	q = 9
	r = k
	s = am
	t = j
	u = 18
	goto c
C:
	aq = 6
	goto D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(f) < uint32(Q) {
		goto N
	}
	R = f
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = a1 & 4
	if ay != 0 {
		goto P
	}
	C = f
	T = f*24 + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == R {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+T))))
	if a5 != 0 {
		D = C
		goto o
	}
	C = C + 1
	T = T + 24
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(w))) = A
	goto n
y:
	O = 8
	y = ax
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == x {
		A = x
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+O))))
	if aY == 0 {
		O = O + 16
		y = y + 1
		goto R
	}
	A = y
	goto b
A:
	A = z
	goto b
S:
	m.StepsLeft = b - 1
	bl = Fn5933(m, c, p, d+16)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
g:
	if E != 0 {
		goto T
	}
	goto S
N:
	R = Q
	goto O
f:
	E = 0
	goto g
o:
	if uint32(Q) <= uint32(D) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ay != 0 {
		goto U
	}
	E = az + D*24
	goto g
P:
	B = f
	S = f<<4 | 8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == R {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+S))))
	if a3 != 0 {
		D = B
		goto o
	}
	B = B + 1
	S = S + 16
	goto V
U:
	E = az + D<<4
	goto g
T:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if aA != a6 {
		goto p
	}
	if 4 <= uint32(aA) {
		goto W
	}
X:
	a9 = *(*int32)(unsafe.Add(a, _consts[146]))
	m.StepsLeft = b - 1
	ba = Fn498(m, a9, 8436710, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto d
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(h) < uint32(g) {
		goto Y
	}
	U = h
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = bc & 4
	if aC != 0 {
		goto aa
	}
	G = h
	W = h*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == U {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+W))))
	if bg != 0 {
		i = G
		goto q
	}
	G = G + 1
	W = W + 24
	goto ab
W:
	m.StepsLeft = b - 1
	a7 = Fn4607(m, d+16, aB+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto p
	}
	goto X
r:
	goto n
Y:
	U = g
	goto Z
h:
	goto r
q:
	if uint32(g) <= uint32(i) {
		goto h
	}
	if aC != 0 {
		goto ac
	}
	Z = i
	aa = i*24 + 32
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == g-1 {
		goto s
	}
	aE = Z + 1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+aa))))
	if bk == 0 {
		Z = aE
		aa = aa + 24
		goto ad
	}
	ab = aE
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	goto r
aa:
	F = h
	V = h<<4 | 8
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == U {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+V))))
	if be != 0 {
		i = F
		goto q
	}
	F = F + 1
	V = V + 16
	goto ae
s:
	ab = g
	goto t
ac:
	X = i
	Y = i<<4 + 24
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == g-1 {
		goto s
	}
	aD = X + 1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+Y))))
	if bi == 0 {
		X = aD
		Y = Y + 16
		goto af
	}
	ab = aD
	goto t
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, e, D, E, F, G, q, H, r, I, J, c, f, k, l int32
	var s, t, g, K, u, L, N, O, v, P, Q, h, w, x, R, S int32
	var T, y, n, i, j, U, z, V, A, W, B, d, o int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		o = -1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C | 2
	if l1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = H - q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = I + J*r
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(int32(uint32(p-1)>>(uint(q)%32))) <= uint32(f) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	t = f << (uint(s) % 32)
	g = t | s
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != K {
		goto g
	}
	h = g
	w = k
	x = l
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, x+h*w, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if 0 <= S {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = y + n*h
	j = y + f*n
	if n == 32 {
		goto i
	}
j:
	af = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ag
	f = h
	goto f
a:
	m.StepsLeft = b
	return o
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 32 {
		ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = ac
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	goto c
b:
	m.StepsLeft = b
	return 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = U & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	V = *(*int32)(unsafe.Add(a, _consts[19]))
	if V != 0 {
		goto l
	}
m:
	A = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = W + B*f
	if d == c {
		o = A
		goto a
	}
	if B == 32 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	o = A
	goto a
d:
	goto k
g:
	u = t + 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l+k*u, l+g*k, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 < N {
		goto o
	}
	v = g
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = v
	w = Q
	x = P
	goto h
o:
	v = u
	goto p
i:
	ad = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ae
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z | 1
	goto m
n:
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	m.StepsLeft = b
	return 0
}
func Fn6164(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a5, c, y, a6, g, ad, a7, a8, r, ae, z, L, a9, A, af, ag int32
	var ba, ah, ai, aj, bb, bc, B, bd, h, ak, be, bf, s, al, C, N int32
	var bg, D, am, an, bh, ao, ap, aq, bi, bj, E, bk, i, ar, bl, bm int32
	var t, as, F, O, bn, G, at, au, bo, av, bp, bq, br, u, bs, aw int32
	var ax, bt, n, j, bu, d, bv, P, bw, ay, az, k, v, aA, aB, o int32
	var H, Q, aC, bx, aD, aE, aF, R, I, by, bz, bA, e, S, bB, T int32
	var bC, aG, aH, l, w, aI, aJ, p, J, U, aK, bD, aL, aM, aN, V int32
	var K, bE, bF, bG, f, W, bH, bI, bJ, bK, X, bL, Y, bM, Z, bN int32
	var aa, q, aO, aP, aQ, aR, ab, aS, aT, aU, ac, aV, aW, bO, x, aX int32
	var bP, aY, aZ, bQ, bR, a0, a1, bS, bT, bU, bV int32
	var a2, bW, bX, a3, bY, bZ, b0, a4 int64
	_, _, _ = bs, bQ, bS
	a5 = m.G0
	c = a5 - 4288
	m.G0 = c
	switch l0 - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	case 5:
		goto y
	}
d:
	m.G0 = c + 4288
	m.StepsLeft = a
	return
y:
	br = m.G0
	u = br - 16
	m.G0 = u
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 0
	a2 = 1000000000
	m.StepsLeft = a - 1
	bs = Fn6234(m, 0, a2, u+8)
	b = m.M
	a = m.StepsLeft
	bW = *(*int64)(unsafe.Add(b, uint32(u)+8))
	bX = base.I64_div_u_s(bW, a2)
	if c+4232 != 0 {
		goto z
	}
A:
	m.G0 = u + 16
	aw = c + 4240
	a3 = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[147])))
	if 18310926899920143615 <= uint64(a3-67908586878892801) {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, _consts[14])) = 61
	n = 0
D:
	j = c + 4176
	bu = m.G0
	d = bu - 32
	m.G0 = d
	bv = *(*int32)(unsafe.Add(b, uint32(n)+24))
	P = bv + 131072
	if P == 14 {
		goto E
	}
	az = 65535
	k = P & az
	v = P >> 16
	if base.B2i32(k != az)|base.B2i32(5 < v) == 0 {
		goto F
	}
	o = 8593637
	switch v - 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		e = o
	case 3:
		goto I
	case 4:
		goto J
	}
b:
	S = e
o:
	bB = *(*int32)(unsafe.Add(b, uint32(n)+16))
	T = bB + 131086
	if T == 14 {
		goto K
	}
	aH = 65535
	l = T & aH
	w = T >> 16
	if base.B2i32(l != aH)|base.B2i32(5 < w) == 0 {
		goto L
	}
	p = 8593637
	switch w - 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		f = p
	case 3:
		goto O
	case 4:
		goto P
	}
c:
	W = f
p:
	bZ = *(*int64)(unsafe.Add(b, uint32(n)+8))
	b0 = *(*int64)(unsafe.Add(b, uint32(n)))
	bH = *(*int32)(unsafe.Add(b, uint32(n)+20))
	*(*int32)(unsafe.Add(b, uint32(d+24))) = bH + 1900
	a4 = 32
	*(*int64)(unsafe.Add(b, uint32(d+16))) = base.I64_rotl(b0, a4)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(b, uint32(d))) = S
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = base.I64_rotl(bZ, a4)
	m.StepsLeft = a - 1
	bI = Fn6362(m, j, 26, 8584126, d)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 26 <= bI {
		goto Q
	}
	m.G0 = d + 32
	if j != 0 {
		goto R
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[148]))
	if a0 != 0 {
		goto S
	}
	a1 = 8566904
T:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = a1
	m.StepsLeft = a - 1
	bS = Fn864(m, c+80, 4096, 8592860, c+48)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
U:
	bU = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	Fn6355(m, c+80, bU)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
x:
	m.StepsLeft = a - 1
	E = Fn4881(m, l1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if E == 0 {
		goto V
	}
	i = E
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ar != 58 {
		goto X
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bl != 47 {
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(i)+2)))
	if bm != 47 {
		goto g
	}
	t = i + 3
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if as == 0 {
		goto h
	}
	if as == 64 {
		goto Z
	}
	t = t + 1
	goto Y
w:
	m.StepsLeft = a - 1
	B = Fn4881(m, l1)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if B == 0 {
		goto aa
	}
	h = B
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ak != 58 {
		goto ac
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if be != 47 {
		goto i
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(h)+2)))
	if bf != 47 {
		goto i
	}
	s = h + 3
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if al == 0 {
		goto j
	}
	if al == 64 {
		goto ae
	}
	s = s + 1
	goto ad
v:
	m.StepsLeft = a - 1
	y = Fn4881(m, l1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if y == 0 {
		goto af
	}
	g = y
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ad != 58 {
		goto ah
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if a7 != 47 {
		goto k
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if a8 != 47 {
		goto k
	}
	r = g + 3
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ae == 0 {
		goto l
	}
	if ae == 64 {
		goto aj
	}
	r = r + 1
	goto ai
a:
	m.StepsLeft = a
	return
q:
	*(*int32)(unsafe.Add(b, uint32(c))) = ah
	ai = *(*int32)(unsafe.Add(b, _consts[150]))
	if ai != 0 {
		goto ak
	}
	aj = 8593637
al:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aj
	m.StepsLeft = a - 1
	Fn6150(m, 8491895, 2, 8573061, c)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, y)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
af:
	ah = 8593637
	goto q
k:
	g = g + 1
	goto ag
l:
	ah = y
	goto q
ah:
	if ad == 0 {
		goto l
	}
	goto k
aj:
	z = 3
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = g + z
	if base.B2i32(uint32(L) < uint32(r))&base.B2i32(uint32(z-3) <= 2) != 0 {
		goto an
	}
	A = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = A + L
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(A+r))))
	if ag != 0 {
		goto ap
	}
	ba = 0
	*(*uint8)(unsafe.Add(b, uint32(af))) = uint8(ba)
	goto l
an:
	a9 = 46
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a9)
	z = z + 1
	goto am
ap:
	*(*uint8)(unsafe.Add(b, uint32(af))) = uint8(ag)
	A = A + 1
	goto ao
ak:
	aj = ai
	goto al
r:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = ao
	ap = *(*int32)(unsafe.Add(b, _consts[150]))
	if ap != 0 {
		goto aq
	}
	aq = 8593637
ar:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = aq
	m.StepsLeft = a - 1
	Fn4371(m, 0, 8573115, c+16)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, B)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
aa:
	ao = 8593637
	goto r
i:
	h = h + 1
	goto ab
j:
	ao = B
	goto r
ac:
	if ak == 0 {
		goto j
	}
	goto i
ae:
	C = 3
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = h + C
	if base.B2i32(uint32(N) < uint32(s))&base.B2i32(uint32(C-3) <= 2) != 0 {
		goto at
	}
	D = 0
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = D + N
	an = int32(*(*uint8)(unsafe.Add(b, uint32(D+s))))
	if an != 0 {
		goto av
	}
	bh = 0
	*(*uint8)(unsafe.Add(b, uint32(am))) = uint8(bh)
	goto j
at:
	bg = 46
	*(*uint8)(unsafe.Add(b, uint32(N))) = uint8(bg)
	C = C + 1
	goto as
av:
	*(*uint8)(unsafe.Add(b, uint32(am))) = uint8(an)
	D = D + 1
	goto au
aq:
	aq = ap
	goto ar
s:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = av
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8470376, c+32)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, E)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
V:
	av = 8593637
	goto s
g:
	i = i + 1
	goto W
h:
	av = E
	goto s
X:
	if ar == 0 {
		goto h
	}
	goto g
Z:
	F = 3
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = i + F
	if base.B2i32(uint32(O) < uint32(t))&base.B2i32(uint32(F-3) <= 2) != 0 {
		goto ax
	}
	G = 0
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = G + O
	au = int32(*(*uint8)(unsafe.Add(b, uint32(G+t))))
	if au != 0 {
		goto az
	}
	bo = 0
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(bo)
	goto h
ax:
	bn = 46
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(bn)
	F = F + 1
	goto aw
az:
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(au)
	G = G + 1
	goto ay
z:
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[147]))) = bX
	goto A
B:
	ax = 0
	m.StepsLeft = a - 1
	Fn6278(m, c+4272, c+4276, ax, c+4280)
	b = m.M
	a = m.StepsLeft
	bY = int64(*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[151]))))
	m.StepsLeft = a - 1
	bt = Fn6277(m, a3+bY, aw)
	b = m.M
	a = m.StepsLeft
	if ax <= bt {
		n = aw
		goto D
	}
	goto C
E:
	bw = *(*int32)(unsafe.Add(b, _consts[152]))
	if bw != 0 {
		goto aA
	}
	ay = 8537784
aB:
	S = ay
	goto o
aA:
	ay = 8559568
	goto aB
F:
	aA = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[152])))
	if aA != 0 {
		goto aC
	}
	aB = 8542104
aD:
	S = aB
	goto o
aC:
	aB = aA + 8
	goto aD
t:
	by = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if by == 0 {
		e = I
		goto b
	}
	bz = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[152])))
	m.StepsLeft = a - 1
	bA = Fn6301(m, I, bz)
	b = m.M
	a = m.StepsLeft
	e = bA
	goto b
m:
	if k != 0 {
		goto aE
	}
	R = H
aF:
	if v == 1 {
		e = R
		goto b
	}
	I = R
	goto t
J:
	if 3 < uint32(k) {
		e = o
		goto b
	}
	H = 10456016
	goto m
I:
	if k == 0 {
		I = o
		goto t
	}
	e = o
	goto b
H:
	if 49 < uint32(k) {
		e = o
		goto b
	}
	H = 10455696
	goto m
G:
	if 1 < uint32(k) {
		e = o
		goto b
	}
	H = 10455680
	goto m
aE:
	Q = H
	aC = k
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bx = Fn6393(m, Q)
	b = m.M
	a = m.StepsLeft
	aD = 1
	aE = bx + Q + aD
	aF = aC - aD
	if aF != 0 {
		Q = aE
		aC = aF
		goto aG
	}
	R = aE
	goto aF
K:
	bC = *(*int32)(unsafe.Add(b, _consts[152]))
	if bC != 0 {
		goto aH
	}
	aG = 8537784
aI:
	W = aG
	goto p
aH:
	aG = 8559568
	goto aI
L:
	aI = *(*int32)(unsafe.Add(b, uint32(w<<2)+uint32(_consts[152])))
	if aI != 0 {
		goto aJ
	}
	aJ = 8542104
aK:
	W = aJ
	goto p
aJ:
	aJ = aI + 8
	goto aK
u:
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bE == 0 {
		f = K
		goto c
	}
	bF = *(*int32)(unsafe.Add(b, uint32(w<<2)+uint32(_consts[152])))
	m.StepsLeft = a - 1
	bG = Fn6301(m, K, bF)
	b = m.M
	a = m.StepsLeft
	f = bG
	goto c
n:
	if l != 0 {
		goto aL
	}
	V = J
aM:
	if w == 1 {
		f = V
		goto c
	}
	K = V
	goto u
P:
	if 3 < uint32(l) {
		f = p
		goto c
	}
	J = 10456016
	goto n
O:
	if l == 0 {
		K = p
		goto u
	}
	f = p
	goto c
N:
	if 49 < uint32(l) {
		f = p
		goto c
	}
	J = 10455696
	goto n
M:
	if 1 < uint32(l) {
		f = p
		goto c
	}
	J = 10455680
	goto n
aL:
	U = J
	aK = l
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bD = Fn6393(m, U)
	b = m.M
	a = m.StepsLeft
	aL = 1
	aM = bD + U + aL
	aN = aK - aL
	if aN != 0 {
		U = aM
		aK = aN
		goto aN
	}
	V = aM
	goto aM
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if j&3 == 0 {
		q = j
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[153]))))
	if bK == 0 {
		goto aO
	}
	X = c + 4177
	if X&3 == 0 {
		q = X
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[154]))))
	if bL == 0 {
		x = X
		goto f
	}
	Y = c + 4178
	if Y&3 == 0 {
		q = Y
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[155]))))
	if bM == 0 {
		x = Y
		goto f
	}
	Z = c + 4179
	if Z&3 == 0 {
		q = Z
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[156]))))
	if bN == 0 {
		x = Z
		goto f
	}
	aa = c + 4180
	if aa&3 != 0 {
		x = aa
		goto f
	}
	q = aa
e:
	aO = q - 5
	aP = q - 4
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = 4
	aR = aO + aQ
	ab = aP + aQ
	aS = *(*int32)(unsafe.Add(b, uint32(ab)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = ab
		goto aP
	}
	aU = aR
	ac = ab
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 1
	aW = aU + aV
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bO != 0 {
		aU = aW
		ac = ac + aV
		goto aQ
	}
	x = aW
f:
	aX = x - j
aR:
	bP = 0
	*(*uint8)(unsafe.Add(b, uint32(aX+j-1))) = uint8(bP)
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = j
	aY = *(*int32)(unsafe.Add(b, _consts[148]))
	if aY != 0 {
		goto aS
	}
	aZ = 8566904
aT:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = aZ
	m.StepsLeft = a - 1
	bQ = Fn864(m, c+80, 4096, 8592839, c - -64)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto U
aO:
	aX = 0
	goto aR
aS:
	aZ = aY
	goto aT
S:
	a1 = a0
	goto T
}
func Fn6248(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, ak, r, h, al, i, am, j, an, D, k, ao, s, e, E int32
	var F, G, H, t, I, J, K, u, L, N, ap, g, O, aq, P, Q int32
	var R, v, S, T, U, w, V, x, W, y, X, Y, d, f, l, Z int32
	var aa, ab, z, ac, ad, A, n, ae, B, o, p, C, af, ag, ah, ai int32
	var aj int32
	c = *(*int32)(unsafe.Add(b, _consts[157]))
	if l0 == 0 {
		goto f
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if al == 0 {
		goto g
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if am == 0 {
		g = i
		goto c
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if an == 0 {
		g = j
		goto c
	}
	D = 3
	k = c + D
	if k&D == 0 {
		e = k
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ao == 0 {
		g = k
		goto c
	}
	s = c + 4
	if s&3 != 0 {
		g = s
		goto c
	}
	e = s
b:
	E = e - 5
	F = e - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 4
	H = E + G
	t = F + G
	I = *(*int32)(unsafe.Add(b, uint32(t)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = t
		goto h
	}
	K = H
	u = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 1
	N = K + L
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ap != 0 {
		K = N
		u = u + L
		goto i
	}
	g = N
c:
	O = g - c
j:
	if 4096 < uint32(O+1) {
		goto k
	}
	if (c^l0)&3 != 0 {
		goto l
	}
	if c&3 == 0 {
		d = c
		f = l0
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(P)
	if P == 0 {
		goto a
	}
	Q = 1
	R = l0 + Q
	v = c + Q
	if v&3 == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	if S == 0 {
		goto a
	}
	T = 2
	U = l0 + T
	w = c + T
	if w&3 == 0 {
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	*(*uint8)(unsafe.Add(b, uint32(U))) = uint8(V)
	if V == 0 {
		goto a
	}
	x = 3
	W = l0 + x
	y = c + x
	if y&x == 0 {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(X)
	if X == 0 {
		goto a
	}
	Y = 4
	d = c + Y
	f = l0 + Y
d:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	Z = -2139062144
	if (16843008-l|l)&Z != Z {
		B = d
		o = l
		p = f
		goto e
	}
	aa = d
	ab = l
	z = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(z))) = ab
	ac = 4
	ad = z + ac
	A = aa + ac
	n = *(*int32)(unsafe.Add(b, uint32(A)))
	ae = -2139062144
	if (16843008-n|n)&ae == ae {
		aa = A
		ab = n
		z = ad
		goto p
	}
	B = A
	o = n
	p = ad
e:
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(o)
	if o&255 == 0 {
		goto a
	}
	C = B + 1
	af = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 1
	ah = af + ag
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	*(*uint8)(unsafe.Add(b, uint32(ah))) = uint8(ai)
	if ai != 0 {
		C = C + ag
		af = ah
		goto q
	}
a:
	aj = l0
r:
	m.StepsLeft = a
	return aj
f:
	q = 0
	m.StepsLeft = a - 1
	ak = Fn6393(m, c)
	b = m.M
	a = m.StepsLeft
	r = ak + 1
	m.StepsLeft = a - 1
	h = Fn6404(m, r)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(h == q)|base.B2i32(r == q) == q {
		goto s
	}
t:
	if h != 0 {
		aj = h
		goto r
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = 48
	m.StepsLeft = a
	return 0
s:
	base.MemoryCopy(m, h, c, r)
	goto t
g:
	O = 0
	goto j
k:
	*(*int32)(unsafe.Add(b, _consts[14])) = 68
	m.StepsLeft = a
	return 0
l:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = c
	o = aq
	p = l0
	goto e
m:
	d = v
	f = R
	goto d
n:
	d = w
	f = U
	goto d
o:
	d = y
	f = W
	goto d
}
func Fn6255(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, bf, bg, l, X, r, Y, Z, G, aa, ab, ac, s, ad, ae int64
	var af, ag, ah, ai, bh, aj, ak, al, bi, bj, H, am, I, J, an, ao int64
	var ap, aq, n, o, ar, t, as, at, K, au, av, aw, u, ax, ay, az int64
	var aA, aB, aC, bk, aD, aE, aF, bl, bm, L, aG, N, O, aH, aI, aJ int64
	var aK, v, w int64
	var bn, f, aL, aM, d, j, aN, x, c, P, y, aO, aP, aQ, bo, g int32
	var Q, aR, bp, z, bq, aS, aT, aU, br, p, R, A, aV, aW, bs, h int32
	var S, aX, bt, B, bu, aY, aZ, a0, bv, C, bw, D, bx, E, by, a1 int32
	var F, bz, T, k, a2, a3, a4, a5, U, a6, a7, a8, V, a9, ba, bA int32
	var q, bb, bB, bc, e, bd, be int32
	i = 0
	bn = m.G0
	f = bn - 48
	m.G0 = f
	m.StepsLeft = b - 1
	aL = Fn6245(m, l0, f+44, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	aM = -1
	if aL == aM {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, _consts[158]))
	if l1 != 0 {
		goto k
	}
	j = 0
l:
	aN = 0
	x = m.G0
	c = x + -64
	m.G0 = c
	if j == aN {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	switch P + 2 {
	case 0:
		p = aN
		n = i
		goto e
	case 1:
		goto n
	default:
	}
	y = 28
	if 999999999 < uint32(P) {
		e = y
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(j)))
	if l < 0 {
		e = y
		goto a
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aO
	aP = x + -32
	aQ = x + -4
	bo = m.G0
	g = bo - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aO
	if l|int64(-9223372036854775807-1) == 0 {
		goto f
	}
	if uint64(l) < 2 {
		goto g
	}
	Q = 16
	aR = g + Q
	bp = m.G0
	z = bp - Q
	m.G0 = z
	bq = m.G0
	aS = bq - Q
	m.G0 = aS
	X = 3087900671
	r = 3671234140
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(r) {
		goto p
	}
	G = r
q:
	aa = -4 - G*-1266874889709551616
	ab = 4000000000
	ac = base.I64_div_u_s(aa, ab)
	s = ac
	ad = aa - ac*ab
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(s) {
		goto s
	}
	ag = s
t:
	ah = ag + G<<32
	*(*int64)(unsafe.Add(a, uint32(z))) = ah
	ai = 9223372036
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ai
	aT = 16
	m.G0 = aS + aT
	*(*int64)(unsafe.Add(a, uint32(aR))) = ah
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = ai
	m.G0 = z + aT
	bh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ak = 0
	if aj == ak {
		goto u
	}
	aU = base.B2i32(uint64(aj) < uint64(ak))
v:
	if aU != 0 {
		goto f
	}
g:
	al = 0
	m.StepsLeft = b - 1
	Fn6422(m, g, 1000000000, al, l, al)
	a = m.M
	b = m.StepsLeft
	bi = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = bj
	m.G0 = g + 48
	br = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = 0
	am = *(*int64)(unsafe.Add(a, uint32(c)+40))
	I = H - am&1
	if br|base.B2i32(I^am != H)|base.B2i32(I < H) != 0 {
		e = y
		goto a
	}
	J = 0
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ao = an + base.I64_extend_i32_u(P)
	ap = I + base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(an)))
	aq = J - ap&1
	if base.B2i32(aq^ap != J)|base.B2i32(aq < J) != 0 {
		e = y
		goto a
	}
	p = 1
	n = ao
e:
	R = *(*int32)(unsafe.Add(a, uint32(j)+24))
	switch R + 2 {
	case 0:
		C = p
		v = n
		w = i
		goto d
	case 1:
		goto w
	default:
	}
	A = 28
	if 999999999 < uint32(R) {
		e = A
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if o < 0 {
		e = A
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	aW = x + -36
	bs = m.G0
	h = bs - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	if o|int64(-9223372036854775807-1) == 0 {
		goto h
	}
	if uint64(o) < 2 {
		goto i
	}
	S = 16
	aX = h + S
	bt = m.G0
	B = bt - S
	m.G0 = B
	bu = m.G0
	aY = bu - S
	m.G0 = aY
	ar = 3087900671
	t = 3671234140
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(t) {
		goto y
	}
	K = t
z:
	au = -4 - K*-1266874889709551616
	av = 4000000000
	aw = base.I64_div_u_s(au, av)
	u = aw
	ax = au - aw*av
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(u) {
		goto B
	}
	aA = u
C:
	aB = aA + K<<32
	*(*int64)(unsafe.Add(a, uint32(B))) = aB
	aC = 9223372036
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aC
	aZ = 16
	m.G0 = aY + aZ
	*(*int64)(unsafe.Add(a, uint32(aX))) = aB
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = aC
	m.G0 = B + aZ
	bk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aE = 0
	if aD == aE {
		goto D
	}
	a0 = base.B2i32(uint64(aD) < uint64(aE))
E:
	if a0 != 0 {
		goto h
	}
i:
	aF = 0
	m.StepsLeft = b - 1
	Fn6422(m, h, 1000000000, aF, o, aF)
	a = m.M
	b = m.StepsLeft
	bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	m.G0 = h + 48
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = 0
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	N = L - aG&1
	if bv|base.B2i32(N^aG != L)|base.B2i32(N < L) != 0 {
		e = A
		goto a
	}
	O = 0
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	aI = aH + base.I64_extend_i32_u(R)
	aJ = N + base.I64_extend_i32_u(base.B2i32(uint64(aI) < uint64(aH)))
	aK = O - aJ&1
	if base.B2i32(aK^aJ != O)|base.B2i32(aK < O) != 0 {
		e = A
		goto a
	}
	C = p | 4
	v = n
	w = aI
d:
	if d&3 == 0 {
		k = d
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bw == 0 {
		goto F
	}
	D = d + 1
	if D&3 == 0 {
		k = D
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bx == 0 {
		q = D
		goto c
	}
	E = d + 2
	if E&3 == 0 {
		k = E
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if by == 0 {
		q = E
		goto c
	}
	a1 = 3
	F = d + a1
	if F&a1 == 0 {
		k = F
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz == 0 {
		q = F
		goto c
	}
	T = d + 4
	if T&3 != 0 {
		q = T
		goto c
	}
	k = T
b:
	a2 = k - 5
	a3 = k - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 4
	a5 = a2 + a4
	U = a3 + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = -2139062144
	if (16843008-a6|a6)&a7 == a7 {
		a2 = a5
		a3 = U
		goto G
	}
	a8 = a5
	V = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	ba = a8 + a9
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bA != 0 {
		a8 = ba
		V = V + a9
		goto H
	}
	q = ba
c:
	bb = q - d
I:
	m.StepsLeft = b - 1
	bB = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, aL, int32(1), d, bb, v, w, C)
	a = m.M
	b = m.StepsLeft
	bc = bB & 65535
	if bc != 0 {
		e = bc
		goto a
	}
	bd = 0
J:
	m.G0 = c - -64
	be = bd
K:
	m.G0 = f + 48
	m.StepsLeft = b
	return be
j:
	*(*int32)(unsafe.Add(a, _consts[14])) = 44
	be = aM
	goto K
k:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = W
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bg
	j = f + 8
	goto l
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = e
	bd = -1
	goto J
m:
	C = 10
	v = i
	w = i
	goto d
n:
	p = 2
	n = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 1
	goto g
p:
	Y = r - 1
	Z = X + 4000000000
	if uint64(Z) < 4294967296 {
		X = Z
		r = Y
		goto o
	}
	G = Y
	goto q
s:
	ae = s - 1
	af = ad + 4000000000
	if uint64(af) < 4294967296 {
		s = ae
		ad = af
		goto r
	}
	ag = ae
	goto t
u:
	aU = base.B2i32(uint64(bh) < uint64(l))
	goto v
w:
	C = p | 8
	v = n
	w = i
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	goto i
y:
	as = t - 1
	at = ar + 4000000000
	if uint64(at) < 4294967296 {
		ar = at
		t = as
		goto x
	}
	K = as
	goto z
B:
	ay = u - 1
	az = ax + 4000000000
	if uint64(az) < 4294967296 {
		u = ay
		ax = az
		goto A
	}
	aA = ay
	goto C
D:
	a0 = base.B2i32(uint64(bk) < uint64(o))
	goto E
F:
	bb = 0
	goto I
}
func Fn6324(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var v, w, h int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606619468846596096) <= 854320534781951 {
		goto a
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(v-32752) <= 4294934559 {
		goto b
	}
	i = d
c:
	j = i - 4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	H = *(*float64)(unsafe.Add(a, _consts[170]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[175]))
	O = *(*float64)(unsafe.Add(a, _consts[176]))
	P = *(*float64)(unsafe.Add(a, _consts[177]))
	Q = *(*float64)(unsafe.Add(a, _consts[178]))
	R = *(*float64)(unsafe.Add(a, _consts[179]))
	S = *(*float64)(unsafe.Add(a, _consts[180]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[159]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[160]))
	y = *(*float64)(unsafe.Add(a, _consts[161]))
	z = *(*float64)(unsafe.Add(a, _consts[162]))
	A = *(*float64)(unsafe.Add(a, _consts[163]))
	B = *(*float64)(unsafe.Add(a, _consts[164]))
	C = *(*float64)(unsafe.Add(a, _consts[165]))
	D = *(*float64)(unsafe.Add(a, _consts[166]))
	E = *(*float64)(unsafe.Add(a, _consts[167]))
	F = *(*float64)(unsafe.Add(a, _consts[168]))
	G = *(*float64)(unsafe.Add(a, _consts[169]))
	return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		u = l0
		goto d
	}
	w = 32752
	if base.B2i32(v&w != w)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn6419(m *base.Module, l0 int64, l1 int64) float64 {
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
