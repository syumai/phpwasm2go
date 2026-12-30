//go:build !arm64 && !amd64

package p85

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p79"
	"unsafe"
)

func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ai, e, k, I, J, aj, g, ak, al, r, s, am, t, an, l int32
	var u, v, ao, K, w, L, N, ap, aq, n, x, ar, f, y, as, h int32
	var at, au, O, j, c, av, P, Q, R, aw, ax, z, A, ay, S, B int32
	var T, o, p, az, U, aA, aB, V, C, W, D, E, aC, aD, X, aE int32
	var Y, aF, d, aG, aH, aI, aJ, aK, aL, aM, aN, Z, aO, aP, aQ, aa int32
	var aR, ab, aS, ac, aT, q, aU, aV, i, ad, F, aW, aX, G, ae, af int32
	var ag, aY, aZ, ah, a0 int32
	_, _, _ = at, aw, aJ
	H = 0
	ai = m.G0
	e = ai - 32
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto k
	}
l:
	J = k
m:
	aj = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	g = Fn4563(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4571(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = k
	s = H
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	t = Fn5034(m, s)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = k
	u = t
	v = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto q
	}
	K = k + 88
	w = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < w {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4986(m, t)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i = aV
	ad = 0
	F = aU
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aW&4 != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = aX
	ae = i + 24
v:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if base.B2i32(af == 12)|base.B2i32(af == 0) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ag = Fn4594(m, g, G, i)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if aZ == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
e:
	i = ae
	ad = G
	F = F - 1
	goto t
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		J = I
		goto m
	}
	goto l
a:
	m.StepsLeft = b
	return 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = am
	s = s + 4
	goto n
w:
	m.StepsLeft = b
	return g
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	l = ao
	u = u + 4
	v = v + 1
	goto p
s:
	L = w - 1
	N = *(*int32)(unsafe.Add(a, uint32(t+L<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(N)+108))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+104))
	n = aq
	x = ap * 24
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		w = L
		goto r
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if ar == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y&16 != 0 {
		goto b
	}
	if y&512 != 0 {
		goto y
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y&2 == 0 {
		d = h
		goto c
	}
	m.StepsLeft = b - 1
	at = Fn4823(m, h, e+16, e+12, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	j = Fn24556(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn5034(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	P = c + 16
	if j != 0 {
		goto A
	}
B:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(j+P))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == Q {
		goto C
	}
	z = R
D:
	A = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A+(ay|z)<<2)))
	if S == -1 {
		goto f
	}
	B = S + A
	T = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if T == c {
		D = B
		goto g
	}
	o = B
	p = T
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(az != z) != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aA {
		goto h
	}
	m.StepsLeft = b - 1
	aB = Fn24543(m, p+16, c+16, U)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		D = o
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == -1 {
		goto f
	}
	C = V + A
	W = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if W != c {
		o = C
		p = W
		goto E
	}
	D = C
g:
	E = D
F:
	if E == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if aD&1 == 0 {
		goto i
	}
	d = c
c:
	if l1 != 0 {
		goto G
	}
H:
	if l2 == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	m.StepsLeft = b - 1
	aJ = Fn4592(m, g, d, e+16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == aQ {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa&64 != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	ac = 24
	n = n + ac
	x = x - ac
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if as == 0 {
		goto b
	}
	goto z
A:
	base.MemoryCopy(m, P, O, j)
	goto B
i:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X&64 != 0 {
		d = h
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		d = h
		goto c
	}
	if X&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = h
	goto c
C:
	m.StepsLeft = b - 1
	aw = Fn4540(m, c)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = ax
	goto D
f:
	E = 0
	goto F
L:
	m.StepsLeft = b - 1
	Fn24569(m, c)
	a = m.M
	b = m.StepsLeft
	d = h
	goto c
G:
	m.StepsLeft = b - 1
	aG = Fn4449(m, l0, d, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto j
	}
	goto H
M:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aL)+8)))
	if aM == 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Z = Fn4597(m, g, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = l0 + aP
	goto j
I:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aI == 0 {
		goto M
	}
	goto J
N:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN | 32
	goto O
K:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	m.G0 = e + 32
	goto w
u:
	G = ad
	ae = i + 16
	goto v
}
func Fn1592(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, ar, j, J, K, as, y, at, au, L, N, av, c, z, aw, O int32
	var P, ax, Q, R, S, T, U, V, ay, W, A, X, Y, B, d, Z int32
	var aa, ab, p, ac, az, aA, C, q, aB, aC, r, s, aD, ad, aE, ae int32
	var aF, af, D, k, ag, t, E, ah, u, ai, aj, ak, f, g, F, v int32
	var al, am, an, w, G, H, aG, I, ao, e, h, l, i, aH, aI, aJ int32
	var n, aK, ap, aL, o, aM, aq int32
	x = 0
	ar = m.G0
	j = ar - 256
	m.G0 = j
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(J-3) <= 4294967293 {
		goto k
	}
	y = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if at == 6 {
		goto l
	}
	L = 1
	m.StepsLeft = a - 1
	N = Fn710(m, y, L)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N == 0 {
		Q = y
		R = L
		goto m
	}
	c = N
n:
	if J == 1 {
		goto e
	}
	z = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aw == 6 {
		goto o
	}
	O = 2
	m.StepsLeft = a - 1
	P = Fn710(m, z, O)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if P != 0 {
		A = P
		goto f
	}
	Q = z
	R = O
m:
	S = 9
	T = Q
	U = R
	V = 4
p:
	m.StepsLeft = a - 1
	Fn693(m, S, U, 0, V, T)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	m.G0 = j + 256
	m.StepsLeft = a
	return
b:
	i = h - e
	if i == l {
		goto r
	}
	if e == h {
		goto s
	}
	m.StepsLeft = a - 1
	n = Fn5034(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 94489280513
	ap = n + 16
	if i != 0 {
		goto t
	}
u:
	aL = 0
	*(*uint8)(unsafe.Add(b, uint32(ap+i))) = uint8(aL)
	o = n
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	aM = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if aM&64 != 0 {
		goto v
	}
	aq = 262
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aq
	goto q
g:
	e = I
	h = I
	l = ao
	goto b
h:
	G = c + d + 17
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	if H == w {
		I = w
		ao = d
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(G-2))))
	if aG == ab {
		G = H
		goto x
	}
	e = w
	h = H
	l = d
	goto b
e:
	D = c + 16
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ag = D + k
	t = 0
	E = D
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == k {
		goto z
	}
	ah = t + D
	u = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 32 < uint32(u) {
		goto A
	}
	if u&59 == 9 {
		goto i
	}
	ai = u - 10
	if int32(1)<<(uint(ai)%32)&4194311 != 0 {
		goto B
	}
	aj = 0
C:
	if aj != 0 {
		goto i
	}
	if u != 0 {
		f = ah
		goto d
	}
i:
	ak = 1
	t = t + ak
	E = E + ak
	goto y
f:
	X = 16
	Y = A + X
	B = c + X
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Z = B + d
	aa = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if aa == 1 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn1591(m, Y, aa, j)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = d
	q = B
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C != 0 {
		goto F
	}
	r = Z
G:
	s = c + d + 15
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == s+1 {
		ae = r
		goto I
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ad = s - 1
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+j))))
	if aE != 0 {
		s = ad
		goto H
	}
	ae = ad + 2
I:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = r
	h = ae
	l = aF
	goto b
o:
	W = *(*int32)(unsafe.Add(b, uint32(z)))
	if W == 0 {
		goto e
	}
	A = W
	goto f
k:
	K = 1
	m.StepsLeft = a - 1
	Fn692(m, K, 2)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		S = K
		T = x
		U = x
		V = 0
		goto p
	}
a:
	m.StepsLeft = a
	return
l:
	au = *(*int32)(unsafe.Add(b, uint32(y)))
	c = au
	goto n
D:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	p = x
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == d {
		goto K
	}
	ac = B + p
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if az != ab {
		w = ac
		goto h
	}
	p = p + 1
	goto J
K:
	w = Z
	goto h
L:
	af = 1
	C = C - af
	q = q + af
	goto E
F:
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(j+aB))))
	if aC != 0 {
		goto L
	}
	r = q
	goto G
M:
	g = ag
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == f {
		I = f
		ao = k
		goto g
	}
	F = g - 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if 32 < uint32(v) {
		e = f
		h = g
		l = k
		goto b
	}
	if v&59 == 9 {
		g = F
		goto j
	}
	al = 0
	am = v - 10
	if int32(1)<<(uint(am)%32)&4194311 != 0 {
		goto N
	}
	an = al
O:
	if base.B2i32(v == al)|an != 0 {
		g = F
		goto j
	}
	e = f
	h = g
	l = k
	goto b
d:
	goto M
z:
	f = ag
	goto d
A:
	f = E
	goto d
B:
	aj = base.B2i32(uint32(ai) <= 22)
	goto C
N:
	an = base.B2i32(uint32(am) <= 22)
	goto O
r:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if aH&64 != 0 {
		o = c
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = aI + 1
	o = c
	goto c
s:
	aJ = *(*int32)(unsafe.Add(b, _consts[0]))
	o = aJ
	goto c
t:
	base.MemoryCopy(m, ap, e, i)
	goto u
v:
	aq = 6
	goto w
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, c, I, bs, ai, bt, bu, bv, aH, bw, J, aI, bx, by, K, h int32
	var L, bz, aj, bA, bB, bC, aJ, bD, aK, bE, bF, p, z, bG, aL, bH int32
	var bI, ak, aM, A, e, f, d, q, N, bJ, O, al, P, bK, Q, am int32
	var R, bL, aN, S, an, T, bM, aO, j, k, B, aP, bN, U, ao, bO int32
	var aQ, aR, aS, aT, ap, aU, aq, r, s, V, aV, bP, aW, aX, aY, ar int32
	var aZ, a0, a1, a2, bQ, g, t, i, W, bR, a3, X, as, Y, bS, a4 int32
	var Z, at, aa, bT, au, ab, av, ac, bU, a5, a6, l, n, C, a7, bV int32
	var ad, aw, bW, a8, a9, ba, bb, ax, bc, ay, u, v, ae, bd, bX, be int32
	var bf, w, bY, az, aA, aB, bg, bh, bi, aC, bj, aD, bZ, D, af, ag int32
	var aE, b0, bk, bl, o, E, b1, b2, b3, b4, bm, aF, ah, x, F, b5 int32
	var bn, b6, b7, G, H, b8, bo, b9, y, bp, bq, ca, aG, cb int32
	br = m.G0
	c = br - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bs == 6 {
		K = l1
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	if ai&65280 != 0 {
		goto s
	}
	aH = ai
t:
	if aH&255 == 6 {
		goto u
	}
	J = c + 16
	m.StepsLeft = b - 1
	aI = Fn723(m, J, 1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aI != 0 {
		K = J
		h = aI
		goto h
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 4, J)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bp = J
	bq = l2
v:
	m.StepsLeft = b - 1
	Fn4702(m, bp)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aG = bq
w:
	if aG == c {
		goto x
	}
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bz == 6 {
		p = l2
		z = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	if aj&65280 != 0 {
		goto y
	}
	aJ = aj
z:
	if aJ&255 == 6 {
		goto A
	}
	m.StepsLeft = b - 1
	aK = Fn723(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aK != 0 {
		p = c
		z = aK
		goto i
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = c
d:
	if K != c+16 {
		aG = y
		goto w
	}
	bp = K
	bq = y
	goto v
s:
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aH = bv
	goto t
u:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = c + 16
	h = bw
	goto h
a:
	m.StepsLeft = b
	return
i:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch bG - 2 {
	case 0:
		goto B
	case 1:
		ak = 1
		goto j
	default:
	}
	m.StepsLeft = b - 1
	aL = Fn715(m, l3, 3)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aL != 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn698(m, 3, 2, l3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	y = p
	goto d
y:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bB + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aJ = bC
	goto z
A:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	p = c
	z = bD
	goto i
j:
	aM = 16
	A = z + aM
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = h + aM
	d = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch d {
	case 0:
		ah = f
		goto k
	case 1:
		goto D
	default:
	}
	if uint32(e) < uint32(d) {
		goto e
	}
	ar = f + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto E
	}
	bZ = m.G0
	D = bZ - 1024
	m.G0 = D
	if uint32(ar-f) <= uint32(d-1) {
		goto l
	}
	af = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 1024 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(af+D))) = d + 1
	af = af + 4
	goto F
B:
	ak = 0
	goto j
C:
	ak = base.B2i32(aL != 0)
	goto j
k:
	x = ah - f
	if ak != 0 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = b7 - x
	m.StepsLeft = b - 1
	H = Fn5034(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	bo = H + 16
	if G != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bo+G))) = uint8(b9)
	y = p
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	y = p
	goto d
n:
	if aF != 0 {
		ah = aF
		goto k
	}
	goto e
D:
	q = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	N = 0
	if base.B2i32(f&3 == N)|base.B2i32(e == N) == N {
		goto K
	}
	j = f
	k = e
	B = base.B2i32(e != N)
f:
	if B == 0 {
		goto o
	}
	aP = q & 255
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aP == bN)|base.B2i32(uint32(k) < 4) == 0 {
		goto L
	}
	aU = j
	aq = k
M:
	if aq == 0 {
		goto o
	}
	r = aU
	s = aq
b:
	V = r
	aV = s
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if q&255 == bP {
		goto O
	}
	aW = 1
	aX = aV - aW
	if aX != 0 {
		V = V + aW
		aV = aX
		goto N
	}
o:
	aY = 0
P:
	aF = aY
	goto n
K:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bJ == q&255 {
		goto Q
	}
	O = e - 1
	al = 0
	P = h + 17
	if base.B2i32(P&3 == al)|base.B2i32(O == al) != 0 {
		j = P
		k = O
		B = base.B2i32(O != al)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bK == q&255 {
		r = P
		s = O
		goto b
	}
	Q = e - 2
	am = 0
	R = h + 18
	if base.B2i32(R&3 == am)|base.B2i32(Q == am) != 0 {
		j = R
		k = Q
		B = base.B2i32(Q != am)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bL == q&255 {
		r = R
		s = Q
		goto b
	}
	aN = 3
	S = e - aN
	an = 0
	T = h + 19
	if base.B2i32(T&aN == an)|base.B2i32(S == an) != 0 {
		j = T
		k = S
		B = base.B2i32(S != an)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bM == q&255 {
		r = T
		s = S
		goto b
	}
	aO = e - 4
	j = h + 20
	k = aO
	B = base.B2i32(aO != 0)
	goto f
Q:
	r = f
	s = e
	goto b
L:
	U = j
	ao = k
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = bO ^ aP*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		r = U
		s = ao
		goto b
	}
	aS = 4
	aT = U + aS
	ap = ao - aS
	if 3 < uint32(ap) {
		U = aT
		ao = ap
		goto R
	}
	aU = aT
	aq = ap
	goto M
O:
	aY = V
	goto P
E:
	aZ = d - 2
	a0 = ar - d
	a1 = 1
	a2 = d - a1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+a2))))
	g = f
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a0) < uint32(g) {
		goto e
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	i = a0 + a1 - g
	W = 0
	if base.B2i32(g&3 == W)|base.B2i32(i == W) == W {
		goto T
	}
	l = g
	n = i
	C = base.B2i32(i != W)
g:
	if C == 0 {
		goto p
	}
	a7 = t & 255
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a7 == bV)|base.B2i32(uint32(n) < 4) == 0 {
		goto U
	}
	bc = l
	ay = n
V:
	if ay == 0 {
		goto p
	}
	u = bc
	v = ay
c:
	ae = u
	bd = v
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if t&255 == bX {
		goto X
	}
	be = 1
	bf = bd - be
	if bf != 0 {
		ae = ae + be
		bd = bf
		goto W
	}
p:
	w = 0
Y:
	if w == 0 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(w+a2))))
	if bY == bQ {
		goto Z
	}
aa:
	g = w + 1
	goto S
T:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bR == t&255 {
		goto ab
	}
	a3 = 1
	X = i - a3
	as = 0
	Y = g + a3
	if base.B2i32(Y&3 == as)|base.B2i32(X == as) != 0 {
		l = Y
		n = X
		C = base.B2i32(X != as)
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bS == t&255 {
		u = Y
		v = X
		goto c
	}
	a4 = 2
	Z = i - a4
	at = 0
	aa = g + a4
	if base.B2i32(aa&3 == at)|base.B2i32(Z == at) != 0 {
		l = aa
		n = Z
		C = base.B2i32(Z != at)
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bT == t&255 {
		u = aa
		v = Z
		goto c
	}
	au = 3
	ab = i - au
	av = 0
	ac = g + au
	if base.B2i32(ac&au == av)|base.B2i32(ab == av) != 0 {
		l = ac
		n = ab
		C = base.B2i32(ab != av)
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bU == t&255 {
		u = ac
		v = ab
		goto c
	}
	a5 = 4
	a6 = i - a5
	l = g + a5
	n = a6
	C = base.B2i32(a6 != 0)
	goto g
ab:
	u = g
	v = i
	goto c
U:
	ad = l
	aw = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	a8 = bW ^ a7*16843009
	a9 = -2139062144
	if (16843008-a8|a8)&a9 != a9 {
		u = ad
		v = aw
		goto c
	}
	ba = 4
	bb = ad + ba
	ax = aw - ba
	if 3 < uint32(ax) {
		ad = bb
		aw = ax
		goto ac
	}
	bc = bb
	ay = ax
	goto V
X:
	w = ae
	goto Y
Z:
	az = 0
	if aZ == az {
		aD = az
		goto q
	}
	aA = z + 17
	aB = w + 1
	bg = aZ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bh == bi {
		goto ae
	}
	aD = bh - bi
q:
	if aD == 0 {
		ah = w
		goto k
	}
	goto aa
ae:
	aC = 1
	bj = bg - aC
	if bj != 0 {
		aA = aA + aC
		aB = aB + aC
		bg = bj
		goto ad
	}
	aD = az
	goto q
af:
	aF = bm
	goto n
r:
	m.G0 = D + 1024
	goto af
l:
	bm = 0
	goto r
G:
	ag = d
	aE = A
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto ah
	}
	bl = ar - d
	o = f
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bl) < uint32(o) {
		goto l
	}
	E = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == E {
		bm = o
		goto r
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+E))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+E))))
	if b1 == b2 {
		E = E + 1
		goto aj
	}
	if o == bl {
		goto l
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	b4 = *(*int32)(unsafe.Add(a, uint32(D+b3<<2)))
	o = o + b4
	goto ai
ah:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*int32)(unsafe.Add(a, uint32(D+b0<<2))) = ag
	bk = 1
	ag = ag - bk
	aE = aE + bk
	goto ag
H:
	m.StepsLeft = b - 1
	F = Fn5034(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	bn = F + 16
	if x != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bn))) = uint8(b6)
	y = p
	goto d
ak:
	base.MemoryCopy(m, bn, f, x)
	goto al
I:
	base.MemoryCopy(m, bo, ah, G)
	goto J
x:
	m.StepsLeft = b - 1
	Fn4702(m, aG)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, z, T, A, p, U, V, B, C, W, D, E, F, G, X int32
	var q, l, i, Y, H, Z, aa, I, h, r, J, n, j, c, d, K int32
	var g, s, ab, ac, ad, ae, af, ag, ah, ai, t, u, v, w, aj, ak int32
	var L, N, al, am, an, k, O, o, x, P, Q, ao, ap, aq, e, f int32
	var R int32
	y = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != y {
		goto h
	}
	p = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto i
	}
	B = 1
	m.StepsLeft = b - 1
	C = Fn710(m, p, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if C != 0 {
		q = C
		goto d
	}
	D = B
	E = 9
	F = p
	G = 4
j:
	m.StepsLeft = b - 1
	Fn693(m, E, D, 0, G, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	i = Fn5034(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(Z)
	aa = m.G0
	I = 16
	h = aa - I
	m.G0 = h
	r = i + I
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = r + J
	j = r
	c = J
	d = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(n) {
		goto n
	}
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	m.G0 = h + 16
	m.StepsLeft = b
	return
h:
	z = 1
	m.StepsLeft = b - 1
	Fn692(m, z, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		A = 0
		D = A
		E = y
		F = 0
		G = A
		goto j
	}
b:
	m.StepsLeft = b
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	q = V
	goto d
k:
	base.MemoryCopy(m, H, q+16, l)
	goto l
a:
	R = 1
	j = e + R
	c = f
	d = d + R
	goto m
c:
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = j + k
	o = O + 1
	if uint32(n) <= uint32(o) {
		goto e
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(x < 48)|base.B2i32(55 < uint32(x))|base.B2i32(2 < uint32(k)) != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(h+12+k))) = uint8(x)
	k = k + 1
	goto q
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K != 92 {
		goto f
	}
	g = j + 1
	if uint32(n) <= uint32(g) {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch s - 110 {
	case 0:
		goto r
	case 1, 2, 3, 5, 7, 9:
		goto c
	case 4:
		goto s
	case 6:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	default:
	}
	switch s - 97 {
	case 0:
		goto w
	case 1:
		goto x
	case 2, 3, 4:
		goto c
	case 5:
		goto y
	default:
	}
	if s == 92 {
		goto z
	}
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	e = j
	f = c
	goto a
v:
	t = j + 2
	if uint32(n) <= uint32(t) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(uint32(u-48) < 10)|base.B2i32(uint32(u|32-97) < 6) == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(u)
	v = j + 3
	if uint32(n) <= uint32(v) {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(uint32(w-48) < 10)|base.B2i32(uint32(w|32-97) < 6) == 0 {
		goto g
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(w)
	L = v
	N = -3
A:
	m.StepsLeft = b - 1
	al = Fn24540(m, h+12, 0, 16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(al)
	e = L
	f = N + c
	goto a
z:
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	e = g
	f = c - 1
	goto a
y:
	ah = 12
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	e = g
	f = c - 1
	goto a
x:
	ag = 8
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	e = g
	f = c - 1
	goto a
u:
	af = 11
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	e = g
	f = c - 1
	goto a
t:
	ae = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ae)
	e = g
	f = c - 1
	goto a
w:
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	e = g
	f = c - 1
	goto a
s:
	ac = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
	e = g
	f = c - 1
	goto a
r:
	ab = 10
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ab)
	e = g
	f = c - 1
	goto a
g:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(ak)
	L = t
	N = -2
	goto A
o:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(an)
	goto p
B:
	if k != 0 {
		goto C
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aq)
	e = o
	f = c - 1
	goto a
e:
	goto B
C:
	P = h + 12
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(P+k))) = uint8(Q)
	m.StepsLeft = b - 1
	ao = Fn24540(m, P, Q, 8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	e = O
	f = c - k
	goto a
}
func Fn1689(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, bM, d, ai, bN, aj, bO, bP, aS, aT, bQ, ak, al, G, bR, bS int32
	var aU, aV, bT, H, c, am, an, bU, bV, aW, bW, bX, ao, bY, bZ, aX int32
	var aY, aZ, b0, b1, I, b2, a0, J, ap, K, b3, x, y, aq, a1, L int32
	var b4, ar, z, o, f, as, g, N, b5, a2, O, at, P, b6, a3, Q int32
	var au, R, b7, av, S, aw, T, b8, a4, a5, i, j, A, a6, b9, U int32
	var ax, ca, a7, a8, a9, ba, ay, bb, az, p, q, V, bc, cb, bd, be int32
	var aA, bf, bg, bh, bi, W, bj, B, r, bk, bl, cc, e, s, h, X int32
	var cd, bm, Y, aB, Z, ce, bn, aa, aC, ab, cf, aD, ac, aE, ad, cg int32
	var bo, bp, k, l, C, bq, ch, ae, aF, ci, br, bs, bt, bu, aG, bv int32
	var aH, t, u, af, bw, cj, bx, by, v, ck, aI, aJ, aK, bz, bA, bB int32
	var aL, bC, aM, cl, D, ag, ah, aN, cm, bD, bE, n, E, cn, co, cp int32
	var cq, aO, bF, F, bG, bH, aP, aQ, aR, bI, bJ, bK, bL, cr int32
	w = 0
	bM = m.G0
	d = bM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = w
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ai-5) <= 4294967292 {
		goto s
	}
	aj = l0 + 48
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bO == 6 {
		goto t
	}
	aS = 1
	m.StepsLeft = a - 1
	aT = Fn710(m, aj, aS)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aT == 0 {
		bG = aj
		bH = aS
		goto j
	}
	ak = aT
u:
	al = l0 - -64
	G = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bR == 6 {
		goto v
	}
	aU = 2
	m.StepsLeft = a - 1
	aV = Fn710(m, al, aU)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aV == 0 {
		bG = al
		bH = aU
		goto j
	}
	H = aV
w:
	c = *(*int32)(unsafe.Add(b, uint32(H)+12))
	am = 1
	if ai == 2 {
		I = am
		goto e
	}
	an = l0 + 80
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bU == 4 {
		goto x
	}
	aW = 3
	m.StepsLeft = a - 1
	bW = Fn717(m, an, d+12, aW)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto k
	}
	aP = an
	aQ = aW
	aR = 0
l:
	bI = aP
	bJ = aR
	bK = aQ
	bL = 9
y:
	m.StepsLeft = a - 1
	Fn693(m, bL, bK, 0, bJ, bI)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
s:
	m.StepsLeft = a - 1
	Fn692(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		bI = w
		bJ = w
		bK = w
		bL = 1
		goto y
	}
a:
	m.StepsLeft = a
	return
j:
	aP = bG
	aQ = bH
	aR = 4
	goto l
t:
	bP = *(*int32)(unsafe.Add(b, uint32(aj)))
	ak = bP
	goto u
v:
	bS = *(*int32)(unsafe.Add(b, uint32(al)))
	H = bS
	goto w
e:
	if c == 0 {
		goto z
	}
	a0 = ak + 16
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if J != 0 {
		goto A
	}
	x = a0
	y = G
B:
	if I == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = y
	ar = y
D:
	z = H + 16
	if c == 1 {
		goto E
	}
	bg = c - 2
	bh = 1
	bi = c - bh
	W = x + ar
	bj = W - c
	B = x
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = W - B
	if uint32(bk) < uint32(c) {
		F = r
		goto b
	}
	bl = 0
	if base.B2i32(base.B2i32(uint32(c) < 9) == bl)&base.B2i32(1023 < uint32(bk)) == bl {
		goto G
	}
	cl = m.G0
	D = cl - 1024
	m.G0 = D
	if uint32(W-B) <= uint32(c-1) {
		goto i
	}
	ag = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag == 1024 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(ag+D))) = c + 1
	ag = ag + 4
	goto H
k:
	if ai != 4 {
		I = am
		goto e
	}
	ao = l0 + 96
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	switch bY - 1 {
	case 0:
		aX = 0
		aY = am
		goto m
	default:
	case 3:
		goto J
	}
	aZ = 4
	m.StepsLeft = a - 1
	b0 = Fn717(m, ao, d+8, aZ)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		aP = ao
		aQ = aZ
		aR = 1
		goto l
	}
	I = 0
	goto e
x:
	bV = *(*int32)(unsafe.Add(b, uint32(an)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = bV
	goto k
m:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aX
	I = aY
	goto e
J:
	bZ = *(*int32)(unsafe.Add(b, uint32(ao)))
	aX = bZ
	aY = 0
	goto m
z:
	m.StepsLeft = a - 1
	Fn705(m, 2)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto f
A:
	if J < 0 {
		goto K
	}
	K = J
L:
	if uint32(K) <= uint32(G) {
		goto M
	}
N:
	m.StepsLeft = a - 1
	Fn700(m, 3, 8987776, 0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto f
M:
	x = a0 + K
	y = G - K
	goto B
K:
	ap = J + G
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ap
	if ap < 0 {
		goto N
	}
	K = ap
	goto L
C:
	aq = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if aq < 0 {
		goto O
	}
	L = aq
P:
	if base.B2i32(uint32(L) <= uint32(y))&base.B2i32(0 <= L) != 0 {
		ar = L
		goto D
	}
	m.StepsLeft = a - 1
	Fn700(m, 4, 8987776, 0)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto f
O:
	a1 = aq + y
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = a1
	L = a1
	goto P
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto f
E:
	o = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	f = x
	as = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = x + ar - f
	N = 0
	if base.B2i32(f&3 == N)|base.B2i32(g == N) == N {
		goto R
	}
	i = f
	j = g
	A = base.B2i32(g != N)
g:
	if A == 0 {
		goto n
	}
	a6 = o & 255
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(a6 == b9)|base.B2i32(uint32(j) < 4) == 0 {
		goto S
	}
	bb = i
	az = j
T:
	if az == 0 {
		goto n
	}
	p = bb
	q = az
c:
	V = p
	bc = q
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if o&255 == cb {
		goto V
	}
	bd = 1
	be = bc - bd
	if be != 0 {
		V = V + bd
		bc = be
		goto U
	}
n:
	aA = 0
W:
	if aA == 0 {
		F = as
		goto b
	}
	bf = 1
	f = aA + bf
	as = as + bf
	goto Q
R:
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if b5 == o&255 {
		goto X
	}
	a2 = 1
	O = g - a2
	at = 0
	P = f + a2
	if base.B2i32(P&3 == at)|base.B2i32(O == at) != 0 {
		i = P
		j = O
		A = base.B2i32(O != at)
		goto g
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if b6 == o&255 {
		p = P
		q = O
		goto c
	}
	a3 = 2
	Q = g - a3
	au = 0
	R = f + a3
	if base.B2i32(R&3 == au)|base.B2i32(Q == au) != 0 {
		i = R
		j = Q
		A = base.B2i32(Q != au)
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if b7 == o&255 {
		p = R
		q = Q
		goto c
	}
	av = 3
	S = g - av
	aw = 0
	T = f + av
	if base.B2i32(T&av == aw)|base.B2i32(S == aw) != 0 {
		i = T
		j = S
		A = base.B2i32(S != aw)
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if b8 == o&255 {
		p = T
		q = S
		goto c
	}
	a4 = 4
	a5 = g - a4
	i = f + a4
	j = a5
	A = base.B2i32(a5 != 0)
	goto g
X:
	p = f
	q = g
	goto c
S:
	U = i
	ax = j
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = *(*int32)(unsafe.Add(b, uint32(U)))
	a7 = ca ^ a6*16843009
	a8 = -2139062144
	if (16843008-a7|a7)&a8 != a8 {
		p = U
		q = ax
		goto c
	}
	a9 = 4
	ba = U + a9
	ay = ax - a9
	if 3 < uint32(ay) {
		U = ba
		ax = ay
		goto Y
	}
	bb = ba
	az = ay
	goto T
V:
	aA = V
	goto W
o:
	B = bF + c
	r = r + 1
	goto F
G:
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(z+bi))))
	e = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bj) < uint32(e) {
		F = r
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	h = bj + bh - e
	X = 0
	if base.B2i32(e&3 == X)|base.B2i32(h == X) == X {
		goto aa
	}
	k = e
	l = h
	C = base.B2i32(h != X)
h:
	if C == 0 {
		goto p
	}
	bq = s & 255
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(bq == ch)|base.B2i32(uint32(l) < 4) == 0 {
		goto ab
	}
	bv = k
	aH = l
ac:
	if aH == 0 {
		goto p
	}
	t = bv
	u = aH
d:
	af = t
	bw = u
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if s&255 == cj {
		goto ae
	}
	bx = 1
	by = bw - bx
	if by != 0 {
		af = af + bx
		bw = by
		goto ad
	}
p:
	v = 0
af:
	if v == 0 {
		F = r
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(v+bi))))
	if ck == cc {
		goto ag
	}
ah:
	e = v + 1
	goto Z
aa:
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cd == s&255 {
		goto ai
	}
	bm = 1
	Y = h - bm
	aB = 0
	Z = e + bm
	if base.B2i32(Z&3 == aB)|base.B2i32(Y == aB) != 0 {
		k = Z
		l = Y
		C = base.B2i32(Y != aB)
		goto h
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ce == s&255 {
		t = Z
		u = Y
		goto d
	}
	bn = 2
	aa = h - bn
	aC = 0
	ab = e + bn
	if base.B2i32(ab&3 == aC)|base.B2i32(aa == aC) != 0 {
		k = ab
		l = aa
		C = base.B2i32(aa != aC)
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cf == s&255 {
		t = ab
		u = aa
		goto d
	}
	aD = 3
	ac = h - aD
	aE = 0
	ad = e + aD
	if base.B2i32(ad&aD == aE)|base.B2i32(ac == aE) != 0 {
		k = ad
		l = ac
		C = base.B2i32(ac != aE)
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cg == s&255 {
		t = ad
		u = ac
		goto d
	}
	bo = 4
	bp = h - bo
	k = e + bo
	l = bp
	C = base.B2i32(bp != 0)
	goto h
ai:
	t = e
	u = h
	goto d
ab:
	ae = k
	aF = l
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = *(*int32)(unsafe.Add(b, uint32(ae)))
	br = ci ^ bq*16843009
	bs = -2139062144
	if (16843008-br|br)&bs != bs {
		t = ae
		u = aF
		goto d
	}
	bt = 4
	bu = ae + bt
	aG = aF - bt
	if 3 < uint32(aG) {
		ae = bu
		aF = aG
		goto aj
	}
	bv = bu
	aH = aG
	goto ac
ae:
	v = af
	goto af
ag:
	aI = 0
	if bg == aI {
		aM = aI
		goto q
	}
	aJ = H + 17
	aK = v + 1
	bz = bg
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bA == bB {
		goto al
	}
	aM = bA - bB
q:
	if aM == 0 {
		bF = v
		goto o
	}
	goto ah
al:
	aL = 1
	bC = bz - aL
	if bC != 0 {
		aJ = aJ + aL
		aK = aK + aL
		bz = bC
		goto ak
	}
	aM = aI
	goto q
am:
	if aO == 0 {
		F = r
		goto b
	}
	bF = aO
	goto o
r:
	m.G0 = D + 1024
	goto am
i:
	aO = 0
	goto r
I:
	ah = c
	aN = z
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != 0 {
		goto ao
	}
	bE = W - c
	n = B
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(n) {
		goto i
	}
	E = 0
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == E {
		aO = n
		goto r
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(z+E))))
	co = int32(*(*uint8)(unsafe.Add(b, uint32(n+E))))
	if cn == co {
		E = E + 1
		goto aq
	}
	if n == bE {
		goto i
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	cq = *(*int32)(unsafe.Add(b, uint32(D+cp<<2)))
	n = n + cq
	goto ap
ao:
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	*(*int32)(unsafe.Add(b, uint32(D+cm<<2))) = ah
	bD = 1
	ah = ah - bD
	aN = aN + bD
	goto an
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, c, H, I, J, K, q, r, am, an, ao, ap, s, t, L int32
	var aq, N, u, O, P, ar, Q, v, as, at, au, av, R, j, aw, ax int32
	var ay, az, w, aA, aB, d, x, S, k, aC, aD, aE, g, e, T, U int32
	var V, W, aF, X, f, y, z, aG, aH, Y, A, Z, aI, aa, B, ab int32
	var l, n, aJ, ac, aK, aL, ad, C, ae, D, E, aM, aN, F, G, aO int32
	var aP, h, aQ, aR, aS, af, aT, ag, aU, ah, ai, o, aV, aW, p, aX int32
	var aY, aZ, aj, a0, a1, a2, a3, a4, ak, a5, a6, a7, a8 int32
	_, _ = a2, a7
	i = 0
	al = m.G0
	c = al - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	switch l2 {
	case 0:
		goto k
	case 1:
		K = 8662036
		q = 626
		r = i
		goto l
	default:
	}
	I = 1
	J = 0
m:
	K = 8980977
	q = J
	r = I
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 57619192
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 57619144
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	am = Fn730(m, H, K, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = 0
	t = ao + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ap {
		goto o
	}
	L = s + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = t + 16
	if aq == 7 {
		s = L
		t = N
		goto n
	}
	u = N - 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if O == 10 {
		goto p
	}
	Q = u
	v = O
q:
	switch v {
	case 0:
		R = 8620815
		goto g
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	av = Fn688(m, v)
	a = m.M
	b = m.StepsLeft
	j = av
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn699(m, L, 8599611, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	I = i
	J = 627
	goto m
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	ax = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = aB
	x = aA
	S = i
	k = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC&4 != 0 {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aE
	e = aD
	T = k
	U = d + 24
w:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V != 10 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if aF == 1 {
		goto y
	}
	X = d
z:
	f = X
A:
	if e != 0 {
		goto B
	}
	F = 1
	G = 16
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(F) < uint32(aO) {
		goto D
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ != 0 {
		goto E
	}
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a2 = Fn4605(m, a1, g, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	d = U
	x = x - 1
	S = e
	k = T
	goto u
p:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	v = ar
	goto q
g:
	j = R
	goto c
s:
	R = 8667609
	goto g
r:
	j = 8681756
	goto c
t:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j = au + 16
	goto c
v:
	g = k
	e = S
	T = k + 1
	U = d + 16
	goto w
x:
	if V != 0 {
		f = d
		goto A
	}
	goto b
y:
	X = W + 8
	goto z
G:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a4 != 0 {
		goto H
	}
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a7 = Fn4594(m, a6, e, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
B:
	y = 1
	z = 16
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aG) <= uint32(y) {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(aH+z)))
	A = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(A+(Z|aI)<<2)))
	if aa == -1 {
		goto h
	}
	B = aa + A
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab == e {
		D = B
		goto i
	}
	l = B
	n = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aJ != Z) != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac != aK {
		goto j
	}
	m.StepsLeft = b - 1
	aL = Fn24543(m, n+16, e+16, ac)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		D = l
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ad == -1 {
		goto h
	}
	C = ad + A
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae != e {
		l = C
		n = ae
		goto K
	}
	D = C
i:
	E = D
L:
	if E == 0 {
		goto b
	}
	if r == 0 {
		goto M
	}
N:
	y = y + 1
	z = z + 16
	goto J
h:
	E = 0
	goto L
M:
	m.StepsLeft = b - 1
	aM = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	goto N
D:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aP+G)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aQ&4 != 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = ag + (aU|g)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == -1 {
		goto d
	}
	o = ai + ag
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if g == aV {
		goto Q
	}
R:
	ah = o + 12
	goto P
S:
	if p == 0 {
		goto b
	}
	if r == 0 {
		goto T
	}
U:
	F = F + 1
	G = G + 16
	goto C
e:
	goto S
d:
	p = 0
	goto e
O:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aR) <= uint32(g) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = aS + g<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if aT != 0 {
		p = af
		goto e
	}
	goto d
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aW == 0 {
		p = o
		goto e
	}
	goto R
T:
	m.StepsLeft = b - 1
	aX = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	goto U
E:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0 + 1
	goto F
H:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	goto I
}
func Fn2618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, S, aw, ax, ay, az, aA, c, e, T, D, E, U, V, aB, s int32
	var t, u, W, aC, X, aD, F, Y, Z, j, v, w, G, x, k, l int32
	var H, y, I, aa, z, ab, ac, ad, ae, n, J, aE, A, af, K, ag int32
	var ah, ai, aj, ak, L, aF, N, aG, o, O, aH, aI, P, aJ, al, aK int32
	var aL, am, an, ao, Q, ap, R, aq, ar, as, aM, aN, f, at, aO, aP int32
	var B, i, g, au, p, aQ, q, aR, aS, aT, aU, aV, aW, aX, aY, r int32
	var C, av, aZ, a0, d, a1, a2, a3, a4 int32
	_ = aO
	h = 0
	S = l1 - l0
	if S < 13 {
		i = h
		goto c
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aw|32 != 120 {
		i = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ax|32 != 110 {
		i = h
		goto c
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ay != 45 {
		i = h
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if az != 45 {
		i = h
		goto c
	}
	aA = m.G0
	c = aA - 16400
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[1]))) = c + 16384
	e = l0 + 16
	T = 2
	D = (l1 - e) >> (uint(T) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[2]))) = c
	E = D << (uint(T) % 32)
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto j
	}
	U = E - 4
	V = U + e
	aB = *(*int32)(unsafe.Add(b, uint32(V)))
	if aB != 45 {
		E = U
		goto i
	}
	s = V
k:
	t = c
	u = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(s) {
		goto m
	}
	if s == e {
		goto n
	}
	Z = s + 4
o:
	j = t
	v = (Z - e) >> 2
	w = h
	G = 128
	x = 72
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) < uint32(D) {
		goto q
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[2])))
	m.StepsLeft = a - 1
	aM = Fn2619(m, as, (j-as)>>2, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	f = aM
d:
	at = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[2])))
	if c == at {
		B = f
		goto f
	}
	m.StepsLeft = a - 1
	aO = Fn2379(m, at)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	B = f
f:
	m.G0 = c + 16400
	if B != 0 {
		i = B
		goto c
	}
	m.StepsLeft = a
	return 0
c:
	g = S >> 2
	au = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	p = 0
	aQ = m.G0
	q = aQ - 16
	m.G0 = q
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = l0
	if au&4 != 0 {
		goto r
	}
	if uint32(g) < 4 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aV|32 != 120 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aW|32 != 110 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aX != 45 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aY != 45 {
		goto b
	}
	d = p
a:
	m.G0 = q + 16
	if d == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, a1, i)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	m.StepsLeft = a
	return a3
j:
	s = e
	goto k
g:
	B = 2
	goto f
m:
	W = *(*int32)(unsafe.Add(b, uint32(u)))
	if 127 < uint32(W) {
		goto t
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[1])))
	if uint32(aC) <= uint32(t) {
		goto u
	}
	F = t
v:
	Y = 4
	*(*int32)(unsafe.Add(b, uint32(F))) = W
	t = F + Y
	u = u + Y
	goto l
t:
	f = 12
	goto d
u:
	m.StepsLeft = a - 1
	X = Fn2608(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	if X == 0 {
		goto g
	}
	F = X
	goto v
e:
	m.StepsLeft = a
	return 0
n:
	Z = e
	goto o
q:
	k = 36
	l = 1
	H = w
	y = v
	I = e + v<<2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 12
	if y == D {
		f = aa
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(z-48) <= 9 {
		n = z - 22
		goto x
	}
	ab = z - 65
	if 26 <= uint32(ab) {
		goto y
	}
	ae = ab
z:
	n = ae
x:
	if 35 < uint32(n) {
		f = aa
		goto d
	}
	J = 13
	aE = base.I32_div_u_s(H^-1, l)
	if uint32(aE) < uint32(n) {
		f = J
		goto d
	}
	A = l*n + H
	if uint32(x+26) <= uint32(k) {
		goto A
	}
	af = k + (0 - x)
B:
	if uint32(k) <= uint32(x) {
		goto C
	}
	K = af
D:
	if uint32(K) <= uint32(n) {
		goto E
	}
	ah = A - w
	ai = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[2])))
	aj = (j - ai) >> 2
	ak = 1
	L = aj + ak
	aF = base.I32_div_u_s(ah, int32(700))
	if w == 0 {
		goto F
	}
	N = int32(uint32(ah) >> (uint(ak) % 32))
G:
	aG = base.I32_div_u_s(N, L)
	o = N + aG
	O = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 456 <= uint32(o) {
		goto I
	}
	aI = base.I32_div_u_s(o*36&65532, (o+38)&65535)
	P = base.I32_div_u_s(A, L)
	if uint32(G^-1) < uint32(P) {
		f = J
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[1])))
	if uint32(aJ) <= uint32(j) {
		goto J
	}
	am = j
	an = ai
K:
	ao = P + G
	Q = A - L*P
	ap = 2
	R = an + Q<<(uint(ap)%32)
	aq = (aj - Q) << (uint(ap) % 32)
	if aq != 0 {
		goto L
	}
M:
	ar = 1
	*(*int32)(unsafe.Add(b, uint32(R))) = ao
	j = am + 4
	v = y + ar
	w = Q + ar
	G = ao
	x = O + aI
	goto p
y:
	ac = z - 97
	if 26 <= uint32(ac) {
		goto N
	}
	ad = ac
O:
	ae = ad
	goto z
N:
	ad = 36
	goto O
A:
	af = 26
	goto B
C:
	K = 1
	goto D
E:
	ag = 36 - K
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ag)*base.I64_extend_i32_u(l))>>32)) != 0 {
		f = J
		goto d
	}
	k = k + 36
	l = l * ag
	H = A
	y = y + 1
	I = I + 4
	goto w
F:
	N = aF
	goto G
I:
	aH = base.I32_div_u_s(o, int32(35))
	o = aH
	O = O + 36
	goto H
J:
	m.StepsLeft = a - 1
	al = Fn2608(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if al == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[2])))
	am = al
	an = aL
	goto K
L:
	base.MemoryCopy(m, R+4, R, aq)
	goto M
b:
	r = l0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = base.B2i32(uint32(l0+g<<2) <= uint32(r))
	if uint32(l0+g<<2) <= uint32(r) {
		d = C
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = r + 4
	if av == 46 {
		d = C
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn2604(m, av)
	b = m.M
	a = m.StepsLeft
	switch aZ - 1 {
	case 0:
		goto Q
	default:
		d = C
		goto a
	case 4:
		goto h
	}
r:
	if 5 <= uint32(g) {
		goto R
	}
	if g == 0 {
		goto b
	}
S:
	aT = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aT == 45 {
		d = p
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0+g<<2-4)))
	if aU == 45 {
		d = p
		goto a
	}
	goto b
R:
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aR == 45 {
		d = p
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aS != 45 {
		goto S
	}
	d = p
	goto a
h:
	a0 = *(*int32)(unsafe.Add(b, uint32(q)+12))
	r = a0
	goto P
Q:
	if au&32 != 0 {
		d = C
		goto a
	}
	goto h
s:
	m.StepsLeft = a
	return 11
}
func Fn2793(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, ak, h, J, f, al, i, am, K, L, q, r, N int32
	var O, an, ao, P, j, Q, k, R, ap, S, s, T, U, aq, t, u int32
	var v, w, x, ar, l, c, V, as, at, y, W, au, av, X, Y, aw int32
	var ax, z, Z, ay, az, aa, ab, aA, aB, A, ac, aC, aD, ad, ae, aE int32
	var aF, af, aG, aH, B, aI, C, d, aJ, D, ag, aK, n, E, aL, aM int32
	var aN, F, ah, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, o, ai, a7, a8, a9, ba, bb, bc, bd int32
	var p, be, bf, bg, aj int32
	_, _, _, _ = aM, aR, a9, bf
	g = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(G) {
		goto j
	}
	if G == 0 {
		goto k
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto l
	}
	S = J
m:
	s = 1
	if S&255 == s {
		l = 0
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if U == T {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = aq + 16
	u = 4
	v = h
	w = s
	x = 0
g:
	m.StepsLeft = b - 1
	Fn693(m, u, w, t, x, v)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = c + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if as == 10 {
		goto o
	}
	y = V
p:
	W = c + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if au == 10 {
		goto q
	}
	X = W
r:
	Y = c - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aw == 10 {
		goto s
	}
	z = Y
t:
	Z = c + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if ay == 10 {
		goto u
	}
	aa = Z
v:
	ab = c + 96
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if aA == 10 {
		goto w
	}
	A = ab
x:
	ac = c + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aC == 10 {
		goto y
	}
	ad = ac
z:
	ae = c + 128
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if aE == 10 {
		goto A
	}
	af = ae
B:
	if l != 0 {
		goto C
	}
	B = 0
D:
	aI = m.G0
	C = aI - 96
	m.G0 = C
	m.StepsLeft = b - 1
	d = Fn2338(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ag == 0 {
		e = g
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aK != 1 {
		F = g
		goto h
	}
	n = D + 16
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(E == 0)|base.B2i32(E == 47) != 0 {
		F = n
		goto h
	}
	if E != 58 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	aM = Fn526(m, aL, 8700304, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn2304(m, d)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	p = 0
i:
	m.G0 = C + 96
	if p != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
e:
	l = h
	goto c
j:
	H = 1
	I = 0
	m.StepsLeft = b - 1
	Fn692(m, I, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		t = I
		u = H
		v = g
		w = g
		x = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
k:
	l = 0
	goto c
l:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if i == f {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if am&1 != 0 {
		goto I
	}
	P = i
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(j == f)
	if j == f {
		k = Q
		goto f
	}
	if j != 0 {
		P = j
		goto J
	}
	k = Q
f:
	R = k
K:
	if R != 0 {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	S = ap
	goto m
I:
	K = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if K == 0 {
		goto L
	}
	L = K + 1
	q = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = L - 1
	N = 0
	O = base.B2i32(r != N)
	if r == N {
		k = O
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+q)))
	if ao != f {
		L = r
		q = q + 4
		goto M
	}
	k = O
	goto f
L:
	R = 0
	goto K
n:
	t = T
	u = 9
	v = h
	w = s
	x = 19
	goto g
o:
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	y = at + 8
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	X = av + 8
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = ax + 8
	goto t
u:
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = az + 8
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = aB + 8
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aD + 8
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aF + 8
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	B = aH
	goto D
d:
	m.StepsLeft = b - 1
	aT = Fn2346(m, d, y, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn2347(m, d, z, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	aX = Fn2334(m, d, X)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	aZ = Fn2348(m, d, aa, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a1 = Fn2349(m, d, A, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn2350(m, d, ad, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn2351(m, d, af, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == -1 {
		goto b
	}
	if B == 0 {
		p = d
		goto i
	}
	o = C + 12
	ai = 0
	base.MemoryFill(m, o, ai, int32(84))
	m.StepsLeft = b - 1
	a7 = Fn2336(m, o, d, B, ai)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	a9 = Fn2280(m, o)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2304(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.MemoryCopy(m, d, o, int32(84))
	p = d
	goto i
h:
	ah = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if base.B2i32(ag == ah)|base.B2i32(aO != ah) != 0 {
		e = F
		goto d
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if aP != 12079 {
		e = F
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	aR = Fn526(m, aQ, 8424447, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
F:
	n = n + 1
	goto E
G:
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	bf = Fn739(m, l1, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = p
	*(*int32)(unsafe.Add(a, uint32(aj-8))) = 9723208
	goto H
}
func Fn2908(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, c, H, q, I, ai, J, f, r, K, u, aj, ak, L, N int32
	var al, v, am, w, O, P, Q, an, ao, i, x, ap, aq, y, ar, as int32
	var j, k, l, n, at, s, au, R, z, S, T, av, aw, ax, U, V int32
	var ay, W, A, az, aA, aB, aC, X, t, aD, Y, aE, aF, Z, B, aG int32
	var aa, aH, aI, aJ, aK, aL, ab, C, D, aM, aN, E, F, aO, d, e int32
	var aP, aQ, aR, o, aS, aT, g, aU, ac, ad, ae, af, aV, aW, G, aX int32
	var p, aY, ag int32
	h = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967291 {
		goto n
	}
	f = l0 + 48
	r = 9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if 1 < uint32((K-7)&255) {
		j = f
		k = H
		l = r
		n = 6
		goto b
	}
	if q == 1 {
		goto o
	}
	u = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto p
	}
	L = 2
	m.StepsLeft = b - 1
	N = Fn710(m, u, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if N != 0 {
		v = N
		goto f
	}
	j = u
	k = L
	l = r
	n = 4
b:
	m.StepsLeft = b - 1
	Fn693(m, l, k, 0, n, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	if z&255 == 8 {
		goto q
	}
	Z = z
r:
	B = 0
	switch Z&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		C = B
		D = B
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn2907(m, C, c+8, R, T, 0, D, S, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aX
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aY&64 != 0 {
		goto v
	}
	ag = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	goto g
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	R = v + 16
	z = au
	S = s
	T = am
	goto h
n:
	I = 1
	m.StepsLeft = b - 1
	Fn692(m, I, 4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		J = 0
		j = h
		k = J
		l = I
		n = J
		goto b
	}
a:
	m.StepsLeft = b
	return
o:
	R = 0
	z = K
	S = h
	T = h
	goto h
f:
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(q) < 3 {
		s = h
		goto c
	}
	w = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O != 6 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	i = ao
j:
	if q != 4 {
		s = i
		goto c
	}
	x = l0 + 96
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ap == 4 {
		goto y
	}
	y = 4
	m.StepsLeft = b - 1
	ar = Fn717(m, x, c+y, y)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		s = i
		goto c
	}
	j = x
	k = y
	l = r
	n = 0
	goto b
p:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ak
	goto f
x:
	if O == 1 {
		i = h
		goto j
	}
	P = 3
	m.StepsLeft = b - 1
	Q = Fn710(m, w, P)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if Q != 0 {
		i = Q
		goto j
	}
	j = w
	k = P
	l = r
	n = 5
	goto b
y:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	s = i
	goto c
q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	if ax&16 != 0 {
		goto z
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn24281(m, Y, 8192, 8789348, Y)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	Z = aF
	goto r
z:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U == 10 {
		goto A
	}
	W = f
	A = U
B:
	switch A {
	case 0:
		X = 8620815
		goto k
	default:
	case 2:
		goto C
	case 3:
		goto D
	case 8:
		goto E
	}
	m.StepsLeft = b - 1
	aC = Fn688(m, A)
	a = m.M
	b = m.StepsLeft
	t = aC
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn699(m, 1, 8601139, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
A:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	A = ay
	goto B
k:
	t = X
	goto e
D:
	X = 8667609
	goto k
C:
	t = 8681756
	goto e
E:
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	t = aB + 16
	goto e
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto F
	}
	ab = 0
G:
	C = aJ
	D = ab
	goto i
s:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aG
	D = B
	goto i
F:
	ab = f
	goto G
u:
	F = 0
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(E+aO)+16)) = uint8(F)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == F {
		p = F
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aP) <= uint32(e) {
		goto H
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	o = Fn5039(m, d, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aT & -513
	G = o
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	p = G
	goto d
H:
	p = d
	goto d
l:
	m.StepsLeft = b - 1
	g = Fn5034(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(ac) {
		goto I
	}
	ad = ac
J:
	ae = ad + 1
	if ae != 0 {
		goto K
	}
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aV&64 != 0 {
		G = g
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW - 1
	G = g
	goto m
I:
	ad = e
	goto J
K:
	af = 16
	base.MemoryCopy(m, g+af, d+af, ae)
	goto L
v:
	ag = 6
	goto w
}
func Fn3159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aj, c, e, C, ak, D, al, am, k, an, ao, ap, aq, E, F int32
	var G, H, l, d, n, I, o, ar, as, J, K, L, at, au, p, q int32
	var r, av, aw, N, O, ax, s, P, t, ay, az, Q, R, aA, u, aB int32
	var v, aC, aD, S, T, aE, U, V, W, X, Y, f, g, h, i, aF int32
	var w, aG, aH, aI, Z, aa, aJ, x, y, z, A, ab, aK, ac, aL, aM int32
	var ad, ae, af, aN, aO, B, aP, aQ, aR, aS, aT, aU, ag, aV, ah, aW int32
	var aX, aY, aZ, ai int32
	j = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-6) <= 4294967290 {
		goto o
	}
	D = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 9 {
		goto p
	}
q:
	E = 1
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if F != 0 {
		goto r
	}
	G = 9
s:
	if F != 0 {
		goto t
	}
	H = 14
u:
	f = G
	g = H
	h = D
	i = E
c:
	m.StepsLeft = b - 1
	Fn693(m, f, i, 0, g, h)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	ab = Fn3156(m, x, 5)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ab == -500 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(ac == 0)|A != 0 {
		goto v
	}
	if uint32(ac) < 2147483647 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483646
	m.StepsLeft = b - 1
	Fn700(m, 2, 8800537, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
g:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	x = Z
	y = aa
	z = aJ
	A = p
	goto d
w:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	Z = w
	aa = aI
	goto g
h:
	m.StepsLeft = b - 1
	Fn700(m, 3, 8545486, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
e:
	if P != 1 {
		goto h
	}
	if aB == 1 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn700(m, 4, 8545486, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
o:
	C = 1
	m.StepsLeft = b - 1
	Fn692(m, C, 5)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		f = C
		g = 0
		h = j
		i = j
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = 34
	I = 44
	if e == l {
		goto x
	}
	o = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ar - 1 {
	case 0:
		J = 0
		K = l
		goto j
	default:
	case 3:
		goto y
	}
	L = 2
	m.StepsLeft = b - 1
	at = Fn717(m, o, c+12, L)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		W = o
		X = L
		Y = 1
		goto k
	}
	p = 0
z:
	q = 0
	if uint32(e) < 3 {
		x = q
		y = n
		z = I
		A = p
		goto d
	}
	r = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 6 {
		goto A
	}
	N = 3
	m.StepsLeft = b - 1
	O = Fn710(m, r, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O == 0 {
		U = r
		V = N
		goto l
	}
	s = O
B:
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if e != 3 {
		goto C
	}
	if P == 1 {
		Z = q
		aa = n
		goto g
	}
	goto h
p:
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == ap {
		goto i
	}
	m.StepsLeft = b - 1
	Fn699(m, 1, 8734689, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
r:
	G = E
	goto s
t:
	H = 0
	goto u
x:
	x = 0
	y = n
	z = I
	A = l
	goto d
k:
	f = 9
	g = Y
	h = W
	i = X
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	p = K
	goto z
y:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	J = as
	K = 0
	goto j
l:
	W = U
	X = V
	Y = 4
	goto k
A:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aw
	goto B
m:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if e != 5 {
		w = q
		goto e
	}
	v = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 6 {
		goto D
	}
	S = 5
	m.StepsLeft = b - 1
	T = Fn710(m, v, S)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T != 0 {
		w = T
		goto e
	}
	U = v
	V = S
	goto l
C:
	t = l0 + 96
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ay == 6 {
		goto E
	}
	Q = 4
	m.StepsLeft = b - 1
	R = Fn710(m, t, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if R != 0 {
		u = R
		goto m
	}
	f = 9
	g = 4
	h = t
	i = Q
	goto c
E:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	u = az
	goto m
D:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aD
	goto e
f:
	m.StepsLeft = b - 1
	Fn3104(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	B = Fn5034(m, ad+1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aR = Fn3189(m, d, B, aQ+1, c+8)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		ag = B
		goto n
	}
	m.StepsLeft = b - 1
	Fn4986(m, B)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3107(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto f
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ah = Fn3160(m, d, base.I32_extend8_s(z), base.I32_extend8_s(y), ab, aV, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3107(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ah == 0 {
		goto G
	}
	ai = ah
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	goto b
F:
	ae = 0
	m.StepsLeft = b - 1
	af = Fn3189(m, d, ae, ae, c+8)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if af != 0 {
		ag = af
		goto n
	}
	m.StepsLeft = b - 1
	Fn3107(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	m.StepsLeft = b - 1
	aY = Fn3161(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = aY
	goto H
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, aM, c, Z, j, e, y, t, aa, z, aN, aO, A, B, ab, ac int32
	var ad, C, ae, af, ag, aP, u, aQ, k, aR, aS, ah, aT, ai, l, D int32
	var aj, aU, ak, E, F, aV, g, h, n, al, am, an, G, o, H, p int32
	var I, ao, aW, aX, J, ap, aq, ar, K, L, aY, aZ, a0, as, at, au int32
	var N, q, O, r, P, av, a1, a2, Q, aw, ax, ay, R, S, a3, a4 int32
	var a5, az, aA, aB, a6, aC, v, a7, aD, f, a8, a9, s, T, aE, ba int32
	var aF, U, aG, w, x, bb, aH, bc, bd, aI, V, aJ, W, X, be, aK int32
	var bf, bg, bh, bi, bj, Y, bk, bl, aL, d int32
	i = 0
	aM = m.G0
	c = aM - 96
	m.G0 = c
	Z = *(*int32)(unsafe.Add(b, _consts[8]))
	if l1 != 0 {
		goto l
	}
m:
	if l2&2 == 0 {
		goto n
	}
	if l2&64 != 0 {
		goto o
	}
	aL = 57120464
p:
	d = aL
a:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
l:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	goto m
d:
	d = h
	goto a
n:
	if Z != 0 {
		goto q
	}
	j = 57620076
r:
	e = i
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = l0 + e
	t = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(uint32(t-48) < 10)|base.B2i32(uint32(t|32-97) < 26) == 0 {
		goto t
	}
u:
	e = e + 1
	goto s
q:
	j = Z
	goto r
v:
	z = 0
	if base.B2i32(t != 58)|base.B2i32(uint32(e) < 2) != 0 {
		f = i
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(y+1))))
	if aN == 47 {
		goto w
	}
x:
	if e != 4 {
		f = i
		goto c
	}
	A = 8926793
	B = l0
	ab = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ac == ad {
		goto z
	}
	af = ac - ad
A:
	if af == 0 {
		goto e
	}
	f = i
c:
	if l2&64 != 0 {
		d = 0
		goto a
	}
	a8 = *(*int32)(unsafe.Add(b, _consts[8]))
	if a8 == 0 {
		goto B
	}
	if f != 0 {
		d = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[9]))
	s = *(*int32)(unsafe.Add(b, uint32(a9)))
	T = *(*int32)(unsafe.Add(b, uint32(j)+16))
	aE = *(*int32)(unsafe.Add(b, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(b, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(b, uint32(T+(aE|ba)<<2)))
	if aF == -1 {
		goto f
	}
	U = aF + T
	aG = *(*int32)(unsafe.Add(b, uint32(U)+20))
	if aG == s {
		W = U
		goto g
	}
	w = U
	x = aG
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = *(*int32)(unsafe.Add(b, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bb != aE) != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(b, uint32(x)+12))
	bc = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if aH != bc {
		goto h
	}
	m.StepsLeft = a - 1
	bd = Fn24543(m, x+16, s+16, aH)
	b = m.M
	a = m.StepsLeft
	if bd == 0 {
		W = w
		goto g
	}
h:
	aI = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if aI == -1 {
		goto f
	}
	V = aI + T
	aJ = *(*int32)(unsafe.Add(b, uint32(V)+20))
	if aJ != s {
		w = V
		x = aJ
		goto C
	}
	W = V
g:
	X = W
D:
	if X != 0 {
		goto E
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn3111(m, 57120464, aK, l2, 2, 1, 15, 8586351, aK)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	d = 0
	goto a
t:
	aa = t - 43
	if base.B2i32(3 < uint32(aa))|base.B2i32(aa == 1) != 0 {
		goto v
	}
	goto u
F:
	if h == 0 {
		d = z
		goto a
	}
	if l2&8192 != 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if bg == 0 {
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(b, _consts[10])))
	if bh == 1 {
		goto G
	}
	if l2&8 == 0 {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn24281(m, 0, 2, 8969254, c+32)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	d = z
	goto a
e:
	m.StepsLeft = a - 1
	ag = Fn4556(m, j, l0, e)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	u = Fn5044(m, l0, e)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	k = u
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(u+e) {
		goto J
	}
	m.StepsLeft = a - 1
	ah = Fn4556(m, j, u, e)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto K
	}
	ai = 31
	if uint32(ai) <= uint32(e) {
		goto L
	}
	l = e
M:
	if l != 0 {
		goto N
	}
O:
	D = 0
	aj = c - -64
	*(*uint8)(unsafe.Add(b, uint32(aj+l))) = uint8(D)
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = aj
	m.StepsLeft = a - 1
	Fn24281(m, D, 2, 8908943, c+48)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ak = l
	E = D
	F = 0
P:
	m.StepsLeft = a - 1
	Fn4986(m, u)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if E == 0 {
		f = F
		goto c
	}
	g = ak
	h = F
	n = E
Q:
	al = 8708289
	if g == 0 {
		goto R
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if am != 0 {
		goto S
	}
	ar = al
T:
	K = ar
	L = 0
i:
	m.StepsLeft = a - 1
	aY = Fn24442(m, L)
	b = m.M
	a = m.StepsLeft
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	m.StepsLeft = a - 1
	a0 = Fn24442(m, aZ)
	b = m.M
	a = m.StepsLeft
	as = aY - a0
U:
	if as != 0 {
		goto F
	}
	at = 8973698
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if au != 0 {
		goto V
	}
	ay = at
W:
	R = ay
	S = 0
j:
	m.StepsLeft = a - 1
	a3 = Fn24442(m, S)
	b = m.M
	a = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	m.StepsLeft = a - 1
	a5 = Fn24442(m, a4)
	b = m.M
	a = m.StepsLeft
	az = a3 - a5
	if az == 0 {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l0+g+3))))
	if base.B2i32(aA == 0)|base.B2i32(aA == 47) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	aB = 0
	m.StepsLeft = a - 1
	Fn3111(m, 57120464, aB, l2, 2, 1, 44, 8527036, c)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	d = aB
	goto a
X:
	if l0 == 0 {
		f = i
		goto c
	}
	goto e
w:
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(y+2))))
	if aO == 47 {
		goto X
	}
	goto x
z:
	C = 1
	ae = ab - C
	if ae != 0 {
		A = A + C
		B = B + C
		ab = ae
		goto y
	}
	af = 0
	goto A
H:
	aP = *(*int32)(unsafe.Add(b, uint32(ag)))
	g = e
	h = aP
	n = l0
	goto Q
b:
	m.StepsLeft = a
	return 0
J:
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(aS)
	k = k + 1
	goto I
K:
	aT = *(*int32)(unsafe.Add(b, uint32(ah)))
	ak = e
	E = l0
	F = aT
	goto P
L:
	l = ai
	goto M
N:
	base.MemoryCopy(m, c - -64, l0, l)
	goto O
R:
	as = 0
	goto U
S:
	an = 1
	G = n + an
	o = al
	H = g - an
	p = am
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	ao = 0
	if base.B2i32(I == ao)|base.B2i32(H == ao) != 0 {
		K = o
		L = p
		goto i
	}
	if p != I {
		goto Z
	}
aa:
	J = 1
	ap = o + J
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aq != 0 {
		G = G + J
		o = ap
		H = H - J
		p = aq
		goto Y
	}
	ar = ap
	goto T
Z:
	m.StepsLeft = a - 1
	aW = Fn24442(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aX = Fn24442(m, I)
	b = m.M
	a = m.StepsLeft
	if aW != aX {
		K = o
		L = p
		goto i
	}
	goto aa
k:
	if l1 == 0 {
		f = h
		goto c
	}
	if az != 0 {
		goto ab
	}
	aC = 12
ac:
	v = aC + g + l0 + 1
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aD = v + 1
	if a7 == 47 {
		v = aD
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = aD - 2
	f = h
	goto c
V:
	N = l0 + 1
	q = at
	O = 16
	r = au
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	av = 0
	if base.B2i32(P == av)|base.B2i32(O == av) != 0 {
		R = q
		S = r
		goto j
	}
	if r != P {
		goto af
	}
ag:
	Q = 1
	aw = q + Q
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ax != 0 {
		N = N + Q
		q = aw
		O = O - Q
		r = ax
		goto ae
	}
	ay = aw
	goto W
af:
	m.StepsLeft = a - 1
	a1 = Fn24442(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a2 = Fn24442(m, P)
	b = m.M
	a = m.StepsLeft
	if a1 != a2 {
		R = q
		S = r
		goto j
	}
	goto ag
ab:
	aC = 1
	goto ac
B:
	d = 57120464
	goto a
f:
	X = 0
	goto D
E:
	be = *(*int32)(unsafe.Add(b, uint32(X)))
	d = be
	goto a
G:
	bi = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	if (bi|int32(uint32(l2)>>7))&1 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	if bj&1 != 0 {
		d = h
		goto a
	}
	Y = 0
	if l2&8 == Y {
		d = Y
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn24281(m, 0, 2, 8969390, c+16)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	d = Y
	goto a
o:
	aL = 0
	goto p
}
func Fn3526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, n, t, u, R, i, j, v, w, x, y, d, z, f, S, A int32
	var o, B, T, U, V, W, C, X, Y, Z, aa, ab, g, ac, ad, ae int32
	var af, ag, D, ah, ai, aj, p, ak, al, E, am, c, k, an, ao, ap int32
	var aq, ar, F, G, as, e, at, au, av, H, aw, I, ax, ay, J, az int32
	var l, aA, aB, aC, K, h, aD, aE, aF, L, aG, aH, q, aI, aJ, r int32
	var N, aK, aL, aM, aN, s, aO, O, aP, P, aQ, aR, aS int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if t == 12 {
		goto j
	}
	i = n
	j = t
k:
	if j == 7 {
		goto l
	}
	if j == 10 {
		goto m
	}
	y = j
	d = i
n:
	z = y & 255
	switch z - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(z) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3515(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4701(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aS + 56
j:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	i = u
	j = R
	goto k
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(an) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn4588(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aq&64 != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar - 1
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = l0 + F
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if as != 0 {
		l = G
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if at&64 != 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = av
s:
	m.StepsLeft = b - 1
	Fn3325(m, H, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 57623504
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ax&64 != 0 {
		l = I
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		l = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4620(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
l:
	c = i
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x == 7 {
		c = w
		goto c
	}
	y = x
	d = w
	goto n
f:
	m.StepsLeft = b - 1
	Fn3513(m, f, 0, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4424(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn3325(m, A, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 57623504
	goto f
o:
	m.StepsLeft = b - 1
	Fn3524(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B == 0 {
		goto t
	}
	if B != 10 {
		p = o
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	p = T + 8
	goto f
a:
	m.StepsLeft = b
	return 0
q:
	if j != 10 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Y = Fn3322(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	g = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if ad != 2 {
		c = d
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
	m.StepsLeft = b - 1
	Fn3307(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn4620(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aB == 10 {
		goto u
	}
	K = l
v:
	m.StepsLeft = b - 1
	h = Fn4606(m, aA, K)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if h == 0 {
		goto w
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aF != 0 {
		goto x
	}
y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aJ
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if N&65280 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	goto b
r:
	H = F
	goto s
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	K = aC + 8
	goto v
w:
	m.StepsLeft = b - 1
	Fn3315(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
x:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
	goto y
}
func Fn3588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, y, z, T, p, i, A, B, C, q, d, U, V, W, c int32
	var X, Y, Z, aa, ab, D, ac, E, F, ad, ae, G, af, g, e, ag int32
	var H, ah, ai, aj, ak, h, al, j, am, k, r, I, an, ao, f, ap int32
	var s, J, aq, ar, l, as, at, au, av, n, aw, t, ax, ay, u, K int32
	var az, aA, aB, v, aC, L, aD, N, aE, aF, aG, aH, w, aI, O, aJ int32
	var P, aK, aL, aM, aN, aO, x, aP, Q, aQ, R, aR, aS, aT int32
	_ = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y == 12 {
		goto k
	}
	p = y
	i = o
l:
	switch p&255 - 7 {
	case 0:
		g = i
		goto f
	default:
		q = p
		d = i
	case 3:
		goto m
	}
n:
	if q&255 == 8 {
		goto o
	}
	if uint32(q&255) <= 2 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ad != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3325(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 57623504
r:
	m.StepsLeft = b - 1
	Fn3583(m, d, G, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aI == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4701(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 1
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aP == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4701(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aT + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	p = T
	i = z
	goto l
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3586(m, h, l0+al, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto s
	}
	if r != 8 {
		goto t
	}
	I = l0 + k
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if an != 0 {
		f = I
		goto d
	}
	m.StepsLeft = b - 1
	Fn3325(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 57623504
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ap != 10 {
		l = j
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	J = s + 8
	aq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aq == 0 {
		l = J
		goto i
	}
	m.StepsLeft = b - 1
	Fn3575(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = J
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ay
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if K&65280 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
j:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aC == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4701(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ag) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	H = Fn4588(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		h = H
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj - 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ak
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		g = B
		goto f
	}
	q = C
	d = B
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3582(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	c = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Y != 2 {
		h = c
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	m.StepsLeft = b - 1
	Fn3307(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4620(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
q:
	G = F
	goto r
v:
	h = e
	goto c
s:
	f = l0 + k
	goto d
t:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = l
	goto u
}
func Fn3945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, ag, c, F, ah, p, G, H, ai, q, I, J, aj, K, d int32
	var ak, f, al, r, g, am, e, L, N, an, s, ao, ap, aq, ar, as int32
	var t, at, u, au, O, av, aw, ax, ay, h, P, az, aA, Q, R, aB int32
	var v, j, w, S, aC, T, x, U, l, n, aD, V, aE, aF, W, y int32
	var X, z, A, Y, aG, aH, B, aI, aJ, aK, i, aL, aM, o, aN, aO int32
	var aP, aQ, Z, aa, aR, ab, aS, C, aT, ac, aU, k, aV, D, E, aW int32
	var ad, aX, aY, aZ int32
	var a0 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ag
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ah
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if G == 12 {
		goto l
	}
	q = p
	I = G
m:
	switch I - 8 {
	case 0:
		K = q
		goto d
	default:
	case 2:
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+9)))
	if aS == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = aT - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	if ac != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aV != 12 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if ad&65280 == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
f:
	m.StepsLeft = b - 1
	Fn4701(m, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aZ + 28
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ae + af
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == al {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	m.StepsLeft = b - 1
	B = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 5, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if B == 0 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if Z == 15 {
		goto p
	}
	if Z != 0 {
		aa = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aj != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	q = H
	I = ai
	goto m
q:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= r {
		goto s
	}
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto t
	}
	v = h
u:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w+(S|aC)<<2)))
	if T == -1 {
		goto h
	}
	x = T + w
	U = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if U == j {
		z = x
		goto i
	}
	l = x
	n = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aD != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aE {
		goto j
	}
	m.StepsLeft = b - 1
	aF = Fn24543(m, n+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		z = l
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == -1 {
		goto h
	}
	y = W + w
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if X != j {
		l = y
		n = X
		goto v
	}
	z = y
i:
	A = z
w:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
s:
	g = r + d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if am == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 == 0 {
		goto x
	}
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if at == 8 {
		goto z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aw&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3291(m, e, 8401919)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
x:
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	if N == 0 {
		goto C
	}
	s = N
D:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == ao {
		goto E
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ap&8 == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	m.StepsLeft = b - 1
	as = Fn4447(m, ar, s)
	a = m.M
	b = m.StepsLeft
	t = as
k:
	if t != 0 {
		goto a
	}
	goto y
C:
	m.StepsLeft = b - 1
	an = Fn3254(m)
	a = m.M
	b = m.StepsLeft
	s = an
	goto D
E:
	t = 1
	goto k
F:
	t = 0
	goto k
z:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if O&65280 == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
	goto a
A:
	m.StepsLeft = b - 1
	Fn3289(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return 0
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if az&64 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = aA
H:
	m.StepsLeft = b - 1
	R = Fn4588(m, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	v = R
	goto u
G:
	Q = h
	goto H
h:
	A = 0
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	goto a
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	m.StepsLeft = b - 1
	i = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if c == i {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aQ == 0 {
		aa = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
I:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aM != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if aN != 1 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(i))) = a0
	m.StepsLeft = b - 1
	Fn5030(m, o)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, U, V, W, X, Y, Z, aa, ab, s, f, ac, k, j, g int32
	var ad, ae, t, af, ag, u, l, v, ah, w, h, x, y, z, A, B int32
	var C, D, E, F, ai, aj, G, n, H, I, o, ak, al, J, am, an int32
	var K, ao, ap, aq, ar, L, i, N, as, O, at, P, au, av, Q, p int32
	var aw, ax, ay, e, q, az, aA, aB, R, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, r, aP, S, T int32
	var aQ int64
	_, _, _, _, _ = ay, aD, aF, aJ, aL
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if V&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3302(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	if X == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if L != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&134479872 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = c
b:
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	if aO != 0 {
		goto l
	}
	T = l1 + 28
m:
	m.StepsLeft = b
	return T
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, c, K)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aq == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[17])) = l0
	goto d
a:
	m.StepsLeft = b
	return 0
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ac) < uint32(f) {
		goto q
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aj&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + f*28
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(f) < uint32(G) {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto t
	}
	J = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return am | 1
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ad&1 == 0 {
		goto v
	}
w:
	t = k << 4
	af = *(*int32)(unsafe.Add(a, uint32(j)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u = af + ag
	if g == u {
		goto x
	}
	h = c + t
	x = 0
	y = g - k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = h + (u-g)<<4
	A = 40
	B = h + A
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(z+A))) = C
	D = 32
	aQ = *(*int64)(unsafe.Add(a, uint32(h+D)))
	*(*int64)(unsafe.Add(a, uint32(z+D))) = aQ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	E = x | C
	F = y + 1
	if F != 0 {
		h = h - 16
		x = E
		y = F
		goto y
	}
	if E&65280 == 0 {
		goto f
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai | 524288
f:
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + g*28
	goto w
x:
	l = c + t + 41
	v = g - k
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto z
	}
	w = v + 1
	if w != 0 {
		l = l - 16
		v = w
		goto A
	}
	goto f
r:
	n = f<<4 + c + 56
	H = f - G
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	I = H + 1
	if I != 0 {
		n = n + 16
		H = I
		goto B
	}
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, _consts[19]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto u
o:
	m.StepsLeft = b - 1
	Fn3334(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto p
i:
	i = c + 48
	N = L
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if as == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	P = at - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4701(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	Q = N - 1
	if Q != 0 {
		i = i + 16
		N = Q
		goto C
	}
	goto j
k:
	if p&134217728 != 0 {
		goto D
	}
E:
	if p&262144 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = c
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3342(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
F:
	ay = 57623816
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[16])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[21])) = aA
	*(*int32)(unsafe.Add(a, _consts[20])) = q
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = aB - e
	if R == 16384 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	if 31 < uint32(aH) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	if R == aI {
		aJ = 57624924
		aK = *(*int32)(unsafe.Add(a, _consts[24]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
		*(*int32)(unsafe.Add(a, _consts[24])) = e
		aL = 57624928
		aM = *(*int32)(unsafe.Add(a, _consts[22]))
		*(*int32)(unsafe.Add(a, _consts[22])) = aM + 1
		goto b
	}
h:
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
G:
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	if 31 < uint32(aC) {
		goto h
	}
	aD = 57624932
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	aF = 57624936
	aG = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aG + 1
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if aP == 149 {
		T = r
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = r
	S = 57624192
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	m.StepsLeft = b
	return S
}
func Fn4215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, d, Y, Z, v, aa, ab, w, x, ac, ad, ae, f, af int32
	var y, ag, z, A, ah, ai, i, o, B, aj, C, p, D, j, k, ak int32
	var E, al, am, F, q, G, r, s, c, an, H, I, ao, ap, aq, J int32
	var K, L, N, O, ar, as, at, au, P, av, aw, ax, ay, t, Q, R int32
	var az, aA, aB, aC, aD, aE, aF, aG, u, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, S, h, l, aV, aW, n, T, U, V int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, g int32
	W = m.G0
	e = W - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = Y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == aa {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 6 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if af&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if y == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	z = *(*int32)(unsafe.Add(a, uint32(ag+y)))
	if z != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ah = Fn732(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = ah
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(B|aj)<<2)))
	if C == -1 {
		goto g
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == f {
		r = p
		goto h
	}
	j = p
	k = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ak != B) != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != al {
		goto i
	}
	m.StepsLeft = b - 1
	am = Fn24543(m, k+16, f+16, E)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		r = j
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == -1 {
		goto g
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != f {
		j = q
		k = G
		goto o
	}
	r = q
h:
	s = r
p:
	if s == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&1 != 0 {
		goto r
	}
	if I&4 != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aq = Fn4475(m, ap, H)
	a = m.M
	b = m.StepsLeft
	J = aq
t:
	K = J
u:
	if K == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P&2 != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = t & 2048
	R = 0
	if base.B2i32(Q == R)|t&16 == R {
		goto x
	}
	u = P
y:
	if u&268435456 == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(aH == 0)|u&4096 != 0 {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn735(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aM
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8836780, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a3)+8)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a4
	goto b
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + aW
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if T&65280 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&15 != 8 {
		goto A
	}
	V = 0
B:
	if V == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4706(m, n)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
j:
	g = l1 + 28
	goto b
k:
	ab = *(*int32)(unsafe.Add(a, uint32(v+4)))
	h = ab
	goto d
l:
	m.StepsLeft = b - 1
	Fn3290(m, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 0
		ae = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = ae
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	i = d + 132
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		i = A
		goto f
	}
	goto n
g:
	s = 0
	goto p
r:
	J = 1
	goto t
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = base.B2i32(ao == H)
	goto u
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L&4 != 0 {
		goto D
	}
	N = 8764289
E:
	if L&1 != 0 {
		goto F
	}
	O = N
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8836646, e+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = au
	goto b
D:
	N = 8674750
	goto E
F:
	O = 8803844
	goto G
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8398947, e+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ay
	goto b
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA == 2 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn3305(m, c, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == 2 {
		goto J
	}
K:
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	if aF != 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = aG
	goto y
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t | 16
	goto I
J:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE & -17
	goto K
c:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aN != 11 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn734(m, c, f, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 0
		aS = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aS
		goto b
	}
L:
	if Q != 0 {
		h = c
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = aT + aU
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	h = c
	goto d
A:
	V = U & 128
	goto B
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
	goto j
}
func Fn4229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, d, j, t, g, u, G, as, H, v, I, k, l, at int32
	var J, au, av, K, w, L, x, n, N, aw, O, P, ax, Q, ay, az int32
	var o, aA, aB, aC, R, aD, S, aE, T, U, p, aF, aG, h, V, aH int32
	var W, X, aI, Y, aJ, i, y, Z, aK, aa, z, ab, q, r, aL, ac int32
	var aM, aN, ad, A, ae, B, s, af, aO, ag, ah, aP, ai, aQ, aR, aj int32
	var C, D, E, aS, ak, aT, al, aU, aV, aW, am, an, aX, aY, F, aZ int32
	var ao, ap, a0, a1, a2, e, a3, a4, c int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 6 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az != 0 {
		goto p
	}
	if uint32(t) <= 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aj
	D = aR * 24
	E = aj + 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	aT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aT&64 != 0 {
		goto s
	}
	al = 262
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	m.StepsLeft = b - 1
	aU = Fn4758(m, j, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	if aU != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	if aW != 0 {
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 18 {
		goto u
	}
	if am == 34 {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 3
	c = l1 + 28
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	a3 = Fn3348(m, l0, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	c = a3
	goto a
o:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u+(G|as)<<2)))
	if H == -1 {
		goto i
	}
	v = H + u
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I == g {
		x = v
		goto j
	}
	k = v
	l = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(at != G) != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != au {
		goto k
	}
	m.StepsLeft = b - 1
	av = Fn24543(m, l+16, g+16, J)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		x = k
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto i
	}
	w = K + u
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L != g {
		k = w
		l = L
		goto w
	}
	x = w
j:
	n = x
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N != 18 {
		goto y
	}
	if n != 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if ax != 1 {
		c = P
		goto a
	}
	e = P
	goto b
i:
	n = 0
	goto x
A:
	if n == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if ay == 1 {
		e = Q
		goto b
	}
	c = Q
	goto a
y:
	if N == 34 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto C
	}
	O = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = O
	c = l1 + 28
	goto a
C:
	O = 3
	goto D
z:
	c = l1 + 56
	goto a
B:
	c = l1 + 56
	goto a
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a2
	goto a
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aZ != 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao != 18 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if a0 == 1 {
		e = ap
		goto b
	}
	c = ap
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto e
p:
	if t != 4 {
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA&4 != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = S + (aE|o)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto c
	}
	p = U + S
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aF {
		goto I
	}
J:
	T = p + 12
	goto H
K:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V != 18 {
		goto L
	}
	if h != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aI == 1 {
		e = X
		goto b
	}
	c = X
	goto a
d:
	goto K
c:
	h = 0
	goto d
G:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aB) <= uint32(o) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aC + o<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aD != 0 {
		h = R
		goto d
	}
	goto c
I:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aG == 0 {
		h = p
		goto d
	}
	goto J
N:
	if h == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aJ == 1 {
		e = Y
		goto b
	}
	c = Y
	goto a
L:
	if V == 34 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto P
	}
	W = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = W
	c = l1 + 28
	goto a
P:
	W = 3
	goto Q
M:
	c = l1 + 56
	goto a
O:
	c = l1 + 56
	goto a
q:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y+(Z|aK)<<2)))
	if aa == -1 {
		goto l
	}
	z = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ab == i {
		B = z
		goto m
	}
	q = z
	r = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aL != Z) != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aM {
		goto n
	}
	m.StepsLeft = b - 1
	aN = Fn24543(m, r+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = q
		goto m
	}
n:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ad == -1 {
		goto l
	}
	A = ad + y
	ae = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ae != i {
		q = A
		r = ae
		goto R
	}
	B = A
m:
	s = B
S:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af != 18 {
		goto T
	}
	if s != 0 {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aP == 1 {
		e = ah
		goto b
	}
	c = ah
	goto a
l:
	s = 0
	goto S
V:
	if s == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aQ == 1 {
		e = ai
		goto b
	}
	c = ai
	goto a
T:
	if af == 34 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto X
	}
	ag = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = ag
	c = l1 + 28
	goto a
X:
	ag = 3
	goto Y
U:
	c = l1 + 56
	goto a
W:
	c = l1 + 56
	goto a
u:
	c = l1 + 56
	goto a
f:
	F = 24
	C = C + F
	D = D - F
	E = E + F
	goto r
s:
	al = 6
	goto t
g:
	m.StepsLeft = b
	return 0
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aX == 1 {
		e = an
		goto b
	}
	c = an
	goto a
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 2
	c = l1 + 28
	goto a
E:
	if ao != 34 {
		goto Z
	}
	c = l1 + 56
	goto a
}
func Fn4498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, aX, af, aY, r, c, f, aZ, a0, ag, a1, a2, a3, a4, a5, o int32
	var C, a6, s, i, a7, a8, a9, ba, D, E, F, ah, ai, bb, aj, G int32
	var H, t, I, ak, bc, al, am, J, K, bd, an, be, ao, ap, aq, ar int32
	var bf, g, d, u, bg, bh, as, bi, bj, bk, bl, bm, p, L, bn, v int32
	var j, bo, bp, bq, br, N, O, P, at, au, bs, av, Q, R, w, S int32
	var aw, bt, ax, ay, T, U, az, bu, aA, aB, aC, aD, bv, e, bw, x int32
	var aE, bx, by, aF, bz, bA, bB, bC, bD, q, V, bE, y, k, bF, bG int32
	var bH, bI, W, X, Y, aG, aH, bJ, aI, Z, aa, z, ab, aJ, bK, aK int32
	var aL, ac, ad, aM, bL, aN, aO, aP, aQ, bM, h, aR, aS, ae, aT, aU int32
	var A, aV, B, aW, l int32
	n = 1612824704
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aX != 0 {
		l = n
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if af != 2 {
		goto h
	}
	if l1 == 0 {
		l = n
		goto d
	}
i:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if aY&16 != 0 {
		l = n
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f != 0 {
		goto j
	}
	ag = 0
k:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if a1 == 1 {
		goto l
	}
	ap = -486539265
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aq == 0 {
		g = f
		d = ap
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ar < 0 {
		g = f
		d = ap
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq+ar*24)))
	g = f
	d = bf
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto m
	}
	as = 0
n:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u)+25)))
	if bi == 1 {
		goto o
	}
	aB = -486539265
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aC == 0 {
		e = aB
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(as)))
	if aD < 0 {
		e = aB
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+aD*24)))
	e = bv
b:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bw == 3 {
		goto p
	}
	aR = 0
q:
	if e&64 != 0 {
		goto r
	}
	aS = 1073741952
s:
	if d&64 != 0 {
		goto t
	}
	ae = 1073741952
u:
	aT = ae | 32768
	if aR != 0 {
		goto v
	}
	aU = ae
w:
	if (e|d)&96 != 0 {
		goto x
	}
	A = aU
y:
	if e&991 != 0 {
		goto z
	}
	aV = A
A:
	if d&991 != 0 {
		goto B
	}
	B = A
C:
	if B&114688 != 0 {
		goto D
	}
	aW = B
E:
	l = aW
d:
	m.StepsLeft = b
	return l
h:
	if l1 == 0 {
		l = n
		goto d
	}
	if af == 3 {
		goto i
	}
	l = n
	goto d
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a0 = base.I32_div_s(r-aZ, int32(28))
	ag = f + a0*36
	goto k
l:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if a2&2 != 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a4 + a5<<4
G:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch C - 7 {
	case 0:
		goto H
	default:
	case 4:
		g = f
		d = -521143298
		goto a
	}
	an = int32(1) << (uint(C) % 32)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if be != 0 {
		g = f
		d = an
		goto a
	}
	if C == 6 {
		goto I
	}
	ao = an
J:
	g = f
	d = ao
	goto a
H:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if a6 != 0 {
		goto K
	}
	s = -2147483520
L:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if a7 == 0 {
		goto M
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a8&4 != 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = bb * 24
	H = aj
	t = s
	I = aj + 20
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		K = t
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ak != 0 {
		goto P
	}
	am = t
Q:
	J = 24
	G = G - J
	H = H + J
	t = am
	I = I + J
	goto O
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a3
	goto G
R:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = bd
	d = K
	goto a
K:
	s = -1073741696
	goto L
e:
	goto R
M:
	K = s | 536870912
	goto e
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	D = a9 << 4
	E = ba
	F = s | 2097152
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		K = F
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ah != 0 {
		goto T
	}
	ai = 0
U:
	D = D - 16
	E = E + 16
	F = F | ai
	goto S
T:
	ai = int32(1024) << (uint(ah) % 32)
	goto U
P:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if bc != 0 {
		goto V
	}
	al = 4194304
W:
	am = int32(int64(int32(1024)<<(uint(ak)%32))|int64(al)) | t
	goto Q
V:
	al = 8388608
	goto W
I:
	ao = -2147483584
	goto J
m:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bh = base.I32_div_s(u-bg, int32(28))
	as = g + bh*36
	goto n
o:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bj&2 != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bl + bm<<4
Y:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch L - 7 {
	case 0:
		goto Z
	default:
	case 4:
		e = -521143298
		goto b
	}
	az = int32(1) << (uint(L) % 32)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bu != 0 {
		e = az
		goto b
	}
	if L == 6 {
		goto aa
	}
	aA = az
ab:
	e = aA
	goto b
Z:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bn != 0 {
		goto ac
	}
	v = -2147483520
ad:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bo == 0 {
		goto ae
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bp&4 != 0 {
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Q = bs * 24
	R = av
	w = v
	S = av + 20
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		U = w
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aw != 0 {
		goto ah
	}
	ay = w
ai:
	T = 24
	Q = Q - T
	R = R + T
	w = ay
	S = S + T
	goto ag
X:
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bk
	goto Y
aj:
	e = U
	goto b
ac:
	v = -1073741696
	goto ad
f:
	goto aj
ae:
	U = v | 536870912
	goto f
af:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	N = bq << 4
	O = br
	P = v | 2097152
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		U = P
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if at != 0 {
		goto al
	}
	au = 0
am:
	N = N - 16
	O = O + 16
	P = P | au
	goto ak
al:
	au = int32(1024) << (uint(at) % 32)
	goto am
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if bt != 0 {
		goto an
	}
	ax = 4194304
ao:
	ay = int32(int64(int32(1024)<<(uint(aw)%32))|int64(ax)) | w
	goto ai
an:
	ax = 8388608
	goto ao
aa:
	aA = -2147483584
	goto ab
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE != 0 {
		goto ap
	}
	aF = 0
aq:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	if bz == 1 {
		goto ar
	}
	aO = -486539265
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aP == 0 {
		h = aO
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aQ < 0 {
		h = aO
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP+aQ*24)))
	h = bM
c:
	aR = base.B2i32(h&96 != 0)
	goto q
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = base.I32_div_s(x-bx, int32(28))
	aF = aE + by*36
	goto aq
ar:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bA&2 != 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bC + bD<<4
at:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch V - 7 {
	case 0:
		goto au
	default:
	case 4:
		h = -521143298
		goto c
	}
	aM = int32(1) << (uint(V) % 32)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bL != 0 {
		h = aM
		goto c
	}
	if V == 6 {
		goto av
	}
	aN = aM
aw:
	h = aN
	goto c
au:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bE != 0 {
		goto ax
	}
	y = -2147483520
ay:
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bF == 0 {
		goto az
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bG&4 != 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Z = bJ * 24
	aa = aI
	z = y
	ab = aI + 20
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		ad = z
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if aJ != 0 {
		goto aC
	}
	aL = z
aD:
	ac = 24
	Z = Z - ac
	aa = aa + ac
	z = aL
	ab = ab + ac
	goto aB
as:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bB
	goto at
aE:
	h = ad
	goto c
ax:
	y = -1073741696
	goto ay
g:
	goto aE
az:
	ad = y | 536870912
	goto g
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = bH << 4
	X = bI
	Y = y | 2097152
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		ad = Y
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aG != 0 {
		goto aG
	}
	aH = 0
aH:
	W = W - 16
	X = X + 16
	Y = Y | aH
	goto aF
aG:
	aH = int32(1024) << (uint(aG) % 32)
	goto aH
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bK != 0 {
		goto aI
	}
	aK = 4194304
aJ:
	aL = int32(int64(int32(1024)<<(uint(aJ)%32))|int64(aK)) | z
	goto aD
aI:
	aK = 8388608
	goto aJ
av:
	aN = -2147483584
	goto aw
r:
	aS = 1073856640
	goto s
t:
	ae = aS
	goto u
v:
	aU = aT
	goto w
x:
	A = aT
	goto y
z:
	aV = A | 16384
	goto A
B:
	B = aV
	goto C
D:
	aW = B | 2097152
	goto E
}
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, g, p, K, L, N, O, c, P, Q, d, q, R, r, i, s int32
	var l, S, T, U, t, V, u, W, X, Y, Z, aa, v, ab, ac, ad int32
	var ae, af, ag, w, ah, x, y, ai, aj, z, ak, al, am, an, ao, ap int32
	var A, aq, B, ar, j, k, n, h, as, C, e, D, at, o, au, av int32
	var aw, ax, E, ay, F, G, az, H, aA, I, aB, aC, f int32
	J = m.G0
	g = J - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L != 4 {
		c = l1
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = O | N
d:
	f = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P == 10 {
		goto l
	}
	d = l2
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if q != 8 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if v == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = 0
		goto b
	}
e:
	m.StepsLeft = b - 1
	ad = Fn4710(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if af != 1 {
		x = ad
		goto i
	}
	m.StepsLeft = b - 1
	Fn4731(m, 8389358, c, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		f = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K + 8
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Q + 8
	goto m
f:
	m.StepsLeft = b - 1
	h = Fn5034(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	e = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(e) < uint32(at) {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ay - e + 1
	if F != 0 {
		goto r
	}
s:
	if l0 != c {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4986(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto d
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aq
u:
	if l0 == c {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B | x
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ah
	goto i
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R != 6 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(i) < uint32(l) {
		goto x
	}
	if i != 1 {
		goto y
	}
	if l != 1 {
		j = c
		k = i
		n = d
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4986(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32((S|T)<<2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto d
x:
	j = d
	k = l
	n = c
	goto f
y:
	j = c
	k = i
	n = d
	goto f
a:
	m.StepsLeft = b
	return 0
t:
	if y != 8 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	z = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ak = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l0, c, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		f = 0
		goto b
	}
j:
	m.StepsLeft = b - 1
	am = Fn4710(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if ao != 1 {
		B = am
		goto u
	}
	m.StepsLeft = b - 1
	Fn4731(m, 8389358, c, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = A
	goto b
v:
	m.StepsLeft = b - 1
	Fn4702(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
q:
	o = 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+D+o))))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+e+o))))
	ax = au | aw
	*(*uint8)(unsafe.Add(a, uint32(e+h+o))) = uint8(ax)
	e = e + 1
	goto p
r:
	G = 16
	base.MemoryCopy(m, e+h+G, E+e+G, F)
	goto s
}
func Fn4777(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, d, b, D, h, i, j, E, F, G, H, I, J, K, k, L int32
	var l, N, O, n, P, o, Q, p, R, S, e, T, U, V, W, q int32
	var X, r, Y, Z, aa, s, ab, ac, ad, ae, af, ag, ah, t, u, ai int32
	var aj, ak, al, am, an, v, ao, w, x, ap, aq, ar, as, at, y, z int32
	var au, A, g, av, aw, ax, ay, B, f, az int32
	var aA, aB float64
	var aC, aD, aE int64
	C = m.G0
	d = C - 32
	m.G0 = d
	b = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch D - 2 {
	case 0, 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5, 7:
		goto e
	case 6:
		goto m
	case 8:
		goto n
	default:
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4519(m, 2, 8860634, 0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto a
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y == 10 {
		goto q
	}
	A = b
	g = y
r:
	switch g {
	case 0:
		B = 8620815
		goto f
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = c - 1
	ay = Fn688(m, g)
	a = m.M
	c = m.StepsLeft
	f = ay
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = c - 1
	Fn4527(m, 8518368, d)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
e:
	goto p
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if ai != 0 {
		goto v
	}
	w = t
	x = u
w:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+72))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, w, d+8, 19)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ah + 8
	goto d
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn4519(m, 2, 8860546, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	I = Fn4776(m, j, d+28, d+8)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	switch I - 4 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto A
	}
B:
	m.StepsLeft = c - 1
	Fn4519(m, 8192, 8769383, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if W != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto D
	}
	s = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	goto a
k:
	aA = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aA, float64(-1))
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h - 1
	if i < h {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
x:
	m.StepsLeft = c - 1
	Fn4519(m, 8192, 8803402, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		goto a
	}
b:
	m.StepsLeft = c
	return
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if P == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4986(m, R)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aB, float64(-1))
	goto a
y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4986(m, N)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if n != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = n - 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
A:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	r = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn4986(m, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
F:
	m.StepsLeft = c - 1
	Fn24569(m, e)
	a = m.M
	c = m.StepsLeft
	goto a
D:
	s = 6
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, b, b, d+8)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = v
	x = ao
	goto w
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	g = au
	goto r
f:
	f = B
	goto c
t:
	B = 8667609
	goto f
s:
	f = 8681756
	goto c
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f = ax + 16
	goto c
}
func Fn4817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aw, a0, a1, a2, ax, ay, a3, x, l, a4, a5, a6, a7, a8, n int32
	var a9, y, ba, az, bb, aA, bc, u, bd, be, bf, bg, o, d, bh, bi int32
	var bj, bk, bl, U, bm, bn, p, V, bo, bp, W, bq, br, bs, X, Y int32
	var bt, z, bu, bv, Z, bw, bx, by, bz, aa, bA, bB, bC, bD, ab, bE int32
	var bF, bG, bH, ac, bI, bJ, bK, bL, ad, bM, bN, bO, bP, ae, bQ, bR int32
	var bS, bT, af, aB, ag, bU, bV, bW, bX, ah, bY, bZ, b0, b1, ai, b2 int32
	var b3, b4, b5, c, f, e, A, b6, B, aj, C, b7, D, ak, E, b8 int32
	var aC, F, al, G, b9, aD, g, h, v, ca, H, am, cb, aE, aF, aG int32
	var aH, an, aI, ao, q, r, I, aJ, cc, aK, aL, aM, J, cd, K, ap int32
	var L, ce, N, aq, O, cf, aN, P, ar, Q, cg, aO, i, j, w, ch int32
	var R, as, ci, aP, aQ, aR, aS, at, aT, au, s, t, S, aU, cj, aV int32
	var aW, aX, T, ck, aY, cl, aZ, cm, cn, co, cp, cq, av int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&524288 != 0 {
		goto q
	}
	if k&4194304 != 0 {
		goto r
	}
	if k&16777216 == 0 {
		o = 0
		d = k
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	be = Fn4819(m, bd, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = be
	d = k
h:
	if d&262143 == 1022 {
		goto s
	}
	if d&32768 != 0 {
		goto t
	}
	Z = o
u:
	if d&4096 != 0 {
		goto v
	}
	aa = Z
w:
	if d&256 != 0 {
		goto x
	}
	ab = aa
y:
	if d&128 != 0 {
		goto z
	}
	ac = ab
A:
	if d&64 != 0 {
		goto B
	}
	ad = ac
C:
	if d&16 != 0 {
		goto D
	}
	ae = ad
E:
	if d&32 != 0 {
		goto F
	}
	af = ae
G:
	aB = 12
	if d&aB == aB {
		ag = 212
		goto k
	}
	if d&4 != 0 {
		ag = 240
		goto k
	}
	if d&8 == 0 {
		ah = af
		goto H
	}
	ag = 244
k:
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bU)))
	m.StepsLeft = b - 1
	bW = Fn4820(m, af, bV, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ah = bW
H:
	if d&16384 != 0 {
		goto I
	}
	ai = ah
J:
	if d&131072 != 0 {
		goto K
	}
	c = ai
L:
	if d&2 == 0 {
		goto M
	}
	if c == 0 {
		goto l
	}
	f = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = 0
	if base.B2i32(f&3 == A)|base.B2i32(e == A) == A {
		goto N
	}
	g = f
	h = e
	v = base.B2i32(e != A)
d:
	if v == 0 {
		goto m
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(124 == ca)|base.B2i32(uint32(h) < 4) == 0 {
		goto O
	}
	aI = g
	ao = h
P:
	if ao == 0 {
		goto m
	}
	q = aI
	r = ao
b:
	I = q
	aJ = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 124 == cc {
		goto R
	}
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		I = I + aK
		aJ = aL
		goto Q
	}
m:
	aM = 0
S:
	J = 0
	if base.B2i32(f&3 == J)|base.B2i32(e == J) == J {
		goto T
	}
	i = f
	j = e
	w = base.B2i32(e != J)
e:
	if w == 0 {
		goto n
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(38 == ch)|base.B2i32(uint32(j) < 4) == 0 {
		goto U
	}
	aT = i
	au = j
V:
	if au == 0 {
		goto n
	}
	s = aT
	t = au
c:
	S = s
	aU = t
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 38 == cj {
		goto X
	}
	aV = 1
	aW = aU - aV
	if aW != 0 {
		S = S + aV
		aU = aW
		goto W
	}
n:
	aX = 0
Y:
	if aM|aX != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	T = Fn4553(m, 8909304, 1, f, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aY&64 != 0 {
		av = T
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = cl - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		av = T
		goto i
	}
	if aY&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return T
q:
	aw = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a1 = Fn4818(m, aw, a0, aw)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		o = a1
		d = k
		goto h
	}
a:
	m.StepsLeft = b
	return 0
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	d = bg
	goto h
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = ax + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	x = 0
	l = ay
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay+a3<<3) <= uint32(l) {
		goto aa
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a4&8 != 0 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	n = Fn4819(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4820(m, x, n, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if az&64 != 0 {
		u = y
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = bb - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		u = y
		goto f
	}
	if az&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4986(m, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = y
f:
	x = u
	l = l + 8
	goto ab
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	a6 = Fn4818(m, x, a5, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = a6
	goto f
ad:
	m.StepsLeft = b - 1
	Fn24569(m, n)
	a = m.M
	b = m.StepsLeft
	u = y
	goto f
s:
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+252))
	m.StepsLeft = b - 1
	bj = Fn4820(m, o, bi, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return bj
t:
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	if l1 == 0 {
		z = U
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bm&1 != 0 {
		z = U
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[17]))
	p = bn
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if bo == 8 {
		goto af
	}
	if V != 0 {
		X = V
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != 0 {
		goto ag
	}
ah:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	p = bs
	goto ae
g:
	m.StepsLeft = b - 1
	bu = Fn4820(m, o, z, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Z = bu
	goto u
p:
	if Y == 0 {
		z = U
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	z = bt
	goto g
o:
	Y = 0
	goto p
ai:
	Y = X
	goto p
j:
	goto ai
af:
	bp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = bp
	goto j
ag:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bq != 1 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if br != 0 {
		X = 0
		goto j
	}
	goto ah
v:
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+224))
	m.StepsLeft = b - 1
	by = Fn4820(m, Z, bx, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = by
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn4820(m, aa, bB, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = bC
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+184))
	m.StepsLeft = b - 1
	bG = Fn4820(m, ab, bF, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = bG
	goto A
B:
	bI = *(*int32)(unsafe.Add(a, _consts[9]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+120))
	m.StepsLeft = b - 1
	bK = Fn4820(m, ac, bJ, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = bK
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+216))
	m.StepsLeft = b - 1
	bO = Fn4820(m, ad, bN, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = bO
	goto E
F:
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+220))
	m.StepsLeft = b - 1
	bS = Fn4820(m, ae, bR, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = bS
	goto G
I:
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+232))
	m.StepsLeft = b - 1
	b0 = Fn4820(m, ah, bZ, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = b0
	goto J
K:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+236))
	m.StepsLeft = b - 1
	b4 = Fn4820(m, ai, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = b4
	goto L
M:
	m.StepsLeft = b
	return c
i:
	m.StepsLeft = b
	return av
l:
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+248))
	m.StepsLeft = b - 1
	cp = Fn4820(m, c, co, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	av = cp
	goto i
N:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b6 == 124 {
		goto aj
	}
	B = e - 1
	aj = 0
	C = c + 17
	if base.B2i32(C&3 == aj)|base.B2i32(B == aj) != 0 {
		g = C
		h = B
		v = base.B2i32(B != aj)
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if b7 == 124 {
		q = C
		r = B
		goto b
	}
	D = e - 2
	ak = 0
	E = c + 18
	if base.B2i32(E&3 == ak)|base.B2i32(D == ak) != 0 {
		g = E
		h = D
		v = base.B2i32(D != ak)
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b8 == 124 {
		q = E
		r = D
		goto b
	}
	aC = 3
	F = e - aC
	al = 0
	G = c + 19
	if base.B2i32(G&aC == al)|base.B2i32(F == al) != 0 {
		g = G
		h = F
		v = base.B2i32(F != al)
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b9 == 124 {
		q = G
		r = F
		goto b
	}
	aD = e - 4
	g = c + 20
	h = aD
	v = base.B2i32(aD != 0)
	goto d
aj:
	q = f
	r = e
	goto b
O:
	H = g
	am = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = cb ^ 2088533116
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		q = H
		r = am
		goto b
	}
	aG = 4
	aH = H + aG
	an = am - aG
	if 3 < uint32(an) {
		H = aH
		am = an
		goto ak
	}
	aI = aH
	ao = an
	goto P
R:
	aM = I
	goto S
T:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cd == 38 {
		goto al
	}
	K = e - 1
	ap = 0
	L = c + 17
	if base.B2i32(L&3 == ap)|base.B2i32(K == ap) != 0 {
		i = L
		j = K
		w = base.B2i32(K != ap)
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ce == 38 {
		s = L
		t = K
		goto c
	}
	N = e - 2
	aq = 0
	O = c + 18
	if base.B2i32(O&3 == aq)|base.B2i32(N == aq) != 0 {
		i = O
		j = N
		w = base.B2i32(N != aq)
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cf == 38 {
		s = O
		t = N
		goto c
	}
	aN = 3
	P = e - aN
	ar = 0
	Q = c + 19
	if base.B2i32(Q&aN == ar)|base.B2i32(P == ar) != 0 {
		i = Q
		j = P
		w = base.B2i32(P != ar)
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cg == 38 {
		s = Q
		t = P
		goto c
	}
	aO = e - 4
	i = c + 20
	j = aO
	w = base.B2i32(aO != 0)
	goto e
al:
	s = f
	t = e
	goto c
U:
	R = i
	as = j
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = ci ^ 640034342
	aQ = -2139062144
	if (16843008-aP|aP)&aQ != aQ {
		s = R
		t = as
		goto c
	}
	aR = 4
	aS = R + aR
	at = as - aR
	if 3 < uint32(at) {
		R = aS
		as = at
		goto am
	}
	aT = aS
	au = at
	goto V
X:
	aX = S
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn24569(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
}
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, bg, al, g, am, x, y, an, bh, ao, h, z, ap, A, B, aq int32
	var bi, ar, i, d, C, as, j, at, bj, au, av, aw, bk, bl, ax, D int32
	var bm, bn, E, ay, F, G, az, bo, aA, k, bp, bq, br, H, l, bs int32
	var I, aB, J, aC, aD, bt, bu, aE, n, aF, K, L, aG, bv, aH, o int32
	var N, aI, O, P, aJ, bw, aK, p, Q, aL, R, S, aM, bx, aN, q int32
	var r, aO, s, by, aP, bz, aQ, t, u, aR, T, U, bA, bB, aS, bC int32
	var aT, aU, aV, aW, V, aX, W, X, bD, bE, aY, bF, aZ, a0, a1, a2 int32
	var v, Y, bG, bH, w, c, bI, a3, a4, bJ, bK, Z, aa, ab, ac, ad int32
	var a5, bL, a6, e, a7, bM, a8, ae, af, ag, ah, ai, a9, bN, ba, f int32
	var bb, aj, bc, bO, bd, bP, be, bQ, bR, bf, bS, bT int32
	ak = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ak == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if bg != 0 {
		goto a
	}
	if 2 <= uint32(l3) {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	if g == 0 {
		goto o
	}
	am = 8619981
	if g == am {
		goto v
	}
	if g == 0 {
		goto w
	}
	x = g
	y = am
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if an != bh {
		goto y
	}
	ao = 1
	if an != 0 {
		x = x + ao
		y = y + ao
		goto x
	}
	h = 1
h:
	if h != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ap = 8796323
	if z == ap {
		goto z
	}
	if z == 0 {
		goto A
	}
	A = z
	B = ap
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aq != bi {
		goto C
	}
	ar = 1
	if aq != 0 {
		A = A + ar
		B = B + ar
		goto B
	}
	i = 1
i:
	if i == 0 {
		H = l1
		l = l2
		goto D
	}
o:
	if l2 <= 0 {
		goto a
	}
	d = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
	if base.B2i32(C != 32)&(base.B2i32(C == 11)|base.B2i32(uint32((C-14)&255) < 251)) != 0 {
		goto F
	}
	as = d + 1
	if l2 != as {
		d = as
		goto E
	}
	j = l2
G:
	at = *(*int32)(unsafe.Add(b, uint32(l0)))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if bj == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(b, uint32(at)+68))
	if av == 0 {
		goto p
	}
	aw = av
I:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, bk, l1, j)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
p:
	ax = l1 + j
	D = l2 - j
J:
	if D <= 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	if bm&67117056 != 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(b, _consts[30]))
	if bn == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ay = 8796323
	if E == ay {
		goto K
	}
	if E == 0 {
		goto L
	}
	F = E
	G = ay
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if az != bo {
		goto N
	}
	aA = 1
	if az != 0 {
		F = F + aA
		G = G + aA
		goto M
	}
	k = 1
j:
	if k != 0 {
		goto O
	}
P:
	m.StepsLeft = a - 1
	Fn5274(m, l0, 8564689)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
q:
	br = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if 1 < br {
		goto a
	}
	H = ax
	l = D
D:
	if l3 != 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if bs != 0 {
		goto k
	}
	if 0 < l {
		goto Q
	}
R:
	bt = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	bu = *(*int32)(unsafe.Add(b, uint32(bt)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	if aE == 0 {
		goto b
	}
	if aE != 60 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	if n == 0 {
		goto b
	}
	aF = 8619981
	if n == aF {
		goto S
	}
	if n == 0 {
		goto T
	}
	K = n
	L = aF
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aG != bv {
		goto V
	}
	aH = 1
	if aG != 0 {
		K = K + aH
		L = L + aH
		goto U
	}
	o = 1
l:
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	aI = 8796323
	if N == aI {
		goto W
	}
	if N == 0 {
		goto X
	}
	O = N
	P = aI
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if aJ != bw {
		goto Z
	}
	aK = 1
	if aJ != 0 {
		O = O + aK
		P = P + aK
		goto Y
	}
	p = 1
m:
	if p != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	aL = 8407072
	if Q == aL {
		goto aa
	}
	if Q == 0 {
		goto ab
	}
	R = Q
	S = aL
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aM != bx {
		goto ad
	}
	aN = 1
	if aM != 0 {
		R = R + aN
		S = S + aN
		goto ac
	}
	q = 1
n:
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r == 0 {
		goto e
	}
	if r == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if aO != 0 {
		goto af
	}
ag:
	bz = *(*int32)(unsafe.Add(b, uint32(r)+44))
	aQ = bz
ah:
	t = aQ
ai:
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(t)+52))
	if u == 0 {
		goto e
	}
	aR = 8866414
	if u != aR {
		goto aj
	}
ak:
	aV = 0
al:
	aW = aV
am:
	if aW == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(t)+52))
	aX = 8866391
	if V != aX {
		goto an
	}
ao:
	a1 = 0
ap:
	a2 = a1
aq:
	if a2 == 0 {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if v == 0 {
		goto c
	}
	Y = 0
	if v == Y {
		w = Y
		goto r
	}
	bG = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if bG == 18 {
		w = Y
		goto r
	}
	bH = *(*int32)(unsafe.Add(b, uint32(v)+16))
	w = bH
r:
	if w != 0 {
		goto ar
	}
as:
	a4 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	bJ = *(*int32)(unsafe.Add(b, uint32(a4)+4))
	if bJ != 1 {
		goto at
	}
au:
	Z = -212
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+184))
	ab = *(*int32)(unsafe.Add(b, uint32(Z)+uint32(_consts[31])))
	if aa == ab {
		goto aw
	}
	if aa == 0 {
		goto ax
	}
	if ab == 0 {
		goto ay
	}
	ac = aa
	ad = ab
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a5 != bL {
		goto aA
	}
	a6 = 1
	if a5 != 0 {
		ac = ac + a6
		ad = ad + a6
		goto az
	}
	e = 1
f:
	if e != 0 {
		goto c
	}
	a7 = Z + 4
	if a7 != 0 {
		Z = a7
		goto av
	}
	aj = 1
s:
	bc = aj
aB:
	if bc <= 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(b, uint32(l0)))
	bd = *(*int32)(unsafe.Add(b, uint32(bO)+72))
	if bd == 0 {
		goto a
	}
	bf = bd
aC:
	bS = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[bf].(func(*base.Module, int32, int32, int32))(m, bS, H, l)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
aD:
	bQ = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, bQ, l1, l2)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	goto a
t:
	al = *(*int32)(unsafe.Add(b, uint32(ak)+100))
	if al != 0 {
		goto aD
	}
	goto u
v:
	h = 1
	goto h
w:
	h = 0
	goto h
y:
	h = 0
	goto h
z:
	i = 1
	goto i
A:
	i = 0
	goto i
C:
	i = 0
	goto i
F:
	if d == 0 {
		ax = l1
		D = l2
		goto J
	}
	j = d
	goto G
H:
	au = *(*int32)(unsafe.Add(b, uint32(at)+72))
	if au != 0 {
		aw = au
		goto I
	}
	goto p
d:
	m.StepsLeft = a
	return
K:
	k = 1
	goto j
L:
	k = 0
	goto j
N:
	k = 0
	goto j
O:
	m.StepsLeft = a - 1
	Fn5273(m, l0, 8564689)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	goto P
k:
	bP = *(*int32)(unsafe.Add(b, uint32(l0)))
	be = *(*int32)(unsafe.Add(b, uint32(bP)+68))
	if be == 0 {
		goto a
	}
	bf = be
	goto aC
c:
	bc = 0
	goto aB
Q:
	I = H
	aB = l
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if J != 32 {
		goto aF
	}
aG:
	aC = 1
	aD = aB - aC
	if aD != 0 {
		I = I + aC
		aB = aD
		goto aE
	}
	goto R
aF:
	if base.B2i32(J == 11)|base.B2i32(uint32((J-14)&255) < 251) != 0 {
		aj = -1
		goto s
	}
	goto aG
b:
	aj = 1
	goto s
S:
	o = 1
	goto l
T:
	o = 0
	goto l
V:
	o = 0
	goto l
W:
	p = 1
	goto m
X:
	p = 0
	goto m
Z:
	p = 0
	goto m
aa:
	q = 1
	goto n
ab:
	q = 0
	goto n
ad:
	q = 0
	goto n
ae:
	t = 0
	goto ai
af:
	s = aO
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if by == 14 {
		aQ = s
		goto ah
	}
	aP = *(*int32)(unsafe.Add(b, uint32(s)+24))
	if aP != 0 {
		s = aP
		goto aH
	}
	goto ag
aj:
	if u == 0 {
		goto aI
	}
	T = u
	U = aR
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[32]))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aS)+uint32(_consts[32]))))
	aT = bB - bC
	if aT != 0 {
		aV = aT
		goto al
	}
	aU = 1
	if aS != 0 {
		T = T + aU
		U = U + aU
		goto aJ
	}
	goto ak
aI:
	aW = -1
	goto am
an:
	if V == 0 {
		goto aK
	}
	W = V
	X = aX
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+uint32(_consts[32]))))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(aY)+uint32(_consts[32]))))
	aZ = bE - bF
	if aZ != 0 {
		a1 = aZ
		goto ap
	}
	a0 = 1
	if aY != 0 {
		W = W + a0
		X = X + a0
		goto aL
	}
	goto ao
aK:
	a2 = -1
	goto aq
aM:
	if c == 0 {
		goto aN
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+4))
	a8 = base.B2i32(bM == 3)
aO:
	if a8 != 0 {
		goto c
	}
	ae = -212
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(ae)+uint32(_consts[31])))
	if af == ag {
		goto aQ
	}
	if af == 0 {
		goto aR
	}
	if ag == 0 {
		goto aS
	}
	ah = af
	ai = ag
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if a9 != bN {
		goto aU
	}
	ba = 1
	if a9 != 0 {
		ah = ah + ba
		ai = ai + ba
		goto aT
	}
	f = 1
g:
	if f != 0 {
		goto c
	}
	bb = ae + 4
	if bb != 0 {
		ae = bb
		goto aP
	}
	goto b
ar:
	c = w
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bI != 8 {
		goto aM
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if a3 != 0 {
		c = a3
		goto aV
	}
	goto as
at:
	bK = *(*int32)(unsafe.Add(b, uint32(a4)+40))
	if bK != 0 {
		goto c
	}
	goto au
aw:
	e = 1
	goto f
ax:
	e = 0
	goto f
ay:
	e = 0
	goto f
aA:
	e = 0
	goto f
aN:
	a8 = 0
	goto aO
aQ:
	f = 1
	goto g
aR:
	f = 0
	goto g
aS:
	f = 0
	goto g
aU:
	f = 0
	goto g
}
func Fn5679(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ak, al, A, B, n, C, c, D, o, am, l, an, ao, ap, aq int32
	var p, q, r, s, E, ar, F, i, as, G, at, H, au, av, I, aw int32
	var ax, ay, az, J, K, d, aA, L, N, O, P, t, aB, aC, u, aD int32
	var aE, Q, v, R, S, aF, T, U, V, W, w, j, aG, e, aH, X int32
	var aI, Y, aJ, aK, Z, aL, aM, aN, aO, aP, f, aa, aQ, ab, aR, aS int32
	var ac, aT, aU, ad, ae, x, k, aV, g, aW, af, aX, ag, aY, aZ, ah int32
	var a0, a1, a2, a3, a4, h, ai, y, aj int32
	z = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak <= z {
		y = l0
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = al
	n = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = n << 2
	c = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if base.B2i32(A <= 0) == 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K < d {
		goto m
	}
	if d <= 0 {
		goto n
	}
	if 9999999 < uint32(d) {
		goto h
	}
	L = 10000000
	N = 1
	O = int32(uint32(d+N) >> (uint(N) % 32))
	if uint32(L-O) < uint32(d) {
		goto o
	}
	P = O + d
p:
	t = P
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	u = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, aB, t<<2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = u
	v = aE
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(Q+v<<2))) = c
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(R+C))) = 0
	S = n + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S < aF {
		B = R
		n = S
		goto j
	}
	y = l0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	aj = y
s:
	m.StepsLeft = b
	return aj
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto t
	}
u:
	ac = 0
	aT = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad <= 0 {
		aj = ac
		goto s
	}
	ae = 0
	x = ac
	k = ad
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(aV+x)))
	if g == 0 {
		h = k
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW != 18 {
		h = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af == 0 {
		h = k
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aX == 18 {
		h = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ag != 0 {
		goto w
	}
x:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ah != 0 {
		goto y
	}
i:
	a2 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = a4
c:
	ai = ae + 1
	if ai < h {
		ae = ai
		x = x + 4
		k = h
		goto v
	}
	y = 0
	goto g
k:
	D = A
	o = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(am+o)))
	if l == c {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if an != 18 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao != 18 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != aq {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == q {
		goto A
	}
	if p == 0 {
		goto B
	}
	if q == 0 {
		goto C
	}
	r = p
	s = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if E != ar {
		goto E
	}
	F = 1
	if E != 0 {
		r = r + F
		s = s + F
		goto D
	}
	i = 1
e:
	if i == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 18 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if at == 18 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		goto H
	}
I:
	ay = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
d:
	J = D - 1
	if J != 0 {
		D = J
		o = o + 4
		goto z
	}
	goto l
A:
	i = 1
	goto e
B:
	i = 0
	goto e
C:
	i = 0
	goto e
E:
	i = 0
	goto e
F:
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		goto G
	}
a:
	m.StepsLeft = b
	return 0
H:
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto I
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = aA
	v = K
	goto r
n:
	t = 10
	goto q
o:
	P = L
	goto p
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < U {
		goto J
	}
	ab = T
K:
	aR = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto u
J:
	V = 0
	W = V
	w = V
	j = U
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aG+w)))
	if e == 0 {
		f = j
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != 18 {
		f = j
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		f = j
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aI == 18 {
		f = j
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != 0 {
		goto M
	}
N:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z != 0 {
		goto O
	}
P:
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aP
f:
	aa = W + 1
	if aa < f {
		W = aa
		w = w + 4
		j = f
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = aQ
	goto K
M:
	aJ = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto N
O:
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto P
w:
	aY = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto x
y:
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn6019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, c, B, e, g, ad, C, q, h, ae, D, E, r, F, s, G int32
	var H, t, u, af, ag, ah, v, ai, I, aj, ak, al, am, an, ao, f int32
	var ap, k, aq, J, ar, as, at, au, w, av, aw, x, ax, K, ay, l int32
	var az, aA, aB, aC, aD, aE, L, aF, aG, aH, i, N, O, aI, aJ, y int32
	var P, aK, Q, aL, aM, R, n, S, aN, aO, aP, aQ, T, aR, aS, aT int32
	var aU, U, aV, aW, z, V, A, W, aX, aY, X, aZ, Y, a0, j, a1 int32
	var Z, a2, a3, a4, a5, a6, aa, a7, a8, o, p, a9, ba, bb, bc, d int32
	var bd, be, bf, ab int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = l1
	B = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = B
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e == B {
		goto n
	}
	g = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	C = ad - 9
	if base.B2i32(23 < uint32(C))|base.B2i32(int32(1)<<(uint(C)%32)&8388627 == 0) != 0 {
		goto p
	}
	g = g + 1
	goto o
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return ab
m:
	ab = -1
	goto d
b:
	bd = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	be = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	bf = *(*int32)(unsafe.Add(b, uint32(bd+be<<2)))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = bf
	ab = d
	goto d
e:
	p = 0
	m.StepsLeft = a - 1
	Fn5874(m, l0, 1851, p, K, 8579249, o, p, p, p)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if o != 0 {
		goto q
	}
f:
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = bc
	goto b
g:
	m.StepsLeft = a - 1
	a7 = Fn5092(m, aa, 8994174)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = a7
	goto e
h:
	W = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = W
	m.StepsLeft = a - 1
	Fn5884(m, c+12, l0, W)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	X = Fn5092(m, aY, 8587377)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = X
	m.StepsLeft = a - 1
	Y = Fn5092(m, X, 9071009)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Y
	j = 0
	m.StepsLeft = a - 1
	Fn5875(m, l0, 2, 1852, j, j, Y, V, j, j, j)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if Z != 0 {
		goto r
	}
s:
	if A != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = a6
	goto b
i:
	V = z
	A = z
	goto h
j:
	m.StepsLeft = a - 1
	aV = Fn5092(m, U, 8994174)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = aV
	goto i
k:
	if u != -1 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn5872(m, l0, 8587598, 9011861)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = -1
	goto b
n:
	u = -1
	goto k
p:
	q = 1
	m.StepsLeft = a - 1
	h = Fn6119(m, g, -1, q)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(h == 0)|base.B2i32(g == h) != 0 {
		t = q
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ae == 58 {
		goto w
	}
	F = h
x:
	s = F
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	H = G - 9
	if base.B2i32(23 < uint32(H))|base.B2i32(int32(1)<<(uint(H)%32)&8388627 == 0) != 0 {
		goto z
	}
	s = s + 1
	goto y
c:
	u = t
	goto k
w:
	D = 1
	E = h + D
	m.StepsLeft = a - 1
	r = Fn6119(m, E, -1, D)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(r == 0)|base.B2i32(E == r) != 0 {
		t = q
		goto c
	}
	F = r
	goto x
z:
	t = base.B2i32(G&255 != 0)
	goto c
v:
	if 0 < u {
		goto A
	}
	m.StepsLeft = a - 1
	v = Fn5435(m, e, c+8)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if v == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	al = Fn5558(m, I, v, -1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = al
C:
	ap = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	k = Fn5877(m, l0, ap)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if J == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ar].(func(*base.Module, int32))(m, J)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	at = Fn6035(m, 21)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn5874(m, l0, 1824, 0, at, 8695477, e, w, w, w)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 2
	goto b
A:
	m.StepsLeft = a - 1
	af = Fn6035(m, 21)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5880(m, l0, 1824, 0, e, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		d = 1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
B:
	m.StepsLeft = a - 1
	aj = Fn5558(m, I, e, -1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto C
l:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	x = Fn5919(m, aw, f, k)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	if x == 0 {
		goto D
	}
	i = 0
	if l3 == i {
		d = i
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l3)+48))
	if N&2048 == 0 {
		goto E
	}
F:
	y = 2
G:
	P = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	if N&4096 == 0 {
		goto H
	}
I:
	Q = y | 1
J:
	m.StepsLeft = a - 1
	aL = Fn6008(m, l0, x, P, Q)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = i
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = *(*int32)(unsafe.Add(b, uint32(R)+8))
	S = *(*int32)(unsafe.Add(b, uint32(R)+112))
	if S == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aN = Fn5078(m, 8389528)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn5092(m, aN, S)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn5092(m, aP, 8389356)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if n == 0 {
		U = T
		goto j
	}
	m.StepsLeft = a - 1
	aS = Fn5092(m, T, n)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = aS
	goto i
D:
	m.StepsLeft = a - 1
	K = Fn6035(m, 21)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if k == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	aB = Fn5078(m, 8389528)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn5092(m, aB, k)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn5092(m, aD, 8389356)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if f == 0 {
		aa = L
		goto g
	}
	m.StepsLeft = a - 1
	aG = Fn5092(m, L, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = aG
	goto e
L:
	if f == 0 {
		goto M
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5874(m, l0, 1851, l, K, 8579249, f, l, l, l)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	d = aA
	goto b
M:
	aa = 0
	goto g
E:
	O = 0
	aI = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI)+50)))
	if aJ&4 == O {
		y = O
		goto G
	}
	goto F
H:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(P)+50)))
	if aK&8 == 0 {
		Q = y
		goto J
	}
	goto I
K:
	if n != 0 {
		V = n
		A = i
		goto h
	}
	U = i
	goto j
r:
	a2 = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, Z)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto s
t:
	a4 = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, A)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto u
q:
	ba = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[ba].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6153(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, g, U, V, W, X, Y, Z, f, h, aa, ab, i, ac, z int32
	var ad, ae, af, ag, ah, q, ai, j, aj, ak, al, A, c, r, B, am int32
	var an, ao, C, k, s, l, n, D, ap, aq, ar, as, at, au, e, t int32
	var av, aw, E, ax, ay, az, aA, F, u, v, aB, G, H, aC, aD, aE int32
	var aF, o, I, J, K, aG, L, p, N, O, w, P, Q, aH, R, x int32
	var S, y, aI int32
	_, _, _, _, _ = X, af, am, as, az
	T = m.G0
	d = T - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+52)))
	if U&64 != 0 {
		f = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 249 < V-W {
		f = g
		goto e
	}
	m.StepsLeft = b - 1
	X = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = Z
e:
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa == 60 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 9055395
	i = 0
	m.StepsLeft = b - 1
	Fn6067(m, l0, 1, 74, 3, i, i, i, i, 8527715, d+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	z = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h + z
	ad = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ad + z
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ae == 0 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	q = Fn6154(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+52)))
	if aj&64 != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+20))
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 249 < ak-al {
		goto g
	}
	A = 0
o:
	c = j
	r = A
	B = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = C
	s = C
	l = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n == 32 {
		goto b
	}
	if 2 <= uint32((n-9)&255) {
		goto r
	}
	if n != 10 {
		goto b
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap + D
s:
	R = l + 1
	if R < l {
		goto t
	}
	x = R
u:
	S = 1
	y = k + S
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aI != 0 {
		k = y
		s = s + S
		l = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	r = 0
	B = x
	goto h
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ab == 47 {
		goto l
	}
	goto k
m:
	m.StepsLeft = b - 1
	af = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
g:
	A = 1
	goto o
p:
	m.StepsLeft = b - 1
	am = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = ao
	r = 1
	goto h
b:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH + 1
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if l < 5 {
		e = c
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if aq&64 != 0 {
		e = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < ar-s {
		e = c
		goto c
	}
	m.StepsLeft = b - 1
	as = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = au
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if av != 62 {
		goto w
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t + E
	ax = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax + E
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ay != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn6072(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	if q != 1 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if H == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aC != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < o {
		goto z
	}
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if p <= 0 {
		goto f
	}
	N = 1
	O = p - N
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = O
	w = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	P = 2
	*(*int32)(unsafe.Add(a, uint32(w+O<<(uint(P)%32)))) = -1
	if p == N {
		goto B
	}
	Q = w + p<<(uint(P)%32) - 8
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = Q
	goto f
r:
	if n != 13 {
		goto v
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn6070(m, l0, 73, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if q != 0 {
		goto D
	}
	u = 8710788
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	m.StepsLeft = b - 1
	Fn6067(m, l0, 1, 76, 3, F, u, v, v, 9046966, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto y
D:
	u = q
	goto E
z:
	I = 1
	J = o - I
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if o != I {
		goto F
	}
	L = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = L
	*(*int32)(unsafe.Add(a, uint32(K+J<<2))) = 0
	goto A
F:
	aG = *(*int32)(unsafe.Add(a, uint32(K+o<<2-8)))
	L = aG
	goto G
B:
	Q = w
	goto C
t:
	x = 2147483647
	goto u
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, ac, c, d, g, F, ad, r, h, G, ae, f, i, s, l, t int32
	var H, n, I, af, u, J, ag, v, K, L, ah, w, N, ai, x, y int32
	var O, aj, P, ak, al, Q, z, e, j, R, S, T, am, A, U, an int32
	var B, V, W, ao, o, X, ap, p, q, Y, Z, aa, C, ab, D, aq int32
	var ar, as, k int32
	E = 0
	if l0 == E {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if ac&2 == 0 {
		goto c
	}
	c = 10830144
g:
	if l3 <= 0 {
		goto h
	}
	d = l3
	g = l2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if F < 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F+c))))
	if ad != 224 {
		goto d
	}
	r = 1
	if r < d {
		d = d - r
		g = g + r
		goto i
	}
	m.StepsLeft = b
	return 0
c:
	c = 10830272
	goto g
a:
	m.StepsLeft = b
	return k
b:
	s = -1
	if f&3 != 0 {
		k = s
		goto a
	}
	if f == 0 {
		goto j
	}
	if 5 <= f {
		goto k
	}
	e = l1
	j = i
	R = 3
l:
	S = 255
	T = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= T {
		goto m
	}
	A = S
n:
	U = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 0 <= U {
		goto o
	}
	B = S
p:
	V = 255
	W = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= W {
		goto q
	}
	o = V
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if 0 <= X {
		goto s
	}
	p = V
t:
	if base.I32_extend8_s(A|B|o|p) < 0 {
		k = s
		goto a
	}
	q = 255
	Y = B&q<<12 | A&q<<18
	Z = o << 6 & 16320
	aa = Y | Z
	C = int32(uint32(Y) >> 16)
	ab = 61
	if l4 == -1 {
		goto u
	}
	D = l4
v:
	switch D - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	ar = p | Z
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ar)
	as = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(as)
e:
	k = R - D
	goto a
h:
	f = l3
	i = l2
	goto b
d:
	if uint32(d) < 4 {
		goto y
	}
	h = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(l2+l3-1+h))))
	if G < 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G+c))))
	if ae&236 != 224 {
		goto f
	}
	if 4 < d+h {
		h = h - 1
		goto z
	}
	k = -1
	goto a
y:
	f = d
	i = g
	goto b
A:
	f = d + h
	i = g
	goto b
f:
	goto A
j:
	m.StepsLeft = b
	return 0
k:
	l = 0
	t = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 255
	n = i + t
	I = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= I {
		goto C
	}
	u = H
D:
	J = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	if 0 <= J {
		goto E
	}
	v = H
F:
	K = 255
	L = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	if 0 <= L {
		goto G
	}
	w = K
H:
	N = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	if 0 <= N {
		goto I
	}
	x = K
J:
	if base.I32_extend8_s(u|v|w|x) < 0 {
		k = s
		goto a
	}
	y = l + l1
	O = w << 6
	aj = x | O
	*(*uint8)(unsafe.Add(a, uint32(y+2))) = uint8(aj)
	P = v << 12
	ak = int32(uint32(P|O&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(ak)
	al = int32(uint32(P&983040|u<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(al)
	Q = l + 3
	z = t + 4
	if z < f-4 {
		l = Q
		t = z
		goto B
	}
	e = Q + l1
	j = i + z
	R = l + 6
	goto l
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I+c))))
	u = af
	goto D
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J+c))))
	v = ag
	goto F
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	w = ah
	goto H
I:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	x = ai
	goto J
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(T+c))))
	A = am
	goto n
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(U+c))))
	B = an
	goto p
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+W))))
	o = ao
	goto r
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X+c))))
	p = ap
	goto t
w:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	aq = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
	goto e
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	goto e
u:
	D = base.B2i32(p&q == ab) + base.B2i32(o&q == ab)
	goto v
}
func Fn7174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bc, cJ, t, bd, cK, be, bf, J, v, K, L, bg, bh, N, bi, bj int32
	var bk, bl, bm, bn, cL, g, i, cM, cN, j, O, cO, P, Q, bo, cP int32
	var bp, bq, br, R, S, cQ, T, bs, U, V, bt, cR, W, X, cS, cT int32
	var k, cU, cV, l, Y, cW, Z, aa, bu, cX, bv, bw, bx, ab, ac, cY int32
	var ad, by, ae, af, bz, cZ, ag, ah, bA, bB, ai, w, aj, ak, bC, bD int32
	var al, bE, bF, bG, bH, bI, bJ, c0, d, c1, c2, n, am, c3, an, ao int32
	var bK, c4, bL, bM, bN, ap, aq, c5, ar, bO, as, at, bP, c6, au, c7 int32
	var c8, bQ, c9, da, db, o, av, dc, aw, ax, bR, dd, bS, bT, bU, ay int32
	var az, de, aA, bV, aB, aC, bW, df, aD, x, dg, dh, di, bX, dj, bY int32
	var bZ, aE, y, aF, aG, b0, b1, aH, b2, b3, b4, b5, b6, b7, dk, p int32
	var dl, dm, q, aI, dn, aJ, aK, b8, do, b9, ca, cb, aL, aM, dp, aN int32
	var cc, aO, aP, cd, dq, aQ, h, dr, ds, f, aR, dt, du, aS, aT, ce int32
	var dv, cf, cg, ch, aU, aV, dw, aW, ci, z, e, dx, dy, r, dz, dA int32
	var dB, s, aX, dC, aY, aZ, cj, dD, ck, cl, cm, a0, a1, dE, a2, cn int32
	var a3, a4, co, dF, a5, A, dG, dH, cp, dI, dJ, a6, dK, dL, cq, dM int32
	var cr, dN, dO, dP, cs, dQ, ct, dR, cu, cv, dS, u, a7, a8, cw, cx int32
	var B, a9, dT, cy, dU, ba, dV, dW, cz, dX, cA, cB, dY, cC, dZ, bb int32
	var cD, cE, d0, cF, d1, cG, d2, d3, d4, cH, d5, c int32
	var cI, C, D, E, F, G, H, I int64
	_, _, _, _, _, _, _ = cM, cU, c1, da, dl, dr, dA
	bc = 0
	cJ = m.G0
	t = cJ - 16
	m.G0 = t
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = bc
	cI = 0
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = cI
	*(*int64)(unsafe.Add(b, uint32(l1))) = cI
	bd = 1
	if l0 == bc {
		c = bd
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch cK {
	case 0, 10:
		c = bd
		goto b
	default:
	}
	be = 8926612
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bf == 0 {
		goto q
	}
	J = l0 + 1
	v = be
	K = 9
	L = bf
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = 0
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if base.B2i32(K == bg)|(base.B2i32(L != bh)|base.B2i32(bh == bg)) != 0 {
		bk = v
		bl = L
		goto s
	}
	N = 1
	bi = v + N
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bj != 0 {
		J = J + N
		v = bi
		K = K - N
		L = bj
		goto r
	}
	bk = bi
	bl = 0
s:
	bm = bk
	bn = bl
t:
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if bn-cL == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cF = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, cF, 8861836)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 107, cG, cG)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = cF
b:
	m.G0 = t + 16
	m.StepsLeft = a
	return c
v:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8861836)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 105, cH, cH)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	c = g
	goto b
q:
	bm = be
	bn = 0
	goto t
u:
	g = 0
	i = l0 + 10
	cM = 9076892
	cN = m.G0
	j = cN - 32
	C = 0
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(j))) = C
	O = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	if O == g {
		goto w
	}
	cO = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if cO != 0 {
		goto x
	}
	V = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = V + 1
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(i+V))))
	if cR == O {
		V = bt
		goto y
	}
	W = bt - 1
e:
	X = W + i
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cS != 52 {
		c = g
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(X)+1)))
	if cT != 44 {
		c = g
		goto b
	}
	k = X + 2
	cU = 9076892
	cV = m.G0
	l = cV - 32
	D = 0
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l))) = D
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	if Y == 0 {
		goto z
	}
	cW = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if cW != 0 {
		goto A
	}
	af = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = af + 1
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(k+af))))
	if cZ == Y {
		af = bz
		goto B
	}
	ag = bz - 1
f:
	ah = ag + k
	bA = 8897080
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bB == 0 {
		goto C
	}
	ai = ah + 1
	w = bA
	aj = 8
	ak = bB
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 0
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if base.B2i32(aj == bC)|(base.B2i32(ak != bD)|base.B2i32(bD == bC)) != 0 {
		bG = w
		bH = ak
		goto E
	}
	al = 1
	bE = w + al
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if bF != 0 {
		ai = ai + al
		w = bE
		aj = aj - al
		ak = bF
		goto D
	}
	bG = bE
	bH = 0
E:
	bI = bG
	bJ = bH
F:
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if bJ-c0 == 0 {
		goto G
	}
H:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8861836)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 106, bQ, bQ)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	c = g
	goto b
w:
	W = 0
	goto e
x:
	P = 9076893
	Q = O
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = j + int32(uint32(Q)>>3)&28
	cP = *(*int32)(unsafe.Add(b, uint32(bo)))
	bp = 1
	*(*int32)(unsafe.Add(b, uint32(bo))) = int32(int64(cP) | int64(bp<<(uint(Q)%32)))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bq != 0 {
		P = P + bp
		Q = bq
		goto I
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if br == 0 {
		U = i
		goto g
	}
	R = i
	S = br
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(j+int32(uint32(S)>>3)&28)))
	if int32(uint32(cQ)>>(uint(S)%32))&1 == 0 {
		U = R
		goto g
	}
	T = R + 1
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bs != 0 {
		R = T
		S = bs
		goto J
	}
	U = T
g:
	W = U - i
	goto e
K:
	da = 9035044
	db = m.G0
	o = db - 32
	F = 0
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+16)) = F
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(o))) = F
	av = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	if av == 0 {
		goto L
	}
	dc = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	if dc != 0 {
		goto M
	}
	aC = 0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = aC + 1
	df = int32(*(*uint8)(unsafe.Add(b, uint32(d+aC))))
	if df == av {
		aC = bW
		goto N
	}
	aD = bW - 1
h:
	x = aD + d
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if dg != 10 {
		goto O
	}
	bY = 8926321
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(x+1))))
	if bZ == 0 {
		goto P
	}
	aE = x + 2
	y = bY
	aF = 8
	aG = bZ
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = 0
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(aF == b0)|(base.B2i32(aG != b1)|base.B2i32(b1 == b0)) != 0 {
		b4 = y
		b5 = aG
		goto R
	}
	aH = 1
	b2 = y + aH
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if b3 != 0 {
		aE = aE + aH
		y = b2
		aF = aF - aH
		aG = b3
		goto Q
	}
	b4 = b2
	b5 = 0
R:
	b6 = b4
	b7 = b5
S:
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if b7-dk != 0 {
		goto v
	}
	p = x + 10
	dl = 9076892
	dm = m.G0
	q = dm - 32
	G = 0
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+16)) = G
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(q))) = G
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	if aI == 0 {
		goto T
	}
	dn = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if dn != 0 {
		goto U
	}
	aP = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = aP + 1
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(p+aP))))
	if dq == aI {
		aP = cd
		goto V
	}
	aQ = cd - 1
i:
	h = aQ + p
	dr = 8980944
	ds = m.G0
	f = ds - 32
	m.G0 = f
	aR = int32(*(*uint8)(unsafe.Add(b, _consts[39])))
	if aR != 0 {
		goto W
	}
X:
	m.StepsLeft = a - 1
	du = Fn24548(m, h, base.I32_extend8_s(aR))
	b = m.M
	a = m.StepsLeft
	z = du
c:
	m.G0 = f + 32
	e = z - h + h
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	dy = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dy)
	m.StepsLeft = a - 1
	r = Fn8036(m, h)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(dx)
	dA = 9076892
	dB = m.G0
	s = dB - 32
	I = 0
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+16)) = I
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(s))) = I
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	if aX == 0 {
		goto Y
	}
	dC = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if dC != 0 {
		goto Z
	}
	a4 = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	co = a4 + 1
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(e+a4))))
	if dF == aX {
		a4 = co
		goto aa
	}
	a5 = co - 1
j:
	A = a5 + e
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = A
	if r == 0 {
		goto ab
	}
	if r == 0 {
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(r)+12))
	a6 = dJ
ad:
	if 0 < a6 {
		goto ae
	}
	if a6 != 0 {
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if dO != 44 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cs = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, cs, 8861836)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 130, ct, ct)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	c = cs
	goto b
z:
	ag = 0
	goto f
A:
	Z = 9076893
	aa = Y
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = l + int32(uint32(aa)>>3)&28
	cX = *(*int32)(unsafe.Add(b, uint32(bu)))
	bv = 1
	*(*int32)(unsafe.Add(b, uint32(bu))) = int32(int64(cX) | int64(bv<<(uint(aa)%32)))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bw != 0 {
		Z = Z + bv
		aa = bw
		goto af
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bx == 0 {
		ae = k
		goto k
	}
	ab = k
	ac = bx
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = *(*int32)(unsafe.Add(b, uint32(l+int32(uint32(ac)>>3)&28)))
	if int32(uint32(cY)>>(uint(ac)%32))&1 == 0 {
		ae = ab
		goto k
	}
	ad = ab + 1
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if by != 0 {
		ab = ad
		ac = by
		goto ag
	}
	ae = ad
k:
	ag = ae - k
	goto f
C:
	bI = bA
	bJ = 0
	goto F
G:
	d = ah + 9
	c1 = 9076810
	c2 = m.G0
	n = c2 - 32
	E = 0
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+16)) = E
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(n))) = E
	am = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	if am == 0 {
		goto ah
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if c3 != 0 {
		goto ai
	}
	at = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = at + 1
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(d+at))))
	if c6 == am {
		at = bP
		goto aj
	}
	au = bP - 1
l:
	if au != 0 {
		goto K
	}
	goto H
ah:
	au = 0
	goto l
ai:
	an = 9076811
	ao = am
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = n + int32(uint32(ao)>>3)&28
	c4 = *(*int32)(unsafe.Add(b, uint32(bK)))
	bL = 1
	*(*int32)(unsafe.Add(b, uint32(bK))) = int32(int64(c4) | int64(bL<<(uint(ao)%32)))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bM != 0 {
		an = an + bL
		ao = bM
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bN == 0 {
		as = d
		goto m
	}
	ap = d
	aq = bN
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(n+int32(uint32(aq)>>3)&28)))
	if int32(uint32(c5)>>(uint(aq)%32))&1 == 0 {
		as = ap
		goto m
	}
	ar = ap + 1
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bO != 0 {
		ap = ar
		aq = bO
		goto al
	}
	as = ar
m:
	au = as - d
	goto l
a:
	m.StepsLeft = a
	return 0
L:
	aD = 0
	goto h
M:
	aw = 9035045
	ax = av
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = o + int32(uint32(ax)>>3)&28
	dd = *(*int32)(unsafe.Add(b, uint32(bR)))
	bS = 1
	*(*int32)(unsafe.Add(b, uint32(bR))) = int32(int64(dd) | int64(bS<<(uint(ax)%32)))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if bT != 0 {
		aw = aw + bS
		ax = bT
		goto am
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bU == 0 {
		aB = d
		goto n
	}
	ay = d
	az = bU
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	de = *(*int32)(unsafe.Add(b, uint32(o+int32(uint32(az)>>3)&28)))
	if int32(uint32(de)>>(uint(az)%32))&1 == 0 {
		aB = ay
		goto n
	}
	aA = ay + 1
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if bV != 0 {
		ay = aA
		az = bV
		goto an
	}
	aB = aA
n:
	aD = aB - d
	goto h
O:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8861836)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bX = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 112, bX, bX)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	c = g
	goto b
P:
	b6 = bY
	b7 = 0
	goto S
T:
	aQ = 0
	goto i
U:
	aJ = 9076893
	aK = aI
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = q + int32(uint32(aK)>>3)&28
	do = *(*int32)(unsafe.Add(b, uint32(b8)))
	b9 = 1
	*(*int32)(unsafe.Add(b, uint32(b8))) = int32(int64(do) | int64(b9<<(uint(aK)%32)))
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if ca != 0 {
		aJ = aJ + b9
		aK = ca
		goto ao
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if cb == 0 {
		aO = p
		goto o
	}
	aL = p
	aM = cb
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dp = *(*int32)(unsafe.Add(b, uint32(q+int32(uint32(aM)>>3)&28)))
	if int32(uint32(dp)>>(uint(aM)%32))&1 == 0 {
		aO = aL
		goto o
	}
	aN = aL + 1
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if cc != 0 {
		aL = aN
		aM = cc
		goto ap
	}
	aO = aN
o:
	aQ = aO - p
	goto i
aq:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = H
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = H
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(b, uint32(f))) = H
	aS = 8980945
	aT = aR
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = f + int32(uint32(aT)>>3)&28
	dv = *(*int32)(unsafe.Add(b, uint32(ce)))
	cf = 1
	*(*int32)(unsafe.Add(b, uint32(ce))) = int32(int64(dv) | int64(cf<<(uint(aT)%32)))
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if cg != 0 {
		aS = aS + cf
		aT = cg
		goto ar
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ch == 0 {
		z = h
		goto c
	}
	aU = h
	aV = ch
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dw = *(*int32)(unsafe.Add(b, uint32(f+int32(uint32(aV)>>3)&28)))
	if int32(uint32(dw)>>(uint(aV)%32))&1 != 0 {
		z = aU
		goto c
	}
	aW = aU + 1
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if ci != 0 {
		aU = aW
		aV = ci
		goto as
	}
	z = aW
	goto c
W:
	dt = int32(*(*uint8)(unsafe.Add(b, _consts[42])))
	if dt != 0 {
		goto aq
	}
	goto X
Y:
	a5 = 0
	goto j
Z:
	aY = 9076893
	aZ = aX
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = s + int32(uint32(aZ)>>3)&28
	dD = *(*int32)(unsafe.Add(b, uint32(cj)))
	ck = 1
	*(*int32)(unsafe.Add(b, uint32(cj))) = int32(int64(dD) | int64(ck<<(uint(aZ)%32)))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cl != 0 {
		aY = aY + ck
		aZ = cl
		goto at
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cm == 0 {
		a3 = e
		goto p
	}
	a0 = e
	a1 = cm
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = *(*int32)(unsafe.Add(b, uint32(s+int32(uint32(a1)>>3)&28)))
	if int32(uint32(dE)>>(uint(a1)%32))&1 == 0 {
		a3 = a0
		goto p
	}
	a2 = a0 + 1
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cn != 0 {
		a0 = a2
		a1 = cn
		goto au
	}
	a3 = a2
p:
	a5 = a3 - e
	goto j
ab:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8861836)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cp = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 114, cp, cp)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = g
	goto b
d:
	cu = t + 12
	cv = l1 + 4
	if r == 0 {
		goto av
	}
	dS = *(*int32)(unsafe.Add(b, uint32(r)+12))
	u = dS
aw:
	a7 = *(*int32)(unsafe.Add(b, uint32(cu)))
	if 0 < u {
		goto ax
	}
	cD = a7
ay:
	*(*int32)(unsafe.Add(b, uint32(cu))) = cD
	cE = 1
az:
	c = cE
	goto b
ac:
	a6 = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = A + 1
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if dK == 44 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, cq, 8861836)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 129, cr, cr)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	c = cq
	goto b
av:
	u = 0
	goto aw
ax:
	if u != 0 {
		goto aA
	}
aB:
	a8 = 1
	cw = u << (uint(a8) % 32)
	if cw <= a8 {
		goto aC
	}
	cx = cw
aD:
	B = 0
	a9 = 0
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(B+a7))))
	cy = (dT - 48) & 255
	if uint32(cy) <= 54 {
		goto aF
	}
	ba = -1
aG:
	if ba < 0 {
		goto aH
	}
	cA = 1
	cB = cv + int32(uint32(B)>>(uint(cA)%32))
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(cB))))
	cC = 4
	dZ = int32(int64(dY) | int64(ba<<(uint((a9^-1)&cC)%32)))
	*(*uint8)(unsafe.Add(b, uint32(cB))) = uint8(dZ)
	bb = B + cA
	if cx != bb {
		B = bb
		a9 = a9 + cC
		goto aE
	}
	cD = bb + a7
	goto ay
aA:
	base.MemoryFill(m, cv, int32(0), u)
	goto aB
aC:
	cx = a8
	goto aD
aF:
	dU = *(*int32)(unsafe.Add(b, uint32(cy<<2)+uint32(_consts[43])))
	ba = dU
	goto aG
aH:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8417828)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cz = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 103, cz, cz)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cE = 0
	goto az
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, aw, bJ, bK, bL, bM, ax, bN, q, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, ay, b1, b2, b3, b4, az, b5, d, b6, e int32
	var b7, r, aA, b8, c, n, B, C, D, b9, aB, ca, E, s, aC, aD int32
	var aE, F, aF, aG, G, H, aH, aI, I, J, aJ, K, L, aK, N, O int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, cb, P, aT, aU, Q, aV, R, S int32
	var aW, T, U, aX, V, W, aY, aZ, h, cc, cd, i, ce, cf, cg, ch int32
	var X, a0, ci, cj, ck, cl, cm, cn, Y, co, g, cp, t, Z, cq, u int32
	var aa, a1, a2, v, ab, a3, cr, w, a4, cs, x, ac, a5, a6, a7, ct int32
	var y, o, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ad int32
	var a8, cH, cI, cJ, ae, af, cK, a9, cL, j, f, ba, cM, bb, cN, bc int32
	var cO, bd, cP, be, cQ, bf, bg, p, k, bh, cR, bi, bj, cS, bk, ag int32
	var cT, bl, bm, bn, cU, bo, ah, bp, bq, ai, cV, br, bs, bt, cW, bu int32
	var bv, bw, cX, bx, cY, cZ, c0, c1, c2, c3, c4, by, l, c5, c6, aj int32
	var c7, c8, c9, da, db, dc, dd, de, bz, bA, df, bB, ak, dg, z, al int32
	var A, am, bC, an, bD, dh, di, ao, ap, bE, aq, dj, dk, ar, dl, dm int32
	var bF, bG, as, at, dn, do, bH, dp, dq, dr, au, bI, ds, dt, du int32
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == av {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bJ == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bK != 0 {
		goto p
	}
f:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8559610)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn11757(m, 10, 101, ax, ax)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bO == 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if bU != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if bW != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if base.B2i32(bY != 0) == 0 {
		goto q
	}
c:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8559610)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn11757(m, 10, 112, ay, ay)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b2 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	d = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(e == r) != 0 {
		at = r
		goto g
	}
	if l1 == 0 {
		goto s
	}
	c = l1
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = C - 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if b9&4 != 0 {
		goto u
	}
	if C == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(cb+D<<2)))
	aT = 0
	aU = 16
	Q = int32(uint32(P) >> (uint(aU) % 32))
	if Q != 0 {
		goto w
	}
	aV = aT
x:
	if Q != 0 {
		goto y
	}
	R = P
z:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto A
	}
	aW = 0
B:
	if S != 0 {
		goto C
	}
	T = R
D:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto E
	}
	aX = 0
F:
	if U != 0 {
		goto G
	}
	V = T
H:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto I
	}
	aY = 0
J:
	if W != 0 {
		goto K
	}
	aZ = V
L:
	h = D<<5 | base.B2i32(P != aT) | aV | aW | aX | aY + base.B2i32(1 < uint32(aZ))
h:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if h < 128 {
		goto b
	}
	i = cd + 2
	m.StepsLeft = b - 1
	ce = Fn6519(m, d, i)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cg = Fn6519(m, e, i)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l4 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cm = Fn6926(m, d, X, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto b
	}
i:
	Y = 0
	co = m.G0
	g = co - 16
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp != 0 {
		o = Y
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 0 {
		o = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cq == Y {
		goto O
	}
	u = 0
P:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u ^ -1
	aa = u & 1
	if t < 2 {
		o = aa
		goto d
	}
	if t != 2 {
		goto Q
	}
	a6 = aa
	a7 = 1
R:
	ct = *(*int32)(unsafe.Add(a, uint32(Z+a7<<2)))
	if ct != 0 {
		goto S
	}
	y = -1
T:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y ^ -1
	o = y & a6
d:
	if o != 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cu | 4
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cv | 4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cw&1 != 0 {
		goto U
	}
V:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cC = Fn6478(m, e, d, cB)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cF = Fn6478(m, d, e, cE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto b
	}
	ad = 0
	if h < ad {
		ae = ad
		goto j
	}
	a8 = int32(uint32(h) >> 5)
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cH <= a8 {
		ae = ad
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+a8<<2)))
	ae = int32(uint32(cJ)>>(uint(h)%32)) & 1
j:
	af = 0
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G0
	j = cL - 16
	if ae != 0 {
		goto W
	}
	f = af
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	ba = f & (a9 ^ cK)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9 ^ ba
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cM ^ ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bc = f & (bb ^ cN)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb ^ bc
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cO ^ bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	be = f & (bd ^ cP) & 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd ^ be
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cQ ^ be
	if i <= 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 1 {
		goto Y
	}
	bp = af
Z:
	bq = bp << 2
	ai = bf + bq
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	br = bq + bg
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bt = f & (bs ^ cV)
	*(*int32)(unsafe.Add(a, uint32(br))) = bs ^ bt
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW ^ bt
k:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	if bx != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	c0 = Fn6931(m, q, bw, d, bv, c, bu)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto b
	}
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c3 = Fn6477(m, 0, q, q, c2, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	l = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if l == 0 {
		as = 0
		goto ac
	}
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn6451(m, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c8 = Fn6522(m, l, 2)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	da = Fn6481(m, aj, by, l)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dc = Fn6931(m, l, d, aj, by, c, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		bz = l
		goto ad
	}
e:
	m.StepsLeft = b - 1
	Fn6515(m, l)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bz = 0
ad:
	if c != 0 {
		goto ae
	}
l:
	as = bz
ac:
	if as != 0 {
		goto af
	}
b:
	at = c
g:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8559610)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn11757(m, 10, 524291, bH, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	au = at
	bI = av
ag:
	if l1 != au {
		goto ah
	}
m:
	m.StepsLeft = b - 1
	Fn6513(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6513(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b
	return bI
r:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8559610)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = b - 1
	Fn11757(m, 10, 111, az, az)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
af:
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6513(m, dq)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	au = c
	bI = 1
	goto ag
s:
	m.StepsLeft = b - 1
	aA = Fn6444(m, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aA == 0 {
		at = r
		goto g
	}
	c = aA
	goto t
u:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < aB {
		goto ai
	}
	aR = B
aj:
	if C != 0 {
		goto ak
	}
	aS = 0
al:
	h = aS
	goto h
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	E = ca
	s = D
	aC = B
	aD = aB
	aE = B
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto an
	}
	F = -1
ao:
	aF = 0
	aG = 16
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = int32(uint32(G) >> (uint(aG) % 32))
	if H != 0 {
		goto ap
	}
	aH = aF
aq:
	aI = 0
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto at
	}
	aJ = aI
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto ax
	}
	aK = 0
ay:
	if L != 0 {
		goto az
	}
	N = K
aA:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto aB
	}
	aL = 0
aC:
	if O != 0 {
		goto aD
	}
	aM = N
aE:
	if s != 0 {
		goto aF
	}
	aN = aH | base.B2i32(G != aI) | aJ | aK | aL + base.B2i32(1 < uint32(aM))
aG:
	aO = (F^-1)&32 + aC + aN
	aP = 1
	aQ = aD - aP
	if aQ != 0 {
		E = E + 4
		s = s - aP
		aC = aO
		aD = aQ
		aE = F
		goto am
	}
	aR = aO
	goto aj
an:
	F = aE
	goto ao
ap:
	aH = aG
	goto aq
ar:
	I = H
	goto as
at:
	aJ = 8
	goto au
av:
	K = J
	goto aw
ax:
	aK = 4
	goto ay
az:
	N = L
	goto aA
aB:
	aL = 2
	goto aC
aD:
	aM = O
	goto aE
aF:
	aN = aF
	goto aG
ak:
	aS = aR
	goto al
v:
	h = 0
	goto h
w:
	aV = aU
	goto x
y:
	R = Q
	goto z
A:
	aW = 8
	goto B
C:
	T = S
	goto D
E:
	aX = 4
	goto F
G:
	V = U
	goto H
I:
	aY = 2
	goto J
K:
	aZ = W
	goto L
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(l6 != 1) == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	ck = Fn6927(m, d, X, a0, l4, l5, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto i
	}
	goto b
aH:
	m.StepsLeft = b - 1
	ci = Fn7038(m, d, X, a0, l4, l5, l7, l8, l9)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto i
	}
	goto b
O:
	u = -1
	goto P
Q:
	a1 = 1
	a2 = t - a1
	v = Z + 8
	ab = 0
	a3 = aa
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v-4)))
	if cr != 0 {
		goto aJ
	}
	w = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w ^ a4
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if cs != 0 {
		goto aL
	}
	x = a4
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x ^ -1
	ac = x & (a3 & w)
	a5 = ab + 2
	if a2&-2 != a5 {
		v = v + 8
		ab = a5
		a3 = ac
		goto aI
	}
	if a2&a1 == 0 {
		o = ac
		goto d
	}
	a6 = ac
	a7 = ab + 3
	goto R
aJ:
	w = 0
	goto aK
aL:
	x = 0
	goto aM
S:
	y = 0
	goto T
U:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cz = Fn6510(m, l0+76, cx, cy, c)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto b
	}
	goto V
W:
	f = -1
	goto X
Y:
	p = bg
	k = bf
	bh = af
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bj = f & (bi ^ cR)
	*(*int32)(unsafe.Add(a, uint32(p))) = bi ^ bj
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cS ^ bj
	bk = 4
	ag = k + bk
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	bl = p + bk
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	bn = f & (bm ^ cT)
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm ^ bn
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU ^ bn
	bo = 8
	ah = bh + 2
	if i&2147483646 != ah {
		p = p + bo
		k = k + bo
		bh = ah
		goto aN
	}
	if i&1 == 0 {
		goto k
	}
	bp = ah
	goto Z
aa:
	m.StepsLeft = b - 1
	cY = m.T0[bx].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, q, bw, d, bv, c, bu)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto ab
	}
	goto b
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bA != 0 {
		goto aO
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = df - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bB
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(dg+bB<<2)))
	if uint32(ak) <= uint32(z) {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak - z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al - A
	am = 1
	bC = (al - am) & 15
	if A&am == 0 {
		ao = A
		ap = bC
		goto o
	}
	an = 1
	bD = A - an
	if al&15 != an {
		ao = bD
		ap = bC - an
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	ao = bD
	ap = 15
o:
	if ak == z+am {
		goto n
	}
	bE = ao
	aq = ap
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto aQ
	}
	ar = aq - 1
aR:
	if ar != 0 {
		goto aS
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dm
	bF = 15
aT:
	bG = bE - 2
	if bG != 0 {
		bE = bG
		aq = bF
		goto aP
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	goto l
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bA - 1
	goto l
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	ar = 15
	goto aR
aS:
	bF = ar - 1
	goto aT
ah:
	m.StepsLeft = b - 1
	Fn6448(m, au)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, d, o, x, R, S, T, j, U, y, V, W, z, X, Y, A int32
	var Z, B, aa, t, u, ab, f, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var C, al, D, am, E, an, c, ao, ap, k, aq, ar, v, F, as, at int32
	var au, av, aw, g, ax, ay, az, G, aA, aB, aC, aD, H, aE, aF, I int32
	var J, aG, aH, K, aI, aJ, w, aK, aL, aM, L, p, aN, aO, N, h int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, a2, a3 int32
	var O, a4, P, a5, l, n, a6, a7, q, r, s, a8, a9, e int32
	_, _, _, _, _ = aq, aK, aT, a1, a6
	Q = m.G0
	d = Q - 80
	m.G0 = d
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 0 {
		goto i
	}
	j = x
j:
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	if U == 0 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if W != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn6436(m, 3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = z
	if z != 0 {
		goto e
	}
m:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, A, 8413202)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 524299, B, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = A
b:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
i:
	m.StepsLeft = a - 1
	R = Fn7437(m, l0, l0, l8, l9)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = T
	goto j
a:
	m.StepsLeft = a
	return 0
n:
	e = 0
	goto b
e:
	t = 0
	m.StepsLeft = a - 1
	u = Fn6675(m, l0, l1, l2, 57164852, l4, l5, l6, l7, t, t, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u <= 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == C {
		goto p
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	ao = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8248(m, ao)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	aq = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = 0
	F = c + 8
	as = *(*int32)(unsafe.Add(b, uint32(c)))
	at = *(*int32)(unsafe.Add(b, uint32(as)))
	m.StepsLeft = a - 1
	au = Fn6585(m, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if aw&1 != 0 {
		goto q
	}
	I = 0
r:
	w = I
f:
	switch w + 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		l = v
		n = k
	}
c:
	m.StepsLeft = a - 1
	a6 = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = l
	r = n
	s = 1
d:
	m.StepsLeft = a - 1
	Fn7407(m, r)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, q, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = s
	goto b
k:
	m.StepsLeft = a - 1
	y = Fn6604(m, 57184896)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = y
	if y == 0 {
		goto m
	}
	goto l
o:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		e = u
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn8045(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn6434(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn8248(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn11763(m, ai, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	e = u
	goto b
p:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, D, 8413202)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 786691, E, E)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = D
	goto b
t:
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	if aM&1 != 0 {
		l = v
		n = k
		goto c
	}
	L = C - o
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = L
	if l5 != 0 {
		goto u
	}
	N = o
	h = 0
v:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = N
	aP = *(*int32)(unsafe.Add(b, uint32(c)))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)))
	m.StepsLeft = a - 1
	aR = Fn6584(m, d+16, 50, aQ, 0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	i = Fn7416(m, F, 8857676, 8570133, d+16, 134, aV, aW)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if i == 0 {
		l = h
		n = i
		goto c
	}
	m.StepsLeft = a - 1
	aY = Fn7389(m, i, d+76, d+12)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		l = h
		n = i
		goto c
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if a0 == 0 {
		l = h
		n = i
		goto c
	}
	m.StepsLeft = a - 1
	a1 = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, O, 8413202)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 110, P, P)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	q = h
	r = i
	s = O
	goto d
s:
	m.StepsLeft = a - 1
	aK = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = v
	r = k
	s = -1
	goto d
g:
	m.StepsLeft = a - 1
	Fn8248(m, g)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = 0
	goto f
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8732108)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11757(m, 11, J, K, K)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = a - 1
	g = Fn8244(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	aB = Fn8245(m, g, au)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(b, uint32(g)+8))
	H = *(*int32)(unsafe.Add(b, uint32(aD)+20))
	if H == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aE = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(F))) = g
	I = 1
	goto r
x:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8732108)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11757(m, 11, 524294, G, G)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = -1
	goto f
y:
	J = 111
	goto h
z:
	J = 124
	goto h
A:
	e = 0
	goto b
u:
	m.StepsLeft = a - 1
	p = Fn6314(m, o, L)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if p == 0 {
		goto A
	}
	aO = 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aO)
	N = p
	h = p
	goto v
w:
	m.StepsLeft = a - 1
	aT = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	q = h
	r = k
	s = 0
	goto d
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, c, F, u, i, d, G, H, I, e, o, p, J, K, L int32
	var n, N, O, P, Q, h, R, S, j, v, T, U, q, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, f, au, w, k, r, av, aw, ax, g, ay int32
	var az, aA, x, aB, aC, aD, y, aE, aF, aG, aH, s, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, z, aU, A, B, C, aV, D, l int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, P, R, V, X, Z, ab, ad, af, ah, aj, al, ap, ar, ay, aG
	_, _ = aM, aS
	t = 0
	E = m.G0
	c = E - 96
	m.G0 = c
	if l1 == t {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = F
k:
	if u <= 0 {
		l = 1
		goto c
	}
	i = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(i < d) != 0 {
		e = d
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= i {
		e = 0
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	e = I
f:
	if e == 0 {
		h = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		h = d
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		h = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J < 2 {
		h = d
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	n = K | L<<8
	switch n - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		h = n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9076941
	m.StepsLeft = b - 1
	R = Fn6358(m, l2, 8420302, c+48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = h
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T < 3 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	switch q - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto s
	case 63:
		goto t
	case 64:
		goto u
	case 65:
		goto v
	default:
	}
	if q == 128 {
		goto w
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	m.StepsLeft = b - 1
	aj = Fn6358(m, l2, 8983310, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	switch ao {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
e:
	B = 1
	C = i + B
	if l1 == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = aV
A:
	if C < D {
		i = C
		goto l
	}
	l = B
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return l
j:
	u = -1
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9076941
	m.StepsLeft = b - 1
	P = Fn6358(m, l2, 8934293, c+80)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = n
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9076941
	m.StepsLeft = b - 1
	N = Fn6358(m, l2, 8944167, c - -64)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		j = n
		goto g
	}
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	al = Fn6346(m, l2, 8993951)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	ah = Fn6346(m, l2, 8992184)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	af = Fn6346(m, l2, 8993172)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	ad = Fn6346(m, l2, 8987653)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	ab = Fn6346(m, l2, 8993180)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Z = Fn6346(m, l2, 8983483)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	X = Fn6346(m, l2, 8983504)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	V = Fn6346(m, l2, 8983517)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	ar = Fn6346(m, l2, 9068344)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if f == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	w = au
C:
	if w <= 0 {
		goto e
	}
	k = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(f == r)|base.B2i32(k < r) != 0 {
		g = r
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av <= k {
		g = 0
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+k<<2)))
	g = ax
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3 + 2
	m.StepsLeft = b - 1
	ay = Fn6358(m, l2, 8514628, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	switch aA {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
i:
	z = k + 1
	if f == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aU
H:
	if z < A {
		k = z
		goto D
	}
	goto e
x:
	m.StepsLeft = b - 1
	ap = Fn6346(m, l2, 9040512)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
B:
	w = -1
	goto C
F:
	s = 0
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	aK = Fn7552(m, l2, j, s, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn6346(m, l2, 8980891)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	aQ = Fn7552(m, l2, j, 255, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aS = Fn6346(m, l2, 9076890)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto i
E:
	x = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	aC = Fn7552(m, l2, j, x, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		l = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE<<3 - aF&7
	m.StepsLeft = b - 1
	aG = Fn6358(m, l2, 9057486, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
G:
	A = -1
	goto H
z:
	D = -1
	goto A
}
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, C, b, d, D, E, F, G, H, i, I, J, K, L, k, N int32
	var O, P, Q, R, S, l, n, o, p, q, r, T, U, V, W, X int32
	var Y, Z, aa, s, t, u, v, w, x, y, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, e, h, z, A, ar, as int32
	var at, au, j, B, av, aw, ax, ay, az, aA, f int32
	_, _, _, _, _, _, _, _ = F, K, P, X, at, av, ax, az
	g = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < g {
		f = g
		goto c
	}
	switch l1 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if d == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9076941
	m.StepsLeft = c - 1
	F = Fn6358(m, l0, 8414125, b+32)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H < 2 {
		goto d
	}
	i = 1
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+i))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8927040
	m.StepsLeft = c - 1
	K = Fn6358(m, l0, 8414125, b+16)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = i + 1
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < N {
		i = k
		goto j
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = O & 7
	m.StepsLeft = c - 1
	P = Fn6358(m, l0, 8820729, b)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	f = 1
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return f
i:
	if 16 < uint32(d) {
		f = g
		goto c
	}
	if d == 0 {
		goto f
	}
	if d != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = aa & 7
	if s == 0 {
		goto f
	}
	t = b + d + 79
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = 8 - s
	if l2 != 0 {
		goto m
	}
	w = u & (int32(-256) >> (uint(v) % 32))
n:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(w)
f:
	x = 16
	y = x - d
	if y != 0 {
		goto o
	}
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	if ab|ac != 0 {
		e = x
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if ad|ae != 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+90)))
	if af|ag != 0 {
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ah|ai != 0 {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	if aj|ak != 0 {
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if al|am != 0 {
		goto u
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	if an|ao != 0 {
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ap|aq == 0 {
		goto w
	}
	e = 2
b:
	h = 0
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) < 14 {
		goto y
	}
	z = 9076941
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	A = b + 80 + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar<<8 | as
	m.StepsLeft = c - 1
	at = Fn6358(m, l0, 8514639, b - -64)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = h + 2
	if uint32(j) < uint32(e) {
		h = j
		goto x
	}
	B = 1
	if 13 < uint32(j-2) {
		f = B
		goto c
	}
	m.StepsLeft = c - 1
	av = Fn6346(m, l0, 8927040)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = B
	goto c
h:
	if 4 < uint32(d) {
		f = g
		goto c
	}
	if d == 0 {
		goto g
	}
	if d != 0 {
		goto A
	}
B:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l = S & 7
	if l == 0 {
		goto g
	}
	n = b + d + 79
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = 8 - l
	if l2 != 0 {
		goto C
	}
	q = o & (int32(-256) >> (uint(p) % 32))
D:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(q)
g:
	r = 4 - d
	if r != 0 {
		goto E
	}
F:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	m.StepsLeft = c - 1
	X = Fn6358(m, l0, 8797588, b+48)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto e
	}
a:
	m.StepsLeft = c
	return 0
A:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, R, d)
	goto B
C:
	q = o | int32(base.Ui32(int32(255))>>(uint(p)%32))
	goto D
E:
	base.MemoryFill(m, b+80+d, l2, r)
	goto F
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, b+80, Z, d)
	goto l
m:
	w = u | int32(base.Ui32(int32(255))>>(uint(v)%32))
	goto n
o:
	base.MemoryFill(m, b+80+d, l2, y)
	goto p
w:
	m.StepsLeft = c - 1
	ax = Fn6346(m, l0, 8927040)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	az = Fn6346(m, l0, 8927040)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
q:
	e = 14
	goto b
r:
	e = 12
	goto b
s:
	e = 10
	goto b
t:
	e = 8
	goto b
u:
	e = 6
	goto b
v:
	e = 4
	goto b
y:
	z = 8927040
	goto z
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, E, i, F, k, g, l, G, H, I, d, t, J, c, K, L int32
	var h, N, O, P, u, Q, R, S, T, U, V, W, X, Y, n, Z int32
	var aa, ab, ac, ad, f, ae, af, ag, ah, ai, o, aj, ak, al, e, am int32
	var p, an, ao, ap, q, aq, ar, as, at, au, v, av, aw, ax, ay, az int32
	var aA, w, aB, aC, x, y, z, j, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, A, aR, aS, B int32
	var r, C, D, aT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, N, Q, V, X, ac, ag, aj, aq, at, av, az, aF, aJ, aL, aR
	s = 0
	E = m.G0
	i = E - 16
	m.G0 = i
	if l1 == s {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = F
g:
	if 0 < k {
		goto h
	}
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return 1
f:
	k = -1
	goto g
h:
	g = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(g < l) != 0 {
		d = l
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= g {
		d = 0
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	d = I
b:
	t = 0
	J = m.G0
	c = J - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l3
	m.StepsLeft = b - 1
	K = Fn6358(m, l2, 8926288, c+176)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9076941
	h = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	m.StepsLeft = b - 1
	N = Fn6358(m, l2, 9034267, c+160)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	V = Fn6358(m, l2, 8995532, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 9076941
	m.StepsLeft = b - 1
	X = Fn6358(m, l2, 9034302, c+112)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = l3 + 16
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn6557(m, l2, n, Z, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h
	m.StepsLeft = b - 1
	ac = Fn6358(m, l2, 9034204, c+96)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	f = Fn6436(m, 24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9076941
	m.StepsLeft = b - 1
	at = Fn6358(m, l2, 9032715, c - -64)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if v == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn6557(m, l2, n, ax, v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9076941
	m.StepsLeft = b - 1
	az = Fn6358(m, l2, 9034232, c+48)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB != 0 {
		j = w
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aC != 4 {
		j = w
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if x == 1 {
		goto p
	}
	y = 0
q:
	if x == 3 {
		goto r
	}
	z = y
s:
	j = z
c:
	if j == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aH = Fn6578(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	m.StepsLeft = b - 1
	aJ = Fn6358(m, l2, 8527715, c+32)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9076941
	m.StepsLeft = b - 1
	aL = Fn6358(m, l2, 9034984, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn6557(m, l2, n, aN, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
v:
	m.G0 = c + 224
	if l1 == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aQ
x:
	if g < A-1 {
		goto y
	}
d:
	B = g + 1
	if k != B {
		g = B
		goto j
	}
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9076941
	u = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = u
	m.StepsLeft = b - 1
	Q = Fn6358(m, l2, 8514544, c+144)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn6557(m, l2, u, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto v
l:
	C = 86400000
	D = base.I64_div_u_s(r, C)
	af = base.I32_div_u_s(base.I32_wrap_i64(r-D*C), int32(1000))
	m.StepsLeft = b - 1
	ag = Fn7102(m, f, 0, base.I32_wrap_i64(D), af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = base.I64_rem_u_s(r, int64(1000))
	*(*uint32)(unsafe.Add(a, uint32(c)+84)) = uint32(aT)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ai
	o = c + 192
	m.StepsLeft = b - 1
	aj = Fn6364(m, o, 20, 8821059, c+80)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	m.StepsLeft = b - 1
	am = Fn24556(m, o)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	m.StepsLeft = b - 1
	an = Fn7106(m, p, e)
	a = m.M
	b = m.StepsLeft
	if an == p {
		q = t
		goto e
	}
	if f != 0 {
		goto z
	}
A:
	q = 1
e:
	m.G0 = e + 16
	if q != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn6434(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
z:
	m.StepsLeft = b - 1
	ao = Fn6430(m, f, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		q = t
		goto e
	}
	goto A
B:
	m.StepsLeft = b - 1
	aq = Fn7103(m, l2, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto C
n:
	m.StepsLeft = b - 1
	av = Fn6358(m, l2, 8696674, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
p:
	y = 668
	goto q
r:
	z = 794
	goto s
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	m.StepsLeft = b - 1
	aF = Fn6358(m, l2, 8826444, c+16)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
w:
	A = -1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 9076890
	m.StepsLeft = b - 1
	aR = Fn6358(m, l2, 8527715, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, o, k, a2, a3, a4, ab, a5, p, l, r, C, D, E, a6, ac int32
	var a7, F, u, ad, ae, af, G, ag, ah, H, I, ai, aj, J, K, ak int32
	var L, N, al, O, P, am, an, ao, ap, aq, ar, as, at, a8, Q, au int32
	var av, R, aw, S, T, ax, U, V, ay, W, X, az, aA, v, a9, ba int32
	var aB, aC, bb, aD, n, q, bc, bd, aE, be, w, aF, aG, c, aH, x int32
	var bf, bg, bh, bi, e, d, bj, bk, bl, bm, bn, bo, bp, bq, br, aI int32
	var aJ, bs, bt, aK, bu, bv, aL, aM, bw, bx, aN, Y, aO, y, s, by int32
	var z, bz, bA, aP, aQ, bB, bC, bD, aR, aS, bE, bF, bG, aT, aU, bH int32
	var bI, bJ, A, aV, aW, aX, Z, B, bK, bL, bM, aa, aY, bN, bO, aZ int32
	var bP, bQ, bR, a0, bS, t, a1, f, g, h, i, bT, bU int32
	j = 0
	o = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	k = Fn8598(m, l3)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if k <= 0 {
		t = o
		goto c
	}
	switch o + 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		p = o
		l = k
		goto d
	}
	if -5 < o {
		goto j
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8964179)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 136, ab, ab)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	t = o
c:
	a1 = 0
	f = a1
	g = t
	h = a1
	i = j
b:
	m.StepsLeft = a - 1
	Fn8452(m, f)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11765(m, h, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		m.StepsLeft = a
		return i
	}
a:
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	C = 0
	D = *(*int32)(unsafe.Add(b, uint32(r)+4))
	E = D - 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(r)+16)))
	if a6&4 != 0 {
		goto k
	}
	if D == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(r)))
	Q = *(*int32)(unsafe.Add(b, uint32(a8+E<<2)))
	au = 0
	av = 16
	R = int32(uint32(Q) >> (uint(av) % 32))
	if R != 0 {
		goto m
	}
	aw = au
n:
	if R != 0 {
		goto o
	}
	S = Q
p:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto q
	}
	ax = 0
r:
	if T != 0 {
		goto s
	}
	U = S
t:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto u
	}
	ay = 0
v:
	if V != 0 {
		goto w
	}
	W = U
x:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto y
	}
	az = 0
z:
	if X != 0 {
		goto A
	}
	aA = W
B:
	v = E<<5 | base.B2i32(Q != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
e:
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	ba = Fn6512(m, a9)
	b = m.M
	a = m.StepsLeft
	aB = base.I32_div_s(ba+7, int32(8))
	aC = v & 7
	if aC == 1 {
		goto C
	}
	n = l1
	q = aB
D:
	if q < k+2 {
		goto E
	}
	w = q - k - 2
	if l == -3 {
		goto F
	}
	if w < l {
		goto G
	}
	c = l
H:
	aH = 0
	if c <= aH {
		e = aH
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn11759(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if x == 0 {
		t = c
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	bh = Fn8544(m, bg, x, c, 0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 < bh {
		e = x
		goto f
	}
	f = 0
	g = c
	h = x
	i = j
	goto b
i:
	p = -1
	l = -3
	goto d
h:
	p = k
	l = -3
	goto d
j:
	p = -1
	l = o
	goto d
k:
	ac = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if 0 < ac {
		goto I
	}
	as = C
J:
	if D != 0 {
		goto K
	}
	at = 0
L:
	v = at
	goto e
I:
	a7 = *(*int32)(unsafe.Add(b, uint32(r)))
	F = a7
	u = E
	ad = C
	ae = ac
	af = C
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u != 0 {
		goto N
	}
	G = -1
O:
	ag = 0
	ah = 16
	H = *(*int32)(unsafe.Add(b, uint32(F)))
	I = int32(uint32(H) >> (uint(ah) % 32))
	if I != 0 {
		goto P
	}
	ai = ag
Q:
	aj = 0
	if I != 0 {
		goto R
	}
	J = H
S:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto T
	}
	ak = aj
U:
	if K != 0 {
		goto V
	}
	L = J
W:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto X
	}
	al = 0
Y:
	if N != 0 {
		goto Z
	}
	O = L
aa:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto ab
	}
	am = 0
ac:
	if P != 0 {
		goto ad
	}
	an = O
ae:
	if u != 0 {
		goto af
	}
	ao = ai | base.B2i32(H != aj) | ak | al | am + base.B2i32(1 < uint32(an))
ag:
	ap = (G^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		F = F + 4
		u = u - aq
		ad = ap
		ae = ar
		af = G
		goto M
	}
	as = ap
	goto J
N:
	G = af
	goto O
P:
	ai = ah
	goto Q
R:
	J = I
	goto S
T:
	ak = 8
	goto U
V:
	L = K
	goto W
X:
	al = 4
	goto Y
Z:
	O = N
	goto aa
ab:
	am = 2
	goto ac
ad:
	an = P
	goto ae
af:
	ao = ag
	goto ag
K:
	at = as
	goto L
l:
	v = 0
	goto e
m:
	aw = av
	goto n
o:
	S = R
	goto p
q:
	ax = 8
	goto r
s:
	U = T
	goto t
u:
	ay = 4
	goto v
w:
	W = V
	goto x
y:
	az = 2
	goto z
A:
	aA = X
	goto B
C:
	bb = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(bb)
	aD = 1
	n = l1 + aD
	q = aB - aD
	goto D
E:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8964179)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 110, aE, aE)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = l
	goto c
G:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8964179)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a0 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 4, 110, a0, a0)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = l
	goto c
F:
	if w < p {
		goto ah
	}
	aF = p
ai:
	if p < 0 {
		goto aj
	}
	aG = aF
ak:
	c = aG
	goto H
ah:
	aF = w
	goto ai
aj:
	aG = w
	goto ak
f:
	m.StepsLeft = a - 1
	d = Fn8451(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if d == 0 {
		goto al
	}
	m.StepsLeft = a - 1
	bk = Fn8458(m, d, l3, 0)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	m.StepsLeft = a - 1
	bm = Fn8459(m, d, 10903536, 8)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	m.StepsLeft = a - 1
	bo = Fn8459(m, d, l2, k)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	if c != 0 {
		goto am
	}
an:
	aI = q + (k ^ -1)
	aJ = n + aI
	m.StepsLeft = a - 1
	bs = Fn8461(m, d, aJ, 0)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	if l4 != 0 {
		goto ao
	}
	aK = l3
ap:
	m.StepsLeft = a - 1
	bu = Fn8664(m, n, aI, aJ, k, aK)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	aL = n + (q - (c + k))
	aM = aL - 2
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	bx = bw ^ 1
	*(*uint8)(unsafe.Add(b, uint32(aM))) = uint8(bx)
	if c <= 0 {
		goto g
	}
	aN = c & 3
	Y = aL - 1
	aO = 0
	if 4 <= uint32(c) {
		goto aq
	}
	aV = aO
	aW = Y
ar:
	aX = aN
	Z = aV + e
	B = aW
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	bM = bK ^ bL
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(bM)
	aa = 1
	aY = aX - aa
	if aY != 0 {
		aX = aY
		Z = Z + aa
		B = B + aa
		goto as
	}
g:
	if aC != 1 {
		goto at
	}
au:
	aZ = 1
	bP = 188
	*(*uint8)(unsafe.Add(b, uint32(n+q-aZ))) = uint8(bP)
	*(*int32)(unsafe.Add(b, uint32(l5))) = c
	f = d
	g = c
	h = e
	i = aZ
	goto b
al:
	f = 0
	g = c
	h = e
	i = j
	goto b
am:
	m.StepsLeft = a - 1
	bq = Fn8459(m, d, e, c)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		f = d
		g = c
		h = e
		i = j
		goto b
	}
	goto an
ao:
	aK = l4
	goto ap
aq:
	y = aO
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = y + Y
	by = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	z = y + e
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bA = by ^ bz
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(bA)
	aP = 1
	aQ = s + aP
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(z+aP))))
	bD = bB ^ bC
	*(*uint8)(unsafe.Add(b, uint32(aQ))) = uint8(bD)
	aR = 2
	aS = s + aR
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(z+aR))))
	bG = bE ^ bF
	*(*uint8)(unsafe.Add(b, uint32(aS))) = uint8(bG)
	aT = 3
	aU = s + aT
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(z+aT))))
	bJ = bH ^ bI
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(bJ)
	A = y + 4
	if c&2147483644 != A {
		y = A
		goto av
	}
	if aN == 0 {
		goto g
	}
	aV = A
	aW = A + Y
	goto ar
at:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bO = bN & int32(base.Ui32(int32(255))>>(uint(8-(v-1)&7)%32))
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(bO)
	goto au
}
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, v, b, w, x, y, z, A, B, n, C, o, D, E, l, i int32
	var g, h, c, j, e, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var f, p, q, r, ah, ai, s, aj, t, u, ak, al, am, an, ao int32
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = d - 1
	b = Fn11760(m, 72, 9076941, k)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if b != 0 {
		goto f
	}
g:
	m.StepsLeft = d - 1
	Fn11755(m)
	a = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11756(m, 9076941, 0, 8612588)
	a = m.M
	d = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = d - 1
	Fn11757(m, 6, 524294, n, n)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	m.StepsLeft = d - 1
	o = Fn6761(m, l1)
	a = m.M
	d = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if o != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t - u
	if t <= u {
		goto k
	}
d:
	m.StepsLeft = d
	return 0
b:
	m.StepsLeft = d
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	m.StepsLeft = d - 1
	x = Fn11517(m, l2)
	a = m.M
	d = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto h
	}
	m.StepsLeft = d - 1
	Fn11763(m, b, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	l = 0
	i = l
	g = l
	h = l
	c = v
	j = k
	e = k
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 9:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	default:
		f = e
	}
a:
	c = c + 8
	e = f
	goto c
l:
	p = 3
	q = 1
	r = -3
	if base.B2i32(i != 2)|base.B2i32(uint32(p) < uint32(g))|(base.B2i32(g == q)|base.B2i32(uint32(p) < uint32(h)))|(base.B2i32(h == q)|base.B2i32(g != h)|(j&r|e&r)) == 0 {
		goto z
	}
	m.StepsLeft = d - 1
	Fn11755(m)
	a = m.M
	d = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11756(m, 9076941, 0, 8612588)
	a = m.M
	d = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = d - 1
	Fn11757(m, 6, 193, s, s)
	a = m.M
	d = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto j
e:
	f = e + 1
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		f = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto e
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad != 0 {
		f = e
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	goto e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab != 0 {
		f = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	c = c + 8
	j = j + 1
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z != 0 {
		f = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	c = c + 8
	j = j + 1
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X != 0 {
		f = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	c = c + 8
	goto c
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V != 0 {
		f = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	i = i + 1
	c = c + 8
	goto c
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T != 0 {
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	h = h + 1
	c = c + 8
	goto c
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R != 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	h = h + 1
	c = c + 8
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		f = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	h = h + 1
	c = c + 8
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		f = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	g = g + 1
	c = c + 8
	goto c
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K != 0 {
		f = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	g = g + 1
	c = c + 8
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		f = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	g = g + 1
	c = c + 8
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G != 0 {
		f = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	i = i + 1
	c = c + 8
	goto c
z:
	m.StepsLeft = d
	return b
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = d - 1
	Fn11763(m, ak, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = d - 1
	Fn11514(m, am)
	a = m.M
	d = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn11763(m, b, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8432(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, V, d, b, W, j, q, X, r, Y, s, t, Z, aa, k, ab int32
	var ac, e, f, ad, u, v, w, ae, x, af, y, ag, ah, g, ai, z int32
	var A, B, aj, C, ak, D, al, am, h, an, E, F, G, ao, H, ap int32
	var I, aq, ar, i, as, J, K, L, at, N, au, O, av, aw, P, l int32
	var Q, ax, ay, n, R, az, aA, S, aB, aC, aD, aE, T, aF, aG, aH int32
	var aI, aJ, aK, aL, U, aM, o int32
	var aN int64
	p = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	m.StepsLeft = c - 1
	b = Fn11760(m, 92, 9076941, p)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if b == 0 {
		o = p
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j != 0 {
		goto f
	}
	r = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&2048 != 0 {
		goto l
	}
	if e&49648 != 0 {
		goto m
	}
	if e&1536 != 0 {
		goto n
	}
	if e&12288 != 0 {
		goto o
	}
	if e&6 != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		goto p
	}
	n = P
	R = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if n == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = c - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK <= 0 {
		goto a
	}
c:
	o = b
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
b:
	m.StepsLeft = c
	return 0
a:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	m.StepsLeft = c - 1
	Fn8427(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	o = U
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q + 1
	if base.B2i32(0 < q) == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = X
	goto g
h:
	m.StepsLeft = c - 1
	t = Fn6311(m, s)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if t == 0 {
		goto a
	}
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	goto k
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto s
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if w == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = x
v:
	if y != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7600(m, ag)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad + 1
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = ae
	goto v
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	if B == 0 {
		goto y
	}
	m.StepsLeft = c - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = C
z:
	if D != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7600(m, al)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ai + 1
	goto x
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = aj
	goto z
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto A
	}
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if G == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = H
D:
	if I != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7600(m, aq)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = an + 1
	goto B
C:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = ao
	goto D
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto E
	}
F:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+44))
	if L == 0 {
		goto G
	}
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = N
H:
	if O != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn7600(m, av)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = as + 1
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = at
	goto H
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = Q + 1
	if base.B2i32(0 < Q) == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = ax
	R = ay
	goto q
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if S == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	aD = Fn8242(m, S, aB, d+12, aC)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn8276(m, aG)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	goto c
}
func Fn9139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, c, s, O, P, Q, R, S, T, U, t, u, V, W, X int32
	var v, Y, Z, aa, ab, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al int32
	var am, an, h, x, ao, ap, aq, ar, y, as, at, z, A, au, av, aw int32
	var ax, ay, i, g, az, d, B, C, aA, j, D, aB, k, E, aC, l int32
	var F, aD, n, G, aE, o, H, aF, p, I, aG, q, J, aH, aI, aJ int32
	var aK, aL, K, L, f, aM, aN, N, aO int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto g
	}
	e = l0 + 53
	c = l1
	s = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn9133(m, s)
	a = m.M
	b = m.StepsLeft
	switch O - 35 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 17:
		goto n
	case 18:
		goto o
	case 19:
		goto p
	case 40:
		goto q
	}
b:
	K = c + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		c = K
		s = L
		goto h
	}
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493689)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, f, N, N)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	f = 104
	goto f
d:
	m.StepsLeft = b
	return 0
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	m.StepsLeft = b - 1
	aK = Fn6729(m, c, int32(uint32(aJ)>>3)&1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto b
	}
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if as != 5 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	z = 20
	if at&z != z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, au)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A-1) < uint32(i) {
		goto r
	}
	g = i
s:
	if g != 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = e + az
	B = 1
	C = d - B
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	j = aA + B
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(j)
	if j&255 == j {
		goto e
	}
	D = d - 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(k)
	if k&255 == k {
		goto e
	}
	E = d - 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	l = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(l)
	if l&255 == l {
		goto e
	}
	F = d - 4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	n = aD + 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(n)
	if n&255 == n {
		goto e
	}
	G = d - 5
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	o = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(o)
	if o&255 == o {
		goto e
	}
	H = d - 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = aF + 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(p)
	if p&255 == p {
		goto e
	}
	I = d - 7
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	q = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(q)
	if q&255 == q {
		goto e
	}
	J = d - 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aI)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	goto b
j:
	h = 110
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(x-17) < 4294967280 {
		f = h
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ao&1 == 0 {
		f = h
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ap == -1 {
		f = h
		goto f
	}
	m.StepsLeft = b - 1
	aq = Fn6744(m, c, l0+181, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto c
	}
	goto b
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	am = Fn6729(m, c, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ae == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(af) < uint32(w) {
		goto v
	}
	m.StepsLeft = b - 1
	ag = Fn6744(m, c, e, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aj = Fn6750(m, c, e, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	goto b
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(Y) < uint32(v) {
		goto w
	}
	m.StepsLeft = b - 1
	Z = Fn6744(m, c, e, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ac = Fn6750(m, c, e, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == -1 {
		goto x
	}
	u = t
y:
	m.StepsLeft = b - 1
	V = Fn6729(m, c, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	T = Fn6729(m, c, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Q = Fn6729(m, c, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
x:
	u = 16
	goto y
w:
	f = 109
	goto f
v:
	f = 109
	goto f
r:
	g = A
	goto s
t:
	base.MemoryCopy(m, y, i+e-g, g)
	goto u
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, c, w, x, y, z, A, aj, ak, al, dv, k, dw, l, d, am int32
	var an, ao, ap, aq, ar, as, B, at, au, C, av, aw, ax, ay, az, aA int32
	var aB, aC, i, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, U, V, W, aV, aW, aX, X, Y, D, h, aY int32
	var E, n, aZ, o, a0, dx, a1, a2, a3, dy, a4, a5, a6, dz, a7, a8 int32
	var a9, dA, ba, bb, bc, bd, dB, be, bf, bg, bh, dC, bi, bj, bk, dD int32
	var bl, bm, p, e, bn, bo, F, bp, bq, br, bs, bt, G, bu, bv, H int32
	var bw, bx, by, bz, bA, bB, bC, bD, j, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, I, J, bY int32
	var bZ, b0, Z, q, aa, r, f, b1, b2, b3, b4, b5, b6, b7, b8, K int32
	var b9, ca, L, cb, cc, cd, ce, cf, cg, ch, ci, s, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, dE, dF int32
	var ab, cB, cC, cD, ac, ad, N, ae, af, cE, ag, ah, t, g, cF, cG int32
	var cH, O, cI, cJ, cK, cL, cM, P, cN, cO, Q, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, u, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, v, df, dG, ai, dH, R, dg, dI, dh, di int32
	var dJ, dj, dk, dl, dm, dK, dn, do, dL, dp, dq, dM, dr, ds, dt, S int32
	var T int32
	du = m.G0
	c = du - 16
	m.G0 = c
	w = l2 - 8
	x = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l7 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	ac = l0
	ad = l1
	N = l2
	ae = y
	af = x
	cE = w
q:
	if N == 0 {
		ds = ae
		dt = af
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	t = 8
	g = c + t
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = 4
	cI = 252645135
	cJ = (cG ^ int32(uint32(cH)>>(uint(O)%32))) & cI
	cK = cJ<<(uint(O)%32) ^ cH
	cL = 65535
	cM = cG ^ cJ
	P = 16
	cN = cK&cL ^ int32(uint32(cM)>>(uint(P)%32))
	cO = cN ^ cK
	Q = 2
	cP = cN<<(uint(P)%32) ^ cM
	cQ = 858993459
	cR = (int32(uint32(cO)>>(uint(Q)%32)) ^ cP) & cQ
	cS = cR ^ cP
	cT = cR<<(uint(Q)%32) ^ cO
	cU = 16711935
	cV = (int32(uint32(cS)>>(uint(t)%32)) ^ cT) & cU
	cW = cV ^ cT
	u = 1
	cX = cV<<(uint(t)%32) ^ cS
	cY = 1431655765
	cZ = (int32(uint32(cW)>>(uint(u)%32)) ^ cX) & cY
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ ^ cX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cZ<<(uint(u)%32) ^ cW
	m.StepsLeft = b - 1
	Fn9294(m, g, l5, cF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, g, l4, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, g, l3, cF)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c2 = (c0 ^ int32(uint32(c1)>>(uint(u)%32))) & cY
	c3 = c2 ^ c0
	c4 = c2<<(uint(u)%32) ^ c1
	c5 = (int32(uint32(c3)>>(uint(t)%32)) ^ c4) & cU
	c6 = c5 ^ c4
	c7 = c5<<(uint(t)%32) ^ c3
	c8 = (int32(uint32(c6)>>(uint(Q)%32)) ^ c7) & cQ
	c9 = c8<<(uint(Q)%32) ^ c6
	da = c7 ^ c8
	db = c9&cL ^ int32(uint32(da)>>(uint(P)%32))
	dc = db ^ c9
	dd = db<<(uint(P)%32) ^ da
	de = (int32(uint32(dc)>>(uint(O)%32)) ^ dd) & cI
	*(*int32)(unsafe.Add(a, uint32(g))) = de ^ dd
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = de<<(uint(O)%32) ^ dc
	v = ad + N
	df = ad + cE
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = dG ^ af
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = dH ^ ae
	switch N - 1 {
	case 0:
		dr = v
		goto c
	case 1:
		dp = v
		goto d
	case 2:
		dn = v
		goto e
	case 3:
		dl = v
		goto f
	case 4:
		dj = v
		goto g
	case 5:
		dh = 8
		goto h
	case 6:
		goto r
	default:
		S = ah
		T = ag
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l6))) = T
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	S = dt
	T = ds
	goto a
o:
	if l2 < 8 {
		goto s
	}
	z = l0
	A = l1
	aj = l2
	ak = y
	al = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv ^ ak
	k = 4
	dw = *(*int32)(unsafe.Add(a, uint32(z+k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dw ^ al
	l = 8
	d = c + l
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = 252645135
	ap = (am ^ int32(uint32(an)>>(uint(k)%32))) & ao
	aq = ap<<(uint(k)%32) ^ an
	ar = 65535
	as = am ^ ap
	B = 16
	at = aq&ar ^ int32(uint32(as)>>(uint(B)%32))
	au = at ^ aq
	C = 2
	av = at<<(uint(B)%32) ^ as
	aw = 858993459
	ax = (int32(uint32(au)>>(uint(C)%32)) ^ av) & aw
	ay = ax ^ av
	az = ax<<(uint(C)%32) ^ au
	aA = 16711935
	aB = (int32(uint32(ay)>>(uint(l)%32)) ^ az) & aA
	aC = aB ^ az
	i = 1
	aD = aB<<(uint(l)%32) ^ ay
	aE = 1431655765
	aF = (int32(uint32(aC)>>(uint(i)%32)) ^ aD) & aE
	*(*int32)(unsafe.Add(a, uint32(d))) = aF ^ aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF<<(uint(i)%32) ^ aC
	m.StepsLeft = b - 1
	Fn9294(m, d, l3, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, d, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, d, l5, i)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = (aG ^ int32(uint32(aH)>>(uint(i)%32))) & aE
	aJ = aI ^ aG
	aK = aI<<(uint(i)%32) ^ aH
	aL = (int32(uint32(aJ)>>(uint(l)%32)) ^ aK) & aA
	aM = aL ^ aK
	aN = aL<<(uint(l)%32) ^ aJ
	aO = (int32(uint32(aM)>>(uint(C)%32)) ^ aN) & aw
	aP = aO<<(uint(C)%32) ^ aM
	aQ = aN ^ aO
	aR = aP&ar ^ int32(uint32(aQ)>>(uint(B)%32))
	aS = aR ^ aP
	aT = aR<<(uint(B)%32) ^ aQ
	aU = (int32(uint32(aS)>>(uint(k)%32)) ^ aT) & ao
	*(*int32)(unsafe.Add(a, uint32(d))) = aU ^ aT
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU<<(uint(k)%32) ^ aS
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(A+4))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	W = 8
	aV = z + W
	aW = A + W
	aX = aj - W
	if 7 < uint32(aX) {
		z = aV
		A = aW
		aj = aX
		ak = V
		al = U
		goto t
	}
	X = aV
	Y = aW
	D = V
	h = U
	aY = l2 - w&-8 - 16
	E = l2 & 7
u:
	if E == 0 {
		ds = D
		dt = h
		goto b
	}
	n = X + E
	aZ = X + aY
	o = 0
	switch E - 1 {
	case 0:
		bi = o
		bj = n
		bk = h
		goto i
	case 1:
		be = o
		bf = n
		bg = h
		goto j
	case 2:
		ba = o
		bb = n
		bc = h
		goto k
	case 3:
		a7 = n
		a8 = h
		goto l
	case 4:
		a4 = o
		a5 = n
		goto m
	case 5:
		a1 = o
		a2 = 8
		goto n
	case 6:
		goto v
	default:
		bl = D
		bm = h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	p = 8
	e = c + p
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = 4
	bp = 252645135
	bq = (bn ^ int32(uint32(bo)>>(uint(F)%32))) & bp
	br = bq<<(uint(F)%32) ^ bo
	bs = 65535
	bt = bn ^ bq
	G = 16
	bu = br&bs ^ int32(uint32(bt)>>(uint(G)%32))
	bv = bu ^ br
	H = 2
	bw = bu<<(uint(G)%32) ^ bt
	bx = 858993459
	by = (int32(uint32(bv)>>(uint(H)%32)) ^ bw) & bx
	bz = by ^ bw
	bA = by<<(uint(H)%32) ^ bv
	bB = 16711935
	bC = (int32(uint32(bz)>>(uint(p)%32)) ^ bA) & bB
	bD = bC ^ bA
	j = 1
	bE = bC<<(uint(p)%32) ^ bz
	bF = 1431655765
	bG = (int32(uint32(bD)>>(uint(j)%32)) ^ bE) & bF
	*(*int32)(unsafe.Add(a, uint32(e))) = bG ^ bE
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bG<<(uint(j)%32) ^ bD
	m.StepsLeft = b - 1
	Fn9294(m, e, l3, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, e, l4, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, e, l5, j)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = (bH ^ int32(uint32(bI)>>(uint(j)%32))) & bF
	bK = bJ ^ bH
	bL = bJ<<(uint(j)%32) ^ bI
	bM = (int32(uint32(bK)>>(uint(p)%32)) ^ bL) & bB
	bN = bM ^ bL
	bO = bM<<(uint(p)%32) ^ bK
	bP = (int32(uint32(bN)>>(uint(H)%32)) ^ bO) & bx
	bQ = bP<<(uint(H)%32) ^ bN
	bR = bO ^ bP
	bS = bQ&bs ^ int32(uint32(bR)>>(uint(G)%32))
	bT = bS ^ bQ
	bU = bS<<(uint(G)%32) ^ bR
	bV = (int32(uint32(bT)>>(uint(F)%32)) ^ bU) & bp
	*(*int32)(unsafe.Add(a, uint32(e))) = bV ^ bU
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bV<<(uint(F)%32) ^ bT
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	S = bW
	T = bX
	goto a
s:
	X = l0
	Y = l1
	D = y
	h = x
	aY = w
	E = l2
	goto u
i:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bj-1))))
	bl = bi | dD ^ D
	bm = bk
	goto w
j:
	bh = bf - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = dC<<8 | be
	bj = bh
	bk = bg
	goto i
k:
	bd = bb - 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = dB<<16 | ba
	bf = bd
	bg = bc
	goto j
l:
	a9 = a7 - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = dA << 24
	bb = a9
	bc = a8
	goto k
m:
	a6 = a5 - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = a6
	a8 = a4 | dz ^ h
	goto l
n:
	a3 = a2 + aZ - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = dy<<8 | a1
	a5 = a3
	goto m
v:
	a0 = 7
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+a0))))
	a1 = dx << 16
	a2 = a0
	goto n
p:
	I = l0
	J = l1
	bY = l2
	bZ = y
	b0 = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	q = 4
	aa = *(*int32)(unsafe.Add(a, uint32(I+q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	r = 8
	f = c + r
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = 252645135
	b5 = (b2 ^ int32(uint32(b3)>>(uint(q)%32))) & b4
	b6 = b5<<(uint(q)%32) ^ b3
	b7 = 65535
	b8 = b2 ^ b5
	K = 16
	b9 = b6&b7 ^ int32(uint32(b8)>>(uint(K)%32))
	ca = b9 ^ b6
	L = 2
	cb = b9<<(uint(K)%32) ^ b8
	cc = 858993459
	cd = (int32(uint32(ca)>>(uint(L)%32)) ^ cb) & cc
	ce = cd ^ cb
	cf = cd<<(uint(L)%32) ^ ca
	cg = 16711935
	ch = (int32(uint32(ce)>>(uint(r)%32)) ^ cf) & cg
	ci = ch ^ cf
	s = 1
	cj = ch<<(uint(r)%32) ^ ce
	ck = 1431655765
	cl = (int32(uint32(ci)>>(uint(s)%32)) ^ cj) & ck
	*(*int32)(unsafe.Add(a, uint32(f))) = cl ^ cj
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cl<<(uint(s)%32) ^ ci
	m.StepsLeft = b - 1
	Fn9294(m, f, l5, b1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, f, l4, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, f, l3, b1)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = (cm ^ int32(uint32(cn)>>(uint(s)%32))) & ck
	cp = co ^ cm
	cq = co<<(uint(s)%32) ^ cn
	cr = (int32(uint32(cp)>>(uint(r)%32)) ^ cq) & cg
	cs = cr ^ cq
	ct = cr<<(uint(r)%32) ^ cp
	cu = (int32(uint32(cs)>>(uint(L)%32)) ^ ct) & cc
	cv = cu<<(uint(L)%32) ^ cs
	cw = ct ^ cu
	cx = cv&b7 ^ int32(uint32(cw)>>(uint(K)%32))
	cy = cx ^ cv
	cz = cx<<(uint(K)%32) ^ cw
	cA = (int32(uint32(cy)>>(uint(q)%32)) ^ cz) & b4
	*(*int32)(unsafe.Add(a, uint32(f))) = cA ^ cz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cA<<(uint(q)%32) ^ cy
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(J+4))) = b0 ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ ^ dF
	ab = 8
	cB = I + ab
	cC = J + ab
	cD = bY - ab
	if 7 < uint32(cD) {
		I = cB
		J = cC
		bY = cD
		bZ = Z
		b0 = aa
		goto x
	}
	ac = cB
	ad = cC
	N = l2 & 7
	ae = Z
	af = aa
	cE = l2 - w&-8 - 16
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(dr-1))) = uint8(R)
	S = ah
	T = ag
	goto a
d:
	dq = dp - 1
	dM = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(dM)
	dr = dq
	goto c
e:
	do = dn - 1
	dL = int32(uint32(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(dL)
	dp = do
	goto d
f:
	dm = dl - 1
	dK = int32(uint32(R) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(dK)
	dn = dm
	goto e
g:
	dk = dj - 1
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(ai)
	dl = dk
	goto f
h:
	di = df + dh - 1
	dJ = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dJ)
	dj = di
	goto g
r:
	dg = 7
	dI = int32(uint32(ai) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(df+dg))) = uint8(dI)
	dh = dg
	goto h
}
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, E, F, G, H, l, I, n, J, K, L, N, j, O, o int32
	var h, P, p, Q, R, S, q, T, e, U, V, r, s, i, W, X int32
	var t, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, u, ai, aj, ak, k int32
	var al, am, an, v, ao, ap, aq, ar, as, w, at, au, av, aw, ax, x int32
	var ay, az, y, aA, aB, aC, aD, aE, z, aF, A, aG, aH, aI, aJ, B int32
	var aK, aL, C, aM, D, aN, aO, g, d int32
	f = m.G0
	c = f + -64
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(b, uint32(aC)+20))
	m.StepsLeft = a - 1
	aE = Fn6512(m, aD)
	b = m.M
	a = m.StepsLeft
	z = base.I32_div_s(aE+7, int32(8))
	if uint32(l3) < uint32(z) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	B = Fn7874(m, l5, l4, l1, aI, aJ)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= B {
		g = B
		goto c
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, C, 8541434)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524292, D, D)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = C
b:
	m.G0 = c - -64
	m.StepsLeft = a
	return d
e:
	d = 1
	goto b
f:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(b, uint32(E)+20))
	m.StepsLeft = a - 1
	G = Fn6512(m, F)
	b = m.M
	a = m.StepsLeft
	H = base.I32_div_s(G+7, int32(8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = H
	goto e
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	goto e
i:
	aO = *(*int32)(unsafe.Add(b, uint32(c)+60))
	g = aO
	goto c
g:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch I - 1 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, y, 8541434)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11757(m, 57, 168, 8756941, 0)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = y
	goto b
j:
	m.StepsLeft = a - 1
	k = Fn8598(m, l)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if k <= 0 {
		goto l
	}
	if uint32(l3) < uint32(k) {
		goto m
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	w = 0
	at = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	au = Fn8301(m, as, w, w, l1, f+-4, l4, l5, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8541434)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524292, x, x)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = 0
	goto b
k:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if n == 0 {
		goto n
	}
	o = n
o:
	h = 0
	P = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	p = Fn7874(m, l5, l4, o, P, 5)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p <= 0 {
		goto p
	}
	e = p - 1
	U = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e+U))))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch r - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if r != 64 {
		goto t
	}
	s = 51
u:
	i = s
d:
	if V != i {
		goto v
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aa = Fn8598(m, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != e {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	u = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if l1 == u {
		g = e
		goto c
	}
	if uint32(l3) < uint32(e) {
		goto x
	}
	if e == 0 {
		g = e
		goto c
	}
	base.MemoryCopy(m, l1, u, e)
	g = e
	goto c
n:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(b, uint32(J)+20))
	m.StepsLeft = a - 1
	L = Fn6512(m, K)
	b = m.M
	a = m.StepsLeft
	N = base.I32_div_s(L+7, int32(8))
	m.StepsLeft = a - 1
	j = Fn11759(m, N, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = j
	if j == 0 {
		d = 0
		goto b
	}
	o = j
	goto o
a:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8541434)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524292, q, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = h
	goto b
s:
	i = 53
	goto d
r:
	i = 54
	goto d
q:
	i = 52
	goto d
t:
	s = -1
	goto u
v:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8541434)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 173, t, t)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = h
	goto b
w:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8541434)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	af = Fn8598(m, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = af
	m.StepsLeft = a - 1
	Fn11757(m, 57, 166, 8798134, f+-32)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = h
	goto b
x:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8541434)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, 8800123, f+-48)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = h
	goto b
l:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8541434)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 166, v, v)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = 0
	goto b
m:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8541434)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l3
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, 8800123, f+-16)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 0
	goto b
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, A, 8541434)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, 8800123, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = A
	goto b
}
func Fn11307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	l := m.StepsLeft
	a := m.M
	var cB, cC, cD, br, ca, I, hQ, cE, hR, cF, hS, cG, hT, cH, hU, cI int32
	var hV, cJ, hW, cK, cL, H, L, bh, bi, aB, cM, hX, hY, hZ, cN, cO int32
	var h0, b, cP, x, cQ, cb, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, C, n int32
	var N, bs, g, o, bt, O, bu, P, bv, Q, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, bw, bx, by, bz, cR, bj, cS, cc, cT, i4, cU, i5, cV, i6 int32
	var i7, cd, cW, i8, i9, ja, jb, cX, cY, jc, bA, jd, ce, cZ, je, jf int32
	var cf, jg, c, c0, y, c1, cg, jh, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, D int32
	var p, R, bB, h, q, bC, S, bD, T, bE, U, kb, kc, kd, ke, kf int32
	var kg, kh, ki, bF, bG, bH, bI, c2, bk, c3, ch, c4, kj, c5, kk, c6 int32
	var kl, km, ci, c7, kn, ko, kp, kq, c8, c9, cj, da, db, dc, dd, kr int32
	var ks, de, kt, d, df, z, dg, ck, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int32
	var E, r, V, bJ, i, s, bK, W, bL, X, bM, Y, lo, lp, lq, lr int32
	var ls, lt, lu, lv, bN, bO, bP, bQ, dh, bl, di, cl, dj, lw, dk, lx int32
	var dl, ly, lz, cm, dm, lA, lB, lC, lD, dn, do, dp, cn, dq, dr, ds int32
	var dt, du, dv, co, bR, bS, cp, dw, cq, dx, bT, J, bm, K, bn, aC int32
	var bo, dy, lE, e, dz, A, dA, cr, lF, lG, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var F, t, Z, bU, j, u, bV, aa, bW, ab, bX, ac, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, bY, bZ, b0, b1, dB, bp, dC, cs, dD, mK, dE, mL int32
	var dF, mM, mN, ct, dG, mO, mP, mQ, mR, dH, dI, dJ, dK, cu, cv, mS int32
	var f, dL, B, dM, cw, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, G, v, ad int32
	var b2, k, w, b3, ae, b4, af, b5, ag, nN, nO, nP, nQ, nR, nS, nT int32
	var nU, b6, b7, b8, b9, dN, bq, dO, cx, dP, nV, dQ, nW, dR, nX, nY int32
	var cy, dS, nZ, n0, n1, n2, dT, dU, dV, dW, cz, cA int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, n3, d5, d6, d7, d8, d9, ea, eb int64
	var ec, n4, ed, n5, ee, n6, ef, n7, eg, n8, eh, n9, ei, oa, ej, ob int64
	var ek, el, em, en, eo, ep, eq, er, es, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, ah, oc, ai, od, aj, oe, ak, of, og, oh, oi, oj, et, ok, ol int64
	var om, on, oo, op, oq, or, eu, os, ot, ou, ov, ow, ox, oy, oz, ev int64
	var oA, oB, oC, oD, oE, oF, oG, oH, ew, oI, oJ, oK, oL, oM, oN, oO int64
	var oP, ex, oQ, oR, oS, oT, oU, oV, oW, oX, ey, oY, oZ, o0, o1, o2 int64
	var o3, o4, o5, ez, o6, o7, o8, o9, pa, pb, pc, pd, eA, pe, pf, pg int64
	var ph, pi, pj, pk, pl, eB, pm, pn, po, pp, pq, pr, ps, pt, eC, pu int64
	var pv, pw, px, py, pz, pA, pB, eD, pC, pD, pE, pF, pG, pH, pI, pJ int64
	var eE, pK, pL, pM, pN, pO, pP, pQ, pR, eF, pS, pT, pU, pV, pW, pX int64
	var pY, pZ, eG, p0, p1, p2, p3, p4, p5, p6, p7, p8, eH, p9, qa, qb int64
	var qc, qd, qe, qf, qg, eI, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq int64
	var qr, qs, qt, qu, qv, qw, eJ, eK, eL, eM, eN, eO, eP, eQ, qx, eR int64
	var eS, eT, eU, eV, eW, eX, eY, qy, eZ, qz, e0, qA, e1, qB, e2, qC int64
	var e3, qD, e4, qE, e5, qF, e6, e7, e8, e9, fa, fb, fc, fd, fe, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, al, qG, am, qH, an, qI, ao, qJ, qK int64
	var qL, qM, qN, ff, qO, qP, qQ, qR, qS, qT, qU, qV, fg, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, fh, q4, q5, q6, q7, q8, q9, ra, rb, fi, rc int64
	var rd, re, rf, rg, rh, ri, rj, fj, rk, rl, rm, rn, ro, rp, rq, rr int64
	var fk, rs, rt, ru, rv, rw, rx, ry, rz, fl, rA, rB, rC, rD, rE, rF int64
	var rG, rH, fm, rI, rJ, rK, rL, rM, rN, rO, rP, fn, rQ, rR, rS, rT int64
	var rU, rV, rW, rX, fo, rY, rZ, r0, r1, r2, r3, r4, r5, fp, r6, r7 int64
	var r8, r9, sa, sb, sc, sd, fq, se, sf, sg, sh, si, sj, sk, sl, fr int64
	var sm, sn, so, sp, sq, sr, ss, st, fs, su, sv, sw, sx, sy, sz, sA int64
	var sB, sC, ft, sD, sE, sF, sG, sH, sI, sJ, sK, fu, sL, sM, sN, sO int64
	var sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, fv, fw, fx, fy int64
	var fz, fA, fB, fC, s1, fD, fE, fF, fG, fH, fI, fJ, fK, s2, fL, s3 int64
	var fM, s4, fN, s5, fO, s6, fP, s7, fQ, s8, fR, s9, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, aT, aU, aV, aW, aX, aY, aZ, a0, ap, ta, aq int64
	var tb, ar, tc, as, td, te, tf, tg, th, f1, ti, tj, tk, tl, tm, tn int64
	var to, tp, f2, tq, tr, ts, tt, tu, tv, tw, tx, f3, ty, tz, tA, tB int64
	var tC, tD, tE, tF, f4, tG, tH, tI, tJ, tK, tL, tM, tN, f5, tO, tP int64
	var tQ, tR, tS, tT, tU, tV, f6, tW, tX, tY, tZ, t0, t1, t2, t3, f7 int64
	var t4, t5, t6, t7, t8, t9, ua, ub, f8, uc, ud, ue, uf, ug, uh, ui int64
	var uj, f9, uk, ul, um, un, uo, up, uq, ur, ga, us, ut, uu, uv, uw int64
	var ux, uy, uz, gb, uA, uB, uC, uD, uE, uF, uG, uH, gc, uI, uJ, uK int64
	var uL, uM, uN, uO, uP, gd, uQ, uR, uS, uT, uU, uV, uW, uX, ge, uY int64
	var uZ, u0, u1, u2, u3, u4, u5, u6, gf, u7, u8, u9, va, vb, vc, vd int64
	var ve, gg, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs int64
	var vt, vu, gh, gi, gj, gk, gl, gm, gn, gp, vv, gq, gr, gs, gt, gu int64
	var gv, gw, gx, vw, gy, vx, gz, vy, gA, vz, gB, vA, gC, vB, gD, vC int64
	var gE, vD, gF, gG, gH, gI, gJ, gK, gL, gM, gN, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, at, vE, au, vF, av, vG, aw, vH, vI, vJ, vK, vL, gO int64
	var vM, vN, vO, vP, vQ, vR, vS, vT, gP, vU, vV, vW, vX, vY, vZ, v0 int64
	var v1, gQ, v2, v3, v4, v5, v6, v7, v8, v9, gR, wa, wb, wc, wd, we int64
	var wf, wg, wh, gS, wi, wj, wk, wl, wm, wn, wo, wp, gT, wq, wr, ws int64
	var wt, wu, wv, ww, wx, gU, wy, wz, wA, wB, wC, wD, wE, wF, gV, wG int64
	var wH, wI, wJ, wK, wL, wM, wN, gW, wO, wP, wQ, wR, wS, wT, wU, wV int64
	var gX, wW, wX, wY, wZ, w0, w1, w2, w3, gY, w4, w5, w6, w7, w8, w9 int64
	var xa, xb, gZ, xc, xd, xe, xf, xg, xh, xi, xj, g0, xk, xl, xm, xn int64
	var xo, xp, xq, xr, g1, xs, xt, xu, xv, xw, xx, xy, xz, xA, g2, xB int64
	var xC, xD, xE, xF, xG, xH, xI, g3, xJ, xK, xL, xM, xN, xO, xP, xQ int64
	var xR, xS, xT, xU, xV, xW, xX, xY, g4, g5, g6, g7, g8, g9, ha, hb int64
	var xZ, hc, hd, he, hf, hg, hh, hi, hj, x0, hk, x1, hl, x2, hm, x3 int64
	var hn, x4, ho, x5, hp, x6, hq, x7, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, a9, ba, bb, bc, bd, be, bf, bg, ax, x8, ay, x9, az, ya, aA int64
	var yb, yc, yd, ye, yf, hA, yg, yh, yi, yj, yk, yl, ym, yn, hB, yo int64
	var yp, yq, yr, ys, yt, yu, yv, hC, yw, yx, yy, yz, yA, yB, yC, yD int64
	var hD, yE, yF, yG, yH, yI, yJ, yK, yL, hE, yM, yN, yO, yP, yQ, yR int64
	var yS, yT, hF, yU, yV, yW, yX, yY, yZ, y0, y1, hG, y2, y3, y4, y5 int64
	var y6, y7, y8, y9, hH, za, zb, zc, zd, ze, zf, zg, zh, hI, zi, zj int64
	var zk, zl, zm, zn, zo, zp, hJ, zq, zr, zs, zt, zu, zv, zw, zx, hK int64
	var zy, zz, zA, zB, zC, zD, zE, zF, hL, zG, zH, zI, zJ, zK, zL, zM int64
	var zN, hM, zO, zP, zQ, zR, zS, zT, zU, zV, hN, zW, zX, zY, zZ, z0 int64
	var z1, z2, z3, z4, hO, z5, z6, z7, z8, z9, Aa, Ab, Ac, hP, Ad, Ae int64
	var Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As int64
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cC = cB + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cC
	cD = 7
	br = (0 - l2) & cD
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	I = ca & cD
	if uint32(cB) <= uint32(cC) {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cE = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cE
	if cE != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cF = hR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cF
	if cF != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cG = hS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cG
	if cG != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cH = hT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cH
	if cH != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cI = hU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = cI
	if cI != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cJ = hV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = cJ
	if cJ != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hW + 1
a:
	if I|br != 0 {
		goto g
	}
	dw = l1
	cq = l2
	dx = ca
h:
	if cq == 0 {
		goto b
	}
	bT = l0 - -64
	bm = dw
	bn = cq
	bo = dx
	J = bm
	K = bn
	aC = bo
c:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if aC != 0 {
		goto d
	}
	dy = int32(uint32(K) >> 9)
	if dy == 0 {
		goto d
	}
	lE = m.G0
	e = lE + -64
	dz = J & 7
	A = J
	dA = dy
i:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if dz != 0 {
		goto j
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l0)))
	vw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gx ^ vw
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	vx = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gy ^ vx
	gz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	vy = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gz ^ vy
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	vz = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gA ^ vz
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	vA = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gB ^ vA
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	vB = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gC ^ vB
	gD = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	vC = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gD ^ vC
	gE = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	vD = *(*int64)(unsafe.Add(a, uint32(A)+56))
	gF = gx
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
	gK = gC
	gL = gD
	gM = gE
	gN = gE ^ vD
k:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gN
	cr = 16384
	a1 = gF
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = gK
	a7 = gL
	a8 = gM
l:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+62)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+63)))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+58)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+51)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+59)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+45)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	at = 29
	F = 2040
	t = 3
	vE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	au = 37
	vF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	av = 45
	vG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	aw = 53
	Z = 56
	vH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	bU = base.I32_wrap_i64(a4)
	j = 6
	u = 16320
	vI = *(*int64)(unsafe.Add(a, uint32(bU<<(uint(j)%32)&u)+uint32(_consts[47])))
	bV = base.I32_wrap_i64(a3)
	aa = 2
	vJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	bW = base.I32_wrap_i64(a2)
	ab = 10
	vK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	bX = base.I32_wrap_i64(a1)
	ac = 18
	vL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	gO = vE ^ (vF ^ (vG ^ (vH ^ (vI ^ (vJ ^ (vK ^ vL))))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	vM = *(*int64)(unsafe.Add(a, uint32(mC<<(uint(j)%32))+uint32(_consts[44])))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	vN = *(*int64)(unsafe.Add(a, uint32(mD<<(uint(j)%32))+uint32(_consts[45])))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	vO = *(*int64)(unsafe.Add(a, uint32(mE<<(uint(j)%32))+uint32(_consts[46])))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	vP = *(*int64)(unsafe.Add(a, uint32(mF<<(uint(j)%32))+uint32(_consts[51])))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	vQ = *(*int64)(unsafe.Add(a, uint32(mG<<(uint(j)%32))+uint32(_consts[47])))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	vR = *(*int64)(unsafe.Add(a, uint32(mH<<(uint(j)%32))+uint32(_consts[48])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	vS = *(*int64)(unsafe.Add(a, uint32(mI<<(uint(j)%32))+uint32(_consts[50])))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	vT = *(*int64)(unsafe.Add(a, uint32(mJ<<(uint(j)%32))+uint32(_consts[49])))
	gP = gO ^ (vM ^ (vN ^ (vO ^ (vP ^ (vQ ^ (vR ^ (vS ^ vT)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gP
	bY = base.I32_wrap_i64(a8)
	vU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	vV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	vW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	vX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	vY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	vZ = *(*int64)(unsafe.Add(a, uint32(bV<<(uint(j)%32)&u)+uint32(_consts[47])))
	v0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	v1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	gQ = vU ^ (vV ^ (vW ^ (vX ^ (vY ^ (vZ ^ (v0 ^ v1))))))
	v2 = *(*int64)(unsafe.Add(a, uint32(mu<<(uint(j)%32))+uint32(_consts[50])))
	v3 = *(*int64)(unsafe.Add(a, uint32(mv<<(uint(j)%32))+uint32(_consts[44])))
	v4 = *(*int64)(unsafe.Add(a, uint32(mw<<(uint(j)%32))+uint32(_consts[45])))
	v5 = *(*int64)(unsafe.Add(a, uint32(mx<<(uint(j)%32))+uint32(_consts[46])))
	v6 = *(*int64)(unsafe.Add(a, uint32(my<<(uint(j)%32))+uint32(_consts[51])))
	v7 = *(*int64)(unsafe.Add(a, uint32(mz<<(uint(j)%32))+uint32(_consts[47])))
	v8 = *(*int64)(unsafe.Add(a, uint32(mA<<(uint(j)%32))+uint32(_consts[49])))
	v9 = *(*int64)(unsafe.Add(a, uint32(mB<<(uint(j)%32))+uint32(_consts[48])))
	gR = gQ ^ (v2 ^ (v3 ^ (v4 ^ (v5 ^ (v6 ^ (v7 ^ (v8 ^ v9)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gR
	wa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	bZ = base.I32_wrap_i64(a7)
	wb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	wc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	wd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	we = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	wf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	wg = *(*int64)(unsafe.Add(a, uint32(bW<<(uint(j)%32)&u)+uint32(_consts[47])))
	wh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	gS = wa ^ (wb ^ (wc ^ (wd ^ (we ^ (wf ^ (wg ^ wh))))))
	wi = *(*int64)(unsafe.Add(a, uint32(mm<<(uint(j)%32))+uint32(_consts[49])))
	wj = *(*int64)(unsafe.Add(a, uint32(mn<<(uint(j)%32))+uint32(_consts[50])))
	wk = *(*int64)(unsafe.Add(a, uint32(mo<<(uint(j)%32))+uint32(_consts[44])))
	wl = *(*int64)(unsafe.Add(a, uint32(mp<<(uint(j)%32))+uint32(_consts[45])))
	wm = *(*int64)(unsafe.Add(a, uint32(mq<<(uint(j)%32))+uint32(_consts[46])))
	wn = *(*int64)(unsafe.Add(a, uint32(mr<<(uint(j)%32))+uint32(_consts[51])))
	wo = *(*int64)(unsafe.Add(a, uint32(ms<<(uint(j)%32))+uint32(_consts[48])))
	wp = *(*int64)(unsafe.Add(a, uint32(mt<<(uint(j)%32))+uint32(_consts[47])))
	gT = gS ^ (wi ^ (wj ^ (wk ^ (wl ^ (wm ^ (wn ^ (wo ^ wp)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gT
	wq = *(*int64)(unsafe.Add(a, uint32(bY<<(uint(j)%32)&u)+uint32(_consts[47])))
	wr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	b0 = base.I32_wrap_i64(a6)
	ws = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	b1 = base.I32_wrap_i64(a5)
	wt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	wu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	wv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	ww = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	wx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	gU = wq ^ (wr ^ (ws ^ (wt ^ (wu ^ (wv ^ (ww ^ wx))))))
	wy = *(*int64)(unsafe.Add(a, uint32(me<<(uint(j)%32))+uint32(_consts[47])))
	wz = *(*int64)(unsafe.Add(a, uint32(mf<<(uint(j)%32))+uint32(_consts[48])))
	wA = *(*int64)(unsafe.Add(a, uint32(mg<<(uint(j)%32))+uint32(_consts[49])))
	wB = *(*int64)(unsafe.Add(a, uint32(mh<<(uint(j)%32))+uint32(_consts[50])))
	wC = *(*int64)(unsafe.Add(a, uint32(mi<<(uint(j)%32))+uint32(_consts[44])))
	wD = *(*int64)(unsafe.Add(a, uint32(mj<<(uint(j)%32))+uint32(_consts[45])))
	wE = *(*int64)(unsafe.Add(a, uint32(mk<<(uint(j)%32))+uint32(_consts[51])))
	wF = *(*int64)(unsafe.Add(a, uint32(ml<<(uint(j)%32))+uint32(_consts[46])))
	gV = gU ^ (wy ^ (wz ^ (wA ^ (wB ^ (wC ^ (wD ^ (wE ^ wF)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gV
	wG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	wH = *(*int64)(unsafe.Add(a, uint32(bZ<<(uint(j)%32)&u)+uint32(_consts[47])))
	wI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	wJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	wK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	wL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	wM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	wN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	gW = wG ^ (wH ^ (wI ^ (wJ ^ (wK ^ (wL ^ (wM ^ wN))))))
	wO = *(*int64)(unsafe.Add(a, uint32(l6<<(uint(j)%32))+uint32(_consts[51])))
	wP = *(*int64)(unsafe.Add(a, uint32(l7<<(uint(j)%32))+uint32(_consts[47])))
	wQ = *(*int64)(unsafe.Add(a, uint32(l8<<(uint(j)%32))+uint32(_consts[48])))
	wR = *(*int64)(unsafe.Add(a, uint32(l9<<(uint(j)%32))+uint32(_consts[49])))
	wS = *(*int64)(unsafe.Add(a, uint32(ma<<(uint(j)%32))+uint32(_consts[50])))
	wT = *(*int64)(unsafe.Add(a, uint32(mb<<(uint(j)%32))+uint32(_consts[44])))
	wU = *(*int64)(unsafe.Add(a, uint32(mc<<(uint(j)%32))+uint32(_consts[46])))
	wV = *(*int64)(unsafe.Add(a, uint32(md<<(uint(j)%32))+uint32(_consts[45])))
	gX = gW ^ (wO ^ (wP ^ (wQ ^ (wR ^ (wS ^ (wT ^ (wU ^ wV)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gX
	wW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	wX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	wY = *(*int64)(unsafe.Add(a, uint32(b0<<(uint(j)%32)&u)+uint32(_consts[47])))
	wZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	w0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	w1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	w2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	w3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	gY = wW ^ (wX ^ (wY ^ (wZ ^ (w0 ^ (w1 ^ (w2 ^ w3))))))
	w4 = *(*int64)(unsafe.Add(a, uint32(lV<<(uint(j)%32))+uint32(_consts[46])))
	w5 = *(*int64)(unsafe.Add(a, uint32(lW<<(uint(j)%32))+uint32(_consts[51])))
	w6 = *(*int64)(unsafe.Add(a, uint32(lX<<(uint(j)%32))+uint32(_consts[47])))
	w7 = *(*int64)(unsafe.Add(a, uint32(lY<<(uint(j)%32))+uint32(_consts[48])))
	w8 = *(*int64)(unsafe.Add(a, uint32(lZ<<(uint(j)%32))+uint32(_consts[49])))
	w9 = *(*int64)(unsafe.Add(a, uint32(l3<<(uint(j)%32))+uint32(_consts[50])))
	xa = *(*int64)(unsafe.Add(a, uint32(l4<<(uint(j)%32))+uint32(_consts[45])))
	xb = *(*int64)(unsafe.Add(a, uint32(l5<<(uint(j)%32))+uint32(_consts[44])))
	gZ = gY ^ (w4 ^ (w5 ^ (w6 ^ (w7 ^ (w8 ^ (w9 ^ (xa ^ xb)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gZ
	xc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	xd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	xe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	xf = *(*int64)(unsafe.Add(a, uint32(b1<<(uint(j)%32)&u)+uint32(_consts[47])))
	xg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	xh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	xi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	xj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	g0 = xc ^ (xd ^ (xe ^ (xf ^ (xg ^ (xh ^ (xi ^ xj))))))
	xk = *(*int64)(unsafe.Add(a, uint32(lN<<(uint(j)%32))+uint32(_consts[45])))
	xl = *(*int64)(unsafe.Add(a, uint32(lO<<(uint(j)%32))+uint32(_consts[46])))
	xm = *(*int64)(unsafe.Add(a, uint32(lP<<(uint(j)%32))+uint32(_consts[51])))
	xn = *(*int64)(unsafe.Add(a, uint32(lQ<<(uint(j)%32))+uint32(_consts[47])))
	xo = *(*int64)(unsafe.Add(a, uint32(lR<<(uint(j)%32))+uint32(_consts[48])))
	xp = *(*int64)(unsafe.Add(a, uint32(lS<<(uint(j)%32))+uint32(_consts[49])))
	xq = *(*int64)(unsafe.Add(a, uint32(lT<<(uint(j)%32))+uint32(_consts[44])))
	xr = *(*int64)(unsafe.Add(a, uint32(lU<<(uint(j)%32))+uint32(_consts[50])))
	g1 = g0 ^ (xk ^ (xl ^ (xm ^ (xn ^ (xo ^ (xp ^ (xq ^ xr)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g1
	xs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(aa)%32))&u)+uint32(_consts[48])))
	xt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ab)%32))&u)+uint32(_consts[49])))
	xu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ac)%32))&u)+uint32(_consts[50])))
	xv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(at)%64)))&F<<(uint(t)%32))+uint32(_consts[44])))
	xw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(au)%64)))&F<<(uint(t)%32))+uint32(_consts[45])))
	xx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(av)%64)))&F<<(uint(t)%32))+uint32(_consts[46])))
	xy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(aw)%64)))<<(uint(t)%32)|Z)+uint32(_consts[47])))
	xz = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[47])))
	xA = *(*int64)(unsafe.Add(a, uint32(bX<<(uint(j)%32)&u)+uint32(_consts[47])))
	g2 = xs ^ (xt ^ (xu ^ (xv ^ (xw ^ (xx ^ (xy ^ (xz ^ xA)))))))
	xB = *(*int64)(unsafe.Add(a, uint32(lF<<(uint(j)%32))+uint32(_consts[48])))
	xC = *(*int64)(unsafe.Add(a, uint32(lG<<(uint(j)%32))+uint32(_consts[49])))
	xD = *(*int64)(unsafe.Add(a, uint32(lH<<(uint(j)%32))+uint32(_consts[50])))
	xE = *(*int64)(unsafe.Add(a, uint32(lI<<(uint(j)%32))+uint32(_consts[44])))
	xF = *(*int64)(unsafe.Add(a, uint32(lJ<<(uint(j)%32))+uint32(_consts[45])))
	xG = *(*int64)(unsafe.Add(a, uint32(lK<<(uint(j)%32))+uint32(_consts[46])))
	xH = *(*int64)(unsafe.Add(a, uint32(lL<<(uint(j)%32))+uint32(_consts[47])))
	xI = *(*int64)(unsafe.Add(a, uint32(lM<<(uint(j)%32))+uint32(_consts[51])))
	g3 = g2 ^ (xB ^ (xC ^ (xD ^ (xE ^ (xF ^ (xG ^ (xH ^ xI)))))))
	*(*int64)(unsafe.Add(a, uint32(e))) = g3
	dB = cr + 8
	if dB != 16464 {
		cr = dB
		a1 = g2
		a2 = gS
		a3 = gQ
		a4 = gO
		a5 = g0
		a6 = gY
		a7 = gW
		a8 = gU
		goto l
	}
	if dz != 0 {
		goto m
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(A)))
	xK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xJ ^ xK ^ g3
	xL = *(*int64)(unsafe.Add(a, uint32(A)+8))
	xM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xL ^ xM ^ gT
	xN = *(*int64)(unsafe.Add(a, uint32(A)+16))
	xO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xN ^ xO ^ gR
	xP = *(*int64)(unsafe.Add(a, uint32(A)+24))
	xQ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xP ^ xQ ^ gP
	xR = *(*int64)(unsafe.Add(a, uint32(A)+32))
	xS = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xR ^ xS ^ g1
	xT = *(*int64)(unsafe.Add(a, uint32(A)+40))
	xU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = xT ^ xU ^ gZ
	xV = *(*int64)(unsafe.Add(a, uint32(A)+48))
	xW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = xV ^ xW ^ gX
	xX = *(*int64)(unsafe.Add(a, uint32(A)+56))
	xY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = xX ^ xY ^ gV
n:
	dI = dA - 1
	if dI != 0 {
		A = A - -64
		dA = dI
		goto i
	}
	dJ = K & 511
	if dJ != 0 {
		bm = J + int32(uint32(K)>>3)&536870848
		bn = dJ
		bo = 0
		J = bm
		K = bn
		aC = bo
		goto c
	}
b:
	m.StepsLeft = l
	return
g:
	if l2 == 0 {
		goto b
	}
	cK = 8
	cL = cK - I
	H = l0 - -64
	L = l1
	bh = l2
	bi = ca
o:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	aB = int32(uint32(bi) >> 3)
	if I == br {
		goto p
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bA = jc << (uint(br) % 32)
	if 9 <= uint32(bh) {
		goto q
	}
	if I != 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(H+aB))) = uint8(bA)
s:
	de = bh + bi
	if de != 512 {
		goto t
	}
	kt = m.G0
	d = kt + -64
	df = H & 7
	z = H
	dg = 1
u:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if df != 0 {
		goto v
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l0)))
	s2 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fK ^ s2
	fL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fL ^ s3
	fM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s4 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fM ^ s4
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s5 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fN ^ s5
	fO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	s6 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fO ^ s6
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	s7 = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fP ^ s7
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	s8 = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fQ ^ s8
	fR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	s9 = *(*int64)(unsafe.Add(a, uint32(z)+56))
	fS = fK
	fT = fL
	fU = fM
	fV = fN
	fW = fO
	fX = fP
	fY = fQ
	fZ = fR
	f0 = fR ^ s9
w:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f0
	ck = 16384
	aT = fS
	aU = fT
	aV = fU
	aW = fV
	aX = fW
	aY = fX
	aZ = fY
	a0 = fZ
x:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ap = 29
	E = 2040
	r = 3
	ta = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	aq = 37
	tb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	ar = 45
	tc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	as = 53
	V = 56
	td = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	bJ = base.I32_wrap_i64(aW)
	i = 6
	s = 16320
	te = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(i)%32)&s)+uint32(_consts[47])))
	bK = base.I32_wrap_i64(aV)
	W = 2
	tf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(W)%32))&s)+uint32(_consts[48])))
	bL = base.I32_wrap_i64(aU)
	X = 10
	tg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(X)%32))&s)+uint32(_consts[49])))
	bM = base.I32_wrap_i64(aT)
	Y = 18
	th = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	f1 = ta ^ (tb ^ (tc ^ (td ^ (te ^ (tf ^ (tg ^ th))))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	ti = *(*int64)(unsafe.Add(a, uint32(lo<<(uint(i)%32))+uint32(_consts[44])))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	tj = *(*int64)(unsafe.Add(a, uint32(lp<<(uint(i)%32))+uint32(_consts[45])))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	tk = *(*int64)(unsafe.Add(a, uint32(lq<<(uint(i)%32))+uint32(_consts[46])))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	tl = *(*int64)(unsafe.Add(a, uint32(lr<<(uint(i)%32))+uint32(_consts[51])))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	tm = *(*int64)(unsafe.Add(a, uint32(ls<<(uint(i)%32))+uint32(_consts[47])))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	tn = *(*int64)(unsafe.Add(a, uint32(lt<<(uint(i)%32))+uint32(_consts[48])))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	to = *(*int64)(unsafe.Add(a, uint32(lu<<(uint(i)%32))+uint32(_consts[50])))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	tp = *(*int64)(unsafe.Add(a, uint32(lv<<(uint(i)%32))+uint32(_consts[49])))
	f2 = f1 ^ (ti ^ (tj ^ (tk ^ (tl ^ (tm ^ (tn ^ (to ^ tp)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f2
	bN = base.I32_wrap_i64(a0)
	tq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	tr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	ts = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	tt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	tu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	tv = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(i)%32)&s)+uint32(_consts[47])))
	tw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(W)%32))&s)+uint32(_consts[48])))
	tx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(X)%32))&s)+uint32(_consts[49])))
	f3 = tq ^ (tr ^ (ts ^ (tt ^ (tu ^ (tv ^ (tw ^ tx))))))
	ty = *(*int64)(unsafe.Add(a, uint32(lg<<(uint(i)%32))+uint32(_consts[50])))
	tz = *(*int64)(unsafe.Add(a, uint32(lh<<(uint(i)%32))+uint32(_consts[44])))
	tA = *(*int64)(unsafe.Add(a, uint32(li<<(uint(i)%32))+uint32(_consts[45])))
	tB = *(*int64)(unsafe.Add(a, uint32(lj<<(uint(i)%32))+uint32(_consts[46])))
	tC = *(*int64)(unsafe.Add(a, uint32(lk<<(uint(i)%32))+uint32(_consts[51])))
	tD = *(*int64)(unsafe.Add(a, uint32(ll<<(uint(i)%32))+uint32(_consts[47])))
	tE = *(*int64)(unsafe.Add(a, uint32(lm<<(uint(i)%32))+uint32(_consts[49])))
	tF = *(*int64)(unsafe.Add(a, uint32(ln<<(uint(i)%32))+uint32(_consts[48])))
	f4 = f3 ^ (ty ^ (tz ^ (tA ^ (tB ^ (tC ^ (tD ^ (tE ^ tF)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f4
	tG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(X)%32))&s)+uint32(_consts[49])))
	bO = base.I32_wrap_i64(aZ)
	tH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	tI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	tJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	tK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	tL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	tM = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(i)%32)&s)+uint32(_consts[47])))
	tN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(W)%32))&s)+uint32(_consts[48])))
	f5 = tG ^ (tH ^ (tI ^ (tJ ^ (tK ^ (tL ^ (tM ^ tN))))))
	tO = *(*int64)(unsafe.Add(a, uint32(k8<<(uint(i)%32))+uint32(_consts[49])))
	tP = *(*int64)(unsafe.Add(a, uint32(k9<<(uint(i)%32))+uint32(_consts[50])))
	tQ = *(*int64)(unsafe.Add(a, uint32(la<<(uint(i)%32))+uint32(_consts[44])))
	tR = *(*int64)(unsafe.Add(a, uint32(lb<<(uint(i)%32))+uint32(_consts[45])))
	tS = *(*int64)(unsafe.Add(a, uint32(lc<<(uint(i)%32))+uint32(_consts[46])))
	tT = *(*int64)(unsafe.Add(a, uint32(ld<<(uint(i)%32))+uint32(_consts[51])))
	tU = *(*int64)(unsafe.Add(a, uint32(le<<(uint(i)%32))+uint32(_consts[48])))
	tV = *(*int64)(unsafe.Add(a, uint32(lf<<(uint(i)%32))+uint32(_consts[47])))
	f6 = f5 ^ (tO ^ (tP ^ (tQ ^ (tR ^ (tS ^ (tT ^ (tU ^ tV)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f6
	tW = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(i)%32)&s)+uint32(_consts[47])))
	tX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32))&s)+uint32(_consts[48])))
	bP = base.I32_wrap_i64(aY)
	tY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(X)%32))&s)+uint32(_consts[49])))
	bQ = base.I32_wrap_i64(aX)
	tZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	t0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	t1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	t2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	t3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	f7 = tW ^ (tX ^ (tY ^ (tZ ^ (t0 ^ (t1 ^ (t2 ^ t3))))))
	t4 = *(*int64)(unsafe.Add(a, uint32(k0<<(uint(i)%32))+uint32(_consts[47])))
	t5 = *(*int64)(unsafe.Add(a, uint32(k1<<(uint(i)%32))+uint32(_consts[48])))
	t6 = *(*int64)(unsafe.Add(a, uint32(k2<<(uint(i)%32))+uint32(_consts[49])))
	t7 = *(*int64)(unsafe.Add(a, uint32(k3<<(uint(i)%32))+uint32(_consts[50])))
	t8 = *(*int64)(unsafe.Add(a, uint32(k4<<(uint(i)%32))+uint32(_consts[44])))
	t9 = *(*int64)(unsafe.Add(a, uint32(k5<<(uint(i)%32))+uint32(_consts[45])))
	ua = *(*int64)(unsafe.Add(a, uint32(k6<<(uint(i)%32))+uint32(_consts[51])))
	ub = *(*int64)(unsafe.Add(a, uint32(k7<<(uint(i)%32))+uint32(_consts[46])))
	f8 = f7 ^ (t4 ^ (t5 ^ (t6 ^ (t7 ^ (t8 ^ (t9 ^ (ua ^ ub)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f8
	uc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	ud = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(i)%32)&s)+uint32(_consts[47])))
	ue = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(W)%32))&s)+uint32(_consts[48])))
	uf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(X)%32))&s)+uint32(_consts[49])))
	ug = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	uh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	ui = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	uj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	f9 = uc ^ (ud ^ (ue ^ (uf ^ (ug ^ (uh ^ (ui ^ uj))))))
	uk = *(*int64)(unsafe.Add(a, uint32(kS<<(uint(i)%32))+uint32(_consts[51])))
	ul = *(*int64)(unsafe.Add(a, uint32(kT<<(uint(i)%32))+uint32(_consts[47])))
	um = *(*int64)(unsafe.Add(a, uint32(kU<<(uint(i)%32))+uint32(_consts[48])))
	un = *(*int64)(unsafe.Add(a, uint32(kV<<(uint(i)%32))+uint32(_consts[49])))
	uo = *(*int64)(unsafe.Add(a, uint32(kW<<(uint(i)%32))+uint32(_consts[50])))
	up = *(*int64)(unsafe.Add(a, uint32(kX<<(uint(i)%32))+uint32(_consts[44])))
	uq = *(*int64)(unsafe.Add(a, uint32(kY<<(uint(i)%32))+uint32(_consts[46])))
	ur = *(*int64)(unsafe.Add(a, uint32(kZ<<(uint(i)%32))+uint32(_consts[45])))
	ga = f9 ^ (uk ^ (ul ^ (um ^ (un ^ (uo ^ (up ^ (uq ^ ur)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ga
	us = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	ut = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	uu = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(i)%32)&s)+uint32(_consts[47])))
	uv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(W)%32))&s)+uint32(_consts[48])))
	uw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(X)%32))&s)+uint32(_consts[49])))
	ux = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	uy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	uz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	gb = us ^ (ut ^ (uu ^ (uv ^ (uw ^ (ux ^ (uy ^ uz))))))
	uA = *(*int64)(unsafe.Add(a, uint32(kK<<(uint(i)%32))+uint32(_consts[46])))
	uB = *(*int64)(unsafe.Add(a, uint32(kL<<(uint(i)%32))+uint32(_consts[51])))
	uC = *(*int64)(unsafe.Add(a, uint32(kM<<(uint(i)%32))+uint32(_consts[47])))
	uD = *(*int64)(unsafe.Add(a, uint32(kN<<(uint(i)%32))+uint32(_consts[48])))
	uE = *(*int64)(unsafe.Add(a, uint32(kO<<(uint(i)%32))+uint32(_consts[49])))
	uF = *(*int64)(unsafe.Add(a, uint32(kP<<(uint(i)%32))+uint32(_consts[50])))
	uG = *(*int64)(unsafe.Add(a, uint32(kQ<<(uint(i)%32))+uint32(_consts[45])))
	uH = *(*int64)(unsafe.Add(a, uint32(kR<<(uint(i)%32))+uint32(_consts[44])))
	gc = gb ^ (uA ^ (uB ^ (uC ^ (uD ^ (uE ^ (uF ^ (uG ^ uH)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gc
	uI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	uJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	uK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	uL = *(*int64)(unsafe.Add(a, uint32(bQ<<(uint(i)%32)&s)+uint32(_consts[47])))
	uM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(W)%32))&s)+uint32(_consts[48])))
	uN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(X)%32))&s)+uint32(_consts[49])))
	uO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	uP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	gd = uI ^ (uJ ^ (uK ^ (uL ^ (uM ^ (uN ^ (uO ^ uP))))))
	uQ = *(*int64)(unsafe.Add(a, uint32(kC<<(uint(i)%32))+uint32(_consts[45])))
	uR = *(*int64)(unsafe.Add(a, uint32(kD<<(uint(i)%32))+uint32(_consts[46])))
	uS = *(*int64)(unsafe.Add(a, uint32(kE<<(uint(i)%32))+uint32(_consts[51])))
	uT = *(*int64)(unsafe.Add(a, uint32(kF<<(uint(i)%32))+uint32(_consts[47])))
	uU = *(*int64)(unsafe.Add(a, uint32(kG<<(uint(i)%32))+uint32(_consts[48])))
	uV = *(*int64)(unsafe.Add(a, uint32(kH<<(uint(i)%32))+uint32(_consts[49])))
	uW = *(*int64)(unsafe.Add(a, uint32(kI<<(uint(i)%32))+uint32(_consts[44])))
	uX = *(*int64)(unsafe.Add(a, uint32(kJ<<(uint(i)%32))+uint32(_consts[50])))
	ge = gd ^ (uQ ^ (uR ^ (uS ^ (uT ^ (uU ^ (uV ^ (uW ^ uX)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ge
	uY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(W)%32))&s)+uint32(_consts[48])))
	uZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(X)%32))&s)+uint32(_consts[49])))
	u0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(Y)%32))&s)+uint32(_consts[50])))
	u1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ap)%64)))&E<<(uint(r)%32))+uint32(_consts[44])))
	u2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(aq)%64)))&E<<(uint(r)%32))+uint32(_consts[45])))
	u3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ar)%64)))&E<<(uint(r)%32))+uint32(_consts[46])))
	u4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(as)%64)))<<(uint(r)%32)|V)+uint32(_consts[47])))
	u5 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[47])))
	u6 = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(i)%32)&s)+uint32(_consts[47])))
	gf = uY ^ (uZ ^ (u0 ^ (u1 ^ (u2 ^ (u3 ^ (u4 ^ (u5 ^ u6)))))))
	u7 = *(*int64)(unsafe.Add(a, uint32(ku<<(uint(i)%32))+uint32(_consts[48])))
	u8 = *(*int64)(unsafe.Add(a, uint32(kv<<(uint(i)%32))+uint32(_consts[49])))
	u9 = *(*int64)(unsafe.Add(a, uint32(kw<<(uint(i)%32))+uint32(_consts[50])))
	va = *(*int64)(unsafe.Add(a, uint32(kx<<(uint(i)%32))+uint32(_consts[44])))
	vb = *(*int64)(unsafe.Add(a, uint32(ky<<(uint(i)%32))+uint32(_consts[45])))
	vc = *(*int64)(unsafe.Add(a, uint32(kz<<(uint(i)%32))+uint32(_consts[46])))
	vd = *(*int64)(unsafe.Add(a, uint32(kA<<(uint(i)%32))+uint32(_consts[47])))
	ve = *(*int64)(unsafe.Add(a, uint32(kB<<(uint(i)%32))+uint32(_consts[51])))
	gg = gf ^ (u7 ^ (u8 ^ (u9 ^ (va ^ (vb ^ (vc ^ (vd ^ ve)))))))
	*(*int64)(unsafe.Add(a, uint32(d))) = gg
	dh = ck + 8
	if dh != 16464 {
		ck = dh
		aT = gf
		aU = f5
		aV = f3
		aW = f1
		aX = gd
		aY = gb
		aZ = f9
		a0 = f7
		goto x
	}
	if df != 0 {
		goto y
	}
	vf = *(*int64)(unsafe.Add(a, uint32(z)))
	vg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vf ^ vg ^ gg
	vh = *(*int64)(unsafe.Add(a, uint32(z)+8))
	vi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vh ^ vi ^ f6
	vj = *(*int64)(unsafe.Add(a, uint32(z)+16))
	vk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vj ^ vk ^ f4
	vl = *(*int64)(unsafe.Add(a, uint32(z)+24))
	vm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vl ^ vm ^ f2
	vn = *(*int64)(unsafe.Add(a, uint32(z)+32))
	vo = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vn ^ vo ^ ge
	vp = *(*int64)(unsafe.Add(a, uint32(z)+40))
	vq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = vp ^ vq ^ gc
	vr = *(*int64)(unsafe.Add(a, uint32(z)+48))
	vs = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = vr ^ vs ^ ga
	vt = *(*int64)(unsafe.Add(a, uint32(z)+56))
	vu = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = vt ^ vu ^ f8
z:
	do = dg - 1
	if do != 0 {
		z = z - -64
		dg = do
		goto u
	}
	dp = 0
	cn = dp
	dq = dp
A:
	if I == 0 {
		goto B
	}
	dr = L
	ds = 0
	dt = cn
	du = dq
	dv = bA << (uint(cL) % 32)
C:
	*(*uint8)(unsafe.Add(a, uint32(H+du))) = uint8(dv)
	co = dr
	bR = ds
	bS = dt
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bS
	if bR != 0 {
		L = co
		bh = bR
		bi = bS
		goto o
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cp
	dw = L + 1
	cq = bh - cN
	dx = cp
	goto h
f:
	goto D
p:
	cM = H + aB
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	hZ = hX | hY&int32(base.Ui32(int32(255))>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(hZ)
	cN = 8 - I
	cO = cN + bi
	if cO != 512 {
		cp = cO
		goto f
	}
	h0 = m.G0
	b = h0 + -64
	cP = H & 7
	x = H
	cQ = 1
E:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if cP != 0 {
		goto F
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l0)))
	n4 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec ^ n4
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	n5 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed ^ n5
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n6 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee ^ n6
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	n7 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef ^ n7
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	n8 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg ^ n8
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	n9 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh ^ n9
	ei = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	oa = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei ^ oa
	ej = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ob = *(*int64)(unsafe.Add(a, uint32(x)+56))
	ek = ec
	el = ed
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ej
	es = ej ^ ob
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = es
	cb = 16384
	aD = ek
	aE = el
	aF = em
	aG = en
	aH = eo
	aI = ep
	aJ = eq
	aK = er
H:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ah = 29
	C = 2040
	n = 3
	oc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	ai = 37
	od = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	aj = 45
	oe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	ak = 53
	N = 56
	of = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	bs = base.I32_wrap_i64(aG)
	g = 6
	o = 16320
	og = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(g)%32)&o)+uint32(_consts[47])))
	bt = base.I32_wrap_i64(aF)
	O = 2
	oh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(O)%32))&o)+uint32(_consts[48])))
	bu = base.I32_wrap_i64(aE)
	P = 10
	oi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(P)%32))&o)+uint32(_consts[49])))
	bv = base.I32_wrap_i64(aD)
	Q = 18
	oj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	et = oc ^ (od ^ (oe ^ (of ^ (og ^ (oh ^ (oi ^ oj))))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ok = *(*int64)(unsafe.Add(a, uint32(iW<<(uint(g)%32))+uint32(_consts[44])))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ol = *(*int64)(unsafe.Add(a, uint32(iX<<(uint(g)%32))+uint32(_consts[45])))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	om = *(*int64)(unsafe.Add(a, uint32(iY<<(uint(g)%32))+uint32(_consts[46])))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	on = *(*int64)(unsafe.Add(a, uint32(iZ<<(uint(g)%32))+uint32(_consts[51])))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	oo = *(*int64)(unsafe.Add(a, uint32(i0<<(uint(g)%32))+uint32(_consts[47])))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	op = *(*int64)(unsafe.Add(a, uint32(i1<<(uint(g)%32))+uint32(_consts[48])))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	oq = *(*int64)(unsafe.Add(a, uint32(i2<<(uint(g)%32))+uint32(_consts[50])))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	or = *(*int64)(unsafe.Add(a, uint32(i3<<(uint(g)%32))+uint32(_consts[49])))
	eu = et ^ (ok ^ (ol ^ (om ^ (on ^ (oo ^ (op ^ (oq ^ or)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eu
	bw = base.I32_wrap_i64(aK)
	os = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	ot = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	ou = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	ov = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	ow = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	ox = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(g)%32)&o)+uint32(_consts[47])))
	oy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(O)%32))&o)+uint32(_consts[48])))
	oz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(P)%32))&o)+uint32(_consts[49])))
	ev = os ^ (ot ^ (ou ^ (ov ^ (ow ^ (ox ^ (oy ^ oz))))))
	oA = *(*int64)(unsafe.Add(a, uint32(iO<<(uint(g)%32))+uint32(_consts[50])))
	oB = *(*int64)(unsafe.Add(a, uint32(iP<<(uint(g)%32))+uint32(_consts[44])))
	oC = *(*int64)(unsafe.Add(a, uint32(iQ<<(uint(g)%32))+uint32(_consts[45])))
	oD = *(*int64)(unsafe.Add(a, uint32(iR<<(uint(g)%32))+uint32(_consts[46])))
	oE = *(*int64)(unsafe.Add(a, uint32(iS<<(uint(g)%32))+uint32(_consts[51])))
	oF = *(*int64)(unsafe.Add(a, uint32(iT<<(uint(g)%32))+uint32(_consts[47])))
	oG = *(*int64)(unsafe.Add(a, uint32(iU<<(uint(g)%32))+uint32(_consts[49])))
	oH = *(*int64)(unsafe.Add(a, uint32(iV<<(uint(g)%32))+uint32(_consts[48])))
	ew = ev ^ (oA ^ (oB ^ (oC ^ (oD ^ (oE ^ (oF ^ (oG ^ oH)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	oI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(P)%32))&o)+uint32(_consts[49])))
	bx = base.I32_wrap_i64(aJ)
	oJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	oK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	oL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	oM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	oN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	oO = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(g)%32)&o)+uint32(_consts[47])))
	oP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(O)%32))&o)+uint32(_consts[48])))
	ex = oI ^ (oJ ^ (oK ^ (oL ^ (oM ^ (oN ^ (oO ^ oP))))))
	oQ = *(*int64)(unsafe.Add(a, uint32(iG<<(uint(g)%32))+uint32(_consts[49])))
	oR = *(*int64)(unsafe.Add(a, uint32(iH<<(uint(g)%32))+uint32(_consts[50])))
	oS = *(*int64)(unsafe.Add(a, uint32(iI<<(uint(g)%32))+uint32(_consts[44])))
	oT = *(*int64)(unsafe.Add(a, uint32(iJ<<(uint(g)%32))+uint32(_consts[45])))
	oU = *(*int64)(unsafe.Add(a, uint32(iK<<(uint(g)%32))+uint32(_consts[46])))
	oV = *(*int64)(unsafe.Add(a, uint32(iL<<(uint(g)%32))+uint32(_consts[51])))
	oW = *(*int64)(unsafe.Add(a, uint32(iM<<(uint(g)%32))+uint32(_consts[48])))
	oX = *(*int64)(unsafe.Add(a, uint32(iN<<(uint(g)%32))+uint32(_consts[47])))
	ey = ex ^ (oQ ^ (oR ^ (oS ^ (oT ^ (oU ^ (oV ^ (oW ^ oX)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ey
	oY = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(g)%32)&o)+uint32(_consts[47])))
	oZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(O)%32))&o)+uint32(_consts[48])))
	by = base.I32_wrap_i64(aI)
	o0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(P)%32))&o)+uint32(_consts[49])))
	bz = base.I32_wrap_i64(aH)
	o1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	o2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	o3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	o4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	o5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	ez = oY ^ (oZ ^ (o0 ^ (o1 ^ (o2 ^ (o3 ^ (o4 ^ o5))))))
	o6 = *(*int64)(unsafe.Add(a, uint32(iy<<(uint(g)%32))+uint32(_consts[47])))
	o7 = *(*int64)(unsafe.Add(a, uint32(iz<<(uint(g)%32))+uint32(_consts[48])))
	o8 = *(*int64)(unsafe.Add(a, uint32(iA<<(uint(g)%32))+uint32(_consts[49])))
	o9 = *(*int64)(unsafe.Add(a, uint32(iB<<(uint(g)%32))+uint32(_consts[50])))
	pa = *(*int64)(unsafe.Add(a, uint32(iC<<(uint(g)%32))+uint32(_consts[44])))
	pb = *(*int64)(unsafe.Add(a, uint32(iD<<(uint(g)%32))+uint32(_consts[45])))
	pc = *(*int64)(unsafe.Add(a, uint32(iE<<(uint(g)%32))+uint32(_consts[51])))
	pd = *(*int64)(unsafe.Add(a, uint32(iF<<(uint(g)%32))+uint32(_consts[46])))
	eA = ez ^ (o6 ^ (o7 ^ (o8 ^ (o9 ^ (pa ^ (pb ^ (pc ^ pd)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	pe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	pf = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(g)%32)&o)+uint32(_consts[47])))
	pg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(O)%32))&o)+uint32(_consts[48])))
	ph = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(P)%32))&o)+uint32(_consts[49])))
	pi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	pj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	pk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	pl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	eB = pe ^ (pf ^ (pg ^ (ph ^ (pi ^ (pj ^ (pk ^ pl))))))
	pm = *(*int64)(unsafe.Add(a, uint32(iq<<(uint(g)%32))+uint32(_consts[51])))
	pn = *(*int64)(unsafe.Add(a, uint32(ir<<(uint(g)%32))+uint32(_consts[47])))
	po = *(*int64)(unsafe.Add(a, uint32(is<<(uint(g)%32))+uint32(_consts[48])))
	pp = *(*int64)(unsafe.Add(a, uint32(it<<(uint(g)%32))+uint32(_consts[49])))
	pq = *(*int64)(unsafe.Add(a, uint32(iu<<(uint(g)%32))+uint32(_consts[50])))
	pr = *(*int64)(unsafe.Add(a, uint32(iv<<(uint(g)%32))+uint32(_consts[44])))
	ps = *(*int64)(unsafe.Add(a, uint32(iw<<(uint(g)%32))+uint32(_consts[46])))
	pt = *(*int64)(unsafe.Add(a, uint32(ix<<(uint(g)%32))+uint32(_consts[45])))
	eC = eB ^ (pm ^ (pn ^ (po ^ (pp ^ (pq ^ (pr ^ (ps ^ pt)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	pu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	pv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	pw = *(*int64)(unsafe.Add(a, uint32(by<<(uint(g)%32)&o)+uint32(_consts[47])))
	px = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(O)%32))&o)+uint32(_consts[48])))
	py = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(P)%32))&o)+uint32(_consts[49])))
	pz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	pA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	pB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	eD = pu ^ (pv ^ (pw ^ (px ^ (py ^ (pz ^ (pA ^ pB))))))
	pC = *(*int64)(unsafe.Add(a, uint32(ii<<(uint(g)%32))+uint32(_consts[46])))
	pD = *(*int64)(unsafe.Add(a, uint32(ij<<(uint(g)%32))+uint32(_consts[51])))
	pE = *(*int64)(unsafe.Add(a, uint32(ik<<(uint(g)%32))+uint32(_consts[47])))
	pF = *(*int64)(unsafe.Add(a, uint32(il<<(uint(g)%32))+uint32(_consts[48])))
	pG = *(*int64)(unsafe.Add(a, uint32(im<<(uint(g)%32))+uint32(_consts[49])))
	pH = *(*int64)(unsafe.Add(a, uint32(in<<(uint(g)%32))+uint32(_consts[50])))
	pI = *(*int64)(unsafe.Add(a, uint32(io<<(uint(g)%32))+uint32(_consts[45])))
	pJ = *(*int64)(unsafe.Add(a, uint32(ip<<(uint(g)%32))+uint32(_consts[44])))
	eE = eD ^ (pC ^ (pD ^ (pE ^ (pF ^ (pG ^ (pH ^ (pI ^ pJ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	pK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	pL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	pM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	pN = *(*int64)(unsafe.Add(a, uint32(bz<<(uint(g)%32)&o)+uint32(_consts[47])))
	pO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(O)%32))&o)+uint32(_consts[48])))
	pP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(P)%32))&o)+uint32(_consts[49])))
	pQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	pR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	eF = pK ^ (pL ^ (pM ^ (pN ^ (pO ^ (pP ^ (pQ ^ pR))))))
	pS = *(*int64)(unsafe.Add(a, uint32(h9<<(uint(g)%32))+uint32(_consts[45])))
	pT = *(*int64)(unsafe.Add(a, uint32(ia<<(uint(g)%32))+uint32(_consts[46])))
	pU = *(*int64)(unsafe.Add(a, uint32(ib<<(uint(g)%32))+uint32(_consts[51])))
	pV = *(*int64)(unsafe.Add(a, uint32(ic<<(uint(g)%32))+uint32(_consts[47])))
	pW = *(*int64)(unsafe.Add(a, uint32(id<<(uint(g)%32))+uint32(_consts[48])))
	pX = *(*int64)(unsafe.Add(a, uint32(ie<<(uint(g)%32))+uint32(_consts[49])))
	pY = *(*int64)(unsafe.Add(a, uint32(ig<<(uint(g)%32))+uint32(_consts[44])))
	pZ = *(*int64)(unsafe.Add(a, uint32(ih<<(uint(g)%32))+uint32(_consts[50])))
	eG = eF ^ (pS ^ (pT ^ (pU ^ (pV ^ (pW ^ (pX ^ (pY ^ pZ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	p0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(O)%32))&o)+uint32(_consts[48])))
	p1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(P)%32))&o)+uint32(_consts[49])))
	p2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(Q)%32))&o)+uint32(_consts[50])))
	p3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ah)%64)))&C<<(uint(n)%32))+uint32(_consts[44])))
	p4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ai)%64)))&C<<(uint(n)%32))+uint32(_consts[45])))
	p5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(aj)%64)))&C<<(uint(n)%32))+uint32(_consts[46])))
	p6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ak)%64)))<<(uint(n)%32)|N)+uint32(_consts[47])))
	p7 = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[47])))
	p8 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(g)%32)&o)+uint32(_consts[47])))
	eH = p0 ^ (p1 ^ (p2 ^ (p3 ^ (p4 ^ (p5 ^ (p6 ^ (p7 ^ p8)))))))
	p9 = *(*int64)(unsafe.Add(a, uint32(h1<<(uint(g)%32))+uint32(_consts[48])))
	qa = *(*int64)(unsafe.Add(a, uint32(h2<<(uint(g)%32))+uint32(_consts[49])))
	qb = *(*int64)(unsafe.Add(a, uint32(h3<<(uint(g)%32))+uint32(_consts[50])))
	qc = *(*int64)(unsafe.Add(a, uint32(h4<<(uint(g)%32))+uint32(_consts[44])))
	qd = *(*int64)(unsafe.Add(a, uint32(h5<<(uint(g)%32))+uint32(_consts[45])))
	qe = *(*int64)(unsafe.Add(a, uint32(h6<<(uint(g)%32))+uint32(_consts[46])))
	qf = *(*int64)(unsafe.Add(a, uint32(h7<<(uint(g)%32))+uint32(_consts[47])))
	qg = *(*int64)(unsafe.Add(a, uint32(h8<<(uint(g)%32))+uint32(_consts[51])))
	eI = eH ^ (p9 ^ (qa ^ (qb ^ (qc ^ (qd ^ (qe ^ (qf ^ qg)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = eI
	cR = cb + 8
	if cR != 16464 {
		cb = cR
		aD = eH
		aE = ex
		aF = ev
		aG = et
		aH = eF
		aI = eD
		aJ = eB
		aK = ez
		goto H
	}
	if cP != 0 {
		goto I
	}
	qh = *(*int64)(unsafe.Add(a, uint32(x)))
	qi = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qh ^ qi ^ eI
	qj = *(*int64)(unsafe.Add(a, uint32(x)+8))
	qk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qj ^ qk ^ ey
	ql = *(*int64)(unsafe.Add(a, uint32(x)+16))
	qm = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ql ^ qm ^ ew
	qn = *(*int64)(unsafe.Add(a, uint32(x)+24))
	qo = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qn ^ qo ^ eu
	qp = *(*int64)(unsafe.Add(a, uint32(x)+32))
	qq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qp ^ qq ^ eG
	qr = *(*int64)(unsafe.Add(a, uint32(x)+40))
	qs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = qr ^ qs ^ eE
	qt = *(*int64)(unsafe.Add(a, uint32(x)+48))
	qu = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = qt ^ qu ^ eC
	qv = *(*int64)(unsafe.Add(a, uint32(x)+56))
	qw = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = qv ^ qw ^ eA
J:
	cY = cQ - 1
	if cY != 0 {
		x = x - -64
		cQ = cY
		goto E
	}
	cp = 0
	goto f
F:
	dX = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	n3 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4 ^ n3
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5 ^ d3
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6 ^ d2
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7 ^ d1
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8 ^ d0
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d9 ^ dZ
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea ^ dY
	eb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ek = d4
	el = d5
	em = d6
	en = d7
	eo = d8
	ep = d9
	eq = ea
	er = eb
	es = eb ^ dX
	goto G
I:
	bj = -64
K:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	cS = l0 + bj
	cc = -64
	cT = cS - cc
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cU = x + bj
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU-cc))))
	cV = b + bj
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cV-cc))))
	i7 = i4 ^ (i5 ^ i6)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(i7)
	cd = 65
	cW = cS + cd
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(cU+cd))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cV+cd))))
	jb = i8 ^ (i9 ^ ja)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(jb)
	cX = bj + 2
	if cX != 0 {
		bj = cX
		goto K
	}
	goto J
q:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	ce = int32(int64(int32(uint32(jd)>>(uint(cK-br)%32))) | int64(bA))
	if I != 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(H+aB))) = uint8(ce)
M:
	cf = bi + 8
	if uint32(cf) < 512 {
		goto N
	}
	jg = m.G0
	c = jg + -64
	c0 = H & 7
	y = H
	c1 = 1
O:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if c0 != 0 {
		goto P
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l0)))
	qy = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eY ^ qy
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eZ ^ qz
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	qA = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e0 ^ qA
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	qB = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e1 ^ qB
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	qC = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e2 ^ qC
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	qD = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e3 ^ qD
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e4 ^ qE
	e5 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	qF = *(*int64)(unsafe.Add(a, uint32(y)+56))
	e6 = eY
	e7 = eZ
	e8 = e0
	e9 = e1
	fa = e2
	fb = e3
	fc = e4
	fd = e5
	fe = e5 ^ qF
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fe
	cg = 16384
	aL = e6
	aM = e7
	aN = e8
	aO = e9
	aP = fa
	aQ = fb
	aR = fc
	aS = fd
R:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	al = 29
	D = 2040
	p = 3
	qG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	am = 37
	qH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	an = 45
	qI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	ao = 53
	R = 56
	qJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	bB = base.I32_wrap_i64(aO)
	h = 6
	q = 16320
	qK = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(h)%32)&q)+uint32(_consts[47])))
	bC = base.I32_wrap_i64(aN)
	S = 2
	qL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(S)%32))&q)+uint32(_consts[48])))
	bD = base.I32_wrap_i64(aM)
	T = 10
	qM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(T)%32))&q)+uint32(_consts[49])))
	bE = base.I32_wrap_i64(aL)
	U = 18
	qN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(U)%32))&q)+uint32(_consts[50])))
	ff = qG ^ (qH ^ (qI ^ (qJ ^ (qK ^ (qL ^ (qM ^ qN))))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	qO = *(*int64)(unsafe.Add(a, uint32(kb<<(uint(h)%32))+uint32(_consts[44])))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	qP = *(*int64)(unsafe.Add(a, uint32(kc<<(uint(h)%32))+uint32(_consts[45])))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	qQ = *(*int64)(unsafe.Add(a, uint32(kd<<(uint(h)%32))+uint32(_consts[46])))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	qR = *(*int64)(unsafe.Add(a, uint32(ke<<(uint(h)%32))+uint32(_consts[51])))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	qS = *(*int64)(unsafe.Add(a, uint32(kf<<(uint(h)%32))+uint32(_consts[47])))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	qT = *(*int64)(unsafe.Add(a, uint32(kg<<(uint(h)%32))+uint32(_consts[48])))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	qU = *(*int64)(unsafe.Add(a, uint32(kh<<(uint(h)%32))+uint32(_consts[50])))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	qV = *(*int64)(unsafe.Add(a, uint32(ki<<(uint(h)%32))+uint32(_consts[49])))
	fg = ff ^ (qO ^ (qP ^ (qQ ^ (qR ^ (qS ^ (qT ^ (qU ^ qV)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fg
	bF = base.I32_wrap_i64(aS)
	qW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(U)%32))&q)+uint32(_consts[50])))
	qX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	qY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	qZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	q0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	q1 = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(h)%32)&q)+uint32(_consts[47])))
	q2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(S)%32))&q)+uint32(_consts[48])))
	q3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(T)%32))&q)+uint32(_consts[49])))
	fh = qW ^ (qX ^ (qY ^ (qZ ^ (q0 ^ (q1 ^ (q2 ^ q3))))))
	q4 = *(*int64)(unsafe.Add(a, uint32(j3<<(uint(h)%32))+uint32(_consts[50])))
	q5 = *(*int64)(unsafe.Add(a, uint32(j4<<(uint(h)%32))+uint32(_consts[44])))
	q6 = *(*int64)(unsafe.Add(a, uint32(j5<<(uint(h)%32))+uint32(_consts[45])))
	q7 = *(*int64)(unsafe.Add(a, uint32(j6<<(uint(h)%32))+uint32(_consts[46])))
	q8 = *(*int64)(unsafe.Add(a, uint32(j7<<(uint(h)%32))+uint32(_consts[51])))
	q9 = *(*int64)(unsafe.Add(a, uint32(j8<<(uint(h)%32))+uint32(_consts[47])))
	ra = *(*int64)(unsafe.Add(a, uint32(j9<<(uint(h)%32))+uint32(_consts[49])))
	rb = *(*int64)(unsafe.Add(a, uint32(ka<<(uint(h)%32))+uint32(_consts[48])))
	fi = fh ^ (q4 ^ (q5 ^ (q6 ^ (q7 ^ (q8 ^ (q9 ^ (ra ^ rb)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fi
	rc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(T)%32))&q)+uint32(_consts[49])))
	bG = base.I32_wrap_i64(aR)
	rd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(U)%32))&q)+uint32(_consts[50])))
	re = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	rf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	rg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	rh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	ri = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(h)%32)&q)+uint32(_consts[47])))
	rj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(S)%32))&q)+uint32(_consts[48])))
	fj = rc ^ (rd ^ (re ^ (rf ^ (rg ^ (rh ^ (ri ^ rj))))))
	rk = *(*int64)(unsafe.Add(a, uint32(jV<<(uint(h)%32))+uint32(_consts[49])))
	rl = *(*int64)(unsafe.Add(a, uint32(jW<<(uint(h)%32))+uint32(_consts[50])))
	rm = *(*int64)(unsafe.Add(a, uint32(jX<<(uint(h)%32))+uint32(_consts[44])))
	rn = *(*int64)(unsafe.Add(a, uint32(jY<<(uint(h)%32))+uint32(_consts[45])))
	ro = *(*int64)(unsafe.Add(a, uint32(jZ<<(uint(h)%32))+uint32(_consts[46])))
	rp = *(*int64)(unsafe.Add(a, uint32(j0<<(uint(h)%32))+uint32(_consts[51])))
	rq = *(*int64)(unsafe.Add(a, uint32(j1<<(uint(h)%32))+uint32(_consts[48])))
	rr = *(*int64)(unsafe.Add(a, uint32(j2<<(uint(h)%32))+uint32(_consts[47])))
	fk = fj ^ (rk ^ (rl ^ (rm ^ (rn ^ (ro ^ (rp ^ (rq ^ rr)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fk
	rs = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(h)%32)&q)+uint32(_consts[47])))
	rt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(S)%32))&q)+uint32(_consts[48])))
	bH = base.I32_wrap_i64(aQ)
	ru = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(T)%32))&q)+uint32(_consts[49])))
	bI = base.I32_wrap_i64(aP)
	rv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(U)%32))&q)+uint32(_consts[50])))
	rw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	rx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	ry = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	rz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	fl = rs ^ (rt ^ (ru ^ (rv ^ (rw ^ (rx ^ (ry ^ rz))))))
	rA = *(*int64)(unsafe.Add(a, uint32(jN<<(uint(h)%32))+uint32(_consts[47])))
	rB = *(*int64)(unsafe.Add(a, uint32(jO<<(uint(h)%32))+uint32(_consts[48])))
	rC = *(*int64)(unsafe.Add(a, uint32(jP<<(uint(h)%32))+uint32(_consts[49])))
	rD = *(*int64)(unsafe.Add(a, uint32(jQ<<(uint(h)%32))+uint32(_consts[50])))
	rE = *(*int64)(unsafe.Add(a, uint32(jR<<(uint(h)%32))+uint32(_consts[44])))
	rF = *(*int64)(unsafe.Add(a, uint32(jS<<(uint(h)%32))+uint32(_consts[45])))
	rG = *(*int64)(unsafe.Add(a, uint32(jT<<(uint(h)%32))+uint32(_consts[51])))
	rH = *(*int64)(unsafe.Add(a, uint32(jU<<(uint(h)%32))+uint32(_consts[46])))
	fm = fl ^ (rA ^ (rB ^ (rC ^ (rD ^ (rE ^ (rF ^ (rG ^ rH)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fm
	rI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	rJ = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(h)%32)&q)+uint32(_consts[47])))
	rK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(S)%32))&q)+uint32(_consts[48])))
	rL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(T)%32))&q)+uint32(_consts[49])))
	rM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(U)%32))&q)+uint32(_consts[50])))
	rN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	rO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	rP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	fn = rI ^ (rJ ^ (rK ^ (rL ^ (rM ^ (rN ^ (rO ^ rP))))))
	rQ = *(*int64)(unsafe.Add(a, uint32(jF<<(uint(h)%32))+uint32(_consts[51])))
	rR = *(*int64)(unsafe.Add(a, uint32(jG<<(uint(h)%32))+uint32(_consts[47])))
	rS = *(*int64)(unsafe.Add(a, uint32(jH<<(uint(h)%32))+uint32(_consts[48])))
	rT = *(*int64)(unsafe.Add(a, uint32(jI<<(uint(h)%32))+uint32(_consts[49])))
	rU = *(*int64)(unsafe.Add(a, uint32(jJ<<(uint(h)%32))+uint32(_consts[50])))
	rV = *(*int64)(unsafe.Add(a, uint32(jK<<(uint(h)%32))+uint32(_consts[44])))
	rW = *(*int64)(unsafe.Add(a, uint32(jL<<(uint(h)%32))+uint32(_consts[46])))
	rX = *(*int64)(unsafe.Add(a, uint32(jM<<(uint(h)%32))+uint32(_consts[45])))
	fo = fn ^ (rQ ^ (rR ^ (rS ^ (rT ^ (rU ^ (rV ^ (rW ^ rX)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fo
	rY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	rZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	r0 = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(h)%32)&q)+uint32(_consts[47])))
	r1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(S)%32))&q)+uint32(_consts[48])))
	r2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(T)%32))&q)+uint32(_consts[49])))
	r3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(U)%32))&q)+uint32(_consts[50])))
	r4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	r5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	fp = rY ^ (rZ ^ (r0 ^ (r1 ^ (r2 ^ (r3 ^ (r4 ^ r5))))))
	r6 = *(*int64)(unsafe.Add(a, uint32(jx<<(uint(h)%32))+uint32(_consts[46])))
	r7 = *(*int64)(unsafe.Add(a, uint32(jy<<(uint(h)%32))+uint32(_consts[51])))
	r8 = *(*int64)(unsafe.Add(a, uint32(jz<<(uint(h)%32))+uint32(_consts[47])))
	r9 = *(*int64)(unsafe.Add(a, uint32(jA<<(uint(h)%32))+uint32(_consts[48])))
	sa = *(*int64)(unsafe.Add(a, uint32(jB<<(uint(h)%32))+uint32(_consts[49])))
	sb = *(*int64)(unsafe.Add(a, uint32(jC<<(uint(h)%32))+uint32(_consts[50])))
	sc = *(*int64)(unsafe.Add(a, uint32(jD<<(uint(h)%32))+uint32(_consts[45])))
	sd = *(*int64)(unsafe.Add(a, uint32(jE<<(uint(h)%32))+uint32(_consts[44])))
	fq = fp ^ (r6 ^ (r7 ^ (r8 ^ (r9 ^ (sa ^ (sb ^ (sc ^ sd)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fq
	se = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	sf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	sg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	sh = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(h)%32)&q)+uint32(_consts[47])))
	si = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(S)%32))&q)+uint32(_consts[48])))
	sj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(T)%32))&q)+uint32(_consts[49])))
	sk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(U)%32))&q)+uint32(_consts[50])))
	sl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	fr = se ^ (sf ^ (sg ^ (sh ^ (si ^ (sj ^ (sk ^ sl))))))
	sm = *(*int64)(unsafe.Add(a, uint32(jp<<(uint(h)%32))+uint32(_consts[45])))
	sn = *(*int64)(unsafe.Add(a, uint32(jq<<(uint(h)%32))+uint32(_consts[46])))
	so = *(*int64)(unsafe.Add(a, uint32(jr<<(uint(h)%32))+uint32(_consts[51])))
	sp = *(*int64)(unsafe.Add(a, uint32(js<<(uint(h)%32))+uint32(_consts[47])))
	sq = *(*int64)(unsafe.Add(a, uint32(jt<<(uint(h)%32))+uint32(_consts[48])))
	sr = *(*int64)(unsafe.Add(a, uint32(ju<<(uint(h)%32))+uint32(_consts[49])))
	ss = *(*int64)(unsafe.Add(a, uint32(jv<<(uint(h)%32))+uint32(_consts[44])))
	st = *(*int64)(unsafe.Add(a, uint32(jw<<(uint(h)%32))+uint32(_consts[50])))
	fs = fr ^ (sm ^ (sn ^ (so ^ (sp ^ (sq ^ (sr ^ (ss ^ st)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fs
	su = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(S)%32))&q)+uint32(_consts[48])))
	sv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(T)%32))&q)+uint32(_consts[49])))
	sw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(U)%32))&q)+uint32(_consts[50])))
	sx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(al)%64)))&D<<(uint(p)%32))+uint32(_consts[44])))
	sy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(am)%64)))&D<<(uint(p)%32))+uint32(_consts[45])))
	sz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(an)%64)))&D<<(uint(p)%32))+uint32(_consts[46])))
	sA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(ao)%64)))<<(uint(p)%32)|R)+uint32(_consts[47])))
	sB = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[47])))
	sC = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(h)%32)&q)+uint32(_consts[47])))
	ft = su ^ (sv ^ (sw ^ (sx ^ (sy ^ (sz ^ (sA ^ (sB ^ sC)))))))
	sD = *(*int64)(unsafe.Add(a, uint32(jh<<(uint(h)%32))+uint32(_consts[48])))
	sE = *(*int64)(unsafe.Add(a, uint32(ji<<(uint(h)%32))+uint32(_consts[49])))
	sF = *(*int64)(unsafe.Add(a, uint32(jj<<(uint(h)%32))+uint32(_consts[50])))
	sG = *(*int64)(unsafe.Add(a, uint32(jk<<(uint(h)%32))+uint32(_consts[44])))
	sH = *(*int64)(unsafe.Add(a, uint32(jl<<(uint(h)%32))+uint32(_consts[45])))
	sI = *(*int64)(unsafe.Add(a, uint32(jm<<(uint(h)%32))+uint32(_consts[46])))
	sJ = *(*int64)(unsafe.Add(a, uint32(jn<<(uint(h)%32))+uint32(_consts[47])))
	sK = *(*int64)(unsafe.Add(a, uint32(jo<<(uint(h)%32))+uint32(_consts[51])))
	fu = ft ^ (sD ^ (sE ^ (sF ^ (sG ^ (sH ^ (sI ^ (sJ ^ sK)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = fu
	c2 = cg + 8
	if c2 != 16464 {
		cg = c2
		aL = ft
		aM = fj
		aN = fh
		aO = ff
		aP = fr
		aQ = fp
		aR = fn
		aS = fl
		goto R
	}
	if c0 != 0 {
		goto S
	}
	sL = *(*int64)(unsafe.Add(a, uint32(y)))
	sM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sL ^ sM ^ fu
	sN = *(*int64)(unsafe.Add(a, uint32(y)+8))
	sO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sN ^ sO ^ fk
	sP = *(*int64)(unsafe.Add(a, uint32(y)+16))
	sQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sP ^ sQ ^ fi
	sR = *(*int64)(unsafe.Add(a, uint32(y)+24))
	sS = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sR ^ sS ^ fg
	sT = *(*int64)(unsafe.Add(a, uint32(y)+32))
	sU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sT ^ sU ^ fs
	sV = *(*int64)(unsafe.Add(a, uint32(y)+40))
	sW = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = sV ^ sW ^ fq
	sX = *(*int64)(unsafe.Add(a, uint32(y)+48))
	sY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = sX ^ sY ^ fo
	sZ = *(*int64)(unsafe.Add(a, uint32(y)+56))
	s0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = sZ ^ s0 ^ fm
T:
	c9 = c1 - 1
	if c9 != 0 {
		y = y - -64
		c1 = c9
		goto O
	}
	cj = cf & 511
	da = 0
U:
	db = L + 1
	dc = bh - 8
	if I == 0 {
		co = db
		bR = dc
		bS = cj
		goto e
	}
	dr = db
	ds = dc
	dt = cj
	du = da
	dv = ce << (uint(cL) % 32)
	goto C
L:
	cZ = H + aB
	je = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	jf = je | int32(uint32(ce&255)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(jf)
	goto M
N:
	cj = cf
	da = aB + 1
	goto U
P:
	eJ = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	qx = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eQ ^ qx
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eR ^ eP
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eS ^ eO
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eT ^ eN
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eU ^ eM
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eV ^ eL
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eW ^ eK
	eX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e6 = eQ
	e7 = eR
	e8 = eS
	e9 = eT
	fa = eU
	fb = eV
	fc = eW
	fd = eX
	fe = eX ^ eJ
	goto Q
S:
	bk = -64
V:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	c3 = l0 + bk
	ch = -64
	c4 = c3 - ch
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	c5 = y + bk
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c5-ch))))
	c6 = c + bk
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(c6-ch))))
	km = kj ^ (kk ^ kl)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(km)
	ci = 65
	c7 = c3 + ci
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c5+ci))))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c6+ci))))
	kq = kn ^ (ko ^ kp)
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(kq)
	c8 = bk + 2
	if c8 != 0 {
		bk = c8
		goto V
	}
	goto T
r:
	dd = H + aB
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	ks = kr | int32(uint32(bA&255)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(ks)
	goto s
t:
	cn = de
	dq = aB + 1
	goto A
v:
	fv = *(*int64)(unsafe.Add(a, uint32(z)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)))
	s1 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fC ^ s1
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fD ^ fB
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fE ^ fA
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fF ^ fz
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fG ^ fy
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fH ^ fx
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fI ^ fw
	fJ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fS = fC
	fT = fD
	fU = fE
	fV = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fJ ^ fv
	goto w
y:
	bl = -64
W:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	di = l0 + bl
	cl = -64
	dj = di - cl
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	dk = z + bl
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(dk-cl))))
	dl = d + bl
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(dl-cl))))
	lz = lw ^ (lx ^ ly)
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(lz)
	cm = 65
	dm = di + cm
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(dk+cm))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(dl+cm))))
	lD = lA ^ (lB ^ lC)
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(lD)
	dn = bl + 2
	if dn != 0 {
		bl = dn
		goto W
	}
	goto z
B:
	co = L
	bR = 0
	bS = cn
	goto e
d:
	dK = int32(uint32(aC) >> 3)
	cu = 512 - aC
	if uint32(cu) <= uint32(K) {
		goto X
	}
	dV = int32(uint32(K) >> 3)
	if dV != 0 {
		goto Y
	}
Z:
	dW = J
	cz = K + aC
	cA = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cz
	if cA != 0 {
		bm = dW
		bn = cA
		bo = cz
		J = bm
		K = bn
		aC = bo
		goto c
	}
	goto b
j:
	gh = *(*int64)(unsafe.Add(a, uint32(A)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l0)))
	vv = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gp ^ vv
	gq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gq ^ gn
	gr = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gr ^ gm
	gs = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gs ^ gl
	gt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gt ^ gk
	gu = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gu ^ gj
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gv ^ gi
	gw = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	gF = gp
	gG = gq
	gH = gr
	gI = gs
	gJ = gt
	gK = gu
	gL = gv
	gM = gw
	gN = gw ^ gh
	goto k
m:
	bp = -64
ab:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	dC = l0 + bp
	cs = -64
	dD = dC - cs
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	dE = A + bp
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dE-cs))))
	dF = e + bp
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(dF-cs))))
	mN = mK ^ (mL ^ mM)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(mN)
	ct = 65
	dG = dC + ct
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(dE+ct))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(dF+ct))))
	mR = mO ^ (mP ^ mQ)
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(mR)
	dH = bp + 2
	if dH != 0 {
		bp = dH
		goto ab
	}
	goto n
X:
	cv = int32(uint32(cu) >> 3)
	if cv != 0 {
		goto ac
	}
ad:
	mS = m.G0
	f = mS + -64
	dL = bT & 7
	B = bT
	dM = 1
ae:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if dL != 0 {
		goto af
	}
	hj = *(*int64)(unsafe.Add(a, uint32(l0)))
	x0 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hj ^ x0
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	x1 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hk ^ x1
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x2 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hl ^ x2
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	x3 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hm ^ x3
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x4 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hn ^ x4
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	x5 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ho ^ x5
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	x6 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hp ^ x6
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	x7 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	hr = hj
	hs = hk
	ht = hl
	hu = hm
	hv = hn
	hw = ho
	hx = hp
	hy = hq
	hz = hq ^ x7
ag:
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hz
	cw = 16384
	a9 = hr
	ba = hs
	bb = ht
	bc = hu
	bd = hv
	be = hw
	bf = hx
	bg = hy
ah:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	ax = 29
	G = 2040
	v = 3
	x8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	ay = 37
	x9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	az = 45
	ya = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	aA = 53
	ad = 56
	yb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	b2 = base.I32_wrap_i64(bc)
	k = 6
	w = 16320
	yc = *(*int64)(unsafe.Add(a, uint32(b2<<(uint(k)%32)&w)+uint32(_consts[47])))
	b3 = base.I32_wrap_i64(bb)
	ae = 2
	yd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	b4 = base.I32_wrap_i64(ba)
	af = 10
	ye = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(af)%32))&w)+uint32(_consts[49])))
	b5 = base.I32_wrap_i64(a9)
	ag = 18
	yf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	hA = x8 ^ (x9 ^ (ya ^ (yb ^ (yc ^ (yd ^ (ye ^ yf))))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	yg = *(*int64)(unsafe.Add(a, uint32(nN<<(uint(k)%32))+uint32(_consts[44])))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	yh = *(*int64)(unsafe.Add(a, uint32(nO<<(uint(k)%32))+uint32(_consts[45])))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	yi = *(*int64)(unsafe.Add(a, uint32(nP<<(uint(k)%32))+uint32(_consts[46])))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	yj = *(*int64)(unsafe.Add(a, uint32(nQ<<(uint(k)%32))+uint32(_consts[51])))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	yk = *(*int64)(unsafe.Add(a, uint32(nR<<(uint(k)%32))+uint32(_consts[47])))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	yl = *(*int64)(unsafe.Add(a, uint32(nS<<(uint(k)%32))+uint32(_consts[48])))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ym = *(*int64)(unsafe.Add(a, uint32(nT<<(uint(k)%32))+uint32(_consts[50])))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	yn = *(*int64)(unsafe.Add(a, uint32(nU<<(uint(k)%32))+uint32(_consts[49])))
	hB = hA ^ (yg ^ (yh ^ (yi ^ (yj ^ (yk ^ (yl ^ (ym ^ yn)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hB
	b6 = base.I32_wrap_i64(bg)
	yo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	yp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	yq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	yr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	ys = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	yt = *(*int64)(unsafe.Add(a, uint32(b3<<(uint(k)%32)&w)+uint32(_consts[47])))
	yu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	yv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(af)%32))&w)+uint32(_consts[49])))
	hC = yo ^ (yp ^ (yq ^ (yr ^ (ys ^ (yt ^ (yu ^ yv))))))
	yw = *(*int64)(unsafe.Add(a, uint32(nF<<(uint(k)%32))+uint32(_consts[50])))
	yx = *(*int64)(unsafe.Add(a, uint32(nG<<(uint(k)%32))+uint32(_consts[44])))
	yy = *(*int64)(unsafe.Add(a, uint32(nH<<(uint(k)%32))+uint32(_consts[45])))
	yz = *(*int64)(unsafe.Add(a, uint32(nI<<(uint(k)%32))+uint32(_consts[46])))
	yA = *(*int64)(unsafe.Add(a, uint32(nJ<<(uint(k)%32))+uint32(_consts[51])))
	yB = *(*int64)(unsafe.Add(a, uint32(nK<<(uint(k)%32))+uint32(_consts[47])))
	yC = *(*int64)(unsafe.Add(a, uint32(nL<<(uint(k)%32))+uint32(_consts[49])))
	yD = *(*int64)(unsafe.Add(a, uint32(nM<<(uint(k)%32))+uint32(_consts[48])))
	hD = hC ^ (yw ^ (yx ^ (yy ^ (yz ^ (yA ^ (yB ^ (yC ^ yD)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hD
	yE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(af)%32))&w)+uint32(_consts[49])))
	b7 = base.I32_wrap_i64(bf)
	yF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	yG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	yH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	yI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	yJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	yK = *(*int64)(unsafe.Add(a, uint32(b4<<(uint(k)%32)&w)+uint32(_consts[47])))
	yL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	hE = yE ^ (yF ^ (yG ^ (yH ^ (yI ^ (yJ ^ (yK ^ yL))))))
	yM = *(*int64)(unsafe.Add(a, uint32(nx<<(uint(k)%32))+uint32(_consts[49])))
	yN = *(*int64)(unsafe.Add(a, uint32(ny<<(uint(k)%32))+uint32(_consts[50])))
	yO = *(*int64)(unsafe.Add(a, uint32(nz<<(uint(k)%32))+uint32(_consts[44])))
	yP = *(*int64)(unsafe.Add(a, uint32(nA<<(uint(k)%32))+uint32(_consts[45])))
	yQ = *(*int64)(unsafe.Add(a, uint32(nB<<(uint(k)%32))+uint32(_consts[46])))
	yR = *(*int64)(unsafe.Add(a, uint32(nC<<(uint(k)%32))+uint32(_consts[51])))
	yS = *(*int64)(unsafe.Add(a, uint32(nD<<(uint(k)%32))+uint32(_consts[48])))
	yT = *(*int64)(unsafe.Add(a, uint32(nE<<(uint(k)%32))+uint32(_consts[47])))
	hF = hE ^ (yM ^ (yN ^ (yO ^ (yP ^ (yQ ^ (yR ^ (yS ^ yT)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hF
	yU = *(*int64)(unsafe.Add(a, uint32(b6<<(uint(k)%32)&w)+uint32(_consts[47])))
	yV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	b8 = base.I32_wrap_i64(be)
	yW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(af)%32))&w)+uint32(_consts[49])))
	b9 = base.I32_wrap_i64(bd)
	yX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	yY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	yZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	y0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	y1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	hG = yU ^ (yV ^ (yW ^ (yX ^ (yY ^ (yZ ^ (y0 ^ y1))))))
	y2 = *(*int64)(unsafe.Add(a, uint32(np<<(uint(k)%32))+uint32(_consts[47])))
	y3 = *(*int64)(unsafe.Add(a, uint32(nq<<(uint(k)%32))+uint32(_consts[48])))
	y4 = *(*int64)(unsafe.Add(a, uint32(nr<<(uint(k)%32))+uint32(_consts[49])))
	y5 = *(*int64)(unsafe.Add(a, uint32(ns<<(uint(k)%32))+uint32(_consts[50])))
	y6 = *(*int64)(unsafe.Add(a, uint32(nt<<(uint(k)%32))+uint32(_consts[44])))
	y7 = *(*int64)(unsafe.Add(a, uint32(nu<<(uint(k)%32))+uint32(_consts[45])))
	y8 = *(*int64)(unsafe.Add(a, uint32(nv<<(uint(k)%32))+uint32(_consts[51])))
	y9 = *(*int64)(unsafe.Add(a, uint32(nw<<(uint(k)%32))+uint32(_consts[46])))
	hH = hG ^ (y2 ^ (y3 ^ (y4 ^ (y5 ^ (y6 ^ (y7 ^ (y8 ^ y9)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hH
	za = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	zb = *(*int64)(unsafe.Add(a, uint32(b7<<(uint(k)%32)&w)+uint32(_consts[47])))
	zc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	zd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(af)%32))&w)+uint32(_consts[49])))
	ze = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	zf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	zg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	zh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	hI = za ^ (zb ^ (zc ^ (zd ^ (ze ^ (zf ^ (zg ^ zh))))))
	zi = *(*int64)(unsafe.Add(a, uint32(nh<<(uint(k)%32))+uint32(_consts[51])))
	zj = *(*int64)(unsafe.Add(a, uint32(ni<<(uint(k)%32))+uint32(_consts[47])))
	zk = *(*int64)(unsafe.Add(a, uint32(nj<<(uint(k)%32))+uint32(_consts[48])))
	zl = *(*int64)(unsafe.Add(a, uint32(nk<<(uint(k)%32))+uint32(_consts[49])))
	zm = *(*int64)(unsafe.Add(a, uint32(nl<<(uint(k)%32))+uint32(_consts[50])))
	zn = *(*int64)(unsafe.Add(a, uint32(nm<<(uint(k)%32))+uint32(_consts[44])))
	zo = *(*int64)(unsafe.Add(a, uint32(nn<<(uint(k)%32))+uint32(_consts[46])))
	zp = *(*int64)(unsafe.Add(a, uint32(no<<(uint(k)%32))+uint32(_consts[45])))
	hJ = hI ^ (zi ^ (zj ^ (zk ^ (zl ^ (zm ^ (zn ^ (zo ^ zp)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hJ
	zq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	zr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	zs = *(*int64)(unsafe.Add(a, uint32(b8<<(uint(k)%32)&w)+uint32(_consts[47])))
	zt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	zu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(af)%32))&w)+uint32(_consts[49])))
	zv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	zw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	zx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	hK = zq ^ (zr ^ (zs ^ (zt ^ (zu ^ (zv ^ (zw ^ zx))))))
	zy = *(*int64)(unsafe.Add(a, uint32(m9<<(uint(k)%32))+uint32(_consts[46])))
	zz = *(*int64)(unsafe.Add(a, uint32(na<<(uint(k)%32))+uint32(_consts[51])))
	zA = *(*int64)(unsafe.Add(a, uint32(nb<<(uint(k)%32))+uint32(_consts[47])))
	zB = *(*int64)(unsafe.Add(a, uint32(nc<<(uint(k)%32))+uint32(_consts[48])))
	zC = *(*int64)(unsafe.Add(a, uint32(nd<<(uint(k)%32))+uint32(_consts[49])))
	zD = *(*int64)(unsafe.Add(a, uint32(ne<<(uint(k)%32))+uint32(_consts[50])))
	zE = *(*int64)(unsafe.Add(a, uint32(nf<<(uint(k)%32))+uint32(_consts[45])))
	zF = *(*int64)(unsafe.Add(a, uint32(ng<<(uint(k)%32))+uint32(_consts[44])))
	hL = hK ^ (zy ^ (zz ^ (zA ^ (zB ^ (zC ^ (zD ^ (zE ^ zF)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hL
	zG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bg)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	zH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	zI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	zJ = *(*int64)(unsafe.Add(a, uint32(b9<<(uint(k)%32)&w)+uint32(_consts[47])))
	zK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	zL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(af)%32))&w)+uint32(_consts[49])))
	zM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	zN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	hM = zG ^ (zH ^ (zI ^ (zJ ^ (zK ^ (zL ^ (zM ^ zN))))))
	zO = *(*int64)(unsafe.Add(a, uint32(m1<<(uint(k)%32))+uint32(_consts[45])))
	zP = *(*int64)(unsafe.Add(a, uint32(m2<<(uint(k)%32))+uint32(_consts[46])))
	zQ = *(*int64)(unsafe.Add(a, uint32(m3<<(uint(k)%32))+uint32(_consts[51])))
	zR = *(*int64)(unsafe.Add(a, uint32(m4<<(uint(k)%32))+uint32(_consts[47])))
	zS = *(*int64)(unsafe.Add(a, uint32(m5<<(uint(k)%32))+uint32(_consts[48])))
	zT = *(*int64)(unsafe.Add(a, uint32(m6<<(uint(k)%32))+uint32(_consts[49])))
	zU = *(*int64)(unsafe.Add(a, uint32(m7<<(uint(k)%32))+uint32(_consts[44])))
	zV = *(*int64)(unsafe.Add(a, uint32(m8<<(uint(k)%32))+uint32(_consts[50])))
	hN = hM ^ (zO ^ (zP ^ (zQ ^ (zR ^ (zS ^ (zT ^ (zU ^ zV)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hN
	zW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ae)%32))&w)+uint32(_consts[48])))
	zX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(af)%32))&w)+uint32(_consts[49])))
	zY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ag)%32))&w)+uint32(_consts[50])))
	zZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ax)%64)))&G<<(uint(v)%32))+uint32(_consts[44])))
	z0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ay)%64)))&G<<(uint(v)%32))+uint32(_consts[45])))
	z1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(az)%64)))&G<<(uint(v)%32))+uint32(_consts[46])))
	z2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(aA)%64)))<<(uint(v)%32)|ad)+uint32(_consts[47])))
	z3 = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[47])))
	z4 = *(*int64)(unsafe.Add(a, uint32(b5<<(uint(k)%32)&w)+uint32(_consts[47])))
	hO = zW ^ (zX ^ (zY ^ (zZ ^ (z0 ^ (z1 ^ (z2 ^ (z3 ^ z4)))))))
	z5 = *(*int64)(unsafe.Add(a, uint32(mT<<(uint(k)%32))+uint32(_consts[48])))
	z6 = *(*int64)(unsafe.Add(a, uint32(mU<<(uint(k)%32))+uint32(_consts[49])))
	z7 = *(*int64)(unsafe.Add(a, uint32(mV<<(uint(k)%32))+uint32(_consts[50])))
	z8 = *(*int64)(unsafe.Add(a, uint32(mW<<(uint(k)%32))+uint32(_consts[44])))
	z9 = *(*int64)(unsafe.Add(a, uint32(mX<<(uint(k)%32))+uint32(_consts[45])))
	Aa = *(*int64)(unsafe.Add(a, uint32(mY<<(uint(k)%32))+uint32(_consts[46])))
	Ab = *(*int64)(unsafe.Add(a, uint32(mZ<<(uint(k)%32))+uint32(_consts[47])))
	Ac = *(*int64)(unsafe.Add(a, uint32(m0<<(uint(k)%32))+uint32(_consts[51])))
	hP = hO ^ (z5 ^ (z6 ^ (z7 ^ (z8 ^ (z9 ^ (Aa ^ (Ab ^ Ac)))))))
	*(*int64)(unsafe.Add(a, uint32(f))) = hP
	dN = cw + 8
	if dN != 16464 {
		cw = dN
		a9 = hO
		ba = hE
		bb = hC
		bc = hA
		bd = hM
		be = hK
		bf = hI
		bg = hG
		goto ah
	}
	if dL != 0 {
		goto ai
	}
	Ad = *(*int64)(unsafe.Add(a, uint32(B)))
	Ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ad ^ Ae ^ hP
	Af = *(*int64)(unsafe.Add(a, uint32(B)+8))
	Ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Af ^ Ag ^ hF
	Ah = *(*int64)(unsafe.Add(a, uint32(B)+16))
	Ai = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ah ^ Ai ^ hD
	Aj = *(*int64)(unsafe.Add(a, uint32(B)+24))
	Ak = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Aj ^ Ak ^ hB
	Al = *(*int64)(unsafe.Add(a, uint32(B)+32))
	Am = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Al ^ Am ^ hN
	An = *(*int64)(unsafe.Add(a, uint32(B)+40))
	Ao = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = An ^ Ao ^ hL
	Ap = *(*int64)(unsafe.Add(a, uint32(B)+48))
	Aq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Ap ^ Aq ^ hJ
	Ar = *(*int64)(unsafe.Add(a, uint32(B)+56))
	As = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Ar ^ As ^ hH
aj:
	dU = dM - 1
	if dU != 0 {
		B = B - -64
		dM = dU
		goto ae
	}
	dW = J + cv
	cz = 0
	cA = K - cu
	goto aa
ac:
	base.MemoryCopy(m, dK+bT, J, cv)
	goto ad
af:
	g4 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l0)))
	xZ = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hb ^ xZ
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hc ^ ha
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hd ^ g9
	he = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = he ^ g8
	hf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hf ^ g7
	hg = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hg ^ g6
	hh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hh ^ g5
	hi = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	hr = hb
	hs = hc
	ht = hd
	hu = he
	hv = hf
	hw = hg
	hx = hh
	hy = hi
	hz = hi ^ g4
	goto ag
ai:
	bq = -64
ak:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	dO = l0 + bq
	cx = -64
	dP = dO - cx
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	dQ = B + bq
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-cx))))
	dR = f + bq
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(dR-cx))))
	nY = nV ^ (nW ^ nX)
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(nY)
	cy = 65
	dS = dO + cy
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+cy))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(dR+cy))))
	n2 = nZ ^ (n0 ^ n1)
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(n2)
	dT = bq + 2
	if dT != 0 {
		bq = dT
		goto ak
	}
	goto aj
Y:
	base.MemoryCopy(m, dK+bT, J, dV)
	goto Z
}
func Fn12097(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, c, v, k, U, o, V, W, w, x, X, p, y, l, Y int32
	var Z, z, aa, ab, ac, q, ad, ae, A, af, ag, r, ah, ai, B, aj int32
	var ak, C, D, s, t, u, E, F, G, H, al, I, e, am, an, J int32
	var ao, K, ap, aq, ar, as, at, n, au, av, L, aw, g, ax, h, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, N, O, aJ, aK, P, d int32
	var aL, Q, aM, aN, R, aO, i, aP, aQ, aR, f, aS, aT, S, aU, aV int32
	var aW int32
	j = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	v = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-7) <= 4294967291 {
		goto j
	}
	o = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto k
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn710(m, o, w)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x != 0 {
		p = x
		goto f
	}
	s = o
	t = w
	u = 4
g:
	E = u
	F = s
	G = 9
	H = t
l:
	m.StepsLeft = b - 1
	Fn693(m, G, H, 0, E, F)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	I = 0
	m.StepsLeft = b - 1
	e = Fn11840(m, l0+80, I, 9076941, I, 3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	as = Fn11992(m, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
o:
	if n != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn8248(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = b - 1
	Fn24281(m, L, 2, 8612870, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
j:
	m.StepsLeft = b - 1
	Fn692(m, 3, 6)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		E = 0
		F = j
		G = v
		H = j
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if k == 3 {
		goto c
	}
	l = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch Y - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	z = 4
	m.StepsLeft = b - 1
	aa = Fn724(m, l, c+28, c+24, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	s = l
	t = z
	u = 28
	goto g
k:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	p = W
	goto f
e:
	if uint32(k) < 5 {
		goto c
	}
	q = l0 + 112
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ad == 4 {
		goto r
	}
	A = 5
	m.StepsLeft = b - 1
	af = Fn717(m, q, c+20, A)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		C = q
		D = A
		goto s
	}
t:
	if k != 6 {
		goto c
	}
	r = l0 + 128
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ah == 4 {
		goto u
	}
	B = 6
	m.StepsLeft = b - 1
	aj = Fn717(m, r, c+16, B)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	C = r
	D = B
s:
	s = C
	t = D
	u = 0
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	goto e
r:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	goto c
m:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	if an == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
v:
	J = 0
	m.StepsLeft = b - 1
	Fn24281(m, J, 2, 8404826, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
h:
	m.StepsLeft = b - 1
	g = Fn8451(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	h = 0
	m.StepsLeft = b - 1
	ay = Fn7612(m, g, c+12, n, h, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		f = h
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	aC = Fn12098(m, aA, e, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		f = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aH = Fn12099(m, aE, e, aF, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		f = h
		goto b
	}
	N = c + 8
	O = p + 16
	m.StepsLeft = b - 1
	aJ = Fn7617(m, g, 0, N, O, y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		f = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn5034(m, P&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Q = d + 16
	m.StepsLeft = b - 1
	aM = Fn7617(m, g, Q, N, O, y)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(R+Q))) = uint8(aO)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aP != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4703(m, i+8)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
i:
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	m.StepsLeft = b - 1
	Fn8452(m, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11993(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8248(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	ap = Fn11991(m, K+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = ap
	goto o
b:
	m.StepsLeft = b - 1
	Fn12044(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = 2
	goto z
x:
	f = 0
	goto b
y:
	m.StepsLeft = b - 1
	Fn802(m, i, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn12270(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, g, h, d, o, p, k, F, G, i, H, I, j, J, f int32
	var K, L, N, O, P, q, Q, R, S, e, T, U, V, W, X, l int32
	var r, s, t, u, Y, Z, aa, v, ab, ac, w, ad, ae, x, af, ag int32
	var n, y, z, A, B, ah, ai, aj, C, ak, al, am, an, D, ao, ap int32
	E = m.G0
	c = E - 4368
	m.G0 = c
	g = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l1 + g
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	p = 0
	if base.B2i32(o == p)|base.B2i32(o == 47) == p {
		goto f
	}
	k = d + g
	if k <= g {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if F != 46 {
		goto g
	}
	if d == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 2 {
		f = i
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if H != 46 {
		f = i
		goto c
	}
	if i < 2 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = i - 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+I))))
	if J != 47 {
		j = j - 1
		goto h
	}
a:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k+l1))))
	if ap != 0 {
		g = k + 1
		goto d
	}
	m.G0 = c + 4368
	m.StepsLeft = b
	return
f:
	d = d + 1
	goto e
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K <= d+f+2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = 47
	*(*uint8)(unsafe.Add(a, uint32(L+f))) = uint8(N)
	if d != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + d
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R+q+d))) = uint8(S)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, c+4224)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if ac&61440 != 40960 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 1
	if 201 <= w {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	x = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, e, c+112, 4096)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if uint32(x-4096) <= 4294963200 {
		goto n
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(c+112+x))) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if am != 47 {
		goto o
	}
	D = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	m.StepsLeft = b - 1
	Fn12270(m, l0, c+112)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, O+P, h, d)
	goto k
b:
	m.StepsLeft = b
	return
l:
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if W == 44 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 48890
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8707848
	m.StepsLeft = b - 1
	Fn12226(m, 14, 8820247, c+96)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	if r == 0 {
		goto q
	}
	t = r
r:
	if uint32(l) <= 76 {
		goto s
	}
	u = 0
t:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[57]))))
	Z = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	aa = Fn24444(m, Y+56375288, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aa
	if e != 0 {
		goto u
	}
	v = 9076941
v:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8464461
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48890
	m.StepsLeft = b - 1
	Fn12226(m, 14, 8526694, c - -64)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
q:
	s = 74433188
	*(*int32)(unsafe.Add(a, _consts[56])) = s
	t = s
	goto r
s:
	u = l
	goto t
u:
	v = e
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 48896
	*(*int32)(unsafe.Add(a, uint32(c))) = 8707848
	m.StepsLeft = b - 1
	Fn12226(m, 14, 8820247, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 48901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8707848
	m.StepsLeft = b - 1
	Fn12226(m, 14, 8820247, c+48)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	y = *(*int32)(unsafe.Add(a, _consts[56]))
	if y == 0 {
		goto w
	}
	A = y
x:
	if uint32(n) <= 76 {
		goto y
	}
	B = 0
z:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[57]))))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.StepsLeft = b - 1
	aj = Fn24444(m, ah+56375288, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aj
	if e != 0 {
		goto A
	}
	C = 9076941
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8629056
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48901
	m.StepsLeft = b - 1
	Fn12226(m, 14, 8526694, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
w:
	z = 74433188
	*(*int32)(unsafe.Add(a, _consts[56])) = z
	A = z
	goto x
y:
	B = n
	goto z
A:
	C = e
	goto B
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = an + (d ^ -1)
	goto p
}
func Fn12338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, q, r, U, V, s, W, t, X, Y, Z, u, v, aa, ab int32
	var ac, ad, i, ae, af, ag, ah, w, ai, x, y, aj, z, ak, al, am int32
	var A, an, B, C, ao, j, ap, D, f, aq, k, ar, as, at, E, g int32
	var au, l, av, aw, ax, p, F, h, ay, n, az, aA, aB, G, aC, H int32
	var I, aD, J, aE, aF, aG, aH, K, e, o, L, N, aI, aJ, O, aK int32
	var P, Q, R, S, d int32
	T = m.G0
	c = T - 48
	m.G0 = c
	if 2 <= uint32(l2) {
		goto h
	}
	v = 0
i:
	if v == l2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[58]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = base.I32_div_u_s(aa, ab)
	if l2 == ac+1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+37)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+38)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+39)))
	if ae|af|ag|ah == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	w = Fn12557(m, l0, l2, c+47, c+40)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	switch x - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	m.StepsLeft = b - 1
	A = Fn12536(m, l0, l2, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto b
	}
	if l3 != 0 {
		goto m
	}
	B = l1
n:
	if l3 != 0 {
		goto o
	}
	C = 2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	j = Fn12558(m, l0, c+28, c+36, B, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if E == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+72))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if au&32 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn12283(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(ao) < uint32(p) {
		goto r
	}
	if uint32(l1) < uint32(p) {
		goto s
	}
	H = 0
t:
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	J = Fn12560(m, l0, I, x, aD, p, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12559(m, I)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if J != 0 {
		d = J
		goto b
	}
c:
	if l3 != 0 {
		d = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[58]))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = base.I32_div_u_s(aG, aH)
	e = l2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = e - 1
	if e == K+2 {
		e = o
		goto f
	}
	if 2 <= uint32(o) {
		goto u
	}
	R = 0
v:
	if R == o {
		e = o
		goto f
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e - S
	d = 0
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
h:
	q = 2
	r = l2 - q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = base.I32_div_u_s(U, int32(5))
	s = 1
	W = base.I32_rem_u_s(r, V+s)
	t = r - W
	X = *(*int32)(unsafe.Add(a, _consts[58]))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = base.I32_div_u_s(X, Y)
	if t+s == Z {
		goto w
	}
	u = q
x:
	v = u + t
	goto i
w:
	u = 3
	goto x
j:
	d = 101
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	if l3 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn12558(m, l0, c+32, c+36, l2, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if z != 0 {
		d = z
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn12559(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 78222
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8575412
	y = 11
	m.StepsLeft = b - 1
	Fn12226(m, y, 8820247, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = y
	goto b
m:
	B = 0
	goto n
o:
	C = 0
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D == 0 {
		d = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(D)+72))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if aq&32 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn12283(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = j
	goto b
y:
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+128))
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = as - 1
	d = j
	goto b
q:
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = aw - 1
	goto e
r:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(F)+72))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if ay&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn12283(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 78274
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575412
	G = 11
	m.StepsLeft = b - 1
	Fn12226(m, G, 8820247, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = G
	goto b
z:
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	az = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = aA - 1
	goto g
s:
	H = l3
	goto t
u:
	L = 3
	N = e - L
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = base.I32_div_u_s(aI, int32(5))
	O = 1
	aK = base.I32_rem_u_s(N, aJ+O)
	P = N - aK
	if P+O == K {
		goto A
	}
	Q = 2
B:
	R = Q + P
	goto v
A:
	Q = L
	goto B
}
func Fn12504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, G, H, I, J, K, L, N, p, O, P, Q, R, q int32
	var S, g, T, U, r, V, s, t, W, u, X, Y, v, Z, w, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, aj, h, ak, al, am, an, ao int32
	var i, ap, aq, ar, as, at, au, j, x, c int32
	var av, y, z, aw, A, k, f, ax, B, l, C, n, o, ay, D, az int64
	var aA, aB int64
	_, _ = H, an
	E = m.G0
	d = E - 160
	m.G0 = d
	switch l1 - 1 {
	case 0:
		goto g
	default:
		c = 12
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 9:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 15:
		goto n
	case 19:
		goto o
	case 39:
		goto p
	case 42:
		goto q
	}
a:
	m.G0 = d + 160
	m.StepsLeft = b
	return c
p:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	c = x
	goto a
o:
	i = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == i {
		j = i
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, aq, d+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		j = 1
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(au)+8))
	j = base.B2i32(aA != aB)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	c = i
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = int64(*(*int32)(unsafe.Add(a, uint32(ag)+8)))
	e = 0
	ah = *(*int32)(unsafe.Add(a, _consts[60]))
	if ah == e {
		goto r
	}
d:
	m.StepsLeft = b - 1
	h = Fn12237(m, az)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if h == 0 {
		c = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	an = Fn12262(m, am, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	c = e
	goto a
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	m.StepsLeft = b - 1
	ae = Fn12256(m, 8527715, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	c = 0
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < 0 {
		goto s
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if v == 0 {
		goto t
	}
	ab = w | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(ab)
	c = 0
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < 0 {
		goto u
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if t == 0 {
		goto v
	}
	Y = u | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(Y)
	c = 0
	goto a
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N <= 0 {
		goto w
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, O, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto x
	}
	y = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	z = av + y - 1
	aw = base.I64_rem_s(z, y)
	A = z - aw
	k = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if A <= k {
		c = p
		goto a
	}
	f = int64(*(*int32)(unsafe.Add(a, uint32(d)+72)))
	ax = base.I64_rem_s(k, f)
	B = k + (ax ^ -1) + f
	l = A - 1
	C = l + f
	if C <= B {
		c = p
		goto a
	}
	n = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n < l {
		goto z
	}
	o = l
A:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn24360(m, q, o, 0)
	a = m.M
	b = m.StepsLeft
	if ay < 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	g = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, q, 9076941, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = base.B2i32(g < 0)
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if U&base.B2i32(r == 27) != 0 {
		goto B
	}
	if g < 0 {
		s = r
		goto e
	}
	if g != 1 {
		goto f
	}
	D = o + f
	if C <= D {
		c = 0
		goto a
	}
	n = D
	goto y
j:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	c = 0
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	c = 0
	goto a
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	c = 0
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
		c = 0
		goto a
	}
b:
	m.StepsLeft = b
	return 0
w:
	c = 0
	goto a
x:
	c = 1802
	goto a
f:
	c = 778
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	goto f
C:
	V = *(*int32)(unsafe.Add(a, _consts[55]))
	s = V
	goto e
z:
	o = n
	goto A
u:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(W)>>2) & 1
	c = 0
	goto a
v:
	X = u & 65531
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(X)
	c = 0
	goto a
s:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(Z)>>4) & 1
	c = 0
	goto a
t:
	aa = w & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aa)
	c = 0
	goto a
r:
	m.StepsLeft = b - 1
	ai = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		c = e
		goto a
	}
	goto d
	goto d
}
func Fn12755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, z, j, A, k, p, l, q, d, r int64
	var e, B, C, D, s, E, F, G, H, I, f, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, n, ac, ad int32
	var ae, t, af, ag, ah, g, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, u, v, at, au, av, o, aw, ax, ay, w, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, x, aK, aL, y int32
	_, _, _, _, _, _, _ = F, O, Q, am, ao, aE, aG
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = base.I64_extend_i32_u(l1)
	if uint64(i) < uint64(h) {
		goto g
	}
	c = i + h + 10
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		d = c
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if B != 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if D&16 != 0 {
		d = c
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	j = z + i
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	A = int64(*(*int32)(unsafe.Add(a, uint32(E)+128)))
	k = A + 1
	if uint64(k) < uint64(j) {
		goto i
	}
	if uint64(c) < uint64(k) {
		goto j
	}
	l = k
k:
	if uint64(j) < uint64(l) {
		goto l
	}
	q = j + 1
m:
	d = q
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X != 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = av - 8
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	if aw == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	w = Fn12239(m, o, d+9)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if w != 0 {
		goto q
	}
r:
	aA = *(*int32)(unsafe.Add(a, _consts[64]))
	if aA != 0 {
		goto s
	}
t:
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	aL = aK | x
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aL)
	m.StepsLeft = b
	return 7
g:
	c = h << 1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	m.StepsLeft = b - 1
	F = Fn12294(m, s, 8657761, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = I - 8
	p = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2 <= uint64(p) {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, _consts[64]))
	if J != 0 {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	W = V | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(W)
	m.StepsLeft = b
	return 18
a:
	m.StepsLeft = b
	return 0
u:
	*(*int64)(unsafe.Add(a, uint32(f))) = p - 1
	goto c
v:
	K = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 57636660
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = P - L
	Q = 57636696
	R = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = R - 1
	goto w
j:
	l = c
	goto k
l:
	q = l
	goto m
d:
	m.StepsLeft = b
	return y
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	y = 0
	goto d
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if Y != 0 {
		y = 1
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[60]))
	if Z == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	n = Fn12237(m, d+9)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
A:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	ae = ad | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ae)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto B
	}
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ag != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = ah - 8
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(r) {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	if ai != 0 {
		goto E
	}
F:
	aq = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	m.StepsLeft = b
	return 7
z:
	*(*int64)(unsafe.Add(a, uint32(n))) = 1
	u = n + 8
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v != 0 {
		goto G
	}
H:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto e
x:
	m.StepsLeft = b - 1
	aa = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto A
	}
	goto y
B:
	m.StepsLeft = b - 1
	Fn12366(m, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = r - 1
	goto f
E:
	aj = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 57636660
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = an - ak
	ao = 57636696
	ap = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ap - 1
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u, at, v)
	goto H
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 8
	goto e
o:
	m.StepsLeft = b - 1
	ax = Fn12236(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto r
	}
	goto p
s:
	aB = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 57636660
	aF = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = aF - aC
	aG = 57636696
	aH = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = aH - 1
	goto t
}
func Fn12955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aS, f, aT, aU, aV, H, g, j, k, I, J, d, K, L, N int32
	var O, P, Q, R, S, T, U, r, s, V, W, t, X, Y, Z, aa int32
	var ab, ac, l, ad, u, n, v, ae, af, w, ag, ah, ai, x, aj, aW int32
	var aX, ak, al, am, an, ao, ap, aq, o, aY, aZ, y, z, A, ar, a0 int32
	var a1, as, at, B, au, C, h, av, a2, a3, D, p, aw, ax, ay, e int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, E, F, aJ, aK, G, aL int32
	var aM, aN, aO, aP, aQ, i, aR, q int32
	_ = a2
	c = 0
	aS = m.G0
	f = aS - 16
	m.G0 = f
	aT = *(*int32)(unsafe.Add(b, uint32(l0)))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(aT)+33)))
	if aU&64 == c {
		q = c
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+43)))
	if aV != 0 {
		q = c
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if H != 0 {
		goto f
	}
	u = c
g:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ae != 0 {
		goto h
	}
	x = c
i:
	aj = *(*int32)(unsafe.Add(b, uint32(n)+68))
	if aj != 0 {
		goto j
	}
	al = n + 60
	am = n - -64
k:
	an = 57637052
	ao = *(*int32)(unsafe.Add(b, uint32(al)))
	if ao == 0 {
		B = an
		goto b
	}
	ap = ao
	aq = am
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(aq)))
	aY = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if x != aY {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(o)+12))
	y = aZ
	z = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if A == ar {
		goto n
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[69]))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ar)+uint32(_consts[69]))))
	if a0 != a1 {
		goto d
	}
o:
	as = 1
	y = y + as
	z = z + as
	goto m
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return q
f:
	g = H
	j = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if k <= 0 {
		l = j
		goto e
	}
	I = k & 3
	J = 0
	if 4 <= uint32(k) {
		goto q
	}
	V = J
	W = j
r:
	t = g + V<<3 + 36
	X = I
	Y = W
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(t)))
	if 31 < Z {
		goto t
	}
	aa = int32(1) << (uint(Z) % 32)
u:
	ab = aa | Y
	ac = X - 1
	if ac != 0 {
		t = t + 8
		X = ac
		Y = ab
		goto s
	}
	l = ab
e:
	ad = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if ad != 0 {
		g = ad
		j = l
		goto p
	}
	u = l
	goto g
q:
	d = g + 60
	K = J
	L = j
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(d-24)))
	if 31 < N {
		goto w
	}
	O = int32(1) << (uint(N) % 32)
x:
	P = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if 31 < P {
		goto y
	}
	Q = int32(1) << (uint(P) % 32)
z:
	R = *(*int32)(unsafe.Add(b, uint32(d-8)))
	if 31 < R {
		goto A
	}
	S = int32(1) << (uint(R) % 32)
B:
	T = *(*int32)(unsafe.Add(b, uint32(d)))
	if 31 < T {
		goto C
	}
	U = int32(1) << (uint(T) % 32)
D:
	r = O | L | Q | S | U
	s = K + 4
	if k&2147483644 != s {
		d = d + 32
		K = s
		L = r
		goto v
	}
	if I == 0 {
		l = r
		goto e
	}
	V = s
	W = r
	goto r
w:
	O = -1
	goto x
y:
	Q = -1
	goto z
A:
	S = -1
	goto B
C:
	U = -1
	goto D
t:
	aa = -1
	goto u
h:
	af = ae
	w = v + 1
	ag = c
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = (ag + af&223) * -1640531535
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ai != 0 {
		af = ai
		w = w + 1
		ag = ah
		goto E
	}
	x = ah
	goto i
j:
	aW = *(*int32)(unsafe.Add(b, uint32(n)+56))
	aX = base.I32_rem_u_s(x, aW)
	ak = aj + aX<<3
	al = ak
	am = ak + 4
	goto k
b:
	au = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if au == 0 {
		q = u
		goto a
	}
	C = au
	h = u
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = av
	m.StepsLeft = a - 1
	a2 = Fn12985(m, l0, l1, C, f+12, av)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto G
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if D == 0 {
		i = h
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(D)+50)))
	if p == 0 {
		i = h
		goto c
	}
	aw = p & 3
	ax = *(*int32)(unsafe.Add(b, uint32(D)+4))
	ay = 0
	if 4 <= uint32(p) {
		goto H
	}
	aJ = ay
	aK = h
I:
	G = ax + aJ<<1
	aL = aw
	aM = aK
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*int16)(unsafe.Add(b, uint32(G))))
	if 31 < aN {
		goto K
	}
	aO = int32(1) << (uint(aN) % 32)
L:
	aP = aO | aM
	aQ = aL - 1
	if aQ != 0 {
		G = G + 2
		aL = aQ
		aM = aP
		goto J
	}
	i = aP
c:
	aR = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if aR != 0 {
		C = aR
		h = i
		goto F
	}
	q = i
	goto a
M:
	B = an
	goto b
d:
	at = ap - 1
	if at != 0 {
		ap = at
		aq = o
		goto l
	}
	goto M
n:
	if A != 0 {
		goto o
	}
	B = o
	goto b
G:
	m.StepsLeft = a
	return 0
H:
	e = ax
	az = ay
	aA = h
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*int16)(unsafe.Add(b, uint32(e))))
	if 31 < aB {
		goto O
	}
	aC = int32(1) << (uint(aB) % 32)
P:
	aD = int32(*(*int16)(unsafe.Add(b, uint32(e+2))))
	if 31 < aD {
		goto Q
	}
	aE = int32(1) << (uint(aD) % 32)
R:
	aF = int32(*(*int16)(unsafe.Add(b, uint32(e+4))))
	if 31 < aF {
		goto S
	}
	aG = int32(1) << (uint(aF) % 32)
T:
	aH = int32(*(*int16)(unsafe.Add(b, uint32(e+6))))
	if 31 < aH {
		goto U
	}
	aI = int32(1) << (uint(aH) % 32)
V:
	E = aC | aA | aE | aG | aI
	F = az + 4
	if p&65532 != F {
		e = e + 8
		az = F
		aA = E
		goto N
	}
	if aw == 0 {
		i = E
		goto c
	}
	aJ = F
	aK = E
	goto I
O:
	aC = -1
	goto P
Q:
	aE = -1
	goto R
S:
	aG = -1
	goto T
U:
	aI = -1
	goto V
K:
	aO = -1
	goto L
}
func Fn13084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, F, G, H, I, J, c, K, f, d, L, n, k, o, p int32
	var N, w, O, P, Q, x, R, S, y, q, T, U, V, W, g, z int32
	var X, Y, Z, A, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, B, at, r, h, au, av, aw, ax int32
	var i, C, s, ay, az, aA, aB, j, t, aC, D, aD, aE, aF, l, E int32
	_, _, _, _, _, _ = U, al, an, av, az, aD
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == u {
		goto c
	}
	c = v
d:
	if l1 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aC <= t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	l = aF + t*20
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(l))) = 9
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	I = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto d
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	H = G | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(H)
	goto h
a:
	m.StepsLeft = b
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn12933(m, K, f, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	if base.B2i32(d == n)|base.B2i32(f <= n) == n {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if T <= q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = q + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = W + q*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = 91
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+83)))
	if X != 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+104))
	as = *(*int32)(unsafe.Add(a, uint32(c)+108))
	B = ar + as*20
	*(*int32)(unsafe.Add(a, uint32(B-4))) = d
	at = 247
	*(*uint8)(unsafe.Add(a, uint32(B-19))) = uint8(at)
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = r + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if au <= r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = ax + r*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = 14
o:
	C = f - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ay <= s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = aB + s*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = 81
	m.StepsLeft = b
	return
i:
	k = l1 + 8
	o = d + 20
	p = u
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	w = Fn12454(m, l0, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w != 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	x = Q
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	*(*uint8)(unsafe.Add(a, uint32(R+p))) = uint8(S)
	y = p + 1
	if f != y {
		k = k + 16
		o = o + 4
		p = y
		goto q
	}
	goto j
r:
	x = w
	goto s
k:
	m.StepsLeft = b - 1
	U = Fn12430(m, c, 91, l3, l2, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
m:
	if d == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)+536))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(aa) <= uint32(d) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(ab) <= uint32(d) {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if !(uint32(d) < uint32(ad)) {
		ae = *(*int32)(unsafe.Add(a, uint32(e)+344))
		*(*int32)(unsafe.Add(a, uint32(d))) = ae
		*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
		goto b
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if af != 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, _consts[64]))
	if ah != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = d
	goto b
v:
	m.StepsLeft = b - 1
	Fn12231(m, e, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 57636660
	am = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = am - aj
	an = 57636696
	ao = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ao - 1
	goto x
n:
	m.StepsLeft = b - 1
	av = Fn12430(m, c, 14, h, l4, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	az = Fn12430(m, c, 81, l2, l3, C)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	D = 0
	m.StepsLeft = b - 1
	aD = Fn12430(m, c, 9, D, l4, D)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn13150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, e, ad, f, ae, af, g, o, ag, ah, C, ai, aj, ak, h, al int32
	var D, am, an, ao, i, E, F, ap, aq, ar, as, d, j, t, G, u int32
	var H, at, I, v, J, w, x, K, au, av, aw, L, N, O, y, P int32
	var Q, R, p, S, T, U, c, ax, ay, z, az, V, aA, aB, q, r int32
	var A, k, W, X, aC, aD, aE, aF, l, n, Y, Z, aG, aH, aI, aJ int32
	var B, aa, aK, s, aL, aM, aN int32
	var ab int64
	_, _ = an, av
	ac = m.G0
	e = ac - 16
	m.G0 = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if o&2 == 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if ag != 1 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ah
c:
	al = *(*int32)(unsafe.Add(a, uint32(af)+160))
	if al < h {
		goto k
	}
	if l1 == 3 {
		goto l
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	q = aB
	r = f
d:
	A = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == A {
		l = A
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	X = 514
	if W&X != X {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aC != 1 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = aD
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if n == 0 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	Z = 514
	if Y&Z != Z {
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aG != 1 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = aH
m:
	aa = 0
	if base.B2i32(B == aa)|base.B2i32(l == aa) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn12445(m, l, B, r, q)
	a = m.M
	b = m.StepsLeft
	ab = base.I64_extend_i32_u(base.B2i32(aK == 0))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aL&144 != 0 {
		goto n
	}
	aN = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(s))) = ab
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	if o&16 != 0 {
		goto o
	}
	if o&1 != 0 {
		h = 0
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn12356(m, g, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	h = aj
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o&1024 == 0 {
		h = C
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ai + C
	goto c
b:
	m.StepsLeft = b
	return
k:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn12294(m, am, 8411418, -1, D, -1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	F = 514
	if E&F != F {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if ap != 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aq
p:
	if d == 0 {
		goto a
	}
	if d == -1 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		goto j
	}
	t = d
	G = j
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G&255) < 192 {
		goto r
	}
	I = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = I + 1
	J = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if J < -64 {
		I = v
		goto s
	}
	w = v
	x = J
t:
	if x&255 != 0 {
		goto u
	}
v:
	if u == 0 {
		goto w
	}
j:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	av = Fn12294(m, au, 8545468, -1, K, -1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
i:
	if E&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn12244(m, i, 1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	d = ar
	goto p
w:
	if 192 <= uint32(j) {
		goto x
	}
	c = j
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ax != c {
		goto z
	}
A:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	if z&255 == c {
		goto B
	}
C:
	V = e + 12
	if c != int32(uint32(z)>>8)&255 {
		q = c
		r = V
		goto d
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aA)
	q = c
	r = V
	goto d
r:
	H = t + 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	w = H
	x = at
	goto t
u:
	if w != -1 {
		t = w
		G = x
		u = u + 1
		goto q
	}
	goto v
x:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if N <= -65 {
		goto D
	}
	p = L
E:
	S = 65533
	if p&-2048 == 55296 {
		goto F
	}
	T = p
G:
	if uint32(p) < 128 {
		goto H
	}
	U = T
I:
	c = U
	goto y
D:
	O = N
	y = d + 2
	P = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = O&63 | P<<6
	R = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if R < -64 {
		O = R
		y = y + 1
		P = Q
		goto J
	}
	p = Q
	goto E
F:
	T = S
	goto G
H:
	U = S
	goto I
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if c != ay {
		q = c
		r = f
		goto d
	}
	goto A
B:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(az)
	goto C
g:
	if W&1 != 0 {
		l = A
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn12244(m, k, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	l = aE
	goto e
h:
	if Y&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn12244(m, n, 1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	B = aI
	goto m
n:
	m.StepsLeft = b - 1
	Fn12293(m, s, ab)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13408(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, l, O, h, P, n, o, p, w, Q, R, S, T, x, U int32
	var V, W, q, d, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, y, ak, z, al, A, f, am, g, an, r, ao, B, ap, s int32
	var aq, C, D, E, ar, c, t, F, as, i, at, u, v, au, G, H int32
	var I, J, av, aw, ax, ay, az, aA, aB, aC, aD, aE, j, aF, aG, aH int32
	var k int32
	var K int64
	_, _ = ac, ai
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch L + 5 {
	case 0, 5:
		goto k
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if N == 0 {
		m.StepsLeft = b
		return -1
	}
k:
	l = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	switch O {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	m.StepsLeft = b - 1
	Fn13403(m, l0, -2, 8435139)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
o:
	m.StepsLeft = b
	return k
d:
	goto o
h:
	j = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 0 {
		k = j
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aG == 0 {
		l = j
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aH != 0 {
		l = j
		goto g
	}
	k = j
	goto d
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aC << 1
	m.StepsLeft = b - 1
	aD = Fn13409(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		k = -1
		goto d
	}
	goto h
m:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = ao << 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = 1073741824
	D = B - s
	if uint32(C) <= uint32(D) {
		goto q
	}
	E = D
r:
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + ap
	m.StepsLeft = b - 1
	t = Fn24366(m, aq, c+8, 1, c+4)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = as
t:
	m.G0 = c + 16
	if 0 < i {
		goto u
	}
	if i < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
i:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	m.StepsLeft = b
	return 0
l:
	h = l0 + 112
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	o = Fn24568(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	m.StepsLeft = b - 1
	p = Fn24568(m, n<<1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	if p != 0 {
		goto w
	}
	w = 0
x:
	if w == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = K
	m.StepsLeft = b - 1
	Q = Fn2146(m, h, 31)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn24569(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn24569(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
z:
	m.StepsLeft = b - 1
	Fn13403(m, l0, -4, 8395762)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = -1
e:
	if g == -1 {
		k = -1
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if an != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if U != -1 {
		goto A
	}
	if x != 0 {
		goto f
	}
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ae != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn13410(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		f = -1
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ah != 0 {
		goto f
	}
	g = 0
	goto e
w:
	w = o
	goto x
y:
	m.StepsLeft = b - 1
	Fn24569(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24569(m, o)
	a = m.M
	b = m.StepsLeft
	goto z
a:
	m.StepsLeft = b
	return 0
b:
	g = f
	goto e
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	f = A
	goto b
f:
	m.StepsLeft = b - 1
	ai = Fn2145(m, h)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = base.B2i32(ak != -1)
	g = y
	goto e
A:
	if x == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	V = Fn13410(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		f = -1
		goto b
	}
	q = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d == q {
		f = q
		goto b
	}
	if uint32(d) <= 3 {
		goto E
	}
F:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(d) < 4 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Y != 31 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Z != 139 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aa != 8 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 31 < uint32(ab) {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn2145(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	g = 0
	goto e
E:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if X != 0 {
		f = q
		goto b
	}
	goto F
C:
	base.MemoryCopy(m, z, e, d)
	goto D
q:
	E = C
	goto r
s:
	if t == 76 {
		goto G
	}
	F = t
H:
	*(*int32)(unsafe.Add(a, _consts[55])) = F
	i = -1
	goto t
G:
	F = 8
	goto H
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = at + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if uint32(u) < uint32(B) {
		s = u
		goto p
	}
	goto i
v:
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	if v == 6 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	if G == 0 {
		goto K
	}
	I = G
L:
	if uint32(v) <= 76 {
		goto M
	}
	J = 0
N:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[57]))))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	ax = Fn24444(m, av+56375288, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13403(m, l0, -1, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto i
	}
	goto J
K:
	H = 74433188
	*(*int32)(unsafe.Add(a, _consts[56])) = H
	I = H
	goto L
M:
	J = v
	goto N
}
func Fn14316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, D, c, E, F, u, G, p, v, H, I, J, q, o, w int32
	var K, L, x, y, r, N, O, P, s, i, j, Q, z, R, f, S int32
	var T, k, U, V, g, W, X, Y, d, Z, aa, ab, h, ac, ad, ae int32
	var af, ag, A, B, l, n, ah, C, ai int32
	var aj, ak, al, am, an int64
	e = 0
	if l0 == e {
		c = e
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		c = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	c = D
d:
	if c == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch F - 2 {
	case 0:
		o = e
		goto c
	case 1:
		goto j
	case 2:
		goto k
	case 3, 5, 10, 15:
		goto e
	case 4, 13, 14:
		goto l
	case 6:
		goto m
	case 7, 11:
		goto n
	case 8, 12:
		goto o
	case 9:
		goto p
	case 16:
		goto q
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		o = e
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if G != 2 {
		o = e
		goto c
	}
	p = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v == p {
		q = p
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if H != 13 {
		q = p
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	J = Fn13603(m, c, I)
	a = m.M
	b = m.StepsLeft
	q = J
f:
	o = q
c:
	m.StepsLeft = b - 1
	w = Fn14314(m, c, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto r
	}
	x = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn13624(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	l = Fn24556(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn5034(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	C = n + 16
	if l != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l+C))) = uint8(ai)
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	m.StepsLeft = b
	return 0
l:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	h = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ae = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(af)
	goto b
p:
	m.StepsLeft = b - 1
	d = Fn5011(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+34)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	am = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(ab)
	goto b
n:
	m.StepsLeft = b - 1
	g = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	al = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = al
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(Y)
	goto b
m:
	m.StepsLeft = b - 1
	k = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 8389754676499669795
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	A = k
	goto g
k:
	m.StepsLeft = b - 1
	f = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+30)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aj = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(f)+22)) = ak
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	i = Fn24556(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5034(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	z = j + 16
	if i != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(R)
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if r == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn24556(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn14313(m, N, r, 5, 8491487)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	A = O
	goto g
r:
	x = 6
	goto s
h:
	goto e
w:
	base.MemoryCopy(m, z, s, i)
	goto x
t:
	base.MemoryCopy(m, C, B, l)
	goto u
}
func Fn14528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, x, aa, h, ab, y, z, ac, ad, i, ae, af, A, ag int32
	var ah, B, j, C, ai, k, aj, ak, r, al, am, s, an, ao, D, ap int32
	var l, aq, n, ar, as, E, at, F, au, av, G, aw, f, ax, H, I int32
	var t, u, J, K, ay, az, L, o, N, p, O, P, Q, aA, R, aB int32
	var aC, aD, S, v, T, aE, w, aF, aG, aH, aI, U, V, aJ, d, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, q, aT, W, aU, X, aV, aW, aX int32
	var e int32
	var g int64
	_, _ = ac, aB
	Y = m.G0
	c = Y - 80
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	switch Z {
	case 0:
		goto d
	case 1:
		goto h
	default:
	}
	m.StepsLeft = b - 1
	B = Fn4556(m, l1, l5, l6)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	if ai&4 == 0 {
		s = C
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn5019(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, k, ak, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if al&64 != 0 {
		s = k
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	s = k
e:
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = 0
	m.StepsLeft = b - 1
	Fn3260(m, s, an, ao, c - -64, l4, l3, D, D)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if l == 0 {
		e = l
		goto b
	}
	if l == 8 {
		goto k
	}
	U = l
l:
	V = U & 255
	switch V - 2 {
	case 0, 1:
		goto m
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
	m.StepsLeft = b - 1
	Fn4720(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	aQ = Fn5595(m, aP+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5577(m, l2, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if aT == q {
		e = q
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aU - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		e = q
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4986(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8773649, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c - -64
	m.StepsLeft = b - 1
	h = Fn5034(m, l6&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	y = h + 16
	if l6 != 0 {
		goto p
	}
q:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+l6))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	ac = Fn3258(m, c+16, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ae&64 != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4986(m, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah == 0 {
		goto j
	}
	e = -1
	goto b
d:
	x = 0
	m.StepsLeft = b - 1
	Fn4525(m, x, 8773557, x)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		e = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	base.MemoryCopy(m, y, l5, l6)
	goto q
o:
	m.StepsLeft = b - 1
	Fn4527(m, 8591844, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -1
	goto b
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	d = m.T0[aJ].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn5577(m, l2, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = 0
	goto b
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if E != 0 {
		goto t
	}
u:
	au = *(*int32)(unsafe.Add(a, _consts[82]))
	f = au
v:
	if n != f {
		goto w
	}
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == 0 {
		goto y
	}
	R = P
z:
	m.StepsLeft = b - 1
	aB = Fn4607(m, R, c - -64)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	S = aD - 16
	v = 0
	if S == v {
		w = v
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		w = v
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	w = aE
g:
	m.StepsLeft = b - 1
	aF = Fn5587(m, w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5577(m, l2, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = 0
	goto b
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	U = aI
	goto l
B:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if av&255 == 2 {
		goto C
	}
	G = 57639216
D:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	f = aw
	goto v
t:
	at = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if F != 0 {
		goto B
	}
	goto u
C:
	G = 57639264
	goto D
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ax&1 != 0 {
		goto E
	}
	L = n
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(o == f)
	if o == f {
		p = N
		goto c
	}
	if o != 0 {
		L = o
		goto F
	}
	p = N
c:
	O = p
G:
	if O == 0 {
		goto A
	}
	goto x
E:
	H = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if H == 0 {
		goto H
	}
	I = H + 1
	t = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = I - 1
	J = 0
	K = base.B2i32(u != J)
	if u == J {
		p = K
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+288))
	az = *(*int32)(unsafe.Add(a, uint32(ay+t)))
	if az != f {
		I = u
		t = t + 4
		goto I
	}
	p = K
	goto c
H:
	O = 0
	goto G
y:
	m.StepsLeft = b - 1
	Q = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = Q
	goto z
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(V == 3)
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto s
}
func Fn15079(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, x, l, aj, ak, al, e, F, y, z, G, am, n, A, an, g int32
	var H, k, B, I, h, ao, ap, C, J, aq, ar, as, b, K, L, at int32
	var N, o, O, D, P, Q, p, R, au, av, aw, ax, S, ay, az, aA int32
	var aB, q, c, T, U, V, W, X, Y, r, Z, aa, ab, ac, ad, ae int32
	var f, s, af, ag, ah, t, u, i, v, w, ai, aC, aD, j int32
	E = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	e = aj
	F = E
	y = E
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = F + 1
	m.StepsLeft = d - 1
	G = Fn14917(m, x, z)
	a = m.M
	d = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if G != 0 {
		j = G
		goto a
	}
	n = 21
	A = e + 4
	if uint32(l) < uint32(A) {
		j = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)+88))
	g = an + y
	H = 8
	k = g + H
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = B | I<<(uint(H)%32)
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(h)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+304)))
	C = 0
	if base.B2i32(ap == C)|base.B2i32(I&32 == C) == C {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	b = A
	K = e + 3
	L = as << 8
h:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = L | at
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if al <= N {
		j = n
		goto a
	}
	if B&1 != 0 {
		goto i
	}
	o = 2
j:
	O = h & 8
	if O != 0 {
		D = o + 2
		goto d
	}
	if h&64 != 0 {
		D = o + 4
		goto d
	}
	D = int32(uint32(h)>>4)&8 | o
d:
	if uint32(l) < uint32(D+b) {
		j = n
		goto a
	}
	P = h & 1
	if h&2 != 0 {
		goto k
	}
	if P != 0 {
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = aB
	c = b + 2
b:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = q
	if O != 0 {
		goto m
	}
	if h&64 != 0 {
		goto n
	}
	if h&128 == 0 {
		goto o
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	f = 8
	s = 2
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	t = base.I32_extend16_s(af<<(uint(f)%32)|int32(uint32(af)>>(uint(f)%32))) << (uint(s) % 32)
	u = base.I32_extend16_s(ag<<(uint(f)%32)|int32(uint32(ag)>>(uint(f)%32))) << (uint(s) % 32)
	i = c + f
	v = base.I32_extend16_s(ae<<(uint(f)%32)|int32(uint32(ae)>>(uint(f)%32))) << (uint(s) % 32)
	w = base.I32_extend16_s(ah<<(uint(f)%32)|int32(uint32(ah)>>(uint(f)%32))) << (uint(s) % 32)
c:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = v
	*(*int32)(unsafe.Add(a, uint32(g+24))) = u
	*(*int32)(unsafe.Add(a, uint32(g+20))) = t
	*(*int32)(unsafe.Add(a, uint32(g+16))) = w
	ai = 32
	if B&ai != 0 {
		e = i
		F = z
		y = y + ai
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = z
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aD + i - l
	j = 0
a:
	m.StepsLeft = d
	return j
f:
	m.StepsLeft = d
	return 0
g:
	J = e + 5
	if uint32(l) < uint32(J) {
		j = n
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	b = J
	K = A
	L = aq<<8 | ar<<16
	goto h
i:
	o = 4
	goto j
k:
	if P == 0 {
		au = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(k))) = au
		av = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
		q = av
		c = b + 2
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_extend16_s(Q<<(uint(p)%32) | int32(uint32(Q)>>(uint(p)%32)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	q = base.I32_extend16_s(R<<(uint(p)%32) | int32(uint32(R)>>(uint(p)%32)))
	c = b + 4
	goto b
l:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = aw | ax<<(uint(S)%32)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	q = ay | az<<(uint(S)%32)
	c = b + 4
	goto b
m:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	U = 2
	V = 0
	W = 8
	X = base.I32_extend16_s(T<<(uint(W)%32)|int32(uint32(T)>>(uint(W)%32))) << (uint(U) % 32)
	t = V
	u = V
	i = c + U
	v = X
	w = X
	goto c
n:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	r = 8
	Z = 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ab = 0
	t = ab
	u = ab
	i = c + 4
	v = base.I32_extend16_s(Y<<(uint(r)%32)|int32(uint32(Y)>>(uint(r)%32))) << (uint(Z) % 32)
	w = base.I32_extend16_s(aa<<(uint(r)%32)|int32(uint32(aa)>>(uint(r)%32))) << (uint(Z) % 32)
	goto c
o:
	ac = 0
	ad = 65536
	t = ac
	u = ac
	i = c
	v = ad
	w = ad
	goto c
}
func Fn15236(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, u, B, C, c, d, n, D, E, F, e, G, H, o, I, J int32
	var K, f, L, N, p, O, P, Q, g, R, S, q, T, U, V, h int32
	var W, X, Y, r, s, v, Z, aa, w, ab, ac, ad, ae, x, af, ag int32
	var ah, ai, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, y, ay, az, aA, aB, aC, aD, aE, aF, z, aG, aH int32
	var i, j, k, l int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if u != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if c != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if z != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = 0
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+1240))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+1204))
	if q != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+2020))
	if Y != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	af = *(*int32)(unsafe.Add(a, uint32(c)+1192))
	m.StepsLeft = b - 1
	Fn14912(m, x, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+1188))
	m.StepsLeft = b - 1
	Fn14912(m, x, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1180)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1188)) = 0
	m.StepsLeft = b - 1
	Fn15238(m, c+3108, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15237(m, d, c+1372)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+3056))
	if al != 0 {
		goto t
	}
u:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+3052)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+3048)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+3060)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(c)+3088))
	m.StepsLeft = b - 1
	Fn14912(m, d, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3088)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+1348))
	m.StepsLeft = b - 1
	Fn14912(m, d, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1348)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+1352))
	m.StepsLeft = b - 1
	Fn14912(m, d, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1352)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	m.StepsLeft = b - 1
	Fn14912(m, d, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1360)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+1364))
	m.StepsLeft = b - 1
	Fn14912(m, d, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1364)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+3104))
	if y != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+3128))
	m.StepsLeft = b - 1
	Fn14912(m, d, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3128)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	m.StepsLeft = b - 1
	Fn14912(m, A, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = 0
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(n)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if E != 0 {
		goto x
	}
y:
	e = c + 108
	G = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn14912(m, D, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	goto k
x:
	m.StepsLeft = b - 1
	Fn14994(m, n, c+140)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto y
l:
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+1272))
	if J != 0 {
		goto z
	}
A:
	f = c + 1240
	L = *(*int32)(unsafe.Add(a, uint32(c)+1268))
	m.StepsLeft = b - 1
	Fn14912(m, I, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	goto m
z:
	m.StepsLeft = b - 1
	Fn14994(m, o, c+1272)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto A
n:
	O = *(*int32)(unsafe.Add(a, uint32(p)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if P != 0 {
		goto B
	}
C:
	g = c + 36
	R = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn14912(m, O, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	goto o
B:
	m.StepsLeft = b - 1
	Fn14994(m, p, c+68)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto C
p:
	T = *(*int32)(unsafe.Add(a, uint32(q)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if U != 0 {
		goto D
	}
E:
	h = c + 1204
	W = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	m.StepsLeft = b - 1
	Fn14912(m, T, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(h))) = l
	goto q
D:
	m.StepsLeft = b - 1
	Fn14994(m, q, c+1236)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto E
r:
	r = c + 2024
	s = r
	v = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn15237(m, d, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = v + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+2020))
	if uint32(w) < uint32(ab) {
		s = s + 4
		v = w
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn14912(m, d, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn14994(m, am, c+3056)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
v:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+3100))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+3100))
	m.StepsLeft = b - 1
	Fn14912(m, d, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+3100)) = 0
	goto w
i:
	aG = *(*int32)(unsafe.Add(a, uint32(z)+72))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15300(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a5, n, X, F, b, Y, y, Z, a6, a7, a8, a9, aa, G, H, I int32
	var ab, ac, ad, J, ae, K, af, ba, bb, g, j, bc, ag, bd, be, bf int32
	var ah, bg, ai, s, o, aj, ak, al, am, an, bh, bi, d, bj, bk, bl int32
	var bm, bn, ao, bo, ap, L, aq, z, bp, t, A, bq, ar, B, br, as int32
	var at, C, N, au, D, av, aw, E, O, bs, ax, bt, e, k, bu, bv int32
	var bw, bx, by, bz, u, p, ay, az, aA, aB, aC, aD, aE, aF, bA, aG int32
	var bB, h, aH, P, Q, bC, R, aI, S, T, bD, f, l, bE, bF, bG int32
	var bH, bI, bJ, v, q, aJ, aK, aL, aM, aN, aO, aP, aQ, bK, aR, bL int32
	var i, aS, U, aT, aU, aV, aW, bM, aX, w, bN, V, r, bO, aY, bP int32
	var aZ, bQ, a0, bR, a1, a2, bS, a3, bT, W, bU, x int32
	var bV, a4 int64
	a5 = m.G0
	n = a5 - 16
	m.G0 = n
	X = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F == 0 {
		x = X
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(F)+364))
	if b == 0 {
		x = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+584))
	y = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Z = *(*int32)(unsafe.Add(a, uint32(F)+360))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if a6 == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if a7 != Z {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if a8 != y {
		goto e
	}
	if y == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	aa = y << 2
	G = 0
	if aa == G {
		K = G
		goto h
	}
	H = Y
	I = a9
	ab = aa
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ac == ad {
		goto n
	}
	K = ac - ad
h:
	if K == 0 {
		goto g
	}
e:
	m.StepsLeft = c - 1
	af = Fn15289(m, b+552, Z, y, Y)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto i
	}
	if af != 0 {
		x = af
		goto d
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != 255 {
		goto o
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ah = 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ai = 16
	d = ((be|(bf<<(uint(ah)%32)|bg<<(uint(ai)%32)))<<(uint(ah)%32) + 32768) >> (uint(ai) % 32)
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bj) < uint32(d) {
		x = 3
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+556))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = (bm - bn - 4) >> 2
	bo = *(*int32)(unsafe.Add(a, uint32(b)+572))
	ap = bo * d
	if uint32(ao) < uint32(ap) {
		W = 161
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+600))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+596))
	z = d * 5
	if uint32(aq+z) <= uint32(L) {
		D = aq
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+592))
	t = *(*int32)(unsafe.Add(a, uint32(b)+588))
	m.StepsLeft = c - 1
	A = Fn14968(m, bl, 1, L, L+z, t, n+12)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ar != 0 {
		W = ar
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = A + B
	br = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = br + z
	if base.B2i32(t == 0)|base.B2i32(t == A) != 0 {
		D = B
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(at) <= uint32(as) {
		D = B
		goto f
	}
	C = as
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(uint32(N) < uint32(t))|base.B2i32(uint32(bp) <= uint32(N)) == 0 {
		goto q
	}
r:
	au = C + 4
	if uint32(au) < uint32(at) {
		C = au
		goto p
	}
	D = B
f:
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = z + D
	av = ao - ap
	aw = av + d
	if d != 0 {
		goto s
	}
	a3 = 0
t:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bT + aw<<2
	W = a3
j:
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+553)) = uint8(bU)
	x = W
d:
	m.G0 = n + 16
	m.StepsLeft = c
	return x
n:
	J = 1
	ae = ab - J
	if ae != 0 {
		H = H + J
		I = I + J
		ab = ae
		goto m
	}
	K = G
	goto h
i:
	m.StepsLeft = c
	return 0
u:
	s = g + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch j - 28 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if uint32(j) <= 246 {
		goto x
	}
	an = base.B2i32(uint32(o) < uint32(s)) | base.B2i32(uint32(g+2) <= uint32(o))
	if uint32(j) <= 250 {
		goto y
	}
	if an == 0 {
		goto z
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	d = 64148 - (bi | j<<8)
	goto a
o:
	if j != 30 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = 0
	m.StepsLeft = c - 1
	bd = Fn15292(m, g, bc, ag, ag)
	a = m.M
	c = m.StepsLeft
	d = bd >> 16
	goto a
w:
	if base.B2i32(uint32(o) < uint32(s))|base.B2i32(uint32(g+5) <= uint32(o)) == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+1))
	am = 16711935
	d = base.I32_rotr(al&am, int32(8)) | base.I32_rotr(al, int32(24))&am
	goto a
v:
	if base.B2i32(uint32(o) < uint32(s))|base.B2i32(uint32(g+3) <= uint32(o)) != 0 {
		aj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
		ak = 8
		d = base.I32_extend16_s(aj<<(uint(ak)%32) | int32(uint32(aj)>>(uint(ak)%32)))
		goto a
	}
	d = 0
	goto a
A:
	d = 0
	goto a
x:
	d = j - 139
	goto a
y:
	if an != 0 {
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		d = bh | j<<8 - 63124
		goto a
	}
	d = 0
	goto a
z:
	d = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(C))) = N + (A - t)
	goto r
s:
	E = aw
	O = 0
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+576))
	ax = (O + av) << 2
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ax+bt)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 255 {
		goto C
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	P = bw<<24 | (bx | by<<16 | bz<<8)
k:
	Q = P
D:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if 2 <= uint32(bC) {
		goto E
	}
	aX = E
	w = Q
F:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(bN+ax))) = V
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = V + r
	bO = 255
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bO)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aY + r
	bP = int32(uint32(w) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(bP)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aZ + r
	bQ = int32(uint32(w) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bQ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = a0 + r
	bR = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bR)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = a1 + r
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(w)
	a2 = O + r
	if a2 != d {
		E = aX
		O = a2
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a3 = bS
	goto t
G:
	u = e + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch k - 28 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if uint32(k) <= 246 {
		h = k - 139
		goto b
	}
	aE = base.B2i32(uint32(p) < uint32(u)) | base.B2i32(uint32(e+2) <= uint32(p))
	if uint32(k) <= 250 {
		goto J
	}
	aG = 0
	if aE == aG {
		h = aG
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	h = 64148 - (bB | k<<8)
b:
	if 32767 < h {
		P = 2147483647
		goto k
	}
	if h < -32767 {
		goto K
	}
	aH = h << 16
L:
	P = aH
	goto k
C:
	if k != 30 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	bv = Fn15292(m, e, bu, 0, 0)
	a = m.M
	c = m.StepsLeft
	Q = bv
	goto D
I:
	aB = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(e+5) <= uint32(p)) == aB {
		h = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+1))
	aD = 16711935
	h = base.I32_rotr(aC&aD, int32(8)) | base.I32_rotr(aC, int32(24))&aD
	goto b
H:
	ay = 0
	if base.B2i32(uint32(p) < uint32(u))|base.B2i32(uint32(e+3) <= uint32(p)) == ay {
		h = ay
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	aA = 8
	h = base.I32_extend16_s(az<<(uint(aA)%32) | int32(uint32(az)>>(uint(aA)%32)))
	goto b
J:
	aF = 0
	if aE == aF {
		h = aF
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	h = bA | k<<8 - 63124
	goto b
K:
	aH = -2147483647
	goto L
E:
	R = E << 2
	aI = Q
	S = 0
	T = bs + 4
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(bD+R)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 255 {
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	U = bG<<24 | (bH | bI<<16 | bJ<<8)
l:
	aT = U
O:
	bV = int64(*(*int32)(unsafe.Add(a, uint32(T))))
	a4 = bV * base.I64_extend_i32_s(aT)
	aU = aI + base.I32_wrap_i64(int64(uint64(a4+a4>>63+32768)>>16))
	aV = 4
	aW = S + 1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if uint32(S+2) < uint32(bM) {
		R = R + aV
		aI = aU
		S = aW
		T = T + aV
		goto M
	}
	aX = E + aW
	w = aU
	goto F
P:
	v = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l - 28 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if uint32(l) <= 246 {
		i = l - 139
		goto c
	}
	aP = base.B2i32(uint32(q) < uint32(v)) | base.B2i32(uint32(f+2) <= uint32(q))
	if uint32(l) <= 250 {
		goto S
	}
	aR = 0
	if aP == aR {
		i = aR
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	i = 64148 - (bL | l<<8)
c:
	if 32767 < i {
		U = 2147483647
		goto l
	}
	if i < -32767 {
		goto T
	}
	aS = i << 16
U:
	U = aS
	goto l
N:
	if l != 30 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	bF = Fn15292(m, f, bE, 0, 0)
	a = m.M
	c = m.StepsLeft
	aT = bF
	goto O
R:
	aM = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(f+5) <= uint32(q)) == aM {
		i = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+1))
	aO = 16711935
	i = base.I32_rotr(aN&aO, int32(8)) | base.I32_rotr(aN, int32(24))&aO
	goto c
Q:
	aJ = 0
	if base.B2i32(uint32(q) < uint32(v))|base.B2i32(uint32(f+3) <= uint32(q)) == aJ {
		i = aJ
		goto c
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+1)))
	aL = 8
	i = base.I32_extend16_s(aK<<(uint(aL)%32) | int32(uint32(aK)>>(uint(aL)%32)))
	goto c
S:
	aQ = 0
	if aP == aQ {
		i = aQ
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	i = bK | l<<8 - 63124
	goto c
T:
	aS = -2147483647
	goto U
}
func Fn15548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, d, I, aC, J, q, c, t, K, u, k, v, L, r, N, O int32
	var w, f, P, x, Q, l, R, y, z, S, aD, aE, T, A, U, B int32
	var V, aF, aG, C, n, e, o, g, aH, aI, W, D, X, Y, aJ, aK int32
	var aL, Z, i, aa, ab, ac, s, E, ad, aM, aN, aO, F, ae, af, ag int32
	var ah, ai, aj, h, j, ak, aP, aQ, aR, al, am, aS, aT, aU, an, ao int32
	var aV, aW, aX, ap, aq, aY, aZ, a0, G, ar, as, at, au, H, av, a1 int32
	var aw, ax, ay, p, az, aA int32
	var a2, a3, a4, a5 int64
	aB = m.G0
	d = aB - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto f
	}
g:
	aA = 0
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return aA
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aC+I<<(uint(J)%32)-J))) = l1
	goto e
f:
	t = q - 1
	u = q
	v = q
	c = t
	K = u
	k = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K - 2
	if uint32(c) <= uint32(L) {
		p = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = r + c<<4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	w = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f = L
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = r + f<<4
	x = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(O) < uint32(Q) {
		goto k
	}
	l = Q
l:
	if uint32(l) < 8 {
		goto m
	}
	R = int32(uint32(l-8)>>3) + 1
	y = x
	z = w
	S = l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aD&aE != 0 {
		goto o
	}
	T = 1
	A = S - 8
	if 7 < uint32(A) {
		y = y + T
		z = z + T
		S = A
		goto n
	}
	U = x + R
	B = A
	V = w + R
p:
	if B == 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(aF&aG) <= uint32(int32(base.Ui32(int32(255))>>(uint(B)%32))) {
		goto c
	}
o:
	if uint32(f) < uint32(c) {
		goto q
	}
	C = c
r:
	if uint32(c) < uint32(f) {
		goto s
	}
	n = c
t:
	if base.B2i32(uint32(n) <= uint32(C))|base.B2i32(uint32(k) <= uint32(n)) != 0 {
		p = k
		goto a
	}
	e = r + n<<4
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto b
	}
	g = r + C<<4
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(o) <= uint32(aH) {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	W = 3
	D = int32(uint32(o+7) >> (uint(W) % 32))
	X = int32(uint32(aI) >> (uint(W) % 32))
	if uint32(X) < uint32(D) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	i = D
x:
	if i == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = i & 3
	if ac == 0 {
		goto y
	}
	s = ab
	E = aa
	ad = ac
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aO = aM | aN
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aO)
	F = 1
	ae = E + F
	af = s + F
	ag = ad - F
	if ag != 0 {
		s = af
		E = ae
		ad = ag
		goto z
	}
	ah = af
	ai = ae
	aj = i & 536870908
A:
	if uint32(i) < 4 {
		goto b
	}
	h = ah
	j = ai
	ak = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aR = aP | aQ
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aR)
	al = 1
	am = h + al
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j+al))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aU = aS | aT
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aU)
	an = 2
	ao = h + an
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j+an))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aX = aV | aW
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aX)
	ap = 3
	aq = h + ap
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j+ap))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a0 = aY | aZ
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a0)
	G = 4
	ar = ak - G
	if ar != 0 {
		h = h + G
		j = j + G
		ak = ar
		goto B
	}
b:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = at + (n ^ -1)
	if au != 0 {
		goto C
	}
	aw = at
D:
	ax = aw - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax
	p = ax
a:
	az = c - 1
	if uint32(az) < uint32(p) {
		t = az
		u = c
		v = p
		c = t
		K = u
		k = v
		goto i
	}
	goto g
E:
	p = k
	goto a
c:
	ay = f - 1
	if uint32(ay) < uint32(c) {
		f = ay
		goto j
	}
	goto E
k:
	l = O
	goto l
m:
	U = x
	B = l
	V = w
	goto p
q:
	C = f
	goto r
s:
	n = f
	goto t
u:
	i = int32(uint32(o+7) >> 3)
	goto x
v:
	Y = (D + 7) & 1073741816
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	aK = Fn14915(m, l2, 1, X, Y, aJ, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aK
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 0 {
		aA = Z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y << 3
	goto w
F:
	m.StepsLeft = b
	return 0
y:
	ah = ab
	ai = aa
	aj = i
	goto A
C:
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a3
	H = au << 4
	if H != 0 {
		goto G
	}
H:
	av = H + e
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(av))) = a5
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = a1
	goto D
G:
	base.MemoryCopy(m, e, e+16, H)
	goto H
}
func Fn15651(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, f, ac, ad, ae, u, l, af, ag, ah, ai, aj, ak, al, v int32
	var am, g, an, ao, w, ap, x, aq, n, e, ar, as, at, au, av, aw int32
	var y, z, A, B, C, ax, D, ay, az, h, E, F, G, H, aA, i int32
	var I, J, K, L, o, aB, j, N, O, k, P, aC, Q, aD, R, aE int32
	var S, aF, T, U, p, V, W, aG, q, aH, X, aI, r, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, s, Y, Z, d, aV, aW, t int32
	var aa int64
	ab = m.G0
	c = ab - 16
	m.G0 = c
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+852)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+844)) = aa
	f = l0 + 844
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1128418371, l1, c+12)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto j
	}
	u = 1
	l = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1161972803, l1, l)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		g = u
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1651273571, l1, l)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		g = u
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	v = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1935829368, l1, l)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto b
	}
	g = 3
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+852)) = g
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(an) < 8 {
		d = 3
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	switch w - 1 {
	case 0, 1:
		goto k
	case 2:
		goto l
	default:
		X = w
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+916)) = 0
	switch X {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	r = c + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1128416340, l1, r)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1161970772, l1, r)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1650745716, l1, r)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Y = aS
p:
	if Y != 0 {
		t = 0
		goto f
	}
n:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = Z
	t = Z
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
b:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV != 0 {
		goto q
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+848)) = 0
	t = d
	goto f
a:
	m.StepsLeft = b
	return 0
j:
	g = 2
	goto c
h:
	d = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = q
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	X = aH
	goto m
l:
	m.StepsLeft = b - 1
	D = Fn14993(m, l1, 8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if D != 0 {
		d = D
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(h+1) < uint32(az) {
		goto r
	}
	G = 0
	H = h
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(i+1) < uint32(aA) {
		goto t
	}
	K = 0
	L = i
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = L
	o = K & 65535
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(j+3) < uint32(aB) {
		goto v
	}
	k = 0
	P = j
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = P
	m.StepsLeft = b - 1
	Fn14995(m, l1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if G&65535 == 0 {
		goto h
	}
	Q = 3
	if base.B2i32(o != 1)&base.B2i32(o != Q)|base.B2i32(65535 < uint32(k)) != 0 {
		d = Q
		goto b
	}
	if o == 3 {
		goto x
	}
y:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = Fn14985(m, l1, aE-8)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if S != 0 {
		d = S
		goto b
	}
	T = 8
	U = 2
	if uint32(R) < uint32(k<<(uint(U)%32)+T) {
		goto z
	}
	p = k
A:
	V = p<<2 + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = V
	m.StepsLeft = b - 1
	W = Fn14992(m, l1, V, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if W != 0 {
		d = W
		goto b
	}
	q = p
	goto e
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn14992(m, l1, ap, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av<<16|aw<<24|65536 != 196608 {
		goto B
	}
C:
	A = as<<16 | ar<<24
	if A != 0 {
		d = 3
		goto b
	}
	B = 8
	C = at<<(uint(B)%32) | au
	if uint32(C*48|B) <= uint32(n) {
		goto D
	}
	ax = base.I32_div_u_s(n-8, int32(48))
	q = ax
	goto e
B:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	z = 8
	if (y<<(uint(z)%32)|int32(uint32(y)>>(uint(z)%32))|256)&65535 != 768 {
		goto h
	}
	goto C
D:
	q = C | A
	goto e
r:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	F = 8
	G = E<<(uint(F)%32) | int32(uint32(E)>>(uint(F)%32))
	H = h + 2
	goto s
t:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	J = 8
	K = I<<(uint(J)%32) | int32(uint32(I)>>(uint(J)%32))
	L = i + 2
	goto u
v:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = 16711935
	k = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
	P = j + 4
	goto w
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD | 262144
	goto y
z:
	p = int32(uint32(R-T) >> (uint(U) % 32))
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = s
	Y = s
	goto p
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+916)) = ao
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = aI
	goto i
d:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+916)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = aU
	goto i
q:
	m.StepsLeft = b - 1
	Fn14994(m, l1, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn16020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, e, c, g, j, p, q, k, r, s, t, h, l, u, v, w int32
	var x, f, y, z, n, A, B, i, C, D, E, d, F, o, G, H int32
	var I, J, K, b int32
	L = m.G0
	e = L - 16
	m.G0 = e
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 125 < uint32((c+127)&255) {
		goto f
	}
	if uint32(l2) < 2 {
		b = -2
		goto a
	}
	if uint32((c+95)&255) <= 86 {
		goto g
	}
	if 160 < uint32(c) {
		goto e
	}
	h = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	u = base.I32_extend8_s(l)
	if base.B2i32(h <= u)&base.B2i32(62 < uint32((l+-64)&255)) != 0 {
		b = h
		goto a
	}
	if u < 0 {
		goto h
	}
	v = -64
i:
	w = c*190 + l + v - 24510
	if 6079 < uint32(w) {
		b = h
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[84]))))
	if x == 65533 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
b:
	b = 2
a:
	m.G0 = e + 16
	return b
f:
	b = -1
	goto a
e:
	if 168 <= uint32(c) {
		goto j
	}
	if c != 162 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((K+85)&255) < 246 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 8399
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(c)
	f = -1
	y = e + 14
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch z - 166 {
	case 0, 2:
		goto l
	default:
		d = f
	}
c:
	if d != -1 {
		b = d
		goto a
	}
	goto e
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c != 161 {
		goto m
	}
	switch g - 164 {
	case 0:
		goto n
	default:
	case 6:
		goto o
	}
m:
	if 93 < uint32((g+95)&255) {
		goto e
	}
	j = c & 127
	p = 255
	if base.B2i32(8 < uint32((j-33)&p))&base.B2i32(71 < uint32((j-48)&p)) != 0 {
		goto d
	}
	q = g & 127
	if 93 < uint32((q-33)&255) {
		goto d
	}
	k = j*94 + q
	if 4544 < uint32(k) {
		goto p
	}
	if 3965 < uint32(k) {
		goto d
	}
	r = 22359600
	s = -6270
q:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s+(r+k<<1)))))
	if t == 65533 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8212
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 183
	goto b
p:
	r = 22361264
	s = -9090
	goto q
h:
	v = -65
	goto i
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	A = base.I32_extend8_s(n)
	if base.B2i32(-1 <= A)&base.B2i32(62 < uint32((n+-64)&255)) != 0 {
		d = f
		goto c
	}
	if A < 0 {
		goto r
	}
	B = -64
s:
	i = z*190 + n + B - 24510
	if uint32(i) <= 7409 {
		goto t
	}
	if 5 < uint32(i-7532) {
		d = f
		goto c
	}
	C = 22455932
	D = -15064
u:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+(C+i<<1)))))
	if E == 65533 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	d = 2
	goto c
r:
	B = -65
	goto s
t:
	if 22 <= uint32(i-7189) {
		d = f
		goto c
	}
	C = 22455888
	D = -14378
	goto u
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 86 < uint32((F+88)&255) {
		goto v
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	G = base.I32_extend8_s(o)
	if base.B2i32(G < -95)|base.B2i32(uint32((o+-64)&255) <= 62) == 0 {
		goto w
	}
	if G < 0 {
		goto x
	}
	H = -64
y:
	I = F*96 + o + H - 12384
	if 12015 < uint32(I) {
		goto z
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[83]))))
	if J == 65533 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto b
v:
	b = -1
	goto a
w:
	b = -1
	goto a
x:
	H = -65
	goto y
z:
	b = -1
	goto a
k:
	b = -1
	goto a
}
func Fn16354(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aG, c, aH, aI, aJ, ab, ac, l, n, B, g, C, D, aK, aL int32
	var aM, aN, o, aO, aP, ad, aQ, ae, k, E, af, F, G, H, p, ag int32
	var I, J, ah, K, ai, L, N, O, q, aj, P, Q, ak, r, al, s int32
	var aR, aS, aT, aU, am, aV, aW, aX, aY, an, h, R, aZ, ao, S, T int32
	var ap, U, V, W, t, aq, X, Y, u, v, ar, e, a0, Z, a1, w int32
	var a2, x, as, at, au, aa, y, i, av, a3, aw, a4, ax, a5, ay, a6 int32
	var az, a7, a8, a9, f, aA, ba, bb, z, A, bc, aB, aC, bd, aD, be int32
	var aE, aF, j int32
	_, _, _ = aH, a1, a2
	d = 0
	aG = m.G0
	c = aG - 624
	m.G0 = c
	m.StepsLeft = a - 1
	aH = Fn24516(m, l0, 0, d)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = aJ & -33
	ab = d
	ac = d
	l = d
	n = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(uint32(l+7)>>3) * n
	g = ab
	C = ac
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = c + 368
	m.StepsLeft = a - 1
	aK = Fn24505(m, D, 255, l0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		u = g
		v = C
		goto k
	}
	aM = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+622)) = uint8(aM)
	m.StepsLeft = a - 1
	aN = Fn24556(m, D)
	b = m.M
	a = m.StepsLeft
	if aN == 254 {
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = c + 108
	o = c + 112
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = o
	m.StepsLeft = a - 1
	aO = Fn24525(m, D, 8798698, c+80)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 2 {
		goto l
	}
	r = c + 112
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = r
	al = 128
	s = c + 368
	m.StepsLeft = a - 1
	aR = Fn24525(m, s, 8389483, c - -64)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 1 {
		h = al
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = r
	m.StepsLeft = a - 1
	aT = Fn24525(m, s, 8389511, c+48)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 1 {
		h = al
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = r
	am = 32768
	m.StepsLeft = a - 1
	aV = Fn24525(m, s, 8389434, c+32)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 1 {
		h = am
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = r
	m.StepsLeft = a - 1
	aX = Fn24525(m, s, 8389463, c+16)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 1 {
		h = am
		goto d
	}
	an = 0
	if g == an {
		g = an
		goto e
	}
	h = g
d:
	if B == 0 {
		j = d
		goto c
	}
	R = c + 112
	m.StepsLeft = a - 1
	aZ = Fn24556(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ao = Fn24544(m, R, 95, aZ+1)
	b = m.M
	a = m.StepsLeft
	if ao != 0 {
		goto m
	}
	S = R
n:
	T = int32(*(*uint8)(unsafe.Add(b, _consts[85])))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if base.B2i32(T == 0)|base.B2i32(T != ap) != 0 {
		X = T
		Y = ap
		goto f
	}
	U = 8820771
	V = S + 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if t == 0 {
		X = t
		Y = W
		goto f
	}
	aq = 1
	if t == W {
		U = U + aq
		V = V + aq
		goto o
	}
	X = t
	Y = W
f:
	if X-Y != 0 {
		g = h
		C = B
		goto e
	}
	u = h
	v = B
k:
	ar = 0
	if base.B2i32(v == ar)|base.B2i32(u == ar) != 0 {
		j = d
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn15762(m, l, n)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if e == 0 {
		j = d
		goto c
	}
	Z = 255
	m.StepsLeft = a - 1
	a1 = Fn15771(m, e, Z, Z, Z, 0)
	b = m.M
	a = m.StepsLeft
	w = 0
	m.StepsLeft = a - 1
	a2 = Fn15771(m, e, w, w, w, w)
	b = m.M
	a = m.StepsLeft
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+104)) = uint8(x)
	*(*uint8)(unsafe.Add(b, uint32(c)+102)) = uint8(x)
	if x < v {
		goto p
	}
	as = x
q:
	at = 0
	au = at
	aa = at
	y = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 8674019
	if aa == as {
		f = i
		goto b
	}
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	av = Fn24504(m, l0)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if av == -1 {
		f = i
		goto b
	}
	if av != 120 {
		goto s
	}
	m.StepsLeft = a - 1
	aw = Fn24504(m, l0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if aw == -1 {
		f = i
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+100)) = uint8(aw)
	m.StepsLeft = a - 1
	ax = Fn24504(m, l0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ax == -1 {
		f = i
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+101)) = uint8(ax)
	if base.B2i32(u != 32768) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 96
	m.StepsLeft = a - 1
	a8 = Fn24525(m, c+100, 8414307, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 1 {
		goto v
	}
	f = 8868816
b:
	aA = 0
	m.StepsLeft = a - 1
	Fn15759(m, f, aA)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15764(m, e)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = aA
c:
	m.G0 = c + 624
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
l:
	ad = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	aQ = Fn24556(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ae = Fn24544(m, o, 95, aQ+1)
	b = m.M
	a = m.StepsLeft
	if ae != 0 {
		goto w
	}
	k = o
x:
	E = int32(*(*uint8)(unsafe.Add(b, _consts[86])))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(E == 0)|base.B2i32(E != af) != 0 {
		I = E
		J = af
		goto g
	}
	F = 8638461
	G = k + 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if p == 0 {
		I = p
		J = H
		goto g
	}
	ag = 1
	if p == H {
		F = F + ag
		G = G + ag
		goto y
	}
	I = p
	J = H
g:
	if I-J != 0 {
		goto z
	}
	ah = ad
A:
	K = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(K == 0)|base.B2i32(K != ai) != 0 {
		P = K
		Q = ai
		goto h
	}
	L = 8454146
	N = k + 1
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if q == 0 {
		P = q
		Q = O
		goto h
	}
	aj = 1
	if q == O {
		L = L + aj
		N = N + aj
		goto B
	}
	P = q
	Q = O
h:
	if P-Q != 0 {
		goto C
	}
	ak = ad
D:
	ab = g
	ac = C
	l = ah
	n = ak
	goto j
w:
	k = ae + 1
	goto x
z:
	ah = l
	goto A
C:
	ak = n
	goto D
m:
	S = ao + 1
	goto n
p:
	as = v
	goto q
v:
	z = 1
	A = au
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u < z {
		aE = A
		aF = y
		goto i
	}
	bc = *(*int32)(unsafe.Add(b, uint32(c)+96))
	m.StepsLeft = a - 1
	Fn15776(m, e, A, y, base.B2i32(bc&z != 0))
	b = m.M
	a = m.StepsLeft
	aB = 1
	aC = A + aB
	bd = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aC != bd {
		z = z << (uint(aB) % 32)
		A = aC
		goto E
	}
	aD = y + 1
	be = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if aD != be {
		aE = 0
		aF = aD
		goto i
	}
	j = e
	goto c
t:
	m.StepsLeft = a - 1
	ay = Fn24504(m, l0)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ay == -1 {
		f = i
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+102)) = uint8(ay)
	m.StepsLeft = a - 1
	az = Fn24504(m, l0)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if az == -1 {
		f = i
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+103)) = uint8(az)
	goto u
i:
	au = aE
	aa = aa + 1
	y = aF
	goto r
}
func Fn16509(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, d, ah, O, ai, z, aj, ak, P, al, am, e, an, Q, ao int32
	var R, S, ap, T, A, aq, ar, as, at, U, r, au, B, C, D, V int32
	var av, aw, n, W, ax, s, ay, az, t, aA, aB, aC, f, g, aD, o int32
	var E, aE, h, aF, p, F, aG, i, aH, aI, j, q, X, aJ, aK, u int32
	var G, aL, aM, aN int32
	var aO, H, Y, v, aP, aQ, I, aR, aS, J, k, aT, aU, aV, aW, w float64
	var l, aX, aY, aZ, a0, x, Z, aa, ab, a1 float64
	var ac, ad, K, ae, L, af, ag, y int64
	N = 0
	c = m.G0
	d = c + -64
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 2 {
		goto i
	}
	z = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 4 {
		goto j
	}
	P = 1
	m.StepsLeft = b - 1
	al = Fn717(m, z, c+-52, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		B = z
		C = 9
		D = P
		goto d
	}
k:
	e = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch an - 5 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	Q = 2
	m.StepsLeft = b - 1
	H = Fn720(m, e, Q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_ne(H, H) != 0 {
		goto n
	}
	Y = H
o:
	v = Y
	n = 0
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch W {
	case 0, 1:
		goto q
	case 2, 3, 4:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	Fn700(m, 1, 8690411, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
m:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	v = float64(0)
	n = aw
	goto p
d:
	V = 0
	m.StepsLeft = b - 1
	Fn693(m, C, D, V, V, B)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	O = 2
	m.StepsLeft = b - 1
	Fn692(m, O, O)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		B = N
		C = 1
		D = N
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	goto k
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 10 {
		goto s
	}
	T = e
	A = R
t:
	switch A {
	case 0:
		U = 8620815
		goto h
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	at = Fn688(m, A)
	a = m.M
	b = m.StepsLeft
	r = at
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn699(m, 2, 8600792, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = e
	C = 1
	D = Q
	goto d
l:
	aO = *(*float64)(unsafe.Add(a, uint32(e)))
	Y = aO
	goto o
s:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	A = ap
	goto t
h:
	r = U
	goto e
v:
	U = 8667609
	goto h
u:
	r = 8681756
	goto e
w:
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	r = as + 16
	goto e
x:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8406190, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8406210, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
c:
	if q == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn4569(m, X)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = 0
	G = c + -48
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 6 {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn752(m, l1, u, a1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = u + 1
	G = G + 8
	goto A
B:
	j = c + -48
	y = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(j))) = I
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = y
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = y
	q = 1
	goto c
r:
	if n == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn699(m, 2, 8557446, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	if n == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	s = Fn4556(m, n, 8414331, 1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ay == 5 {
		goto E
	}
	m.StepsLeft = b - 1
	aQ = Fn4726(m, s)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = aQ
F:
	m.StepsLeft = b - 1
	t = Fn4556(m, n, 8409917, 1)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto x
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aA == 5 {
		goto G
	}
	m.StepsLeft = b - 1
	aS = Fn4726(m, t)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	J = aS
H:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC != 0 {
		goto B
	}
	f = c + -48
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f))) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	q = 1
	goto c
D:
	m.StepsLeft = b - 1
	Fn699(m, 2, 8713532, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
E:
	aP = *(*float64)(unsafe.Add(a, uint32(s)))
	I = aP
	goto F
G:
	aR = *(*float64)(unsafe.Add(a, uint32(t)))
	J = aR
	goto H
C:
	switch W - 3 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	i = c + -48
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ag
	Z = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	m.StepsLeft = b - 1
	aa = Fn24458(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aa
	m.StepsLeft = b - 1
	ab = Fn24480(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(i))) = aa
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_neg(ab)
	q = 1
	goto c
J:
	h = c + -48
	L = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = L
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = L
	l = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	aF = m.G0
	p = aF - 16
	m.G0 = p
	F = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if uint32(F) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(F) {
		goto L
	}
	m.StepsLeft = b - 1
	aG = Fn24456(m, l, p)
	a = m.M
	b = m.StepsLeft
	aY = *(*float64)(unsafe.Add(a, uint32(p)))
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	a0 = Fn24481(m, aY, aZ, aG&1)
	a = m.M
	b = m.StepsLeft
	x = a0
f:
	m.G0 = p + 16
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = x
	q = 1
	goto c
I:
	g = c + -48
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = K
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g))) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = K
	k = base.F64_div(base.F64_mul(v, float64(3.141592653589793)), float64(180))
	aD = m.G0
	o = aD - 16
	m.G0 = o
	E = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if uint32(E) <= 1072243195 {
		goto M
	}
	if 2146435072 <= uint32(E) {
		goto N
	}
	m.StepsLeft = b - 1
	aE = Fn24456(m, k, o)
	a = m.M
	b = m.StepsLeft
	aU = *(*float64)(unsafe.Add(a, uint32(o)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	aW = Fn24481(m, aU, aV, aE&1)
	a = m.M
	b = m.StepsLeft
	w = aW
g:
	m.G0 = o + 16
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = w
	q = 1
	goto c
M:
	if uint32(E) < 1044381696 {
		w = k
		goto g
	}
	m.StepsLeft = b - 1
	aT = Fn24481(m, k, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	w = aT
	goto g
N:
	w = base.F64_sub(k, k)
	goto g
K:
	if uint32(F) < 1044381696 {
		x = l
		goto f
	}
	m.StepsLeft = b - 1
	aX = Fn24481(m, l, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	x = aX
	goto f
L:
	x = base.F64_sub(l, l)
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn16540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var r, f, d, g, e, cb, s, c, cc, t, u, v, cd, ce, cf, h4 int32
	var aB, cg, aC, ch, h5, aD, ci, cj, aE, ck, cl, cm, cn, co, cp, cq int32
	var cr, h6, h7, cs, ct, aF, aG, cu, aH, cv, w, x, cw, aI, aJ, cx int32
	var cy, cz, cA, cB, cC, y, z, A, cD, cE, cF, h8, aK, cG, aL, cH int32
	var h9, aM, cI, cJ, aN, cK, cL, cM, cN, cO, cP, cQ, cR, ia, ib, cS int32
	var B, C, D, cT, aO, cU, cV, cW, aP, cX, cY, cZ, c0, c1, aQ, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, ic, id, da, db, aR, aS, dc, aT, dd int32
	var E, F, de, aU, aV, df, dg, dh, di, dj, dk, G, H, I, dl, aW int32
	var dm, dn, do, aX, dp, dq, dr, ds, dt, aY, du, dv, dw, dx, dy, dz int32
	var dA, dB, ie, ig, h, o, ih, aZ, J, dC, a0, dD, dE, dF, dG, dH int32
	var a1, dI, dJ, dK, dL, dM, dN, a2, dO, a3, dP, j, k, dQ, dR, dS int32
	var dT, a4, dU, dV, dW, dX, dY, dZ, d0, d1, a5, a6, d2, K, L, N int32
	var d3, a7, d4, d5, d6, a8, d7, d8, d9, ea, a9, ba, eb, ec, ed, ee int32
	var ef, eg, eh, bb, ei, ej, ek, el, ii, em, O, P, Q, en, bc, eo int32
	var ep, eq, bd, er, es, et, eu, ev, be, ew, ex, ey, ez, eA, eB, eC int32
	var eD, ij, ik, i, p, il, bf, R, eE, bg, eF, eG, eH, eI, eJ, bh int32
	var eK, eL, eM, eN, eO, eP, bi, eQ, bj, eR, l, n, eS, eT, eU, eV int32
	var bk, eW, eX, eY, eZ, e0, e1, e2, e3, bl, bm, e4, S, T, U, e5 int32
	var bn, e6, e7, e8, bo, e9, fa, fb, fc, fd, bp, fe, ff, fg, fh, fi int32
	var fj, fk, fl, im, in, fm, V, W, X, fn, fo, fp, io, bq, fq, br int32
	var fr, ip, bs, fs, bt, bu, ft, fu, fv, fw, fx, fy, fz, fA, fB, iq int32
	var bv, fC, fD, fE, fF, Y, ir, fG, is, q, Z, fH, bw, fI, fJ, fK int32
	var bx, by, fL, fM, fN, fO, bz, bA, fP, fQ, aa, fR, ab, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, bB, bC, f0, ac, ad, ae, f1, bD, f2, f3, f4 int32
	var bE, f5, f6, f7, f8, bF, bG, f9, ga, gb, gc, gd, ge, gf, bH, gg int32
	var gh, gi, gj, bI, gk, gl, af, gm, ag, ah, gn, gp, ai, aj, ak, gq int32
	var gr, gs, it, bJ, gt, bK, gu, iu, bL, gv, bM, bN, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, iv, bO, gF, gG, gH, gI, al, iw, gJ, gK, am int32
	var an, ao, gL, gM, gN, ix, bP, gO, bQ, gP, iy, bR, gQ, gR, bS, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, iz, iA, g0, ap, aq, ar, g1, bT, g2 int32
	var g3, g4, bU, g5, g6, g7, g8, bV, bW, g9, ha, hb, hc, hd, he, hf int32
	var bX, hg, hh, hi, bY, iB, hj, hk, hl, as, hm, hn, at, au, av, ho int32
	var bZ, hp, hq, hr, b0, hs, ht, hu, hv, b1, b2, hw, hx, hy, hz, hA int32
	var hB, hC, b3, hD, hE, hF, b4, hG, aw, hH, hI, ax, ay, az, hJ, hK int32
	var hL, iC, b5, hM, b6, hN, iD, b7, hO, b8, b9, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, iE, ca, hY, hZ, iF, h0, h1, h2, aA, iG, h3 int32
	r = l3 << 2
	f = l0 + r
	d = f + r
	g = d + r
	e = g + r
	cb = 1
	s = l3 << (uint(cb) % 32)
	c = s | cb
	if l5 != 0 {
		goto g
	}
	cS = 0
	if c != 1 {
		goto h
	}
	c6 = l1
	c7 = l1
	c8 = l2
	c9 = cS
i:
	ic = *(*int32)(unsafe.Add(a, uint32(c7)))
	id = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ic - id - c9
j:
	da = 0
	if da < c {
		goto k
	}
l:
	dk = 0
	if c != 1 {
		goto m
	}
	dy = l2
	dz = d
	dA = l2
	dB = dk
n:
	ie = *(*int32)(unsafe.Add(a, uint32(dz)))
	ig = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ie - ig - dB
b:
	h = 1
	o = 31
	ih = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = int32(uint32(ih) >> (uint(h) % 32))
	J = c - h
	if J == 0 {
		a5 = l2
		a6 = aZ
		goto c
	}
	dC = J & 3
	if dC != 0 {
		goto o
	}
	a2 = l2
	dO = l2
	a3 = aZ
	dP = J
p:
	if uint32(c-2) < 3 {
		a5 = a2
		a6 = a3
		goto c
	}
	j = a2
	k = dO + 16
	dQ = a3
	dR = dP
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = 12
	dT = *(*int32)(unsafe.Add(a, uint32(k-dS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dT<<(uint(o)%32) + dQ
	a4 = 4
	dU = 8
	dV = *(*int32)(unsafe.Add(a, uint32(k-dU)))
	*(*int32)(unsafe.Add(a, uint32(j+a4))) = dV<<(uint(o)%32) | int32(uint32(dT)>>(uint(h)%32))
	dW = *(*int32)(unsafe.Add(a, uint32(k-a4)))
	*(*int32)(unsafe.Add(a, uint32(j+dU))) = dW<<(uint(o)%32) | int32(uint32(dV)>>(uint(h)%32))
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j+dS))) = dX<<(uint(o)%32) | int32(uint32(dW)>>(uint(h)%32))
	dY = 16
	dZ = j + dY
	d0 = int32(uint32(dX) >> (uint(h) % 32))
	d1 = dR - a4
	if d1 != 0 {
		j = dZ
		k = k + dY
		dQ = d0
		dR = d1
		goto q
	}
	a5 = dZ
	a6 = d0
c:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	d2 = 0
	if s != 1 {
		goto r
	}
	ef = d
	eg = d
	eh = l0
	bb = d2
s:
	ei = *(*int32)(unsafe.Add(a, uint32(eg)))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)))
	ek = ei - ej
	*(*int32)(unsafe.Add(a, uint32(ef))) = ek - bb
	el = base.B2i32(uint32(ei) < uint32(ej)) | base.B2i32(uint32(ek) < uint32(bb))
t:
	ii = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ii - el
	em = 0
	if c != 1 {
		goto u
	}
	eA = l1
	eB = l1
	eC = d
	eD = em
v:
	ij = *(*int32)(unsafe.Add(a, uint32(eB)))
	ik = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ij - ik - eD
w:
	i = 1
	p = 31
	il = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = int32(uint32(il) >> (uint(i) % 32))
	R = c - i
	if R == 0 {
		bl = l1
		bm = bf
		goto d
	}
	eE = R & 3
	if eE != 0 {
		goto x
	}
	bi = l1
	eQ = l1
	bj = bf
	eR = R
y:
	if uint32(c-2) < 3 {
		bl = bi
		bm = bj
		goto d
	}
	l = bi
	n = eQ + 16
	eS = bj
	eT = eR
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 12
	eV = *(*int32)(unsafe.Add(a, uint32(n-eU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = eV<<(uint(p)%32) + eS
	bk = 4
	eW = 8
	eX = *(*int32)(unsafe.Add(a, uint32(n-eW)))
	*(*int32)(unsafe.Add(a, uint32(l+bk))) = eX<<(uint(p)%32) | int32(uint32(eV)>>(uint(i)%32))
	eY = *(*int32)(unsafe.Add(a, uint32(n-bk)))
	*(*int32)(unsafe.Add(a, uint32(l+eW))) = eY<<(uint(p)%32) | int32(uint32(eX)>>(uint(i)%32))
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l+eU))) = eZ<<(uint(p)%32) | int32(uint32(eY)>>(uint(i)%32))
	e0 = 16
	e1 = l + e0
	e2 = int32(uint32(eZ) >> (uint(i) % 32))
	e3 = eT - bk
	if e3 != 0 {
		l = e1
		n = n + e0
		eS = e2
		eT = e3
		goto z
	}
	bl = e1
	bm = e2
d:
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	e4 = 0
	if c != 1 {
		goto A
	}
	fi = d
	fj = d
	fk = l2
	fl = e4
B:
	im = *(*int32)(unsafe.Add(a, uint32(fj)))
	in = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = im - in - fl
C:
	fm = 0
	if c != 1 {
		goto D
	}
	fx = f
	fy = f
	fz = l2
	fA = fm
E:
	fB = *(*int32)(unsafe.Add(a, uint32(fz)))
	iq = *(*int32)(unsafe.Add(a, uint32(fy)))
	bv = fB + iq
	fC = bv + fA
	*(*int32)(unsafe.Add(a, uint32(fx))) = fC
	fD = base.B2i32(uint32(bv) < uint32(fB)) | base.B2i32(uint32(fC) < uint32(bv))
F:
	fE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = fD + fE
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fF
	if uint32(fF) < uint32(fE) {
		goto G
	}
H:
	is = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l6
	q = 1
	Z = 31
	fH = l4 << 2
	bw = l2 + fH
	fI = e + fH
	fJ = fI - 4
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bx = fK << (uint(q) % 32)
	by = l4 - q
	if by == 0 {
		bB = bx
		bC = bw
		goto e
	}
	if by&1 != 0 {
		goto I
	}
	fO = fJ
	bz = bx
	bA = bw
	fP = by
J:
	if l4 == 2 {
		bB = bz
		bC = bA
		goto e
	}
	fQ = 8
	aa = fO - fQ
	fR = bz
	ab = bA - fQ
	fS = fP
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 4
	fU = *(*int32)(unsafe.Add(a, uint32(aa+fT)))
	*(*int32)(unsafe.Add(a, uint32(ab+fT))) = fR | int32(uint32(fU)>>(uint(Z)%32))
	fV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU<<(uint(q)%32) | int32(uint32(fV)>>(uint(Z)%32))
	fW = 8
	fX = ab - fW
	fY = fV << (uint(q) % 32)
	fZ = fS - 2
	if fZ != 0 {
		aa = aa - fW
		fR = fY
		ab = fX
		fS = fZ
		goto K
	}
	bB = fY
	bC = fX + 8
e:
	*(*int32)(unsafe.Add(a, uint32(bC-4))) = bB
	f0 = 0
	if l4 != 1 {
		goto L
	}
	gd = l1
	ge = l1
	gf = l2
	bH = f0
M:
	gg = *(*int32)(unsafe.Add(a, uint32(ge)))
	gh = *(*int32)(unsafe.Add(a, uint32(gf)))
	gi = gg - gh
	*(*int32)(unsafe.Add(a, uint32(gd))) = gi - bH
	gj = base.B2i32(uint32(gg) < uint32(gh)) | base.B2i32(uint32(gi) < uint32(bH))
N:
	bI = l1 + l4<<2
	gk = *(*int32)(unsafe.Add(a, uint32(bI)))
	gl = int32(uint32(fK)>>(uint(Z)%32)) + gj
	*(*int32)(unsafe.Add(a, uint32(bI))) = gk - gl
	if uint32(gk) < uint32(gl) {
		goto O
	}
P:
	ag = l1 + l3<<2
	ah = l3 + 1
	if ah < l4 {
		goto Q
	}
	gK = 0
	if l4 != 1 {
		goto R
	}
	gW = e
	gX = e
	gY = ag
	gZ = gK
S:
	iz = *(*int32)(unsafe.Add(a, uint32(gY)))
	iA = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = iz + iA + gZ
a:
	g0 = 0
	if l4 != 1 {
		goto T
	}
	hd = d
	he = d
	hf = e
	bX = g0
U:
	hg = *(*int32)(unsafe.Add(a, uint32(he)))
	hh = *(*int32)(unsafe.Add(a, uint32(hf)))
	hi = hg - hh
	*(*int32)(unsafe.Add(a, uint32(hd))) = hi - bX
	bY = base.B2i32(uint32(hg) < uint32(hh)) | base.B2i32(uint32(hi) < uint32(bX))
V:
	iB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = is
	hj = l4 << 2
	hk = d + hj
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl - bY
	if uint32(hl) < uint32(bY) {
		goto W
	}
X:
	hn = 0
	if l3 != 1 {
		goto Y
	}
	hA = f
	hB = f
	hC = l1
	b3 = hn
Z:
	hD = *(*int32)(unsafe.Add(a, uint32(hB)))
	hE = *(*int32)(unsafe.Add(a, uint32(hC)))
	hF = hD - hE
	*(*int32)(unsafe.Add(a, uint32(hA))) = hF - b3
	b4 = base.B2i32(uint32(hD) < uint32(hE)) | base.B2i32(uint32(hF) < uint32(b3))
aa:
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hG - b4
	if uint32(hG) < uint32(b4) {
		goto ab
	}
ac:
	hI = 0
	if l3 != 1 {
		goto ad
	}
	hT = g
	hU = g
	hV = l1
	hW = hI
ae:
	hX = *(*int32)(unsafe.Add(a, uint32(hV)))
	iE = *(*int32)(unsafe.Add(a, uint32(hU)))
	ca = hX + iE
	hY = ca + hW
	*(*int32)(unsafe.Add(a, uint32(hT))) = hY
	hZ = base.B2i32(uint32(ca) < uint32(hX)) | base.B2i32(uint32(hY) < uint32(ca))
af:
	iF = *(*int32)(unsafe.Add(a, uint32(e)))
	h0 = hZ + iF
	h1 = h0 + iB
	*(*int32)(unsafe.Add(a, uint32(e))) = h1
	if uint32(h1) < uint32(h0) {
		goto ag
	}
f:
	m.StepsLeft = b
	return
g:
	cc = 0
	if c != 1 {
		goto ah
	}
	co = l1
	cp = l1
	cq = l2
	cr = cc
ai:
	h6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = h6 + h7 + cr
aj:
	cs = 0
	if cs < c {
		goto ak
	}
al:
	cC = 0
	if c != 1 {
		goto am
	}
	cO = l2
	cP = d
	cQ = l2
	cR = cC
an:
	ia = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ib = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ia + ib + cR
ao:
	goto b
ah:
	t = l1
	u = l1
	v = l2
	cd = c & -2
	ce = cc
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = cf + h4
	cg = ce + aB
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	aC = 4
	ch = *(*int32)(unsafe.Add(a, uint32(v+aC)))
	h5 = *(*int32)(unsafe.Add(a, uint32(u+aC)))
	aD = ch + h5
	ci = aD + (base.B2i32(uint32(aB) < uint32(cf)) | base.B2i32(uint32(cg) < uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(t+aC))) = ci
	cj = base.B2i32(uint32(aD) < uint32(ch)) | base.B2i32(uint32(ci) < uint32(aD))
	aE = 8
	ck = t + aE
	cl = v + aE
	cm = u + aE
	cn = cd - 2
	if cn != 0 {
		t = ck
		u = cm
		v = cl
		cd = cn
		ce = cj
		goto ap
	}
	if c&1 == 0 {
		goto aj
	}
	co = ck
	cp = cm
	cq = cl
	cr = cj
	goto ai
ak:
	ct = 21845
	aF = l1
	aG = l1
	cu = c
	aH = cs
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = 16
	x = int32(uint32(cv)>>(uint(w)%32)) * ct
	cw = 65535
	aI = cv & cw * ct
	aJ = x + aI + int32(uint32(aI)>>(uint(w)%32))
	cx = aJ<<(uint(w)%32) | aI&cw
	cy = aH - cx
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy
	if uint32(aJ) < uint32(x) {
		goto ar
	}
	cz = x
as:
	cA = 4
	cB = cu - 1
	if cB != 0 {
		aF = aF + cA
		aG = aG + cA
		cu = cB
		aH = cy - (int32(uint32(aJ)>>(uint(w)%32)) + cz) - base.B2i32(uint32(aH) < uint32(cx))
		goto aq
	}
	goto al
ar:
	cz = x + 65536
	goto as
am:
	y = l2
	z = d
	A = l2
	cD = c & -2
	cE = cC
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	h8 = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = cF + h8
	cG = cE + aK
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	aL = 4
	cH = *(*int32)(unsafe.Add(a, uint32(A+aL)))
	h9 = *(*int32)(unsafe.Add(a, uint32(z+aL)))
	aM = cH + h9
	cI = aM + (base.B2i32(uint32(aK) < uint32(cF)) | base.B2i32(uint32(cG) < uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(y+aL))) = cI
	cJ = base.B2i32(uint32(aM) < uint32(cH)) | base.B2i32(uint32(cI) < uint32(aM))
	aN = 8
	cK = y + aN
	cL = A + aN
	cM = z + aN
	cN = cD - 2
	if cN != 0 {
		y = cK
		z = cM
		A = cL
		cD = cN
		cE = cJ
		goto at
	}
	if c&1 == 0 {
		goto ao
	}
	cO = cK
	cP = cM
	cQ = cL
	cR = cJ
	goto an
h:
	B = l1
	C = l1
	D = l2
	cT = c & -2
	aO = cS
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	cW = cU - cV
	*(*int32)(unsafe.Add(a, uint32(B))) = cW - aO
	aP = 4
	cX = *(*int32)(unsafe.Add(a, uint32(C+aP)))
	cY = *(*int32)(unsafe.Add(a, uint32(D+aP)))
	cZ = cX - cY
	c0 = base.B2i32(uint32(cU) < uint32(cV)) | base.B2i32(uint32(cW) < uint32(aO))
	*(*int32)(unsafe.Add(a, uint32(B+aP))) = cZ - c0
	c1 = base.B2i32(uint32(cX) < uint32(cY)) | base.B2i32(uint32(cZ) < uint32(c0))
	aQ = 8
	c2 = B + aQ
	c3 = D + aQ
	c4 = C + aQ
	c5 = cT - 2
	if c5 != 0 {
		B = c2
		C = c4
		D = c3
		cT = c5
		aO = c1
		goto au
	}
	if c&1 == 0 {
		goto j
	}
	c6 = c2
	c7 = c4
	c8 = c3
	c9 = c1
	goto i
k:
	db = 21845
	aR = l1
	aS = l1
	dc = c
	aT = da
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aS)))
	E = 16
	F = int32(uint32(dd)>>(uint(E)%32)) * db
	de = 65535
	aU = dd & de * db
	aV = F + aU + int32(uint32(aU)>>(uint(E)%32))
	df = aV<<(uint(E)%32) | aU&de
	dg = aT - df
	*(*int32)(unsafe.Add(a, uint32(aR))) = dg
	if uint32(aV) < uint32(F) {
		goto aw
	}
	dh = F
ax:
	di = 4
	dj = dc - 1
	if dj != 0 {
		aR = aR + di
		aS = aS + di
		dc = dj
		aT = dg - (int32(uint32(aV)>>(uint(E)%32)) + dh) - base.B2i32(uint32(aT) < uint32(df))
		goto av
	}
	goto l
aw:
	dh = F + 65536
	goto ax
m:
	G = l2
	H = d
	I = l2
	dl = c & -2
	aW = dk
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(H)))
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	do = dm - dn
	*(*int32)(unsafe.Add(a, uint32(G))) = do - aW
	aX = 4
	dp = *(*int32)(unsafe.Add(a, uint32(H+aX)))
	dq = *(*int32)(unsafe.Add(a, uint32(I+aX)))
	dr = dp - dq
	ds = base.B2i32(uint32(dm) < uint32(dn)) | base.B2i32(uint32(do) < uint32(aW))
	*(*int32)(unsafe.Add(a, uint32(G+aX))) = dr - ds
	dt = base.B2i32(uint32(dp) < uint32(dq)) | base.B2i32(uint32(dr) < uint32(ds))
	aY = 8
	du = G + aY
	dv = I + aY
	dw = H + aY
	dx = dl - 2
	if dx != 0 {
		G = du
		H = dw
		I = dv
		dl = dx
		aW = dt
		goto ay
	}
	if c&1 == 0 {
		goto b
	}
	dy = du
	dz = dw
	dA = dv
	dB = dt
	goto n
o:
	a0 = l2
	dD = l2
	dE = dC
	dF = aZ
	dG = J
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 4
	a1 = dD + dH
	dI = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dF + dI<<(uint(o)%32)
	dJ = 1
	dK = dG - dJ
	dL = a0 + dH
	dM = int32(uint32(dI) >> (uint(h) % 32))
	dN = dE - dJ
	if dN != 0 {
		a0 = dL
		dD = a1
		dE = dN
		dF = dM
		dG = dK
		goto az
	}
	a2 = dL
	dO = a1
	a3 = dM
	dP = dK
	goto p
r:
	K = d
	L = d
	N = l0
	d3 = s & -2
	a7 = d2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	d6 = d4 - d5
	*(*int32)(unsafe.Add(a, uint32(K))) = d6 - a7
	a8 = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(L+a8)))
	d8 = *(*int32)(unsafe.Add(a, uint32(N+a8)))
	d9 = d7 - d8
	ea = base.B2i32(uint32(d4) < uint32(d5)) | base.B2i32(uint32(d6) < uint32(a7))
	*(*int32)(unsafe.Add(a, uint32(K+a8))) = d9 - ea
	a9 = base.B2i32(uint32(d7) < uint32(d8)) | base.B2i32(uint32(d9) < uint32(ea))
	ba = 8
	eb = K + ba
	ec = N + ba
	ed = L + ba
	ee = d3 - 2
	if ee != 0 {
		K = eb
		L = ed
		N = ec
		d3 = ee
		a7 = a9
		goto aA
	}
	if s&1 == 0 {
		el = a9
		goto t
	}
	ef = eb
	eg = ed
	eh = ec
	bb = a9
	goto s
u:
	O = l1
	P = l1
	Q = d
	en = c & -2
	bc = em
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	eq = eo - ep
	*(*int32)(unsafe.Add(a, uint32(O))) = eq - bc
	bd = 4
	er = *(*int32)(unsafe.Add(a, uint32(P+bd)))
	es = *(*int32)(unsafe.Add(a, uint32(Q+bd)))
	et = er - es
	eu = base.B2i32(uint32(eo) < uint32(ep)) | base.B2i32(uint32(eq) < uint32(bc))
	*(*int32)(unsafe.Add(a, uint32(O+bd))) = et - eu
	ev = base.B2i32(uint32(er) < uint32(es)) | base.B2i32(uint32(et) < uint32(eu))
	be = 8
	ew = O + be
	ex = Q + be
	ey = P + be
	ez = en - 2
	if ez != 0 {
		O = ew
		P = ey
		Q = ex
		en = ez
		bc = ev
		goto aB
	}
	if c&1 == 0 {
		goto w
	}
	eA = ew
	eB = ey
	eC = ex
	eD = ev
	goto v
x:
	bg = l1
	eF = l1
	eG = eE
	eH = bf
	eI = R
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 4
	bh = eF + eJ
	eK = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = eH + eK<<(uint(p)%32)
	eL = 1
	eM = eI - eL
	eN = bg + eJ
	eO = int32(uint32(eK) >> (uint(i) % 32))
	eP = eG - eL
	if eP != 0 {
		bg = eN
		eF = bh
		eG = eP
		eH = eO
		eI = eM
		goto aC
	}
	bi = eN
	eQ = bh
	bj = eO
	eR = eM
	goto y
A:
	S = d
	T = d
	U = l2
	e5 = c & -2
	bn = e4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	e7 = *(*int32)(unsafe.Add(a, uint32(U)))
	e8 = e6 - e7
	*(*int32)(unsafe.Add(a, uint32(S))) = e8 - bn
	bo = 4
	e9 = *(*int32)(unsafe.Add(a, uint32(T+bo)))
	fa = *(*int32)(unsafe.Add(a, uint32(U+bo)))
	fb = e9 - fa
	fc = base.B2i32(uint32(e6) < uint32(e7)) | base.B2i32(uint32(e8) < uint32(bn))
	*(*int32)(unsafe.Add(a, uint32(S+bo))) = fb - fc
	fd = base.B2i32(uint32(e9) < uint32(fa)) | base.B2i32(uint32(fb) < uint32(fc))
	bp = 8
	fe = S + bp
	ff = U + bp
	fg = T + bp
	fh = e5 - 2
	if fh != 0 {
		S = fe
		T = fg
		U = ff
		e5 = fh
		bn = fd
		goto aD
	}
	if c&1 == 0 {
		goto C
	}
	fi = fe
	fj = fg
	fk = ff
	fl = fd
	goto B
D:
	V = f
	W = f
	X = l2
	fn = c & -2
	fo = fm
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(X)))
	io = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = fp + io
	fq = fo + bq
	*(*int32)(unsafe.Add(a, uint32(V))) = fq
	br = 4
	fr = *(*int32)(unsafe.Add(a, uint32(X+br)))
	ip = *(*int32)(unsafe.Add(a, uint32(W+br)))
	bs = fr + ip
	fs = bs + (base.B2i32(uint32(bq) < uint32(fp)) | base.B2i32(uint32(fq) < uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(V+br))) = fs
	bt = base.B2i32(uint32(bs) < uint32(fr)) | base.B2i32(uint32(fs) < uint32(bs))
	bu = 8
	ft = V + bu
	fu = X + bu
	fv = W + bu
	fw = fn - 2
	if fw != 0 {
		V = ft
		W = fv
		X = fu
		fn = fw
		fo = bt
		goto aE
	}
	if c&1 == 0 {
		fD = bt
		goto F
	}
	fx = ft
	fy = fv
	fz = fu
	fA = bt
	goto E
G:
	Y = l3*12 + l0 + 8
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = *(*int32)(unsafe.Add(a, uint32(Y)))
	fG = ir + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fG
	if fG == 0 {
		Y = Y + 4
		goto aF
	}
	goto H
I:
	fL = bw - 4
	fM = fI - 8
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bx | int32(uint32(fN)>>(uint(Z)%32))
	fO = fM
	bz = fN << (uint(q) % 32)
	bA = fL
	fP = l4 - 2
	goto J
L:
	ac = l1
	ad = l1
	ae = l2
	f1 = l4 & -2
	bD = f0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	f4 = f2 - f3
	*(*int32)(unsafe.Add(a, uint32(ac))) = f4 - bD
	bE = 4
	f5 = *(*int32)(unsafe.Add(a, uint32(ad+bE)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ae+bE)))
	f7 = f5 - f6
	f8 = base.B2i32(uint32(f2) < uint32(f3)) | base.B2i32(uint32(f4) < uint32(bD))
	*(*int32)(unsafe.Add(a, uint32(ac+bE))) = f7 - f8
	bF = base.B2i32(uint32(f5) < uint32(f6)) | base.B2i32(uint32(f7) < uint32(f8))
	bG = 8
	f9 = ac + bG
	ga = ae + bG
	gb = ad + bG
	gc = f1 - 2
	if gc != 0 {
		ac = f9
		ad = gb
		ae = ga
		f1 = gc
		bD = bF
		goto aG
	}
	if l4&1 == 0 {
		gj = bF
		goto N
	}
	gd = f9
	ge = gb
	gf = ga
	bH = bF
	goto M
O:
	af = bI + 4
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = gm - 1
	if gm == 0 {
		af = af + 4
		goto aH
	}
	goto P
Q:
	gn = g + c<<2
	gp = 0
	if ah != 1 {
		goto aI
	}
	gA = e
	gB = e
	gC = ag
	gD = gp
aJ:
	gE = *(*int32)(unsafe.Add(a, uint32(gC)))
	iv = *(*int32)(unsafe.Add(a, uint32(gB)))
	bO = gE + iv
	gF = bO + gD
	*(*int32)(unsafe.Add(a, uint32(gA))) = gF
	gG = base.B2i32(uint32(bO) < uint32(gE)) | base.B2i32(uint32(gF) < uint32(bO))
aK:
	gH = *(*int32)(unsafe.Add(a, uint32(gn)))
	gI = gG + gH
	*(*int32)(unsafe.Add(a, uint32(gn))) = gI
	if uint32(gH) <= uint32(gI) {
		goto a
	}
	al = l3*20 + l0 + 8
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = *(*int32)(unsafe.Add(a, uint32(al)))
	gJ = iw + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = gJ
	if gJ == 0 {
		al = al + 4
		goto aL
	}
	goto a
aI:
	ai = e
	aj = e
	ak = ag
	gq = ah & -2
	gr = gp
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ak)))
	it = *(*int32)(unsafe.Add(a, uint32(aj)))
	bJ = gs + it
	gt = gr + bJ
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	bK = 4
	gu = *(*int32)(unsafe.Add(a, uint32(ak+bK)))
	iu = *(*int32)(unsafe.Add(a, uint32(aj+bK)))
	bL = gu + iu
	gv = bL + (base.B2i32(uint32(bJ) < uint32(gs)) | base.B2i32(uint32(gt) < uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(ai+bK))) = gv
	bM = base.B2i32(uint32(bL) < uint32(gu)) | base.B2i32(uint32(gv) < uint32(bL))
	bN = 8
	gw = ai + bN
	gx = ak + bN
	gy = aj + bN
	gz = gq - 2
	if gz != 0 {
		ai = gw
		aj = gy
		ak = gx
		gq = gz
		gr = bM
		goto aM
	}
	if ah&1 == 0 {
		gG = bM
		goto aK
	}
	gA = gw
	gB = gy
	gC = gx
	gD = bM
	goto aJ
R:
	am = e
	an = e
	ao = ag
	gL = l4 & -2
	gM = gK
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ao)))
	ix = *(*int32)(unsafe.Add(a, uint32(an)))
	bP = gN + ix
	gO = gM + bP
	*(*int32)(unsafe.Add(a, uint32(am))) = gO
	bQ = 4
	gP = *(*int32)(unsafe.Add(a, uint32(ao+bQ)))
	iy = *(*int32)(unsafe.Add(a, uint32(an+bQ)))
	bR = gP + iy
	gQ = bR + (base.B2i32(uint32(bP) < uint32(gN)) | base.B2i32(uint32(gO) < uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(am+bQ))) = gQ
	gR = base.B2i32(uint32(bR) < uint32(gP)) | base.B2i32(uint32(gQ) < uint32(bR))
	bS = 8
	gS = am + bS
	gT = ao + bS
	gU = an + bS
	gV = gL - 2
	if gV != 0 {
		am = gS
		an = gU
		ao = gT
		gL = gV
		gM = gR
		goto aN
	}
	if l4&1 == 0 {
		goto a
	}
	gW = gS
	gX = gU
	gY = gT
	gZ = gR
	goto S
T:
	ap = d
	aq = d
	ar = e
	g1 = l4 & -2
	bT = g0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	g4 = g2 - g3
	*(*int32)(unsafe.Add(a, uint32(ap))) = g4 - bT
	bU = 4
	g5 = *(*int32)(unsafe.Add(a, uint32(aq+bU)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ar+bU)))
	g7 = g5 - g6
	g8 = base.B2i32(uint32(g2) < uint32(g3)) | base.B2i32(uint32(g4) < uint32(bT))
	*(*int32)(unsafe.Add(a, uint32(ap+bU))) = g7 - g8
	bV = base.B2i32(uint32(g5) < uint32(g6)) | base.B2i32(uint32(g7) < uint32(g8))
	bW = 8
	g9 = ap + bW
	ha = ar + bW
	hb = aq + bW
	hc = g1 - 2
	if hc != 0 {
		ap = g9
		aq = hb
		ar = ha
		g1 = hc
		bT = bV
		goto aO
	}
	if l4&1 == 0 {
		bY = bV
		goto V
	}
	hd = g9
	he = hb
	hf = ha
	bX = bV
	goto U
W:
	as = l3<<3 + hj + l0 + 4
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = hm - 1
	if hm == 0 {
		as = as + 4
		goto aP
	}
	goto X
Y:
	at = f
	au = f
	av = l1
	ho = l3 & -2
	bZ = hn
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	hq = *(*int32)(unsafe.Add(a, uint32(av)))
	hr = hp - hq
	*(*int32)(unsafe.Add(a, uint32(at))) = hr - bZ
	b0 = 4
	hs = *(*int32)(unsafe.Add(a, uint32(au+b0)))
	ht = *(*int32)(unsafe.Add(a, uint32(av+b0)))
	hu = hs - ht
	hv = base.B2i32(uint32(hp) < uint32(hq)) | base.B2i32(uint32(hr) < uint32(bZ))
	*(*int32)(unsafe.Add(a, uint32(at+b0))) = hu - hv
	b1 = base.B2i32(uint32(hs) < uint32(ht)) | base.B2i32(uint32(hu) < uint32(hv))
	b2 = 8
	hw = at + b2
	hx = av + b2
	hy = au + b2
	hz = ho - 2
	if hz != 0 {
		at = hw
		au = hy
		av = hx
		ho = hz
		bZ = b1
		goto aQ
	}
	if l3&1 == 0 {
		b4 = b1
		goto aa
	}
	hA = hw
	hB = hy
	hC = hx
	b3 = b1
	goto Z
ab:
	aw = l3<<3 + l0 + 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = hH - 1
	if hH == 0 {
		aw = aw + 4
		goto aR
	}
	goto ac
ad:
	ax = g
	ay = g
	az = l1
	hJ = l3 & -2
	hK = hI
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(az)))
	iC = *(*int32)(unsafe.Add(a, uint32(ay)))
	b5 = hL + iC
	hM = hK + b5
	*(*int32)(unsafe.Add(a, uint32(ax))) = hM
	b6 = 4
	hN = *(*int32)(unsafe.Add(a, uint32(az+b6)))
	iD = *(*int32)(unsafe.Add(a, uint32(ay+b6)))
	b7 = hN + iD
	hO = b7 + (base.B2i32(uint32(b5) < uint32(hL)) | base.B2i32(uint32(hM) < uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ax+b6))) = hO
	b8 = base.B2i32(uint32(b7) < uint32(hN)) | base.B2i32(uint32(hO) < uint32(b7))
	b9 = 8
	hP = ax + b9
	hQ = az + b9
	hR = ay + b9
	hS = hJ - 2
	if hS != 0 {
		ax = hP
		ay = hR
		az = hQ
		hJ = hS
		hK = b8
		goto aS
	}
	if l3&1 == 0 {
		hZ = b8
		goto af
	}
	hT = hP
	hU = hR
	hV = hQ
	hW = b8
	goto ae
ag:
	h2 = 4
	aA = l3<<(uint(h2)%32) + l0 + h2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aA)))
	h3 = iG + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h3
	if h3 == 0 {
		aA = aA + 4
		goto aT
	}
	goto f
	goto f
}
func Fn16966(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, B, f, C, D, E, aS, aT, aU, aV, aW, g, F, G, aX, H int32
	var j, I, J, K, h, k, u, aY, L, l, N, v, O, aZ, n, P int32
	var Q, w, R, S, a0, o, x, p, q, a1, T, r, U int32
	var a2, a3, a4, i, V, a5, a6, a7, c, d, W, X, s, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, a8, ak, al, a9, ba, am, bb int64
	var bc, y, an, ao, ap, aq, ar, as, bd, be, at, au, av, aw, t, ax int64
	var bf, bg, ay, bh, bi, az, bj, aA, aB, bk, bl, aC, bm, bn, aD, bo int64
	var aE, bp, bq, aF, br, bs, aG, bt, z, aH, aI, aJ, bu, bv, aK, bw int64
	var bx, aL, by, A, aM, bz, bA, aN, bB, bC, aO, bD, aP, aQ, e int64
	aR = m.G0
	B = 16
	f = aR - B
	m.G0 = f
	if uint32(l1) <= uint32(B) {
		if 9 <= uint32(l1) {
			a2 = *(*int64)(unsafe.Add(a, uint32(l0+l1-8)))
			a3 = *(*int64)(unsafe.Add(a, uint32(l3)+48))
			a4 = *(*int64)(unsafe.Add(a, uint32(l3)+40))
			i = a2 ^ (a3 ^ a4 - l2)
			V = 0
			a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
			a6 = *(*int64)(unsafe.Add(a, uint32(l3)+32))
			a7 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
			c = a5 ^ (a6 ^ a7 + l2)
			d = 32
			W = int64(uint64(c) >> (uint(d) % 64))
			X = int64(uint64(i) >> (uint(d) % 64))
			s = 4294967295
			Y = c & s
			Z = i & s
			aa = Y * Z
			ab = int64(uint64(aa)>>(uint(d)%64)) + Y*X
			ac = Z*W + ab&s
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = i*V + V*c + W*X + int64(uint64(ab)>>(uint(d)%64)) + int64(uint64(ac)>>(uint(d)%64))
			*(*int64)(unsafe.Add(a, uint32(f))) = aa&s | ac<<(uint(d)%64)
			ad = 56
			ae = 65280
			af = 40
			ag = 16711680
			ah = 24
			ai = 4278190080
			aj = 8
			a8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
			ak = base.I64_extend_i32_u(l1) + (c<<(uint(ad)%64) | c&ae<<(uint(af)%64) | (c&ag<<(uint(ah)%64) | c&ai<<(uint(aj)%64)) | (int64(uint64(c)>>(uint(aj)%64))&ai | int64(uint64(c)>>(uint(ah)%64))&ag | (int64(uint64(c)>>(uint(af)%64))&ae | int64(uint64(c)>>(uint(ad)%64))))) + i + (a8 ^ c*i)
			al = (int64(uint64(ak)>>37) ^ ak) * 1609587791953885689
			e = int64(uint64(al)>>32) ^ al
		} else {
			if 4 <= uint32(l1) {
				a9 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
				ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
				C = base.I32_wrap_i64(l2)
				D = 16711935
				am = 32
				bb = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1-4))))
				bc = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
				y = a9 ^ ba - (base.I64_extend_i32_u(base.I32_rotr(C&D, int32(8))|base.I32_rotr(C, int32(24))&D)<<(uint(am)%64) ^ l2) ^ (bb | bc<<(uint(am)%64))
				an = -6939452855193903323
				ao = (base.I64_rotl(y, int64(49)) ^ base.I64_rotl(y, int64(24)) ^ y) * an
				ap = (base.I64_extend_i32_u(l1) + int64(uint64(ao)>>35) ^ ao) * an
				e = int64(uint64(ap)>>28) ^ ap
			} else {
				if l1 != 0 {
					E = 1
					aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-E))))
					aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>(uint(E)%32))))))
					aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
					aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
					aW = *(*int32)(unsafe.Add(a, uint32(l3)))
					aq = base.I64_extend_i32_u(aS|(aT<<24|aU<<16)|l1<<8) ^ (l2 + base.I64_extend_i32_u(aV^aW))
					ar = (int64(uint64(aq)>>33) ^ aq) * -4417276706812531889
					as = (int64(uint64(ar)>>29) ^ ar) * 1609587929392839161
					e = int64(uint64(as)>>32) ^ as
				} else {
					bd = *(*int64)(unsafe.Add(a, uint32(l3)+56))
					be = *(*int64)(unsafe.Add(a, uint32(l3)+64))
					at = bd ^ be ^ l2
					au = (int64(uint64(at)>>33) ^ at) * -4417276706812531889
					av = (int64(uint64(au)>>29) ^ au) * 1609587929392839161
					e = int64(uint64(av)>>32) ^ av
				}
			}
		}
	} else {
		aw = base.I64_extend_i32_u(l1) * -7046029288634856825
		if 129 <= uint32(l1) {
			t = aw
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g == 128 {
					break
				}
				F = l0 + g
				G = l3 + g
				ax = 0
				aX = m.G0
				H = 16
				j = aX - H
				m.G0 = j
				bf = *(*int64)(unsafe.Add(a, uint32(F)+8))
				bg = *(*int64)(unsafe.Add(a, uint32(G)+8))
				ay = bf ^ (bg - l2)
				bh = *(*int64)(unsafe.Add(a, uint32(F)))
				bi = *(*int64)(unsafe.Add(a, uint32(G)))
				az = bh ^ (bi + l2)
				m.StepsLeft = b - 1
				Fn24587(m, j, ay, ax, az, ax)
				a = m.M
				b = m.StepsLeft
				bj = *(*int64)(unsafe.Add(a, uint32(j)+8))
				m.G0 = j + H
				t = bj ^ az*ay + t
				g = g + 16
				continue
				break
			}
			aI = (int64(uint64(t)>>37) ^ t) * 1609587791953885689
			w = 16
			R = l0 + l1 - w
			S = l3 + 119
			aJ = 0
			a0 = m.G0
			o = a0 - w
			m.G0 = o
			bu = *(*int64)(unsafe.Add(a, uint32(R)+8))
			bv = *(*int64)(unsafe.Add(a, uint32(S)+8))
			aK = bu ^ (bv - l2)
			bw = *(*int64)(unsafe.Add(a, uint32(R)))
			bx = *(*int64)(unsafe.Add(a, uint32(S)))
			aL = bw ^ (bx + l2)
			m.StepsLeft = b - 1
			Fn24587(m, o, aK, aJ, aL, aJ)
			a = m.M
			b = m.StepsLeft
			by = *(*int64)(unsafe.Add(a, uint32(o)+8))
			m.G0 = o + w
			A = by ^ aL*aK
			x = int32(uint32(l1)>>4) - 8
			p = l0 + 128
			q = l3 + 3
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if x != 0 {
					aM = 0
					a1 = m.G0
					T = 16
					r = a1 - T
					m.G0 = r
					bz = *(*int64)(unsafe.Add(a, uint32(p)+8))
					bA = *(*int64)(unsafe.Add(a, uint32(q)+8))
					aN = bz ^ (bA - l2)
					bB = *(*int64)(unsafe.Add(a, uint32(p)))
					bC = *(*int64)(unsafe.Add(a, uint32(q)))
					aO = bB ^ (bC + l2)
					m.StepsLeft = b - 1
					Fn24587(m, r, aN, aM, aO, aM)
					a = m.M
					b = m.StepsLeft
					bD = *(*int64)(unsafe.Add(a, uint32(r)+8))
					m.G0 = r + T
					U = 16
					A = bD ^ aO*aN + A
					x = x - 1
					p = p + U
					q = q + U
					continue
				}
				break
				break
			}
			aP = A + (int64(uint64(aI)>>32) ^ aI)
			aQ = (int64(uint64(aP)>>37) ^ aP) * 1609587791953885689
			e = int64(uint64(aQ)>>32) ^ aQ
		} else {
			I = 1
			J = l1 - I
			K = int32(uint32(J)>>(uint(I)%32)) & 2147483632
			aA = aw
			h = l3 + J&-32
			k = l0 + K
			u = K ^ -16
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aB = 0
				aY = m.G0
				L = 16
				l = aY - L
				m.G0 = l
				bk = *(*int64)(unsafe.Add(a, uint32(k)+8))
				bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
				aC = bk ^ (bl - l2)
				bm = *(*int64)(unsafe.Add(a, uint32(k)))
				bn = *(*int64)(unsafe.Add(a, uint32(h)))
				aD = bm ^ (bn + l2)
				m.StepsLeft = b - 1
				Fn24587(m, l, aC, aB, aD, aB)
				a = m.M
				b = m.StepsLeft
				bo = *(*int64)(unsafe.Add(a, uint32(l)+8))
				m.G0 = l + L
				N = u + (l0 + l1)
				v = 16
				O = h + v
				aE = 0
				aZ = m.G0
				n = aZ - v
				m.G0 = n
				bp = *(*int64)(unsafe.Add(a, uint32(N)+8))
				bq = *(*int64)(unsafe.Add(a, uint32(O)+8))
				aF = bp ^ (bq - l2)
				br = *(*int64)(unsafe.Add(a, uint32(N)))
				bs = *(*int64)(unsafe.Add(a, uint32(O)))
				aG = br ^ (bs + l2)
				m.StepsLeft = b - 1
				Fn24587(m, n, aF, aE, aG, aE)
				a = m.M
				b = m.StepsLeft
				bt = *(*int64)(unsafe.Add(a, uint32(n)+8))
				m.G0 = n + v
				z = bo ^ aD*aC + aA + (bt ^ aG*aF)
				P = 16
				Q = u + P
				if Q != 0 {
					aA = z
					h = h - 32
					k = k - P
					u = Q
					continue
				}
				break
				break
			}
			aH = (int64(uint64(z)>>37) ^ z) * 1609587791953885689
			e = int64(uint64(aH)>>32) ^ aH
		}
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn17488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dN, b, aY, bS, aZ, a0, a1, ab, bT, a2, a3, a4, bU, a5, a6, a7 int32
	var ac, bV, a8, a9, bW, x, ba, bX, bY, bZ, bb, bc, b0, b1, ad, ae int32
	var bd, af, be, bf, b2, y, ag, ah, z, dO, b3, b4, b5, b6, o, b7 int32
	var bg, b8, b9, dP, ca, A, cb, ai, cc, aj, ak, bh, al, bi, bj, cd int32
	var B, am, an, C, dQ, ce, cf, cg, ch, p, ci, bk, cj, ck, dR, cl int32
	var D, cm, ao, bl, bm, cn, co, ap, aq, bn, ar, bo, bp, cp, E, as int32
	var at, F, dS, cq, cr, cs, ct, q, cu, bq, cv, cw, dT, cx, G, cy int32
	var au, br, av, aw, bs, ax, bt, bu, cz, H, ay, az, I, dU, cA, cB int32
	var cC, cD, r, cE, bv, cF, cG, dV, cH, J, cI, aA, cJ, cK, e, dW int32
	var f, dX, dY, dZ, cL, cM, cN, d0, g, d1, d2, d3, d4, d5, d6, d7 int32
	var bw, cO, bx, by, cP, cQ, aB, aC, bz, aD, bA, bB, cR, K, aE, aF int32
	var L, d8, cS, cT, cU, cV, s, cW, bC, cX, cY, d9, cZ, N, c0, aG int32
	var bD, aH, aI, bE, aJ, bF, bG, c1, O, aK, aL, P, ea, c2, c3, c4 int32
	var c5, t, c6, bH, c7, c8, eb, c9, Q, da, aM, db, dc, h, ec, i int32
	var ed, ee, ef, dd, de, df, eg, u, eh, ei, R, aN, bI, aO, bJ, bK int32
	var dg, S, aP, aQ, T, ej, dh, di, dj, dk, v, dl, bL, dm, dn, ek int32
	var do, U, dp, aR, dq, dr, j, el, k, em, en, eo, ds, dt, du, ep int32
	var V, bM, dv, aS, aT, bN, aU, bO, bP, dw, W, aV, aW, X, eq, dx int32
	var dy, dz, dA, w, dB, bQ, dC, dD, er, dE, Y, dF, aX, dG, dH, l int32
	var es, n, et, eu, ev, dI, dJ, dK, ew, Z, d, ex, ey int32
	var ez, bR, dL, aa, dM int64
	_ = ex
	dN = m.G0
	b = dN - 16
	m.G0 = b
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if base.B2i32(aY == 0)|base.B2i32(aY != bS) != 0 {
		a2 = aY
		a3 = bS
		goto O
	}
	aZ = l1 + 1
	a0 = 8746652
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if ab == 0 {
		a2 = ab
		a3 = a1
		goto O
	}
	bT = 1
	if ab == a1 {
		aZ = aZ + bT
		a0 = a0 + bT
		goto ad
	}
	a2 = ab
	a3 = a1
O:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if base.B2i32(a4 == 0)|base.B2i32(a4 != bU) != 0 {
		a8 = a4
		a9 = bU
		goto P
	}
	a5 = l2 + 1
	a6 = 8389558
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if ac == 0 {
		a8 = ac
		a9 = a7
		goto P
	}
	bV = 1
	if ac == a7 {
		a5 = a5 + bV
		a6 = a6 + bV
		goto ae
	}
	a8 = ac
	a9 = a7
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ez
	if a2-a3 != 0 {
		goto af
	}
	x = 9076941
ag:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bX = ba - 97
	if 25 < uint32(bX) {
		goto p
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bY == 0 {
		goto p
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l0+bX<<3)+56))
	if bR == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW + base.I32_wrap_i64(bR)
	bZ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(bR)>>59)) - bZ
	bb = x + bZ
	bc = bY
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if b0 != 0 {
		goto ai
	}
	cc = (bc | 128) & 255
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		goto aj
	}
	ak = aj + 1
	bh = int32(uint32(cc)>>23)&256 + cc
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bi {
		goto ak
	}
	if 16 <= uint32(al) {
		goto al
	}
	cj = al
	ck = ak
am:
	m.StepsLeft = c - 1
	dR = Fn17469(m, b, ck, cj, bh)
	a = m.M
	c = m.StepsLeft
	ao = dR
q:
	switch ao - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto b
	default:
	}
k:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1 + base.I32_wrap_i64(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(dL)>>59)) - 2
	aa = 0
S:
	if a8-a9 != 0 {
		goto an
	}
	bw = 9076941
ao:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if cO != 0 {
		goto ap
	}
	bD = 42
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == 0 {
		goto ar
	}
	aI = aH + 1
	bE = int32(uint32(bD)>>23)&256 + bD
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bF {
		goto as
	}
	if 16 <= uint32(aJ) {
		goto at
	}
	c7 = aJ
	c8 = aI
au:
	m.StepsLeft = c - 1
	eb = Fn17469(m, b, c8, c7, bE)
	a = m.M
	c = m.StepsLeft
	aM = eb
r:
	switch aM - 1 {
	case 0:
		goto b
	case 1:
		goto av
	case 2:
		d = 1
		goto a
	default:
	}
T:
	if aa == 0 {
		goto aw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = ei + base.I32_wrap_i64(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(aa)>>59)) - 2
	if R == 0 {
		goto ax
	}
	aN = R + 1
	bI = 42
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bJ {
		goto ay
	}
	if 16 <= uint32(aO) {
		goto az
	}
	dm = aO
	dn = aN
aA:
	m.StepsLeft = c - 1
	ek = Fn17469(m, b, dn, dm, bI)
	a = m.M
	c = m.StepsLeft
	aR = ek
s:
	switch aR - 2 {
	case 0:
		goto aB
	case 1:
		d = 1
		goto a
	default:
	}
b:
	dv = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS == dv {
		goto aC
	}
	aT = aS + 1
	bN = 42
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bO {
		goto aD
	}
	if 16 <= uint32(aU) {
		goto aE
	}
	dC = aU
	dD = aT
aF:
	m.StepsLeft = c - 1
	er = Fn17469(m, b, dD, dC, bN)
	a = m.M
	c = m.StepsLeft
	aX = er
t:
	switch aX - 1 {
	case 0:
		d = dv
		goto a
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	d = -1
a:
	m.StepsLeft = c - 1
	ex = Fn17467(m, b)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto aI
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return d
Q:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = base.I64_extend_i32_s(d5-d6) | base.I64_extend_i32_u(d7+2)<<59
	goto S
aJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch g {
	case 0:
		aa = base.I64_extend_i32_s(d2-d3) | base.I64_extend_i32_u(d4+2)<<59
		goto S
	case 1:
		goto b
	default:
		d = g
		goto a
	}
R:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cK = 1
	e = cJ + cK
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	f = int32(uint32(dW) >> (uint(cK) % 32))
	if f <= 80 {
		goto aK
	}
	if uint32(f) <= 107 {
		goto aL
	}
	if uint32(f) <= 125 {
		goto aM
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f == 126 {
		goto aN
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	g = d0 | (cM<<16 | cN<<24 | cL<<8)
l:
	if 0 <= g {
		goto aJ
	}
	goto k
p:
	if ba != 0 {
		goto aO
	}
	br = 42
aP:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av == 0 {
		goto aQ
	}
	aw = av + 1
	bs = int32(uint32(br)>>23)&256 + br
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bt {
		goto aR
	}
	if 16 <= uint32(ax) {
		goto aS
	}
	cF = ax
	cG = aw
aT:
	m.StepsLeft = c - 1
	dV = Fn17469(m, b, cG, cF, bs)
	a = m.M
	c = m.StepsLeft
	aA = dV
u:
	switch aA - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto b
	default:
		goto k
	}
af:
	x = l1
	goto ag
ai:
	b1 = bc & 255
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad == 0 {
		goto aU
	}
	ae = ad + 1
	bd = int32(uint32(b1)>>23)&256 + b1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= be {
		goto aV
	}
	if 16 <= uint32(af) {
		goto aW
	}
	b8 = af
	b9 = ae
aX:
	m.StepsLeft = c - 1
	dP = Fn17469(m, b, b9, b8, bd)
	a = m.M
	c = m.StepsLeft
	ai = dP
v:
	if ai&1 != 0 {
		bb = bb + 1
		bc = b0
		goto ah
	}
	goto k
aU:
	ai = 0
	goto v
U:
	ai = cb&1 ^ 3
	goto v
c:
	ai = A
	goto v
w:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	A = ca
	goto c
aV:
	if af != bd {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be - bf
	if be != 0 {
		A = bf
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32(b2) < 32 {
		A = bf
		goto c
	}
	cb = b2
	goto U
aW:
	y = af
	ag = ad
	ah = ae
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = y & 255
	if uint32(z) <= 31 {
		goto aZ
	}
	if y&1 != 0 {
		goto w
	}
	if uint32(z) < 162 {
		o = ah
		goto x
	}
	if uint32(z) <= 215 {
		o = ag + 2
		goto x
	}
	if uint32(z) <= 251 {
		o = ag + 3
		goto x
	}
	b6 = 1
	o = ah + int32(uint32(y)>>(uint(b6)%32))&b6 + 3
x:
	b7 = o + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 16 <= uint32(bg) {
		y = bg
		ag = o
		ah = b7
		goto aY
	}
	b8 = bg
	b9 = b7
	goto aX
aZ:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bd != dO {
		goto w
	}
	b3 = ag + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y - 17
	b4 = 1
	if z != 16 {
		A = b4
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32(b5) < 32 {
		A = b4
		goto c
	}
	cb = b5
	goto U
aj:
	ao = 0
	goto q
V:
	ao = cm&1 ^ 3
	goto q
d:
	ao = D
	goto q
y:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	D = cl
	goto d
ak:
	if al != bh {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi - bj
	if bi != 0 {
		D = bj
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32(cd) < 32 {
		D = bj
		goto d
	}
	cm = cd
	goto V
al:
	B = al
	am = aj
	an = ak
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = B & 255
	if uint32(C) <= 31 {
		goto a1
	}
	if B&1 != 0 {
		goto y
	}
	if uint32(C) < 162 {
		p = an
		goto z
	}
	if uint32(C) <= 215 {
		p = am + 2
		goto z
	}
	if uint32(C) <= 251 {
		p = am + 3
		goto z
	}
	ch = 1
	p = an + int32(uint32(B)>>(uint(ch)%32))&ch + 3
z:
	ci = p + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 16 <= uint32(bk) {
		B = bk
		am = p
		an = ci
		goto a0
	}
	cj = bk
	ck = ci
	goto am
a1:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bh != dQ {
		goto y
	}
	ce = am + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B - 17
	cf = 1
	if C != 16 {
		D = cf
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32(cg) < 32 {
		D = cf
		goto d
	}
	cm = cg
	goto V
aO:
	bl = x + 1
	bm = ba
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cn == 0 {
		br = (bm | 128) & 255
		goto aP
	}
	co = bm & 255
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap == 0 {
		goto a3
	}
	aq = ap + 1
	bn = int32(uint32(co)>>23)&256 + co
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bo {
		goto a4
	}
	if 16 <= uint32(ar) {
		goto a5
	}
	cv = ar
	cw = aq
a6:
	m.StepsLeft = c - 1
	dT = Fn17469(m, b, cw, cv, bn)
	a = m.M
	c = m.StepsLeft
	au = dT
A:
	if au&1 != 0 {
		bl = bl + 1
		bm = cn
		goto a2
	}
	goto k
a3:
	au = 0
	goto A
W:
	au = cy&1 ^ 3
	goto A
e:
	au = G
	goto A
B:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	G = cx
	goto e
a4:
	if ar != bn {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo - bp
	if bo != 0 {
		G = bp
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if uint32(cp) < 32 {
		G = bp
		goto e
	}
	cy = cp
	goto W
a5:
	E = ar
	as = ap
	at = aq
a7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = E & 255
	if uint32(F) <= 31 {
		goto a8
	}
	if E&1 != 0 {
		goto B
	}
	if uint32(F) < 162 {
		q = at
		goto C
	}
	if uint32(F) <= 215 {
		q = as + 2
		goto C
	}
	if uint32(F) <= 251 {
		q = as + 3
		goto C
	}
	ct = 1
	q = at + int32(uint32(E)>>(uint(ct)%32))&ct + 3
C:
	cu = q + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 16 <= uint32(bq) {
		E = bq
		as = q
		at = cu
		goto a7
	}
	cv = bq
	cw = cu
	goto a6
a8:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bn != dS {
		goto B
	}
	cq = as + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E - 17
	cr = 1
	if F != 16 {
		G = cr
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if uint32(cs) < 32 {
		G = cr
		goto e
	}
	cy = cs
	goto W
aQ:
	aA = 0
	goto u
X:
	aA = cI&1 ^ 3
	goto u
f:
	aA = J
	goto u
D:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	J = cH
	goto f
aR:
	if ax != bs {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt - bu
	if bt != 0 {
		J = bu
		goto f
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if uint32(cz) < 32 {
		J = bu
		goto f
	}
	cI = cz
	goto X
aS:
	H = ax
	ay = av
	az = aw
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = H & 255
	if uint32(I) <= 31 {
		goto ba
	}
	if H&1 != 0 {
		goto D
	}
	if uint32(I) < 162 {
		r = az
		goto E
	}
	if uint32(I) <= 215 {
		r = ay + 2
		goto E
	}
	if uint32(I) <= 251 {
		r = ay + 3
		goto E
	}
	cD = 1
	r = az + int32(uint32(H)>>(uint(cD)%32))&cD + 3
E:
	cE = r + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 16 <= uint32(bv) {
		H = bv
		ay = r
		az = cE
		goto a9
	}
	cF = bv
	cG = cE
	goto aT
ba:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bs != dU {
		goto D
	}
	cA = ay + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H - 17
	cB = 1
	if I != 16 {
		J = cB
		goto f
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if uint32(cC) < 32 {
		J = cB
		goto f
	}
	cI = cC
	goto X
aK:
	g = f - 16
	goto l
aL:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g = dX | f<<8 - 20736
	goto l
aM:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g = dY | (f<<16 | dZ<<8) - 7077888
	goto l
aN:
	g = cM<<8 | cN<<16 | cL
	goto l
Y:
	if 0 < bM {
		d = bM
		goto a
	}
	goto b
an:
	bw = l2
	goto ao
ap:
	bx = bw + 1
	by = cO
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cP == 0 {
		bD = (by | 128) & 255
		goto aq
	}
	cQ = by & 255
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB == 0 {
		goto bc
	}
	aC = aB + 1
	bz = int32(uint32(cQ)>>23)&256 + cQ
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bA {
		goto bd
	}
	if 16 <= uint32(aD) {
		goto be
	}
	cX = aD
	cY = aC
bf:
	m.StepsLeft = c - 1
	d9 = Fn17469(m, b, cY, cX, bz)
	a = m.M
	c = m.StepsLeft
	aG = d9
F:
	if aG&1 != 0 {
		bx = bx + 1
		by = cP
		goto bb
	}
	goto T
bc:
	aG = 0
	goto F
Z:
	aG = c0&1 ^ 3
	goto F
g:
	aG = N
	goto F
G:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	N = cZ
	goto g
bd:
	if aD != bz {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA - bB
	if bA != 0 {
		N = bB
		goto g
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32(cR) < 32 {
		N = bB
		goto g
	}
	c0 = cR
	goto Z
be:
	K = aD
	aE = aB
	aF = aC
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = K & 255
	if uint32(L) <= 31 {
		goto bh
	}
	if K&1 != 0 {
		goto G
	}
	if uint32(L) < 162 {
		s = aF
		goto H
	}
	if uint32(L) <= 215 {
		s = aE + 2
		goto H
	}
	if uint32(L) <= 251 {
		s = aE + 3
		goto H
	}
	cV = 1
	s = aF + int32(uint32(K)>>(uint(cV)%32))&cV + 3
H:
	cW = s + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 16 <= uint32(bC) {
		K = bC
		aE = s
		aF = cW
		goto bg
	}
	cX = bC
	cY = cW
	goto bf
bh:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bz != d8 {
		goto G
	}
	cS = aE + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K - 17
	cT = 1
	if L != 16 {
		N = cT
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if uint32(cU) < 32 {
		N = cT
		goto g
	}
	c0 = cU
	goto Z
av:
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dc = 1
	h = db + dc
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	i = int32(uint32(ec) >> (uint(dc) % 32))
	if i <= 80 {
		goto bi
	}
	if uint32(i) <= 107 {
		goto bj
	}
	if uint32(i) <= 125 {
		goto bk
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == 126 {
		goto bl
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	u = eg | (de<<16 | df<<24 | dd<<8)
m:
	if 0 <= u {
		bM = u
		goto Y
	}
	goto T
ar:
	aM = 0
	goto r
aa:
	aM = da&1 ^ 3
	goto r
h:
	aM = Q
	goto r
I:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	Q = c9
	goto h
as:
	if aJ != bE {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF - bG
	if bF != 0 {
		Q = bG
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32(c1) < 32 {
		Q = bG
		goto h
	}
	da = c1
	goto aa
at:
	O = aJ
	aK = aH
	aL = aI
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = O & 255
	if uint32(P) <= 31 {
		goto bn
	}
	if O&1 != 0 {
		goto I
	}
	if uint32(P) < 162 {
		t = aL
		goto J
	}
	if uint32(P) <= 215 {
		t = aK + 2
		goto J
	}
	if uint32(P) <= 251 {
		t = aK + 3
		goto J
	}
	c5 = 1
	t = aL + int32(uint32(O)>>(uint(c5)%32))&c5 + 3
J:
	c6 = t + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 16 <= uint32(bH) {
		O = bH
		aK = t
		aL = c6
		goto bm
	}
	c7 = bH
	c8 = c6
	goto au
bn:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bE != ea {
		goto I
	}
	c2 = aK + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O - 17
	c3 = 1
	if P != 16 {
		Q = c3
		goto h
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if uint32(c4) < 32 {
		Q = c3
		goto h
	}
	da = c4
	goto aa
bi:
	u = i - 16
	goto m
bj:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = ed | i<<8 - 20736
	goto m
bk:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = ee | (i<<16 | ef<<8) - 7077888
	goto m
bl:
	u = de<<8 | df<<16 | dd
	goto m
aw:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dM = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh + base.I32_wrap_i64(dM)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(dM)>>59)) - 2
	goto b
aB:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dr = 1
	j = dq + dr
	el = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	k = int32(uint32(el) >> (uint(dr) % 32))
	if k <= 80 {
		goto bo
	}
	if uint32(k) <= 107 {
		goto bp
	}
	if uint32(k) <= 125 {
		goto bq
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 126 {
		goto br
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	V = ep | (dt<<16 | du<<24 | ds<<8)
n:
	bM = V
	goto Y
ax:
	aR = 0
	goto s
ab:
	aR = dp&1 ^ 3
	goto s
i:
	aR = U
	goto s
K:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	U = do
	goto i
ay:
	if aO != bI {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ - bK
	if bJ != 0 {
		U = bK
		goto i
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(dg) < 32 {
		U = bK
		goto i
	}
	dp = dg
	goto ab
az:
	S = aO
	aP = R
	aQ = aN
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = S & 255
	if uint32(T) <= 31 {
		goto bt
	}
	if S&1 != 0 {
		goto K
	}
	if uint32(T) < 162 {
		v = aQ
		goto L
	}
	if uint32(T) <= 215 {
		v = aP + 2
		goto L
	}
	if uint32(T) <= 251 {
		v = aP + 3
		goto L
	}
	dk = 1
	v = aQ + int32(uint32(S)>>(uint(dk)%32))&dk + 3
L:
	dl = v + 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 16 <= uint32(bL) {
		S = bL
		aP = v
		aQ = dl
		goto bs
	}
	dm = bL
	dn = dl
	goto aA
bt:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bI != ej {
		goto K
	}
	dh = aP + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S - 17
	di = 1
	if T != 16 {
		U = di
		goto i
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if uint32(dj) < 32 {
		U = di
		goto i
	}
	dp = dj
	goto ab
bo:
	V = k - 16
	goto n
bp:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	V = em | k<<8 - 20736
	goto n
bq:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	V = en | (k<<16 | eo<<8) - 7077888
	goto n
br:
	V = dt<<8 | du<<16 | ds
	goto n
aG:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dH = 1
	l = dG + dH
	es = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	n = int32(uint32(es) >> (uint(dH) % 32))
	if n <= 80 {
		goto bu
	}
	if uint32(n) <= 107 {
		goto bv
	}
	if uint32(n) <= 125 {
		goto bw
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 126 {
		goto bx
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	Z = ew | (dJ<<16 | dK<<24 | dI<<8)
o:
	d = Z
	goto a
aH:
	d = 1
	goto a
aC:
	aX = 0
	goto t
ac:
	aX = dF&1 ^ 3
	goto t
j:
	aX = Y
	goto t
M:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dE
	Y = dE
	goto j
aD:
	if aU != bN {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO - bP
	if bO != 0 {
		Y = bP
		goto j
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32(dw) < 32 {
		Y = bP
		goto j
	}
	dF = dw
	goto ac
aE:
	W = aU
	aV = aS
	aW = aT
by:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = W & 255
	if uint32(X) <= 31 {
		goto bz
	}
	if W&1 != 0 {
		goto M
	}
	if uint32(X) < 162 {
		w = aW
		goto N
	}
	if uint32(X) <= 215 {
		w = aV + 2
		goto N
	}
	if uint32(X) <= 251 {
		w = aV + 3
		goto N
	}
	dA = 1
	w = aW + int32(uint32(W)>>(uint(dA)%32))&dA + 3
N:
	dB = w + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 16 <= uint32(bQ) {
		W = bQ
		aV = w
		aW = dB
		goto by
	}
	dC = bQ
	dD = dB
	goto aF
bz:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if bN != eq {
		goto M
	}
	dx = aV + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W - 17
	dy = 1
	if X != 16 {
		Y = dy
		goto j
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if uint32(dz) < 32 {
		Y = dy
		goto j
	}
	dF = dz
	goto ac
bu:
	Z = n - 16
	goto o
bv:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = et | n<<8 - 20736
	goto o
bw:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = eu | (n<<16 | ev<<8) - 7077888
	goto o
bx:
	Z = dJ<<8 | dK<<16 | dI
	goto o
aI:
	m.StepsLeft = c
	return 0
}
func Fn17701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var F, G, H, I, J, K, j, L, i, N, t, b, g, c, d, e int32
	var f, u, O, v, P, k, l, Q, R, n, w, S, x, o, T, p int32
	var q, U, V, W, y, z, X, r, Y, Z, A, aa, B, C, ab, s int32
	var D, ac, ad, ae, af, E, ag int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if F|G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if H&1 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = h - 1
	J = Fn17697(m, l0, I+l2)
	a = m.M
	h = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	t = 1
	b = N
	g = l3
	c = t
	d = t
	e = 0
	f = L
a:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	switch g & 255 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		goto a
	}
b:
	m.StepsLeft = h
	return
d:
	m.StepsLeft = h
	return
i:
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ae
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if E == 0 {
		goto b
	}
	m.StepsLeft = h - 1
	Fn17082(m, E)
	a = m.M
	h = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto b
c:
	goto i
g:
	if f < b {
		goto j
	}
	if b < f {
		goto k
	}
	if b == 1114112 {
		goto c
	}
	s = 1
	D = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(D)%32))))
	ad = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(D)%32))))
	b = ad
	g = s
	c = c + s
	d = d + s
	f = ac
	goto a
f:
	if b < f {
		goto l
	}
	if f < b {
		goto m
	}
	if b == 1114112 {
		goto c
	}
	r = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(r)%32))))
	Z = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(r)%32))))
	A = 1
	b = Z
	g = r
	c = c + A
	d = d + A
	f = Y
	goto a
h:
	if b < f {
		goto n
	}
	if f < b {
		goto o
	}
	if b == 1114112 {
		goto c
	}
	p = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(p)%32)))) = b
	q = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(p)%32))))
	V = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(p)%32))))
	b = V
	g = 0
	c = c + q
	d = d + q
	e = e + q
	f = U
	goto a
e:
	if b < f {
		goto p
	}
	if f < b {
		goto q
	}
	if b == 1114112 {
		goto c
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(k)%32)))) = b
	l = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(k)%32))))
	R = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(k)%32))))
	b = R
	g = 3
	c = c + l
	d = d + l
	e = e + l
	f = Q
	goto a
p:
	u = 1
	O = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	b = O
	g = u
	c = c + u
	goto a
q:
	v = 2
	P = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(v)%32))))
	g = v
	d = d + 1
	f = P
	goto a
n:
	n = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(n)%32)))) = b
	w = 1
	S = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(n)%32))))
	b = S
	g = n
	c = c + w
	e = e + w
	goto a
o:
	x = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(x)%32)))) = f
	o = 1
	T = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(x)%32))))
	g = o
	d = d + o
	e = e + o
	f = T
	goto a
l:
	W = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	b = W
	g = 0
	c = c + 1
	goto a
m:
	y = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(y)%32)))) = f
	z = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1+d<<(uint(y)%32))))
	g = 3
	d = d + z
	e = e + z
	f = X
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	g = 0
	d = d + 1
	f = aa
	goto a
k:
	B = 2
	*(*int32)(unsafe.Add(a, uint32(j+e<<(uint(B)%32)))) = b
	C = 1
	ab = *(*int32)(unsafe.Add(a, uint32(i+c<<(uint(B)%32))))
	b = ab
	g = 3
	c = c + C
	e = e + C
	goto a
}
func Fn18404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var B, aM, K, aN, am, L, an, N, C, aO, t, u, ao, O, ap, P int32
	var D, aP, v, w, aq, Q, ar, R, E, aQ, n, e, F, as, x, S int32
	var c, d, o, at, au, av, p, aw, aR, aS, ax, G, y, T, q, ay int32
	var aT, z, U, az, aA, aB, r, aC, aU, aV, aD, H, A, V, W, X int32
	var aE, Y, Z, aa, ab, ac, ad, aF, I, ae, af, aG, aH, aI, ag, ah int32
	var aJ, aK, aL, ai, aj, ak, J, al, s, f, g, h, i, j, k, l int32
	var aW int32
	B = 0
	aM = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if l3&-3 == B {
		n = l1
		e = l2
		goto a
	}
	if uint32(K) < 60 {
		goto d
	}
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if aN == 65535 {
		goto d
	}
	j = l4
	k = l5
	l = B
b:
	if k&65535 != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return l & 65535
a:
	if e&65535 == 0 {
		j = l4
		k = l5
		l = B
		goto b
	}
	F = l0 + 18
	as = l0 + aM
	x = n
	S = e
	c = l4
	d = l5
	o = B
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 1
	au = x + at
	av = S - at
	p = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if uint32(K) <= uint32(p) {
		goto m
	}
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(F+p<<1))))
	if aw == 65534 {
		goto n
	}
	G = au
	y = av
	T = aw
o:
	if T != 65535 {
		goto p
	}
	if p != 59 {
		goto q
	}
	if o&65535|base.B2i32(l3 != 2) != 0 {
		j = c
		k = d
		l = o
		goto b
	}
	q = 0
	ay = 65535
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if base.B2i32(y&ay == q)|base.B2i32(aT != ay) != 0 {
		j = c
		k = d
		l = q
		goto b
	}
	z = G
	U = y
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 1
	aA = z + az
	aB = U - az
	r = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if uint32(K) <= uint32(r) {
		ai = aA
		aj = aB
		ak = r
		J = q
		goto e
	}
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(F+r<<1))))
	if aC == 65534 {
		goto s
	}
	H = aA
	A = aB
	V = aC
t:
	if V != 65535 {
		aa = H
		ab = A
		ac = q
		ad = V
		goto f
	}
	if r != 59 {
		W = H
		X = A
		aE = r
		Y = q
		goto g
	}
	if A&65535 != 0 {
		z = H
		U = A
		goto r
	}
	j = c
	k = d
	l = q
	goto b
d:
	if l2 == 0 {
		goto u
	}
	am = l2
	L = l1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = 1
	N = L + an
	C = am - an
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aO == 59 {
		t = N
		u = C
		goto h
	}
	if C&65535 != 0 {
		am = C
		L = N
		goto v
	}
	t = N
	u = C
h:
	if l3 < 2 {
		n = t
		e = u
		goto a
	}
	if u&65535 == 0 {
		goto w
	}
	ao = u
	O = t
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = 1
	P = O + ap
	D = ao - ap
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aP == 59 {
		v = P
		w = D
		goto i
	}
	if D&65535 != 0 {
		ao = D
		O = P
		goto x
	}
	v = P
	w = D
i:
	if l3 == 2 {
		n = v
		e = w
		goto a
	}
	if w&65535 == 0 {
		goto y
	}
	aq = w
	Q = v
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	R = Q + ar
	E = aq - ar
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if aQ == 59 {
		n = R
		e = E
		goto a
	}
	if E&65535 != 0 {
		aq = E
		Q = R
		goto z
	}
	n = R
	e = E
	goto a
u:
	t = l1
	u = 0
	goto h
w:
	v = t
	w = 0
	goto i
y:
	n = v
	e = 0
	goto a
A:
	j = g
	k = h
	l = i
	goto b
c:
	if f&65535 != 0 {
		x = s
		S = f
		c = g
		d = h
		o = i
		goto l
	}
	goto A
e:
	if ak == 59 {
		j = c
		k = d
		l = J
		goto b
	}
	if d&65535 == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ak)
	al = 1
	s = ai
	f = aj
	g = c + al
	h = d - al
	i = J + al
	goto c
m:
	ai = au
	aj = av
	ak = p
	J = o
	goto e
n:
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(x)+1)))
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(F+p<<9+aR<<1))))
	ax = 2
	G = x + ax
	y = S - ax
	T = aS
	goto o
f:
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(ad+as))))
	if aF == 0 {
		s = aa
		f = ab
		g = c
		h = d
		i = ac
		goto c
	}
	I = c
	ae = d
	af = ad + (as + 1)
	aG = aF
	aH = ac
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae&65535 != 0 {
		goto D
	}
	ag = I
	ah = 0
E:
	aJ = 1
	aK = aH + aJ
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if aL != 0 {
		I = ag
		ae = ah
		af = af + aJ
		aG = aL
		aH = aK
		goto C
	}
	s = aa
	f = ab
	g = ag
	h = ah
	i = aK
	goto c
p:
	aa = G
	ab = y
	ac = o
	ad = T
	goto f
g:
	if d&65535 == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aE)
	Z = 1
	s = W
	f = X
	g = c + Z
	h = d - Z
	i = Y + Z
	goto c
q:
	W = G
	X = y
	aE = p
	Y = o
	goto g
s:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(z)+1)))
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(F+r<<9+aU<<1))))
	aD = 2
	H = z + aD
	A = U - aD
	V = aV
	goto t
F:
	s = W
	f = X
	g = c
	h = 0
	i = Y + 1
	goto c
D:
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(aG)
	aI = 1
	ag = I + aI
	ah = ae - aI
	goto E
B:
	s = ai
	f = aj
	g = c
	h = 0
	i = J + 1
	goto c
j:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aW)
	goto k
}
func Fn18495(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, c, f, co, j, aD, aE, cp, cq, p, q, cr, cs, ct, aF, cu int32
	var aG, V, W, cv, aH, aI, cw, r, cx, aJ, X, Y, cy, aK, aL, Z int32
	var B, s, cz, aa, ab, aM, cA, cB, cC, aN, C, cD, ac, D, cE, cF int32
	var cG, l, g, d, k, I, t, ad, aO, ae, af, aP, cH, ag, aQ, aR int32
	var aS, aT, aU, aV, h, i, aW, cI, aX, cJ, aY, cK, aZ, cL, a0, cM int32
	var a1, cN, a2, cO, a3, cP, J, a4, cQ, cR, cS, cT, a5, K, L, a6 int32
	var a7, a8, ah, a9, cU, ai, ba, cV, cW, u, bb, bc, cX, bd, be, cY int32
	var bf, bg, cZ, bh, bi, c0, bj, N, bk, bl, bm, bn, bo, bp, aj, bq int32
	var c1, br, ak, bs, bt, bu, bv, E, al, bw, F, G, am, bx, by, bz int32
	var v, bA, bB, bC, an, bD, ao, ap, c2, bE, bF, bG, bH, bI, bJ, O int32
	var n, o, bK, c3, bL, c4, bM, c5, bN, c6, bO, c7, bP, c8, bQ, c9 int32
	var P, da, bR, bS, db, aq, dc, bT, ar, dd, Q, bU, bV, bW, de, bX int32
	var df, dg, as, bY, at, au, bZ, av, dh, aw, b0, b1, di, dj, dk, dl int32
	var b2, b3, dm, b4, w, x, b5, dn, H, b6, b7, R, do, dp, dq, ax int32
	var b8, e, dr, y, ds, b9, ca, cb, z, S, T, dt, cc, cd, ce, cf int32
	var du, cg, ay, ch, dv, dw, U, az, ci, cj, ck, aA, dx, cl, cm, cn int32
	var dy, dz, A, dA, aB, dB int32
	aC = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l0 + 60
	co = m.G0
	j = co - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aD&48 != 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aD)
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	l = c + 9
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j + 8
	k = j + 12
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	t = g - I
	if t <= 0 {
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cS + t
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cT | 2048
	a5 = 1
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K <= a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	if I < 0 {
		goto c
	}
	L = a5
p:
	if t == 1 {
		E = l
		al = L
		bw = 0
		goto q
	}
	a6 = g + (I ^ -1)
	a7 = 3
	a8 = a6 & a7
	if uint32(a7) <= uint32(t-2) {
		goto r
	}
	bn = l
	bo = L
s:
	bp = a8
	aj = bn
	bq = bo
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c1 != 0 {
		goto u
	}
	ak = bq
v:
	bs = 1
	bt = bp - bs
	if bt != 0 {
		bp = bt
		aj = aj + bs
		bq = ak
		goto t
	}
	bu = ak
w:
	bv = t - 1
	E = l + bv
	al = bu
	bw = bv
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = t - bw
	am = G - 1
	if am == 0 {
		goto x
	}
	bS = am << 2
	db = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[90])))
	aq = int32(uint32(db*int32(uint32(F)>>(uint(am)%32))) >> 17)
	dc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[91])))
	if F != aq*dc {
		goto y
	}
	bT = al
z:
	ar = int32(uint32(aq*6554) >> 16)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aq+ar*-10)+uint32(_consts[92]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + dd
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	bU = 1 - G
	if Q-bU <= 0 {
		goto b
	}
	bV = 1
	bW = 2
	de = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(bW)%32))+uint32(_consts[91])))
	bX = G << (uint(bW) % 32)
	df = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[91])))
	dg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[90])))
	as = E + bV
	bY = ar
	at = c + 9
	au = Q - bV
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	av = int32(uint32(int32(uint32(bZ)>>(uint(G)%32))*dg) >> 17)
	dh = bY + (bZ-av*df)*de
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(dh)
	if au <= 0 {
		goto b
	}
	aw = 1
	b0 = at + aw
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(av)
	b1 = au - aw
	if 0 < G+b1 {
		as = as + aw
		bY = av
		at = b0
		au = b1
		goto A
	}
b:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if dj == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dk | 32
d:
	m.StepsLeft = b - 1
	Fn18468(m, c, f, d, k)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto B
	}
	b2 = 0
	b3 = j + 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dm&112 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if b4&1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4|base.B2i32(w != 1) == 0 {
		goto C
	}
	if w < 2 {
		goto a
	}
	x = c + 9
	b5 = w - 1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = b2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H+c+9))))
	if int32(uint32(int32(uint32(b6)>>1)*26215)>>17)*-10 != 0-b6 {
		goto E
	}
	b7 = H + 1
	if b5 != b7 {
		H = b7
		goto D
	}
	R = b5
F:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if do != 0 {
		goto G
	}
	e = R
H:
	if w <= 49 {
		goto I
	}
	y = w
J:
	if e != 0 {
		goto K
	}
g:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dy + e
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dz - e
	*(*int32)(unsafe.Add(a, uint32(b3))) = e
a:
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A != 0 {
		goto L
	}
M:
	m.G0 = j + 16
	m.StepsLeft = b
	return
m:
	aE = j + 12
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cp&16 != 0 {
		goto N
	}
O:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if p <= q {
		goto P
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cw)
	r = c + 9
	if q <= 49 {
		goto Q
	}
	aJ = q
R:
	X = r
	Y = c + 9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cy)
	aK = 1
	aL = X + aK
	if uint32(aL) < uint32(aJ+r) {
		X = aL
		Y = Y + aK
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 49 < Z {
		D = Z
		goto e
	}
	B = Z
T:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s <= B {
		goto f
	}
	if B <= 0 {
		goto U
	}
	aa = 1
	ab = s + r - aa
	aM = B - s + aa
	if aM != aa {
		goto V
	}
W:
	if uint32(ab) < uint32(r) {
		goto X
	}
	aN = c + 8
	C = s
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(C+aN))))
	if cD|base.B2i32(C == 1) != 0 {
		D = C
		goto e
	}
	ac = C - 1
	if uint32(r) <= uint32(aN+ac) {
		C = ac
		goto Y
	}
	D = ac
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cF = cE&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cF)
	goto a
N:
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq | 1073741952
	goto O
P:
	if c == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ct)
	if p < 2 {
		goto f
	}
	aF = c + 10
	if uint32(p) <= 49 {
		goto Z
	}
	aG = p
aa:
	V = aF
	W = aF
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cv)
	aH = 1
	aI = V + aH
	if uint32(aI) < uint32(aG+(c+9)) {
		V = aI
		W = W + aH
		goto ab
	}
	goto f
Z:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))))
	aG = cu
	goto aa
Q:
	if q == 0 {
		B = q
		goto T
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[93]))))
	aJ = cx
	goto R
U:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cz)
	D = 1
	goto e
V:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cB = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[91])))
	cC = base.I32_rem_u_s(cA, cB)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cC)
	goto W
X:
	D = s
	goto e
n:
	ad = c + 9
	if l != ad {
		goto ac
	}
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ == 0 {
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cR | 2080
	goto d
ac:
	if g <= 0 {
		goto i
	}
	aO = g & 7
	if aO == 0 {
		goto ae
	}
	ae = l
	af = ad
	aP = aO
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cH)
	ag = 1
	aQ = ae + ag
	aR = af + ag
	aS = aP - ag
	if aS != 0 {
		ae = aQ
		af = aR
		aP = aS
		goto af
	}
	aT = aQ
	aU = aR
	aV = g & -8
ag:
	if uint32(g) < 8 {
		goto i
	}
	h = aT
	i = aU
	aW = aV + 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cI)
	aX = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+aX))))
	*(*uint8)(unsafe.Add(a, uint32(i+aX))) = uint8(cJ)
	aY = 2
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h+aY))))
	*(*uint8)(unsafe.Add(a, uint32(i+aY))) = uint8(cK)
	aZ = 3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(i+aZ))) = uint8(cL)
	a0 = 4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h+a0))))
	*(*uint8)(unsafe.Add(a, uint32(i+a0))) = uint8(cM)
	a1 = 5
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(h+a1))))
	*(*uint8)(unsafe.Add(a, uint32(i+a1))) = uint8(cN)
	a2 = 6
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h+a2))))
	*(*uint8)(unsafe.Add(a, uint32(i+a2))) = uint8(cO)
	a3 = 7
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h+a3))))
	*(*uint8)(unsafe.Add(a, uint32(i+a3))) = uint8(cP)
	J = 8
	a4 = aW - J
	if J < a4 {
		h = h + J
		i = i + J
		aW = a4
		goto ah
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto ad
ae:
	aT = l
	aU = ad
	aV = g
	goto ag
r:
	u = l
	bb = L
	bc = a6 & -4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cX != 0 {
		goto aj
	}
	be = bb
ak:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if cY != 0 {
		goto al
	}
	bg = be
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if cZ != 0 {
		goto an
	}
	bi = bg
ao:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	if c0 != 0 {
		goto ap
	}
	N = bi
aq:
	bk = 4
	bl = u + bk
	bm = bc - bk
	if bm != 0 {
		u = bl
		bb = N
		bc = bm
		goto ai
	}
	if a8 == 0 {
		bu = N
		goto w
	}
	bn = bl
	bo = N
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(cW)
	goto d
c:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cV | 32
	goto j
ar:
	if K == 1 {
		goto c
	}
	if 0 < g {
		goto as
	}
at:
	if K == 0 {
		goto j
	}
	goto c
o:
	if I < 0 {
		goto ar
	}
	L = K
	goto p
as:
	ah = l
	a9 = g + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cU != 0 {
		goto av
	}
	ai = 1
	ba = a9 - ai
	if ai < ba {
		ah = ah + ai
		a9 = ba
		goto au
	}
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
aj:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	be = bd
	goto ak
al:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	bg = bf
	goto am
an:
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	bi = bh
	goto ao
ap:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	N = bj
	goto aq
u:
	br = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	ak = br
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(di)
	goto b
x:
	if 5 <= uint32(F) {
		goto aw
	}
	if F == 0 {
		goto ax
	}
	bz = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
ax:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	bA = c + 9
	bB = v & 7
	if bB == 0 {
		goto az
	}
	bC = E
	an = bA
	bD = bB
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = bC + ao
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(c2)
	bE = an + ao
	bF = bD - ao
	if bF != 0 {
		bC = ap
		an = bE
		bD = bF
		goto aA
	}
	bG = ap
	bH = bE
	bI = v & -8
aB:
	if uint32(v) < 8 {
		goto b
	}
	bJ = bI + 8
	O = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = bH + O
	o = bG + O
	bK = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bK))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(c3)
	bL = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bL))))
	*(*uint8)(unsafe.Add(a, uint32(n+bK))) = uint8(c4)
	bM = 3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bM))))
	*(*uint8)(unsafe.Add(a, uint32(n+bL))) = uint8(c5)
	bN = 4
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bN))))
	*(*uint8)(unsafe.Add(a, uint32(n+bM))) = uint8(c6)
	bO = 5
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bO))))
	*(*uint8)(unsafe.Add(a, uint32(n+bN))) = uint8(c7)
	bP = 6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bP))))
	*(*uint8)(unsafe.Add(a, uint32(n+bO))) = uint8(c8)
	bQ = 7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(n+bP))) = uint8(c9)
	P = 8
	da = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	*(*uint8)(unsafe.Add(a, uint32(n+bQ))) = uint8(da)
	bR = bJ - P
	if P < bR {
		bJ = bR
		O = O + P
		goto aC
	}
	goto b
aw:
	bx = 5
	if F != bx {
		goto aD
	}
	by = al + bx
aE:
	bz = by
	goto ay
aD:
	by = 7
	goto aE
az:
	bG = E
	bH = bA
	bI = v
	goto aB
y:
	bT = 1
	goto z
B:
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto a
E:
	if H == 0 {
		goto a
	}
	R = H
	goto F
G:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = dp - (dn + dq) + 1
	if ax <= 0 {
		goto a
	}
	if R < ax {
		goto aF
	}
	b8 = ax
aG:
	e = b8
	goto H
aF:
	b8 = R
	goto aG
I:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[93]))))
	y = dr
	goto J
K:
	if e == y {
		goto aH
	}
	if 49 < e {
		goto aI
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))))
	ca = 1
	cb = b9 - ca
	z = e - cb
	if z != ca {
		goto aJ
	}
	S = b9
aK:
	if S < y {
		goto aL
	}
aM:
	goto g
aH:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ds)
	goto g
aJ:
	cd = z << 2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[90])))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[93]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(x+cf))))
	cg = int32(uint32(ce*int32(uint32(du)>>(uint(z)%32))) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cg)
	ay = 1 - z
	ch = y - (e + ay)
	if ch <= 0 {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[91])))
	dw = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[91])))
	U = x
	az = e ^ -1 + y
	ci = cg
	cj = ch
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(U+(cf+1)))))
	aA = int32(uint32(int32(uint32(ck)>>(uint(z)%32))*ce) >> 17)
	dx = ci + (ck-aA*dw)*dv
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(dx)
	if az <= 0 {
		goto k
	}
	cl = 1
	cm = U + cl
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(aA)
	cn = cj - z - ay
	if 0 < cn {
		U = cm
		az = az - cl
		ci = aA
		cj = cn
		goto aN
	}
k:
	goto g
aI:
	S = e
	goto aK
aL:
	T = x
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S+T))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dt)
	cc = T + 1
	if uint32(cc+S) < uint32(y+x) {
		T = cc
		goto aO
	}
	goto aM
L:
	if A&221 == 0 {
		aB = A
		goto l
	}
	if A&1073741824 != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	dA = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(dA)
	aB = A
l:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dB | aB
	goto M
aP:
	aB = A & -1073741825
	goto l
}
func Fn18715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, aS, d, aT, C, Z, aa, ab, ac, D, p, ad, aU, ae, E, af int32
	var w, aV, F, ag, aW, ah, aX, j, G, aY, H, ai, aZ, aj, I, ak int32
	var g, a0, J, K, a1, L, a2, N, k, al, a3, am, an, f, l, h int32
	var O, q, P, r, Q, a4, R, ao, a5, ap, a6, b, a7, aq, a8, a9 int32
	var ba, x, ar, as, at, S, au, n, av, T, aw, ax, ay, az, aA, aB int32
	var bb, aC, y, bc, U, aD, bd, aE, be, c, bf, aF, bg, bh, bi, s int32
	var t, u, aG, z, o, aH, bj, bk, bl, bm, aI, bn, bo, V, aJ, W int32
	var A, aK, X, bp, B, aL, bq, aM, br, aN, aO, aP, aQ, bs, Y, aR int32
	var bt, i int32
	v = 0
	aS = m.G0
	d = aS - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if C < v {
		goto o
	}
	Z = C >> 5
p:
	if Z <= 0 {
		i = l1
		goto a
	}
	aa = 6
	ab = l0 + aa
	ac = C
	D = v
	p = v
	ad = v
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ac&2 != 0 {
		goto r
	}
	ae = aU
s:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ae+D))))
	switch E - 32 {
	case 0:
		goto t
	case 1, 2:
		goto u
	case 3:
		goto v
	default:
	}
	if E == 126 {
		goto h
	}
u:
	aC = -1
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= y {
		i = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto w
	}
	aD = U >> 5
x:
	if uint32(y) < uint32(aD) {
		goto y
	}
	c = 65535
z:
	if uint32(c) <= 55295 {
		goto A
	}
	if uint32(c) <= 65535 {
		goto B
	}
	if 1114111 < uint32(c) {
		s = 3596
		goto d
	}
	if 919551 < uint32(c) {
		s = 13368
		goto d
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[94]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bh<<1)+uint32(_consts[95]))))
	s = c&31 + bi<<2
d:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[95]))))
	if t&8 == 0 {
		goto C
	}
	u = int32(uint32(t)>>3) & 8190
	aG = u + 55325154
	z = 0
	o = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[96]))))
	if base.B2i32(t&2 == z)|base.B2i32(o&16 == z) == z {
		goto D
	}
	if o&1 == 0 {
		W = c
		goto e
	}
	if o&256 == 0 {
		goto E
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[97]))))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[98]))))
	A = bl<<16 | bm
f:
	if E == A&65535 {
		aP = p
		goto i
	}
	i = aC
a:
	m.G0 = d + 16
	m.StepsLeft = e
	return i
o:
	Z = aT
	goto p
F:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = bt
	goto a
i:
	aQ = ad + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if Y < 0 {
		goto G
	}
	aR = Y >> 5
H:
	if aQ < aR {
		ac = Y
		D = D + 2
		p = aP
		ad = aQ
		goto q
	}
	goto F
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	aP = aO
	goto i
h:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	X = base.I32_extend16_s(aK)
	if aK&17 != 0 {
		B = 0
		goto k
	}
	if X&2 != 0 {
		B = l0 + 6
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = bp
k:
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X < 0 {
		goto I
	}
	aM = X >> 5
J:
	m.StepsLeft = e - 1
	br = Fn17247(m, B+aL<<1, aM-aL)
	a = m.M
	e = m.StepsLeft
	aN = (br - B) >> 1
	aO = p
	goto j
K:
	aN = aB
	aO = p + 1
	goto j
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	aj = 0
	I = 10
	ak = d + 8
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	if l2 <= g {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if J < 0 {
		goto M
	}
	K = J >> 5
N:
	if uint32(K) <= uint32(g) {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J&2 != 0 {
		goto P
	}
	L = a1
Q:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(L+g<<1))))
	if a2 != 48 {
		goto R
	}
	N = 8
	k = g + 1
	if l2 <= k {
		goto S
	}
	if uint32(K) <= uint32(k) {
		goto T
	}
	al = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(L+k<<(uint(al)%32)))))
	if a3|32 != 120 {
		f = k
		l = al
		h = N
		goto b
	}
	am = 16
	an = g + 2
U:
	f = an
	l = 0
	h = am
b:
	if l2 < f {
		goto V
	}
	O = l2
W:
	q = f
	P = l
	r = 0
	Q = f << 1
X:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if q != O {
		goto Y
	}
	aw = O
Z:
	if P == 0 {
		az = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aw
	aA = r
aa:
	*(*int32)(unsafe.Add(a, uint32(l4+p<<2))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aB != bb {
		goto K
	}
	i = -1
	goto a
t:
	af = -1
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= w {
		i = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if F < 0 {
		goto ab
	}
	ag = F >> 5
ac:
	if uint32(w) < uint32(ag) {
		goto ad
	}
	j = 65535
ae:
	G = 0
	if j < G {
		H = G
		goto m
	}
	if uint32(j) <= 255 {
		goto af
	}
	if 27 < uint32(j-8206) {
		H = G
		goto m
	}
	H = base.B2i32(uint32(j-8232) < 4294967272)
m:
	ai = H
ag:
	if ai == 0 {
		i = af
		goto a
	}
	goto h
r:
	ae = l3 + aa
	goto s
ab:
	ag = aV
	goto ac
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F&2 != 0 {
		goto ah
	}
	ah = aW
ai:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1+ah))))
	j = aX
	goto ae
ah:
	ah = ab
	goto ai
af:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))))
	ai = int32(uint32(aY)>>2) & 1
	goto ag
L:
	am = I
	an = g
	goto U
M:
	K = a0
	goto N
O:
	f = g
	l = aj
	h = I
	goto b
P:
	L = l0 + 6
	goto Q
R:
	f = g
	l = aj
	h = I
	goto b
S:
	f = k
	l = 1
	h = N
	goto b
T:
	f = k
	l = 1
	h = N
	goto b
V:
	O = f
	goto W
l:
	aA = az
	goto aa
aj:
	az = 0
	goto l
ak:
	ax = 1
	ay = T + r*h
	if r < ay {
		q = q + ax
		P = P + ax
		r = ay
		Q = Q + 2
		goto X
	}
	goto aj
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if R < 0 {
		goto al
	}
	ao = R >> 5
am:
	if uint32(q) < uint32(ao) {
		goto an
	}
	b = 65535
ao:
	if 34 < uint32((h-2)&255) {
		n = -1
		goto c
	}
	if uint32(b) <= 55295 {
		goto ap
	}
	if uint32(b) <= 65535 {
		goto aq
	}
	if 1114111 < uint32(b) {
		x = 4876
		goto g
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[100]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+a9<<1)+uint32(_consts[101]))))
	x = b&31 + ba<<2
g:
	ar = 1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(ar)%32))+uint32(_consts[101]))))
	at = int32(uint32(as)>>6) - ar
	if 704 <= uint32(as) {
		goto ar
	}
	S = at
as:
	if S&128 == 0 {
		n = at
		goto c
	}
	if uint32(b-97) <= 25 {
		goto at
	}
	if uint32(b-65) <= 25 {
		goto au
	}
	if uint32(b-65345) <= 25 {
		goto av
	}
	if uint32(b-65313) < 26 {
		goto aw
	}
	au = S
ax:
	n = au
c:
	av = base.I32_extend8_s(n)
	if h <= av {
		goto ay
	}
	T = av
az:
	if 0 <= T {
		goto ak
	}
	aw = q
	goto Z
al:
	ao = a4
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R&2 != 0 {
		goto aA
	}
	ap = a5
aB:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+Q))))
	b = a6
	goto ao
aA:
	ap = l0 + 6
	goto aB
ap:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[101]))))
	x = b&31 + a7<<2
	goto g
aq:
	if uint32(b) < 56320 {
		goto aC
	}
	aq = 0
aD:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aq)+uint32(_consts[101]))))
	x = b&31 + a8<<2
	goto g
aC:
	aq = 640
	goto aD
ar:
	S = -1
	goto as
at:
	n = b - 87
	goto c
au:
	n = b - 55
	goto c
av:
	n = b - 55
	goto c
aw:
	au = b - 23
	goto ax
ay:
	T = -1
	goto az
w:
	aD = bc
	goto x
y:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U&2 != 0 {
		goto aE
	}
	aE = bd
aF:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+aE))))
	c = be
	goto z
aE:
	aE = ab
	goto aF
e:
	A = W
	goto f
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[95]))))
	s = c&31 + bf<<2
	goto d
B:
	if uint32(c) < 56320 {
		goto aG
	}
	aF = 0
aH:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aF)+uint32(_consts[95]))))
	s = c&31 + bg<<2
	goto d
aG:
	aF = 640
	goto aH
C:
	if t&2 == 0 {
		W = c
		goto e
	}
	A = c + base.I32_extend16_s(t)>>7
	goto f
n:
	if o&1024 != 0 {
		goto aI
	}
	aJ = V
aJ:
	W = aJ + c
	goto e
aK:
	aI = aG + aH<<2
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+2)))
	V = bn<<16 | bo
	goto n
D:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[102]))))
	if o&256 != 0 {
		goto aK
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(aG+aH<<1))))
	V = bj
	goto n
E:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[97]))))
	A = bk
	goto f
aI:
	aJ = z - V
	goto aJ
I:
	aM = bq
	goto J
G:
	aR = bs
	goto H
}
func Fn18964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ae, c, af, C, v, ag, e, ah, ai, d, aj, ak, D, al, E int32
	var F, am, an, i, f, g, j, n, G, h, H, w, I, x, J, ao int32
	var K, L, ap, N, O, aq, P, ar, Q, y, z, o, A, R, p, S int32
	var T, as, at, U, q, r, s, au, av, aw, ax, ay, V, W, X, Y int32
	var Z, B, k, aa, t, az, ab, ac, aA, u, ad, aB int32
	_, _, _, _ = am, as, av, ax
	l = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < af {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	v = base.I32_extend16_s(C)
	if C&17 != 0 {
		e = 0
		goto e
	}
	if v&2 != 0 {
		e = l1 + 6
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = ag
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ai)
	d = l0 + 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&1 != 0 {
		goto l
	}
m:
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if E < D {
		goto n
	}
	F = E >> 5
o:
	m.StepsLeft = b - 1
	am = Fn17191(m, d, D, F, c+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if v < 0 {
		goto p
	}
	i = v >> 5
q:
	if i <= 0 {
		goto r
	}
	f = l
	g = l
	j = l
	n = -1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	h = f + G
	H = f << (uint(G) % 32)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e+H))))
	if w == 39 {
		goto t
	}
	if j|base.B2i32(w != 123) != 0 {
		q = h
		r = w
		s = j
		goto c
	}
	if 0 < g {
		goto u
	}
	N = g
v:
	O = f + 2
	if i <= O {
		goto f
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e+h<<1))))
	P = aq - 48
	if 9 < uint32(P&65535) {
		goto f
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+O<<1))))
	if ar == 125 {
		p = P
		S = f
		goto w
	}
f:
	if i <= h {
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+h<<1))))
	if 8 < uint32((Q-49)&65535) {
		goto g
	}
	y = H + (e + 4)
	z = Q - 48
	o = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == i-2 {
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32((A-48)&65535) <= 9 {
		goto y
	}
	if A != 125 {
		goto d
	}
	p = z
	S = o
w:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(p)
	T = 0
	m.StepsLeft = b - 1
	as = Fn17175(m, d, c+10, T, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if n < p {
		goto z
	}
	U = n
A:
	B = S + 3
	k = N
	aa = T
	t = U
B:
	if B < i {
		f = B
		g = k
		j = aa
		n = t
		goto s
	}
	if k <= 0 {
		u = t
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if ab < 0 {
		goto C
	}
	ac = ab >> 5
D:
	m.StepsLeft = b - 1
	Fn17228(m, d, k^-1+ac, (k+256)&65535)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = t
h:
	if u < l3 {
		goto E
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
l:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ak)
	goto m
n:
	F = al
	goto o
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
F:
	m.StepsLeft = b - 1
	Fn17228(m, d, 0, ad)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
p:
	i = ah
	goto q
r:
	u = -1
	goto h
j:
	B = X
	k = Y
	aa = Z
	t = n
	goto B
c:
	if g == 0 {
		goto G
	}
H:
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(r)
	m.StepsLeft = b - 1
	ax = Fn17175(m, d, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = g + 1
	if V != 65279 {
		goto I
	}
	W = 0
J:
	X = q
	Y = W
	Z = s
	goto j
K:
	q = f + 2
	r = x
	s = 1
	goto c
t:
	if i <= h {
		x = 39
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e+h<<1))))
	if I != 39 {
		x = I
		goto k
	}
	q = f + 2
	r = 39
	s = j
	goto c
k:
	J = 0
	if j != 0 {
		X = h
		Y = g
		Z = J
		goto j
	}
	switch x - 123 {
	case 0, 2:
		goto K
	default:
		q = h
		r = 39
		s = J
		goto c
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if K < 0 {
		goto L
	}
	L = K >> 5
M:
	m.StepsLeft = b - 1
	Fn17228(m, d, g^-1+L, (g+256)&65535)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	goto v
L:
	L = ao
	goto M
y:
	R = z*10 + A - 48
	if uint32(R) <= 255 {
		y = y + 2
		z = R
		o = o + 1
		goto x
	}
	goto d
z:
	U = p
	goto A
G:
	au = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(au)
	m.StepsLeft = b - 1
	av = Fn17175(m, d, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto H
I:
	W = V
	goto J
C:
	ac = az
	goto D
E:
	ad = u + 1
	if l2 <= ad {
		goto F
	}
	goto i
	goto i
}
func Fn19042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, at, d, au, av, aw, ax, ay, B, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, C, aJ, aK, aL, aM, aN, aO, r, D, aP, aQ, E, F int32
	var G, j, k, s, t, H, I, aR, aS, J, aT, aU, K, L, aV, aW int32
	var l, aX, aY, N, O, aZ, a0, a1, a2, a3, P, u, a4, e, a5, a6 int32
	var a7, a8, n, o, v, Q, a9, ba, R, bb, bc, S, T, U, c, V int32
	var W, X, bd, be, bf, bg, Y, bh, bi, Z, bj, bk, bl, bm, bn, bo int32
	var aa, bp, bq, br, bs, bt, f, ab, ac, ad, w, ae, af, ag, ah, x int32
	var ai, aj, ak, y, z, bu, g, bv, bw, bx, by, p, q, A, al, bz int32
	var bA, am, bB, bC, an, ao, ap, aq, ar, as, bD, bE, bF, bG, h int32
	var bH, bI int64
	_, _, _, _, _ = aC, aM, a2, bm, bs
	i = 0
	at = m.G0
	d = at + -64
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto h
	}
	aO = m.G0
	r = aO + -64
	m.G0 = r
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = aP + aQ
	if E < D {
		goto i
	}
	F = E
j:
	G = F - 1
	if 0 <= G {
		goto k
	}
	c = i
l:
	m.G0 = r - -64
	V = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V < W {
		goto m
	}
	X = W
n:
	if 0 <= X {
		goto o
	}
p:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if be&1 == 0 {
		goto q
	}
	Y = l3 + c
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bh == 1 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	aa = Fn17188(m, d, bo+4)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn18639(m, l2, Y, aa, 34, l4)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bs = Fn17194(m, aa)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = bq + c
c:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac < ad {
		goto s
	}
	w = ad
t:
	if w < 0 {
		goto u
	}
	ap = ab
v:
	aq = ap + f
	if aq != 0 {
		h = aq
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+1924))
	if as != -1 {
		goto w
	}
	m.StepsLeft = b - 1
	bF = Fn18639(m, l2, l3, ar+260, 32, l4)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = bF
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	B = Fn17188(m, d, ay+900)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn18639(m, l2, l3, B, 32, l4)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn17194(m, B)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = aA
	goto b
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	C = Fn17188(m, d, aI+964)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn18639(m, l2, l3, C, 32, l4)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn17194(m, C)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = aK
	goto b
i:
	F = D
	goto j
k:
	j = l0 + 4
	k = i
	s = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	H = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	if 65533 < uint32((H-1)&65535) {
		l = t
		goto d
	}
	I = k - H
	if I < 0 {
		l = t
		goto d
	}
	aR = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
	aS = base.I32_rem_s(I, aR)
	if aS != 0 {
		l = t
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = aT + aU
	if K < J {
		goto y
	}
	L = K
z:
	aV = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	l = base.B2i32(aW <= L-1-aV+1)
d:
	if l != 0 {
		goto A
	}
	P = s
B:
	u = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = k - a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if a5 == 1 {
		goto C
	}
	if 15 < uint32(e) {
		n = u
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	n = base.I32_wrap_i64(int64(uint64(bH)>>(uint(base.I64_extend_i32_u(e<<2))%64))) & 15
e:
	o = base.I32_extend8_s(n)
D:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+1924))
	if Q != -1 {
		goto E
	}
	if uint32(o-10) < 4294967287 {
		goto F
	}
	R = v + o<<6 + 1092
G:
	m.StepsLeft = b - 1
	bb = Fn18639(m, l2, l3, R, 32, l4)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	S = bb
H:
	T = S + P
	U = k + 1
	if G+1 != U {
		k = U
		s = T
		goto x
	}
	c = T
	goto l
y:
	L = J
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aY != 0 {
		goto I
	}
	N = 68
J:
	m.StepsLeft = b - 1
	O = Fn17188(m, r, aX+N)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn18639(m, l2, l3, O, 38, l4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn17194(m, O)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = s + a0
	goto B
I:
	N = 1092
	goto J
C:
	if e < 0 {
		n = u
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a6 <= e {
		n = u
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+e))))
	o = base.I32_extend8_s(a8)
	goto D
E:
	m.StepsLeft = b - 1
	a9 = Fn18637(m, l2, l3, o+Q, 32, l4)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	S = a9
	goto H
F:
	R = v + 260
	goto G
m:
	X = V
	goto n
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bd != 1 {
		f = c
		goto c
	}
	goto p
q:
	m.StepsLeft = b - 1
	bf = Fn18639(m, l2, l3+c, l0+24, 39, l4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = bf + c
	goto c
r:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Z = Fn17188(m, d, bi+644)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn18639(m, l2, Y, Z, 34, l4)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bm = Fn17194(m, Z)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	f = bk + c
	goto c
s:
	w = ac
	goto t
u:
	ae = 0
	af = 1
	ag = ae - w
	if ag <= af {
		goto K
	}
	ah = ag
L:
	x = ab
	ai = i
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = x + (l3 + f)
	ak = 1
	y = ai - ak
	z = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = y - bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if bv == ak {
		goto N
	}
	if 15 < uint32(g) {
		p = z
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	p = base.I32_wrap_i64(int64(uint64(bI)>>(uint(base.I64_extend_i32_u(g<<2))%64))) & 15
f:
	q = base.I32_extend8_s(p)
O:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(A)+1924))
	if al != -1 {
		goto P
	}
	if uint32(q-10) < 4294967287 {
		goto Q
	}
	am = A + q<<6 + 1092
R:
	m.StepsLeft = b - 1
	bB = Fn18639(m, l2, aj, am, 33, l4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	an = bB
S:
	ao = an + x
	if ae-ah != y {
		x = ao
		ai = y
		goto M
	}
	ap = ao
	goto v
K:
	ah = af
	goto L
N:
	if g < 0 {
		p = z
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bw <= g {
		p = z
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+g))))
	q = base.I32_extend8_s(by)
	goto O
P:
	m.StepsLeft = b - 1
	bz = Fn18637(m, l2, aj, q+al, 33, l4)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = bz
	goto S
Q:
	am = A + 260
	goto R
w:
	m.StepsLeft = b - 1
	bD = Fn18637(m, l2, l3, as, 32, l4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	h = bD
	goto b
}
func Fn19261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, c, K, L, N, q, O, P, Q, r, R, s, S, T, d int32
	var U, V, i, W, X, Y, t, e, j, Z, u, v, aa, w, x, ab int32
	var f, ac, ad, ae, y, af, ag, ah, ai, z, g, aj, ak, k, h, al int32
	var A, am, an, ao, ap, l, aq, n, ar, B, C, D, E, F, as, at int32
	var au, av, G, aw, ax, H, ay, az, o, I, aA int32
	var aB, aC, aD, aE, aF, aG int64
	_, _ = N, av
	p = 0
	J = m.G0
	c = J - 528
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < K {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	if L == 2 {
		goto c
	}
	N = 57647792
	q = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if O == q {
		goto i
	}
j:
	Q = *(*int32)(unsafe.Add(a, _consts[103]))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[103]))
	if R != 1 {
		s = q
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 528
	m.StepsLeft = b
	return base.B2i32(aA <= 0)
c:
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	if I <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	goto b
l:
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17098(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[106])) = 11782
	m.StepsLeft = b - 1
	S = Fn19076(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto m
	}
	t = p
n:
	e = t
e:
	m.StepsLeft = b - 1
	j = Fn17280(m, e, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < u {
		o = u
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn17080(m, j<<2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = v
	if v == 0 {
		goto o
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = x
	ab = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ab
	aE = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = aG
	m.StepsLeft = b - 1
	f = Fn19257(m, x, c+304, c+272, c+268)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if 0 < ad {
		goto p
	}
	y = 0
	base.MemoryFill(m, c+8, y, int32(260))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+280)))
	if ah == y {
		goto q
	}
r:
	h = c + 8
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if A == 0 {
		l = h
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, h, c+272, c+268)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if an <= 0 {
		n = h
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+280)))
	if ao != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn19126(m, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 0
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if aq <= 0 {
		n = l
		goto h
	}
s:
	n = 0
h:
	m.StepsLeft = b - 1
	Fn19126(m, n)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = 0
	*(*uint16)(unsafe.Add(a, _consts[112])) = uint16(B)
	if B < j {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn17279(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = az
f:
	*(*int32)(unsafe.Add(a, _consts[105])) = o
	*(*int32)(unsafe.Add(a, _consts[103])) = 2
	goto b
i:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(P)
	goto j
d:
	goto l
k:
	r = 1
	*(*int32)(unsafe.Add(a, _consts[103])) = r
	s = r
	goto d
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	d = Fn17080(m, 28)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	aB = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(d))) = aD
	m.StepsLeft = b - 1
	i = Fn17080(m, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	t = d
	goto n
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	e = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	m.StepsLeft = b - 1
	Fn17082(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = 0
	goto e
o:
	w = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	o = w
	goto f
p:
	m.StepsLeft = b - 1
	Fn19255(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = c + 8
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11668
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11669
	ai = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	z = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+71)))
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(ak)
	k = int32(*(*int8)(unsafe.Add(a, uint32(g)+76)))
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(k)
	if k != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 1
	goto r
x:
	base.MemoryCopy(m, z, g+72, k)
	goto y
t:
	C = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = D
	E = c + 268
	m.StepsLeft = b - 1
	F = Fn17284(m, e, D, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn19260(m, F, E)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto A
	}
B:
	H = C - 1
	if H != 0 {
		C = H
		goto z
	}
	goto u
A:
	av = 57647716
	G = int32(*(*uint16)(unsafe.Add(a, _consts[112])))
	aw = G + 1
	*(*uint16)(unsafe.Add(a, _consts[112])) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(ax+G<<2))) = F
	goto B
}
func Fn19717(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, a9, l, ba, U, al, g, h, r, am, V, an, ao, D, ap, aq int32
	var ar, o, as, W, at, au, E, av, aw, ax, p, ay, e, b, L, n int32
	var X, q, az, N, c, aA, bb, aB, Y, bc, aC, Z, bd, aD, F, aE int32
	var t, aF, aG, aH, be, aa, bf, aI, ab, G, aJ, bg, aK, j, O, bh int32
	var u, v, w, bi, aL, bj, bk, x, P, H, y, z, ac, ad, aM, aN int32
	var Q, s, d, aO, bl, aP, ae, bm, aQ, af, bn, aR, I, aS, A, aT int32
	var aU, aV, bo, ag, bp, aW, ah, J, aX, bq, aY, k, R, br, B, C int32
	var ai, aZ, bs, aj, ak, a0, K, a1, a2, a3, a4, a5, bt, S int32
	var T, a6, a7, a8 int64
	_ = bt
	i = 0
	a9 = m.G0
	l = a9 - 16
	m.G0 = l
	ba = *(*int32)(unsafe.Add(a, uint32(l5)))
	if i < ba {
		S = i
		goto h
	}
	U = 0
	if l3|base.B2i32(l4 == U) != 0 {
		goto o
	}
	al = U
p:
	if al == 0 {
		goto q
	}
	T = int64(*(*int32)(unsafe.Add(a, uint32(l0)+88)))
	if l1 < T {
		goto r
	}
	a6 = T
s:
	if 0 <= l1 {
		goto t
	}
	g = 0
u:
	if l2 < T {
		goto v
	}
	a7 = T
w:
	if 0 <= l2 {
		goto x
	}
	h = 0
y:
	if h < g {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if a8 <= base.I64_extend_i32_s(g) {
		goto A
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(g+r))))
	if 0 <= am {
		goto B
	}
	if uint32((am+62)&255) < 51 {
		goto C
	}
	if g == 0 {
		goto D
	}
	V = g - 1
	an = int32(*(*int8)(unsafe.Add(a, uint32(r+V))))
	ao = 0
	if base.B2i32(ao <= an)|base.B2i32(uint32((an+62)&255) < 51)|base.B2i32(V == ao) != 0 {
		o = V
		goto c
	}
	D = g - 2
	ap = int32(*(*int8)(unsafe.Add(a, uint32(r+D))))
	if 0 <= ap {
		o = D
		goto c
	}
	if D != 0 {
		goto E
	}
	aq = D
F:
	if uint32((ap+62)&255) < 51 {
		goto G
	}
	ar = aq
H:
	o = ar
c:
	if a8 <= base.I64_extend_i32_s(h) {
		goto I
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(h+r))))
	if 0 <= as {
		goto J
	}
	if uint32((as+62)&255) < 51 {
		goto K
	}
	if h == 0 {
		goto L
	}
	W = h - 1
	at = int32(*(*int8)(unsafe.Add(a, uint32(r+W))))
	au = 0
	if base.B2i32(au <= at)|base.B2i32(uint32((at+62)&255) < 51)|base.B2i32(W == au) != 0 {
		p = W
		goto d
	}
	E = h - 2
	av = int32(*(*int8)(unsafe.Add(a, uint32(r+E))))
	if 0 <= av {
		p = E
		goto d
	}
	if E != 0 {
		goto M
	}
	aw = E
N:
	if uint32((av+62)&255) < 51 {
		goto O
	}
	ax = aw
P:
	p = ax
d:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	e = o + r
	b = p - o
	if b <= ay {
		goto Q
	}
	if l3 != 0 {
		goto R
	}
	L = 0
S:
	if uint32(L) <= uint32(l3) {
		H = l3
		y = i
		z = i
		goto g
	}
	n = l3
	X = i
T:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(X+e))))
	az = base.I32_extend8_s(q)
	if 0 <= az {
		goto U
	}
	N = l + 12
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(b == c)|base.B2i32(244 < q) != 0 {
		j = c
		goto a
	}
	if 240 <= q {
		goto V
	}
	if 224 <= q {
		goto W
	}
	if q < 194 {
		j = c
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	aK = (bg ^ -128) & 255
	if 63 < uint32(aK) {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = c + 1
	w = q<<6 + aK - 12288
l:
	if uint32(w) <= 65535 {
		goto X
	}
	bi = int32(uint32(w)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bi)
	aL = n + 2
	if uint32(L) <= uint32(aL) {
		goto Y
	}
	bk = w&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bk)
	x = n + 4
m:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b <= P {
		H = x
		y = P
		z = i
		goto g
	}
	if uint32(x) < uint32(L) {
		n = x
		X = P
		goto T
	}
	H = x
	y = P
	z = i
g:
	if y < b {
		goto Z
	}
	a0 = z
aa:
	K = a0 + (H-l3)>>1
	a1 = 0
	if base.B2i32(l5 == a1)|base.B2i32(K < a1) != 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a2 {
		goto i
	}
	if K < l4 {
		goto ab
	}
	if l4 == K {
		goto ac
	}
	a4 = 15
ad:
	a5 = a4
ae:
	*(*int32)(unsafe.Add(a, uint32(l5))) = a5
i:
	m.StepsLeft = f - 1
	bt = Fn19716(m, l0, base.I64_extend_i32_s(p), 1)
	a = m.M
	f = m.StepsLeft
	S = K
h:
	m.G0 = l + 16
	m.StepsLeft = f
	return S
o:
	al = base.B2i32(U <= l4)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	S = i
	goto h
r:
	a6 = l1
	goto s
t:
	g = base.I32_wrap_i64(a6)
	goto u
v:
	a7 = l2
	goto w
x:
	h = base.I32_wrap_i64(a7)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	S = i
	goto h
A:
	o = g
	goto c
B:
	o = g
	goto c
C:
	o = g
	goto c
D:
	o = g
	goto c
E:
	aq = g - 3
	goto F
G:
	ar = D
	goto H
I:
	p = h
	goto d
J:
	p = h
	goto d
K:
	p = h
	goto d
L:
	p = h
	goto d
M:
	aw = h - 3
	goto N
O:
	ax = E
	goto P
Q:
	H = l3
	y = i
	z = i
	goto g
R:
	L = l3 + l4<<1
	goto S
U:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(az)
	x = n + 2
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	w = u
	goto l
af:
	u = 65533
	v = j
	goto e
j:
	bh = *(*int32)(unsafe.Add(a, uint32((O-c)<<2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	w = bh
	goto l
a:
	goto af
V:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>4))+uint32(_consts[118]))))
	aB = q & 7
	if int32(uint32(bb)>>(uint(aB)%32))&1 == 0 {
		j = c
		goto a
	}
	Y = c + 1
	if b == Y {
		goto ag
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+Y))))
	aC = bc ^ 128
	if 63 < uint32(aC) {
		j = Y
		goto a
	}
	Z = c + 2
	if b == Z {
		j = b
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e))))
	aD = (bd ^ -128) & 255
	if 63 < uint32(aD) {
		j = Z
		goto a
	}
	F = c + 3
	aE = aA<<12&258048 | aB<<18
	t = aE | (aC<<6 | aD)
	if base.B2i32(uint32(t) < 64976)|1 != 0 {
		u = t
		v = F
		goto e
	}
	if uint32(t) < 65008 {
		O = F
		goto j
	}
	aF = 65534
	if t&aF != aF {
		u = t
		v = F
		goto e
	}
	if uint32(aE) < 1114112 {
		O = F
		goto j
	}
	u = t
	v = F
	goto e
ag:
	j = b
	goto a
W:
	aG = q & 15
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[119]))))
	if int32(uint32(be)>>(uint(int32(uint32(aH)>>5))%32))&1 == 0 {
		j = c
		goto a
	}
	aa = c + 1
	if b == aa {
		j = b
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa+e))))
	aI = (bf ^ -128) & 255
	if 63 < uint32(aI) {
		j = aa
		goto a
	}
	ab = c + 2
	G = aH<<6&4032 | aG<<12 | aI
	if base.B2i32(uint32(G) < 64976)|1 != 0 {
		u = G
		v = ab
		goto e
	}
	aJ = 65534
	if base.B2i32(G&aJ == aJ)|base.B2i32(uint32(G) < 65008) != 0 {
		O = ab
		goto j
	}
	u = G
	v = ab
	goto e
X:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(w)
	x = n + 2
	goto m
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	H = aL
	y = bj
	z = 1
	goto g
Z:
	ac = y
	ad = z
ah:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	aM = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aM
	aN = int32(*(*int8)(unsafe.Add(a, uint32(ac+e))))
	if 0 <= aN {
		goto ai
	}
	Q = l + 12
	s = aN & 255
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(b == d)|base.B2i32(244 < s) != 0 {
		k = d
		goto b
	}
	if 240 <= s {
		goto aj
	}
	if 224 <= s {
		goto ak
	}
	if s < 194 {
		k = d
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	aY = (bq ^ -128) & 255
	if 63 < uint32(aY) {
		k = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = d + 1
	ai = s<<6 + aY - 12288
n:
	if uint32(ai) < 65536 {
		goto al
	}
	aZ = 2
am:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = aZ + ad
	ak = bs
an:
	if ak < b {
		ac = ak
		ad = aj
		goto ah
	}
	a0 = aj
	goto aa
ai:
	aj = ad + 1
	ak = aM
	goto an
f:
	*(*int32)(unsafe.Add(a, uint32(Q))) = C
	ai = B
	goto n
ao:
	B = 65533
	C = k
	goto f
k:
	br = *(*int32)(unsafe.Add(a, uint32((R-d)<<2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	ai = br
	goto n
b:
	goto ao
aj:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>4))+uint32(_consts[118]))))
	aP = s & 7
	if int32(uint32(bl)>>(uint(aP)%32))&1 == 0 {
		k = d
		goto b
	}
	ae = d + 1
	if b == ae {
		goto ap
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e+ae))))
	aQ = bm ^ 128
	if 63 < uint32(aQ) {
		k = ae
		goto b
	}
	af = d + 2
	if b == af {
		k = b
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af+e))))
	aR = (bn ^ -128) & 255
	if 63 < uint32(aR) {
		k = af
		goto b
	}
	I = d + 3
	aS = aO<<12&258048 | aP<<18
	A = aS | (aQ<<6 | aR)
	if base.B2i32(uint32(A) < 64976)|1 != 0 {
		B = A
		C = I
		goto f
	}
	if uint32(A) < 65008 {
		R = I
		goto k
	}
	aT = 65534
	if A&aT != aT {
		B = A
		C = I
		goto f
	}
	if uint32(aS) < 1114112 {
		R = I
		goto k
	}
	B = A
	C = I
	goto f
ap:
	k = b
	goto b
ak:
	aU = s & 15
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[119]))))
	if int32(uint32(bo)>>(uint(int32(uint32(aV)>>5))%32))&1 == 0 {
		k = d
		goto b
	}
	ag = d + 1
	if b == ag {
		k = b
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag+e))))
	aW = (bp ^ -128) & 255
	if 63 < uint32(aW) {
		k = ag
		goto b
	}
	ah = d + 2
	J = aV<<6&4032 | aU<<12 | aW
	if base.B2i32(uint32(J) < 64976)|1 != 0 {
		B = J
		C = ah
		goto f
	}
	aX = 65534
	if base.B2i32(J&aX == aX)|base.B2i32(uint32(J) < 65008) != 0 {
		R = ah
		goto k
	}
	B = J
	C = ah
	goto f
al:
	aZ = 1
	goto am
ab:
	a3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+K<<1))) = uint16(a3)
	if a2 == -124 {
		a5 = a3
		goto ae
	}
	goto i
ac:
	a4 = -124
	goto ad
}
func Fn20169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, d, O, y, z, P, A, Q, n, R, B, C, S, D, T int32
	var o, E, F, U, s, t, u, v, V, G, w, W, X, Y, Z, aa int32
	var ab, ac, ad, p, q, ae, af, ag, H, h, ah, c, ai, x, e, aj int32
	var I, ak, al, i, am, an, f, ao, ap, J, aq, ar, r, as, at, au int32
	var av, j, aw, ax, g, ay, K, az, aA, k, aB, L, aC, aD, aE, aF int32
	var aG, aH, aI, aJ int32
	_, _ = W, as
	l = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Fn18197(m, l)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	z = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != z {
		goto j
	}
	n = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 6 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D != 0 {
		o = D
		goto e
	}
	T = *(*int32)(unsafe.Add(a, 12))
	G = 0
	w = T
l:
	if 157 <= uint32(w) {
		goto m
	}
	if w != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ac = Fn21859(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = ac
o:
	m.StepsLeft = b - 1
	q = Fn17577(m, p, d+12)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = d + 12
	m.StepsLeft = b - 1
	h = Fn17284(m, q, d+8, H)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn5018(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = c + 16
	m.StepsLeft = b - 1
	e = Fn17566(m, p, h, x, 100, H)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == 15 {
		goto q
	}
	if 0 < I {
		L = c
		goto r
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	j = Fn5039(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ax & -513
	k = j
b:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aB <= 0 {
		goto s
	}
	L = k
r:
	m.StepsLeft = b - 1
	Fn18203(m, 1, 8741687)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, L)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4620(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17279(m, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn693(m, t, u, 0, v, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
j:
	A = 1
	m.StepsLeft = b - 1
	Fn692(m, A, A)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = l
	t = z
	u = l
	v = l
	goto d
e:
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	U = Fn24556(m, o+E)
	a = m.M
	b = m.StepsLeft
	if F == U {
		G = o
		w = F
		goto l
	}
	s = n
	t = 9
	u = 1
	v = E
	goto d
k:
	B = 1
	m.StepsLeft = b - 1
	C = Fn710(m, n, B)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if C != 0 {
		o = C
		goto e
	}
	s = n
	t = 9
	u = B
	v = 16
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 156
	m.StepsLeft = b - 1
	W = Fn4500(m, d+4, 0, 8484279, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn18203(m, 1, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn4986(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
f:
	m.StepsLeft = b - 1
	Fn17279(m, q)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
n:
	p = G + 16
	goto o
s:
	m.StepsLeft = b - 1
	aH = Fn24556(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn746(m, l1, h, aH, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn5039(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = an & -513
	r = i
i:
	m.StepsLeft = b - 1
	as = Fn17566(m, p, h, r+16, e+1, d+12)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = r
	goto b
h:
	m.StepsLeft = b - 1
	f = Fn5034(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = ap + 1
	if J != 0 {
		goto t
	}
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		r = f
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar - 1
	r = f
	goto i
t:
	base.MemoryCopy(m, f+16, x, J)
	goto u
g:
	m.StepsLeft = b - 1
	g = Fn5034(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	K = e + 1
	if K != 0 {
		goto v
	}
w:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if az&64 != 0 {
		k = g
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA - 1
	k = g
	goto b
v:
	base.MemoryCopy(m, g+16, x, K)
	goto w
}
func Fn20285(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	h := m.StepsLeft
	a := m.M
	var ag, ah, ai, D, i, E, q, F, aj, ak, G, H, al, r, j, k int32
	var I, J, am, K, b, an, ao, L, s, d, l, ap, t, u, N, O int32
	var aq, ar, P, Q, as, at, R, c, S, T, n, au, U, v, o, p int32
	var av, e, aw, ax, w, V, x, W, X, ay, az, y, Y, z, Z, aa int32
	var f, ab, aA, aB, aC, ac, ad, ae, aD, A, aE int32
	var B float64
	var aF, aG, aH, aI, aJ, C, aK, aL, aM, aN, aO, g, af int64
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	D = base.I32_extend16_s(ag + (ah + ai))
	if 0 < D {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aD * 1000
	A = ae + 4
b:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aE * 1000
	m.StepsLeft = h
	return
e:
	B = base.F64_floor(base.F64_div(l1, float64(1000)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if l2 != 0 {
		goto f
	}
	if 0 < i {
		goto g
	}
	q = base.I32_extend16_s(0 - i)
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if q < F {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	G = ak + base.I32_extend16_s(q-F)<<3
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(G+4))))
	C = aI<<32 | aJ
c:
	if base.F64_lt(B, base.F64_convert_i64_s(C)) != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		al = *(*int32)(unsafe.Add(a, uint32(H)))
		*(*int32)(unsafe.Add(a, uint32(l5))) = al * 1000
		A = H + 4
		goto b
	}
f:
	r = 3
	j = l4 & r
	k = l3 & r
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	J = I - 2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = D & 65535
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	s = 12
	d = K
	l = am + K<<(uint(r)%32) - 8
i:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if d <= 0 {
		goto j
	}
	t = d - 1
	if d <= i {
		goto k
	}
	u = base.I32_extend16_s(t - i)
	if u < L {
		goto l
	}
	N = ao + base.I32_extend16_s(u-L)<<3
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(N+4))))
	g = aN<<32 | aO
d:
	O = 0
	if base.B2i32(l2 == 0)|base.B2i32(base.F64_ge(B, base.F64_convert_i64_s(g-86400)) == O) == O {
		goto m
	}
	af = g
n:
	if base.F64_ge(B, base.F64_convert_i64_s(af)) == 0 {
		d = t
		l = l - 8
		goto i
	}
	ab = I + t&65535
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aB = *(*int32)(unsafe.Add(a, uint32(b+aA<<3)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aB * 1000
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = 1
	ad = aC<<(uint(ac)%32) | ac
o:
	A = b + ad<<2
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	C = aF<<32 | aG
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aH = int64(*(*int32)(unsafe.Add(a, uint32(aj+q<<2))))
	C = aH
	goto c
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ap * 1000
	ad = 1
	goto o
k:
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l+4))))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	g = aK | aL<<32
	goto d
l:
	aM = int64(*(*int32)(unsafe.Add(a, uint32(an+u<<2))))
	g = aM
	goto d
m:
	if d == 1 {
		goto p
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	Q = b + P<<3
	as = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1
	c = as + at
	S = P<<(uint(R)%32) | R
q:
	T = *(*int32)(unsafe.Add(a, uint32(b+S<<2)))
	n = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+J+1))))
	U = b + au<<3
	v = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = base.B2i32(T == n) & base.B2i32(v != n)
	p = base.B2i32(v == n) & base.B2i32(T != n)
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	e = v + av
	if c <= e {
		goto r
	}
	ay = base.B2i32(j == 1)
	if p&ay != 0 {
		goto s
	}
	az = base.B2i32(j == 3)
	if o&az != 0 {
		goto t
	}
	if l4&s == 4 {
		goto u
	}
	y = e
v:
	if p != 0 {
		goto w
	}
	Y = y
x:
	if j == 3 {
		goto y
	}
	z = y
z:
	if o != 0 {
		goto A
	}
	Z = z
B:
	if j == 1 {
		goto C
	}
	aa = z
D:
	f = aa
a:
	af = g + base.I64_extend_i32_s(f)
	goto n
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	c = aq + ar
	S = 1
	goto q
r:
	aw = base.B2i32(k == 1)
	if aw&p != 0 {
		f = c
		goto a
	}
	ax = base.B2i32(k == 3)
	if ax&o != 0 {
		f = c
		goto a
	}
	if l3&s == s {
		goto E
	}
	w = e
F:
	if p != 0 {
		goto G
	}
	V = w
H:
	if k == 3 {
		goto I
	}
	x = w
J:
	if o != 0 {
		goto K
	}
	W = x
L:
	if k == 1 {
		goto M
	}
	X = x
N:
	f = X
	goto a
E:
	w = c
	goto F
G:
	V = e
	goto H
I:
	x = V
	goto J
K:
	W = e
	goto L
M:
	X = W
	goto N
s:
	f = e
	goto a
t:
	f = e
	goto a
u:
	y = c
	goto v
w:
	Y = c
	goto x
y:
	z = Y
	goto z
A:
	Z = c
	goto B
C:
	aa = Z
	goto D
}
func Fn20332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Z, b, aa, ab, C, D, p, E, F, ac, k, g, ad, h, ae int32
	var q, af, r, ag, ah, ai, aj, G, H, ak, al, I, am, J, d, an int32
	var ao, ap, K, aq, ar, as, at, L, i, au, s, t, N, av, l, O int32
	var aw, u, n, v, P, Q, R, o, ax, S, ay, T, az, U, aA, V int32
	var W, aB, w, aC, aD, aE, aF, aG, aH, x, aI, aJ, aK, e, aL, X int32
	var aM, y, aN, aO, z, Y, f int32
	var A, B, aP, aQ, aR, aS, aT, aU, aV int64
	_ = ag
	j = 0
	Z = m.G0
	b = Z - 464
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < aa {
		f = j
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < 0 {
		goto h
	}
	D = C >> 5
i:
	if 124 <= D {
		goto j
	}
	p = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	E = b + 44
	F = 128
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k < 0 {
		goto k
	}
	g = k >> 5
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad <= 0 {
		goto m
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ai {
		f = j
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if G < 0 {
		goto n
	}
	H = G >> 5
o:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(H<<1+p))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.StepsLeft = c - 1
	I = Fn17310(m, al, p)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if I == 0 {
		goto p
	}
	z = I
q:
	if z != 55443276 {
		goto r
	}
	Y = 0
s:
	f = Y
a:
	m.G0 = b + 464
	m.StepsLeft = c
	return f
h:
	D = ab
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = j
	goto a
k:
	g = ac
	goto l
m:
	if k&1|0 == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
v:
	if base.B2i32(F < g)|base.B2i32(g <= 0) != 0 {
		r = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k&2 != 0 {
		goto w
	}
	q = ae
x:
	if q == h {
		r = h
		goto d
	}
	m.StepsLeft = c - 1
	Fn17131(m, h, q, g)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	r = af
d:
	m.StepsLeft = c - 1
	ag = Fn17135(m, r, F, g, l2)
	a = m.M
	c = m.StepsLeft
	goto c
t:
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if h|0 != 0 {
		goto v
	}
	goto u
w:
	q = l1 + 6
	goto x
n:
	H = aj
	goto o
e:
	f = x
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
b:
	m.StepsLeft = c
	return 0
p:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 55443568
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	d = b + 16
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < an {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(K) <= 31 {
		goto A
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = base.I32_extend16_s(K)
	if L < 0 {
		goto B
	}
	i = L >> 5
C:
	if uint32(i-124) <= 4294967165 {
		goto D
	}
	s = 0
	t = b + 320 | 5
	N = 124
	av = m.G0
	l = av - 16
	m.G0 = l
	O = 0
	if base.B2i32(t == O)|0 == O {
		goto E
	}
	T = s
F:
	m.G0 = l + 16
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(T+b+325))) = uint8(az)
f:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = U
	m.StepsLeft = c - 1
	Fn17428(m, ap, b+320, b+12, b+460)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if V <= 0 {
		goto G
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB != 55443946 {
		w = W
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	w = W
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 55443946 {
		goto I
	}
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aD == 55443946 {
		goto K
	}
L:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE == 55443946 {
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF == 55443946 {
		goto O
	}
P:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG == 55443946 {
		goto Q
	}
R:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH == 55443946 {
		goto S
	}
T:
	x = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < aI {
		goto e
	}
	m.StepsLeft = c - 1
	aJ = Fn20309(m, l1)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aR = *(*int64)(unsafe.Add(a, uint32(b+32)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(b+40))))
	if aP|aQ|(aR|aS) == 0 {
		goto U
	}
	m.StepsLeft = c - 1
	e = Fn17080(m, 32)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if e == 0 {
		goto y
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(X)
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aV
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(X)
	y = e
V:
	m.StepsLeft = c - 1
	Fn17312(m, w, aJ, y, l2)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		f = x
		goto a
	}
	z = y
	goto q
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	w = ao
	goto g
A:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aq)
	goto f
B:
	i = at
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(au)
	goto f
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if u < 0 {
		goto W
	}
	n = u >> 5
X:
	if s < n {
		goto Y
	}
	v = n
Z:
	P = n - v
	if i < P {
		goto aa
	}
	Q = P
ab:
	R = 0
	if R <= i {
		goto ac
	}
	o = R
ad:
	if o <= N {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	m.StepsLeft = c - 1
	ay = Fn17136(m, t, N, o, l+12)
	a = m.M
	c = m.StepsLeft
	T = ay
	goto F
W:
	n = aw
	goto X
Y:
	v = s
	goto Z
aa:
	Q = i
	goto ab
ac:
	o = Q
	goto ad
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u&2 != 0 {
		goto ag
	}
	S = ax
ah:
	m.StepsLeft = c - 1
	Fn17108(m, v<<1+S, t, o)
	a = m.M
	c = m.StepsLeft
	goto af
ag:
	S = l1 + 6
	goto ah
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto T
U:
	y = 55443276
	goto V
r:
	Y = z
	goto s
}
func Fn20795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, an, c, ao, ap, aq, B, ar, as, at, C, au, D, E, F, av int32
	var aw, ax, ay, G, H, d, e, f, n, I, o, p, q, J, r, K int32
	var s, L, N, O, P, j, Q, R, S, T, az, U, t, V, W, aA int32
	var aB, aC, aD, X, Y, g, h, i, u, Z, v, w, x, aa, y, ab int32
	var z, ac, ad, ae, af, k, ag, ah, ai, aj, aE, ak, A, al, am int32
	l = 0
	an = m.G0
	c = an - 16
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < ao {
		goto a
	}
	if 24 <= uint32(l1) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	m.StepsLeft = b - 1
	B = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	m.StepsLeft = b - 1
	C = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	D = l0 + l1<<2
	E = D + 8
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if B < F {
		goto d
	}
	if C <= F {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aA != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	X = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if X == 10000 {
		goto g
	}
	A = X
h:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = A + al
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+128)) = A
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(am)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(am)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+104)) = uint8(al)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
b:
	m.StepsLeft = b
	return
d:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if av != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	G = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if G == 10000 {
		goto k
	}
	t = G
l:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = t + V
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+128)) = t
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(W)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(W)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+104)) = uint8(V)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	H = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	e = l0 + 136
	f = 0
	n = 10000
	I = -1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e-4)))
	q = *(*int32)(unsafe.Add(a, uint32(e-8)))
	J = base.B2i32(d < q) & base.B2i32(q < n)
	if J != 0 {
		goto o
	}
	r = n
p:
	K = base.B2i32(d < p) & base.B2i32(p < r)
	if K != 0 {
		goto q
	}
	s = r
r:
	L = base.B2i32(d < o) & base.B2i32(o < s)
	if L != 0 {
		goto s
	}
	N = s
t:
	if J != 0 {
		goto u
	}
	O = I
v:
	if K != 0 {
		goto w
	}
	P = O
x:
	if L != 0 {
		goto y
	}
	j = P
z:
	Q = f + 3
	if Q != 24 {
		e = e + 12
		f = Q
		n = N
		I = j
		goto n
	}
	if j < 0 {
		U = d
		goto A
	}
	R = 1
	S = d + R
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = S
	*(*int32)(unsafe.Add(a, uint32(l0+128+j<<2))) = S
	T = H + R
	if T != 24 {
		H = T
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	U = az
A:
	t = U + 1
	goto l
o:
	r = q
	goto p
q:
	s = p
	goto r
s:
	N = o
	goto t
u:
	O = f
	goto v
w:
	P = f + 1
	goto x
y:
	j = f + 2
	goto z
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	Y = l
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	h = l0 + 136
	i = 0
	u = 10000
	Z = -1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h-4)))
	x = *(*int32)(unsafe.Add(a, uint32(h-8)))
	aa = base.B2i32(g < x) & base.B2i32(x < u)
	if aa != 0 {
		goto D
	}
	y = u
E:
	ab = base.B2i32(g < w) & base.B2i32(w < y)
	if ab != 0 {
		goto F
	}
	z = y
G:
	ac = base.B2i32(g < v) & base.B2i32(v < z)
	if ac != 0 {
		goto H
	}
	ad = z
I:
	if aa != 0 {
		goto J
	}
	ae = Z
K:
	if ab != 0 {
		goto L
	}
	af = ae
M:
	if ac != 0 {
		goto N
	}
	k = af
O:
	ag = i + 3
	if ag != 24 {
		h = h + 12
		i = ag
		u = ad
		Z = k
		goto C
	}
	if k < 0 {
		ak = g
		goto P
	}
	ah = 1
	ai = g + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0+128+k<<2))) = ai
	aj = Y + ah
	if aj != 24 {
		Y = aj
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ak = aE
P:
	A = ak + 1
	goto h
D:
	y = x
	goto E
F:
	z = w
	goto G
H:
	ad = v
	goto I
J:
	ae = i
	goto K
L:
	af = i + 1
	goto M
N:
	k = i + 2
	goto O
}
func Fn21275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ar, c, d, as, at, au, av, aw, t, O, q, ax, P, ay, C int32
	var Q, az, aA, aB, aC, u, R, aD, aE, aF, aG, aH, S, T, g, D int32
	var aI, i, v, U, aJ, aK, w, V, W, X, Y, Z, aa, aL, aM, aN int32
	var aO, aP, aQ, j, aR, e, aS, f, E, aT, x, aU, ab, ac, aV, aW int32
	var aX, aY, l, y, ad, aZ, a0, ae, af, r, a1, s, F, a2, a3, n int32
	var a4, G, a5, a6, a7, a8, a9, ba, bb, bc, bd, ag, be, bf, bg, ah int32
	var ai, h, H, bh, k, z, aj, bi, bj, A, ak, al, am, an, ao, ap int32
	var bk, bl, bm, bn, o int32
	var B, bo, bp, I, J, K, L, p, aq float64
	_ = bf
	N = 0
	B = float64(0)
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	d = l0 + 4
	m.StepsLeft = b - 1
	Fn18191(m, c+12, c+8, l1, l2, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[122])) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < au {
		goto p
	}
	if l3 == 0 {
		goto c
	}
	aw = m.G0
	t = aw - 16
	m.G0 = t
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(O < 0)|base.B2i32(uint32(l2) < uint32(O)) != 0 {
		C = 1
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn17170(m, q, q, t+12, l1, ax, d)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(P != 15)&base.B2i32(q < P) != 0 {
		C = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	C = 1
d:
	m.G0 = t + 16
	if C != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 0 {
		goto q
	}
r:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[122])) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn18205(m, l0, 8455555)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = 2
b:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = o
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn18205(m, l0, 8940537)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 2
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l4 != 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = m.G0
	e = aR - 96
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS <= 0 {
		goto t
	}
	K = B
u:
	m.G0 = e + 96
	if l3 != 0 {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		L = K
		goto e
	}
	m.StepsLeft = b - 1
	Fn4986(m, ap)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	L = K
e:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[122])) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bm {
		goto x
	}
	p = base.F64_div(L, float64(1000))
	if base.F64_gt(p, float64(2.147483647e+09))|base.F64_lt(p, float64(-2.147483648e+09)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(p)
	o = 4
	goto b
q:
	m.StepsLeft = b - 1
	Fn4986(m, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	R = Fn21249(m, u)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn21247(m, aE, R, aF, aG, l3, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if l3 != 0 {
		goto z
	}
A:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa != 0 {
		goto B
	}
C:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[122])) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN <= 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn18205(m, l0, 8779955)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = 2
	goto b
z:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = 0
	aI = m.G0
	i = aI - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	if base.B2i32(g < D)|base.B2i32(T < g) == D {
		goto E
	}
	Z = g
F:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	goto A
E:
	v = 0
	if g == v {
		w = v
		goto f
	}
	if T <= g {
		goto g
	}
	U = S + g<<1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(U-2))))
	if aJ&64512 != 55296 {
		goto g
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	w = g - base.B2i32(aK&64512 == 56320)
f:
	m.StepsLeft = b - 1
	Fn17172(m, v, v, i+12, S, w, i+8)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < W {
		goto G
	}
	X = V
H:
	if W != 15 {
		goto I
	}
	Y = V
J:
	Z = Y
	goto F
g:
	w = g
	goto f
G:
	X = w
	goto H
I:
	Y = X
	goto J
B:
	m.StepsLeft = b - 1
	Fn4986(m, aa)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	bo = Fn20540(m, R, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = bo
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aQ
	f = e + 32
	E = base.B2i32(j == -1)
	aT = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	x = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if x == 0 {
		goto K
	}
	ab = -1
	ac = base.B2i32(j == ab)
	if ac&base.B2i32(E == 0)|base.B2i32(j < ab) != 0 {
		goto h
	}
	if ac|base.B2i32(E == 0) != 0 {
		goto L
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(x+j<<1))))
	if aV != 0 {
		goto h
	}
	l = j
	y = 8
i:
	if l <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	ad = y | -32
N:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l + base.B2i32(E != 0)
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 55356824
	if l3 != 0 {
		goto O
	}
	ae = 0
P:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	af = 16
	r = e + af
	a1 = m.G0
	s = a1 - af
	m.G0 = s
	F = *(*int32)(unsafe.Add(a, uint32(u)+320))
	if F == 0 {
		J = B
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	m.StepsLeft = b - 1
	n = m.T0[a3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if n == 0 {
		J = B
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+4))
	base.MemoryFill(m, n+4, int32(0), int32(220))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, u, f, n, r)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if G == a8 {
		I = B
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	m.StepsLeft = b - 1
	bp = Fn20782(m, n, s+12)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ba <= 0 {
		I = bp
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	I = float64(0)
l:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	J = I
k:
	m.G0 = s + 16
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ag == -1 {
		goto Q
	}
	if l3 != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = 9
m:
	m.StepsLeft = b - 1
	bf = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	K = J
	goto u
K:
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aU)
	goto j
L:
	if j != -1 {
		l = j
		y = 8
		goto i
	}
	m.StepsLeft = b - 1
	aX = Fn17121(m, x)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	l = aX
	y = aY
	goto i
h:
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aW)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto j
M:
	ad = y&31 | l<<5
	goto N
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = a0
	goto P
Q:
	if l3 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = be
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	goto S
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = 0
	bh = m.G0
	k = bh - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	if base.B2i32(h < H)|base.B2i32(ai < h) == H {
		goto T
	}
	ao = h
U:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	goto w
T:
	z = 0
	if h == z {
		A = z
		goto n
	}
	if ai <= h {
		goto o
	}
	aj = ah + h<<1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(aj-2))))
	if bi&64512 != 55296 {
		goto o
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	A = h - base.B2i32(bj&64512 == 56320)
n:
	m.StepsLeft = b - 1
	Fn17172(m, z, z, k+12, ah, A, k+8)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < al {
		goto V
	}
	am = ak
W:
	if al != 15 {
		goto X
	}
	an = ak
Y:
	ao = an
	goto U
o:
	A = h
	goto n
V:
	am = A
	goto W
X:
	an = am
	goto Y
x:
	m.StepsLeft = b - 1
	Fn18205(m, l0, 8779979)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = 2
	goto b
y:
	if base.F64_lt(p, float64(0)) != 0 {
		goto Z
	}
	aq = base.F64_floor(p)
aa:
	*(*float64)(unsafe.Add(a, uint32(l5))) = aq
	o = 5
	goto b
Z:
	aq = base.F64_ceil(p)
	goto aa
}
func Fn21827(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, bT, q, aj, bU, ak, bV, bW, aP, aQ, bX, al, am, e, bY, bZ int32
	var aR, aS, b0, an, c, aT, ao, b1, b2, aU, b3, b4, J, b5, aV, aW int32
	var b6, aX, K, aY, b7, b8, aZ, ap, j, b9, a0, aq, ar, A, a1, a2 int32
	var a3, ca, a4, g, cb, B, cc, cd, r, ce, C, cf, cg, as, d, s int32
	var h, L, ch, a5, N, at, O, ci, a6, P, au, Q, cj, av, R, aw int32
	var S, ck, a7, a8, k, l, D, a9, cl, T, ax, cm, ba, bb, bc, bd int32
	var ay, be, az, t, u, U, bf, cn, bg, bh, bi, bj, aA, bk, aB, bl int32
	var bm, co, f, v, i, V, cp, bn, W, aC, X, cq, bo, Y, aD, Z int32
	var cr, aE, aa, aF, ab, cs, bp, bq, n, o, E, br, ct, ac, aG, cu int32
	var bs, bt, bu, bv, aH, bw, aI, w, x, ad, bx, cv, by, bz, y, cw int32
	var aJ, aK, aL, bA, bB, bC, aM, bD, aN, cx, F, ae, af, aO, cy, bE int32
	var bF, p, G, cz, cA, cB, cC, bG, z, cD, cE, H, bH, bI, bJ, cF int32
	var bK, bL, bM, cG, bN, bO, ag, ah, ai, bP, bQ, bR, bS, cH int32
	I = 0
	bT = m.G0
	q = bT - 16
	m.G0 = q
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = I
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(aj-5) <= 4294967292 {
		goto x
	}
	ak = l0 + 48
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bV == 6 {
		goto y
	}
	aP = 1
	m.StepsLeft = a - 1
	aQ = Fn710(m, ak, aP)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aQ == 0 {
		bN = ak
		bO = aP
		goto l
	}
	al = aQ
z:
	am = l0 - -64
	e = *(*int32)(unsafe.Add(b, uint32(al)+12))
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bY == 6 {
		goto A
	}
	aR = 2
	m.StepsLeft = a - 1
	aS = Fn710(m, am, aR)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aS == 0 {
		bN = am
		bO = aR
		goto l
	}
	an = aS
B:
	c = *(*int32)(unsafe.Add(b, uint32(an)+12))
	aT = 9076941
	if aj == 2 {
		ap = aT
		goto h
	}
	ao = l0 + 80
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if b1 == 4 {
		goto C
	}
	aU = 3
	m.StepsLeft = a - 1
	b3 = Fn717(m, ao, q+12, aU)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto m
	}
	ag = ao
	ah = aU
	ai = 0
i:
	bP = ag
	bQ = ah
	bR = ai
	bS = 9
D:
	m.StepsLeft = a - 1
	Fn693(m, bS, bQ, 0, bR, bP)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
b:
	m.G0 = q + 16
	m.StepsLeft = a
	return
x:
	m.StepsLeft = a - 1
	Fn692(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		bP = I
		bQ = I
		bR = I
		bS = 1
		goto D
	}
a:
	m.StepsLeft = a
	return
l:
	ag = bN
	ah = bO
	ai = 4
	goto i
y:
	bW = *(*int32)(unsafe.Add(b, uint32(ak)))
	al = bW
	goto z
A:
	bZ = *(*int32)(unsafe.Add(b, uint32(am)))
	an = bZ
	goto B
h:
	j = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if j == -2147483648 {
		goto n
	}
	if 0 <= j {
		goto E
	}
	if 0-j <= e {
		goto o
	}
n:
	m.StepsLeft = a - 1
	Fn700(m, 3, 8987776, 0)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
m:
	if aj != 4 {
		ap = aT
		goto h
	}
	J = l0 + 96
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if b5 != 6 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(b, uint32(J)))
	if aX != 0 {
		K = aX
		goto p
	}
	aZ = 0
G:
	ap = aZ + 16
	goto h
C:
	b2 = *(*int32)(unsafe.Add(b, uint32(ao)))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = b2
	goto m
p:
	aY = 16
	b7 = *(*int32)(unsafe.Add(b, uint32(K)+12))
	m.StepsLeft = a - 1
	b8 = Fn24556(m, K+aY)
	b = m.M
	a = m.StepsLeft
	if b7 == b8 {
		aZ = K
		goto G
	}
	ag = J
	ah = 4
	ai = aY
	goto i
F:
	aV = 4
	m.StepsLeft = a - 1
	aW = Fn710(m, J, aV)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aW != 0 {
		K = aW
		goto p
	}
	ag = J
	ah = aV
	ai = 16
	goto i
o:
	a0 = 16
	aq = an + a0
	ar = al + a0
	A = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == A {
		goto H
	}
	a1 = ar + A
	a2 = int32(*(*int8)(unsafe.Add(b, uint32(a1))))
	if 0 <= a2 {
		goto I
	}
J:
	a4 = -1
K:
	if a4 < 0 {
		goto r
	}
	m.StepsLeft = a - 1
	g = Fn5044(m, aq, c)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	B = g
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(B) < uint32(g+c) {
		goto M
	}
	m.StepsLeft = a - 1
	r = Fn5044(m, ar, e)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	C = r
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C) < uint32(r+e) {
		goto O
	}
	as = j>>31&e + j
	d = r + as
	switch c {
	case 0:
		z = d
		goto c
	case 1:
		goto P
	default:
	}
	bj = e - as
	if uint32(bj) < uint32(c) {
		goto j
	}
	aA = e + r
	if base.B2i32(1023 < uint32(bj))&base.B2i32(9 <= uint32(c)) == 0 {
		goto Q
	}
	cx = m.G0
	F = cx - 1024
	m.G0 = F
	if uint32(aA-d) <= uint32(c-1) {
		goto k
	}
	ae = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae == 1024 {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(ae+F))) = c + 1
	ae = ae + 4
	goto R
E:
	if e < j {
		goto n
	}
	goto o
r:
	bL = 0
	m.StepsLeft = a - 1
	bM = Fn21814(m, ar, e, aq, c, j, bL, 1, bL, ap)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if 0 <= bM {
		goto T
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
H:
	a4 = e
	goto K
I:
	a3 = A + 1
	if a2 != 13 {
		A = a3
		goto q
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(a1+1))))
	if ca != 10 {
		A = a3
		goto q
	}
	goto J
M:
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(cc)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(cd)
	B = B + 1
	goto L
O:
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(cf)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(cg)
	C = C + 1
	goto N
c:
	m.StepsLeft = a - 1
	Fn4986(m, r)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, g)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if z != 0 {
		goto U
	}
	H = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == H {
		goto V
	}
	bH = aq + H
	bI = int32(*(*int8)(unsafe.Add(b, uint32(bH))))
	if 0 <= bI {
		goto W
	}
X:
	bK = -1
Y:
	if bK < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
P:
	s = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	h = e - as
	L = 0
	if base.B2i32(d&3 == L)|base.B2i32(h == L) == L {
		goto Z
	}
	k = d
	l = h
	D = base.B2i32(h != L)
f:
	if D == 0 {
		goto t
	}
	a9 = s & 255
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(a9 == cl)|base.B2i32(uint32(l) < 4) == 0 {
		goto aa
	}
	be = k
	az = l
ab:
	if az == 0 {
		goto t
	}
	t = be
	u = az
d:
	U = t
	bf = u
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if s&255 == cn {
		goto ad
	}
	bg = 1
	bh = bf - bg
	if bh != 0 {
		U = U + bg
		bf = bh
		goto ac
	}
t:
	bi = 0
ae:
	z = bi
	goto c
Z:
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ch == s&255 {
		goto af
	}
	a5 = 1
	N = h - a5
	at = 0
	O = d + a5
	if base.B2i32(O&3 == at)|base.B2i32(N == at) != 0 {
		k = O
		l = N
		D = base.B2i32(N != at)
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ci == s&255 {
		t = O
		u = N
		goto d
	}
	a6 = 2
	P = h - a6
	au = 0
	Q = d + a6
	if base.B2i32(Q&3 == au)|base.B2i32(P == au) != 0 {
		k = Q
		l = P
		D = base.B2i32(P != au)
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cj == s&255 {
		t = Q
		u = P
		goto d
	}
	av = 3
	R = h - av
	aw = 0
	S = d + av
	if base.B2i32(S&av == aw)|base.B2i32(R == aw) != 0 {
		k = S
		l = R
		D = base.B2i32(R != aw)
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if ck == s&255 {
		t = S
		u = R
		goto d
	}
	a7 = 4
	a8 = h - a7
	k = d + a7
	l = a8
	D = base.B2i32(a8 != 0)
	goto f
af:
	t = d
	u = h
	goto d
aa:
	T = k
	ax = l
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = *(*int32)(unsafe.Add(b, uint32(T)))
	ba = cm ^ a9*16843009
	bb = -2139062144
	if (16843008-ba|ba)&bb != bb {
		t = T
		u = ax
		goto d
	}
	bc = 4
	bd = T + bc
	ay = ax - bc
	if 3 < uint32(ay) {
		T = bd
		ax = ay
		goto ag
	}
	be = bd
	az = ay
	goto ab
ad:
	bi = U
	goto ae
j:
	z = 0
	goto c
Q:
	bk = c - 2
	aB = 1
	bl = aA - c
	bm = c - aB
	co = int32(*(*uint8)(unsafe.Add(b, uint32(g+bm))))
	f = d
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bl) < uint32(f) {
		goto j
	}
	v = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	i = bl + aB - f
	V = 0
	if base.B2i32(f&3 == V)|base.B2i32(i == V) == V {
		goto ai
	}
	n = f
	o = i
	E = base.B2i32(i != V)
g:
	if E == 0 {
		goto u
	}
	br = v & 255
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(br == ct)|base.B2i32(uint32(o) < 4) == 0 {
		goto aj
	}
	bw = n
	aI = o
ak:
	if aI == 0 {
		goto u
	}
	w = bw
	x = aI
e:
	ad = w
	bx = x
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if v&255 == cv {
		goto am
	}
	by = 1
	bz = bx - by
	if bz != 0 {
		ad = ad + by
		bx = bz
		goto al
	}
u:
	y = 0
an:
	if y == 0 {
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(y+bm))))
	if cw == co {
		goto ao
	}
ap:
	f = y + 1
	goto ah
ai:
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cp == v&255 {
		goto aq
	}
	bn = 1
	W = i - bn
	aC = 0
	X = f + bn
	if base.B2i32(X&3 == aC)|base.B2i32(W == aC) != 0 {
		n = X
		o = W
		E = base.B2i32(W != aC)
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cq == v&255 {
		w = X
		x = W
		goto e
	}
	bo = 2
	Y = i - bo
	aD = 0
	Z = f + bo
	if base.B2i32(Z&3 == aD)|base.B2i32(Y == aD) != 0 {
		n = Z
		o = Y
		E = base.B2i32(Y != aD)
		goto g
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if cr == v&255 {
		w = Z
		x = Y
		goto e
	}
	aE = 3
	aa = i - aE
	aF = 0
	ab = f + aE
	if base.B2i32(ab&aE == aF)|base.B2i32(aa == aF) != 0 {
		n = ab
		o = aa
		E = base.B2i32(aa != aF)
		goto g
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cs == v&255 {
		w = ab
		x = aa
		goto e
	}
	bp = 4
	bq = i - bp
	n = f + bp
	o = bq
	E = base.B2i32(bq != 0)
	goto g
aq:
	w = f
	x = i
	goto e
aj:
	ac = n
	aG = o
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = *(*int32)(unsafe.Add(b, uint32(ac)))
	bs = cu ^ br*16843009
	bt = -2139062144
	if (16843008-bs|bs)&bt != bt {
		w = ac
		x = aG
		goto e
	}
	bu = 4
	bv = ac + bu
	aH = aG - bu
	if 3 < uint32(aH) {
		ac = bv
		aG = aH
		goto ar
	}
	bw = bv
	aI = aH
	goto ak
am:
	y = ad
	goto an
ao:
	aJ = 0
	if bk == aJ {
		aN = aJ
		goto v
	}
	aK = g + aB
	aL = y + 1
	bA = bk
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if bB == bC {
		goto at
	}
	aN = bB - bC
v:
	if aN == 0 {
		z = y
		goto c
	}
	goto ap
at:
	aM = 1
	bD = bA - aM
	if bD != 0 {
		aK = aK + aM
		aL = aL + aM
		bA = bD
		goto as
	}
	aN = aJ
	goto v
au:
	z = bG
	goto c
w:
	m.G0 = F + 1024
	goto au
k:
	bG = 0
	goto w
S:
	af = c
	aO = g
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af != 0 {
		goto aw
	}
	bF = aA - c
	p = d
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bF) < uint32(p) {
		goto k
	}
	G = 0
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == G {
		bG = p
		goto w
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(g+G))))
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(p+G))))
	if cz == cA {
		G = G + 1
		goto ay
	}
	if p == bF {
		goto k
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(p+c))))
	cC = *(*int32)(unsafe.Add(b, uint32(F+cB<<2)))
	p = p + cC
	goto ax
aw:
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	*(*int32)(unsafe.Add(b, uint32(F+cy<<2))) = af
	bE = 1
	af = af - bE
	aO = aO + bE
	goto av
U:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = z - r
	goto b
V:
	bK = c
	goto Y
W:
	bJ = H + 1
	if bI != 13 {
		H = bJ
		goto s
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(bH+1))))
	if cF != 10 {
		H = bJ
		goto s
	}
	goto X
T:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = bM
	goto b
}
func Fn21990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, W, z, X, Y, j, k, l, c, Z, aa, ab, A, ac int32
	var ad, B, n, C, D, e, h, E, ae, g, f, F, o, p, q, G int32
	var H, r, s, t, u, I, J, v, K, L, N, O, P, af, ag, ah int32
	var ai, aj, ak, al, Q, am, an, i, w, x, R, S, T, ao, y int32
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	z = l1 << 1
	m.StepsLeft = b - 1
	X = Fn21898(m, l2, d+12, d+8, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X != 0 {
		goto e
	}
	j = l0
	k = l1
	l = z - 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	j = j + 4
	k = k - 1
	l = l - 2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = i & 255
	if i&256 != 0 {
		goto m
	}
	R = x + 126
n:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(R)
	S = int32(uint32(i)>>8) & 255
	if uint32(S) < 95 {
		goto o
	}
	T = 177
p:
	ao = int32(uint32(S+511)>>1) + T
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ao)
	y = w + 2
	goto d
l:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(c) <= 1119 {
		goto q
	}
	if c == 8254 {
		goto r
	}
	if uint32(c+-8192) <= 4351 {
		goto s
	}
	if uint32(c-19968) <= 20991 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(c) < uint32(A) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(ac) <= uint32(c) {
		goto h
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((c-A)<<1)+uint32(_consts[125]))))
	e = 0
	h = ad
b:
	switch c - 65504 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if c == 0 {
		goto x
	}
	if c == 165 {
		g = e
		f = 92
		goto a
	}
	if c != 8741 {
		goto y
	}
	g = e
	f = 8514
a:
	if g|base.B2i32(uint32(f) < 32896) != 0 {
		goto z
	}
	F = 0
A:
	if F == 0 {
		goto B
	}
	if 255 < uint32(f) {
		i = f
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(f)
	y = Q + 1
	goto d
q:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[126]))))
	e = 0
	h = Z
	goto b
r:
	g = 0
	f = 126
	goto a
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[127]))))
	e = 0
	h = aa
	goto b
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[128]))))
	e = 0
	h = ab
	goto b
h:
	B = 0
	n = c - 57344
	if 1879 < uint32(n) {
		e = B
		h = B
		goto b
	}
	C = 94
	D = base.I32_div_u_s(n&65535, C)
	e = 1
	h = D<<8 | (n - D*C) + 32545
	goto b
C:
	g = e
	f = h & 65535
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ae)
	y = E + 1
	goto d
w:
	g = e
	f = 8780
	goto a
v:
	g = e
	f = 8562
	goto a
u:
	g = e
	f = 8561
	goto a
D:
	g = e
	f = 8541
	goto a
y:
	if c == 65293 {
		goto D
	}
	if c != 65340 {
		goto C
	}
	g = e
	f = 8512
	goto a
z:
	F = f
	goto A
B:
	o = 84
	p = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o <= p {
		goto E
	}
	q = (o + p) >> 1
	G = q << 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[129]))))
	if uint32(c) < uint32(H) {
		goto F
	}
	if uint32(H) < uint32(c) {
		goto G
	}
	r = G + 55593762
H:
	if r != 0 {
		goto I
	}
	s = 388
	t = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s <= t {
		goto J
	}
	u = (s + t) >> 1
	I = u << 2
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[130]))))
	if uint32(c) < uint32(J) {
		goto K
	}
	if uint32(J) < uint32(c) {
		goto L
	}
	v = I + 55595634
M:
	if v == 0 {
		goto N
	}
	K = v
	L = 37665
O:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	O = 94
	P = base.I32_div_u_s(N, O)
	i = P<<8 + (N-P*O+L)&65535
	goto g
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag
	m.StepsLeft = b - 1
	Fn22145(m, c, 14042, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	m.StepsLeft = b - 1
	ak = Fn21898(m, l2, d+12, d+8, l)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == 0 {
		goto f
	}
	goto e
E:
	r = 0
	goto H
F:
	o = q
	goto i
G:
	p = q + 1
	goto i
I:
	K = r
	L = 11553
	goto O
J:
	v = 0
	goto M
K:
	s = u
	goto j
L:
	t = u + 1
	goto j
m:
	R = x - base.B2i32(uint32(x) < 96) + 32
	goto n
o:
	T = 113
	goto p
}
func Fn22733(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, ac, z, n, ad, g, o, ae, af, ag, A, h int32
	var e, p, q, ah, ai, r, B, C, s, aj, D, ak, al, E, am, an int32
	var ao, t, ap, aq, ar, d, i, u, as, at, F, G, H, au, I, J int32
	var K, av, v, L, aw, j, N, ax, O, ay, az, aA, w, aB, aC, aD int32
	var aE, f, k, x, P, aF, Q, R, S, aG, y, T, aH, l, U, aI int32
	var V, aJ, aK, aL, aM, W, aN, aO, X, aP, aQ int32
	var aR, aS, aT int64
	_, _, _ = ak, aK, aP
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 15
	m.StepsLeft = b - 1
	ab = Fn730(m, aa, 8807536, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	n = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if base.B2i32(z&1 == n)|base.B2i32(o <= n) == n {
		goto h
	}
	O = 0
	if z&1|base.B2i32(o <= O) == O {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	aK = Fn739(m, l1, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = aM - 16
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aN
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(W))) = aT
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	aO = *(*int32)(unsafe.Add(a, _consts[132]))
	X = 0
	m.StepsLeft = b - 1
	aP = Fn547(m, aO, X, 8764311, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae&4 != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = A + 16
	e = 0
	p = A
	q = ag * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ah != 0 {
		goto n
	}
	C = e
o:
	s = 24
	h = h + s
	e = C
	p = p + s
	q = q - s
	goto l
d:
	m.StepsLeft = b - 1
	am = Fn22726(m, c+16, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = aq
	i = 0
	u = ap
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if as&4 != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = at
	G = i
	H = d + 24
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au != 0 {
		goto s
	}
t:
	d = H
	i = G
	u = u - 1
	goto p
k:
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = af
	goto d
m:
	if 2147483647 <= uint32(e) {
		goto j
	}
	E = e + 1
	goto d
u:
	aj = *(*int32)(unsafe.Add(a, _consts[132]))
	D = 0
	m.StepsLeft = b - 1
	ak = Fn547(m, aj, D, 8466689, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	goto u
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ai != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r < 0 {
		goto e
	}
	if uint32(e) < uint32(r) {
		goto v
	}
	B = e
w:
	C = B
	goto o
v:
	B = r
	goto w
q:
	F = i
	G = i + 1
	H = d + 16
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&65280 == 0 {
		j = d
		goto f
	}
	if I&255 == 10 {
		goto x
	}
	v = d
y:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	j = v
f:
	aR = *(*int64)(unsafe.Add(a, uint32(j)))
	N = ar + F<<4
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(N))) = aR
	goto t
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = J + 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if av == 0 {
		j = K
		goto f
	}
	v = K
	goto y
i:
	m.StepsLeft = b - 1
	ay = Fn22726(m, c+16, o)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = aC
	k = 0
	x = aD
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto c
	}
	P = f + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aF != 0 {
		goto A
	}
	V = k
B:
	f = f + (aB<<1&8 ^ 24)
	k = V
	x = x - 1
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&65280 == 0 {
		l = f
		goto g
	}
	if Q&255 == 10 {
		goto C
	}
	y = f
D:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
	l = y
g:
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	U = aE + k<<4
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(U))) = aS
	V = k + 1
	goto B
C:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = R + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if aG == 0 {
		l = S
		goto g
	}
	y = S
	goto D
}
func Fn22918(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, d, t, N, u, O, P, c, j, Q, R, v, S, T, w int32
	var x, y, z, U, V, W, X, A, e, Y, B, Z, aa, ab, k, ac int32
	var ad, ae, af, C, ag, D, ah, ai, aj, ak, f, g, al, E, am, an int32
	var ao, ap, h, aq, ar, as, at, F, au, G, av, aw, ax, ay, az, aA int32
	var H, aB, I, aC, aD, aE, l, J, n, o, p, i, K, q, r, aF int32
	var aG int32
	_ = ax
	s = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	t = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != t {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(P-8)))
	j = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 4 {
		goto h
	}
	v = 1
	m.StepsLeft = b - 1
	S = Fn717(m, j, d+12, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto c
	}
	w = 9
	x = j
	y = v
i:
	z = 0
	m.StepsLeft = b - 1
	Fn693(m, w, y, z, z, x)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	V = int32(*(*uint16)(unsafe.Add(a, _consts[133])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if X != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch C - 3 {
	case 0:
		goto m
	default:
	case 5:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 16:
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	if I == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aD = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, C, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	switch aD + 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		goto a
	}
g:
	u = 1
	m.StepsLeft = b - 1
	Fn692(m, u, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		w = t
		x = s
		y = s
		goto i
	}
b:
	m.StepsLeft = b
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	goto c
j:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	e = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == A {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4685(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto k
x:
	m.StepsLeft = b - 1
	Fn4424(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto d
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8754695, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aA&32 != 0 {
		goto y
	}
	H = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto a
t:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+38)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	goto a
q:
	m.StepsLeft = b - 1
	an = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aq&64 == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn757(m, l1, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if at == 0 {
		goto a
	}
	F = c + 72
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if au != 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ax = Fn4606(m, aw, F)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	g = Fn5034(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if f != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(am)
	goto a
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	goto a
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	goto a
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto a
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ag&1 != 0 {
		goto G
	}
	D = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto a
G:
	D = 3
	goto H
E:
	base.MemoryCopy(m, E, ak, f)
	goto F
A:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	goto B
C:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
	goto D
y:
	H = 3
	goto z
u:
	m.StepsLeft = b - 1
	Fn22901(m, c, 0, 8967010, 8502343)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
w:
	m.StepsLeft = b - 1
	Fn22901(m, c, 0, 8967010, 8672365)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
v:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if base.B2i32(l == 0)|base.B2i32(l != J) != 0 {
		q = l
		r = J
		goto e
	}
	n = c + 33
	o = 8971416
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if i == 0 {
		q = i
		r = p
		goto e
	}
	K = 1
	if i == p {
		n = n + K
		o = o + K
		goto I
	}
	q = i
	r = p
e:
	if q-r != 0 {
		goto J
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
J:
	m.StepsLeft = b - 1
	Fn22902(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn23071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, j, C, D, d, k, E, l, F, G, H, I int32
	var J, n, K, L, o, N, p, g, O, q, P, Q, R, S, T, U int32
	var r, f, s, V, W, X, t, Y, Z, aa, e, ab, ac, ad, u, v int32
	var h, ae, af, w, i, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, x, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU int64
	_, _, _, _, _, _, _, _ = F, K, am, au, az, aI, aL, aR
	y = m.G0
	c = y - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 104
	m.StepsLeft = b - 1
	A = Fn730(m, z, 8836230, c+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = j - D
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if H != 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if I&128 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[137]))
	n = 0
	m.StepsLeft = b - 1
	K = Fn547(m, J, n, 8647234, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	l = 0
	m.StepsLeft = b - 1
	F = Fn547(m, E, l, 8461540, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 12288
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	if N&64 != 0 {
		goto h
	}
	p = 262
i:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = p
	g = c + 168
	O = *(*int32)(unsafe.Add(a, _consts[138]))
	q = c - -64
	m.StepsLeft = b - 1
	P = Fn740(m, g, O, 2, q, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	S = Fn740(m, c+152, R, 1, g, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	r = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if f == r {
		e = r
		goto d
	}
	s = 0
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if V == s {
		e = s
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = W
	aU = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X&64 != 0 {
		goto j
	}
	t = 262
k:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	Y = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	Z = Fn740(m, c+136, Y, 2, q, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto l
	}
	e = 1
d:
	m.StepsLeft = b - 1
	ab = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ad
	u = c + 136
	v = c + 152
	if e != 0 {
		goto m
	}
	h = v
n:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = af
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = w
	m.StepsLeft = b - 1
	i = Fn3076(m, w)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = i
	if i == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+237)))
	if ap&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn23006(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4702(m, c+152)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	au = Fn3174(m, i, 3)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	az = Fn547(m, ay, 0, 8673766, c+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
h:
	p = 6
	goto i
l:
	m.StepsLeft = b - 1
	Fn4702(m, c+152)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
j:
	t = 6
	goto k
m:
	h = u
	goto n
o:
	m.StepsLeft = b - 1
	Fn4702(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e != 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	al = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	am = Fn547(m, al, 0, 8707619, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4702(m, u)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
e:
	m.StepsLeft = b - 1
	aB = Fn22479(m, h, 14902, c+112)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, c+152)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aB == 0 {
		goto t
	}
	if e != 0 {
		goto u
	}
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	aR = Fn3174(m, aQ, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn4702(m, c+136)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
t:
	if e != 0 {
		goto v
	}
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(aF)+184)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aI = Fn23173(m, aH, c+188)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	aK = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	aL = Fn547(m, aK, 0, 8527715, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn4986(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn4702(m, c+136)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto w
u:
	m.StepsLeft = b - 1
	Fn4702(m, c+136)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23089(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, B, C, d, h, D, i, E, F, j, k, G, H, l int32
	var I, J, K, n, L, N, O, P, Q, e, R, S, o, T, p, U int32
	var V, W, X, Y, q, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r int32
	var s, f, aj, ak, al, am, an, ao, ap, aq, ar, as, at, t, au, u int32
	var av, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF, w, aG, aH, aI int32
	var x, aJ, aK, aL, aM, y, aN, aO, aP, z, aQ, aR, aS, aT, aU int32
	_, _, _, _, _, _, _, _, _, _, _ = E, I, L, ah, an, aq, aw, aB, aL, aO, aR
	A = m.G0
	c = A - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = g - C
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto g
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h)+236)))
	k = j & 128
	G = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if k|base.B2i32(G != 1) == 0 {
		goto h
	}
	if k != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 132
	m.StepsLeft = b - 1
	P = Fn725(m, O, 8617486, c+112)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 136
	m.StepsLeft = b - 1
	aE = Fn730(m, aD, 8851131, c+96)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+237)))
	if aG&1 == 0 {
		y = w
		goto d
	}
	m.StepsLeft = b - 1
	aH = Fn23006(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH != -1 {
		y = x
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	aL = Fn547(m, aK, 0, 8673766, c+80)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
g:
	D = *(*int32)(unsafe.Add(a, _consts[135]))
	i = 0
	m.StepsLeft = b - 1
	E = Fn547(m, D, i, 8461540, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	H = *(*int32)(unsafe.Add(a, _consts[137]))
	l = 0
	m.StepsLeft = b - 1
	I = Fn547(m, H, l, 8399931, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[137]))
	if j&64 != 0 {
		goto k
	}
	n = 8667041
l:
	m.StepsLeft = b - 1
	L = Fn547(m, K, 0, n, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	n = 8666687
	goto l
j:
	m.StepsLeft = b - 1
	e = Fn3247(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8769976, c+48)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	q = Fn104(m, W, 8617313, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[137]))
	v = 0
	m.StepsLeft = b - 1
	aB = Fn547(m, aA, v, 8616555, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn24569(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+237)))
	if ab&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn23006(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	ah = Fn547(m, ag, 0, 8673766, c+32)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if r <= 0 {
		goto o
	}
	s = r
p:
	m.StepsLeft = b - 1
	f = Fn3199(m, q, s)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aq = Fn23174(m, ap, f, 0, c+140)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if as&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	t = at - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if u != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	s = -1
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	an = Fn547(m, am, 0, 9022858, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	av = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	aw = Fn547(m, av, 0, 8527715, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4986(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	aO = Fn23174(m, y, aN, 0, c+140)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	aQ = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	aR = Fn547(m, aQ, 0, 8527715, c - -64)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn4986(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, q, r, am, C, ba, D, an, E, F, bb, ao, bc, ap, h, s int32
	var aq, i, t, ar, G, bd, H, as, I, J, be, at, bf, au, j, u int32
	var av, aw, ax, v, w, ay, K, bg, L, az, N, O, bh, aA, bi, aB int32
	var k, x, aC, l, g, c, P, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, y, Q int32
	var n, aZ, bj, o, bk, e, R, a0, S, T, U, z, a1, V, W, X int32
	var a2, Y, Z, aa, A, a3, ab, ac, ad, bl, a4, p, ae, a5, af, ag int32
	var ah, B, a6, ai, aj, a7, f, a8, bm, bn, bo, a9, ak int32
	var bp int64
	_ = bn
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al != 0 {
		l = l1
		g = al
		goto e
	}
	q = 8871566
	r = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn24548(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q == am {
		goto m
	}
	C = am - q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[142]))))
	if ba != 0 {
		h = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[143]))
	if D == 0 {
		h = r
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if an == 0 {
		h = r
		goto b
	}
	E = an
	F = D + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bb = Fn24558(m, q, E, C)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap != 0 {
		E = ap
		F = F + 4
		goto n
	}
	h = r
b:
	s = h
q:
	if s != 0 {
		goto r
	}
s:
	i = l0*12 + 56378080
	t = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn24548(m, i, 61)
	a = m.M
	b = m.StepsLeft
	if i == ar {
		goto t
	}
	G = ar - i
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+G))))
	if bd != 0 {
		j = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[143]))
	if H == 0 {
		j = t
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if as == 0 {
		j = t
		goto c
	}
	I = as
	J = H + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	be = Fn24558(m, i, I, G)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto v
	}
w:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au != 0 {
		I = au
		J = J + 4
		goto u
	}
	j = t
c:
	u = j
x:
	if u != 0 {
		goto y
	}
z:
	aw = 67
	ax = 8931957
	v = 8882333
	w = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn24548(m, v, 61)
	a = m.M
	b = m.StepsLeft
	if v == ay {
		goto A
	}
	K = ay - v
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[144]))))
	if bg != 0 {
		k = w
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[143]))
	if L == 0 {
		k = w
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az == 0 {
		k = w
		goto d
	}
	N = az
	O = L + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bh = Fn24558(m, v, N, K)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if aB != 0 {
		N = aB
		O = O + 4
		goto B
	}
	k = w
d:
	x = k
E:
	if x == 0 {
		c = ax
		P = aw
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aC == 0 {
		c = ax
		P = aw
		goto g
	}
	l = x
	g = aC
e:
	if g == 47 {
		y = l
		Q = g
		n = 0
		goto F
	}
	c = l
	P = g
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(aD == 0)|base.B2i32(aD == 47) != 0 {
		d = 1
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if base.B2i32(aE == 0)|base.B2i32(aE == 47) != 0 {
		d = 2
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if base.B2i32(aF == 0)|base.B2i32(aF == 47) != 0 {
		d = 3
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if base.B2i32(aG == 0)|base.B2i32(aG == 47) != 0 {
		d = 4
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if base.B2i32(aH == 0)|base.B2i32(aH == 47) != 0 {
		d = 5
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if base.B2i32(aI == 0)|base.B2i32(aI == 47) != 0 {
		d = 6
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if base.B2i32(aJ == 0)|base.B2i32(aJ == 47) != 0 {
		d = 7
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(aK == 0)|base.B2i32(aK == 47) != 0 {
		d = 8
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if base.B2i32(aL == 0)|base.B2i32(aL == 47) != 0 {
		d = 9
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if base.B2i32(aM == 0)|base.B2i32(aM == 47) != 0 {
		d = 10
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if base.B2i32(aN == 0)|base.B2i32(aN == 47) != 0 {
		d = 11
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if base.B2i32(aO == 0)|base.B2i32(aO == 47) != 0 {
		d = 12
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if base.B2i32(aP == 0)|base.B2i32(aP == 47) != 0 {
		d = 13
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if base.B2i32(aQ == 0)|base.B2i32(aQ == 47) != 0 {
		d = 14
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if base.B2i32(aR == 0)|base.B2i32(aR == 47) != 0 {
		d = 15
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if base.B2i32(aS == 0)|base.B2i32(aS == 47) != 0 {
		d = 16
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if base.B2i32(aT == 0)|base.B2i32(aT == 47) != 0 {
		d = 17
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if base.B2i32(aU == 0)|base.B2i32(aU == 47) != 0 {
		d = 18
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if base.B2i32(aV == 0)|base.B2i32(aV == 47) != 0 {
		d = 19
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if base.B2i32(aW == 0)|base.B2i32(aW == 47) != 0 {
		d = 20
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if base.B2i32(aX == 0)|base.B2i32(aX == 47) != 0 {
		d = 21
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if base.B2i32(aY == 0)|base.B2i32(aY == 47) != 0 {
		d = 22
		goto a
	}
	d = 23
a:
	y = c
	Q = P
	n = d
F:
	aZ = 8931957
	if Q == 46 {
		o = aZ
		goto h
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y+n))))
	if bj != 0 {
		o = aZ
		goto h
	}
	if Q != 67 {
		e = y
		goto G
	}
	o = y
h:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bk == 0 {
		ad = o
		goto i
	}
	e = o
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if base.B2i32(R == 0)|base.B2i32(R != a0) != 0 {
		V = R
		W = a0
		goto j
	}
	S = e + 1
	T = 8931958
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if z == 0 {
		V = z
		W = U
		goto j
	}
	a1 = 1
	if z == U {
		S = S + a1
		T = T + a1
		goto H
	}
	V = z
	W = U
j:
	if V-W == 0 {
		ad = e
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if base.B2i32(X == 0)|base.B2i32(X != a2) != 0 {
		ab = X
		ac = a2
		goto k
	}
	Y = e + 1
	Z = 8825507
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if A == 0 {
		ab = A
		ac = aa
		goto k
	}
	a3 = 1
	if A == aa {
		Y = Y + a3
		Z = Z + a3
		goto I
	}
	ab = A
	ac = aa
k:
	if ab-ac != 0 {
		goto J
	}
	ad = e
i:
	if l0 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return 0
m:
	s = 0
	goto q
M:
	h = ao + 1
	goto b
o:
	ao = E + C
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bc == 61 {
		goto M
	}
	goto p
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		l = s
		g = aq
		goto e
	}
	goto s
t:
	u = 0
	goto x
N:
	j = at + 1
	goto c
v:
	at = I + G
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bf == 61 {
		goto N
	}
	goto w
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		l = u
		g = av
		goto e
	}
	goto z
A:
	x = 0
	goto E
O:
	k = aA + 1
	goto d
C:
	aA = N + K
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bi == 61 {
		goto O
	}
	goto D
f:
	m.StepsLeft = b
	return ak
J:
	a4 = *(*int32)(unsafe.Add(a, _consts[147]))
	if a4 != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	f = Fn24568(m, 36)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto R
	}
S:
	if l0|f != 0 {
		goto T
	}
	a9 = 56377604
U:
	ak = a9
	goto f
K:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bl == 46 {
		ak = 56377604
		goto f
	}
	goto L
P:
	p = a4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if base.B2i32(ae == 0)|base.B2i32(ae != a5) != 0 {
		ai = ae
		aj = a5
		goto l
	}
	af = e + 1
	ag = p + 9
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if B == 0 {
		ai = B
		aj = ah
		goto l
	}
	a6 = 1
	if B == ah {
		af = af + a6
		ag = ag + a6
		goto W
	}
	ai = B
	aj = ah
l:
	if ai-aj == 0 {
		ak = p
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if a7 != 0 {
		p = a7
		goto V
	}
	goto Q
R:
	bp = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	a8 = f + 8
	if n != 0 {
		goto X
	}
Y:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+n))) = uint8(bm)
	bn = 74433420
	bo = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	*(*int32)(unsafe.Add(a, _consts[147])) = f
	goto S
X:
	base.MemoryCopy(m, a8, e, n)
	goto Y
T:
	a9 = f
	goto U
}
