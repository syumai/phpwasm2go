package p21

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p15"
	"math"
	"unsafe"
)

func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aA, f, o, S, T, aB, h, aC, aD, x, y, aE, z, aF, p int32
	var A, B, aG, U, C, V, W, aH, aI, q, D, aJ, g, E, aK, i int32
	var aL, aM, e, aN, r, aO, s, aP, X, t, aQ, F, j, Y, Z, aa int32
	var ab, G, ac, ad, ae, H, af, ag, aR, n, k, c, aS, ah, ai, aj int32
	var aT, aU, I, J, aV, ak, K, al, u, v, aW, am, aX, aY, an, L int32
	var ao, N, O, aZ, a0, ap, a1, aq, a2, d, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, ar, bb, bc, bd, as, be, at, bf, au, bg, w, bh, bi, l int32
	var av, P, bj, bk, Q, aw, ax, ay, bl, bm, az, bn int32
	_, _, _ = aL, aT, a6
	R = 0
	aA = m.G0
	f = aA - 32
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto m
	}
n:
	T = o
o:
	aB = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.StepsLeft = b - 1
	h = Fn4409(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, h)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = o
	y = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	z = Fn4873(m, y)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = o
	A = z
	B = R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto s
	}
	U = o + 88
	C = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < C {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, z)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if l3 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+16))
	l = bi
	av = 0
	P = bh
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bj&4 != 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = bk
	aw = l + 24
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if base.B2i32(ax == 12)|base.B2i32(ax == 0) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ay = Fn4439(m, h, Q, l)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if bm == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bn + 1
g:
	l = aw
	av = Q
	P = P - 1
	goto v
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S != 0 {
		T = S
		goto o
	}
	goto n
a:
	m.StepsLeft = b
	return 0
q:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	x = aE
	y = y + 4
	goto p
y:
	m.StepsLeft = b
	return h
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	p = aG
	A = A + 4
	B = B + 1
	goto r
u:
	V = C - 1
	W = *(*int32)(unsafe.Add(a, uint32(z+V<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)+108))
	aI = *(*int32)(unsafe.Add(a, uint32(W)+104))
	q = aI
	D = aH * 24
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		C = V
		goto t
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if aJ == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&16 != 0 {
		goto b
	}
	if E&512 != 0 {
		goto A
	}
B:
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&2 == 0 {
		d = i
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn4664(m, i, f+16, f+12, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e&3 == 0 {
		j = e
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aN == 0 {
		goto C
	}
	r = e + 1
	if r&3 == 0 {
		j = r
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		n = r
		goto e
	}
	s = e + 2
	if s&3 == 0 {
		j = s
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP == 0 {
		n = s
		goto e
	}
	X = 3
	t = e + X
	if t&X == 0 {
		j = t
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aQ == 0 {
		n = t
		goto e
	}
	F = e + 4
	if F&3 != 0 {
		n = F
		goto e
	}
	j = F
d:
	Y = j - 5
	Z = j - 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	G = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = G
		goto D
	}
	ae = ab
	H = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aR != 0 {
		ae = ag
		H = H + af
		goto E
	}
	n = ag
e:
	k = n - e
F:
	m.StepsLeft = b - 1
	c = Fn4873(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ah = c + 16
	if k != 0 {
		goto G
	}
H:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ah))) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == ai {
		goto I
	}
	I = aj
J:
	J = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(J+(aV|I)<<2)))
	if ak == -1 {
		goto h
	}
	K = ak + J
	al = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if al == c {
		N = K
		goto i
	}
	u = K
	v = al
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aW != I) != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != aX {
		goto j
	}
	m.StepsLeft = b - 1
	aY = Fn6380(m, v+16, c+16, am)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		N = u
		goto i
	}
j:
	an = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if an == -1 {
		goto h
	}
	L = an + J
	ao = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ao != c {
		u = L
		v = ao
		goto K
	}
	N = L
i:
	O = N
L:
	if O == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if a0&1 == 0 {
		goto k
	}
	d = c
c:
	if l1 != 0 {
		goto M
	}
N:
	if l2 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	m.StepsLeft = b - 1
	a6 = Fn4437(m, h, d, f+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
l:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d == bd {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as&64 != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	at = be - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto b
	}
	if as&128 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	au = 24
	q = q + au
	D = D - au
	goto z
A:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aK == 0 {
		goto b
	}
	goto B
C:
	k = 0
	goto F
G:
	base.MemoryCopy(m, ah, e, k)
	goto H
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		d = i
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		d = i
		goto c
	}
	if ap&128 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = i
	goto c
I:
	m.StepsLeft = b - 1
	aT = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = aU
	goto J
h:
	O = 0
	goto L
R:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	d = i
	goto c
M:
	m.StepsLeft = b - 1
	a3 = Fn4295(m, l0, d, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto l
	}
	goto N
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a8)+8)))
	if a9 == 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	ar = Fn4442(m, h, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(ar))) = l0 + bc
	goto l
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if a5 == 0 {
		goto S
	}
	goto P
T:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba | 32
	goto U
Q:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	m.G0 = f + 32
	goto y
w:
	Q = av
	aw = l + 16
	goto x
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, e, L, p, N, O, c, A, i, P, Q, B, R, S, T int32
	var U, j, C, q, V, k, g, h, l, n, W, X, Y, D, Z, aa int32
	var ab, r, E, ac, ad, ae, F, G, s, t, u, af, ag, v, w, H int32
	var I, x, y, ah, ai, aj, ak, al, d, z, am, an, ao, J, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var o, aC int64
	_, _, _, _, _, _, _ = R, ac, al, aq, as, aw, ay
	f = 0
	K = m.G0
	e = K - 160
	m.G0 = e
	if l4 != 0 {
		goto e
	}
	j = f
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if C == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn4873(m, C<<4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = 0
	g = f
	h = f
	l = l2 + 32
	n = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(W) <= uint32(k) {
		s = q
		t = g
		u = h
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn232(m, e, l2, k, l3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto i
	}
	v = q
	w = g
	H = h
	I = -1
j:
	x = v
	y = H
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4547(m, x)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = x + 16
	y = y - 1
	goto k
e:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-p) <= 239 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = p + 240
	c = p
	A = f
n:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = o
	P = 60
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	B = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Q
	R = 11295648
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	base.MemoryFill(m, B, i, int32(156))
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U<<30&-2147483648 | 262144
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	j = c
	goto f
m:
	m.StepsLeft = b - 1
	N = Fn3126(m, 240)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		c = N
		A = 262144
		goto n
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	af = Fn708(m, l0, l1, u, s, t)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = s
	w = t
	H = u
	I = af
	goto j
g:
	s = 0
	t = f
	u = f
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		goto o
	}
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aC
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ae
	F = g
	G = h + 1
p:
	k = k + 1
	g = F
	h = G
	l = l + 24
	n = n + 16
	goto h
o:
	if g == 0 {
		goto q
	}
	r = g
	E = D
r:
	m.StepsLeft = b - 1
	ac = Fn4439(m, r, E, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = r
	G = h
	goto p
q:
	m.StepsLeft = b - 1
	Z = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	r = Z
	E = ab
	goto r
l:
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if w != 0 {
		goto s
	}
t:
	if l4 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	if ak&4 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = j
b:
	m.G0 = e + 160
	m.StepsLeft = b
	return I
s:
	m.StepsLeft = b - 1
	Fn4465(m, w)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
u:
	al = 11295640
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, _consts[1])) = am
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = an
	*(*int32)(unsafe.Add(a, _consts[3])) = z
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = ao - d
	if J == 16384 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	if 31 < uint32(au) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	if J == av {
		aw = 11296748
		ax = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
		*(*int32)(unsafe.Add(a, _consts[6])) = d
		ay = 11296752
		az = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, _consts[4])) = az + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
v:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if 31 < uint32(ap) {
		goto d
	}
	aq = 11296756
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	as = 11296760
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = at + 1
	goto b
}
func Fn427(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, g, aa, ab, c, ac, y, ad, ae, af, e, ag, ah, ai, z, aj int32
	var A, ak, f, B, al, am, k, an, d, ao, p, C, q, l, n, D int32
	var r, E, F, ap, s, h, G, aq, ar, H, as, at, I, J, au, K int32
	var av, L, N, t, O, P, Q, i, u, o, v, w, R, S, aw, x int32
	var j, T, ax, ay, U, az, aA, V, W, X, Y, aB, aC, aD int32
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ac&1 == 0 {
		goto c
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4371(m, y, 8484555, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if af&2 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8392257, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z&64 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	if z&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	m.StepsLeft = b - 1
	B = Fn4409(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	Fn4415(m, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = ao + p<<4
	if uint32(f) <= uint32(k) {
		goto h
	}
	q = k
	l = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = C + l
	if q != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(J)+60))
	K = 4
	av = *(*int32)(unsafe.Add(a, uint32(J)+44))
	L = n
	N = k
	t = c + au<<(uint(K)%32) + av<<(uint(K)%32) + 48
	O = k + p
k:
	P = f - N
	if uint32(P) <= uint32(f) {
		goto l
	}
	Q = 0
m:
	i = 0
	u = Q
	o = 0 - O
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto o
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	Y = X - o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC - aB - o
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = f
	goto a
h:
	L = C
	N = 0
	t = c + 48
	O = p
	goto k
j:
	D = c + l
	r = *(*int32)(unsafe.Add(a, uint32(D+56)))
	if r == 0 {
		goto p
	}
	E = D + 48
	if r&255 == 10 {
		goto q
	}
	s = r
	h = E
r:
	if s&65280 != 0 {
		goto s
	}
	H = s
t:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	*(*int32)(unsafe.Add(a, uint32(n+4))) = as
	I = H
u:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = I
	q = q - 1
	l = l + 16
	goto i
p:
	I = 1
	goto u
q:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+16))
	s = ap
	h = F + 8
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = ar
	goto t
l:
	Q = P
	goto m
o:
	v = i + L
	w = *(*int32)(unsafe.Add(a, uint32(i+t+8)))
	if w == 0 {
		goto v
	}
	R = i + t
	if w&255 == 10 {
		goto w
	}
	x = w
	j = R
x:
	if x&65280 != 0 {
		goto y
	}
	U = x
z:
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	*(*int32)(unsafe.Add(a, uint32(v+4))) = az
	V = U
A:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = V
	W = 1
	i = i + 16
	u = u - W
	o = o - W
	goto n
v:
	V = 1
	goto A
w:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aw = *(*int32)(unsafe.Add(a, uint32(S)+16))
	x = aw
	j = S + 8
	goto x
y:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = ay
	goto z
}
func Fn591(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, e, N, O, p, P, t, Q, R, u, S, T, U, l, V int32
	var W, v, X, w, Y, Z, aa, ab, x, y, g, n, z, q, A, B int32
	var ac, ad, ae, C, af, ag, ah, ai, f, aj, r, ak, D, o, al, am int32
	var an, ao, ap, h, aq, ar, E, i, as, at, F, au, G, av, aw, ax int32
	var H, I, j, k, J, K, ay, az, aA, L, s int32
	c = l0
	b = l1
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch e + -64 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if e&128 != 0 {
		goto f
	}
	if e != 3 {
		goto g
	}
	an = 3
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(an)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto h
	}
	E = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto j
	}
	F = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c = av
	b = G
	goto c
a:
	m.StepsLeft = d
	return s
l:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(e)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	H = 8
	I = int32(uint32(e)>>6) & 1020
	j = 0
	k = b + I + H
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if j == I {
		s = k
		goto a
	}
	J = j + b
	K = j + (c + H)
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 0
	L = k
o:
	j = j + 4
	k = L
	goto m
e:
	T = 65
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(U)
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if V&64 != 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	v = 262
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if X&65534 == 64 {
		goto r
	}
	w = 4
s:
	Y = *(*int32)(unsafe.Add(a, uint32(c+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	s = b + 24
	goto a
d:
	N = 64
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(N)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(O)
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if t&65280 != 0 {
		goto t
	}
u:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if R&65534 == 64 {
		goto v
	}
	u = 4
w:
	S = *(*int32)(unsafe.Add(a, uint32(c+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	m.StepsLeft = d
	return b + 24
t:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	goto u
v:
	u = 20
	goto w
p:
	v = 6
	goto q
r:
	w = 20
	goto s
f:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(e)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	x = 12
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = b + y<<2 + x
	n = x
	z = y
	q = 0
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(z) <= uint32(q) {
		s = g
		goto a
	}
	A = b + n
	B = c + n
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = g
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = C
	n = n + 4
	z = af
	q = q + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = d - 1
	ae = Fn591(m, ad, g)
	a = m.M
	d = m.StepsLeft
	C = ae
	goto z
g:
	if e != 66 {
		goto l
	}
	ag = 66
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj == 2 {
		goto A
	}
B:
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
b:
	m.StepsLeft = d
	return b + 12
A:
	r = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if r != 0 {
		goto C
	}
D:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = D
	goto B
C:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
	goto D
h:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aq&64 == 0 {
		goto E
	}
F:
	E = h
	goto i
E:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	goto F
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if as&64 == 0 {
		goto G
	}
H:
	F = i
	goto k
G:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
	goto H
n:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = k
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = d - 1
	aA = Fn591(m, az, k)
	a = m.M
	d = m.StepsLeft
	L = aA
	goto o
}
func Fn838(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, Y, aU, w, aV, Z, aa, aW, ab, f, ac, aX, x, aY, y int32
	var aZ, z, a0, A, a1, G, i, ad, ae, af, ag, H, ah, ai, aj, I int32
	var ak, al, a2, l, am, an, ao, a3, ap, aq, ar, a4, n, as, at, au int32
	var av, o, p, q, r, a5, a6, a7, a8, B, aw, ax, a9, J, K, s int32
	var ba, bb, bc, bd, be, bf, L, bg, bh, bi, h, N, bj, t, ay, az int32
	var bk, c, bl, aA, j, bm, aB, aC, aD, aE, bn, u, O, aF, d, P int32
	var v, e, aG, bo, bp, bq, br, bs, bt, bu, bv, g, aH, k, bw, aI int32
	var Q, bx, aJ, R, by, aK, S, bz, aL, T, bA, aM, U, bB, aN, aO int32
	var bC, V, aP, bD, aQ, aR, C, bE, W, bF, bG, D, X, aS, bH, bI int32
	var bJ, aT, bK, bL, bM, bN, bO, bP, bQ int32
	_, _ = bc, bM
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-4) <= 4294967292 {
		goto t
	}
	w = l0 + 48
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aV != 6 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab != 0 {
		f = ab
		goto i
	}
	an = 0
v:
	ao = 1
	if F == ao {
		goto w
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch a3 - 2 {
	case 0:
		goto x
	case 1:
		n = ao
		goto j
	default:
	}
	ap = 2
	aq = l0 - -64
	m.StepsLeft = b - 1
	ar = Fn682(m, aq, ap)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ar == 2 {
		goto y
	}
	n = base.B2i32(ar != 0)
j:
	as = 3
	if F != as {
		B = n
		goto e
	}
	at = l0 + 80
	au = 9
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == au {
		goto z
	}
	if av == 1 {
		B = n
		goto e
	}
	o = au
	p = at
	q = as
	r = 15
b:
	m.StepsLeft = b - 1
	Fn661(m, o, q, 0, r, p)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	s = Fn3062(m, an+16, 8444133, 776, 0, J)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if s == 0 {
		goto A
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+56)))
	if bb != 7 {
		goto B
	}
	m.StepsLeft = b - 1
	be = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	L = *(*int32)(unsafe.Add(a, uint32(s)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+20))
	h = bh
	N = bi
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	bM = Fn3023(m, s, 3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	if aw != 0 {
		J = aw
		K = B
		goto f
	}
	m.StepsLeft = b - 1
	ax = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ax
	J = ax
	K = B
	goto f
z:
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	a7 = Fn84(m, at, 8398808, a6)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	J = a7
	K = n
	goto f
t:
	Y = 1
	m.StepsLeft = b - 1
	Fn660(m, Y, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU == 0 {
		o = Y
		p = E
		q = E
		r = E
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	ac = 16
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = f + ac
	if x&3 == 0 {
		i = x
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aY == 0 {
		goto E
	}
	y = f + 17
	if y&3 == 0 {
		i = y
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aZ == 0 {
		l = y
		goto d
	}
	z = f + 18
	if z&3 == 0 {
		i = z
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a0 == 0 {
		l = z
		goto d
	}
	A = f + 19
	if A&3 == 0 {
		i = A
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a1 == 0 {
		l = A
		goto d
	}
	G = f + 20
	if G&3 != 0 {
		l = G
		goto d
	}
	i = G
c:
	ad = i - 5
	ae = i - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	ag = ad + af
	H = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = H
		goto F
	}
	aj = ag
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a2 != 0 {
		aj = al
		I = I + ak
		goto G
	}
	l = al
d:
	am = l - x
H:
	if aX == am {
		an = f
		goto v
	}
	o = 9
	p = w
	q = 1
	r = ac
	goto b
u:
	Z = 1
	m.StepsLeft = b - 1
	aa = Fn678(m, w, Z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aa != 0 {
		f = aa
		goto i
	}
	o = 9
	p = w
	q = Z
	r = 16
	goto b
E:
	am = 0
	goto H
w:
	B = 0
	goto e
x:
	n = 0
	goto j
y:
	o = 9
	p = aq
	q = 2
	r = ap
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	bc = Fn3023(m, s, 3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	h = h + (bg<<1&8 ^ 24)
	N = N - 1
	goto C
k:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bO&64 == 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn722(m, l1, t)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto g
D:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bj != 6 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == 0 {
		goto k
	}
	ay = 58
	m.StepsLeft = b - 1
	az = Fn6385(m, t+16, ay)
	a = m.M
	b = m.StepsLeft
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bk == ay {
		goto K
	}
	c = 0
L:
	if c == 0 {
		goto k
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aA)
	j = aA
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j+(c+1)))))
	aB = bm - 9
	aC = 0
	if base.B2i32(23 < uint32(aB))|base.B2i32(int32(1)<<(uint(aB)%32)&8388639 == aC) == aC {
		goto N
	}
	aD = j + c + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	u = bn + 16
	O = c - u
	aF = 0
	d = 5381
	P = aF
	v = aF
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = u + P
	aG = O + v
	if 8 <= uint32(aG) {
		goto P
	}
	k = u - v
	switch aG - 1 {
	case 0:
		goto Q
	case 1:
		aM = d
		U = k
		goto l
	case 2:
		goto R
	case 3:
		aK = d
		S = k
		goto m
	case 4:
		goto S
	case 5:
		aI = d
		Q = k
		goto n
	case 6:
		goto T
	default:
		V = d
	}
U:
	aP = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aQ = aP + (bD|V)<<2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == -1 {
		goto W
	}
	C = aR + aP
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bE != V|-2147483648 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if W == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bF != O {
		goto h
	}
	m.StepsLeft = b - 1
	bG = Fn6380(m, W+16, u, O)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		D = C
		goto o
	}
h:
	aQ = C + 12
	goto V
K:
	c = az
	goto L
N:
	j = j + 1
	goto M
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto g
X:
	if D == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4568(m, D)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	m.StepsLeft = b - 1
	Fn724(m, D, aD, bK+aT-c-j+15)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto p
P:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	g = 33
	aH = 8
	d = bo + (bp+(bq+(br+(bs+(bt+(bu+(bv+d*g)*g)*g)*g)*g)*g)*g)*g
	P = P + aH
	v = v - aH
	goto O
q:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	V = bC + aN*33
	goto U
l:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aN = bB + aM*33
	aO = U + 1
	goto q
r:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aM = bA + aL*33
	U = T + 1
	goto l
m:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aL = bz + aK*33
	T = S + 1
	goto r
s:
	by = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aK = by + aJ*33
	S = R + 1
	goto m
n:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aJ = bx + aI*33
	R = Q + 1
	goto s
T:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aI = bw + d*33
	Q = u - v + 1
	goto n
Q:
	aN = d
	aO = k
	goto q
R:
	aL = d
	T = k
	goto r
S:
	aJ = d
	R = k
	goto s
o:
	goto X
W:
	D = 0
	goto o
Y:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = X + 16
	bH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.StepsLeft = b - 1
	Fn716(m, l1, aS, c-aS, aD, bH+X-c-j+15)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto p
I:
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bP + 1
	goto J
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aR, c, s, aS, aT, X, aU, Y, aV, aW, aX, aY, Z, aZ, aa int32
	var a0, a1, H, a2, a3, ab, a4, ac, a5, a6, I, a7, ad, a8, a9, ba int32
	var j, bb, bc, k, t, ae, J, bd, l, be, af, bf, K, bg, bh, u int32
	var n, v, ag, ah, bi, g, ai, o, aj, ak, al, d, bj, am, an, bk int32
	var bl, ao, e, bm, w, bn, x, bo, ap, y, bp, L, h, aq, ar, as int32
	var at, N, au, av, aw, O, ax, ay, bq, p, P, f, z, A, Q, az int32
	var aA, br, bs, bt, bu, bv, aB, aC, aD, bw, bx, B, by, bz, bA, bB int32
	var C, bC, D, bD, aE, E, bE, R, i, aF, aG, aH, aI, S, aJ, aK int32
	var aL, T, aM, aN, bF, q, aO, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var aP, F, U, bP, r, bQ, aQ, bR, V, bS, bT, G int32
	var bU int64
	_ = bG
	W = 0
	aR = m.G0
	c = aR - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	if uint32(l0) <= 2 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bU
	if l0 != 3 {
		goto b
	}
	j = l1
r:
	if j == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	bc = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto s
	}
	k = bb + 16
t:
	t = c + 20
	if j != 0 {
		J = j
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae != 0 {
		J = ae
		goto j
	}
	u = 0
g:
	n = u
	v = W
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	s = Fn4408(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	switch l0 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if aT == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aU - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn4546(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = 775
	*(*int32)(unsafe.Add(a, _consts[13])) = s
	m.StepsLeft = b - 1
	Fn1323(m, c+24)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	a8 = Fn4881(m, ad)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	j = a8
	goto r
y:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a3 == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn4546(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[17])) = 775
	*(*int32)(unsafe.Add(a, _consts[16])) = s
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	if I == 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a7 == 0 {
		goto b
	}
	ad = I
	goto l
x:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aY == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[20]))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn4546(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, _consts[21])) = 775
	*(*int32)(unsafe.Add(a, _consts[20])) = s
	H = *(*int32)(unsafe.Add(a, _consts[22]))
	if H == 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a2 != 0 {
		ad = H
		goto l
	}
	goto b
s:
	k = 8661489
	goto t
j:
	m.StepsLeft = b - 1
	bd = Fn6400(m, J, k)
	a = m.M
	b = m.StepsLeft
	l = bd + J
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if be == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bf = Fn6388(m, l, k)
	a = m.M
	b = m.StepsLeft
	K = bf + l
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bg != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	u = l
	goto g
z:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	u = af
	goto g
A:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	u = l
	goto g
o:
	F = c + 20
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if U != 0 {
		goto B
	}
	G = 0
h:
	n = G
	v = aP
	goto u
C:
	if g != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8593637
	B = 0
p:
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bz = Fn4882(m, by, B)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bz
	if bc == 0 {
		goto E
	}
F:
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, c+44, B, c+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto G
	}
H:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4827(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aP = v + 1
	goto o
v:
	ag = 61
	m.StepsLeft = b - 1
	ah = Fn6385(m, n, ag)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bi == ag {
		goto I
	}
	g = 0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	ai = base.B2i32(l0 != 2)
	if ai == 0 {
		goto K
	}
	d = n
L:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bj != 0 {
		goto M
	}
	am = 11299204
N:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if v < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8565918, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto w
I:
	g = ah
	goto J
K:
	o = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ak = aj - 9
	al = 0
	if base.B2i32(23 < uint32(ak))|base.B2i32(int32(1)<<(uint(ak)%32)&8388639 == al) == al {
		goto P
	}
	if base.B2i32(aj == 0)|base.B2i32(o == g) != 0 {
		aP = v
		goto o
	}
	d = o
	goto L
P:
	o = o + 1
	goto O
M:
	am = 11203680
	goto N
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g + 1
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ao)
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e&3 == ao {
		h = e
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bm == 0 {
		goto Q
	}
	w = e + 1
	if w&3 == 0 {
		h = w
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bn == 0 {
		p = w
		goto d
	}
	x = e + 2
	if x&3 == 0 {
		h = x
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo == 0 {
		p = x
		goto d
	}
	ap = 3
	y = e + ap
	if y&ap == 0 {
		h = y
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bp == 0 {
		p = y
		goto d
	}
	L = e + 4
	if L&3 != 0 {
		p = L
		goto d
	}
	h = L
c:
	aq = h - 5
	ar = h - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 4
	at = aq + as
	N = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = N
		goto R
	}
	aw = at
	O = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	ay = aw + ax
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bq != 0 {
		aw = ay
		O = O + ax
		goto S
	}
	p = ay
d:
	P = p - e
T:
	if ai == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bx = Fn829(m, e, e, P)
	a = m.M
	b = m.StepsLeft
	B = bx
	goto p
Q:
	P = 0
	goto T
U:
	f = e
	z = P
	A = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = e + A
	if z == 0 {
		goto W
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aA = z - 1
	if base.B2i32(az != 37)|base.B2i32(uint32(aA) < 2) != 0 {
		goto i
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	m.StepsLeft = b - 1
	bs = Fn6298(m, br)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto i
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	m.StepsLeft = b - 1
	bu = Fn6298(m, bt)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bv = Fn830(m, f+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bv)
	aB = f + 2
	aC = z - 3
X:
	aD = 1
	f = aB + aD
	z = aC
	A = A + aD
	goto V
Y:
	B = A
	goto p
W:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bw)
	goto Y
i:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(az)
	aB = f
	aC = aA
	goto X
E:
	if d&3 == 0 {
		i = d
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB == 0 {
		goto Z
	}
	C = d + 1
	if C&3 == 0 {
		i = C
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bC == 0 {
		q = C
		goto f
	}
	D = d + 2
	if D&3 == 0 {
		i = D
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bD == 0 {
		q = D
		goto f
	}
	aE = 3
	E = d + aE
	if E&aE == 0 {
		i = E
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bE == 0 {
		q = E
		goto f
	}
	R = d + 4
	if R&3 != 0 {
		q = R
		goto f
	}
	i = R
e:
	aF = i - 5
	aG = i - 4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 4
	aI = aF + aH
	S = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = S
		goto aa
	}
	aL = aI
	T = S
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bF != 0 {
		aL = aN
		T = T + aM
		goto ab
	}
	q = aN
f:
	aO = q - d
ac:
	m.StepsLeft = b - 1
	bG = Fn829(m, d, d, aO)
	a = m.M
	b = m.StepsLeft
	goto F
Z:
	aO = 0
	goto ac
G:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn841(m, d, bK, bL, c+24)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto H
B:
	m.StepsLeft = b - 1
	bP = Fn6400(m, U, k)
	a = m.M
	b = m.StepsLeft
	r = bP + U
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bQ == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bR = Fn6388(m, r, k)
	a = m.M
	b = m.StepsLeft
	V = bR + r
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bS != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = r
	goto h
ad:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	G = aQ
	goto h
ae:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	G = r
	goto h
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Q, d, q, e, R, S, T, r, s, t, c, U, V, k, W int32
	var g, X, Y, l, u, Z, v, aa, w, ab, ac, ad, ae, af, x, ag int32
	var n, y, ah, ai, z, aj, ak, al, A, am, an, ao, ap, aq, ar, as int32
	var B, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, f, aE, h int32
	var D, E, aF, o, aG, aH, F, aI, G, aJ, p int32
	var H, I, J, K, L, N, O, P, aK, aL, aM, aN, aO, aP, aQ, i int64
	var aR, aS int64
	_, _ = ac, aH
	j = 0
	Q = m.G0
	d = Q - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = q - 8
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == j {
		goto h
	}
	r = d + 44
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	if s != 0 {
		goto i
	}
	t = 9024116
j:
	m.StepsLeft = b - 1
	c = Fn1016(m, l1, l2, r, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1108(m, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if W == 0 {
		goto e
	}
	if l3 != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(n)+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if y != 0 {
		goto l
	}
	z = 32
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_extend8_s(z)
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8432162, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn956(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	p = 0
f:
	m.G0 = d + 48
	m.StepsLeft = b
	return p
h:
	S = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn1116(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		p = j
		goto f
	}
b:
	m.StepsLeft = b
	return 0
i:
	t = s
	goto j
e:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 72
	base.MemoryCopy(m, al+A, c+A, int32(104))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(am)+196)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ao)+204)) = 0
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	if H != -9999999 {
		goto n
	}
o:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if I != -9999999 {
		goto p
	}
q:
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if J != -9999999 {
		goto r
	}
s:
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if K == -9999999 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = K
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if L != -9999999 {
		goto t
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = O
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = O
d:
	P = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if P != -9999999 {
		goto u
	}
v:
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	if aK != 1970 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aL != 1 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aM != 1 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aN != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if aO != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if aP != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if aQ != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if aw != 1 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn938(m, az, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn956(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn953(m, aC, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = m.G0
	h = aE - 16
	m.G0 = h
	i = *(*int64)(unsafe.Add(a, uint32(f)+176))
	D = *(*int32)(unsafe.Add(a, uint32(f)+68))
	E = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+216))
	switch aF - 1 {
	case 0, 1:
		goto w
	case 2:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, f, i)
	a = m.M
	b = m.StepsLeft
g:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = E
	m.G0 = h + 16
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+196)) = G
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryFill(m, aJ+72, G, int32(104))
	p = 1
	goto f
k:
	m.StepsLeft = b - 1
	g = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l)+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = 32
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	if u != 0 {
		goto y
	}
	w = v
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = base.I32_extend8_s(w)
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	ac = Fn519(m, ab, 0, 8432156, d+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	x = af - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto c
y:
	w = u
	goto z
l:
	z = y
	goto m
n:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = H
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = I
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = J
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = L
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if N == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = N
	goto d
u:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(au)+48)) = P
	goto v
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(f)+64))
	m.StepsLeft = b - 1
	aH = Fn932(m, i, aG, h+12, o, o)
	a = m.M
	b = m.StepsLeft
	aR = *(*int64)(unsafe.Add(a, uint32(f)+176))
	aS = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	m.StepsLeft = b - 1
	Fn935(m, f, aR+aS)
	a = m.M
	b = m.StepsLeft
	goto g
w:
	m.StepsLeft = b - 1
	Fn935(m, f, base.I64_extend_i32_s(D*3600)+(i+base.I64_extend_i32_s(E)))
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn1204(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, B, b, C, j, D, E, l, n, F, G, H, o, I, J, K int32
	var L, N, O, P, f, d, p, Q, q, R, r, s, S, t, u, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, v, ah int32
	var ai, aj, ak, al, k, am, an, ao, h, ap, aq, w, x, ar, as, at int32
	var y, z, au, av, aw, ax, ay, az, A, aA, aB, aC, aD, aE, aF, aG int32
	var i int64
	e = 0
	B = m.G0
	b = B - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+68))) = j
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 96
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	l = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	n = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	m.StepsLeft = c - 1
	F = Fn693(m, C, 8461875, b+48)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+40))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	m.StepsLeft = c - 1
	J = Fn693(m, H, 8461889, b+16)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	m.StepsLeft = c - 1
	N = Fn693(m, L, 8461865, b)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4373(m, 8414845, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = f - 32
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if q != 0 {
		goto h
	}
i:
	r = f - 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto j
	}
k:
	t = f - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto l
	}
m:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad - 8
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	if ai != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = c - 1
	Fn1116(m, aj)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn956(m, p)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn956(m, q)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn956(m, s)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = c - 1
	Fn960(m, u)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
d:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	Fn1203(m, d, aE, aF)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8515311, 0)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[29]))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	aa = Fn1202(m, d, X, Y, Z, b+96)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	goto b
o:
	af = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = c - 1
	Fn1116(m, af)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(al)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k-8))))
	if am == 0 {
		goto p
	}
	m.StepsLeft = c - 1
	h = Fn955(m)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, h, aq, int32(224))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if x != 0 {
		goto q
	}
	y = w
r:
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if z != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(f-28))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k-16)))
	m.StepsLeft = c - 1
	ay = Fn961(m, ax)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA-8)))
	m.StepsLeft = c - 1
	aC = Fn958(m, aB)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	goto d
p:
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = c - 1
	Fn1116(m, an)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = c - 1
	ar = Fn4881(m, x)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	y = at
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = z
	goto t
}
func Fn1367(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, aZ, t, c, a0, Y, a1, a2, a3, a4, Z, a5, a6, G, H, a7 int32
	var aa, I, ab, u, v, a8, ac, a9, ba, ad, J, ae, K, n, af, ag int32
	var bb, ah, ai, L, bc, bd, d, w, N, aj, be, bf, bg, ak, al, e int32
	var am, bh, bi, bj, bk, bl, bm, bn, bo, bp, x, bq, y, br, an, z int32
	var bs, O, g, ao, ap, aq, ar, P, as, at, au, Q, av, aw, bt, o int32
	var ax, bu, bv, bw, bx, h, by, bz, bA, bB, A, bC, B, bD, C, bE int32
	var R, i, ay, az, aA, aB, S, aC, aD, aE, T, aF, aG, bF, p, aH int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, aI, aJ, bQ, q, aK, bR int32
	var j, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aL, b1, b2, b3, aM, b4 int32
	var k, f, b5, aN, b6, b7, b8, r, b9, D, ca, E, cb, F, cc, U int32
	var l, aO, aP, aQ, aR, V, aS, aT, aU, W, aV, aW, cd, s, aX, ce int32
	var cf, cg, ch, aY, ci, cj, ck, cl, cm, cn, co int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a4, a5, bj, bl, bn, bu, bw, bG, bJ, bM, bO, bT, bX, b6, ce
	_, _ = ck, cm
	X = 0
	aZ = m.G0
	t = aZ - 16
	m.G0 = t
	m.StepsLeft = a - 1
	c = Fn4873(m, l1&8+24)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	Y = c + 16
	if l1 != 0 {
		goto p
	}
q:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+Y))) = uint8(a1)
	m.StepsLeft = a - 1
	a2 = Fn4666(m, c)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 11295496
	Z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if Z == 0 {
		goto r
	}
	G = Z
s:
	H = *(*int32)(unsafe.Add(b, _consts[31]))
	a7 = *(*int32)(unsafe.Add(b, _consts[32]))
	aa = *(*int32)(unsafe.Add(b, uint32(H+(a7|G)<<2)))
	if aa == -1 {
		goto k
	}
	I = aa + H
	ab = *(*int32)(unsafe.Add(b, uint32(I)+20))
	if ab == c {
		K = I
		goto l
	}
	u = I
	v = ab
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(a8 != G) != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(b, uint32(v)+12))
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ac != a9 {
		goto m
	}
	m.StepsLeft = a - 1
	ba = Fn6380(m, v+16, c+16, ac)
	b = m.M
	a = m.StepsLeft
	if ba == 0 {
		K = u
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if ad == -1 {
		goto k
	}
	J = ad + H
	ae = *(*int32)(unsafe.Add(b, uint32(J)+20))
	if ae != c {
		u = J
		v = ae
		goto t
	}
	K = J
l:
	n = K
u:
	if n == 0 {
		goto i
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if af == 10 {
		goto v
	}
	ah = n
	ai = af
w:
	if ai&255 != 7 {
		goto i
	}
	L = *(*int32)(unsafe.Add(b, uint32(ah)))
	bc = *(*int32)(unsafe.Add(b, uint32(L)+20))
	bd = *(*int32)(unsafe.Add(b, uint32(L)+16))
	d = bd
	w = X
	N = bc
	aj = X
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N == 0 {
		goto i
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(L)+8)))
	if be&4 != 0 {
		goto y
	}
	bf = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ak = bg
	al = w
	e = bf
	am = d + 24
z:
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if bh == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(b, _consts[33]))
	if bi == 0 {
		goto A
	}
B:
	m.StepsLeft = a - 1
	bn = Fn1284(m, 8574386, 1)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if l0&3 == 0 {
		g = l0
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bp == 0 {
		goto C
	}
	x = l0 + 1
	if x&3 == 0 {
		g = x
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bq == 0 {
		o = x
		goto d
	}
	y = l0 + 2
	if y&3 == 0 {
		g = y
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if br == 0 {
		o = y
		goto d
	}
	an = 3
	z = l0 + an
	if z&an == 0 {
		g = z
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bs == 0 {
		o = z
		goto d
	}
	O = l0 + 4
	if O&3 != 0 {
		o = O
		goto d
	}
	g = O
c:
	ao = g - 5
	ap = g - 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 4
	ar = ao + aq
	P = ap + aq
	as = *(*int32)(unsafe.Add(b, uint32(P)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = P
		goto D
	}
	au = ar
	Q = P
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = 1
	aw = au + av
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bt != 0 {
		au = aw
		Q = Q + av
		goto E
	}
	o = aw
d:
	ax = o - l0
F:
	m.StepsLeft = a - 1
	bu = Fn1284(m, l0, ax)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bw = Fn1284(m, 8573919, 2)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if e != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(t))) = ak
	m.StepsLeft = a - 1
	Fn1355(m, 8397990, t)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
n:
	m.StepsLeft = a - 1
	bJ = Fn1284(m, 8522882, 2)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, _consts[33]))
	if bL == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	bO = Fn1284(m, 8580457, 4)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
I:
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if aI == 10 {
		goto J
	}
	q = d
	aK = aI
K:
	switch aK&255 - 6 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	m.StepsLeft = a - 1
	aM = Fn4570(m, q)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	k = aM
	f = aM
N:
	b5 = *(*int32)(unsafe.Add(b, _consts[33]))
	if b5 == 0 {
		goto O
	}
	r = f + 16
	if r&3 == 0 {
		l = r
		goto e
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if b9 == 0 {
		goto P
	}
	D = f + 17
	if D&3 == 0 {
		l = D
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ca == 0 {
		s = D
		goto f
	}
	E = f + 18
	if E&3 == 0 {
		l = E
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if cb == 0 {
		s = E
		goto f
	}
	F = f + 19
	if F&3 == 0 {
		l = F
		goto e
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if cc == 0 {
		s = F
		goto f
	}
	U = f + 20
	if U&3 != 0 {
		s = U
		goto f
	}
	l = U
e:
	aO = l - 5
	aP = l - 4
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = 4
	aR = aO + aQ
	V = aP + aQ
	aS = *(*int32)(unsafe.Add(b, uint32(V)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = V
		goto Q
	}
	aU = aR
	W = V
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 1
	aW = aU + aV
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if cd != 0 {
		aU = aW
		W = W + aV
		goto R
	}
	s = aW
f:
	aX = s - r
S:
	m.StepsLeft = a - 1
	ce = Fn1284(m, r, aX)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
o:
	if k == 0 {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(k)+4)))
	if cg&64 != 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(b, uint32(k)))
	aY = ch - 1
	*(*int32)(unsafe.Add(b, uint32(k))) = aY
	if aY != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4827(m, k)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
b:
	cj = *(*int32)(unsafe.Add(b, _consts[33]))
	if cj == 0 {
		goto T
	}
	m.StepsLeft = a - 1
	cm = Fn1284(m, 8593619, 1)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
j:
	d = am
	w = al
	N = N - 1
	aj = e
	goto x
a:
	m.StepsLeft = a
	return
p:
	base.MemoryCopy(m, Y, l0, l1)
	goto q
i:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.G0 = t + 16
	m.StepsLeft = a
	return
r:
	m.StepsLeft = a - 1
	a5 = Fn4386(m, c)
	b = m.M
	a = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	G = a6
	goto s
k:
	n = 0
	goto u
v:
	ag = *(*int32)(unsafe.Add(b, uint32(n)))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+16)))
	ah = ag + 8
	ai = bb
	goto w
y:
	ak = w
	al = w + 1
	e = aj
	am = d + 16
	goto z
A:
	m.StepsLeft = a - 1
	bj = Fn1284(m, 8542837, 4)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bl = Fn1284(m, 8558088, 14)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto B
C:
	ax = 0
	goto F
G:
	h = e + 16
	by = *(*int32)(unsafe.Add(b, _consts[33]))
	if by == 0 {
		goto U
	}
	if h&3 == 0 {
		i = h
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if bB == 0 {
		goto V
	}
	A = e + 17
	if A&3 == 0 {
		i = A
		goto g
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bC == 0 {
		p = A
		goto h
	}
	B = e + 18
	if B&3 == 0 {
		i = B
		goto g
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bD == 0 {
		p = B
		goto h
	}
	C = e + 19
	if C&3 == 0 {
		i = C
		goto g
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bE == 0 {
		p = C
		goto h
	}
	R = e + 20
	if R&3 != 0 {
		p = R
		goto h
	}
	i = R
g:
	ay = i - 5
	az = i - 4
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 4
	aB = ay + aA
	S = az + aA
	aC = *(*int32)(unsafe.Add(b, uint32(S)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = S
		goto W
	}
	aE = aB
	T = S
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = 1
	aG = aE + aF
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bF != 0 {
		aE = aG
		T = T + aF
		goto X
	}
	p = aG
h:
	aH = p - h
Y:
	m.StepsLeft = a - 1
	bG = Fn1284(m, h, aH)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto n
U:
	bz = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn1368(m, h, bz)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto n
V:
	aH = 0
	goto Y
H:
	m.StepsLeft = a - 1
	bM = Fn1284(m, 8557938, 19)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto I
L:
	b3 = *(*int32)(unsafe.Add(b, uint32(q)))
	k = 0
	f = b3
	goto N
M:
	bR = *(*int32)(unsafe.Add(b, _consts[33]))
	if bR == 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	Fn4352(m, q)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
J:
	aJ = *(*int32)(unsafe.Add(b, uint32(d)))
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+16)))
	q = aJ + 8
	aK = bQ
	goto K
Z:
	m.StepsLeft = a - 1
	j = Fn4349(m, q)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bT = Fn1284(m, 8543230, 5)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	Fn1368(m, j+16, bV)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bX = Fn1284(m, 8543243, 6)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(j)+4)))
	if bZ&64 != 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(j)))
	aL = b0 - 1
	*(*int32)(unsafe.Add(b, uint32(j))) = aL
	if aL != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4827(m, j)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
O:
	aN = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if aN == 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	Fn1368(m, f+16, aN)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto o
aa:
	m.StepsLeft = a - 1
	b6 = Fn1284(m, 8542934, 15)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto o
P:
	aX = 0
	goto S
T:
	m.StepsLeft = a - 1
	ck = Fn1284(m, 8584848, 11)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, c1, e, ak, c2, c3, G, c4, H, c5, a6, I, c6, al, j, a7 int32
	var a8, a9, ba, am, bb, bc, bd, an, be, bf, c7, u, bg, c8, ao, c9 int32
	var d, da, bh, bi, db, J, dc, bj, dd, c, de, df, bk, ap, bl, dg int32
	var dh, bm, aq, K, ar, bn, bo, bp, bq, L, br, bs, bt, N, bu, bv int32
	var bw, bx, O, by, f, g, v, h, di, P, as, Q, at, bz, au, bA int32
	var bB, av, R, S, T, k, l, n, U, bC, V, bD, aw, bE, bF, bG int32
	var W, X, dj, dk, bH, dl, Y, dm, Z, dn, bI, aa, do, ax, o, bJ int32
	var bK, bL, bM, ay, bN, bO, bP, az, bQ, bR, dp, w, bS, x, dq, dr int32
	var ds, aA, dt, aB, du, aC, dv, aD, p, bT, bU, bV, bW, aE, bX, bY int32
	var bZ, aF, b0, b1, dw, y, aG, b2, b3, aH, dx, dy, b4, ab, dz, dA int32
	var aI, dB, b5, b6, dC, b7, z, dD, dE, dF, ac, dG, ad, dH, b8, ae int32
	var dI, aJ, q, b9, ca, cb, cc, aK, cd, ce, cf, aL, cg, ch, dJ, A int32
	var ci, dK, aM, dL, aN, dM, aO, dN, aP, r, cj, ck, cl, cm, aQ, cn int32
	var co, cp, aR, cq, cr, dO, B, af, cs, dP, dQ, dR, ct, dS, i, C int32
	var dT, aS, dU, aT, dV, aU, dW, aV, s, cu, cv, cw, cx, aW, cy, cz int32
	var cA, aX, cB, cC, dX, D, E, dY, cD, dZ, d0, cE, d1, t, cF, cG int32
	var aY, ag, aZ, a0, cH, cI, a1, cJ, cK, cL, cM, cN, cO, d2, cP, d3 int32
	var d4, cQ, cR, a2, ah, a3, a4, cS, cT, a5, cU, cV, cW, cX, cY, cZ int32
	var d5, c0, F, d6, d7, d8, d9, ai int32
	_ = dk
	aj = 0
	c1 = m.G0
	e = c1 - 32
	m.G0 = e
	ak = *(*int32)(unsafe.Add(b, _consts[34]))
	if ak == aj {
		ai = aj
		goto r
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if c2 == 0 {
		ai = aj
		goto r
	}
	if l0&3 == 0 {
		j = l0
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c3 == 0 {
		goto C
	}
	G = l0 + 1
	if G&3 == 0 {
		j = G
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if c4 == 0 {
		u = G
		goto d
	}
	H = l0 + 2
	if H&3 == 0 {
		j = H
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if c5 == 0 {
		u = H
		goto d
	}
	a6 = 3
	I = l0 + a6
	if I&a6 == 0 {
		j = I
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if c6 == 0 {
		u = I
		goto d
	}
	al = l0 + 4
	if al&3 != 0 {
		u = al
		goto d
	}
	j = al
c:
	a7 = j - 5
	a8 = j - 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 4
	ba = a7 + a9
	am = a8 + a9
	bb = *(*int32)(unsafe.Add(b, uint32(am)))
	bc = -2139062144
	if (16843008-bb|bb)&bc == bc {
		a7 = ba
		a8 = am
		goto D
	}
	bd = ba
	an = am
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = 1
	bf = bd + be
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if c7 != 0 {
		bd = bf
		an = an + be
		goto E
	}
	u = bf
d:
	bg = u - l0
F:
	if 4096 <= uint32(bg) {
		goto G
	}
	m.StepsLeft = a - 1
	ao = Fn4881(m, ak)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = ao
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto u
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if da == 0 {
		goto u
	}
	bh = 58
	m.StepsLeft = a - 1
	bi = Fn6385(m, d, bh)
	b = m.M
	a = m.StepsLeft
	db = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if db == bh {
		goto I
	}
	J = 0
J:
	if J != 0 {
		goto K
	}
	bj = 0
L:
	dd = m.G0
	c = dd - 16432
	m.G0 = c
	de = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if de != 46 {
		goto v
	}
	df = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if df != 0 {
		goto v
	}
	bk = c + 4112
	ap = *(*int32)(unsafe.Add(b, _consts[35]))
	if bk == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	dg = Fn6393(m, ap)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(dg+1) {
		goto N
	}
	m.StepsLeft = a - 1
	dh = Fn6387(m, bk, ap)
	b = m.M
	a = m.StepsLeft
	bm = dh
O:
	aq = bm
w:
	if aq != 0 {
		goto P
	}
v:
	K = c + 4112
	ar = 4095
	if (K^d)&3 != 0 {
		goto Q
	}
	bn = 0
	if base.B2i32(d&3 == bn)|0 == bn {
		goto R
	}
	f = d
	g = ar
	v = 1
	h = K
e:
	if v == 0 {
		W = f
		X = h
		goto s
	}
	di = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(di == 0)|base.B2i32(uint32(g) < 4) != 0 {
		R = f
		S = g
		T = h
		goto x
	}
	P = f
	as = g
	Q = h
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(P)))
	bz = -2139062144
	if (16843008-at|at)&bz != bz {
		k = P
		l = as
		n = Q
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(Q))) = at
	au = 4
	bA = Q + au
	bB = P + au
	av = as - au
	if 3 < uint32(av) {
		P = bB
		as = av
		Q = bA
		goto S
	}
	R = bB
	S = av
	T = bA
x:
	if S == 0 {
		W = R
		X = T
		goto s
	}
	k = R
	l = S
	n = T
b:
	U = k
	bC = l
	V = n
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(bD)
	if bD == 0 {
		W = U
		X = V
		goto s
	}
	aw = 1
	bE = V + aw
	bF = U + aw
	bG = bC - aw
	if bG != 0 {
		U = bF
		bC = bG
		V = bE
		goto T
	}
	W = bF
	X = bE
s:
	dj = 0
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(dj)
	m.StepsLeft = a - 1
	dk = Fn6393(m, W)
	b = m.M
	a = m.StepsLeft
P:
	bH = -1
	if l0&3 == 0 {
		o = l0
		goto f
	}
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dl == 0 {
		goto U
	}
	Y = l0 + 1
	if Y&3 == 0 {
		o = Y
		goto f
	}
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if dm == 0 {
		w = Y
		goto g
	}
	Z = l0 + 2
	if Z&3 == 0 {
		o = Z
		goto f
	}
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if dn == 0 {
		w = Z
		goto g
	}
	bI = 3
	aa = l0 + bI
	if aa&bI == 0 {
		o = aa
		goto f
	}
	do = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if do == 0 {
		w = aa
		goto g
	}
	ax = l0 + 4
	if ax&3 != 0 {
		w = ax
		goto g
	}
	o = ax
f:
	bJ = o - 5
	bK = o - 4
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = 4
	bM = bJ + bL
	ay = bK + bL
	bN = *(*int32)(unsafe.Add(b, uint32(ay)))
	bO = -2139062144
	if (16843008-bN|bN)&bO == bO {
		bJ = bM
		bK = ay
		goto V
	}
	bP = bM
	az = ay
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = 1
	bR = bP + bQ
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if dp != 0 {
		bP = bR
		az = az + bQ
		goto W
	}
	w = bR
g:
	bS = w - l0
X:
	if 4095 < uint32(bS) {
		F = bH
		goto h
	}
	x = c + 12320
	m.StepsLeft = a - 1
	dq = Fn1384(m, l0, x)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		F = bH
		goto h
	}
	if x&3 == 0 {
		p = x
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[36]))))
	if ds == 0 {
		goto Y
	}
	aA = c + 12321
	if aA&3 == 0 {
		p = aA
		goto i
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[37]))))
	if dt == 0 {
		y = aA
		goto j
	}
	aB = c + 12322
	if aB&3 == 0 {
		p = aB
		goto i
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[38]))))
	if du == 0 {
		y = aB
		goto j
	}
	aC = c + 12323
	if aC&3 == 0 {
		p = aC
		goto i
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[39]))))
	if dv == 0 {
		y = aC
		goto j
	}
	aD = c + 12324
	if aD&3 != 0 {
		y = aD
		goto j
	}
	p = aD
i:
	bT = p - 5
	bU = p - 4
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = 4
	bW = bT + bV
	aE = bU + bV
	bX = *(*int32)(unsafe.Add(b, uint32(aE)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aE
		goto Z
	}
	bZ = bW
	aF = aE
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = 1
	b1 = bZ + b0
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if dw != 0 {
		bZ = b1
		aF = aF + b0
		goto aa
	}
	y = b1
j:
	aG = y - x
ab:
	b2 = aG + 1
	if b2 != 0 {
		goto ac
	}
ad:
	b3 = aG
	aH = 0
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	dx = Fn1382(m, c, c+12320)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto af
	}
	b7 = b3
ag:
	z = c + 8208
	m.StepsLeft = a - 1
	dD = Fn1384(m, c+4112, z)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto k
	}
	if d&3 == 0 {
		q = d
		goto l
	}
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if dF == 0 {
		goto ah
	}
	ac = d + 1
	if ac&3 == 0 {
		q = ac
		goto l
	}
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if dG == 0 {
		A = ac
		goto m
	}
	ad = d + 2
	if ad&3 == 0 {
		q = ad
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if dH == 0 {
		A = ad
		goto m
	}
	b8 = 3
	ae = d + b8
	if ae&b8 == 0 {
		q = ae
		goto l
	}
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if dI == 0 {
		A = ae
		goto m
	}
	aJ = d + 4
	if aJ&3 != 0 {
		A = aJ
		goto m
	}
	q = aJ
l:
	b9 = q - 5
	ca = q - 4
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = 4
	cc = b9 + cb
	aK = ca + cb
	cd = *(*int32)(unsafe.Add(b, uint32(aK)))
	ce = -2139062144
	if (16843008-cd|cd)&ce == ce {
		b9 = cc
		ca = aK
		goto ai
	}
	cf = cc
	aL = aK
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cg = 1
	ch = cf + cg
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if dJ != 0 {
		cf = ch
		aL = aL + cg
		goto aj
	}
	A = ch
m:
	ci = A - d
ak:
	if z&3 == 0 {
		r = z
		goto n
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[40]))))
	if dK == 0 {
		goto al
	}
	aM = c + 8209
	if aM&3 == 0 {
		r = aM
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[41]))))
	if dL == 0 {
		B = aM
		goto o
	}
	aN = c + 8210
	if aN&3 == 0 {
		r = aN
		goto n
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[42]))))
	if dM == 0 {
		B = aN
		goto o
	}
	aO = c + 8211
	if aO&3 == 0 {
		r = aO
		goto n
	}
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[43]))))
	if dN == 0 {
		B = aO
		goto o
	}
	aP = c + 8212
	if aP&3 != 0 {
		B = aP
		goto o
	}
	r = aP
n:
	cj = r - 5
	ck = r - 4
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = 4
	cm = cj + cl
	aQ = ck + cl
	cn = *(*int32)(unsafe.Add(b, uint32(aQ)))
	co = -2139062144
	if (16843008-cn|cn)&co == co {
		cj = cm
		ck = aQ
		goto am
	}
	cp = cm
	aR = aQ
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = 1
	cr = cp + cq
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if dO != 0 {
		cp = cr
		aR = aR + cq
		goto an
	}
	B = cr
o:
	af = B - z
ao:
	cs = z + af
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(d+ci-1))))
	if dP == 47 {
		goto ap
	}
aq:
	dR = 47
	*(*uint8)(unsafe.Add(b, uint32(cs))) = uint8(dR)
	ct = af + 1
	dS = 0
	*(*uint8)(unsafe.Add(b, uint32(ct+(c+8208)))) = uint8(dS)
	i = ct
ar:
	C = c + 12320
	if C&3 == 0 {
		s = C
		goto p
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[36]))))
	if dT == 0 {
		goto as
	}
	aS = c + 12321
	if aS&3 == 0 {
		s = aS
		goto p
	}
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[37]))))
	if dU == 0 {
		D = aS
		goto q
	}
	aT = c + 12322
	if aT&3 == 0 {
		s = aT
		goto p
	}
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[38]))))
	if dV == 0 {
		D = aT
		goto q
	}
	aU = c + 12323
	if aU&3 == 0 {
		s = aU
		goto p
	}
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[39]))))
	if dW == 0 {
		D = aU
		goto q
	}
	aV = c + 12324
	if aV&3 != 0 {
		D = aV
		goto q
	}
	s = aV
p:
	cu = s - 5
	cv = s - 4
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = 4
	cx = cu + cw
	aW = cv + cw
	cy = *(*int32)(unsafe.Add(b, uint32(aW)))
	cz = -2139062144
	if (16843008-cy|cy)&cz == cz {
		cu = cx
		cv = aW
		goto at
	}
	cA = cx
	aX = aW
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = 1
	cC = cA + cB
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if dX != 0 {
		cA = cC
		aX = aX + cB
		goto au
	}
	D = cC
q:
	E = D - C
av:
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(c+b7-1))))
	if dY != 47 {
		t = E
		goto y
	}
	cD = E + C
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(cD-1))))
	if dZ == 47 {
		t = E
		goto y
	}
	d0 = 47
	*(*uint8)(unsafe.Add(b, uint32(cD))) = uint8(d0)
	cE = E + 1
	d1 = 0
	*(*uint8)(unsafe.Add(b, uint32(C+cE))) = uint8(d1)
	t = cE
y:
	cF = c + 12320
	if i == 0 {
		goto aw
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[40]))))
	if cG == 0 {
		goto ax
	}
	aY = c + 8209
	ag = cF
	aZ = i - 1
	a0 = cG
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cH = 0
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if base.B2i32(aZ == cH)|(base.B2i32(a0 != cI)|base.B2i32(cI == cH)) != 0 {
		cL = ag
		cM = a0
		goto az
	}
	a1 = 1
	cJ = ag + a1
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if cK != 0 {
		aY = aY + a1
		ag = cJ
		aZ = aZ - a1
		a0 = cK
		goto ay
	}
	cL = cJ
	cM = 0
az:
	cN = cL
	cO = cM
aA:
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(cN))))
	cP = cO - d2
aB:
	if cP == 0 {
		goto aC
	}
	if i != t+1 {
		goto k
	}
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(c+i)+uint32(_consts[44]))))
	if d4 != 47 {
		goto k
	}
	cQ = c + 12320
	if t == 0 {
		goto aD
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[40]))))
	if cR == 0 {
		goto aE
	}
	a2 = c + 8209
	ah = cQ
	a3 = t - 1
	a4 = cR
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cS = 0
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if base.B2i32(a3 == cS)|(base.B2i32(a4 != cT)|base.B2i32(cT == cS)) != 0 {
		cW = ah
		cX = a4
		goto aG
	}
	a5 = 1
	cU = ah + a5
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cV != 0 {
		a2 = a2 + a5
		ah = cU
		a3 = a3 - a5
		a4 = cV
		goto aF
	}
	cW = cU
	cX = 0
aG:
	cY = cW
	cZ = cX
aH:
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(cY))))
	c0 = cZ - d5
aI:
	if c0 == 0 {
		goto t
	}
k:
	F = -1
h:
	m.G0 = c + 16432
	if F != 0 {
		d = bj
		goto H
	}
	m.StepsLeft = a - 1
	Fn4827(m, ao)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ai = 0
r:
	m.G0 = e + 32
	m.StepsLeft = a
	return ai
z:
	ai = -1
	goto r
C:
	bg = 0
	goto F
G:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(e))) = 4096
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432058, e)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 == 0 {
		*(*int32)(unsafe.Add(b, _consts[45])) = 28
		goto z
	}
a:
	m.StepsLeft = a
	return 0
u:
	if l1 != 0 {
		goto aJ
	}
A:
	m.StepsLeft = a - 1
	Fn4827(m, ao)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = 63
	goto z
I:
	J = bi
	goto J
K:
	dc = 0
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(dc)
	bj = J + 1
	goto L
M:
	m.StepsLeft = a - 1
	bl = Fn6389(m, ap)
	b = m.M
	a = m.StepsLeft
	if bl != 0 {
		bm = bl
		goto O
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = 48
	aq = 0
	goto w
N:
	*(*int32)(unsafe.Add(b, _consts[45])) = 68
	aq = 0
	goto w
Q:
	R = d
	S = ar
	T = K
	goto x
R:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[46]))) = uint8(bo)
	if bo == 0 {
		goto aK
	}
	bp = 4094
	bq = c + 4113
	L = d + 1
	if base.B2i32(L&3 == 0)|0 != 0 {
		f = L
		g = bp
		v = 1
		h = bq
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[47]))) = uint8(br)
	if br == 0 {
		k = L
		l = bp
		n = bq
		goto b
	}
	bs = 4093
	bt = c + 4114
	N = d + 2
	if base.B2i32(N&3 == 0)|0 != 0 {
		f = N
		g = bs
		v = 1
		h = bt
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[48]))) = uint8(bu)
	if bu == 0 {
		k = N
		l = bs
		n = bt
		goto b
	}
	bv = 4092
	bw = 3
	bx = c + 4115
	O = d + bw
	if base.B2i32(O&bw == 0)|0 != 0 {
		f = O
		g = bv
		v = 1
		h = bx
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))) = uint8(by)
	if by == 0 {
		k = O
		l = bv
		n = bx
		goto b
	}
	f = d + 4
	g = 4091
	v = 1
	h = c + 4116
	goto e
aK:
	k = d
	l = ar
	n = K
	goto b
U:
	bS = 0
	goto X
Y:
	aG = 0
	goto ab
ac:
	base.MemoryCopy(m, c, x, b2)
	goto ad
t:
	F = 0
	goto h
af:
	if aH != 0 {
		goto B
	}
	b4 = c + 8208
	m.StepsLeft = a - 1
	ab = Fn6252(m, c, b4, 4095)
	b = m.M
	a = m.StepsLeft
	if ab == -1 {
		goto B
	}
	if ab != 0 {
		goto aL
	}
aM:
	dz = 0
	*(*uint8)(unsafe.Add(b, uint32(c+ab))) = uint8(dz)
B:
	m.StepsLeft = a - 1
	dA = Fn6393(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aI = Fn6381(m, c, 47, dA+1)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		goto k
	}
	dB = 0
	*(*uint8)(unsafe.Add(b, uint32(aI))) = uint8(dB)
	b5 = 1
	b6 = aI - c + b5
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dC != 0 {
		b3 = b6
		aH = aH - b5
		goto ae
	}
	b7 = b6
	goto ag
aL:
	base.MemoryCopy(m, c, b4, ab)
	goto aM
ah:
	ci = 0
	goto ak
al:
	af = 0
	goto ao
ap:
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(cs-1))))
	if dQ == 47 {
		i = af
		goto ar
	}
	goto aq
as:
	E = 0
	goto av
aw:
	cP = 0
	goto aB
ax:
	cN = cF
	cO = 0
	goto aA
aC:
	if uint32(t) <= uint32(i) {
		goto t
	}
	d3 = int32(*(*uint8)(unsafe.Add(b, uint32(c+i)+uint32(_consts[50]))))
	if d3 != 47 {
		F = -1
		goto h
	}
	goto t
aD:
	c0 = 0
	goto aI
aE:
	cY = cQ
	cZ = 0
	goto aH
aJ:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l0
	d7 = *(*int32)(unsafe.Add(b, _consts[34]))
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = d7
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8569174, e+16)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn1442(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	s := m.M
	var aa, aW, ab, aX, ac, H, aY, ad, aZ, ae, af, ag, ah, a0, x, ai int32
	var I, j, y, aj, J, k, z, ak, K, l int32
	var a1, L, N, n, d, al, A, B, am, a, O, an, o, ao, ap, aq float64
	var t, ar, as, P, at, au, av, aw, Q, p, e, ax, C, D, ay, b float64
	var R, az, q, aA, aB, aC, u, aD, aE, S, aF, aG, aH, aI, T, h float64
	var f, aJ, E, F, aK, c, U, aL, r, aM, aN, aO, v, aP, aQ, V float64
	var aR, aS, aT, aU, W, i, w, aV float64
	var G, X, Y, Z int64
	aa = 1
	aW = *(*int32)(unsafe.Add(s, uint32(l0)+28))
	if aW != aa {
		goto p
	}
	H = l0 + 48
	aY = int32(*(*uint8)(unsafe.Add(s, uint32(l0)+56)))
	if aY == 5 {
		goto q
	}
	ad = 1
	m.StepsLeft = g - 1
	L = Fn688(m, H, ad)
	s = m.M
	g = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	if base.F64_eq(L, L) != 0 {
		N = L
		goto f
	}
	ae = ad
	af = H
	ag = 9
	ah = 20
r:
	m.StepsLeft = g - 1
	Fn661(m, ag, ae, 0, ah, af)
	s = m.M
	g = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = g
	return
f:
	*(*int32)(unsafe.Add(s, uint32(l1)+8)) = 5
	n = base.F64_abs(N)
	G = base.I64_reinterpret_f64(n)
	if 4603122931675955200 <= uint64(G) {
		goto s
	}
	if 4598272728187797504 <= uint64(G) {
		goto t
	}
	if uint64(G) < 4503599627370496 {
		w = n
		goto d
	}
	f = base.F64_mul(n, float64(-2))
	Z = base.I64_reinterpret_f64(f)
	z = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1078159482 <= uint32(z) {
		goto u
	}
	if uint32(z) < 1071001155 {
		goto v
	}
	if 1072734897 < uint32(z) {
		goto g
	}
	if 0 <= Z {
		goto w
	}
	K = -1
	E = float64(-1.9082149292705877e-10)
	F = base.F64_add(f, float64(0.6931471803691238))
h:
	aK = base.F64_sub(F, E)
	c = aK
	l = K
	U = base.F64_sub(base.F64_sub(F, aK), E)
x:
	aL = base.F64_mul(c, float64(0.5))
	r = base.F64_mul(c, aL)
	aM = base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aN = base.F64_sub(float64(3), base.F64_mul(aM, aL))
	aO = base.F64_mul(r, base.F64_div(base.F64_sub(aM, aN), base.F64_sub(float64(6), base.F64_mul(c, aN))))
	if l == 0 {
		goto y
	}
	v = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(aO, U)), U), r)
	switch l + 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	aQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 57 <= uint32(l) {
		goto B
	}
	aS = float64(1)
	aT = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if uint32(l) <= 19 {
		goto C
	}
	aU = base.F64_add(base.F64_sub(c, base.F64_add(v, aT)), aS)
D:
	W = base.F64_mul(aU, aQ)
i:
	i = W
a:
	w = base.F64_div(base.F64_neg(i), base.F64_add(i, float64(2)))
d:
	if base.I64_reinterpret_f64(N) < 0 {
		goto E
	}
	aV = w
F:
	*(*float64)(unsafe.Add(s, uint32(l1))) = aV
	m.StepsLeft = g
	return
p:
	ab = 1
	m.StepsLeft = g - 1
	Fn660(m, ab, ab)
	s = m.M
	g = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		ac = 0
		ae = ac
		af = 0
		ag = aa
		ah = ac
		goto r
	}
e:
	m.StepsLeft = g
	return
q:
	a1 = *(*float64)(unsafe.Add(s, uint32(H)))
	N = a1
	goto f
s:
	if 4626322721511309312 <= uint64(G) {
		goto G
	}
	d = base.F64_add(n, n)
	X = base.I64_reinterpret_f64(d)
	x = base.I32_wrap_i64(int64(uint64(X)>>32)) & 2147483647
	if 1078159482 <= uint32(x) {
		goto H
	}
	if uint32(x) < 1071001155 {
		goto I
	}
	if 1072734897 < uint32(x) {
		goto j
	}
	if 0 <= X {
		goto J
	}
	I = -1
	A = float64(-1.9082149292705877e-10)
	B = base.F64_add(d, float64(0.6931471803691238))
k:
	am = base.F64_sub(B, A)
	a = am
	j = I
	O = base.F64_sub(base.F64_sub(B, am), A)
K:
	an = base.F64_mul(a, float64(0.5))
	o = base.F64_mul(a, an)
	ao = base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ap = base.F64_sub(float64(3), base.F64_mul(ao, an))
	aq = base.F64_mul(o, base.F64_div(base.F64_sub(ao, ap), base.F64_sub(float64(6), base.F64_mul(a, ap))))
	if j == 0 {
		goto L
	}
	t = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(aq, O)), O), o)
	switch j + 1 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	as = base.F64_reinterpret_i64(base.I64_extend_i32_u(j+1023) << 52)
	if 57 <= uint32(j) {
		goto O
	}
	au = float64(1)
	av = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-j) << 52)
	if uint32(j) <= 19 {
		goto P
	}
	aw = base.F64_add(base.F64_sub(a, base.F64_add(t, av)), au)
Q:
	Q = base.F64_mul(aw, as)
l:
	p = Q
b:
	w = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(p, float64(2))))
	goto d
G:
	w = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), n), float64(1))
	goto d
I:
	if uint32(x) < 1016070144 {
		Q = d
		goto l
	}
	a = d
	j = 0
	O = float64(0)
	goto K
j:
	ai = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	al = base.F64_convert_i32_s(ai)
	I = ai
	A = base.F64_mul(al, float64(1.9082149292705877e-10))
	B = base.F64_add(d, base.F64_mul(al, float64(-0.6931471803691238)))
	goto k
H:
	if base.F64_ne(d, d) != 0 {
		Q = d
		goto l
	}
	if X < 0 {
		goto R
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto j
	}
	p = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
R:
	p = float64(-1)
	goto b
J:
	I = 1
	A = float64(1.9082149292705877e-10)
	B = base.F64_add(d, float64(-0.6931471803691238))
	goto k
L:
	p = base.F64_sub(a, base.F64_sub(base.F64_mul(a, aq), o))
	goto b
N:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto S
	}
	ar = base.F64_sub(a, t)
	p = base.F64_add(base.F64_add(ar, ar), float64(1))
	goto b
M:
	p = base.F64_add(base.F64_mul(base.F64_sub(a, t), float64(0.5)), float64(-0.5))
	goto b
S:
	p = base.F64_mul(base.F64_sub(t, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
O:
	P = base.F64_add(base.F64_sub(a, t), float64(1))
	if j == 1024 {
		goto T
	}
	at = base.F64_mul(P, as)
U:
	p = base.F64_add(at, float64(-1))
	goto b
T:
	at = base.F64_mul(base.F64_add(P, P), float64(8.98846567431158e+307))
	goto U
P:
	aw = base.F64_add(base.F64_sub(au, av), base.F64_sub(a, t))
	goto Q
t:
	e = base.F64_add(n, n)
	Y = base.I64_reinterpret_f64(e)
	y = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 2147483647
	if 1078159482 <= uint32(y) {
		goto V
	}
	if uint32(y) < 1071001155 {
		goto W
	}
	if 1072734897 < uint32(y) {
		goto m
	}
	if 0 <= Y {
		goto X
	}
	J = -1
	C = float64(-1.9082149292705877e-10)
	D = base.F64_add(e, float64(0.6931471803691238))
n:
	ay = base.F64_sub(D, C)
	b = ay
	k = J
	R = base.F64_sub(base.F64_sub(D, ay), C)
Y:
	az = base.F64_mul(b, float64(0.5))
	q = base.F64_mul(b, az)
	aA = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aB = base.F64_sub(float64(3), base.F64_mul(aA, az))
	aC = base.F64_mul(q, base.F64_div(base.F64_sub(aA, aB), base.F64_sub(float64(6), base.F64_mul(b, aB))))
	if k == 0 {
		goto Z
	}
	u = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(aC, R)), R), q)
	switch k + 1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	aE = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 57 <= uint32(k) {
		goto ac
	}
	aG = float64(1)
	aH = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if uint32(k) <= 19 {
		goto ad
	}
	aI = base.F64_add(base.F64_sub(b, base.F64_add(u, aH)), aG)
ae:
	T = base.F64_mul(aI, aE)
o:
	h = T
c:
	w = base.F64_div(h, base.F64_add(h, float64(2)))
	goto d
W:
	if uint32(y) < 1016070144 {
		T = e
		goto o
	}
	b = e
	k = 0
	R = float64(0)
	goto Y
m:
	aj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	ax = base.F64_convert_i32_s(aj)
	J = aj
	C = base.F64_mul(ax, float64(1.9082149292705877e-10))
	D = base.F64_add(e, base.F64_mul(ax, float64(-0.6931471803691238)))
	goto n
V:
	if base.F64_ne(e, e) != 0 {
		T = e
		goto o
	}
	if Y < 0 {
		goto af
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto m
	}
	h = base.F64_mul(e, float64(8.98846567431158e+307))
	goto c
af:
	h = float64(-1)
	goto c
X:
	J = 1
	C = float64(1.9082149292705877e-10)
	D = base.F64_add(e, float64(-0.6931471803691238))
	goto n
Z:
	h = base.F64_sub(b, base.F64_sub(base.F64_mul(b, aC), q))
	goto c
ab:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ag
	}
	aD = base.F64_sub(b, u)
	h = base.F64_add(base.F64_add(aD, aD), float64(1))
	goto c
aa:
	h = base.F64_add(base.F64_mul(base.F64_sub(b, u), float64(0.5)), float64(-0.5))
	goto c
ag:
	h = base.F64_mul(base.F64_sub(u, base.F64_add(b, float64(0.5))), float64(-2))
	goto c
ac:
	S = base.F64_add(base.F64_sub(b, u), float64(1))
	if k == 1024 {
		goto ah
	}
	aF = base.F64_mul(S, aE)
ai:
	h = base.F64_add(aF, float64(-1))
	goto c
ah:
	aF = base.F64_mul(base.F64_add(S, S), float64(8.98846567431158e+307))
	goto ai
ad:
	aI = base.F64_add(base.F64_sub(aG, aH), base.F64_sub(b, u))
	goto ae
v:
	if uint32(z) < 1016070144 {
		W = f
		goto i
	}
	c = f
	l = 0
	U = float64(0)
	goto x
g:
	ak = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aJ = base.F64_convert_i32_s(ak)
	K = ak
	E = base.F64_mul(aJ, float64(1.9082149292705877e-10))
	F = base.F64_add(f, base.F64_mul(aJ, float64(-0.6931471803691238)))
	goto h
u:
	if base.F64_ne(f, f) != 0 {
		W = f
		goto i
	}
	if Z < 0 {
		goto aj
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto g
	}
	i = base.F64_mul(f, float64(8.98846567431158e+307))
	goto a
aj:
	i = float64(-1)
	goto a
w:
	K = 1
	E = float64(1.9082149292705877e-10)
	F = base.F64_add(f, float64(-0.6931471803691238))
	goto h
y:
	i = base.F64_sub(c, base.F64_sub(base.F64_mul(c, aO), r))
	goto a
A:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto ak
	}
	aP = base.F64_sub(c, v)
	i = base.F64_add(base.F64_add(aP, aP), float64(1))
	goto a
z:
	i = base.F64_add(base.F64_mul(base.F64_sub(c, v), float64(0.5)), float64(-0.5))
	goto a
ak:
	i = base.F64_mul(base.F64_sub(v, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
B:
	V = base.F64_add(base.F64_sub(c, v), float64(1))
	if l == 1024 {
		goto al
	}
	aR = base.F64_mul(V, aQ)
am:
	i = base.F64_add(aR, float64(-1))
	goto a
al:
	aR = base.F64_mul(base.F64_add(V, V), float64(8.98846567431158e+307))
	goto am
C:
	aU = base.F64_add(base.F64_sub(aS, aT), base.F64_sub(c, v))
	goto D
E:
	aV = base.F64_neg(w)
	goto F
}
func Fn1531(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn678(m, y, L)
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
	P = Fn678(m, z, O)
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
	Fn661(m, S, U, 0, V, T)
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
	n = Fn4873(m, i&-8+24)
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
	Fn1530(m, Y, aa, j)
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
	Fn660(m, K, 2)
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
	aJ = *(*int32)(unsafe.Add(b, _consts[51]))
	o = aJ
	goto c
t:
	base.MemoryCopy(m, ap, e, i)
	goto u
v:
	aq = 6
	goto w
}
func Fn1533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, k, Y, v, Z, aa, ab, F, ac, l, G, ad, ae, n, d int32
	var o, af, w, ag, ah, ai, H, aj, I, ak, al, x, p, J, K, y int32
	var e, L, N, O, q, P, am, an, z, r, ao, ap, s, t, aq, Q int32
	var ar, R, as, S, g, A, B, at, u, h, C, f, au, av, aw, i int32
	var ax, T, ay, j, az, U, D, V, W, aA, E, aB int32
	X = m.G0
	c = X - 288
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y == 6 {
		n = l1
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	if v&65280 != 0 {
		goto h
	}
	F = v
i:
	if F&255 == 6 {
		goto j
	}
	l = c + 16
	m.StepsLeft = b - 1
	G = Fn691(m, l, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G != 0 {
		n = l
		d = G
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, l)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	V = l
	W = l2
k:
	m.StepsLeft = b - 1
	Fn4547(m, V)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = W
l:
	if E == c {
		goto m
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if af == 6 {
		x = l2
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	if w&65280 != 0 {
		goto n
	}
	H = w
o:
	if H&255 == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	I = Fn691(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if I != 0 {
		x = c
		p = I
		goto c
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = c
q:
	if n != c+16 {
		E = D
		goto l
	}
	V = n
	W = D
	goto k
h:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	F = ab
	goto i
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = c + 16
	d = ac
	goto b
a:
	m.StepsLeft = b
	return
c:
	J = 16
	K = p + J
	y = d + J
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = y + e
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if N == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1530(m, K, N, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = e
	r = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto t
	}
	s = L
u:
	t = d + e + 15
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == t+1 {
		R = s
		goto w
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Q = t - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+(c+32)))))
	if ar != 0 {
		t = Q
		goto v
	}
	R = Q + 2
w:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = R
	h = s
	C = as
f:
	f = u - h
	if f == C {
		goto x
	}
	if u == h {
		goto y
	}
	m.StepsLeft = b - 1
	i = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = i + 16
	if f != 0 {
		goto z
	}
A:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(T+f))) = uint8(ay)
	j = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if az&64 != 0 {
		goto B
	}
	U = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	D = x
	goto q
n:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	H = ai
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	x = c
	p = aj
	goto c
g:
	A = d + e + 17
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if g == B {
		goto E
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(A-2))))
	if at == O {
		A = B
		goto D
	}
	u = B
	h = g
	C = e
	goto f
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	q = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == e {
		goto G
	}
	P = q + y
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if am != O {
		g = P
		goto g
	}
	q = q + 1
	goto F
G:
	g = L
	goto g
H:
	S = 1
	z = z - S
	r = r + S
	goto s
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+(c+32)))))
	if ap != 0 {
		goto H
	}
	s = r
	goto u
E:
	u = g
	h = g
	C = e
	goto f
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 != 0 {
		j = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	j = d
	goto d
y:
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	j = aw
	goto d
z:
	base.MemoryCopy(m, T, h, f)
	goto A
B:
	U = 6
	goto C
m:
	m.StepsLeft = b - 1
	Fn4547(m, E)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, u, X, p, Y, Z, v, w, aa, c, q, x, y, z, ab int32
	var A, B, C, D, E, F, G, ac, H, I, d, J, ad, K, ae, af int32
	var ag, ah, r, L, N, ai, h, aj, O, P, s, ak, Q, i, j, k int32
	var al, am, f, R, S, an, ao, l, e, ap, aq, T, g, U, ar, V int32
	var as, n, at, au, av, W int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto i
	}
	p = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto j
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn678(m, p, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto e
	}
	A = p
	B = v
	C = 4
k:
	D = 9
	E = C
	F = A
	G = B
l:
	m.StepsLeft = b - 1
	Fn661(m, D, G, 0, E, F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	if L == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	aj = *(*int32)(unsafe.Add(a, _consts[54]))
	O = L + aj
	P = O + 16
	if uint32(P) <= uint32(h) {
		goto n
	}
	s = r + 16
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Q = s + ak
	i = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) <= uint32(i) {
		goto p
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[55]))) = uint8(W)
	i = i + W
	goto o
c:
	r = c
	goto f
g:
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	if d == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto b
	}
	if J&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	*(*int32)(unsafe.Add(a, _consts[53])) = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[54])) = ah
	r = I
	goto f
t:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		goto c
	}
	I = H
	goto g
i:
	u = 1
	m.StepsLeft = b - 1
	Fn660(m, u, 2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		D = u
		E = o
		F = o
		G = o
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	if t == 1 {
		goto c
	}
	q = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 6 {
		goto t
	}
	if x == 1 {
		goto c
	}
	y = 2
	m.StepsLeft = b - 1
	z = Fn678(m, q, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		I = z
		goto g
	}
	A = q
	B = y
	C = 5
	goto k
j:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	c = Z
	goto e
q:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	goto s
m:
	N = 0
	m.StepsLeft = b - 1
	Fn6150(m, N, 2, 8451691, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
p:
	j = h
	k = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[55]))))
	if am == 0 {
		goto v
	}
	if k != O-h+15 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	V = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto d
	}
	if U&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
y:
	n = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) <= uint32(n) {
		goto h
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[55]))) = uint8(au)
	n = n + 1
	goto z
v:
	f = 17
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = j + f
	S = R - 16
	if uint32(S) < uint32(P) {
		goto B
	}
C:
	l = f - 16
	m.StepsLeft = b - 1
	e = Fn4873(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if l != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(e+f))) = uint8(aq)
	*(*int32)(unsafe.Add(a, _consts[53])) = R - 15
	goto y
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[55]))))
	if ao == 0 {
		f = f + 1
		goto A
	}
	goto C
D:
	base.MemoryCopy(m, e+16, k+h, l)
	goto E
w:
	T = 1
	j = j + T
	k = k + T
	goto u
x:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, bh, cB, aH, cC, cD, bi, bj, cE, g, aI, cF, cG, bk, bl, cH int32
	var aJ, cI, bm, bn, bo, cJ, S, bp, c, aK, d, bq, x, br, bs, e int32
	var bt, f, T, cK, U, aL, V, cL, W, aM, X, cM, bu, Y, aN, Z int32
	var cN, bv, p, q, K, bw, cO, aa, aO, cP, bx, by, bz, bA, aP, bB int32
	var aQ, y, z, ab, bC, cQ, bD, bE, k, bF, h, ac, cR, ad, aR, ae int32
	var cS, af, aS, ag, cT, bG, ah, aT, ai, cU, bH, r, s, L, bI, cV int32
	var aj, aU, cW, bJ, bK, bL, bM, aV, bN, aW, A, B, ak, bO, cX, bP int32
	var bQ, bR, C, bS, bT, aX, aY, bU, bV, bW, cY, cZ, i, j, l, bX int32
	var bY, al, bZ, c0, c1, c2, c3, am, n, an, c4, ao, aZ, ap, c5, aq int32
	var a0, ar, c6, b0, as, a1, at, c7, b1, t, u, N, b2, c8, au, a2 int32
	var c9, b3, b4, b5, b6, a3, b7, a4, D, E, av, b8, da, b9, ca, cb int32
	var F, aw, o, ax, db, ay, a5, az, dc, aA, a6, aB, dd, cc, aC, a7 int32
	var aD, de, cd, v, w, O, ce, df, aE, a8, dg, cf, cg, ch, ci, a9 int32
	var cj, ba, G, H, aF, ck, dh, cl, cm, cn, I, co, cp, cq, cr, bb int32
	var aG, J, P, di, cs, Q, R, dj, ct, cu, cv, bc, bd, be, bf, dk int32
	var cw, cx, cy, dl, cz, cA int32
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bh&-2 != 2 {
		goto u
	}
	aH = l0 + 48
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cC == 6 {
		goto v
	}
	bi = 1
	m.StepsLeft = b - 1
	bj = Fn678(m, aH, bi)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bj == 0 {
		cu = bi
		cv = aH
		goto l
	}
	g = bj
w:
	aI = l0 - -64
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cF == 6 {
		goto x
	}
	bk = 2
	m.StepsLeft = b - 1
	bl = Fn678(m, aI, bk)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if bl == 0 {
		cu = bk
		cv = aI
		goto l
	}
	aJ = bl
y:
	if bh == 2 {
		S = 0
		goto f
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch cI - 2 {
	case 0:
		goto z
	case 1:
		S = 1
		goto f
	default:
	}
	bm = 3
	bn = l0 + 80
	m.StepsLeft = b - 1
	bo = Fn682(m, bn, bm)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if bo != 2 {
		goto A
	}
	bc = 2
	bd = bm
	be = bn
	bf = 9
m:
	m.StepsLeft = b - 1
	Fn661(m, bf, bd, 0, bc, be)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = cx
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(cw+cy))) = uint8(dl)
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB == 0 {
		bc = 0
		bd = bg
		be = bg
		bf = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
l:
	bc = 4
	bd = cu
	be = cv
	bf = 9
	goto m
v:
	cD = *(*int32)(unsafe.Add(a, uint32(aH)))
	g = cD
	goto w
x:
	cG = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cG
	goto y
f:
	bp = 16
	c = g + bp
	aK = aJ + bp
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = 0
	x = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if x == bq {
		bb = c
		goto k
	}
	if uint32(d) < uint32(x) {
		goto B
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[56]))))
	e = base.I32_extend8_s(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[57]))))
	f = base.I32_extend8_s(bt)
	T = 0
	if base.B2i32(c&3 == T)|base.B2i32(d == T) == T {
		goto C
	}
	p = c
	q = d
	K = base.B2i32(d != T)
g:
	if K == 0 {
		goto o
	}
	bw = f & 255
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(bw == cO)|base.B2i32(uint32(q) < 4) == 0 {
		goto D
	}
	bB = p
	aQ = q
E:
	if aQ == 0 {
		goto o
	}
	y = bB
	z = aQ
b:
	ab = y
	bC = z
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if f&255 == cQ {
		goto G
	}
	bD = 1
	bE = bC - bD
	if bE != 0 {
		ab = ab + bD
		bC = bE
		goto F
	}
o:
	k = 0
H:
	if bs != bt {
		goto I
	}
	C = bq
J:
	if uint32(k) < uint32(C) {
		goto K
	}
	bS = C
L:
	if k != 0 {
		goto M
	}
	bT = C
N:
	if C != 0 {
		goto O
	}
	aX = k
P:
	if x == 1 {
		cr = aX
		goto p
	}
	aY = c + d - x
	bU = x - 1
	bV = aK + bU
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[57]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[56]))))
	i = C
	j = k
	l = aX
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 0
	if base.B2i32(l == bX)|base.B2i32(uint32(aY) < uint32(l)) != 0 {
		bb = bX
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l+bU))))
	if base.B2i32(bY != cY)&base.B2i32(bY != cZ) == 0 {
		goto R
	}
S:
	if j == l {
		goto T
	}
	F = j
U:
	if i == l {
		goto V
	}
	I = i
W:
	if uint32(F) < uint32(I) {
		goto X
	}
	co = I
Y:
	if F != 0 {
		goto Z
	}
	cp = I
aa:
	if I != 0 {
		goto ab
	}
	cq = F
ac:
	i = I
	j = F
	l = cq
	goto Q
A:
	S = base.B2i32(bo != 0)
	goto f
z:
	S = 0
	goto f
q:
	if aG == 0 {
		goto ad
	}
	J = aG - c
	if S != 0 {
		goto ae
	}
	Q = d - J
	m.StepsLeft = b - 1
	R = Fn4873(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	ct = R + 16
	if Q != 0 {
		goto af
	}
ag:
	cw = Q
	cx = R
	cy = ct
	goto n
k:
	aG = bb
	goto q
B:
	bb = 0
	goto k
C:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cK == f&255 {
		goto ah
	}
	U = d - 1
	aL = 0
	V = g + 17
	if base.B2i32(V&3 == aL)|base.B2i32(U == aL) != 0 {
		p = V
		q = U
		K = base.B2i32(U != aL)
		goto g
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cL == f&255 {
		y = V
		z = U
		goto b
	}
	W = d - 2
	aM = 0
	X = g + 18
	if base.B2i32(X&3 == aM)|base.B2i32(W == aM) != 0 {
		p = X
		q = W
		K = base.B2i32(W != aM)
		goto g
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cM == f&255 {
		y = X
		z = W
		goto b
	}
	bu = 3
	Y = d - bu
	aN = 0
	Z = g + 19
	if base.B2i32(Z&bu == aN)|base.B2i32(Y == aN) != 0 {
		p = Z
		q = Y
		K = base.B2i32(Y != aN)
		goto g
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cN == f&255 {
		y = Z
		z = Y
		goto b
	}
	bv = d - 4
	p = g + 20
	q = bv
	K = base.B2i32(bv != 0)
	goto g
ah:
	y = c
	z = d
	goto b
D:
	aa = p
	aO = q
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bx = cP ^ bw*16843009
	by = -2139062144
	if (16843008-bx|bx)&by != by {
		y = aa
		z = aO
		goto b
	}
	bz = 4
	bA = aa + bz
	aP = aO - bz
	if 3 < uint32(aP) {
		aa = bA
		aO = aP
		goto ai
	}
	bB = bA
	aQ = aP
	goto E
G:
	k = ab
	goto H
I:
	if k != 0 {
		goto aj
	}
	bF = d
ak:
	if x == 1 {
		goto al
	}
	h = d
am:
	ac = 0
	if base.B2i32(c&3 == ac)|base.B2i32(h == ac) == ac {
		goto an
	}
	r = c
	s = h
	L = base.B2i32(h != ac)
h:
	if L == 0 {
		goto r
	}
	bI = e & 255
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(bI == cV)|base.B2i32(uint32(s) < 4) == 0 {
		goto ao
	}
	bN = r
	aW = s
ap:
	if aW == 0 {
		goto r
	}
	A = bN
	B = aW
c:
	ak = A
	bO = B
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if e&255 == cX {
		goto ar
	}
	bP = 1
	bQ = bO - bP
	if bQ != 0 {
		ak = ak + bP
		bO = bQ
		goto aq
	}
r:
	bR = 0
as:
	C = bR
	goto J
aj:
	bF = k - c
	goto ak
al:
	h = bF
	goto am
an:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cR == e&255 {
		goto at
	}
	ad = h - 1
	aR = 0
	ae = g + 17
	if base.B2i32(ae&3 == aR)|base.B2i32(ad == aR) != 0 {
		r = ae
		s = ad
		L = base.B2i32(ad != aR)
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cS == e&255 {
		A = ae
		B = ad
		goto c
	}
	af = h - 2
	aS = 0
	ag = g + 18
	if base.B2i32(ag&3 == aS)|base.B2i32(af == aS) != 0 {
		r = ag
		s = af
		L = base.B2i32(af != aS)
		goto h
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cT == e&255 {
		A = ag
		B = af
		goto c
	}
	bG = 3
	ah = h - bG
	aT = 0
	ai = g + 19
	if base.B2i32(ai&bG == aT)|base.B2i32(ah == aT) != 0 {
		r = ai
		s = ah
		L = base.B2i32(ah != aT)
		goto h
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cU == e&255 {
		A = ai
		B = ah
		goto c
	}
	bH = h - 4
	r = g + 20
	s = bH
	L = base.B2i32(bH != 0)
	goto h
at:
	A = c
	B = h
	goto c
ao:
	aj = r
	aU = s
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	bJ = cW ^ bI*16843009
	bK = -2139062144
	if (16843008-bJ|bJ)&bK != bK {
		A = aj
		B = aU
		goto c
	}
	bL = 4
	bM = aj + bL
	aV = aU - bL
	if 3 < uint32(aV) {
		aj = bM
		aU = aV
		goto au
	}
	bN = bM
	aW = aV
	goto ap
ar:
	bR = ak
	goto as
K:
	bS = k
	goto L
M:
	bT = bS
	goto N
O:
	aX = bT
	goto P
p:
	aG = cr
	goto q
R:
	al = 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = al + aK
	if uint32(bV) <= uint32(bZ) {
		cr = l
		goto p
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[57]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(al+l))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[57]))))
	if c1 == c3 {
		al = al + 1
		goto av
	}
	goto S
T:
	am = j + 1
	n = aY - j
	an = 0
	if base.B2i32(am&3 == an)|base.B2i32(n == an) == an {
		goto aw
	}
	t = am
	u = n
	N = base.B2i32(n != an)
i:
	if N == 0 {
		goto s
	}
	b2 = f & 255
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(b2 == c8)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	b7 = t
	a4 = u
ay:
	if a4 == 0 {
		goto s
	}
	D = b7
	E = a4
d:
	av = D
	b8 = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if f&255 == da {
		goto aA
	}
	b9 = 1
	ca = b8 - b9
	if ca != 0 {
		av = av + b9
		b8 = ca
		goto az
	}
s:
	cb = 0
aB:
	F = cb
	goto U
aw:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if c4 == f&255 {
		goto aC
	}
	ao = n - 1
	aZ = 0
	ap = j + 2
	if base.B2i32(ap&3 == aZ)|base.B2i32(ao == aZ) != 0 {
		t = ap
		u = ao
		N = base.B2i32(ao != aZ)
		goto i
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if c5 == f&255 {
		D = ap
		E = ao
		goto d
	}
	aq = n - 2
	a0 = 0
	cz = 3
	ar = j + cz
	if base.B2i32(ar&cz == a0)|base.B2i32(aq == a0) != 0 {
		t = ar
		u = aq
		N = base.B2i32(aq != a0)
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if c6 == f&255 {
		D = ar
		E = aq
		goto d
	}
	b0 = 3
	as = n - b0
	a1 = 0
	at = j + 4
	if base.B2i32(at&b0 == a1)|base.B2i32(as == a1) != 0 {
		t = at
		u = as
		N = base.B2i32(as != a1)
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if c7 == f&255 {
		D = at
		E = as
		goto d
	}
	b1 = n - 4
	t = j + 5
	u = b1
	N = base.B2i32(b1 != 0)
	goto i
aC:
	D = am
	E = n
	goto d
ax:
	au = t
	a2 = u
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	b3 = c9 ^ b2*16843009
	b4 = -2139062144
	if (16843008-b3|b3)&b4 != b4 {
		D = au
		E = a2
		goto d
	}
	b5 = 4
	b6 = au + b5
	a3 = a2 - b5
	if 3 < uint32(a3) {
		au = b6
		a2 = a3
		goto aD
	}
	b7 = b6
	a4 = a3
	goto ay
aA:
	cb = av
	goto aB
V:
	aw = i + 1
	o = aY - i
	ax = 0
	if base.B2i32(aw&3 == ax)|base.B2i32(o == ax) == ax {
		goto aE
	}
	v = aw
	w = o
	O = base.B2i32(o != ax)
j:
	if O == 0 {
		goto t
	}
	ce = e & 255
	df = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(ce == df)|base.B2i32(uint32(w) < 4) == 0 {
		goto aF
	}
	cj = v
	ba = w
aG:
	if ba == 0 {
		goto t
	}
	G = cj
	H = ba
e:
	aF = G
	ck = H
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e&255 == dh {
		goto aI
	}
	cl = 1
	cm = ck - cl
	if cm != 0 {
		aF = aF + cl
		ck = cm
		goto aH
	}
t:
	cn = 0
aJ:
	I = cn
	goto W
aE:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if db == e&255 {
		goto aK
	}
	ay = o - 1
	a5 = 0
	az = i + 2
	if base.B2i32(az&3 == a5)|base.B2i32(ay == a5) != 0 {
		v = az
		w = ay
		O = base.B2i32(ay != a5)
		goto j
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dc == e&255 {
		G = az
		H = ay
		goto e
	}
	aA = o - 2
	a6 = 0
	cA = 3
	aB = i + cA
	if base.B2i32(aB&cA == a6)|base.B2i32(aA == a6) != 0 {
		v = aB
		w = aA
		O = base.B2i32(aA != a6)
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dd == e&255 {
		G = aB
		H = aA
		goto e
	}
	cc = 3
	aC = o - cc
	a7 = 0
	aD = i + 4
	if base.B2i32(aD&cc == a7)|base.B2i32(aC == a7) != 0 {
		v = aD
		w = aC
		O = base.B2i32(aC != a7)
		goto j
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if de == e&255 {
		G = aD
		H = aC
		goto e
	}
	cd = o - 4
	v = i + 5
	w = cd
	O = base.B2i32(cd != 0)
	goto j
aK:
	G = aw
	H = o
	goto e
aF:
	aE = v
	a8 = w
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	cf = dg ^ ce*16843009
	cg = -2139062144
	if (16843008-cf|cf)&cg != cg {
		G = aE
		H = a8
		goto e
	}
	ch = 4
	ci = aE + ch
	a9 = a8 - ch
	if 3 < uint32(a9) {
		aE = ci
		a8 = a9
		goto aL
	}
	cj = ci
	ba = a9
	goto aG
aI:
	cn = aF
	goto aJ
X:
	co = F
	goto Y
Z:
	cp = co
	goto aa
ab:
	cq = cp
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
ae:
	m.StepsLeft = b - 1
	P = Fn4873(m, J&-8+24)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 94489280513
	cs = P + 16
	if J != 0 {
		goto aM
	}
aN:
	cw = J
	cx = P
	cy = cs
	goto n
aM:
	base.MemoryCopy(m, cs, c, J)
	goto aN
af:
	base.MemoryCopy(m, ct, aG, Q)
	goto ag
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aI = Fn691(m, J, 1)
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
	Fn666(m, 1, 4, J)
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
	Fn4547(m, bp)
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
	aK = Fn691(m, c, 2)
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
	Fn666(m, 2, 4, c)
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
	aL = Fn683(m, l3, 3)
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
	Fn666(m, 3, 2, l3)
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
	H = Fn4873(m, G&-8+24)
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
	F = Fn4873(m, x&-8+24)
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
	Fn4547(m, aG)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1604(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn678(m, p, B)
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
	Fn661(m, E, D, 0, G, F)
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
	i = Fn4873(m, l&-8+24)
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
	Fn660(m, z, z)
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
	al = Fn6377(m, h+12, 0, 16)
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
	ao = Fn6377(m, P, Q, 8)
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
func Fn1626(m *base.Module, l0 int32, l1 int32) {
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
	aT = Fn678(m, aj, aS)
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
	aV = Fn678(m, al, aU)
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
	bW = Fn685(m, an, d+12, aW)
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
	Fn661(m, bL, bK, 0, bJ, bI)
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
	Fn660(m, 2, 4)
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
	b0 = Fn685(m, ao, d+8, aZ)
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
	Fn673(m, 2)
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
	Fn668(m, 3, 8569574, 0)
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
	Fn668(m, 4, 8569574, 0)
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
func Fn1770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, al, am, d, o, w, H, an, ao, ap, k, e, I, J, K, aq int32
	var f, L, x, N, ar, O, y, P, p, q, as, Q, at, au, R, z int32
	var S, A, h, T, av, aw, ax, ay, az, aA, aB, U, aC, V, aD, W int32
	var X, r, aE, aF, g, Y, aG, aH, aI, aJ, B, aK, c, C, s, t int32
	var aL, aM, aN, aO, aP, aQ, u, aR, Z, aS, aT, i, aU, aV, aa, aW int32
	var aX, D, aY, aZ, a0, ab, a1, v, l, a2, a3, a4, a5, a6, a7, ac int32
	var a8, E, a9, ba, bb, ad, bc, bd, be, bf, ae, bg, bh, af, bi, ag int32
	var j, bj, bk, n, ah, F, bl, ai, bm, aj, ak int32
	var bn int64
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = am
	o = G
	w = al
	H = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto s
	}
	ag = 1
t:
	m.StepsLeft = b
	return ag
e:
	d = J
	o = I
	w = w - 1
	H = e
	goto r
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if bj == 0 {
		goto l
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(bk != 10)|base.B2i32(ah != 1) == 0 {
		goto u
	}
	aj = ah
	ak = n
v:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
l:
	goto e
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an&4 != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = ap
	e = ao
	I = o
	J = d + 24
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 0 {
		goto e
	}
	if K == 10 {
		goto y
	}
	f = d
z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != 0 {
		goto A
	}
	if L != 7 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if az&4 != 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = V + (aD|k)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == -1 {
		goto f
	}
	r = X + V
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if k == aE {
		goto D
	}
E:
	W = r + 12
	goto C
w:
	k = o
	e = H
	I = o + 1
	J = d + 16
	goto x
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aq + 8
	goto z
g:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if aM&32 != 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if aO&32 != 0 {
		goto m
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aP != 10 {
		goto F
	}
	if t == 0 {
		v = s
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ != u {
		i = u
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aR&1 == 0 {
		i = u
		goto h
	}
m:
	Z = 0
	m.StepsLeft = b - 1
	Fn4371(m, Z, 8503374, Z)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	c = B
	C = aK + 8
	s = 10
	t = 1
	goto g
A:
	if L != 7 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(x+(N|ar)<<2)))
	if O == -1 {
		goto o
	}
	y = O + x
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == e {
		A = y
		goto p
	}
	p = y
	q = P
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(as != N) != 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != at {
		goto q
	}
	m.StepsLeft = b - 1
	au = Fn6380(m, q+16, e+16, Q)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		A = p
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if R == -1 {
		goto o
	}
	z = R + x
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S != e {
		p = z
		q = S
		goto G
	}
	A = z
p:
	h = A
H:
	if h == 0 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch T - 7 {
	case 0:
		c = h
		C = h
		s = T
		t = 0
		goto g
	default:
	case 3:
		goto I
	}
i:
	m.StepsLeft = b - 1
	ax = Fn4437(m, l0, e, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = ax
	goto k
o:
	h = 0
	goto H
I:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if aw == 7 {
		B = h
		goto n
	}
	goto i
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	aI = Fn4453(m, l0, k, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = aI
	goto k
J:
	if g == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Y - 7 {
	case 0:
		c = g
		C = g
		s = Y
		t = 0
		goto g
	default:
		goto c
	case 3:
		goto K
	}
j:
	goto J
f:
	g = 0
	goto j
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA) <= uint32(k) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = aB + k<<4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aC != 0 {
		g = U
		goto j
	}
	goto f
D:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aF == 0 {
		g = r
		goto j
	}
	goto E
K:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH == 7 {
		B = g
		goto n
	}
	goto c
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 != 0 {
		goto L
	}
M:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a9 != 0 {
		goto N
	}
	ad = E
O:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bd = Fn1770(m, bc, ad)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bf != 0 {
		goto P
	}
Q:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bh != 0 {
		goto R
	}
S:
	if bd != 0 {
		goto e
	}
	ag = 0
	goto t
d:
	if v&255 != 7 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(a2) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn4433(m, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a5&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 - 1
	goto b
h:
	bn = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = aV - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa == 0 {
		goto T
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&255 == 7 {
		goto U
	}
	if D&65280 == 0 {
		v = D
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
	goto b
F:
	if t == 0 {
		v = s
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aT
	goto h
T:
	m.StepsLeft = b - 1
	Fn4869(m, i)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = aX
	goto d
U:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aZ = Fn4433(m, aY)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	goto b
L:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8 | 32
	goto M
N:
	ba = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ba | 32
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bb
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bg & -33
	goto Q
R:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bi & -33
	goto S
u:
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if ai&65280 == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = bm
	ak = F
	goto v
}
func Fn1835(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, W, b, q, z, X, A, r, B, Y, Z, s, C, aa, ab, t int32
	var D, E, ac, u, ad, F, G, ae, af, ag, j, k, l, n, o, ah int32
	var ai, H, aj, ak, al, am, an, I, ao, h, v, ap, aq, J, K, p int32
	var d, w, ar, as, at, x, f, L, N, au, O, av, P, Q, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, R, aG, aH, aI, aJ, g, aK, aL int32
	var i, S, y, aM, T, aN, U, V int32
	_ = az
	e = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	base.MemoryFill(m, b+24, e, int32(48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	if uint32(q-4) <= 4294967292 {
		goto i
	}
	r = l0 + 48
	B = 9
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 7 {
		goto j
	}
	if q == 1 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 1 {
		goto k
	}
	C = l0 - -64
	m.StepsLeft = c - 1
	aa = Fn696(m, C, b+24, b+4, b+96)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t != 0 {
		goto l
	}
	D = 13
m:
	if t != 0 {
		goto n
	}
	E = 9
o:
	j = 2
	k = D
	l = C
	n = E
	o = t
e:
	m.StepsLeft = c - 1
	Fn661(m, n, j, o, k, l)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	m.StepsLeft = c
	return
g:
	if 3 <= uint32(H) {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if al == 0 {
		goto q
	}
	m.StepsLeft = c - 1
	am = Fn4406(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		h = e
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	if ao == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	h = b + 96
h:
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	J = 0
	K = J
	p = J
	d = aq
	w = ap
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ar&4 != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = at
	f = as
	L = p
	N = d + 24
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au == 0 {
		goto b
	}
	if I != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	aE = Fn4584(m, d)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	aI = Fn4450(m, R, x, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
y:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aK == 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(aL != 10)|base.B2i32(S != 1) == 0 {
		goto z
	}
	U = S
	V = i
A:
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
b:
	K = f
	p = L
	d = N
	w = w - 1
	goto s
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = ai
	goto g
i:
	z = 1
	m.StepsLeft = c - 1
	Fn660(m, z, 3)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		A = 0
		j = A
		k = A
		l = e
		n = z
		o = e
		goto e
	}
a:
	m.StepsLeft = c
	return
j:
	j = 1
	k = 6
	l = r
	n = B
	o = e
	goto e
f:
	m.StepsLeft = c - 1
	Fn697(m, b+4)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q != 3 {
		goto d
	}
	u = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto B
	}
	G = 3
	m.StepsLeft = c - 1
	ae = Fn685(m, u, b+76, G)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = G
	k = 0
	l = u
	n = B
	o = ag
	goto e
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	goto f
l:
	D = 0
	goto m
n:
	E = 11
	goto o
B:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	H = F
	goto g
p:
	m.StepsLeft = c - 1
	Fn668(m, 3, 8537888, 0)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	h = b + 112
	goto h
t:
	x = p
	f = K
	L = p + 1
	N = d + 16
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O != 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 96
	m.StepsLeft = c - 1
	az = Fn3105(m, b+24, b+4)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	if aB != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aC = Fn1836(m, b+80)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto w
	}
	goto b
C:
	if f == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if av&64 != 0 {
		goto G
	}
	P = 262
H:
	Q = P
I:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	if O == 2 {
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	Q = 4
	goto I
G:
	P = 6
	goto H
x:
	m.StepsLeft = c - 1
	aG = Fn4439(m, R, f, d)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = aG
	goto y
z:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if T&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	U = aN
	V = y
	goto A
}
func Fn1936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, X, c, Y, s, t, p, u, Z, aa, ab, v, ac, ad, ae, af int32
	var d, w, l, x, q, y, n, z, A, ag, ah, B, C, D, g, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, E, F, G, j, as, H, I int32
	var J, K, at, au, av, aw, ax, ay, L, az, h, N, aA, aB, aC, aD int32
	var O, P, k, r, i, aE, Q, R, S, aF, T, aG, aH, aI, aJ, f int32
	var U, aK, aL, aM, V, aN, W, aO, aP, aQ, aR, aS, aT, o int32
	e = 0
	X = m.G0
	c = X - 112
	m.G0 = c
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if Y != 0 {
		o = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s | t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	p = l1 + 8
	u = s & t
	m.StepsLeft = b - 1
	Z = Fn1937(m, l0, p, c+12, u)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ae == 0 {
		D = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = af
	w = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		D = w
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		n = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	n = q
f:
	if n == 0 {
		goto l
	}
	A = n
m:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ag
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B != 0 {
		goto o
	}
	C = l2
p:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	d = l
	w = l
	goto j
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == 0 {
		o = e
		goto b
	}
	v = 0
	m.StepsLeft = b - 1
	Fn6150(m, v, 2, 8493543, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1938(m, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = e
	goto b
e:
	m.StepsLeft = b - 1
	g = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak
	al = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	am = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	an = Fn81(m, l2, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 265
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	ap = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	aq = Fn81(m, l3, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 265
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	if l4 != 0 {
		goto q
	}
	F = D
	G = 1
r:
	m.StepsLeft = b - 1
	j = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	H = 2
	I = l5 & H
	if int32(uint32(I)>>1) != 0 {
		goto s
	}
	J = H
t:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	K = c + 96
	m.StepsLeft = b - 1
	at = Fn3104(m, p, K, c+80, 4, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	switch at + 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		h = e
	}
d:
	N = c + 48
	if l4 != 0 {
		goto w
	}
x:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P == 0 {
		goto g
	}
	if I|base.B2i32(h != 1) == 0 {
		goto y
	}
	T = 0
	m.StepsLeft = b - 1
	Fn6150(m, T, 2, 8493543, T)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1938(m, l2)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	if h == 2 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1938(m, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn770(m, aK, U, f+16, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	W = aN - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto c
	}
	if V&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4547(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, N)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aT&-129 | u
	o = h
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	n = x
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		goto n
	}
	A = z
	goto m
o:
	C = B
	goto p
q:
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	F = E
	G = 4
	goto r
s:
	J = 3
	goto t
u:
	L = 0
	m.StepsLeft = b - 1
	Fn6150(m, L, 2, 8451152, L)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = e
	goto d
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if aw == 0 {
		h = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn4558(m, c+80)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+80))
	h = ay
	goto d
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aA == 4 {
		goto A
	}
	m.StepsLeft = b - 1
	aC = Fn4559(m, N, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = aC
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	goto x
A:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = aB
	goto B
y:
	k = l1 + 48
	r = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	i = Fn1341(m, r)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i != Q {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = aF
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R != 0 {
		goto F
	}
	S = k
G:
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	goto E
F:
	S = R
	goto G
z:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	a := m.M
	var r, s, t, u, ag, v, e, w, ah, x, y, ai, z, A, aj, B int32
	var ak, C, al, D, am, E, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var F, G, ax, f, H, g, j, k, l, h, n, o, p, b, q, I int32
	var J, K, L, ay, N, O, P, Q, az, i, aA, R, aB, aC, aD, S int32
	var aE, aF, aG, aH, T, U, d, V, aI, W, X, aJ, Y, Z, aK, aa int32
	var ab, aL, ac, aM, ad, aN, ae, aO, af, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX int32
	_ = aw
	r = l4 >> 31
	s = 255
	t = 2
	u = l1 & s << (uint(t) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	v = 6
	e = 1020
	w = int32(uint32(l1)>>(uint(v)%32)) & e
	ah = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	x = 14
	y = int32(uint32(l1)>>(uint(x)%32)) & e
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	z = 22
	A = int32(uint32(l1)>>(uint(z)%32)) & e
	aj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	B = l0 & s << (uint(t) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	C = int32(uint32(l0)>>(uint(v)%32)) & e
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[67])))
	D = int32(uint32(l0)>>(uint(x)%32)) & e
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	E = int32(uint32(l0)>>(uint(z)%32)) & e
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[71])))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	av = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	aw = base.B2i32(0 < l4)
	if 0 < l4 {
		F = 76
	} else {
		F = 204
	}
	if 0 < l4 {
		G = 12
	} else {
		G = 140
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	f = ao | (ap | (aq | (ar | (as | (at | (au | av))))))
	H = l5
	g = ag | (ah | (ai | (aj | (ak | (al | (am | an))))))
	j = l4 ^ r - r
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if j != 0 {
			l = f
			n = 0
			p = H
			q = g
			k = l
			h = n
			o = p
			b = q
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if h == 64 {
					break
				}
				I = 4032
				J = 16515072
				K = 258048
				L = int32(uint32(b)>>15)&63 | (int32(uint32(b)>>13)&I | (base.I32_rotl(b, int32(23))&J | int32(uint32(b)>>11)&K))
				ay = *(*int32)(unsafe.Add(a, uint32(h+(l5+G))))
				N = b<<1&62 | (b<<3&I | (b<<7&J | (b<<5&K | int32(uint32(b)>>31))))
				O = (L ^ N) & ax
				P = L ^ ay ^ O
				Q = 4095
				az = int32(*(*uint8)(unsafe.Add(a, uint32(P&Q)+uint32(_consts[78]))))
				i = 2
				aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(i)%32))+uint32(_consts[79])))
				R = 12
				aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(R)%32)))+uint32(_consts[80]))))
				aC = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(i)%32))+uint32(_consts[81])))
				aD = *(*int32)(unsafe.Add(a, uint32(h+(l5+F))))
				S = N ^ aD ^ O
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32)))+uint32(_consts[82]))))
				aF = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32))+uint32(_consts[83])))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(S&Q)+uint32(_consts[84]))))
				aH = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32))+uint32(_consts[85])))
				T = k ^ (aA | aC | aF | aH)
				l = b
				n = h + 4
				p = T
				q = T
				k = l
				h = n
				o = p
				b = q
				continue
				break
			}
			f = o
			H = o
			g = k
			j = j - 1
			continue
		}
		break
		break
	}
	U = 2
	d = 1020
	V = g << (uint(U) % 32) & d
	aI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[86])))
	W = 6
	X = int32(uint32(g)>>(uint(W)%32)) & d
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	Y = 14
	Z = int32(uint32(g)>>(uint(Y)%32)) & d
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[88])))
	aa = 22
	ab = int32(uint32(g)>>(uint(aa)%32)) & d
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[89])))
	ac = f << (uint(U) % 32) & d
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[90])))
	ad = int32(uint32(f)>>(uint(W)%32)) & d
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	ae = int32(uint32(f)>>(uint(Y)%32)) & d
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	af = int32(uint32(f)>>(uint(aa)%32)) & d
	aP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI | (aJ | (aK | (aL | (aM | (aN | (aO | aP))))))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[96])))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[97])))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[98])))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[100])))
	aX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ | (aR | (aS | (aT | (aU | (aV | (aW | aX))))))
	m.StepsLeft = c
	return
}
func Fn2066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, h, A, g, ah, ai, d, aj, i, j, k, ak, al, am, c int32
	var an, l, n, o, B, C, D, ao, E, ap, F, p, G, H, I, J int32
	var K, L, q, N, aq, r, ar, e, as, at, s, t, u, O, P, Q int32
	var R, S, T, U, V, W, X, Y, au, av, v, Z, aa, ab, ac, f int32
	var w, x, aw, ax, ad, ay, az, aA, ae, aB int32
	var af, ag int64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = y + z
	A = 2147483646
	if base.B2i32(uint32(A) < uint32(y))|base.B2i32(uint32(A) < uint32(z)) != 0 {
		goto a
	}
	g = h + 2
	if 1073741823 <= uint32(g) {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = base.I64_extend_i32_u(g) << 2
	if base.B2i32(int64(uint64(af)>>32) == 0) == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ai = Fn6407(m, ah, base.I32_wrap_i64(af))
	a = m.M
	b = m.StepsLeft
	d = ai
h:
	if d == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aj != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	j = i
	k = i<<2 + d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	j = j - 1
	k = k - 4
	goto i
b:
	m.StepsLeft = b
	return -1
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = h - aa
	if uint32(ab) <= uint32(h) {
		goto j
	}
	ac = 0
k:
	f = aa << 2
	w = ac
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto m
	}
	if x != 0 {
		goto n
	}
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ax&64 == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ad+f)))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az+f)))
	m.StepsLeft = b - 1
	Fn6405(m, aA)
	a = m.M
	b = m.StepsLeft
d:
	f = f + 4
	w = w - 1
	goto l
g:
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	d = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ak&64 != 0 {
		goto p
	}
q:
	q = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = q + 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+q))))
	if aq != 0 {
		q = N
		goto r
	}
	r = N >> 1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + ar
	m.StepsLeft = b - 1
	e = Fn6404(m, r)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto s
	}
	s = l0
	t = e
	u = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		Q = 1
		goto u
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(O)
	P = 1
	if O != 0 {
		s = s + 2
		t = t + P
		u = u - P
		goto t
	}
	Q = 0
u:
	if Q != 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 2
	*(*int32)(unsafe.Add(a, uint32(d+T<<(uint(U)%32)+R<<(uint(U)%32)))) = e
	V = T
	W = S
w:
	X = 2
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d+V<<(uint(X)%32)+W<<(uint(X)%32)))) = Y
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if au&32 == Y {
		v = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(av+g<<2) < 65537 {
		v = e
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	goto b
e:
	if v != 0 {
		goto x
	}
	Z = -1
y:
	m.StepsLeft = b
	return Z
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = base.I64_extend_i32_u(g) << 2
	if base.B2i32(int64(uint64(ag)>>32) == 0) == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	am = Fn6407(m, al, base.I32_wrap_i64(ag))
	a = m.M
	b = m.StepsLeft
	c = am
A:
	if c == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if an != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto f
	}
	n = l
	o = l<<2 + c - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	n = n - 1
	o = o - 4
	goto B
z:
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	c = 0
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c
	if l3 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = ao + 144
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	F = 0
	if base.B2i32(ap&32 == F)|base.B2i32(uint32(E) < 65536) == F {
		goto D
	}
	m.StepsLeft = b - 1
	p = Fn6404(m, 144)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+G<<(uint(H)%32)+I<<(uint(H)%32)))) = p
	if p == 0 {
		goto E
	}
	base.MemoryCopy(m, p, l3, int32(144))
	J = G
	K = I
F:
	L = 2
	*(*int32)(unsafe.Add(a, uint32(c+J<<(uint(L)%32)+K<<(uint(L)%32)+4))) = 0
	goto q
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = 2
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c+B<<(uint(C)%32)+D<<(uint(C)%32)))) = 0
	J = B
	K = D
	goto F
D:
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	goto b
E:
	v = 0
	goto e
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = at
	W = as
	goto w
v:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
x:
	Z = 0
	goto y
j:
	ac = ab
	goto k
m:
	m.StepsLeft = b - 1
	Fn6405(m, x)
	a = m.M
	b = m.StepsLeft
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ae
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	Fn6405(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	goto b
n:
	aw = *(*int32)(unsafe.Add(a, uint32(x+f)))
	m.StepsLeft = b - 1
	Fn6405(m, aw)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn2085(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aJ, c, Q, R, aK, p, aL, S, T, aM, U, aN, f, V, W int32
	var q, aO, r, aP, s, aQ, t, aR, x, g, X, Y, Z, aa, y, ab int32
	var ac, ad, z, ae, af, aS, j, ag, ah, ai, A, aT, aU, aj, aV, aW int32
	var ak, al, am, B, C, D, E, aX, aY, an, ao, aZ, ap, a0, a1, a2 int32
	var a3, a4, a5, F, k, G, H, a6, aq, a7, a8, a9, ba, bb, bc, ar int32
	var as, bd, be, bf, bg, bh, d, bi, u, bj, v, bk, at, w, bl, I int32
	var h, au, av, aw, ax, J, ay, az, aA, K, aB, aC, bm, l, i, n int32
	var bn, aD, bo, bp, bq, br, aE, e, aF, bs, bt, L, N, bu, bv, bw int32
	var aG, O, P, aH, bx, by, aI, bz, bA int32
	_ = bq
	o = 0
	aJ = m.G0
	c = aJ - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = o
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Q-3) <= 4294967293 {
		goto m
	}
	p = l0 + 48
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL != 6 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U != 0 {
		f = U
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, 12))
	ah = 0
	ai = aN
o:
	if Q == 1 {
		goto g
	}
	A = l0 - -64
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aT == 4 {
		goto p
	}
	aj = 2
	m.StepsLeft = b - 1
	aV = Fn685(m, A, c+220, aj)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto g
	}
	ak = A
	al = aj
	am = 0
q:
	B = 9
	C = ak
	D = al
	E = am
j:
	m.StepsLeft = b - 1
	Fn661(m, B, D, 0, E, C)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
g:
	if 4096 <= uint32(ai) {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if an&-1073746109 != 0 {
		goto s
	}
	ap = c + 172
	base.MemoryFill(m, ap, int32(0), int32(48))
	m.StepsLeft = b - 1
	a0 = Fn2061(m, ah+16, an&4284, ap)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	switch a0 + 3 {
	case 0:
		goto h
	default:
	case 3:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	R = 1
	m.StepsLeft = b - 1
	Fn660(m, R, 2)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		B = R
		C = o
		D = o
		E = o
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	V = 16
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = f + V
	if q&3 == 0 {
		g = q
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO == 0 {
		goto u
	}
	r = f + 17
	if r&3 == 0 {
		g = r
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		j = r
		goto d
	}
	s = f + 18
	if s&3 == 0 {
		g = s
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ == 0 {
		j = s
		goto d
	}
	t = f + 19
	if t&3 == 0 {
		g = t
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 0 {
		j = t
		goto d
	}
	x = f + 20
	if x&3 != 0 {
		j = x
		goto d
	}
	g = x
c:
	X = g - 5
	Y = g - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	y = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = y
		goto v
	}
	ad = aa
	z = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aS != 0 {
		ad = af
		z = z + ae
		goto w
	}
	j = af
d:
	ag = j - q
x:
	if W == ag {
		ah = f
		ai = W
		goto o
	}
	B = 9
	C = p
	D = 1
	E = V
	goto j
n:
	S = 1
	m.StepsLeft = b - 1
	T = Fn678(m, p, S)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if T != 0 {
		f = T
		goto i
	}
	ak = p
	al = S
	am = 16
	goto q
u:
	ag = 0
	goto x
p:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aU
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4096
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8418986, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	ao = 0
	m.StepsLeft = b - 1
	Fn6150(m, ao, 2, 8460147, ao)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	m.StepsLeft = b - 1
	a4 = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	F = 0
	k = F
	G = F
	H = F
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if uint32(a6) <= uint32(H) {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	if aq == 0 {
		goto k
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+k)))
	m.StepsLeft = b - 1
	ba = Fn1385(m, a9, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		aE = 1
		goto B
	}
k:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	if bc&64 != 0 {
		goto C
	}
D:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d = *(*int32)(unsafe.Add(a, uint32(bh+k)))
	if d&3 == 0 {
		h = d
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto E
	}
	u = d + 1
	if u&3 == 0 {
		h = u
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bj == 0 {
		l = u
		goto f
	}
	v = d + 2
	if v&3 == 0 {
		h = v
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bk == 0 {
		l = v
		goto f
	}
	at = 3
	w = d + at
	if w&at == 0 {
		h = w
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bl == 0 {
		l = w
		goto f
	}
	I = d + 4
	if I&3 != 0 {
		l = I
		goto f
	}
	h = I
e:
	au = h - 5
	av = h - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	ax = au + aw
	J = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = J
		goto F
	}
	aA = ax
	K = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bm != 0 {
		aA = aC
		K = K + aB
		goto G
	}
	l = aC
f:
	i = l - d
H:
	m.StepsLeft = b - 1
	n = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aD = n + 16
	if i != 0 {
		goto I
	}
J:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aD))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bq = Fn4452(m, bp, c+152)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
l:
	aE = G
B:
	k = k + 4
	G = aE
	H = H + 1
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a2 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if a3 != 0 {
		goto y
	}
	goto h
A:
	e = c + 172
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aF != 0 {
		goto K
	}
L:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bw != 0 {
		goto M
	}
N:
	if G&1 == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	if bz != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4465(m, aI)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	ar = c + 8
	as = 0
	base.MemoryFill(m, ar, as, int32(144))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+188))
	be = *(*int32)(unsafe.Add(a, uint32(bd+k)))
	m.StepsLeft = b - 1
	bf = Fn6505(m, be, ar, as)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bg&61440 != 16384 {
		goto l
	}
	goto D
E:
	i = 0
	goto H
I:
	base.MemoryCopy(m, aD, d, i)
	goto J
K:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aF + bs<<2
	N = bt
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(e)+16))
		m.StepsLeft = b - 1
		Fn6405(m, bv)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn6405(m, bu)
	a = m.M
	b = m.StepsLeft
	L = L + 4
	N = N - 1
	goto O
M:
	aG = 0
	O = aG
	P = aG
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(uint32(bx) <= uint32(P)) {
		by = *(*int32)(unsafe.Add(a, uint32(O+aH)))
		m.StepsLeft = b - 1
		Fn6405(m, by)
		a = m.M
		b = m.StepsLeft
		O = O + 4
		P = P + 1
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn6405(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto N
	goto Q
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, S, j, k, T, l, n, U, o, V, W, X, p, Y, Z int32
	var aa, q, r, e, d, s, ab, ac, f, t, c, u, v, w, x, ad int32
	var y, z, ae, A, B, C, D, af, ag, ah, E, ai, F, aj, G, H int32
	var ak, I, J, al, K, am, an, ao, L, g, N, O, P, Q, R int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if S == i {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto j
	}
	q = h
	r = 0
k:
	e = r
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto l
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l1 != 0 {
		goto n
	}
	c = t<<8 + d
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto p
	}
	v = c - 56320
	if uint32(v) <= 1023 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ae) < uint32(A+B) {
		goto r
	}
	D = A << 2
	if D != 0 {
		goto s
	}
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = ag + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(ai) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
a:
	m.StepsLeft = b
	return 15
e:
	R = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	m.StepsLeft = b
	return R
d:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return Q
h:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == j {
		Q = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(T) < uint32(l+n) {
		goto u
	}
	o = l << 2
	if o != 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + X
	goto i
u:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(U)
	goto a
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, V+n<<2, k, o)
	goto w
x:
	q = p - 1
	r = 1
	goto k
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(Y) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= uint32(Z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto x
y:
	P = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O + 1
	Q = P
	goto f
g:
	N = g + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(N) < uint32(l3) {
		goto z
	}
	goto y
l:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(s) {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ac) <= uint32(ab) {
		goto a
	}
	g = s
	goto g
A:
	m.StepsLeft = b
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(L) {
		goto e
	}
	g = L
	goto g
b:
	e = 0
	goto c
p:
	if c&-2048 != 55296 {
		goto C
	}
	G = 56320
	if c&G != G {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ak) < uint32(I+J) {
		goto D
	}
	K = I << 2
	if K != 0 {
		goto E
	}
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an + ao
	goto b
n:
	c = d<<8 | t
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = u<<10 + v - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ad+w<<2))) = x
	goto b
r:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + C
	goto a
s:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, af+B<<2, z, D)
	goto t
C:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aj+F<<2))) = c
	goto b
D:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(al)
	goto a
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, am+J<<2, H, K)
	goto F
z:
	e = 1
	d = O
	goto c
}
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, c, g, h, e, L, N, aw, O, ax, x, s, P, Q, ay, d int32
	var y, R, S, T, az, z, aA, U, A, B, C, t, V, u, f, D int32
	var W, X, Y, Z, aa, aB, i, E, j, v, k, ab, ac, l, ad, n int32
	var o, p, ae, q, aC, af, aD, F, ag, ah, ai, aj, ak, aE, aF, al int32
	var aG, G, am, aH, H, an, aI, I, aJ, r, J, aK, aL, ao, ap, aq int32
	var ar, aM, aN, w, as, aO, aP, K, at, au int32
	_ = aO
	if l3 != 0 {
		goto h
	}
	av = m.G0
	c = av - 4112
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102]))) = c + 4096
	g = l0 + l1<<2
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[103]))) = c
	h = l0
	e = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(g) {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[103])))
	P = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102])))
	Q = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = s
	y = e - s
	R = l0 + y<<2
	S = base.B2i32(uint32(g) <= uint32(R))
	if S == Q {
		goto j
	}
	aq = s
	ar = y
k:
	m.StepsLeft = a - 1
	aM = Fn2487(m, aq, ar, l2, S)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	w = aM
d:
	as = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if as == c {
		K = w
		goto e
	}
	m.StepsLeft = a - 1
	aO = Fn2270(m, as)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = w
e:
	m.G0 = d + 16
	at = K
l:
	m.G0 = c + 4112
	au = at
m:
	m.StepsLeft = a
	return au
h:
	au = l3
	goto m
i:
	L = *(*int32)(unsafe.Add(b, uint32(h)))
	N = h + 4
	if 127 < uint32(L) {
		h = N
		goto c
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102])))
	if uint32(e) < uint32(aw) {
		x = e
		goto f
	}
	m.StepsLeft = a - 1
	O = Fn2473(m, c+4108, c+4104, c)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O != 0 {
		x = O
		goto f
	}
	at = 2
	goto l
f:
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(L)
	h = N
	e = x + 1
	goto c
a:
	m.StepsLeft = a
	return 0
b:
	K = 2
	goto e
j:
	if uint32(s) < uint32(e) {
		goto n
	}
	U = e
o:
	A = Q
	B = U
	C = 128
	t = R
	V = 72
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(t) < uint32(g) {
		goto q
	}
	ap = *(*int32)(unsafe.Add(b, uint32(d)+12))
	aq = ap
	ar = B - ap
	goto k
n:
	if uint32(P) <= uint32(e) {
		goto r
	}
	z = e
s:
	aA = 45
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(aA)
	U = z + 1
	goto o
r:
	m.StepsLeft = a - 1
	T = Fn2473(m, d+12, d+8, c)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	z = T
	goto s
q:
	u = l0
	f = -1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(g) {
		goto u
	}
	Y = 13
	Z = f - C
	aa = (t-l0)>>2 + 1
	aB = base.I32_div_u_s(A^-1, aa)
	if uint32(aB) < uint32(Z) {
		w = Y
		goto d
	}
	i = l0
	E = B
	j = Z*aa + A
	v = t
	k = V
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < uint32(g) {
		goto v
	}
	ao = 1
	A = j + ao
	B = E
	C = f + ao
	t = v
	V = k
	goto p
u:
	D = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(D) < uint32(f) {
		goto w
	}
	W = f
x:
	if uint32(D) < uint32(C) {
		goto y
	}
	X = W
z:
	u = u + 4
	f = X
	goto t
w:
	W = D
	goto x
y:
	X = f
	goto z
v:
	ab = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(ab) < uint32(f) {
		goto A
	}
	l = j
B:
	ad = i + 4
	if ab != f {
		i = ad
		j = l
		goto g
	}
	n = l
	o = E
	p = 36
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k+26) <= uint32(p) {
		goto D
	}
	ae = p + (0 - k)
E:
	if uint32(p) <= uint32(k) {
		goto F
	}
	q = ae
G:
	if uint32(q) <= uint32(n) {
		goto H
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(aF) <= uint32(o) {
		goto I
	}
	G = o
J:
	if uint32(n) < 26 {
		goto K
	}
	am = 0
L:
	aH = n + am + 22
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(aH)
	H = 1
	an = (v - l0) >> 2
	aI = base.I32_div_u_s(l, int32(700))
	if an == y {
		goto M
	}
	I = int32(uint32(l) >> (uint(H) % 32))
N:
	aJ = base.I32_div_u_s(I, an+H)
	r = I + aJ
	J = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 456 <= uint32(r) {
		goto P
	}
	aL = base.I32_div_u_s(r*36&65532, (r+38)&65535)
	i = ad
	E = G + H
	j = 0
	v = v + 4
	k = J + aL
	goto g
A:
	ac = j + 1
	if ac == 0 {
		w = Y
		goto d
	}
	l = ac
	goto B
D:
	ae = 26
	goto E
F:
	q = 1
	goto G
H:
	aC = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(aC) <= uint32(o) {
		goto Q
	}
	F = o
R:
	ag = n - q
	ah = 36 - q
	ai = base.I32_div_u_s(ag, ah)
	aj = q + (ag - ai*ah)
	if uint32(aj) < 26 {
		goto S
	}
	ak = 0
T:
	aE = aj + ak + 22
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(aE)
	n = ai
	o = F + 1
	p = p + 36
	goto C
Q:
	m.StepsLeft = a - 1
	af = Fn2473(m, d+12, d+8, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	F = af
	goto R
S:
	ak = 75
	goto T
I:
	m.StepsLeft = a - 1
	al = Fn2473(m, d+12, d+8, c)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	G = al
	goto J
K:
	am = 75
	goto L
M:
	I = aI
	goto N
P:
	aK = base.I32_div_u_s(r, int32(35))
	r = aK
	J = J + 36
	goto O
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[104]))) = c + 16384
	e = l0 + 16
	T = 2
	D = (l1 - e) >> (uint(T) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[105]))) = c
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
	as = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[105])))
	m.StepsLeft = a - 1
	aM = Fn2486(m, as, (j-as)>>2, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	f = aM
d:
	at = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[105])))
	if c == at {
		B = f
		goto f
	}
	m.StepsLeft = a - 1
	aO = Fn2270(m, at)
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
	aC = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[104])))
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
	X = Fn2475(m, c+16396, c+16392, c)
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
	ai = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[105])))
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
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[104])))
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
	al = Fn2475(m, c+16396, c+16392, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if al == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[105])))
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
	aZ = Fn2471(m, av)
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
func Fn2648(m *base.Module, l0 int32, l1 int32) {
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
	U = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn661(m, u, w, t, x, v)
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
	d = Fn2229(m)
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
	aL = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	aM = Fn498(m, aL, 8486187, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn2195(m, d)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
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
	Fn660(m, I, H)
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
	f = *(*int32)(unsafe.Add(a, _consts[106]))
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
	aT = Fn2237(m, d, y, e)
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
	aV = Fn2238(m, d, z, e)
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
	aX = Fn2225(m, d, X)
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
	aZ = Fn2239(m, d, aa, e)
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
	a1 = Fn2240(m, d, A, e)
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
	a3 = Fn2241(m, d, ad, e)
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
	a5 = Fn2242(m, d, af, e)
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
	a7 = Fn2227(m, o, d, B, ai)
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
	a9 = Fn2171(m, o)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2195(m, d)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	aR = Fn498(m, aQ, 8399483, 0)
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
	be = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	bf = Fn707(m, l1, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = p
	*(*int32)(unsafe.Add(a, uint32(aj-8))) = 9230808
	goto H
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bg, c, q, r, d, bh, j, T, U, bi, z, bj, bk, bl, V int32
	var bm, bn, bo, bp, W, X, bq, br, bs, bt, A, s, B, Y, Z, aa int32
	var bu, ab, ac, ad, ae, af, C, ag, ah, ai, aj, bv, ak, D, al, am int32
	var an, bw, ao, bx, by, ap, E, F, aq, i, bz, bA, bB, bC, bD, o int32
	var bE, h, ar, as, at, t, au, bF, u, G, av, bG, v, H, aw, bH int32
	var w, ax, k, ay, az, I, aA, J, aB, aC, x, bI, K, aD, aE, aF int32
	var aG, aH, y, bJ, aI, aJ, bK, aK, L, e, l, f, aL, aM, aN, aO int32
	var bL, aP, aQ, bM, bN, bO, bP, n, g, aR, aS, aT, aU, bQ, aV, aW int32
	var bR, bS, bT, bU, bV, bW, bX, bY, p int32
	var aX, aY, bZ, b0, aZ, a0, a1, a2, N, a3, O, a4, a5, P, a6, a7 int64
	var b1, b2, a8, a9, ba, b3, b4, b5, b6, b7, b8, b9, bb, ca, bc, bd int64
	var be, cb, cc, cd, ce, cf, cg, ch, bf, Q, R, ci, cj int64
	_, _, _, _ = bm, bE, bT, bX
	S = 0
	bg = m.G0
	c = bg - 704
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = S
	q = -1
	if l3 == S {
		p = q
		goto b
	}
	r = 0
	m.StepsLeft = b - 1
	d = Fn2682(m, l0, l1, r, l4, r, c+700, r, r)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if d != 0 {
		goto g
	}
	if j == 0 {
		p = q
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn2581(m, j)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if d == 0 {
		p = q
		goto b
	}
	m.StepsLeft = b - 1
	bX = Fn3023(m, d, 3)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	p = q
b:
	m.G0 = c + 704
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 420
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if T != 0 {
		goto h
	}
	U = 8565129
i:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	m.StepsLeft = b - 1
	Fn3041(m, d, 8593257, c - -64)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = c + 176
	m.StepsLeft = b - 1
	bj = Fn2683(m, d, z)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(bj-300) < 4294967196 {
		goto j
	}
	V = 16457
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bl | V
	m.StepsLeft = b - 1
	bm = Fn3033(m, d, 8593493, 8)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bo = Fn2683(m, d, z)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if uint32(bo-300) < 4294967196 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if W != 0 {
		goto l
	}
	X = 8565129
m:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	m.StepsLeft = b - 1
	Fn3041(m, d, 8593247, c+48)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	br = Fn2683(m, d, z)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if uint32(br-300) <= 4294967195 {
		goto n
	}
	A = c + 176 | 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = A + 1
	B = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Y = B & 255
	if base.B2i32(Y == 32)|base.B2i32(4294967290 < uint32(B-14)) != 0 {
		A = s
		goto o
	}
	Z = 1
	switch Y - 43 {
	case 0:
		aa = Z
		goto e
	default:
	case 2:
		goto p
	}
	ab = s - 1
	ac = B
	ad = Z
q:
	ae = 0
	af = ac - 48
	if uint32(af) <= 9 {
		goto r
	}
	D = ae
s:
	if ad != 0 {
		goto t
	}
	al = D
u:
	aX = base.I64_extend_i32_s(al)
v:
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = aX
	am = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if am != 0 {
		goto w
	}
	an = 8565129
x:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	m.StepsLeft = b - 1
	Fn3041(m, d, 8593237, c+32)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ao = c + 176
	m.StepsLeft = b - 1
	bx = Fn2683(m, d, ao)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 213 {
		goto c
	}
	ap = ao | 3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = ap + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32((F-58)&255) < 246 {
		goto z
	}
	aq = 0
A:
	if aq != 0 {
		ap = E
		goto y
	}
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 132
	i = c + 128
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 148
	m.StepsLeft = b - 1
	bz = Fn6364(m, E, 8516078, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 6 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bB - 1900
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = -1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bC - 1
	bD = m.G0
	o = bD - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aY = 1000000000
	m.StepsLeft = b - 1
	bE = Fn6234(m, 0, aY, o+8)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	b0 = base.I64_div_u_s(bZ, aY)
	m.G0 = o + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b0
	aZ = *(*int64)(unsafe.Add(a, uint32(c+72)))
	h = c + 80
	ar = 0
	as = -1
	if uint64(aZ-67908586878892801) < 18310926899920143615 {
		L = as
		goto f
	}
	a0 = aZ - 951868800
	a1 = 86400
	a2 = base.I64_div_s(a0, a1)
	N = a0 - a2*a1
	a3 = 63
	O = N>>(uint(a3)%64) + a2
	a4 = 146097
	a5 = base.I64_div_s(O, a4)
	P = O - a5*a4
	at = base.I32_wrap_i64(P)
	if P < 0 {
		goto B
	}
	t = at
C:
	au = 36524
	bF = base.I32_div_u_s(t, au)
	if uint32(t-146096) < uint32(au) {
		goto D
	}
	u = bF
E:
	G = u*-36524 + t
	av = 1461
	bG = base.I32_div_s(G, av)
	if uint32(G-36525) < uint32(av) {
		goto F
	}
	v = bG
G:
	H = v*-1461 + G
	aw = 365
	bH = base.I32_div_s(H, aw)
	if uint32(H-1460) < uint32(aw) {
		goto H
	}
	w = bH
I:
	ax = 31
	k = w*-365 + H
	if ax <= k {
		goto J
	}
	aC = k
	x = ar
K:
	bI = base.B2i32(9 < uint32(x))
	a6 = (P>>(uint(a3)%64)+a5)*400 + base.I64_extend_i32_s(v<<2+u*100+w) + base.I64_extend_i32_u(bI)
	if uint64(a6-2147483548) < 18446744069414584320 {
		L = as
		goto f
	}
	K = 0
	aD = 306
	if k < aD {
		goto L
	}
	aE = k - aD
M:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aE
	a7 = base.I64_rem_s(O+3, int64(7))
	aF = base.I32_wrap_i64(a7)
	if a7 < 0 {
		goto N
	}
	aG = aF
O:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC + 1
	aH = base.I32_wrap_i64(N)
	if N < 0 {
		goto P
	}
	y = aH
Q:
	bJ = base.I32_div_u_s(y, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = base.I32_wrap_i64(a6) + 100
	aI = 60
	aJ = base.I32_div_u_s(y, aI)
	bK = base.I32_rem_u_s(aJ, aI)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bK
	if 9 < uint32(x) {
		goto R
	}
	aK = 2
S:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK + x
	*(*int32)(unsafe.Add(a, uint32(h))) = y - aJ*60
	L = 0
f:
	if L < 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 10455030
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	e = h
U:
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	l = m.G0
	f = l + -64
	m.G0 = f
	m.StepsLeft = b - 1
	b2 = Fn6280(m, e)
	a = m.M
	b = m.StepsLeft
	aL = l + -16
	aM = l + -12
	aN = l + -52
	aO = l + -8
	m.StepsLeft = b - 1
	Fn6278(m, aL, aM, aN, aO)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if aQ != bM {
		goto V
	}
	a8 = 0
W:
	if 0 <= aQ {
		goto X
	}
	a9 = 0
Y:
	ba = b2 - (a9 + base.I64_extend_i32_s(aP))
	m.StepsLeft = b - 1
	Fn6278(m, aL, aM, aN, aO)
	a = m.M
	b = m.StepsLeft
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(f)+52)))
	m.StepsLeft = b - 1
	bN = Fn6277(m, ba+b3, l+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= bN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 61
	bb = -1
aa:
	m.G0 = f - -64
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bP + base.I32_wrap_i64(b1-bb)
	n = m.G0
	g = n + -64
	m.G0 = g
	m.StepsLeft = b - 1
	ca = Fn6280(m, i)
	a = m.M
	b = m.StepsLeft
	aR = n + -16
	aS = n + -12
	aT = n + -52
	aU = n + -8
	m.StepsLeft = b - 1
	Fn6278(m, aR, aS, aT, aU)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if aW != bR {
		goto ab
	}
	bc = 0
ac:
	if 0 <= aW {
		goto ad
	}
	bd = 0
ae:
	be = ca - (bd + base.I64_extend_i32_s(aV))
	m.StepsLeft = b - 1
	Fn6278(m, aR, aS, aT, aU)
	a = m.M
	b = m.StepsLeft
	cb = int64(*(*int32)(unsafe.Add(a, uint32(g)+52)))
	m.StepsLeft = b - 1
	bS = Fn6277(m, be+cb, n+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= bS {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 61
	bf = -1
ag:
	m.G0 = g - -64
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bf
ah:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
	R = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	cj = base.I64_div_s(ci+4095, int64(4096))
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = base.I64_extend32_s(cj)
	m.StepsLeft = b - 1
	bT = Fn3023(m, d, 3)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2581(m, j)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	p = 0
	goto b
h:
	U = T + 16
	goto i
j:
	V = 32768
	goto k
l:
	X = W + 16
	goto m
n:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if bt&64 != 0 {
		aX = 0
		goto v
	}
	goto d
e:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	ab = s
	ac = bu
	ad = aa
	goto q
p:
	aa = 0
	goto e
r:
	C = ab + 1
	ag = af
	ah = ae
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 10
	aj = ah*ai - ag
	bv = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ak = bv - 48
	if uint32(ak) < uint32(ai) {
		C = C + 1
		ag = ak
		ah = aj
		goto ai
	}
	D = aj
	goto s
t:
	al = 0 - D
	goto u
w:
	an = am + 16
	goto x
c:
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = -1
	goto ah
z:
	aq = F
	goto A
B:
	t = at + 146097
	goto C
D:
	u = 3
	goto E
F:
	v = 24
	goto G
H:
	w = 3
	goto I
J:
	ay = k
	az = ax
	I = ar
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = I + 1
	J = ay - az
	aB = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[108]))))
	if aB <= J {
		ay = J
		az = aB
		I = aA
		goto aj
	}
	aC = J
	x = aA
	goto K
L:
	aE = k + base.B2i32(w == K)&(base.B2i32(u == K)|base.B2i32(v != K)) + 59
	goto M
N:
	aG = aF + 7
	goto O
P:
	y = aH + 86400
	goto Q
R:
	aK = -10
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[45])) = 61
	e = 0
	goto U
V:
	a8 = base.I64_extend_i32_s(bL - aP)
	goto W
X:
	a9 = a8
	goto Y
Z:
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b9
	bb = ba
	goto aa
ab:
	bc = base.I64_extend_i32_s(bQ - aV)
	goto ac
ad:
	bd = bc
	goto ae
af:
	cc = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = ch
	bf = be
	goto ag
}
func Fn2760(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn678(m, u, L)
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
	Fn661(m, l, k, 0, n, j)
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
	Fn2759(m, C, c+8, R, T, 0, D, S, aM)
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
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn660(m, I, 4)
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
	ar = Fn685(m, x, c+y, y)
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
	Q = Fn678(m, w, P)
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
	Fn6150(m, Y, 8192, 8512398, Y)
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
		X = 8463158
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
	aC = Fn656(m, A)
	a = m.M
	b = m.StepsLeft
	t = aC
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn667(m, 1, 8456732, c)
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
	X = 8477279
	goto k
C:
	t = 8481381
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
	o = Fn4877(m, d, 1, e, 24)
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
	g = Fn4873(m, e&-8+24)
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
func Fn2785(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, y, X, z, Y, q, Z, aa, A, B, ab, C, D, E, F, ac int32
	var r, o, ad, G, ae, H, d, af, s, i, g, c, f, I, t, J int32
	var h, ag, ah, ai, u, e, K, aj, L, v, N, O, ak, al, P, Q int32
	var am, an, w, R, ao, j, ap, aq, k, ar, as, l, at, S, au, av int32
	var n, T, aw, ax, ay, U, V, x, az, W int32
	p = 0
	y = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != y {
		goto h
	}
	q = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto i
	}
	A = 1
	m.StepsLeft = b - 1
	B = Fn678(m, q, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		r = B
		goto b
	}
	C = q
	D = 9
	E = A
	F = 4
j:
	m.StepsLeft = b - 1
	Fn661(m, D, E, 0, F, C)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if o == 0 {
		goto k
	}
	G = 3
	ae = base.I32_div_u_s(o*G, int32(66))
	H = ae + o + 1
	m.StepsLeft = b - 1
	d = Fn4876(m, G, H, 24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H * 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	i = o
	g = r + 16
	c = s
	f = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto l
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ao)
	j = c - s
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	k = Fn4877(m, d, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = as & -513
	x = k
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if az&64 != 0 {
		goto n
	}
	W = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	m.StepsLeft = b
	return
h:
	z = 1
	m.StepsLeft = b - 1
	Fn660(m, z, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		C = p
		D = y
		E = p
		F = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aa
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	m.StepsLeft = b
	return
e:
	i = J
	g = t
	c = V
	f = U
	goto c
f:
	aw = 61
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[109]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[109]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(ay)
	U = T
	V = n + 3
	goto e
p:
	n = c
	T = O
	goto f
l:
	I = 1
	t = g + I
	J = i - I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(J == 0)|base.B2i32(h != 13) != 0 {
		goto q
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag == 10 {
		ah = 13
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ai)
		u = 2
		i = i - u
		g = g + u
		c = c + u
		f = 0
		goto c
	}
q:
	e = base.I32_extend8_s(h)
	K = 0
	if base.B2i32(h == 127)|base.B2i32(uint32(h) < 32)|base.B2i32(e == 127)|(base.B2i32(e == 61)|base.B2i32(e < K)) == K {
		goto r
	}
s:
	L = 224
	v = -77
	N = 255
	O = f + 3
	if base.B2i32(base.B2i32(e&240 == L)&base.B2i32(uint32(f-67) <= uint32(v))|(base.B2i32(uint32((e+11)&N) < 203)&base.B2i32(76 <= uint32(O))|base.B2i32(e&L == 192)&base.B2i32(uint32(f-70) <= uint32(v))) == 0)&(base.B2i32(uint32(v) < uint32(f+-64))|base.B2i32(4 < uint32((e+16)&N))) != 0 {
		goto p
	}
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ak)
	al = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(al)
	P = 3
	n = c + P
	T = P
	goto f
g:
	Q = f + 1
	if 76 <= uint32(Q) {
		goto t
	}
	w = c
	R = Q
u:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(e)
	U = R
	V = w + 1
	goto e
r:
	if e != 32 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aj != 13 {
		goto g
	}
	goto s
t:
	am = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(am)
	an = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(an)
	w = c + 3
	R = 1
	goto u
d:
	m.StepsLeft = b - 1
	l = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	S = j + 1
	if S != 0 {
		goto v
	}
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto x
	}
y:
	x = l
	goto m
v:
	base.MemoryCopy(m, l+16, s, S)
	goto w
x:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av - 1
	goto y
n:
	W = 6
	goto o
}
func Fn2792(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, c, n, R, x, S, T, o, U, V, W, X, y, z, A int32
	var B, p, C, Y, Z, D, aa, ab, q, r, ac, ad, E, ae, af, F int32
	var j, ag, ah, k, ai, aj, ak, h, g, s, al, e, am, an, ao, ap int32
	var aq, d, G, H, I, J, ar, as, at, au, l, av, K, i, aw, ax int32
	var ay, L, az, N, aA, aB, O, P, t, u, v, w, aC int32
	_ = ai
	f = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967292 {
		goto h
	}
	x = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 9 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	if y != 0 {
		goto k
	}
	z = 14
l:
	A = 1
	if y != 0 {
		goto m
	}
	B = 9
n:
	t = x
	u = z
	v = A
	w = B
e:
	m.StepsLeft = b - 1
	Fn661(m, w, v, 0, u, t)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn660(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		t = f
		u = f
		v = f
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	p = l0 - -64
	C = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto o
	}
	D = 2
	m.StepsLeft = b - 1
	aa = Fn685(m, p, c+8, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		O = p
		P = D
		goto g
	}
p:
	q = 0
	if n == 2 {
		h = q
		g = q
		goto c
	}
	r = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 4 {
		goto q
	}
	E = 3
	m.StepsLeft = b - 1
	ae = Fn685(m, r, c+4, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		O = r
		P = E
		goto g
	}
r:
	if n != 4 {
		h = q
		g = 0
		goto c
	}
	F = l0 + 96
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ag != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4548(m, j+8)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	h = F
	g = c + 12
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 0 {
		goto t
	}
	m.StepsLeft = b - 1
	e = Fn4873(m, s&2147483640+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G0
	d = aq - 80
	m.G0 = d
	G = 0
	base.MemoryFill(m, d+12, G, int32(68))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	H = e + 16
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	if g != 0 {
		goto u
	}
	I = G
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(I)
	J = 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	m.StepsLeft = b - 1
	ar = Fn3032(m, C, J, 0, d+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto w
	}
	l = -1
x:
	m.G0 = d + 80
	m.StepsLeft = b - 1
	Fn2956(m, C)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 <= l {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	T = *(*int32)(unsafe.Add(a, _consts[110]))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if T == U {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[111]))
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == W {
		goto f
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto j
k:
	z = 0
	goto l
m:
	B = A
	goto n
g:
	t = O
	u = 0
	v = P
	w = 9
	goto e
o:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	goto r
s:
	ah = m.G0
	k = ah - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	m.StepsLeft = b - 1
	ai = Fn757(m, j, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = k + 16
	h = F
	g = c + 12
	goto c
t:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
u:
	I = 2
	goto v
w:
	if g != 0 {
		goto z
	}
A:
	au = *(*int32)(unsafe.Add(a, uint32(d)+72))
	l = au
	goto x
z:
	at = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	goto A
y:
	if h == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aw != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4548(m, i+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	az = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if az&64 != 0 {
		goto C
	}
	N = 262
D:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(aA)
	goto b
B:
	m.StepsLeft = b - 1
	Fn761(m, i, K)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
C:
	N = 6
	goto D
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, by, V, bz, c, au, av, z, aw, W, ax, bA, X, bB, ay, Y int32
	var bC, d, Z, az, aA, aB, aC, aa, A, aD, aE, aF, ab, B, aG, aH int32
	var ac, ad, C, aI, aJ, h, i, t, j, bD, D, ae, E, af, aK, ag int32
	var aL, aM, ah, F, G, H, l, n, o, I, aN, J, aO, ai, aP, aQ int32
	var aR, K, L, bE, bF, bG, bH, aj, bI, bJ, bK, bL, bM, e, bN, N int32
	var bO, O, bP, aS, P, bQ, ak, p, aT, aU, aV, aW, al, aX, aY, aZ int32
	var am, a0, a1, bR, u, q, v, bS, a2, bT, bU, bV, bW, bX, an, a3 int32
	var a4, bY, bZ, w, a5, a6, b0, b1, b2, b3, ao, b4, ap, b5, b6, a7 int32
	var f, b7, Q, b8, R, b9, a8, S, ca, aq, r, a9, ba, bb, bc, ar int32
	var bd, be, bf, as, bg, bh, cb, x, s, y, cc, bi, cd, bj, ce, bk int32
	var g, bl, bm, bn, bo, cf, cg, bp, bq, ch, br, bs, ci, T, cj, ck int32
	var bt, cl, cm, cn, co, cp, cq, U, bu, cr, cs, at, bv, ct, k, bw int32
	_, _, _, _ = bF, bI, cn, cs
	if l3&1024 == 0 {
		goto r
	}
s:
	V = 0
	bz = m.G0
	c = bz - 4160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	au = -1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch av - 114 {
	case 0:
		aw = 1
		W = V
		goto l
	case 1, 2, 3, 4:
		Y = au
		goto m
	case 5:
		goto t
	case 6:
		goto u
	default:
	}
	switch av - 97 {
	case 0:
		goto v
	default:
		Y = au
	case 2:
		goto w
	}
m:
	if Y == -1 {
		goto x
	}
	if l3&16384 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bG = Fn1384(m, l1, c - -64)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto n
	}
z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l3&2048 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c - -64
	m.StepsLeft = b - 1
	bI = Fn4346(m, c+52, 8429098, c+32)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	bL = Fn3019(m, bK, c+56)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	switch bL {
	case 0:
		goto B
	case 1:
		goto j
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 438
	bX = m.G0
	an = bX - 16
	m.G0 = an
	m.StepsLeft = b - 1
	a3 = Fn6245(m, c - -64, an+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	a4 = -1
	if a3 == a4 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	bZ = Fn6241(m, a3, bY, aj)
	a = m.M
	b = m.StepsLeft
	w = bZ
D:
	m.G0 = an + 16
	if w != -1 {
		goto E
	}
F:
	at = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bv == at {
		k = at
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, bv)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	k = at
b:
	m.G0 = c + 4160
	bw = k
G:
	m.StepsLeft = b
	return bw
r:
	m.StepsLeft = b - 1
	bx = Fn1387(m, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		bw = 0
		goto G
	}
	goto s
a:
	m.StepsLeft = b
	return 0
l:
	if aw != 0 {
		goto H
	}
	ax = W | 268435456
I:
	m.StepsLeft = b - 1
	bA = Fn6384(m, l2, 43)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto J
	}
	X = ax
K:
	m.StepsLeft = b - 1
	bB = Fn6384(m, l2, 110)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto L
	}
	ay = X
M:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = ay
	Y = 0
	goto m
d:
	aw = 0
	W = z
	goto l
w:
	z = 4096
	goto d
u:
	z = 20480
	goto d
v:
	z = 4097
	goto d
t:
	z = 36864
	goto d
H:
	ax = 67108864
	goto I
J:
	X = W | 335544320
	goto K
L:
	ay = X | 4
	goto M
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn2962(m, 11198096, 0, l3, 34, 8459033, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	k = V
	goto b
n:
	k = 0
	goto b
y:
	d = c - -64
	Z = 4095
	if (d^l1)&3 != 0 {
		goto N
	}
	az = 0
	if base.B2i32(l1&3 == az)|0 == az {
		goto O
	}
	h = l1
	i = Z
	t = 1
	j = d
e:
	if t == 0 {
		K = h
		L = j
		goto k
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(bD == 0)|base.B2i32(uint32(i) < 4) != 0 {
		F = h
		G = i
		H = j
		goto o
	}
	D = h
	ae = i
	E = j
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	aK = -2139062144
	if (16843008-af|af)&aK != aK {
		l = D
		n = ae
		o = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	ag = 4
	aL = E + ag
	aM = D + ag
	ah = ae - ag
	if 3 < uint32(ah) {
		D = aM
		ae = ah
		E = aL
		goto P
	}
	F = aM
	G = ah
	H = aL
o:
	if G == 0 {
		K = F
		L = H
		goto k
	}
	l = F
	n = G
	o = H
c:
	I = l
	aN = n
	J = o
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aO)
	if aO == 0 {
		K = I
		L = J
		goto k
	}
	ai = 1
	aP = J + ai
	aQ = I + ai
	aR = aN - ai
	if aR != 0 {
		I = aQ
		aN = aR
		J = aP
		goto Q
	}
	K = aQ
	L = aP
k:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bE)
	m.StepsLeft = b - 1
	bF = Fn6393(m, K)
	a = m.M
	b = m.StepsLeft
	goto z
N:
	F = l1
	G = Z
	H = d
	goto o
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aA)
	if aA == 0 {
		goto R
	}
	aB = 4094
	aC = 1
	aa = d + aC
	A = l1 + aC
	if base.B2i32(A&3 == 0)|0 != 0 {
		h = A
		i = aB
		t = 1
		j = aa
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aD)
	if aD == 0 {
		l = A
		n = aB
		o = aa
		goto c
	}
	aE = 4093
	aF = 2
	ab = d + aF
	B = l1 + aF
	if base.B2i32(B&3 == 0)|0 != 0 {
		h = B
		i = aE
		t = 1
		j = ab
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aG)
	if aG == 0 {
		l = B
		n = aE
		o = ab
		goto c
	}
	aH = 4092
	ac = 3
	ad = d + ac
	C = l1 + ac
	if base.B2i32(C&ac == 0)|0 != 0 {
		h = C
		i = aH
		t = 1
		j = ad
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aI)
	if aI == 0 {
		l = C
		n = aH
		o = ad
		goto c
	}
	aJ = 4
	h = l1 + aJ
	i = 4091
	t = 1
	j = d + aJ
	goto e
R:
	l = l1
	n = Z
	o = d
	goto c
j:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn4827(m, bU)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k = bW
	goto b
B:
	if l4 == 0 {
		goto j
	}
	e = c - -64
	if e&3 == 0 {
		p = e
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bN == 0 {
		goto S
	}
	N = e + 1
	if N&3 == 0 {
		p = N
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bO == 0 {
		u = N
		goto g
	}
	O = e + 2
	if O&3 == 0 {
		p = O
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bP == 0 {
		u = O
		goto g
	}
	aS = 3
	P = e + aS
	if P&aS == 0 {
		p = P
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bQ == 0 {
		u = P
		goto g
	}
	ak = e + 4
	if ak&3 != 0 {
		u = ak
		goto g
	}
	p = ak
f:
	aT = p - 5
	aU = p - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 4
	aW = aT + aV
	al = aU + aV
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = al
		goto T
	}
	aZ = aW
	am = al
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	a1 = aZ + a0
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bR != 0 {
		aZ = a1
		am = am + a0
		goto U
	}
	u = a1
g:
	q = u - e
V:
	m.StepsLeft = b - 1
	v = Fn4873(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	a2 = v + 16
	if q != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(q+a2))) = uint8(bT)
	goto j
S:
	q = 0
	goto V
W:
	base.MemoryCopy(m, a2, e, q)
	goto X
C:
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	w = a4
	goto D
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a6 = l3 & 128
	if a6 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	b2 = Fn2927(m, w, l2, a5, base.B2i32(aj&1 == 0))
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ao = b2
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ao
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if b4 == 1 {
		goto aa
	}
	a7 = ao
ab:
	if a7 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	cs = Fn6233(m, w)
	a = m.M
	b = m.StepsLeft
	goto F
Y:
	m.StepsLeft = b - 1
	b0 = Fn2926(m, w, l2, a5)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ao = b0
	goto Z
aa:
	ap = 0
	m.StepsLeft = b - 1
	Fn2898(m, ap, ap, ap)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a7 = b6
	goto ab
ac:
	if l4 != 0 {
		goto ad
	}
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bj != 0 {
		goto af
	}
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a6 != 0 {
		goto ah
	}
	U = bk
ai:
	if l3&32768 == 0 {
		k = U
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cr | 8
	k = U
	goto b
ad:
	f = c - -64
	if f&3 == 0 {
		r = f
		goto h
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b7 == 0 {
		goto aj
	}
	Q = f + 1
	if Q&3 == 0 {
		r = Q
		goto h
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if b8 == 0 {
		x = Q
		goto i
	}
	R = f + 2
	if R&3 == 0 {
		r = R
		goto h
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if b9 == 0 {
		x = R
		goto i
	}
	a8 = 3
	S = f + a8
	if S&a8 == 0 {
		r = S
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ca == 0 {
		x = S
		goto i
	}
	aq = f + 4
	if aq&3 != 0 {
		x = aq
		goto i
	}
	r = aq
h:
	a9 = r - 5
	ba = r - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 4
	bc = a9 + bb
	ar = ba + bb
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = ar
		goto ak
	}
	bf = bc
	as = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cb != 0 {
		bf = bh
		as = as + bg
		goto al
	}
	x = bh
i:
	s = x - f
am:
	m.StepsLeft = b - 1
	y = Fn4873(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bi = y + 16
	if s != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(s+bi))) = uint8(cd)
	goto ae
aj:
	s = 0
	goto am
an:
	base.MemoryCopy(m, bi, f, s)
	goto ao
af:
	m.StepsLeft = b - 1
	Fn4827(m, bj)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ag
ah:
	g = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1|bm&16 != 0 {
		goto ap
	}
	bn = bl
aq:
	if bn == 0 {
		goto ar
	}
	bs = bl
as:
	if bs != 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if ci&61440 == 32768 {
		goto p
	}
	if l4 != 0 {
		goto at
	}
au:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	cn = Fn3023(m, cm, 3)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto n
p:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cp | 16
	cq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	U = cq
	goto ai
ap:
	bn = bm & 4
	goto aq
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo != 0 {
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = cg
aw:
	m.StepsLeft = b - 1
	bq = Fn6224(m, bp, g+32)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bq != 0 {
		goto ax
	}
	br = 4
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ch&-5 | br
	bs = bq
	goto as
av:
	m.StepsLeft = b - 1
	cf = Fn6348(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = cf
	goto aw
ax:
	br = 0
	goto ay
at:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if cj&64 != 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	bt = ck - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, T)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto au
}
func Fn2972(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, av, c, n, H, aw, s, ax, I, J, ay, K, d, L, az, t int32
	var aA, u, aB, v, aC, w, aD, z, g, N, O, P, Q, A, R, S int32
	var T, B, U, V, aE, o, W, X, Y, Z, aF, aa, ab, ac, aG, e int32
	var ad, ae, x, af, p, C, ag, aH, aI, aJ, aK, ah, ai, aj, D, aL int32
	var ak, aM, aN, h, i, j, k, aO, al, aP, am, aQ, q, r, E, an int32
	var aR, aS, aT, aU, ao, ap, aV, l, f, aW, aX, aY, aq, aZ, a0, F int32
	var ar, as, a1, a2, a3, a4, a5, a6, a7, a8, G, a9, ba, at, bb, au int32
	var bc, bd, be int32
	_, _, _ = aZ, a3, bc
	y = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-6) <= 4294967290 {
		goto n
	}
	s = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax != 6 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K != 0 {
		d = K
		goto g
	}
	X = 0
p:
	Y = 1
	if n == Y {
		goto q
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aF - 2 {
	case 0:
		goto r
	case 1:
		e = Y
		goto h
	default:
	}
	aa = 2
	ab = l0 - -64
	m.StepsLeft = b - 1
	ac = Fn682(m, ab, aa)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ac == 2 {
		goto s
	}
	e = base.B2i32(ac != 0)
h:
	ad = 3
	if uint32(n) < uint32(ad) {
		goto t
	}
	ae = l0 + 80
	x = 9
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if af == x {
		goto u
	}
	if af != 1 {
		goto v
	}
	p = 0
w:
	if n == 3 {
		q = p
		r = e
		goto b
	}
	C = l0 + 96
	ag = 4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aH == ag {
		goto x
	}
	m.StepsLeft = b - 1
	aJ = Fn685(m, C, c+12, 4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto i
	}
	ah = C
	ai = ag
	aj = x
y:
	h = 0
	i = ah
	j = ai
	k = aj
c:
	m.StepsLeft = b - 1
	Fn661(m, k, j, 0, h, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if E != 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	if ao != 0 {
		l = ao
		goto k
	}
	m.StepsLeft = b - 1
	ap = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ap
	l = ap
k:
	m.StepsLeft = b - 1
	f = Fn3062(m, X+16, 8519340, an|8, 0, l)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if f == 0 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY == 11198108 {
		goto B
	}
C:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto l
	}
	ar = 0
	if F <= ar {
		goto D
	}
	as = ar
E:
	m.StepsLeft = b - 1
	a1 = Fn3042(m, f, F, as)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 0 <= a1 {
		goto l
	}
	m.StepsLeft = b - 1
	a3 = Fn3023(m, f, 3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, l)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8461467, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	E = q
	an = r
	goto j
m:
	if 0 <= am {
		E = p
		an = e
		goto j
	}
	m.StepsLeft = b - 1
	Fn668(m, 5, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
F:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = aP
	goto m
G:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	am = al
	goto m
i:
	if n != 5 {
		q = p
		r = e
		goto b
	}
	D = l0 + 112
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aL - 1 {
	case 0:
		q = p
		r = e
		goto b
	default:
	case 3:
		goto G
	}
	ak = 5
	m.StepsLeft = b - 1
	aM = Fn685(m, D, c+8, ak)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto F
	}
	h = 1
	i = D
	j = ak
	k = x
	goto c
n:
	H = 1
	m.StepsLeft = b - 1
	Fn660(m, H, 5)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		ah = y
		ai = y
		aj = H
		goto y
	}
a:
	m.StepsLeft = b
	return
g:
	L = 16
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = d + L
	if t&3 == 0 {
		g = t
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA == 0 {
		goto H
	}
	u = d + 17
	if u&3 == 0 {
		g = u
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB == 0 {
		o = u
		goto f
	}
	v = d + 18
	if v&3 == 0 {
		g = v
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aC == 0 {
		o = v
		goto f
	}
	w = d + 19
	if w&3 == 0 {
		g = w
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aD == 0 {
		o = w
		goto f
	}
	z = d + 20
	if z&3 != 0 {
		o = z
		goto f
	}
	g = z
e:
	N = g - 5
	O = g - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	A = O + P
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = A
		goto I
	}
	T = Q
	B = A
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aE != 0 {
		T = V
		B = B + U
		goto J
	}
	o = V
f:
	W = o - t
K:
	if az == W {
		X = d
		goto p
	}
	h = L
	i = s
	j = 1
	k = 9
	goto c
o:
	I = 1
	m.StepsLeft = b - 1
	J = Fn678(m, s, I)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if J != 0 {
		d = J
		goto g
	}
	h = 16
	i = s
	j = I
	k = 9
	goto c
H:
	W = 0
	goto K
q:
	Z = 0
	q = Z
	r = Z
	goto b
r:
	e = 0
	goto h
s:
	h = 2
	i = ab
	j = aa
	k = 9
	goto c
t:
	q = 0
	r = e
	goto b
u:
	p = ae
	goto w
v:
	h = 15
	i = ae
	j = ad
	k = x
	goto c
x:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	goto i
z:
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	aT = Fn84(m, E, 8398808, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = aT
	goto k
A:
	m.StepsLeft = b - 1
	Fn2954(m, l)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
B:
	aq = 0
	m.StepsLeft = b - 1
	aZ = Fn3032(m, f, 2, aq, aq)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	G = Fn3048(m, f, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if G != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	au = 6
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	m.StepsLeft = b - 1
	bc = Fn3023(m, f, 3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, l)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
D:
	as = 2
	goto E
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ba&64 != 0 {
		goto N
	}
	at = 262
O:
	au = at
	goto M
N:
	at = 6
	goto O
}
func Fn3000(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, e, v, w, d, x, y, z, A, B, f, C, D int32
	var E, g, F, G, H, h, I, J, K, i, L, N, O, j, P, Q int32
	var R, k, S, T, U, l, V, W, X, n, Y, Z, aa, o, ab, ac int32
	var ad, p, ae, af, ag, q, ah, ai, aj, r, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = C, F, I, L, P, S, V, Y, ab, ae, ah, ak, an
	s = m.G0
	c = s - 352
	m.G0 = c
	m.StepsLeft = b - 1
	t = Fn3036(m, l0, c+208)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4409(m, 26)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn4417(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	aP = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*uint32)(unsafe.Add(a, uint32(c)+192)) = uint32(aP)
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*uint32)(unsafe.Add(a, uint32(c)+176)) = uint32(aQ)
	x = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = x
	aR = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*uint32)(unsafe.Add(a, uint32(c)+144)) = uint32(aR)
	y = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = z
	aS = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*uint32)(unsafe.Add(a, uint32(c)+96)) = uint32(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(c)+256))
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(aT)
	aU = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*uint32)(unsafe.Add(a, uint32(c)+64)) = uint32(aU)
	aV = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(aV)
	aW = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(aW)
	A = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	aX = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(aX)
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = c + 192
	m.StepsLeft = b - 1
	C = Fn4452(m, B, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = c + 176
	m.StepsLeft = b - 1
	F = Fn4452(m, E, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = c + 160
	m.StepsLeft = b - 1
	I = Fn4452(m, H, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = c + 144
	m.StepsLeft = b - 1
	L = Fn4452(m, K, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + 128
	m.StepsLeft = b - 1
	P = Fn4452(m, O, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + 112
	m.StepsLeft = b - 1
	S = Fn4452(m, R, k)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = c + 96
	m.StepsLeft = b - 1
	V = Fn4452(m, U, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = c + 80
	m.StepsLeft = b - 1
	Y = Fn4452(m, X, n)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = c - -64
	m.StepsLeft = b - 1
	ab = Fn4452(m, aa, o)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = c + 48
	m.StepsLeft = b - 1
	ae = Fn4452(m, ad, p)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = c + 32
	m.StepsLeft = b - 1
	ah = Fn4452(m, ag, q)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = c + 16
	m.StepsLeft = b - 1
	ak = Fn4452(m, aj, r)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	an = Fn4452(m, am, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, ap, 8397192, 3, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, ar, 8446618, 3, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, at, 8492333, 4, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, av, 8466108, 5, i)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, ax, 8499664, 3, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, az, 8500040, 3, k)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, aB, 8397191, 4, l)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, aD, 8475954, 4, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, aF, 8485796, 5, o)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, aH, 8485708, 5, p)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, aJ, 8485786, 5, q)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, aL, 8475786, 7, r)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, aN, 8422437, 6, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	m.G0 = c + 352
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3008(m *base.Module, l0 int32, l1 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn661(m, f, i, 0, g, h)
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
	ab = Fn3005(m, x, 5)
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
	Fn668(m, 2, 8517219, c)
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
	Fn668(m, 3, 8439532, 0)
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
	Fn668(m, 4, 8439532, 0)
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
	Fn660(m, C, 5)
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
	at = Fn685(m, o, c+12, L)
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
	O = Fn678(m, r, N)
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
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[111]))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == ap {
		goto i
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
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
	T = Fn678(m, v, S)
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
	R = Fn678(m, t, Q)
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
	Fn2953(m)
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
	B = Fn4873(m, ad+1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aR = Fn3038(m, d, B, aQ+1, c+8)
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
	Fn4827(m, B)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2956(m, d)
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
	ah = Fn3009(m, d, base.I32_extend8_s(z), base.I32_extend8_s(y), ab, aV, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2956(m, d)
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
	af = Fn3038(m, d, ae, ae, c+8)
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
	Fn2956(m, d)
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
	aY = Fn3010(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = aY
	goto H
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bE, d, aD, n, c, K, E, aE, L, bF, bG, N, O, aF, aG int32
	var aH, P, aI, aJ, aK, f, Q, u, h, aL, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, j, aM, r, bP, aN, R, bQ, aO, S, bR, aP, T, bS, aQ int32
	var U, bT, aR, V, bU, aS, aT, bV, W, aU, bW, aV, aW, F, bX, X int32
	var bY, bZ, Y, b0, o, b1, v, b2, b3, aX, g, Z, w, i, aY, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, k, aZ, s, cc, a0, aa, cd, a1, ab int32
	var ce, a2, ac, cf, a3, ad, cg, a4, ae, ch, a5, a6, ci, af, a7, cj int32
	var a8, a9, G, ck, ag, cl, cm, ah, cn, ba, x, ai, bb, co, bc, aj int32
	var ak, cp, p, q, y, bd, be, bf, al, z, am, A, an, bg, cq, cr int32
	var ao, bh, bi, bj, ap, aq, cs, ct, cu, bk, bl, bm, ar, B, as, C int32
	var at, bn, cv, cw, au, bo, bp, bq, av, aw, cx, cy, cz, br, bs, bt int32
	var cA, bu, H, cB, bv, l, cC, cD, D, ax, bw, cE, bx, ay, by, I int32
	var J, cF, bz, cG, cH, bA, az, bB, aA, aB, cI, bC, cJ, cK, cL, cM int32
	var cN, aC, cO, cP, bD, e int32
	t = 0
	bE = m.G0
	d = bE - 96
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, _consts[114]))
	if l1 != 0 {
		goto D
	}
E:
	if l2&2 == 0 {
		goto F
	}
	if l2&64 != 0 {
		goto G
	}
	bD = 11198096
H:
	e = bD
a:
	m.G0 = d + 96
	m.StepsLeft = b
	return e
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto E
d:
	e = q
	goto a
F:
	if aD != 0 {
		goto I
	}
	n = 11291900
J:
	c = t
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = l0 + c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 26) == 0 {
		goto L
	}
M:
	c = c + 1
	goto K
I:
	n = aD
	goto J
N:
	L = 0
	if base.B2i32(E != 58)|base.B2i32(uint32(c) < 2) != 0 {
		l = t
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if bF == 47 {
		goto O
	}
P:
	if c != 4 {
		l = t
		goto c
	}
	N = 8558602
	O = l0
	aF = 5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aG == aH {
		goto R
	}
	aJ = aG - aH
S:
	if aJ == 0 {
		goto g
	}
	l = t
c:
	if l2&64 != 0 {
		e = 0
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[114]))
	if cC == 0 {
		goto T
	}
	if l != 0 {
		e = l
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, _consts[115]))
	D = *(*int32)(unsafe.Add(a, uint32(cD)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ax+(bw|cE)<<2)))
	if bx == -1 {
		goto h
	}
	ay = bx + ax
	by = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if by == D {
		aA = ay
		goto i
	}
	I = ay
	J = by
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(J == 0)|base.B2i32(cF != bw) != 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bz != cG {
		goto j
	}
	m.StepsLeft = b - 1
	cH = Fn6380(m, J+16, D+16, bz)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		aA = I
		goto i
	}
j:
	bA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bA == -1 {
		goto h
	}
	az = bA + ax
	bB = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bB != D {
		I = az
		J = bB
		goto U
	}
	aA = az
i:
	aB = aA
V:
	if aB != 0 {
		goto W
	}
	bC = 0
	m.StepsLeft = b - 1
	Fn2960(m, 11198096, bC, l2, 2, 1, 15, 8452448, bC)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	e = 0
	goto a
L:
	aE = E - 43
	if base.B2i32(3 < uint32(aE))|base.B2i32(aE == 1) != 0 {
		goto N
	}
	goto M
X:
	if q == 0 {
		e = L
		goto a
	}
	if l2&8192 != 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cK == 0 {
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if cL == 1 {
		goto Y
	}
	if l2&8 == 0 {
		e = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8563382, d+32)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	e = L
	goto a
g:
	aK = 0
	f = 5381
	Q = aK
	u = aK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l0 + Q
	aL = c + u
	if 8 <= uint32(aL) {
		goto aa
	}
	r = l0 - u
	switch aL - 1 {
	case 0:
		goto ab
	case 1:
		aR = f
		V = r
		goto k
	case 2:
		goto ac
	case 3:
		aP = f
		T = r
		goto l
	case 4:
		goto ad
	case 5:
		aN = f
		R = r
		goto m
	case 6:
		goto ae
	default:
		W = f
	}
af:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = aU + (bW|W)<<2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == -1 {
		goto ah
	}
	F = aW + aU
	bX = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bX != W|-2147483648 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if X == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bY != c {
		goto e
	}
	m.StepsLeft = b - 1
	bZ = Fn6380(m, X+16, l0, c)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		Y = F
		goto n
	}
e:
	aV = F + 12
	goto ag
ai:
	if l0 == 0 {
		l = t
		goto c
	}
	goto g
O:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	if bG == 47 {
		goto ai
	}
	goto P
R:
	P = 1
	aI = aF - P
	if aI != 0 {
		N = N + P
		O = O + P
		aF = aI
		goto Q
	}
	aJ = 0
	goto S
o:
	bd = 8488371
	if p == 0 {
		goto aj
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if be != 0 {
		goto ak
	}
	bj = bd
al:
	ap = bj
	aq = 0
p:
	m.StepsLeft = b - 1
	cs = Fn6299(m, aq)
	a = m.M
	b = m.StepsLeft
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	m.StepsLeft = b - 1
	cu = Fn6299(m, ct)
	a = m.M
	b = m.StepsLeft
	bk = cs - cu
am:
	if bk != 0 {
		goto X
	}
	bl = 8564823
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bm != 0 {
		goto an
	}
	bq = bl
ao:
	av = bq
	aw = 0
q:
	m.StepsLeft = b - 1
	cx = Fn6299(m, aw)
	a = m.M
	b = m.StepsLeft
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	m.StepsLeft = b - 1
	cz = Fn6299(m, cy)
	a = m.M
	b = m.StepsLeft
	br = cx - cz
	if br == 0 {
		goto r
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p+3))))
	if base.B2i32(bs == 0)|base.B2i32(bs == 47) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	bt = 0
	m.StepsLeft = b - 1
	Fn2960(m, 11198096, bt, l2, 2, 1, 44, 8432584, d)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	e = bt
	goto a
ap:
	if Y != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	o = Fn4882(m, l0, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	v = o
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) < uint32(o+c) {
		goto as
	}
	aX = 0
	g = 5381
	Z = aX
	w = aX
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = o + Z
	aY = c + w
	if 8 <= uint32(aY) {
		goto au
	}
	s = o - w
	switch aY - 1 {
	case 0:
		goto av
	case 1:
		a4 = g
		ae = s
		goto s
	case 2:
		goto aw
	case 3:
		a2 = g
		ac = s
		goto t
	case 4:
		goto ax
	case 5:
		a0 = g
		aa = s
		goto u
	case 6:
		goto ay
	default:
		af = g
	}
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a8 = a7 + (cj|af)<<2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == -1 {
		goto aB
	}
	G = a9 + a7
	ck = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if ck != af|-2147483648 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ag == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cl != c {
		goto f
	}
	m.StepsLeft = b - 1
	cm = Fn6380(m, ag+16, o, c)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		ah = G
		goto v
	}
f:
	a8 = G + 12
	goto aA
aa:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	j = 33
	aM = 8
	f = bH + (bI+(bJ+(bK+(bL+(bM+(bN+(bO+f*j)*j)*j)*j)*j)*j)*j)*j
	Q = Q + aM
	u = u - aM
	goto Z
w:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	W = bV + aS*33
	goto af
k:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aS = bU + aR*33
	aT = V + 1
	goto w
x:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aR = bT + aQ*33
	V = U + 1
	goto k
l:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aQ = bS + aP*33
	U = T + 1
	goto x
y:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aP = bR + aO*33
	T = S + 1
	goto l
m:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aO = bQ + aN*33
	S = R + 1
	goto y
ae:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aN = bP + f*33
	R = l0 - u + 1
	goto m
ab:
	aS = f
	aT = r
	goto w
ac:
	aQ = f
	U = r
	goto x
ad:
	aO = f
	S = r
	goto y
n:
	goto ap
ah:
	Y = 0
	goto n
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = c
	q = b0
	y = l0
	goto o
b:
	m.StepsLeft = b
	return 0
as:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(b3)
	v = v + 1
	goto ar
z:
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if aj == 0 {
		l = ak
		goto c
	}
	p = bc
	q = ak
	y = aj
	goto o
aC:
	if ah != 0 {
		goto aD
	}
	ba = 31
	if uint32(ba) <= uint32(c) {
		goto aE
	}
	x = c
aF:
	if x != 0 {
		goto aG
	}
aH:
	ai = 0
	bb = d - -64
	*(*uint8)(unsafe.Add(a, uint32(bb+x))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bb
	m.StepsLeft = b - 1
	Fn6150(m, ai, 2, 8542488, d+48)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	bc = x
	aj = ai
	ak = 0
	goto z
au:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i+7))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	k = 33
	aZ = 8
	g = b4 + (b5+(b6+(b7+(b8+(b9+(ca+(cb+g*k)*k)*k)*k)*k)*k)*k)*k
	Z = Z + aZ
	w = w - aZ
	goto at
A:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	af = ci + a5*33
	goto az
s:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a5 = ch + a4*33
	a6 = ae + 1
	goto A
B:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a4 = cg + a3*33
	ae = ad + 1
	goto s
t:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	a3 = cf + a2*33
	ad = ac + 1
	goto B
C:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a2 = ce + a1*33
	ac = ab + 1
	goto t
u:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	a1 = cd + a0*33
	ab = aa + 1
	goto C
ay:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	a0 = cc + g*33
	aa = o - w + 1
	goto u
av:
	a5 = g
	a6 = s
	goto A
aw:
	a3 = g
	ad = s
	goto B
ax:
	a1 = g
	ab = s
	goto C
v:
	goto aC
aB:
	ah = 0
	goto v
aD:
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = c
	aj = l0
	ak = cn
	goto z
aE:
	x = ba
	goto aF
aG:
	base.MemoryCopy(m, d - -64, l0, x)
	goto aH
aj:
	bk = 0
	goto am
ak:
	bf = 1
	al = y + bf
	z = bd
	am = p - bf
	A = be
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bg = 0
	if base.B2i32(an == bg)|base.B2i32(am == bg) != 0 {
		ap = z
		aq = A
		goto p
	}
	if A != an {
		goto aJ
	}
aK:
	ao = 1
	bh = z + ao
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bi != 0 {
		al = al + ao
		z = bh
		am = am - ao
		A = bi
		goto aI
	}
	bj = bh
	goto al
aJ:
	m.StepsLeft = b - 1
	cq = Fn6299(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cr = Fn6299(m, an)
	a = m.M
	b = m.StepsLeft
	if cq != cr {
		ap = z
		aq = A
		goto p
	}
	goto aK
r:
	if l1 == 0 {
		l = q
		goto c
	}
	if br != 0 {
		goto aL
	}
	bu = 12
aM:
	H = bu + p + l0 + 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bv = H + 1
	if cB == 47 {
		H = bv
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bv - 2
	l = q
	goto c
an:
	ar = l0 + 1
	B = bl
	as = 16
	C = bm
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bn = 0
	if base.B2i32(at == bn)|base.B2i32(as == bn) != 0 {
		av = B
		aw = C
		goto q
	}
	if C != at {
		goto aP
	}
aQ:
	au = 1
	bo = B + au
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bp != 0 {
		ar = ar + au
		B = bo
		as = as - au
		C = bp
		goto aO
	}
	bq = bo
	goto ao
aP:
	m.StepsLeft = b - 1
	cv = Fn6299(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cw = Fn6299(m, at)
	a = m.M
	b = m.StepsLeft
	if cv != cw {
		av = B
		aw = C
		goto q
	}
	goto aQ
aL:
	bu = 1
	goto aM
T:
	e = 11198096
	goto a
h:
	aB = 0
	goto V
W:
	cI = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = cI
	goto a
Y:
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if (cM|int32(uint32(l2)>>7))&1 == 0 {
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if cN&1 != 0 {
		e = q
		goto a
	}
	aC = 0
	if l2&8 == aC {
		e = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8563518, d+16)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	e = aC
	goto a
G:
	bD = 0
	goto H
}
func Fn3144(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, k, ao, ap, e, aq, A, ar, as, at, B, C, D, p, au int32
	var q, av, aw, c, E, F, G, H, ax, ay, r, g, az, I, J, K int32
	var aA, s, L, aB, l, aC, N, O, P, Q, aD, aE, t, h, aF, R int32
	var S, T, aG, u, U, aH, n, aI, V, W, X, Y, aJ, aK, v, i int32
	var aL, Z, aa, ab, aM, w, ac, aN, o, aO, ad, ae, x, aP, aQ, af int32
	var aR, ag, aS, aT, aU, aV, aW, aX, aY, ah, aZ, ai, aj, j, a0, ak int32
	var a1, al, a2, a3, am, a4, a5, f, y, a6, a7, a8, an, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn int64
	_, _, _, _, _ = a5, ba, bc, bg, bi
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	k = (z + 52) & 255
	ao = *(*int32)(unsafe.Add(a, _consts[119]))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	A = k + aq + 3
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if as != 1 {
		goto m
	}
	D = A
n:
	p = D << 4
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-q) < uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = q + p
	c = q
	E = 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	switch z - 205 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	ae = l0 + ar
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if x&1 != 0 {
		goto s
	}
	af = x
t:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aR == 1 {
		goto u
	}
	ag = 11200352
v:
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn140(m, c, af+aS<<2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, c, ae)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[120]))
	if aW == c {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	if aY == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+24)))
	if aZ == 149 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11296016
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ai != 0 {
		goto y
	}
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a4&4 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	m.StepsLeft = b
	return
m:
	at = *(*int32)(unsafe.Add(a, uint32(e)+60))
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(B) < uint32(k) {
		goto B
	}
	C = k
C:
	D = at + A - C
	goto n
B:
	C = B
	goto C
o:
	m.StepsLeft = b - 1
	av = Fn3126(m, p)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		c = av
		E = 262144
		goto p
	}
a:
	m.StepsLeft = b
	return
b:
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	Y = d + 4
	if base.I32_popcnt(X) != 1 {
		v = W
		goto e
	}
	switch base.I32_ctz(X) {
	case 0:
		goto D
	case 1, 2, 3:
		goto E
	default:
		v = W
	}
e:
	i = v
F:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL == 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Z&65280 == 0 {
		o = i
		goto f
	}
	if Z&255 == 10 {
		goto H
	}
	w = i
I:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
	o = w
f:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c+0)+48)) = bn
	ad = aO
J:
	*(*int32)(unsafe.Add(a, uint32(c+0)+56)) = ad
	goto r
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	P = d + 8
	Q = 0
	if base.I32_popcnt(O) != 1 {
		t = Q
		goto g
	}
	switch base.I32_ctz(O) {
	case 0:
		goto K
	case 1, 2, 3:
		goto L
	default:
		t = Q
	}
g:
	h = t
M:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aF == 0 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if R&65280 == 0 {
		n = h
		goto h
	}
	if R&255 == 10 {
		goto O
	}
	u = h
P:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
	n = u
h:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c+16)+48)) = bm
	V = aI
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16)+56)) = V
	goto b
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	G = d + 32
	H = 0
	if base.I32_popcnt(F) != 1 {
		r = H
		goto i
	}
	switch base.I32_ctz(F) {
	case 0:
		goto R
	case 1, 2, 3:
		goto S
	default:
		r = H
	}
i:
	g = r
T:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if az == 0 {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&65280 == 0 {
		l = g
		goto j
	}
	if I&255 == 10 {
		goto V
	}
	s = g
W:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
	l = s
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c+32)+48)) = bl
	N = aC
X:
	*(*int32)(unsafe.Add(a, uint32(c+32)+56)) = N
	goto c
S:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	r = l0 + ay
	goto i
R:
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	g = ax
	goto T
U:
	N = 1
	goto X
V:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = J + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if aA == 0 {
		l = K
		goto j
	}
	s = K
	goto W
L:
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	t = l0 + aE
	goto g
K:
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	h = aD
	goto M
N:
	V = 1
	goto Q
O:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = S + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if aG == 0 {
		n = T
		goto h
	}
	u = T
	goto P
E:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = l0 + aK
	goto e
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = aJ
	goto F
G:
	ad = 1
	goto J
H:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = aa + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aM == 0 {
		o = ab
		goto f
	}
	w = ab
	goto I
s:
	aP = *(*int32)(unsafe.Add(a, _consts[122]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+x)))
	af = aQ
	goto t
u:
	ag = 11200356
	goto v
w:
	m.StepsLeft = b - 1
	Fn144(m, c, ae)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto x
y:
	aj = ai
	j = c + 48
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if a0 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	am = aj - 1
	if am != 0 {
		aj = am
		j = j + 16
		goto Y
	}
	goto z
A:
	a5 = 11295640
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[1])) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = a7
	*(*int32)(unsafe.Add(a, _consts[3])) = y
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = a8 - f
	if an == 16384 {
		goto Z
	}
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	if 31 < uint32(be) {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	if an == bf {
		bg = 11296748
		bh = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = bh
		*(*int32)(unsafe.Add(a, _consts[6])) = f
		bi = 11296752
		bj = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, _consts[4])) = bj + 1
		m.StepsLeft = b
		return
	}
l:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return
Z:
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if 31 < uint32(a9) {
		goto l
	}
	ba = 11296756
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bb
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	bc = 11296760
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = bd + 1
	m.StepsLeft = b
	return
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, f, d, B, o, ab, ac, j, g, p, q, r, ad, s, t int32
	var u, C, D, E, v, F, w, ae, af, ag, ah, x, ai, aj, G, c int32
	var H, ak, al, I, am, J, an, K, L, ao, N, ap, k, l, n, aq int32
	var O, ar, as, P, at, h, Q, R, S, T, y, U, V, au, W, X int32
	var z, A, Y, Z, av, i int32
	aa = m.G0
	e = aa - 48
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = B | 1
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == ab {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = 0
	p = B
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != j {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&16384 == 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ai - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	c = j
a:
	if c != -1 {
		goto o
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	H = 0
	m.StepsLeft = b - 1
	Fn4371(m, H, 8527606, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	i = H
c:
	m.G0 = e + 48
	m.StepsLeft = b
	return i
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if al == c {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(k) <= uint32(c) {
		goto q
	}
	W = f + c<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+56))))
	if X != 0 {
		goto r
	}
	z = W + 48
	A = c + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	i = z
	goto c
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = ac
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != l1 {
		goto s
	}
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ae - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		c = g
		goto a
	}
g:
	g = g + 1
	p = p + 20
	goto j
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != ad {
		goto g
	}
	s = 0
	if r == s {
		w = s
		goto h
	}
	t = l1 + 16
	u = q + 16
	C = r
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D == E {
		goto x
	}
	w = D - E
h:
	if w != 0 {
		goto g
	}
	goto t
x:
	v = 1
	F = C - v
	if F != 0 {
		t = t + v
		u = u + v
		C = F
		goto w
	}
	w = s
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	c = g
	goto a
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ah&8 != 0 {
		c = g
		goto a
	}
	goto d
v:
	af = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if af == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ag&64 == 0 {
		goto d
	}
	c = g
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = G
	c = G
	goto a
m:
	if x&524288 != 0 {
		c = j
		goto a
	}
	goto e
n:
	if x&4194304 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aj == 0 {
		goto e
	}
	c = j
	goto a
b:
	m.StepsLeft = b
	return 0
p:
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if I&134217728 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I | 134217728
	m.StepsLeft = b - 1
	J = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = J
	K = J
z:
	m.StepsLeft = b - 1
	L = Fn4449(m, K, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if L == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 1
	i = L
	goto c
y:
	am = *(*int32)(unsafe.Add(a, uint32(f)+44))
	K = am
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	N = 0
	m.StepsLeft = b - 1
	Fn4371(m, N, 8404758, e+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	i = N
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1
	if X == 20 {
		goto B
	}
	Y = 8405106
C:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	Z = 0
	m.StepsLeft = b - 1
	Fn4371(m, Z, 8429994, e+32)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	i = Z
	goto c
q:
	l = c + 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	n = l - k
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n) < uint32((aq-O)>>4) {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	P = Fn3185(m, as, k, n)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	h = P
E:
	Q = c << 4
	R = h + Q + 48
	if uint32(n) < 2 {
		z = R
		A = l
		goto f
	}
	S = k << 4
	T = Q - S
	y = S + h + 56
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	U = 16
	V = T - U
	if V != 0 {
		T = V
		y = y + U
		goto F
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = au | 67108864
	z = R
	A = l
	goto f
D:
	*(*int32)(unsafe.Add(a, _consts[1])) = O + n<<4
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ar
	goto E
B:
	Y = 8441381
	goto C
}
func Fn3240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, k, Q, l, R, S, c, d, h, T, q, U, r, V, W, s int32
	var i, X, t, Y, u, Z, aa, v, w, ab, x, ac, y, f, ad, ae int32
	var z, af, A, B, ag, C, ah, ai, D, E, g, aj, F, n, ak, G int32
	var al, H, am, an, I, ao, ap, aq, J, j, ar, as, at, au, av, o int32
	var aw, K, ax, L, ay, az, aA, p, aB, N, aC, O, aD, aE, aF, e int32
	var aG int32
	_ = at
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 6 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = w & ab & 512
	if w&64 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != 1 {
		goto e
	}
	if uint32(-25-i) < uint32(h) {
		goto k
	}
	y = i + h
	m.StepsLeft = b - 1
	f = Fn4877(m, d, 1, y, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = ae & -513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = af + 1
	if A != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z | x
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		e = l1
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		j = c
		goto c
	}
	e = l1
a:
	m.StepsLeft = b
	return e + 28
k:
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8452889, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	at = Fn4593(m, l0+as, l, k)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aw == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aB == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aC - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aF
	goto a
c:
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = l1
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + T
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		goto n
	}
	r = 262
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		e = l1
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	s = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s == 0 {
		j = d
		goto c
	}
	e = l1
	goto a
n:
	r = 6
	goto o
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + X
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y&64 != 0 {
		goto p
	}
	u = 262
q:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		e = l1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		j = c
		goto c
	}
	e = l1
	goto a
p:
	u = 6
	goto q
e:
	E = i + h
	m.StepsLeft = b - 1
	g = Fn4873(m, E&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	F = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto r
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = ak + 1
	if G != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x | 22
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + al
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&64 != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	I = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		e = l1
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		e = l1
		goto a
	}
	j = c
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	B = 16
	base.MemoryCopy(m, f+h+B, c+B, A)
	goto m
r:
	base.MemoryCopy(m, F, d+16, n)
	goto s
t:
	base.MemoryCopy(m, n+F, c+16, G)
	goto u
}
func Fn3372(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3361(m)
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
	Fn4546(m, aQ)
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
	ao = Fn4433(m, k)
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
	Fn3171(m, H, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 11295328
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
	Fn4465(m, e)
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
	Fn3359(m, f, 0, p, l1, l0)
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
	Fn4270(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn3171(m, A, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 11295328
	goto f
o:
	m.StepsLeft = b - 1
	Fn3370(m)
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
	Y = Fn3168(m, C)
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
	g = Fn4406(m)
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
	Fn3153(m)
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
	Fn4465(m, g)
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
	h = Fn4451(m, aA, K)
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
	Fn3161(m)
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
func Fn3376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, N, l, o, x, y, z, c, q, h, O, A, B, P, C int32
	var Q, R, S, D, T, U, V, W, E, X, Y, Z, aa, ab, i, ac int32
	var ad, ae, af, ag, F, ah, ai, d, j, aj, G, ak, al, am, an, r int32
	var ao, e, ap, p, aq, ar, s, as, at, au, av, aw, H, ax, t, ay int32
	var f, u, az, I, aA, n, aB, v, aC, aD, w, J, aE, k, aF, K int32
	var aG, aH, aI, aJ, aK, aL int32
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto j
	}
	if o == 10 {
		goto k
	}
	c = l
	q = o
l:
	switch q - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(q) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aL + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aj) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	G = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if al&64 != 0 {
		r = G
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3362(m, r, ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == 10 {
		goto q
	}
	t = e
r:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if I&65280 == 0 {
		n = f
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aD
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if J&65280 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	K = aF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
j:
	d = l
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	q = z
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if P == A {
		goto t
	}
	C = 0
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, h, B+C, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	D = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
t:
	C = 16
	goto u
a:
	m.StepsLeft = b
	return 0
o:
	if o != 10 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn3168(m, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ad != 2 {
		d = c
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	F = ag - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
p:
	r = j
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as != 0 {
		goto v
	}
	H = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = H
		goto g
	}
	t = H
	goto r
v:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn3174(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
	goto h
s:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, o, y, z, S, p, i, A, B, C, q, d, T, D, U, E int32
	var V, c, W, X, Y, Z, aa, F, ab, ac, ad, g, e, ae, G, af int32
	var ag, ah, ai, h, aj, j, ak, k, r, H, al, am, f, an, s, I int32
	var ao, ap, l, aq, ar, as, at, n, au, t, av, aw, u, J, ax, ay int32
	var az, v, aA, K, aB, L, aC, aD, aE, aF, w, aG, N, aH, O, aI int32
	var aJ, aK, aL, aM, x, aN, P, aO, Q, aP, aQ, aR int32
	_ = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + R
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
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3429(m, d, ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aE&6 == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aG == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aH - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 1
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aN == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aO - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
h:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aR + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	p = S
	i = z
	goto l
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3430(m, h, aj, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 != 0 {
		goto q
	}
	if r != 8 {
		goto r
	}
	H = l0 + k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if al != 0 {
		f = H
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 11295328
d:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if an != 10 {
		l = j
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = s + 8
	ao = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ao == 0 {
		l = I
		goto i
	}
	m.StepsLeft = b - 1
	Fn3421(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = I
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + aw
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if J&65280 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ay&6 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aA == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aB - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4546(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ae) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	G = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		h = G
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ai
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if U == 1 {
		goto u
	}
	E = 0
v:
	m.StepsLeft = b - 1
	Fn3428(m, T, D+E, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
u:
	E = 16
	goto v
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	c = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if X != 2 {
		h = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
t:
	h = e
	goto c
q:
	f = l0 + k
	goto d
r:
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[123])))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = l
	goto s
}
func Fn3434(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 11295328
r:
	m.StepsLeft = b - 1
	Fn3429(m, d, G, l1, l0)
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
	Fn4546(m, aK)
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
	Fn4546(m, aR)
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
	j = Fn3432(m, h, l0+al, l0)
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
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 11295328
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
	Fn3421(m, s, f, l1, l0)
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
	Fn4546(m, aE)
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
	H = Fn4433(m, e)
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
	Fn3428(m, U, l0+V, l1, l0)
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
	c = Fn4406(m)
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
	Fn3153(m)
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
	Fn4465(m, c)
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
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[123])))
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
func Fn3436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, i, w, x, y, z, o, d, N, O, P, Q, R, c, S, T int32
	var U, V, W, A, X, Y, Z, g, e, aa, B, ab, ac, ad, ae, h int32
	var af, j, ag, k, p, C, ah, ai, f, aj, q, D, ak, al, l, am int32
	var an, ao, ap, n, aq, r, ar, as, s, E, at, au, av, t, aw, F int32
	var ax, G, ay, az, aA, aB, u, aC, H, aD, I, aE, aF, aG, aH, aI int32
	var v, aJ, J, aK, K, aL, aM, aN int32
	_ = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch w - 7 {
	case 0:
		g = i
		goto f
	default:
		o = w
		d = i
	case 3:
		goto k
	}
l:
	if o == 8 {
		goto m
	}
	if uint32(o) <= 2 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3429(m, d, l0+Y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aC == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 1
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aJ == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aK - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4546(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 56
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3432(m, h, l0+af, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto o
	}
	if p != 8 {
		goto p
	}
	C = l0 + k
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ah != 0 {
		f = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = 11295328
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aj != 10 {
		l = j
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	D = q + 8
	ak = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ak == 0 {
		l = D
		goto i
	}
	m.StepsLeft = b - 1
	Fn3421(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = D
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + as
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aw == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ax - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aa) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	B = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		h = B
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad - 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ae
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		g = y
		goto f
	}
	o = z
	d = y
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3428(m, N, l0+O, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	c = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if T != 2 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
s:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto t
r:
	h = e
	goto c
o:
	f = l0 + k
	goto d
p:
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[123])))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = l
	goto q
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, N, d, O, l, P, Q, g, R, i, n, z, S, T, c, j int32
	var U, A, V, B, o, W, X, p, Y, Z, aa, ab, e, q, ac, ad int32
	var k, ae, C, r, D, af, ag, ah, ai, f, s, aj, ak, al, am, an int32
	var ao, h, ap, t, aq, ar, u, E, as, at, au, av, F, aw, ax, ay int32
	var v, az, G, aA, H, aB, aC, aD, w, aE, I, aF, J, aG, aH, aI int32
	var x, aJ, K, aK, L, aL, aM, aN int32
	_ = an
	y = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if P == 12 {
		goto m
	}
	g = l
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 != 0 {
		goto o
	}
	if n != 8 {
		goto p
	}
	z = l0 + i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if S != 0 {
		c = z
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, i, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 11295328
d:
	j = l0 + R
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch U - 8 {
	case 0:
		B = g
		goto g
	default:
	case 2:
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn3389(m, g, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ax&6 == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if az == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4546(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aE == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aJ == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aK - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aN + 56
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	g = Q
	goto n
o:
	c = l0 + i
	goto d
p:
	if n != 1 {
		c = y
		goto d
	}
	c = i
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	m.StepsLeft = b - 1
	k = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, q, 2, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3441(m, o, q, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W == 6 {
		goto t
	}
	m.StepsLeft = b - 1
	p = Fn4567(m, j)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if p != 0 {
		e = p
		q = p
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
q:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if V != 8 {
		goto r
	}
	B = A + 8
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	e = 0
	q = X
	goto j
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 15 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 1
	goto c
f:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ar
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if E&65280 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if aj&33554431 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3440(m, s, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = f
	goto f
u:
	if C != 10 {
		f = k
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	D = r + 8
	af = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if af == 0 {
		f = D
		goto k
	}
	m.StepsLeft = b - 1
	Fn3421(m, r, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = D
	goto f
l:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[123])))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = f
	goto f
}
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, v, L, N, O, w, P, x, j, g, Q, R, S, T, U int32
	var V, W, X, Y, y, Z, aa, h, d, ab, z, ac, l, ad, ae, af int32
	var ag, ah, n, ai, aj, ak, al, am, o, an, A, ao, B, ap, aq, k int32
	var p, C, ar, as, e, at, q, D, au, av, f, aw, ax, ay, az, aA int32
	var aB, i, aC, r, aD, aE, s, E, aF, aG, aH, t, aI, F, aJ, G int32
	var aK, aL, aM, aN, aO, aP, aQ, u, aR, H, aS, I, aT, aU, aV, J int32
	_, _ = V, aA
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if L != 1 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch N {
	case 0:
		goto n
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = b - 1
	y = Fn3169(m, c+20, v, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = y
	d = aa
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ab&28 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, _consts[124]))
	if z == 0 {
		goto o
	}
	l = z
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l == ad {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ae&8 == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = Fn4293(m, ag, l)
	a = m.M
	b = m.StepsLeft
	n = ah
j:
	if n != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3137(m, d, 8392687)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 != 0 {
		goto s
	}
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if al&6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if an == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ao - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aV
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
g:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 != 0 {
		goto v
	}
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aP&6 == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aR == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = P + v
	j = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if j == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(x+8)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 0 {
		h = j
		d = g
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if R&33554431 == 0 {
		h = j
		d = g
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	V = Fn4664(m, U, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8451884, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 1
	if uint32(w) < uint32(O&15-w) {
		goto d
	}
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto x
	}
	if p != 8 {
		goto y
	}
	C = l0 + k
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		e = C
		goto c
	}
	m.StepsLeft = b - 1
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = 11295328
c:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if at != 10 {
		f = h
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = q + 8
	au = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if au == 0 {
		f = D
		goto k
	}
	m.StepsLeft = b - 1
	Fn3421(m, q, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = D
l:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aE
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aG&6 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aI == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aM + 56
	goto u
o:
	m.StepsLeft = b - 1
	ac = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	l = ac
	goto p
q:
	n = 1
	goto j
r:
	n = 0
	goto j
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto t
x:
	e = l0 + k
	goto c
y:
	if p != 1 {
		e = 0
		goto c
	}
	e = k
	goto c
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw&33554431 != 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[123])))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, f, f, e)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = f
	goto l
z:
	m.StepsLeft = b - 1
	Fn3440(m, d, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = f
	goto l
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto w
}
func Fn3603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, i, I, j, o, J, t, K, e, u, v, L, k, N, O, P int32
	var p, Q, w, R, x, S, T, f, U, y, V, W, q, X, z, Y int32
	var c, g, Z, aa, ab, l, r, ac, ad, ae, af, ag, A, ah, ai, aj int32
	var ak, al, n, am, an, ao, ap, aq, ar, B, as, C, at, au, D, av int32
	var aw, ax, ay, az, h, aA, aB, aC, aD, aE, E int32
	var aF, aG int64
	var d, F, s, G float64
	_, _ = ay, aC
	H = m.G0
	i = H - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if J&1 != 0 {
		goto h
	}
	if o != 10 {
		c = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto i
	}
	q = f + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if X == 0 {
		c = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	c = q
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch Z - 1 {
	case 0:
		goto j
	case 1:
		h = 0
		goto c
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		D = g
		goto e
	default:
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	Fn3619(m, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ar == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aE + 28
o:
	m.G0 = i + 16
	m.StepsLeft = b
	return E
h:
	if o == 12 {
		goto p
	}
	e = j
	u = o
q:
	if u&255 == 10 {
		goto r
	}
	m.StepsLeft = b - 1
	k = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149698
	aF = *(*int64)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = k
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if Q == 0 {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	x = R - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = e
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	e = t
	u = K
	goto q
r:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	goto s
a:
	m.StepsLeft = b
	return 0
i:
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(i))) = aG
	m.StepsLeft = b - 1
	Fn4869(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = i
	goto b
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	m.StepsLeft = b - 1
	aC = Fn4453(m, aB, h, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	ay = Fn4437(m, aw, ax, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn3162(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	h = ap
	goto c
m:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(n)) != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	Fn4556(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = n
	goto c
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	if af == 0 {
		D = 11293488
		goto e
	}
	if r&65280 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aj
	goto o
k:
	h = 1
	goto c
l:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aa
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	goto w
t:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = 0
	goto f
u:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), F)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	G = s
y:
	n = base.I32_trunc_sat_f64_u(G)
	goto f
x:
	G = base.F64_add(base.F64_ceil(s), F)
	goto y
}
func Fn3634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, g, X, e, Y, q, C, D, E, F, u, G, Z, aa, r, H int32
	var I, ab, ac, ad, J, ae, K, af, ag, k, h, ah, L, ai, aj, ak int32
	var al, d, am, f, v, w, an, s, N, l, ao, x, y, O, P, i int32
	var t, ap, aq, Q, j, ar, as, at, au, av, aw, n, ax, ay, az, R int32
	var aA, aB, aC, o, aD, aE, aF, aG, aH, aI, p, z, aJ, aK, aL, A int32
	var aM, S, aN, T, aO, aP, aQ int32
	var c, U, B, V float64
	_, _ = aD, aJ
	W = m.G0
	g = W - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + Y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch C - 7 {
	case 0:
		k = q
		goto g
	default:
		u = C
		G = q
	case 3:
		goto l
	}
m:
	if u == 0 {
		goto n
	}
	r = u
	H = G
o:
	switch r - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if 3 <= uint32(r) {
		goto r
	}
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aM == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aN - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aQ + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ah) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	L = Fn4433(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		d = L
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	d = al
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch am - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	default:
	case 8:
		goto z
	}
	m.StepsLeft = b - 1
	Fn3630(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		k = E
		goto g
	}
	u = F
	G = E
	goto m
n:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		aa = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
		r = aa
		H = 11295328
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
	J = 0
	m.StepsLeft = b - 1
	Fn4371(m, J, 8416386, J)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
q:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, I, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
r:
	K = 0
	m.StepsLeft = b - 1
	Fn4371(m, K, 8490065, K)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	d = h
	goto i
f:
	m.StepsLeft = b - 1
	aJ = Fn4462(m, d, z)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	z = p
	goto f
z:
	m.StepsLeft = b - 1
	Fn3162(m, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	p = aH
	goto e
v:
	p = 1
	goto e
u:
	p = 0
	goto e
d:
	m.StepsLeft = b - 1
	aD = Fn4459(m, d, o)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
t:
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	o = aC
	goto d
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 == 0 {
		goto A
	}
B:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto C
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto D
	}
	n = base.I32_trunc_sat_f64_s(c)
j:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	R = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
w:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	p = as
	goto e
y:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		o = f
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= 47 {
		goto G
	}
H:
	s = f + 16
	N = g + 12
	l = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x = base.B2i32(ao == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(s+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		j = l
		goto c
	}
	O = w - x
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= y) != 0 {
		j = l
		goto c
	}
	i = y - 48
	t = x + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	if w == t {
		goto J
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	Q = (aq - 48) & 255
	if 9 < uint32(Q) {
		j = l
		goto c
	}
	i = i*10 + Q
	t = t + 1
	goto I
G:
	if v != 45 {
		o = f
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((an-58)&255) < 246 {
		o = f
		goto d
	}
	goto H
K:
	if j == 0 {
		o = f
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = ar
	goto f
c:
	goto K
J:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ap == 45 {
		goto L
	}
	if i < 0 {
		j = l
		goto c
	}
M:
	j = 1
	goto c
L:
	if i-1 < 0 {
		j = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - i
	goto M
A:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
	goto B
C:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = 0
	goto j
D:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), U)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto N
	}
	V = B
O:
	n = base.I32_trunc_sat_f64_u(V)
	goto j
N:
	V = base.F64_add(base.F64_ceil(B), U)
	goto O
E:
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto F
k:
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	if aB == 0 {
		z = n
		goto f
	}
	goto b
	goto b
}
func Fn3635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, g, W, t, X, q, C, D, E, F, G, H, Y, u, Z, aa int32
	var I, v, J, ab, ac, ad, K, ae, L, af, ag, l, h, ah, N, ai int32
	var aj, ak, al, d, e, am, f, w, x, an, r, O, n, ao, y, z int32
	var P, Q, i, s, ap, aq, R, j, ar, as, at, au, av, aw, ax, o int32
	var ay, az, aA, S, aB, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, aL int32
	var p, A, aM, aN, aO int32
	var c, T, B, U float64
	_, _ = aJ, aM
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + X
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch C - 7 {
	case 0:
		l = q
		goto g
	default:
		G = q
		H = C
	case 3:
		goto k
	}
l:
	if H == 0 {
		goto m
	}
	u = G
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if Z == 0 {
		goto o
	}
	I = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch v - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(v) {
		goto s
	}
	if v != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aO + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ah) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	N = Fn4433(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		d = N
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak - 1
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	d = al
h:
	e = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch am {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	default:
	case 9:
		goto C
	case 10:
		goto D
	}
	m.StepsLeft = b - 1
	Fn3630(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		l = E
		goto g
	}
	G = E
	H = F
	goto l
m:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		u = 11295328
		goto n
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = 11295328
	goto p
q:
	K = 0
	m.StepsLeft = b - 1
	Fn4371(m, K, 8416386, K)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, J, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	L = 0
	m.StepsLeft = b - 1
	Fn4371(m, L, 8490065, L)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto h
f:
	m.StepsLeft = b - 1
	aM = Fn4462(m, d, A)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	A = p
	goto f
c:
	m.StepsLeft = b - 1
	aJ = Fn4459(m, d, k)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[51]))
	k = aI
	goto c
C:
	m.StepsLeft = b - 1
	Fn3162(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	p = aG
	goto e
y:
	p = 1
	goto e
x:
	p = 0
	goto e
w:
	aD = *(*int32)(unsafe.Add(a, _consts[51]))
	k = aD
	goto c
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 == 0 {
		goto E
	}
F:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto G
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto H
	}
	o = base.I32_trunc_sat_f64_s(c)
i:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	e = at + 8
	goto u
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	p = as
	goto e
B:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		k = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto K
	}
L:
	r = f + 16
	O = g + 12
	n = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = base.B2i32(ao == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(r+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = n
		goto d
	}
	P = x - y
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= z) != 0 {
		j = n
		goto d
	}
	i = z - 48
	s = y + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if x == s {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	R = (aq - 48) & 255
	if 9 < uint32(R) {
		j = n
		goto d
	}
	i = i*10 + R
	s = s + 1
	goto M
K:
	if w != 45 {
		k = f
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((an-58)&255) < 246 {
		k = f
		goto c
	}
	goto L
O:
	if j == 0 {
		k = f
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = ar
	goto f
d:
	goto O
N:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap == 45 {
		goto P
	}
	if i < 0 {
		j = n
		goto d
	}
Q:
	j = 1
	goto d
P:
	if i-1 < 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto Q
E:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto F
G:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	goto i
H:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	T = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), T)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto R
	}
	U = B
S:
	o = base.I32_trunc_sat_f64_u(U)
	goto i
R:
	U = base.F64_add(base.F64_ceil(B), T)
	goto S
I:
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto J
j:
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	if aC == 0 {
		A = o
		goto f
	}
	goto b
	goto b
}
func Fn3712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, c, q, ag, r, G, H, ah, l, I, J, ai, K, d int32
	var aj, f, ak, s, g, al, e, L, N, am, t, an, ao, ap, aq, ar int32
	var u, as, v, at, O, au, av, aw, ax, h, P, ay, az, Q, R, aA int32
	var w, j, x, S, aB, T, y, U, n, o, aC, V, aD, aE, W, z int32
	var X, A, B, Y, aF, aG, C, aH, aI, aJ, i, aK, aL, p, aM, aN int32
	var aO, aP, aQ, Z, aR, aS, aa, aT, D, aU, ab, aV, k, aW, E, F int32
	var aX, ac, aY, aZ, a0 int32
	var a1 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + af
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ag
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if G == 12 {
		goto l
	}
	l = r
	I = G
m:
	switch I - 8 {
	case 0:
		K = l
		goto d
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3389(m, l, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if aT == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = aU - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	if ab != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aW != 12 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if ac&65280 == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
f:
	m.StepsLeft = b - 1
	Fn4546(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ad + ae
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == ak {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	m.StepsLeft = b - 1
	C = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, Y, 2, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if C == 0 {
		goto q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aQ != 15 {
		Z = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ai != 8 {
		goto o
	}
	K = J + 8
	goto d
l:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	l = H
	I = ah
	goto m
p:
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= s {
		goto r
	}
	if 0 < s {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto s
	}
	w = h
t:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(x+(S|aB)<<2)))
	if T == -1 {
		goto h
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == j {
		A = y
		goto i
	}
	n = y
	o = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aC != S) != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V != aD {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn6380(m, o+16, j+16, V)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		A = n
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == -1 {
		goto h
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != j {
		n = z
		o = X
		goto u
	}
	A = z
i:
	B = A
v:
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto a
r:
	g = s + d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if al == 0 {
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
		goto w
	}
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as == 8 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
w:
	N = *(*int32)(unsafe.Add(a, _consts[124]))
	if N == 0 {
		goto B
	}
	t = N
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == an {
		goto D
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ao&8 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn4293(m, aq, t)
	a = m.M
	b = m.StepsLeft
	u = ar
k:
	if u != 0 {
		goto a
	}
	goto x
B:
	m.StepsLeft = b - 1
	am = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	t = am
	goto C
D:
	u = 1
	goto k
E:
	u = 0
	goto k
y:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if O&65280 == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	goto a
z:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return 0
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Q = az
G:
	m.StepsLeft = b - 1
	R = Fn4433(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	w = R
	goto t
F:
	Q = h
	goto G
h:
	B = 0
	goto v
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto a
q:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	i = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, Y, 2, f, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if c == i {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, _consts[29]))
	if aP == 0 {
		Z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
H:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aL != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if aM != 1 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(i))) = a1
	m.StepsLeft = b - 1
	Fn4869(m, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4546(m, C)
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
	aF = Fn6380(m, n+16, j+16, V)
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
	Fn3137(m, e, 8392687)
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
	N = *(*int32)(unsafe.Add(a, _consts[124]))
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
	as = Fn4293(m, ar, s)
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
	an = Fn3101(m)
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
	Fn3135(m, e)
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
	R = Fn4433(m, Q)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn4869(m, o)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, e, S, T, i, u, v, U, g, j, V, c, w, W, X, Y int32
	var d, Z, aa, ab, ac, ad, ae, x, af, ag, ah, k, ai, y, aj, z int32
	var ak, al, l, am, A, an, B, ao, ap, n, aq, ar, C, as, o, at int32
	var au, D, av, aw, ax, E, p, h, ay, F, az, aA, G, H, I, q int32
	var aB, r, aC, aD, f, J, aE, aF, aG, aH, s, aI, K, aJ, L, aK int32
	var aL, N, aM, aN, t, aO, O, aP, P, aQ, aR, aS, Q int32
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch u - 6 {
	case 0:
		g = i
		goto d
	case 1, 2, 3:
		goto c
	case 4:
		goto g
	default:
	}
	if u == 0 {
		goto h
	}
c:
	N = 0
	m.StepsLeft = b - 1
	Fn4371(m, N, 8472083, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aO == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = aS
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return Q
h:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if aG == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aI == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == c {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = am + A
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	B = an - A
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap != 2 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto k
	}
	C = n
l:
	if C != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&16 == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	D = au - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	E = w
	p = 0
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	F = h + ay + 3
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if az != 1 {
		goto q
	}
	I = F
r:
	q = I << 4
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-r) < uint32(q) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = r + q
	f = r
	J = p
t:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	Q = l1 + 28
	goto i
u:
	m.StepsLeft = b - 1
	Fn3839(m, j, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ai == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
d:
	j = l0 + S
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if V != 8 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	d = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e+12, W, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	if aa == 0 {
		goto v
	}
w:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto c
	}
	g = v + 8
	goto d
a:
	m.StepsLeft = b
	return 0
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn3158(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto w
k:
	aq = *(*int32)(unsafe.Add(a, _consts[122]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+n)))
	C = ar
	goto l
m:
	E = o
	p = 2097928
	goto p
n:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn4270(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	if ax != 0 {
		goto b
	}
	goto o
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+60))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(h) {
		goto x
	}
	H = h
y:
	I = aA + F - H
	goto r
x:
	H = G
	goto y
s:
	m.StepsLeft = b - 1
	aC = Fn3126(m, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = aC
	J = p | 262144
	goto t
}
func Fn3849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, Z, f, aa, t, ab, ac, j, ad, u, ae, v, af, ag, ah int32
	var g, w, x, y, z, A, B, C, ai, aj, ak, k, al, D, am, E int32
	var an, ao, F, ap, aq, l, ar, G, as, H, at, au, I, h, J, av int32
	var aw, ax, c, ay, az, aA, aB, aC, aD, n, aE, K, aF, L, aG, aH int32
	var aI, o, aJ, aK, N, aL, aM, p, aN, O, aO, P, aP, aQ, aR, Q int32
	var aS, aT, R, q, i, aU, S, aV, aW, T, U, V, r, aX, s, aY int32
	var aZ, e, W, a0, a1, X int32
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa != 6 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + ah
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch w - 8 {
	case 0:
		I = g
		goto c
	default:
		B = w
		C = g
	case 2:
		goto h
	}
i:
	if B != 0 {
		F = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	if aj == 0 {
		F = 11295328
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if al == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = a1
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return X
g:
	t = 0
	m.StepsLeft = b - 1
	Fn4371(m, t, 8472083, t)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ad == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ae - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	m.StepsLeft = b - 1
	c = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, d+12, av, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI != 2 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	N = o
m:
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aN == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aO - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR&16 != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = aT
	q = 2097928
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = i + aU + 3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aV != 1 {
		goto p
	}
	V = S
q:
	r = V << 4
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aX-s) < uint32(r) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = s + r
	e = s
	W = q
s:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	X = l1 + 28
	goto j
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 8
	z = x + y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if A == y {
		I = z
		goto c
	}
	B = A
	C = z
	goto i
d:
	m.StepsLeft = b - 1
	Fn3839(m, F, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ar == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
k:
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	if az == 0 {
		goto t
	}
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aE == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aF - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
t:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3158(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
l:
	aJ = *(*int32)(unsafe.Add(a, _consts[122]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+o)))
	N = aK
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	R = J
	q = 0
	goto o
p:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(T) < uint32(i) {
		goto v
	}
	U = i
w:
	V = aW + S - U
	goto q
v:
	U = T
	goto w
r:
	m.StepsLeft = b - 1
	aY = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = aY
	W = q | 262144
	goto s
}
func Fn3873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, n, ap, i, aq, q, ar, f, as, c, w, x, at, r, L, o int32
	var au, y, z, N, O, j, s, av, aw, P, k, ax, Q, p, ay, az int32
	var aA, R, aB, S, aC, T, U, t, aD, aE, A, aF, aG, aH, V, aI int32
	var aJ, B, C, aK, W, D, X, u, v, aL, Y, aM, aN, Z, E, aa int32
	var F, ab, h, ac, aO, G, ad, aP, aQ, d, aR, aS, aT, ae, af, H int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var g, e, ba, I, bb, ag, bc, ah, bd, be, bf, J, bg, ai, bh, aj int32
	var bi, bj, bk, bl, ak, bm, al, am, bn, bo, bp, l int32
	var K, bq, an float64
	_ = aI
	ao = m.G0
	n = ao - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ar == 7 {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a5&1 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a8 = Fn3869(m, q, i, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a8
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if bb == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bc - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4546(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if bg == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bh - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4546(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	bk = *(*int32)(unsafe.Add(a, _consts[29]))
	if bk != 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 18 {
		goto t
	}
	if e != 0 {
		l = l1 + 56
		goto e
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if bn != 1 {
		l = am
		goto e
	}
	m.StepsLeft = b - 1
	bo = Fn3194(m, l0, am)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = bo
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
c:
	e = g ^ 1
	goto b
f:
	g = 1
	goto c
q:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch as - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	m.StepsLeft = b - 1
	aF = Fn3867(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	if aH == 0 {
		h = aF
		goto h
	}
	e = 0
	goto b
h:
	ac = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aO&ac == 0 {
		goto x
	}
	if h == 0 {
		e = ac
		goto b
	}
	d = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aR - 3 {
	case 0:
		goto f
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	default:
	}
G:
	g = 0
	goto c
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto H
	}
	B = V
I:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(C+(aK|B)<<2)))
	if W == -1 {
		goto m
	}
	D = W + C
	X = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if X == c {
		F = D
		goto n
	}
	u = D
	v = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aL != B) != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != aM {
		goto o
	}
	m.StepsLeft = b - 1
	aN = Fn6380(m, v+16, c+16, Y)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		F = u
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Z == -1 {
		goto m
	}
	E = Z + C
	aa = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if aa != c {
		u = E
		v = aa
		goto J
	}
	F = E
n:
	ab = F
K:
	h = ab
	goto h
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay&4 != 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = S + (aC|p)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto i
	}
	t = U + S
	aD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if p == aD {
		goto N
	}
O:
	T = t + 12
	goto M
v:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	p = Q
	goto p
w:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < w {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w <= 47 {
		goto P
	}
Q:
	r = c + 16
	L = n + 12
	o = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = base.B2i32(au == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(r+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		k = o
		goto d
	}
	N = x - y
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= z) != 0 {
		k = o
		goto d
	}
	j = z - 48
	s = y + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	if x == s {
		goto S
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	P = (aw - 48) & 255
	if 9 < uint32(P) {
		k = o
		goto d
	}
	j = j*10 + P
	s = s + 1
	goto R
P:
	if w != 45 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((at-58)&255) < 246 {
		goto g
	}
	goto Q
T:
	if k == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = ax
	goto p
d:
	goto T
S:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 45 {
		goto U
	}
	if j < 0 {
		k = o
		goto d
	}
V:
	k = 1
	goto d
U:
	if j-1 < 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - j
	goto V
W:
	h = A
	goto h
j:
	goto W
i:
	A = 0
	goto j
L:
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(az) <= uint32(p) {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = aA + p<<4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aB != 0 {
		A = R
		goto j
	}
	goto i
N:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aE == 0 {
		A = t
		goto j
	}
	goto O
a:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	aI = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aJ
	goto I
m:
	ab = 0
	goto K
x:
	G = 0
	if h == G {
		e = G
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ad) < 2 {
		e = G
		goto b
	}
	if ad != 10 {
		e = 1
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	e = base.B2i32(aQ != 1)
	goto b
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	d = a4 + 8
	goto y
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	g = base.B2i32(a3 != 0)
	goto c
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if aZ == 17 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = Fn4585(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = a0
	goto c
C:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	g = base.B2i32(aW != 0)
	goto c
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if 1 < uint32(af) {
		goto f
	}
	H = 0
	if af == H {
		g = H
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if aU == 48 {
		g = H
		goto c
	}
	goto f
A:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(K, K) != 0 {
		goto X
	}
	an = K
Y:
	if base.F64_ne(an, float64(0)) != 0 {
		goto f
	}
	goto G
z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(aS != 0)
	goto c
X:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(d)))
	an = bq
	goto Y
r:
	m.StepsLeft = b - 1
	a6 = Fn3868(m, q, i, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = a6
	goto b
s:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = bl
	goto e
Z:
	if e == 0 {
		l = l1 + 56
		goto e
	}
	goto u
t:
	if ak == 34 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto aa
	}
	al = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = al
	l = l1 + 28
	goto e
aa:
	al = 3
	goto ab
}
func Fn3874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, n, an, w, ao, q, ap, f, i, aq, c, x, y, ar, r, L int32
	var o, as, z, A, N, O, j, s, at, au, P, k, av, Q, p, aw int32
	var ax, ay, R, az, S, aA, T, U, t, aB, aC, B, aD, aE, aF, aG int32
	var V, aH, aI, C, D, aJ, W, E, X, u, v, aK, Y, aL, aM, Z int32
	var F, aa, G, ab, h, ac, aN, H, ad, aO, aP, d, aQ, aR, aS, ae int32
	var af, I, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, g, e, a9, J, ba, ag, bb, ah, bc, bd, be, bf, ai, bg int32
	var aj, ak, bh, bi, bj, l int32
	var K, bk, al float64
	_ = aH
	am = m.G0
	n = am - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ap == 7 {
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a4&1 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	a7 = Fn3869(m, q, w, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	e = a7
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = l0 + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ba == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bb - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4546(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
k:
	be = *(*int32)(unsafe.Add(a, _consts[29]))
	if be != 0 {
		goto r
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai != 18 {
		goto s
	}
	if e != 0 {
		l = l1 + 56
		goto e
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if bh != 1 {
		l = ak
		goto e
	}
	m.StepsLeft = b - 1
	bi = Fn3194(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	l = bi
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
b:
	e = g ^ 1
	goto a
f:
	g = 1
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	i = w
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aq - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 6:
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn3867(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if aG == 0 {
		h = aE
		goto h
	}
	e = 0
	goto a
h:
	ac = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aN&ac == 0 {
		goto y
	}
	if h == 0 {
		e = ac
		goto a
	}
	d = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aQ - 3 {
	case 0:
		goto f
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	default:
	}
H:
	g = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto I
	}
	C = V
J:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(D+(aJ|C)<<2)))
	if W == -1 {
		goto l
	}
	E = W + D
	X = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if X == c {
		G = E
		goto m
	}
	u = E
	v = X
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aK != C) != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != aL {
		goto n
	}
	m.StepsLeft = b - 1
	aM = Fn6380(m, v+16, c+16, Y)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		G = u
		goto m
	}
n:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Z == -1 {
		goto l
	}
	F = Z + D
	aa = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aa != c {
		u = F
		v = aa
		goto K
	}
	G = F
m:
	ab = G
L:
	h = ab
	goto h
x:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aD + 8
	goto u
o:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aw&4 != 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = S + (aA|p)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto i
	}
	t = U + S
	aB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if p == aB {
		goto O
	}
P:
	T = t + 12
	goto N
v:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	p = Q
	goto o
w:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= 47 {
		goto Q
	}
R:
	r = c + 16
	L = n + 12
	o = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = base.B2i32(as == 45)
	A = int32(*(*int8)(unsafe.Add(a, uint32(r+z))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(y)) != 0 {
		k = o
		goto d
	}
	N = y - z
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= A) != 0 {
		k = o
		goto d
	}
	j = A - 48
	s = z + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	if y == s {
		goto T
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	P = (au - 48) & 255
	if 9 < uint32(P) {
		k = o
		goto d
	}
	j = j*10 + P
	s = s + 1
	goto S
Q:
	if x != 45 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((ar-58)&255) < 246 {
		goto g
	}
	goto R
U:
	if k == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = av
	goto o
d:
	goto U
T:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 45 {
		goto V
	}
	if j < 0 {
		k = o
		goto d
	}
W:
	k = 1
	goto d
V:
	if j-1 < 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - j
	goto W
X:
	h = B
	goto h
j:
	goto X
i:
	B = 0
	goto j
M:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(ax) <= uint32(p) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = ay + p<<4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if az != 0 {
		B = R
		goto j
	}
	goto i
O:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aC == 0 {
		B = t
		goto j
	}
	goto P
c:
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b - 1
	aH = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aI
	goto J
l:
	ab = 0
	goto L
y:
	H = 0
	if h == H {
		e = H
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ad) < 2 {
		e = H
		goto a
	}
	if ad != 10 {
		e = 1
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	e = base.B2i32(aP != 1)
	goto a
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	d = a3 + 8
	goto z
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	g = base.B2i32(a2 != 0)
	goto b
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aY == 17 {
		goto f
	}
	m.StepsLeft = b - 1
	aZ = Fn4585(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	g = aZ
	goto b
D:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	g = base.B2i32(aV != 0)
	goto b
C:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if 1 < uint32(af) {
		goto f
	}
	I = 0
	if af == I {
		g = I
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if aT == 48 {
		g = I
		goto b
	}
	goto f
B:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(K, K) != 0 {
		goto Y
	}
	al = K
Z:
	if base.F64_ne(al, float64(0)) != 0 {
		goto f
	}
	goto H
A:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(aR != 0)
	goto b
Y:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	bk = *(*float64)(unsafe.Add(a, uint32(d)))
	al = bk
	goto Z
q:
	m.StepsLeft = b - 1
	a5 = Fn3868(m, q, w, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	e = a5
	goto a
r:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = bf
	goto e
aa:
	if e == 0 {
		l = l1 + 56
		goto e
	}
	goto t
s:
	if ai == 34 {
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto ab
	}
	aj = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+bg)+8)) = aj
	l = l1 + 28
	goto e
ab:
	aj = 3
	goto ac
}
func Fn3909(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, j, L, c, N, O, e, P, f, u, Q, o, R, S, T, p int32
	var U, V, W, k, X, Y, Z, aa, ab, ac, ad, g, ae, h, i, v int32
	var af, ag, ah, w, ai, aj, ak, al, l, am, an, x, ao, ap, aq, ar int32
	var y, as, at, au, av, aw, ax, ay, az, aA, aB, q, aC, z, aD, A int32
	var aE, aF, aG, B, aH, C, D, aI, E, r, aJ, aK, aL, aM, F, n int32
	var aN, aO, G, aP, aQ, s, aR, H, aS, I, aT, aU, aV, J, aW, t int32
	var aX, aY, aZ, d int32
	var a0, a1 int64
	_ = aa
	K = m.G0
	j = K - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch N - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 10 {
		goto m
	}
	E = c
	r = C
n:
	switch r {
	case 0:
		F = 8463158
		goto e
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aM = Fn656(m, r)
	a = m.M
	b = m.StepsLeft
	n = aM
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456218, j)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+12)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aR == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	if aV != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if aW != 1 {
		d = J
		goto b
	}
	t = J
g:
	m.StepsLeft = b - 1
	aX = Fn3194(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = aX
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aZ
	goto b
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+256))
	if Y == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	az = Fn3647(m, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aC == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aD - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	if aG != 0 {
		goto c
	}
	if az != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	u = l0 + O
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 778
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(Q) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	o = Fn4433(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		p = o
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T - 1
	p = o
i:
	m.StepsLeft = b - 1
	U = Fn4429(m, p, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+W)+12)) = U
		d = l1 + 28
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	p = f
	goto i
r:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1073741824 <= uint32(Z) {
		goto u
	}
	g = k
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + ae
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if i == 0 {
		l = g
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(v) < 2 {
		l = g
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if af&64 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v - 1
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	w = ah
x:
	m.StepsLeft = b - 1
	ai = Fn4433(m, w)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = ai
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	l = al
j:
	am = *(*int32)(unsafe.Add(a, uint32(l)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+56))
	m.StepsLeft = b - 1
	x = m.T0[an].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ap != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+12)) = -1
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	if ar != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if as == 1 {
		t = y
		goto g
	}
	d = y
	goto b
y:
	m.StepsLeft = b - 1
	av = Fn4429(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+12)) = av
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ay + 28
	goto b
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at&6 == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = 0
	goto c
u:
	m.StepsLeft = b - 1
	aa = Fn4279(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if ac != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ad
	goto v
w:
	w = i
	goto x
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if aH == 1 {
		t = B
		goto g
	}
	d = B
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	r = aI
	goto n
e:
	n = F
	goto d
p:
	F = 8477279
	goto e
o:
	n = 8481381
	goto d
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	n = aL + 16
	goto d
}
func Fn3915(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, f, al, r, am, an, ao, F, ap, G, aq, H, I, n, ar int32
	var as, g, s, at, au, av, J, aw, K, ax, L, N, o, ay, az, h int32
	var O, P, aA, Q, R, aB, t, u, S, v, aC, T, U, aD, k, V int32
	var w, aE, i, aF, j, aG, W, X, aH, aI, aJ, aK, e, aL, aM, aN int32
	var aO, aP, aQ, p, aR, aS, Y, aT, aU, Z, aV, aW, aX, x, aY, aZ int32
	var a0, a1, a2, a3, y, a4, a5, aa, ab, a6, d, ac, z, ad, A, a7 int32
	var a8, ae, a9, ba, B, bb, af, bc, ag, ah, ai, C, bd, l, D, be int32
	var q, aj, bf, c int32
	E = 0
	ak = m.G0
	f = ak - 16
	m.G0 = f
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al == 2 {
		goto i
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn4371(m, aj, 8415534, aj)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = E
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
i:
	r = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if am&4 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (aq|r)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	n = I + G
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r == ar {
		goto l
	}
m:
	H = n + 12
	goto k
n:
	s = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if at&4 != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = K + (ax|s)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto d
	}
	o = N + K
	ay = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if s == ay {
		goto q
	}
r:
	L = o + 12
	goto p
e:
	goto n
c:
	g = 0
	goto e
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(an) <= uint32(r) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ao + 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ap != 0 {
		g = F
		goto e
	}
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if as == 0 {
		g = n
		goto e
	}
	goto m
s:
	if h != 0 {
		goto t
	}
	O = 0
u:
	if O == 0 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q == 10 {
		goto w
	}
	t = Q
	u = g
x:
	S = t & 255
	if base.B2i32(S == 6)|base.B2i32(S == 8) == 0 {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T == 10 {
		goto z
	}
	k = h
	V = T
A:
	if V&255 != 6 {
		goto B
	}
	if t&255 == 6 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+60))
	m.StepsLeft = b - 1
	x = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, f+12, aV, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if x == 0 {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if a4&16 != 0 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	aa = 35652360
	ab = f + 12
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	d = x
	ac = a6
	z = aa
G:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad != 2 {
		B = ad
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if A&1 != 0 {
		goto H
	}
	ae = A
I:
	if ae != 0 {
		B = 2
		goto g
	}
	m.StepsLeft = b - 1
	Fn3183(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = ba
g:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	af = l1 + bb + 3
	if B&255 != 1 {
		goto J
	}
	ai = af
K:
	C = ai << 4
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bd-l) < uint32(C) {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = l + C
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	q = l
M:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	c = q
	goto b
f:
	goto s
d:
	h = 0
	goto f
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(au) <= uint32(s) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = av + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aw != 0 {
		h = J
		goto f
	}
	goto d
q:
	az = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if az == 0 {
		h = o
		goto f
	}
	goto r
t:
	O = g
	goto u
v:
	P = 0
	m.StepsLeft = b - 1
	Fn4371(m, P, 8563263, P)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		c = E
		goto b
	}
a:
	m.StepsLeft = b
	return 0
w:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	t = aB
	u = R + 8
	goto x
y:
	v = 0
	m.StepsLeft = b - 1
	Fn4371(m, v, 8409995, v)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = v
	goto b
z:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	k = U + 8
	V = aD
	goto A
B:
	w = 0
	m.StepsLeft = b - 1
	Fn4371(m, w, 8497008, w)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = w
	goto b
C:
	i = 0
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	j = Fn3121(m, aF, i, 512)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if j == 0 {
		c = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+260))
	if X != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	aJ = Fn4330(m, j, W, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = aJ
O:
	if e == 0 {
		goto P
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&16 != 0 {
		d = e
		ac = j
		z = 33554432
		goto G
	}
	m.StepsLeft = b - 1
	Fn3159(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aQ&4 == 0 {
		c = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aR&64 != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = aS - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4323(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = i
	goto b
N:
	m.StepsLeft = b - 1
	aH = m.T0[X].(func(*base.Module, int32, int32) int32)(m, j, W)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = aH
	goto O
P:
	aL = *(*int32)(unsafe.Add(a, _consts[29]))
	if aL != 0 {
		c = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3158(m, j, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = i
	goto b
D:
	aZ = *(*int32)(unsafe.Add(a, _consts[29]))
	if aZ == 0 {
		goto Q
	}
R:
	c = 0
	goto b
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3158(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto R
E:
	aa = 33554432
	ab = y + 16
	goto F
H:
	a7 = *(*int32)(unsafe.Add(a, _consts[122]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+A)))
	ae = a8
	goto I
J:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ag) < uint32(l1) {
		goto S
	}
	ah = l1
T:
	ai = bc + af - ah
	goto K
S:
	ah = ag
	goto T
L:
	m.StepsLeft = b - 1
	D = Fn3126(m, C)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = z | 262144
	q = D
	goto M
}
func Fn3922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, c, G, H, I, J, f, j, K, h, L, N, p, O, q int32
	var P, r, Q, R, S, T, U, V, s, W, X, Y, t, g, u, Z int32
	var v, aa, w, ab, ac, x, k, ad, ae, af, d, l, ag, ah, ai, y int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, e, ax int32
	var z, ay, A, az, B, aA, C, D, aB, aC, n, aD, E, o int32
	_, _, _, _, _ = af, ak, am, aq, as
	F = m.G0
	i = F - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I != 0 {
		goto h
	}
	f = i
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if K&260 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if h == 0 {
		goto d
	}
	if h&1 != 0 {
		goto j
	}
	p = h
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 1 {
		goto l
	}
	q = 11200352
m:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	r = p + P<<2
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if Q == 3 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn140(m, c, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(G)+56))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[120]))
	if U == c {
		goto n
	}
o:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if X == 1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if t != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k&134479872 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
c:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av != 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aw == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	z = ax - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A == 26 {
		goto v
	}
	C = e
	D = A
w:
	if D&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, C)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	if aC != 0 {
		goto x
	}
	o = l1 + 28
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + J
	goto i
j:
	L = *(*int32)(unsafe.Add(a, _consts[122]))
	N = *(*int32)(unsafe.Add(a, uint32(L+h)))
	p = N
	goto k
l:
	q = 11200356
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	V = *(*int32)(unsafe.Add(a, _consts[29]))
	if V != 0 {
		goto y
	}
	s = f
z:
	m.StepsLeft = b - 1
	Fn144(m, c, s)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto o
y:
	s = 0
	goto z
p:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	g = c + 48
	u = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if Z == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	x = u - 1
	if x != 0 {
		g = g + 16
		u = x
		goto A
	}
	goto s
t:
	if k&134217728 != 0 {
		goto B
	}
C:
	if k&262144 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	goto c
B:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto C
D:
	af = 11295640
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = ai - d
	if y == 16384 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	if 31 < uint32(ao) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	if y == ap {
		aq = 11296748
		ar = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
		*(*int32)(unsafe.Add(a, _consts[6])) = d
		as = 11296752
		at = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, _consts[4])) = at + 1
		goto c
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
	goto c
E:
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	if 31 < uint32(aj) {
		goto g
	}
	ak = 11296756
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	am = 11296760
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = an + 1
	goto c
u:
	m.StepsLeft = b - 1
	Fn4546(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if az&2 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	D = aA
	goto w
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if aD == 149 {
		o = n
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = n
	E = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	o = E
	goto e
}
func Fn3927(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3148(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[29]))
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
	*(*int32)(unsafe.Add(a, _consts[1])) = c
b:
	aO = *(*int32)(unsafe.Add(a, _consts[29]))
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
	*(*int32)(unsafe.Add(a, _consts[2])) = c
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
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if aq == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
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
	*(*int32)(unsafe.Add(a, _consts[2])) = c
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
	ak = *(*int32)(unsafe.Add(a, _consts[122]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto u
o:
	m.StepsLeft = b - 1
	Fn3180(m, c)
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
	Fn4546(m, au)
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
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
F:
	ay = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[1])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aA
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = aB - e
	if R == 16384 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	if 31 < uint32(aH) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == aI {
		aJ = 11296748
		aK = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
		*(*int32)(unsafe.Add(a, _consts[6])) = e
		aL = 11296752
		aM = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, _consts[4])) = aM + 1
		goto b
	}
h:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
G:
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	if 31 < uint32(aC) {
		goto h
	}
	aD = 11296756
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	*(*int32)(unsafe.Add(a, _consts[8])) = e
	aF = 11296760
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = aG + 1
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if aP == 149 {
		T = r
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = r
	S = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	m.StepsLeft = b
	return S
}
func Fn4061(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[122]))
	z = *(*int32)(unsafe.Add(a, uint32(ag+y)))
	if z != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ah = Fn700(m, d)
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
	am = Fn6380(m, k+16, f+16, E)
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
	aq = Fn4321(m, ap, H)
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
	aJ = Fn703(m, d)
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
	Fn4371(m, 0, 8526032, e)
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
	Fn4551(m, n)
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
	Fn3136(m, x)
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
	N = 8503326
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
	Fn4371(m, 0, 8525898, e+32)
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
	N = 8480352
	goto E
F:
	O = 8518399
	goto G
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8391765, e+16)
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
	Fn3151(m, c, f)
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
	aF = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aP = Fn702(m, c, f, aO)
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
func Fn4075(m *base.Module, l0 int32, l1 int32) int32 {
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
	aU = Fn4601(m, j, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	if aU != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[29]))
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
	a3 = Fn3194(m, l0, e)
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
	av = Fn6380(m, l+16, g+16, J)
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
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[29]))
	if aZ != 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao != 18 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
	i = *(*int32)(unsafe.Add(a, _consts[51]))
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
	aN = Fn6380(m, r+16, i+16, ac)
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
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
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
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, r, i, s, t, u, K, j, v, L, h, N, O, P, Q int32
	var w, R, S, x, y, T, d, U, V, W, z, A, k, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, f, l, aj, B, ak, al, am int32
	var C, an, e, ao, ap, aq, D, E, n, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, g, aC, o, aD, F, aE, aF, aG, aH, G int32
	var p, aI, H, q, aJ, I float64
	J = m.G0
	c = J - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(r)+248))
	if i != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4314(m, r)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = 0
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return G
b:
	l = c + 16
	m.StepsLeft = b - 1
	Fn4547(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	if base.B2i32(l2 == B)|base.B2i32(f == B) != 0 {
		o = f
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	if ak != 0 {
		o = f
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 0
	m.StepsLeft = b - 1
	Fn3107(m, al, l0, am, l, 1, c, C, C)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = l
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ao - 3 {
	case 0:
		goto d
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
	g = 0
c:
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = g
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = aD - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	if F == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	G = o
	goto j
e:
	f = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s&65280 == 0 {
		h = l1
		goto h
	}
	if s&255 == 10 {
		goto u
	}
	j = l1
v:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	h = j
h:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = c + 16
	y = 0
	m.StepsLeft = b - 1
	Fn3107(m, R, l0, S, x, w, c, y, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch U - 3 {
	case 0:
		goto e
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
	}
E:
	f = 0
	goto b
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = t + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if K == 0 {
		h = u
		goto h
	}
	j = u
	goto v
a:
	m.StepsLeft = b
	return 0
D:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ah + 8
	goto w
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	f = base.B2i32(ag != 0)
	goto b
B:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if ac == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn4585(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = ad
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	f = base.B2i32(Z != 0)
	goto b
z:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if 1 < uint32(A) {
		goto e
	}
	k = 0
	if A == k {
		f = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if X == 48 {
		f = k
		goto b
	}
	goto e
y:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto F
	}
	H = p
G:
	if base.F64_ne(H, float64(0)) != 0 {
		goto e
	}
	goto E
x:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	f = base.B2i32(V != 0)
	goto b
F:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(d)))
	H = aI
	goto G
H:
	g = 1
	goto c
d:
	goto H
r:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	e = aB + 8
	goto k
q:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	g = base.B2i32(aA != 0)
	goto c
p:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if aw == 17 {
		goto d
	}
	m.StepsLeft = b - 1
	ax = Fn4585(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = ax
	goto c
o:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	g = base.B2i32(at != 0)
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if 1 < uint32(E) {
		goto d
	}
	n = 0
	if E == n {
		g = n
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if ar == 48 {
		g = n
		goto c
	}
	goto d
m:
	q = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(q, q) != 0 {
		goto I
	}
	I = q
J:
	if base.F64_ne(I, float64(0)) != 0 {
		goto d
	}
	goto s
l:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(ap != 0)
	goto c
I:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(e)))
	I = aJ
	goto J
t:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4344(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, e, g, C, D, E, k, F, G, H, I, o, J, K, p int32
	var L, N, r, O, l, P, Q, h, R, S, T, U, V, s, W, i int32
	var t, n, X, u, Y, Z, aa, ab, ac, v, ad, ae, w, af, ag, ah int32
	var ai, aj, ak, al, x, y, am, an, ao, c int32
	var d, z, q, A, j float64
	f = 0
	B = m.G0
	e = B - 32
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	g = l0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 3 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4, 6:
		goto o
	case 5:
		goto p
	case 7:
		goto q
	default:
		c = f
	}
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
k:
	c = 1
	goto a
o:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ao)
	c = f
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	c = an
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = x + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if am != 4 {
		g = y
		goto j
	}
	goto r
p:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, w, e+8, 4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != -1 {
		goto s
	}
d:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ak)
	c = f
	goto a
n:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(I)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if J <= 57 {
		goto t
	}
u:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(N)
	c = f
	goto a
m:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto v
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto w
	}
	k = base.I32_trunc_sat_f64_s(d)
e:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(k)) == 0 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, _consts[29]))
	if G == 0 {
		c = k
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	c = k
	goto a
v:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		k = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	z = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	A = q
A:
	k = base.I32_trunc_sat_f64_u(A)
	goto e
z:
	A = base.F64_add(base.F64_ceil(q), z)
	goto A
x:
	m.StepsLeft = b - 1
	Fn4556(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto y
B:
	r = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if O != 1 {
		i = r
		goto f
	}
	if p == 4 {
		h = r
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		h = l
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	h = l
g:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8507748, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	if S == 0 {
		i = h
		goto f
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(T)
	if h == 0 {
		c = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		c = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	s = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = f
	goto a
t:
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	p = Fn4553(m, o+16, K, e+28, e+8, 1, 0, e+27)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if p != 0 {
		goto B
	}
	goto u
f:
	if p == 4 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		n = 0
		goto h
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto C
	}
	t = -2147483648
D:
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		n = t
		goto h
	}
	n = base.I32_trunc_sat_f64_s(j)
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	if base.F64_eq(j, base.F64_convert_i32_s(n)) != 0 {
		goto i
	}
	if i != 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	u = X
F:
	m.StepsLeft = b - 1
	Fn4557(m, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[29]))
	if Z == 0 {
		goto i
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aa)
i:
	if i == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ac - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = ae
	goto a
C:
	t = 2147483647
	goto D
E:
	u = i
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = al
	goto a
s:
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	if aj == 0 {
		goto G
	}
	goto d
	goto d
}
func Fn4588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ad = Fn4554(m, c, g+15)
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
	Fn4574(m, 8388867, c, d)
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
	h = Fn4873(m, k&-8+24)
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
	Fn4827(m, aB)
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
	Fn4827(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32((S|T)<<2)+uint32(_consts[127])))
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
	am = Fn4554(m, d, g+14)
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
	Fn4574(m, 8388867, c, d)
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
	Fn4547(m, l0)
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
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, g, p, H, I, J, K, c, L, N, d, q, O, r, k int32
	var s, i, P, Q, R, t, S, u, T, U, V, W, X, v, Y, Z int32
	var aa, ab, ac, ad, w, ae, x, y, af, ag, z, ah, ai, aj, ak, al int32
	var am, A, an, B, ao, l, n, j, h, ap, f, C, aq, ar, as, at int32
	var au, D, av, E, aw, F, ax, ay, e int32
	o = 0
	G = m.G0
	g = G - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 4 {
		c = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = K & J
h:
	e = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	h = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	f = 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(f-16) < uint32(aq) {
		goto m
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(D)
	if l0 != c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if av == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4827(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = D
	goto b
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L == 10 {
		goto n
	}
	d = l2
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if q != 8 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	v = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, c, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = o
		goto b
	}
f:
	m.StepsLeft = b - 1
	aa = Fn4554(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ac != 1 {
		x = aa
		goto i
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8574322, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = H + 8
	goto c
n:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = N + 8
	goto o
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	B = an
s:
	if l0 == c {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B & x
	goto h
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ae
	goto i
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(k) < uint32(i) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if i != 1 {
		l = c
		n = d
		j = i
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if R == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4827(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(P&Q<<2)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto h
v:
	l = d
	n = c
	j = k
	goto d
w:
	l = c
	n = d
	j = i
	goto d
a:
	m.StepsLeft = b
	return 0
r:
	if y != 8 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ah = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = o
		goto b
	}
j:
	m.StepsLeft = b - 1
	aj = Fn4554(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if al != 1 {
		B = aj
		goto s
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8574322, c, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		e = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = A
	goto b
t:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto u
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+f))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C+f))))
	au = as & at
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(au)
	f = f + 1
	goto l
}
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, g, p, H, I, J, K, c, L, N, d, q, O, r, k int32
	var s, i, P, Q, R, t, S, u, T, U, V, W, X, v, Y, Z int32
	var aa, ab, ac, ad, w, ae, x, y, af, ag, z, ah, ai, aj, ak, al int32
	var am, A, an, B, ao, l, n, j, h, ap, f, C, aq, ar, as, at int32
	var au, D, av, E, aw, F, ax, ay, e int32
	o = 0
	G = m.G0
	g = G - 16
	m.G0 = g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 4 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I != 4 {
		c = l1
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = K ^ J
h:
	e = 0
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	h = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	f = 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(f-16) < uint32(aq) {
		goto m
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(D)
	if l0 != c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if av == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4827(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = D
	goto b
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L == 10 {
		goto n
	}
	d = l2
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if q != 8 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	v = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, c, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = o
		goto b
	}
f:
	m.StepsLeft = b - 1
	aa = Fn4554(m, c, g+15)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ac != 1 {
		x = aa
		goto i
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8522557, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = -1
	if l0 == c {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = w
	goto b
k:
	if p != 10 {
		c = l1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = H + 8
	goto c
n:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = N + 8
	goto o
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 4 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	B = an
s:
	if l0 == c {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B ^ x
	goto h
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ae
	goto i
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(k) < uint32(i) {
		goto v
	}
	if k != 1 {
		goto w
	}
	if i != 1 {
		l = c
		n = d
		j = i
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if R == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4827(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32((P^Q)<<2)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto h
v:
	l = d
	n = c
	j = k
	goto d
w:
	l = c
	n = d
	j = i
	goto d
a:
	m.StepsLeft = b
	return 0
r:
	if y != 8 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	if z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ah = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, l0, c, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = o
		goto b
	}
j:
	m.StepsLeft = b - 1
	aj = Fn4554(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if al != 1 {
		B = aj
		goto s
	}
	m.StepsLeft = b - 1
	Fn4574(m, 8522557, c, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = -1
	if l0 == c {
		e = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = A
	goto b
t:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto u
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+f))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C+f))))
	au = as ^ at
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(au)
	f = f + 1
	goto l
}
func Fn4658(m *base.Module, l0 int32, l1 int32) int32 {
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
	be = Fn4660(m, bd, l1)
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
	bU = *(*int32)(unsafe.Add(a, _consts[115]))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+bU)))
	m.StepsLeft = b - 1
	bW = Fn4661(m, af, bV, 0)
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
	T = Fn4399(m, 8542785, 1, f, e)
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
	Fn4827(m, c)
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
	a1 = Fn4659(m, aw, a0, aw)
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
	n = Fn4660(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4661(m, x, n, 0)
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
	Fn4827(m, n)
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
	a6 = Fn4659(m, x, a5, 1)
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
	Fn6405(m, n)
	a = m.M
	b = m.StepsLeft
	u = y
	goto f
s:
	bh = *(*int32)(unsafe.Add(a, _consts[115]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+252))
	m.StepsLeft = b - 1
	bj = Fn4661(m, o, bi, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return bj
t:
	bl = *(*int32)(unsafe.Add(a, _consts[115]))
	U = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	if l1 == 0 {
		z = U
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if bm&1 != 0 {
		z = U
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bu = Fn4661(m, o, z, 0)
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
	bw = *(*int32)(unsafe.Add(a, _consts[115]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+224))
	m.StepsLeft = b - 1
	by = Fn4661(m, Z, bx, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = by
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, _consts[115]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn4661(m, aa, bB, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = bC
	goto y
z:
	bE = *(*int32)(unsafe.Add(a, _consts[115]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+184))
	m.StepsLeft = b - 1
	bG = Fn4661(m, ab, bF, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ac = bG
	goto A
B:
	bI = *(*int32)(unsafe.Add(a, _consts[115]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+120))
	m.StepsLeft = b - 1
	bK = Fn4661(m, ac, bJ, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = bK
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, _consts[115]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+216))
	m.StepsLeft = b - 1
	bO = Fn4661(m, ad, bN, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = bO
	goto E
F:
	bQ = *(*int32)(unsafe.Add(a, _consts[115]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+220))
	m.StepsLeft = b - 1
	bS = Fn4661(m, ae, bR, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	af = bS
	goto G
I:
	bY = *(*int32)(unsafe.Add(a, _consts[115]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+232))
	m.StepsLeft = b - 1
	b0 = Fn4661(m, ah, bZ, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = b0
	goto J
K:
	b2 = *(*int32)(unsafe.Add(a, _consts[115]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+236))
	m.StepsLeft = b - 1
	b4 = Fn4661(m, ai, b3, 0)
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
	cn = *(*int32)(unsafe.Add(a, _consts[115]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+248))
	m.StepsLeft = b - 1
	cp = Fn4661(m, c, co, 0)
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
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
}
func Fn4769(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, p, ai, q, r, aj, L, ak, al, s, N, am, k, d int32
	var t, g, u, f, an, v, w, x, y, ao, ap, O, P, z, h, aq int32
	var ar, as, Q, R, at, au, av, l, S, aw, ax, ay, A, B, az, T int32
	var aA, aB, C, U, D, aC, V, aD, aE, e, aF, aG, i, aH, j, W int32
	var E, aI, F, G, H, X, Y, Z, I, aa, J, ab, ac, aJ, aK, aL int32
	var K, aM, aN, aO, ad, aP, aQ, aR, aS, aT, ae, af, n, o int32
	ag = m.G0
	c = ag - 48
	m.G0 = c
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ah == 1 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = d + 16
	g = 10216976
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if f == an {
		goto p
	}
q:
	g = g + 12
	goto o
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	goto c
g:
	n = int32(1) << (uint(af) % 32)
	o = ae
	goto d
n:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if p != 15 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[129]))
	if ai != 0 {
		goto h
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	if r == q {
		s = q
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aj&64 != 0 {
		s = q
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[129]))
	if L == 0 {
		goto r
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	s = base.B2i32(al&2 == 0)
i:
	N = s
s:
	if N == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8476847, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = l0 + 4
	switch p - 13 {
	case 0:
		goto u
	default:
		ae = k
		af = p
		goto g
	case 3:
		goto v
	case 5:
		n = 12
		o = k
		goto d
	}
r:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = base.B2i32(ak != 0)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ae = l0 + 4
	af = 15
	goto g
a:
	m.StepsLeft = b
	return
v:
	n = 1022
	o = k
	goto d
u:
	n = 2097152
	o = k
	goto d
w:
	m.StepsLeft = b - 1
	aR = Fn4626(m, d, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8510452, c+32)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if at == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	av = Fn4665(m, au)
	a = m.M
	b = m.StepsLeft
	l = av
y:
	if l == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4774(m, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[130]))
	if B == A {
		C = A
		goto j
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if az&64 != 0 {
		C = A
		goto j
	}
	T = *(*int32)(unsafe.Add(a, _consts[129]))
	if T == 0 {
		goto A
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	C = base.B2i32(aB&2 == 0)
j:
	U = C
B:
	if U == 0 {
		e = d
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[129]))
	aC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	V = aC & 4
	if l == 1 {
		goto C
	}
	if V != 0 {
		e = d
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e = aE
e:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aF&64 != 0 {
		i = e
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
	i = e
k:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aH != 1 {
		goto b
	}
	j = 10217152
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == aI {
		goto E
	}
F:
	j = j + 12
	goto D
G:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if h == 0 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aq&1 == 0 {
		goto w
	}
	if h == 13 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if h == 16 {
		goto I
	}
	Q = int32(1) << (uint(h) % 32)
J:
	if h == 18 {
		goto K
	}
	R = Q
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	goto c
p:
	if t == u {
		goto M
	}
	v = t
	w = u
	x = f
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto O
	}
	y = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[57]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[57]))))
	if O == P {
		v = v + y
		w = w + y
		x = x - y
		goto N
	}
	z = O - P
l:
	if z == 0 {
		goto G
	}
	goto q
M:
	z = 0
	goto l
O:
	z = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 18874496
	ar = *(*int32)(unsafe.Add(a, _consts[115]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+256))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	goto c
I:
	Q = 1022
	goto J
K:
	R = 12
	goto L
x:
	l = 0
	goto y
z:
	m.StepsLeft = b - 1
	S = Fn4691(m, l1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4635(m, S, 8487431)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = S
	goto k
A:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	U = base.B2i32(aA != 0)
	goto B
C:
	if V != 0 {
		e = d
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = aD
	goto e
b:
	aO = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	ad = m.T0[aO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4378(m, ad)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto c
P:
	ab = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ac = *(*int32)(unsafe.Add(a, _consts[132]))
	if ac != 0 {
		goto Q
	}
R:
	aL = *(*int32)(unsafe.Add(a, _consts[133]))
	if aL != 0 {
		goto S
	}
	K = 8593637
T:
	if ab != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4365(m, 128, 8472554, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	F = 0
	if E == F {
		J = F
		goto m
	}
	G = t
	H = W
	X = E
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if Y == Z {
		goto W
	}
	J = Y - Z
m:
	if J == 0 {
		goto P
	}
	goto F
W:
	I = 1
	aa = X - I
	if aa != 0 {
		G = G + I
		H = H + I
		X = aa
		goto V
	}
	J = F
	goto m
Q:
	m.StepsLeft = b - 1
	aJ = Fn4403(m, ac, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
	goto R
S:
	K = 8575282
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn4365(m, 128, 8472452, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ag, d, ah, ai, e, aj, u, ak, al, v, am, w, E, an, F int32
	var ao, j, G, x, q, H, I, ap, aq, r, J, ar, as, K, L, N int32
	var at, y, au, av, aw, ax, k, z, ay, az, A, aA, O, aB, aC, aD int32
	var f, P, Q, g, l, R, aE, aF, aG, aH, aI, s, S, T, h, B int32
	var C, aJ, n, aK, aL, U, aM, aN, aO, aP, aQ, aR, c, aS, aT, V int32
	var W, X, Y, aU, aV, Z, aW, aX, aa, ab, ac, t, aY, aZ, a0, a1 int32
	var D, ad, o, i, ae, a2, a3, af, a4, a5, a6, a7 int32
	var a8, a9, ba int64
	p = 0
	ag = m.G0
	d = ag - 48
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aj != 256 {
		j = p
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ak != 64 {
		j = p
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if al != 6 {
		j = p
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = *(*int32)(unsafe.Add(a, _consts[115]))
	w = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if v == w {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+12))
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if E != an {
		j = p
		goto c
	}
	F = 16
	m.StepsLeft = b - 1
	ao = Fn6380(m, v+F, w+F, E)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(ao == 0)
c:
	G = j
m:
	if G != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	av = Fn4791(m, au)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto o
	}
p:
	k = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if z != 512 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	k = aI
	goto q
e:
	m.StepsLeft = b - 1
	Fn4711(m, d, ah)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4786(m, l0, 82, d+24, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aT == 1 {
		goto s
	}
t:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if o == 173 {
		goto u
	}
	i = 3
v:
	switch l2 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
	}
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
l:
	G = 1
	goto m
n:
	x = 0
	q = 11294988
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		r = x
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I&16 != 0 {
		r = x
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ap != 0 {
		goto C
	}
	if I&4194304 == 0 {
		r = x
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	q = aq
	goto B
h:
	N = *(*int32)(unsafe.Add(a, _consts[130]))
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at | 131072
	goto e
D:
	if r != 0 {
		goto E
	}
	J = 0
	m.StepsLeft = b - 1
	ar = Fn4673(m, d+24, 184, J, J)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto F
	default:
		goto h
	}
G:
	goto D
d:
	goto G
C:
	r = 1
	goto d
E:
	L = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(L)
	goto h
a:
	m.StepsLeft = b
	return 0
F:
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(ar)+27)) = uint8(K)
	L = K
	goto H
o:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	ax = aw | 32768
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ax)
	goto p
i:
	m.StepsLeft = b - 1
	Fn4796(m, d+24, l2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
f:
	S = f - s
	if uint32(S) <= uint32(f) {
		goto I
	}
	T = 0
J:
	h = Q + s*28
	B = T
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto i
	}
	C = h + 24
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aJ != 0 {
		goto L
	}
M:
	h = h + 28
	B = B - 1
	goto K
N:
	s = l
	goto f
r:
	if base.B2i32(z != 257)&base.B2i32(z != 517) == 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	A = Fn4780(m, d+24, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	switch O - 84 {
	case 0, 3:
		goto j
	case 1, 2:
		goto g
	default:
	}
	switch O - 93 {
	case 0, 3:
		goto j
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn4743(m, d+24, e, l2)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if ai != 514 {
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aC != 2 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = *(*int32)(unsafe.Add(a, _consts[134]))
	if uint32(f) < uint32(y) {
		goto Q
	}
	P = y
R:
	Q = *(*int32)(unsafe.Add(a, _consts[135]))
	g = Q + f*28 - 24
	l = f
	R = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(y) {
		s = P
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g+23))))
	if aE != 2 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF != R {
		goto k
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g+21))))
	if aG == 2 {
		goto T
	}
	s = l - 1
	goto f
k:
	goto N
O:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	az = ay | 32768
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(az)
	goto P
j:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 3
	goto g
Q:
	P = f
	goto R
T:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g - 28
	l = l - 1
	R = aH
	goto S
I:
	T = S
	goto J
L:
	m.StepsLeft = b - 1
	n = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(n))) = a9
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aL
	U = h + 16
	ba = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ba
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, _consts[130]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	aP = base.I32_div_s(n-aO, int32(28))
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
	goto M
s:
	V = *(*int32)(unsafe.Add(a, _consts[130]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+124))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = W + X<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aU != 6 {
		goto U
	}
	aa = V
	ab = W
	ac = X
V:
	t = *(*int32)(unsafe.Add(a, uint32(ac<<4+ab)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aY == 0 {
		goto W
	}
	D = aa
X:
	ad = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = ad + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	goto t
U:
	m.StepsLeft = b - 1
	Fn4563(m, Y)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[130]))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+124))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = Z
	ab = aW
	ac = aX
	goto V
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	a0 = Fn4387(m, t+16, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[130]))
	D = a1
	goto X
u:
	i = 1
	goto v
A:
	a7 = i*5 + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a7)
	goto b
z:
	a6 = i<<2 + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a6)
	goto b
y:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	a5 = a4 + i*3
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a5)
	goto b
x:
	a3 = i<<1 + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a3)
	goto b
w:
	a2 = i + o
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a2)
	goto b
}
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ae, aR, c, h, aS, i, f, aT, aU, af, j, k, d, u, g, e int32
	var ag, ah, v, ai, aj, ak, al, w, am, an, aV, x, y, z, A, ao int32
	var ap, aq, B, C, D, E, ar, as, at, au, F, G, H, I, av, aw int32
	var ax, J, K, L, N, ay, az, aA, aB, O, P, Q, R, aC, aD, aE int32
	var S, T, U, V, aF, aG, aH, l, aI, aJ, W, aK, aW, aX, o, aL int32
	var aY, p, X, aZ, q, r, Y, Z, a0, aa, ab, ac, ad, aM, aN, n int32
	var a1, aO, aP, a2, aQ, a3, s, t int32
	_ = a1
	ae = 0
	aR = m.G0
	c = aR + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(aS) <= uint32(h) {
		s = h
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = h + 1
	if i == 123 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+i))))
	if aX&2 != 0 {
		goto k
	}
	o = f
c:
	s = o
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 146
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
g:
	t = 0
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return t
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[136]))
	q = aZ
	r = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(r) {
		goto m
	}
	Y = int32(uint32(q+r) >> 1)
	Z = Y * 6
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[137]))))
	aa = c
	ab = a0 + 10219600
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac|ad == 0 {
		goto o
	}
	aM = 1
	if ac == ad {
		aa = aa + aM
		ab = ab + aM
		goto n
	}
	if uint32(ad) < uint32(ac) {
		goto p
	}
	aN = -1
q:
	n = aN
r:
	if n != 0 {
		goto s
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[138]))))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(a2)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[139]))))
	if (X^-1)&base.B2i32(p != 255) == 0 {
		goto t
	}
	switch aQ - 4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto g
k:
	if uint32(i-65) < 26 {
		goto w
	}
	aL = i
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aL)
	p = 255
	X = 1
	goto e
j:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(aT) <= uint32(f) {
		o = f
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aU == 94 {
		goto y
	}
	af = f
z:
	j = af
	k = ae
	d = ae
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 49 {
		o = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(u) <= uint32(j) {
		o = j
		goto c
	}
	g = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch e {
	case 0:
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto D
	case 9, 10, 11, 12, 13:
		goto h
	default:
	}
	if base.B2i32(e == 32)|base.B2i32(e == 45)|base.B2i32(e == 95) != 0 {
		goto h
	}
	if e == 125 {
		goto E
	}
D:
	ag = c + k
	if uint32(e-65) < 26 {
		goto F
	}
	ah = e
G:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if d != 0 {
		goto H
	}
	v = ag
I:
	if e == 61 {
		goto J
	}
	ai = d
K:
	if e == 58 {
		goto L
	}
	aj = ai
M:
	ak = 1
	j = g + ak
	k = k + ak
	d = aj
	goto A
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	af = h + 2
	goto z
C:
	s = g + 1
	goto b
h:
	aK = g + 1
	if aK != u {
		g = aK
		goto B
	}
	s = u
	goto b
E:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + al
	w = c + k
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	an = 255
	if d == am {
		p = an
		X = al
		goto e
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	x = c
	y = 8417258
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z|A == 0 {
		goto O
	}
	ao = 1
	if z == A {
		x = x + ao
		y = y + ao
		goto N
	}
	if uint32(A) < uint32(z) {
		goto P
	}
	ap = -1
Q:
	aq = ap
R:
	if aq == 0 {
		goto i
	}
	B = c
	C = 8518804
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D|E == 0 {
		goto T
	}
	ar = 1
	if D == E {
		B = B + ar
		C = C + ar
		goto S
	}
	if uint32(E) < uint32(D) {
		goto U
	}
	as = -1
V:
	at = as
W:
	if at == 0 {
		goto i
	}
	au = 4
	F = c
	G = 8402997
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H|I == 0 {
		goto Y
	}
	av = 1
	if H == I {
		F = F + av
		G = G + av
		goto X
	}
	if uint32(I) < uint32(H) {
		goto Z
	}
	aw = -1
aa:
	ax = aw
ab:
	if ax == 0 {
		l = au
		goto a
	}
	J = c
	K = 8517336
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L|N == 0 {
		goto ad
	}
	ay = 1
	if L == N {
		J = J + ay
		K = K + ay
		goto ac
	}
	if uint32(N) < uint32(L) {
		goto ae
	}
	az = -1
af:
	aA = az
ag:
	if aA == 0 {
		l = au
		goto a
	}
	aB = 5
	O = c
	P = 8421694
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q|R == 0 {
		goto ai
	}
	aC = 1
	if Q == R {
		O = O + aC
		P = P + aC
		goto ah
	}
	if uint32(R) < uint32(Q) {
		goto aj
	}
	aD = -1
ak:
	aE = aD
al:
	if aE == 0 {
		l = aB
		goto a
	}
	S = c
	T = 8395289
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U|V == 0 {
		goto an
	}
	aF = 1
	if U == V {
		S = S + aF
		T = T + aF
		goto am
	}
	if uint32(V) < uint32(U) {
		goto ao
	}
	aG = -1
ap:
	aH = aG
aq:
	if aH == 0 {
		l = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto g
F:
	ah = e | 32
	goto G
H:
	v = d
	goto I
J:
	ai = v
	goto K
L:
	aj = v
	goto M
f:
	p = W
	X = 0
	goto e
i:
	aJ = w - d
	if aJ != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1768188258
	W = an
	goto f
O:
	aq = 0
	goto R
P:
	ap = 1
	goto Q
T:
	at = 0
	goto W
U:
	as = 1
	goto V
a:
	aI = w - d
	if aI == 0 {
		W = l
		goto f
	}
	base.MemoryCopy(m, c, d+1, aI)
	W = l
	goto f
Y:
	ax = 0
	goto ab
Z:
	aw = 1
	goto aa
ad:
	aA = 0
	goto ag
ae:
	az = 1
	goto af
ai:
	aE = 0
	goto al
aj:
	aD = 1
	goto ak
an:
	aH = 0
	goto aq
ao:
	aG = 1
	goto ap
ar:
	base.MemoryCopy(m, c|4, d+1, aJ)
	goto as
w:
	aL = i | 32
	goto x
o:
	n = 0
	goto r
p:
	aN = 1
	goto q
s:
	a1 = base.B2i32(0 < n)
	if 0 < n {
		goto at
	}
	aO = r
au:
	if 0 < n {
		goto av
	}
	aP = Y
aw:
	q = aP
	r = aO
	goto l
at:
	aO = Y + 1
	goto au
av:
	aP = q
	goto aw
t:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aQ)
	t = 1
	goto d
v:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(p)
	t = 1
	goto d
u:
	a3 = 4
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(a3)
	t = 1
	goto d
}
func Fn5099(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var aF, aG, aH, aI, aJ, aK, aL, aM, I, J, K, L, N, O, P, Q int32
	var k, l, n, o, p, q, r, R, S, T, U, V, W, s, X, h int32
	var Y, Z, f, g, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, i, G, j, H, b, c, aa, ab, ac, ad, ae, d, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE int32
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = aG
	l = aH
	n = aI
	o = aJ
	p = aK
	q = aL
	r = aM
	R = K
	S = L
	T = N
	U = O
	V = P
	W = Q
	s = aF
	X = I
	h = 0
	Y = J
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if h != 8 {
			Z = h << 11
			f = Z + 10382256
			g = Z + 10381232
			t = k
			u = l
			v = n
			w = o
			x = p
			y = q
			z = r
			A = R
			B = S
			C = T
			D = U
			E = V
			F = W
			i = -16
			G = s
			j = X
			H = Y
			for {
				e--
				if e < 0 {
					e = base.StepsOut(m, e)
				}
				if i != 0 {
					b = 255
					c = 2
					aa = *(*int32)(unsafe.Add(a, uint32(g+j&b<<(uint(c)%32))))
					ab = aa ^ H
					ac = *(*int32)(unsafe.Add(a, uint32(g+ab&b<<(uint(c)%32))))
					ad = ac ^ A
					ae = *(*int32)(unsafe.Add(a, uint32(f+ad&b<<(uint(c)%32))))
					d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
					af = ae ^ B
					ag = *(*int32)(unsafe.Add(a, uint32(f+af&b<<(uint(c)%32))))
					ah = ag ^ C
					ai = *(*int32)(unsafe.Add(a, uint32(g+ah&b<<(uint(c)%32))))
					aj = ai ^ D
					ak = *(*int32)(unsafe.Add(a, uint32(g+aj&b<<(uint(c)%32))))
					al = ak ^ E
					am = *(*int32)(unsafe.Add(a, uint32(f+al&b<<(uint(c)%32))))
					an = am ^ F
					ao = *(*int32)(unsafe.Add(a, uint32(f+an&b<<(uint(c)%32))))
					ap = ao ^ z
					aq = *(*int32)(unsafe.Add(a, uint32(g+ap&b<<(uint(c)%32))))
					ar = aq ^ y
					as = *(*int32)(unsafe.Add(a, uint32(g+ar&b<<(uint(c)%32))))
					at = as ^ x
					au = *(*int32)(unsafe.Add(a, uint32(f+at&b<<(uint(c)%32))))
					av = au ^ w
					aw = *(*int32)(unsafe.Add(a, uint32(f+av&b<<(uint(c)%32))))
					ax = aw ^ v
					ay = *(*int32)(unsafe.Add(a, uint32(g+ax&b<<(uint(c)%32))))
					az = ay ^ u
					aA = *(*int32)(unsafe.Add(a, uint32(g+az&b<<(uint(c)%32))))
					aB = aA ^ t
					aC = *(*int32)(unsafe.Add(a, uint32(f+aB&b<<(uint(c)%32))))
					aD = aC ^ (aa ^ G)
					aE = *(*int32)(unsafe.Add(a, uint32(f+aD&b<<(uint(c)%32))))
					t = base.I32_rotr(aE^aB, d)
					u = base.I32_rotr(aC^az, d)
					v = base.I32_rotr(aA^ax, d)
					w = base.I32_rotr(ay^av, d)
					x = base.I32_rotr(aw^at, d)
					y = base.I32_rotr(au^ar, d)
					z = base.I32_rotr(as^ap, d)
					A = base.I32_rotr(ag^ad, d)
					B = base.I32_rotr(ai^af, d)
					C = base.I32_rotr(ak^ah, d)
					D = base.I32_rotr(am^aj, d)
					E = base.I32_rotr(ao^al, d)
					F = base.I32_rotr(aq^an, d)
					i = i + 4
					G = base.I32_rotr(aD, d)
					j = base.I32_rotr(j^ac^aE, d)
					H = base.I32_rotr(ae^ab, d)
					continue
				}
				break
				break
			}
			k = t
			l = u
			n = v
			o = w
			p = x
			q = y
			r = z
			R = A
			S = B
			T = C
			U = D
			V = E
			W = F
			s = G
			X = j
			h = h + 1
			Y = H
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p ^ O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o ^ N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n ^ L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l ^ K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k ^ J
	*(*int32)(unsafe.Add(a, uint32(l0))) = s ^ I
	m.StepsLeft = e
	return
}
func Fn5162(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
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
				Fn6422(m, j, ay, ax, az, ax)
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
			Fn6422(m, o, aK, aJ, aL, aJ)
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
					Fn6422(m, r, aN, aM, aO, aM)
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
				Fn6422(m, l, aC, aB, aD, aB)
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
				Fn6422(m, n, aF, aE, aG, aE)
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
func Fn5266(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, Q, b, n, t, R, o, S, T, u, U, V, p, W, X, v int32
	var Y, Z, w, x, y, z, A, B, aa, ab, ac, ad, ae, C, D, E int32
	var g, af, ag, F, ah, G, h, ai, aj, H, ak, al, k, am, an, I int32
	var ao, ap, q, r, aq, d, e, ar, as, at, i, au, av, f, aw, J int32
	var K, L, N, ax, ay, s, az, j, aA, O int32
	var P int64
	_, _ = ad, ao
	l = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto j
	}
	if n == 1 {
		goto b
	}
	o = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto k
	}
	u = 2
	m.StepsLeft = c - 1
	U = Fn685(m, o, b+4, u)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		w = o
		x = u
		goto l
	}
m:
	if n != 3 {
		goto b
	}
	p = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto n
	}
	v = 3
	m.StepsLeft = c - 1
	Y = Fn685(m, p, b, v)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	w = p
	x = v
l:
	y = 9
	z = w
	A = x
o:
	B = 0
	m.StepsLeft = c - 1
	Fn661(m, y, A, B, B, z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	ad = Fn5242(m, b+8, l0+48, ac, b+16)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&4194816 != 4194304 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto q
	}
	k = G
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	am = *(*int32)(unsafe.Add(a, _consts[141]))
	if uint32(k) <= 11 {
		goto s
	}
	I = 8436672
t:
	m.StepsLeft = c - 1
	ao = Fn498(m, am, I, k)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
j:
	t = 1
	m.StepsLeft = c - 1
	Fn660(m, t, 3)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		y = t
		z = l
		A = l
		goto o
	}
a:
	m.StepsLeft = c
	return
k:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, _consts[51]))
	j = az
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aA&64 != 0 {
		goto v
	}
	O = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto c
p:
	P = 0
	*(*int64)(unsafe.Add(a, _consts[142])) = P
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[143])) = D
	*(*int64)(unsafe.Add(a, _consts[144])) = P
	E = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = E
	if base.B2i32(D == E)|C&512 != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4827(m, g)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ai&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aj - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn4827(m, h)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = al
	goto r
s:
	an = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[146])))
	I = an
	goto t
u:
	r = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+aq)+16)) = uint8(r)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == r {
		j = r
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ar) <= uint32(e) {
		goto x
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 1 {
		goto h
	}
	m.StepsLeft = c - 1
	i = Fn4877(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = av & -513
	s = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = s
	goto d
x:
	j = d
	goto d
h:
	m.StepsLeft = c - 1
	f = Fn4873(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(J) {
		goto y
	}
	K = J
z:
	L = K + 1
	if L != 0 {
		goto A
	}
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		s = f
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay - 1
	s = f
	goto i
y:
	K = e
	goto z
A:
	N = 16
	base.MemoryCopy(m, f+N, d+N, L)
	goto B
v:
	O = 6
	goto w
}
func Fn5267(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, d, j, E, aj, o, ak, al, F, G, am, p, H, q, I int32
	var an, r, J, K, L, ao, N, h, i, s, ap, aq, O, ar, as, t int32
	var at, P, Q, au, av, aw, k, ax, ay, az, R, S, u, v, T, U int32
	var V, l, W, X, Y, aA, w, x, aB, e, c, y, aC, Z, aD, aE int32
	var z, aF, aG, aH, n, aI, f, aJ, aK, aL, aM, aN, aa, aO, ab, aP int32
	var A, B, C, ac, ad, ae, af, aQ int32
	var ag, ah, aR, aS, aT, aU, aV, D, aW, aX, aY int64
	_, _, _ = ay, aC, aM
	g = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-5) <= 4294967291 {
		goto j
	}
	o = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 6 {
		goto k
	}
	F = 1
	m.StepsLeft = b - 1
	G = Fn678(m, o, F)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if G != 0 {
		p = G
		goto e
	}
	A = o
	B = 4
	C = F
f:
	ac = 9
	ad = A
	ae = B
	af = C
l:
	m.StepsLeft = b - 1
	Fn661(m, ac, af, 0, ae, ad)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	E = 1
	m.StepsLeft = b - 1
	Fn660(m, E, 4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		ac = E
		ad = g
		ae = g
		af = g
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	H = 1
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if j == H {
		u = H
		v = g
		goto d
	}
	I = 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	r = (an - 1) & 255
	if uint32(I) <= uint32(r) {
		goto m
	}
	h = base.B2i32(r == 2)
	i = base.B2i32(r == 0)
n:
	if uint32(j) < 3 {
		u = i
		v = h
		goto d
	}
	s = l0 + 80
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ap == 4 {
		goto o
	}
	O = 3
	m.StepsLeft = b - 1
	ar = Fn685(m, s, d+12, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		R = s
		S = O
		goto g
	}
p:
	if j != 4 {
		u = i
		v = h
		goto d
	}
	t = l0 + 96
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at == 4 {
		goto q
	}
	Q = 4
	m.StepsLeft = b - 1
	au = Fn685(m, t, d+8, Q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		R = t
		S = Q
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = aw
r:
	if k&4194304 == 0 {
		T = k
		U = i
		V = h
		goto h
	}
	if q != 0 {
		l = k
		W = i
		X = h
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	ay = Fn498(m, ax, 8436616, 4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
k:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	p = al
	goto e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y <= 0 {
		goto t
	}
	if W == 0 {
		goto u
	}
	x = l
v:
	aB = m.G0
	e = aB - 160
	m.G0 = e
	c = e + 32
	y = p + 16
	aC = 10414840
	Z = 0
	base.MemoryFill(m, c, Z, int32(128))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	aR = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = aU
	m.StepsLeft = b - 1
	aD = Fn5249(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto w
	}
x:
	m.G0 = e + 160
	goto c
h:
	ag = 0
	*(*int64)(unsafe.Add(a, _consts[151])) = ag
	*(*int32)(unsafe.Add(a, _consts[143])) = 0
	*(*int64)(unsafe.Add(a, _consts[152])) = ag
	if q != 0 {
		l = T
		W = U
		X = V
		goto i
	}
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[142])) = ah
	*(*int32)(unsafe.Add(a, _consts[143])) = 4
	*(*int64)(unsafe.Add(a, _consts[144])) = ah
	*(*int32)(unsafe.Add(a, _consts[145])) = 0
	goto s
d:
	T = 0
	U = u
	V = v
	goto h
m:
	J = 2
	K = l0 - -64
	m.StepsLeft = b - 1
	L = Fn682(m, K, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if L == 2 {
		A = K
		B = I
		C = J
		goto f
	}
	N = 0
	h = base.B2i32(L != N)
	i = N
	goto n
g:
	A = R
	B = 0
	C = S
	goto f
o:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	k = P
	goto r
t:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
u:
	if X != 0 {
		goto y
	}
	w = l & -2
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = w
	goto v
y:
	w = l | 1
	goto z
w:
	z = e + 8
	aF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	aV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aV
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = aH
	D = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(aG) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = D
	if x&4194304 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	f = Fn5264(m, e+8)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[141]))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aM = Fn498(m, aK, f+16, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto x
B:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	n = n + 1
	D = D + base.I64_extend_i32_u(base.B2i32(-65 < aI))
	goto A
C:
	aW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, _consts[152])) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, _consts[151])) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[143])) = aY
	goto b
D:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5503(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, l, B, an, C, ao, D, f, ap, E, F, G, H, aq, I, d int32
	var J, ar, as, K, at, L, g, s, h, au, N, O, t, u, P, Q int32
	var av, aw, R, n, S, o, T, U, ax, v, V, ay, W, i, az, X int32
	var Y, Z, aA, w, aa, aB, p, aC, q, aD, aE, ab, aF, ac, aG, x int32
	var j, aH, aI, aJ, aK, ad, aL, aM, aN, aO, ae, aP, aQ, aR, c, aS int32
	var af, ag, ah, aT, y, ai, aU, aV, k, aj, aW, aX, z, A, aY, ak int32
	var aZ, e, a0, a1, a2, a3, al, a4, r, a5, a6, a7, a8 int32
	var a9, ba, bb int64
	_, _, _ = aJ, aM, a7
	am = m.G0
	l = am - 16
	m.G0 = l
	B = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != B {
		goto i
	}
	f = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto j
	}
	E = 1
	F = 9
	G = f
	H = 18
k:
	m.StepsLeft = b - 1
	Fn661(m, F, E, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if d == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(L)+16))
	s = I - 12
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if g != h {
		goto m
	}
	v = L
	V = g
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V != ay {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W < 16 {
		goto d
	}
	i = W + v
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if az == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X&65280 == 0 {
		p = i
		goto f
	}
	if X&255 == 10 {
		goto o
	}
	w = i
p:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
	p = w
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = a9
	goto b
i:
	C = 1
	m.StepsLeft = b - 1
	Fn660(m, C, C)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		D = 0
		E = D
		F = B
		G = 0
		H = D
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	if J != 0 {
		goto q
	}
r:
	K = 0
	m.StepsLeft = b - 1
	Fn4371(m, K, 8410174, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
q:
	ar = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, _consts[153]))
	if ar == as {
		goto b
	}
	goto r
s:
	a6 = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	a7 = Fn498(m, a6, 8455345, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aE == ab {
		x = q
		goto g
	}
	if q != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	ac = Fn4404(m, ab+88, aD)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = aG
g:
	j = x
w:
	if j == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aH&16 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ad == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aL != 0 {
		goto y
	}
h:
	aM = 11295652
	aN = *(*int32)(unsafe.Add(a, _consts[124]))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[124])) = aO
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	m.StepsLeft = b - 1
	c = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ae, aP, 0, d+8, l)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = aN
	if c != l {
		goto z
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV != 10 {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj - 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if ak&65280 == 0 {
		e = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
	e = c
c:
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l1))) = bb
	goto b
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if au&1 != 0 {
		goto B
	}
	R = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(n == h)
	if n == h {
		o = S
		goto e
	}
	if n != 0 {
		R = n
		goto C
	}
	o = S
e:
	T = o
D:
	if T == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+16))
	v = U
	V = ax
	goto n
B:
	N = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if N == 0 {
		goto E
	}
	O = N + 1
	t = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = O - 1
	P = 0
	Q = base.B2i32(u != P)
	if u == P {
		o = Q
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t)))
	if aw != h {
		O = u
		t = t + 4
		goto F
	}
	o = Q
	goto e
E:
	T = 0
	goto D
o:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if aA == 0 {
		p = Z
		goto f
	}
	w = Z
	goto p
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	a2 = Fn4324(m, j, 0, a1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	r = 0
	m.StepsLeft = b - 1
	Fn3107(m, a2, al, a4, l1, r, r, r, r)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
t:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aF&4 != 0 {
		x = q
		goto g
	}
	goto u
v:
	j = 0
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	aJ = Fn498(m, aI, 8426524, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af&65280 == 0 {
		e = c
		goto c
	}
	if af&255 == 10 {
		goto G
	}
	y = c
H:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU + 1
	e = y
	goto c
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aT == 0 {
		e = ah
		goto c
	}
	y = ah
	goto H
A:
	ba = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = c
	goto c
}
func Fn5638(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, d, B, C, D, E, F, o, G, e, H, I, J, K, p int32
	var j, L, N, O, P, Q, k, q, R, g, l, r, S, T, U, s int32
	var t, u, v, f, V, W, X, Y, Z, w, aa, ab, ac, ad, h, ae int32
	var af, ag, ah, ai, aj, x, ak, y, i, al, am, z, n, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE int64
	_ = aC
	A = m.G0
	c = A - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	C = Fn698(m, B, 8432874, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d-28))))
	if F != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	m.StepsLeft = b - 1
	H = Fn1847(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if K != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + 2
	p = c + 32
	m.StepsLeft = b - 1
	j = Fn1853(m, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	O = Fn1854(m, j, c+36, e+N, p)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 4 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q = k - 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 59 {
		goto b
	}
	g = d - 56
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	if l&16777216 != 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = s - 67
	if int32(1)<<(uint(t)%32)&1073745921 != 0 {
		goto g
	}
	u = 0
h:
	if base.B2i32(u == 0)&base.B2i32(s != 114) != 0 {
		goto b
	}
	v = c + 32
	m.StepsLeft = b - 1
	f = Fn1853(m, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	X = Fn1854(m, f, c+36, e+W, v)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if 1 < uint32((Z-7)&255) {
		goto b
	}
	w = d - 32
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aa&-16842752 | l&65535
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 7 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5620(m, l0+16, g, f, 0, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != 59 {
		goto b
	}
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	i = y
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if al != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if am != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i + 2
	z = c + 32
	m.StepsLeft = b - 1
	n = Fn1853(m, z)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	ap = Fn1854(m, n, c+36, e+ao, z)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ar != 7 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn706(m, d, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn1848(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	o = 0
	m.StepsLeft = b - 1
	Fn4371(m, o, 8503093, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
b:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn1848(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = az - aA
	aB = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	aC = Fn519(m, aB, 0, 8424174, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
f:
	r = d - 32
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S&-16842752 | l&16842751
	m.StepsLeft = b - 1
	Fn4547(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-48))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i = U
	goto j
g:
	u = base.B2i32(uint32(t) <= 30)
	goto h
i:
	m.StepsLeft = b - 1
	Fn4547(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(d-52))) = aE
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ae) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn4433(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-48))) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai - 1
	goto d
}
func Fn5698(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, av, b, K, d, aw, ax, L, ay, N, az, n, o, aA, aB, O int32
	var aC, aD, e, aE, aF, P, Q, f, p, R, q, aG, r, aH, aI, S int32
	var aJ, s, T, U, V, W, g, t, X, u, aK, v, aL, aM, Y, aN int32
	var w, Z, aa, ab, h, aO, aP, ac, i, x, ad, y, aQ, z, aR, aS int32
	var ae, aT, af, ag, A, ah, ai, j, B, aj, C, aU, D, aV, aW, ak int32
	var aX, al, am, E, an, k, aY, aZ, ao, l, F, ap, G, a0, H, a1 int32
	var a2, aq, a3, ar, as, I, at, au, a4, a5 int32
	_, _, _, _, _, _, _ = aw, aE, aH, aL, aR, aV, a1
	J = 0
	av = m.G0
	b = av - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = c - 1
	aw = Fn4905(m, b+24, d, J)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = d
	n = J
	o = 24
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = aB + o
	aC = *(*int32)(unsafe.Add(a, uint32(O-16)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	e = 0
	m.StepsLeft = c - 1
	aE = Fn112(m, aC, aD, e, 8398841, 7, b+8, e, e, e)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aA <= n {
		goto g
	}
	switch P {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 0 {
		goto j
	}
	v = g
k:
	m.StepsLeft = c - 1
	aL = Fn4905(m, b+24, v, 0)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = v
	Z = Y
	aa = aN
l:
	if g == 0 {
		h = w
		goto b
	}
	ab = 16
	base.MemoryCopy(m, Z+aa+ab, W+ab, g)
	h = w
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = h
	m.StepsLeft = c - 1
	Fn4547(m, b+8)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
h:
	n = n + 1
	o = o + 40
	goto f
a:
	m.StepsLeft = c
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = 16
	base.MemoryCopy(m, L+ay+N, K+N, d)
	goto e
g:
	switch P {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != 0 {
		goto o
	}
	D = j
p:
	m.StepsLeft = c - 1
	aV = Fn4905(m, b+24, D, 0)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ak
	am = aX
	E = D
q:
	if j == 0 {
		k = E
		goto c
	}
	an = 16
	base.MemoryCopy(m, al+am+an, ai+an, j)
	k = E
c:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = k
	m.StepsLeft = c - 1
	Fn4547(m, b+8)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		goto r
	}
	H = l
s:
	m.StepsLeft = c - 1
	a1 = Fn4905(m, b+24, H, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = a3
	I = H
t:
	if l != 0 {
		goto u
	}
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(au+I)+16)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = I
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.G0 = b + 32
	m.StepsLeft = c
	return a5
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto w
	}
	r = f
x:
	m.StepsLeft = c - 1
	aH = Fn4905(m, b+24, r, 0)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = r
	T = S
	U = aJ
y:
	if f == 0 {
		h = s
		goto b
	}
	V = 16
	base.MemoryCopy(m, T+U+V, Q+V, f)
	h = s
	goto b
w:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = R + f
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q) < uint32(aG) {
		s = q
		T = p
		U = R
		goto y
	}
	r = q
	goto x
j:
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = X + g
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) < uint32(aK) {
		w = u
		Z = t
		aa = X
		goto l
	}
	v = u
	goto k
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x != 0 {
		goto z
	}
	z = i
A:
	m.StepsLeft = c - 1
	aR = Fn4905(m, b+24, z, 0)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ae
	ag = aT
	A = z
B:
	if i == 0 {
		k = A
		goto c
	}
	ah = 16
	base.MemoryCopy(m, af+ag+ah, ac+ah, i)
	k = A
	goto c
z:
	ad = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ad + i
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(y) < uint32(aQ) {
		af = x
		ag = ad
		A = y
		goto B
	}
	z = y
	goto A
o:
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aj + j
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(C) < uint32(aU) {
		al = B
		am = aj
		E = C
		goto q
	}
	D = C
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = ap + l
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(G) < uint32(a0) {
		ar = F
		as = ap
		I = G
		goto t
	}
	H = G
	goto s
u:
	at = 16
	base.MemoryCopy(m, ar+as+at, ao+at, l)
	goto v
}
func Fn6041(m *base.Module, l0 int32, l1 int32) {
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
	ab = Fn698(m, aa, 8519178, c)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	aK = Fn707(m, l1, aJ)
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
	aO = *(*int32)(unsafe.Add(a, _consts[156]))
	X = 0
	m.StepsLeft = b - 1
	aP = Fn519(m, aO, X, 8503348, X)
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
	am = Fn6034(m, c+16, E)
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
	aj = *(*int32)(unsafe.Add(a, _consts[156]))
	D = 0
	m.StepsLeft = b - 1
	ak = Fn519(m, aj, D, 8412497, D)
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
	ay = Fn6034(m, c+16, o)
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
func Fn6132(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, c, aU, aV, aW, Z, F, G, aX, aa, ab, H, aY, aZ, ac, q int32
	var a0, ad, ae, af, ag, a1, ah, s, ai, a2, a3, a4, a5, a6, e, k int32
	var I, a7, a8, a9, aj, ak, ba, l, J, d, bb, al, bc, f, g, t int32
	var bd, am, u, K, v, be, an, w, L, x, bf, N, y, O, z, bg int32
	var ao, ap, i, j, r, bh, A, P, bi, aq, ar, as, at, Q, au, R int32
	var n, o, B, av, bj, aw, ax, C, bk, ay, S, az, bl, bm, bn, bo int32
	var T, bp, aA, bq, h, aB, br, bs, bt, bu, bv, bw, p, bx, by, aC int32
	var bz, bA, aD, bB, bC, bD, bE, bF, aE, aF, bG, bH, U, V, bI, aG int32
	var W, aH, D, E, bJ, aI, bK, bL, aJ, X, aK, Y, aL, aM, bM, aN int32
	var bN, aO, bO, aP, aQ, aR, bP, aS, bQ int32
	_ = bG
	aT = m.G0
	c = aT - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	m.StepsLeft = b - 1
	aV = Fn698(m, aU, 8578503, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != 0 {
		G = Z
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if F != 0 {
		G = F
		goto g
	}
	aa = 9
	ab = 8445469
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if aY == 92 {
		goto o
	}
	m.StepsLeft = b - 1
	a5 = Fn4626(m, H, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = a5
p:
	k = ab
	I = aa
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a7 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a8 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = 44
	m.StepsLeft = b - 1
	ak = Fn6385(m, k, aj)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ba == aj {
		goto r
	}
	l = 0
s:
	if l != 0 {
		goto t
	}
	J = I
u:
	m.StepsLeft = b - 1
	d = Fn4399(m, e+16, a9, k, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = d + 16
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = al
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = al + bc - f
	t = 0
	if base.B2i32(f&3 == t)|base.B2i32(g == t) == t {
		goto w
	}
	i = f
	j = g
	r = base.B2i32(g != t)
e:
	if r == 0 {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(92 == bh)|base.B2i32(uint32(j) < 4) == 0 {
		goto x
	}
	au = i
	R = j
y:
	if R == 0 {
		goto h
	}
	n = au
	o = R
c:
	B = n
	av = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 92 == bj {
		goto A
	}
	aw = 1
	ax = av - aw
	if ax != 0 {
		B = B + aw
		av = ax
		goto z
	}
h:
	C = 0
B:
	if C != 0 {
		goto C
	}
	ay = 40
	S = c + ay
	az = 0
	base.MemoryFill(m, S, az, ay)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bl&64 == az {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = d
	m.StepsLeft = b - 1
	bn = Fn6152(m, S, 129)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if T != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA&64 == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	h = d
	aB = aA
I:
	if aB&64 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	m.StepsLeft = b - 1
	bs = Fn4436(m, 11295540, h, c+80)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto L
	}
	p = 0
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bx&64 != 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = by - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bA = *(*int32)(unsafe.Add(a, _consts[158]))
	aD = c + 24
	m.StepsLeft = b - 1
	Fn3195(m, p, aD)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = bA
	m.StepsLeft = b - 1
	Fn157(m, p)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, p)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, aD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[159]))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF == 0 {
		goto N
	}
	U = aF
O:
	V = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(V+(bI|U)<<2)))
	if aG == -1 {
		goto k
	}
	W = aG + V
	aH = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aH == e {
		Y = W
		goto l
	}
	D = W
	E = aH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(bJ != U) != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aI != bK {
		goto m
	}
	m.StepsLeft = b - 1
	bL = Fn6380(m, E+16, e+16, aI)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		Y = D
		goto l
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aJ == -1 {
		goto k
	}
	X = aJ + V
	aK = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aK != e {
		D = X
		E = aK
		goto P
	}
	Y = X
l:
	aL = Y
Q:
	aM = base.B2i32(aL != 0)
R:
	m.StepsLeft = b - 1
	Fn545(m, c+40)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aN&64 != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = bN - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto f
	}
	if aN&128 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	if aM != 0 {
		goto d
	}
	if l != 0 {
		goto T
	}
	aP = 0
U:
	if l != 0 {
		goto V
	}
	aQ = 0
W:
	k = aP
	I = aQ
	goto q
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	aX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aa = aX
	ab = G + 16
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ac = aZ - 1
	m.StepsLeft = b - 1
	q = Fn4873(m, ac&-8+24)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ae = q + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = af + 17
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = a1 - 1
	s = ad
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = ag + s
	if !(uint32(ai) < uint32(ag+ah)) {
		a4 = 0
		*(*uint8)(unsafe.Add(a, uint32(ae+ah))) = uint8(a4)
		e = q
		goto p
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+s))) = uint8(a3)
	s = s + 1
	goto X
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR&64 != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = bP - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto b
	}
	if aR&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
d:
	goto Y
r:
	l = ak
	goto s
t:
	J = l - k
	goto u
w:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bd == 92 {
		goto aa
	}
	am = 1
	u = g - am
	K = 0
	v = f + am
	if base.B2i32(v&3 == K)|base.B2i32(u == K) != 0 {
		i = v
		j = u
		r = base.B2i32(u != K)
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if be == 92 {
		n = v
		o = u
		goto c
	}
	an = 2
	w = g - an
	L = 0
	x = f + an
	if base.B2i32(x&3 == L)|base.B2i32(w == L) != 0 {
		i = x
		j = w
		r = base.B2i32(w != L)
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 92 {
		n = x
		o = w
		goto c
	}
	N = 3
	y = g - N
	O = 0
	z = f + N
	if base.B2i32(z&N == O)|base.B2i32(y == O) != 0 {
		i = z
		j = y
		r = base.B2i32(y != O)
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bg == 92 {
		n = z
		o = y
		goto c
	}
	ao = 4
	ap = g - ao
	i = f + ao
	j = ap
	r = base.B2i32(ap != 0)
	goto e
aa:
	n = f
	o = g
	goto c
x:
	A = i
	P = j
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	aq = bi ^ 1549556828
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		n = A
		o = P
		goto c
	}
	as = 4
	at = A + as
	Q = P - as
	if 3 < uint32(Q) {
		A = at
		P = Q
		goto ab
	}
	au = at
	R = Q
	goto y
A:
	C = B
	goto B
C:
	bk = 47
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bk)
	f = C
	goto v
D:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
	goto E
i:
	aM = 0
	goto R
F:
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	h = T
	aB = bp
	goto I
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
	goto H
J:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = br + 1
	goto K
L:
	bu = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c+40, 8)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	p = bv
	goto M
N:
	m.StepsLeft = b - 1
	bG = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = bH
	goto O
k:
	aL = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
T:
	aP = l + 1
	goto U
V:
	aQ = I + (J ^ -1)
	goto W
Z:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn6275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, c, bh, bi, e, al, bj, bk, am, bl, bm, an, bn, bo, ao, bp int32
	var bq, ap, br, aq, bs, ar, as, bt, bu, bv, at, bw, bx, by, bz, bA int32
	var bB, bC, bD, D, n, bE, bF, g, E, bG, F, G, au, bH, av, aw int32
	var ax, H, I, bI, J, ay, K, L, az, bJ, r, N, aA, aB, o, h int32
	var O, p, bK, bL, i, P, bM, Q, R, aC, bN, aD, aE, aF, S, T int32
	var bO, U, aG, V, W, aH, bP, j, bQ, aI, aJ, X, Y, aK, aL, aM int32
	var s, Z, aa, bR, aN, d, bS, t, bT, u, bU, v, bV, ab, k, aO int32
	var aP, aQ, aR, ac, aS, aT, aU, ad, aV, aW, bW, q, aX, bX, aY, aZ int32
	var ae, a0, a1, af, a2, a3, a4, ag, a5, f, l, w, a6, a7, a8, ah int32
	var a9, ba, ai, x, bb, aj, y, z, ak, bc, bd, be, bf, bY, bZ, b0 int32
	var b1, b2, b3, A int32
	var b4, b5, B, C int64
	_, _, _, _, _ = bw, bB, bE, bK, bQ
	bg = m.G0
	c = bg - 208
	m.G0 = c
	switch l0 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 5
	A = 0
e:
	m.G0 = c + 208
	m.StepsLeft = b
	return A
g:
	*(*int32)(unsafe.Add(a, _consts[45])) = 51
	A = 0
	goto e
n:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	m.StepsLeft = b - 1
	b2 = Fn6362(m, l2, l3, 8516274, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto h
	}
	if uint32(b2) < uint32(l3) {
		A = l2
		goto e
	}
	goto g
o:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	e = 8
	al = bh | bi<<(uint(e)%32)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	am = bj | bk<<(uint(e)%32)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	an = bl | bm<<(uint(e)%32)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ao = bn | bo<<(uint(e)%32)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ap = bp | bq<<(uint(e)%32)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aq = l1 + e
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ar = br | bs<<(uint(e)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(b4|(b5^4294901760) == 0) == 0 {
		goto p
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bA
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bz
	*(*int32)(unsafe.Add(a, uint32(c+44))) = by
	*(*int32)(unsafe.Add(a, uint32(c+40))) = as
	*(*int32)(unsafe.Add(a, uint32(c+36))) = al
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	m.StepsLeft = b - 1
	bB = Fn6362(m, c+96, 100, 8516256, c+16)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto h
	}
q:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if bD == 0 {
		goto f
	}
	D = 2
	n = c + 96
	bE = 8563597
	bF = m.G0
	g = bF - 32
	B = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	E = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if E == 0 {
		goto r
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if bG != 0 {
		goto s
	}
	L = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = L + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n+L))))
	if bJ == E {
		L = az
		goto t
	}
	r = az - 1
i:
	if r <= 2 {
		goto u
	}
	N = r
v:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	if aA == 0 {
		goto w
	}
	aB = aA
	o = D
	h = N
	O = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB&255 == 58 {
		goto y
	}
	X = h
	Y = O
z:
	aK = o + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+96+o))))
	if aL != 0 {
		aB = aL
		o = aK
		h = X
		O = Y
		goto x
	}
	aM = aK
	s = X
	Z = Y
A:
	if s < 4 {
		goto f
	}
	aa = c + 96 + Z
	bR = 14906
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bR)
	aN = aM - (s + Z)
	if aN == 0 {
		goto f
	}
	base.MemoryCopy(m, aa+2, aa+s, aN)
f:
	d = c + 96
	if d&3 == 0 {
		k = d
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bS == 0 {
		goto B
	}
	t = c + 97
	if t&3 == 0 {
		k = t
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bT == 0 {
		q = t
		goto c
	}
	u = c + 98
	if u&3 == 0 {
		k = u
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bU == 0 {
		q = u
		goto c
	}
	v = c + 99
	if v&3 == 0 {
		k = v
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bV == 0 {
		q = v
		goto c
	}
	ab = c + 100
	if ab&3 != 0 {
		q = ab
		goto c
	}
	k = ab
b:
	aO = k - 5
	aP = k - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 4
	aR = aO + aQ
	ac = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = ac
		goto C
	}
	aU = aR
	ad = ac
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	aW = aU + aV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bW != 0 {
		aU = aW
		ad = ad + aV
		goto D
	}
	q = aW
c:
	aX = q - d
E:
	if uint32(l3) <= uint32(aX) {
		goto g
	}
	if (d^l2)&3 != 0 {
		goto F
	}
	if d&3 == 0 {
		f = d
		l = l2
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aY)
	if aY == 0 {
		goto a
	}
	aZ = l2 + 1
	ae = c + 97
	if ae&3 == 0 {
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a0)
	if a0 == 0 {
		goto a
	}
	a1 = l2 + 2
	af = c + 98
	if af&3 == 0 {
		goto H
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a2)
	if a2 == 0 {
		goto a
	}
	a3 = 3
	a4 = l2 + a3
	ag = c + 99
	if ag&a3 == 0 {
		goto I
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	if a5 == 0 {
		goto a
	}
	f = c + 100
	l = l2 + 4
d:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = -2139062144
	if (16843008-w|w)&a6 != a6 {
		aj = f
		y = w
		z = l
		goto j
	}
	a7 = f
	a8 = w
	ah = l
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8
	a9 = 4
	ba = ah + a9
	ai = a7 + a9
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	bb = -2139062144
	if (16843008-x|x)&bb == bb {
		a7 = ai
		a8 = x
		ah = ba
		goto J
	}
	aj = ai
	y = x
	z = ba
j:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(y)
	if y&255 == 0 {
		goto a
	}
	ak = aj + 1
	bc = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 1
	be = bc + bd
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bf)
	if bf != 0 {
		ak = ak + bd
		bc = be
		goto K
	}
a:
	A = l2
	goto e
p:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(c+84))) = al
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ar
	at = 8
	*(*int32)(unsafe.Add(a, uint32(c+88))) = bv | as<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(c+92))) = bt | bu<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	m.StepsLeft = b - 1
	bw = Fn6362(m, c+96, 100, 8395464, c - -64)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		goto q
	}
h:
	m.StepsLeft = b
	return 0
r:
	r = 0
	goto i
s:
	F = 8563598
	G = E
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = g + int32(uint32(G)>>3)&28
	bH = *(*int32)(unsafe.Add(a, uint32(au)))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(au))) = int32(int64(bH) | int64(av<<(uint(G)%32)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aw != 0 {
		F = F + av
		G = aw
		goto L
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax == 0 {
		K = n
		goto k
	}
	H = n
	I = ax
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(I)>>3)&28)))
	if int32(uint32(bI)>>(uint(I)%32))&1 == 0 {
		K = H
		goto k
	}
	J = H + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ay != 0 {
		H = J
		I = ay
		goto M
	}
	K = J
k:
	r = K - n
	goto i
u:
	N = D
	goto v
w:
	aM = D
	s = N
	Z = 0
	goto A
y:
	p = o + c + 95
	bK = 8563597
	bL = m.G0
	i = bL - 32
	C = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(i))) = C
	P = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if P == 0 {
		goto N
	}
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if bM != 0 {
		goto O
	}
	W = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = W + 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(p+W))))
	if bP == P {
		W = aH
		goto P
	}
	j = aH - 1
l:
	bQ = base.B2i32(h < j)
	if h < j {
		goto Q
	}
	aI = h
R:
	if h < j {
		goto S
	}
	aJ = O
T:
	X = aI
	Y = aJ
	goto z
N:
	j = 0
	goto l
O:
	Q = 8563598
	R = P
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = i + int32(uint32(R)>>3)&28
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = int32(int64(bN) | int64(aD<<(uint(R)%32)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aE != 0 {
		Q = Q + aD
		R = aE
		goto U
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aF == 0 {
		V = p
		goto m
	}
	S = p
	T = aF
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(T)>>3)&28)))
	if int32(uint32(bO)>>(uint(T)%32))&1 == 0 {
		V = S
		goto m
	}
	U = S + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG != 0 {
		S = U
		T = aG
		goto V
	}
	V = U
m:
	j = V - p
	goto l
Q:
	aI = j
	goto R
S:
	aJ = o - 1
	goto T
B:
	aX = 0
	goto E
F:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = d
	y = bX
	z = l2
	goto j
G:
	f = ae
	l = aZ
	goto d
H:
	f = af
	l = a1
	goto d
I:
	f = ag
	l = a4
	goto d
}
func Fn6304(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = 8537084
	r = 0
	m.StepsLeft = b - 1
	Fn6246(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn6385(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q == am {
		goto m
	}
	C = am - q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[163]))))
	if ba != 0 {
		h = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[164]))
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
	bb = Fn6395(m, q, E, C)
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
	i = l0*12 + 10456096
	t = 0
	m.StepsLeft = b - 1
	Fn6246(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn6385(m, i, 61)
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
	H = *(*int32)(unsafe.Add(a, _consts[164]))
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
	be = Fn6395(m, i, I, G)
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
	ax = 8559520
	v = 8538702
	w = 0
	m.StepsLeft = b - 1
	Fn6246(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ay = Fn6385(m, v, 61)
	a = m.M
	b = m.StepsLeft
	if v == ay {
		goto A
	}
	K = ay - v
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[165]))))
	if bg != 0 {
		k = w
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[164]))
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
	bh = Fn6395(m, v, N, K)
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
	aZ = 8559520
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if base.B2i32(R == 0)|base.B2i32(R != a0) != 0 {
		V = R
		W = a0
		goto j
	}
	S = e + 1
	T = 8559521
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
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if base.B2i32(X == 0)|base.B2i32(X != a2) != 0 {
		ab = X
		ac = a2
		goto k
	}
	Y = e + 1
	Z = 8523472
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
	a4 = *(*int32)(unsafe.Add(a, _consts[168]))
	if a4 != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	f = Fn6404(m, 36)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto R
	}
S:
	if l0|f != 0 {
		goto T
	}
	a9 = 10455620
U:
	ak = a9
	goto f
K:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if bl == 46 {
		ak = 10455620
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
	bp = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	a8 = f + 8
	if n != 0 {
		goto X
	}
Y:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+n))) = uint8(bm)
	bn = 28076764
	bo = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	*(*int32)(unsafe.Add(a, _consts[168])) = f
	goto S
X:
	base.MemoryCopy(m, a8, e, n)
	goto Y
T:
	a9 = f
	goto U
}
func Fn6321(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, t, Q, R, S, T, U, V, W, aQ, aR, u, d, e, v, X int64
	var w, Y, x, Z, y, aa, ab, aS, aT, ac, aU, ad, z, ae, aV, i int64
	var af, ag, ah, ai, aj, j, A, B, C, ak, aW, aX, al, D, am, o int64
	var E, F, an, ao, aY, aZ, G, p, H, ap, aq, ar, I, J, K, a0 int64
	var a1, g, h int64
	var a2, b, as, at, au, av, k, aw, ax, ay, az, L, aA, aB, aC, aD int32
	var aE, N, l, aF, aG, aH, aI, aJ, O, n, aK, q, r, aL, aM, P int32
	var aN, aO, s, aP int32
	f = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	t = l4 & 9223372036854775807
	Q = 9223090561878065152
	if t == Q {
		goto i
	}
	as = base.B2i32(uint64(Q) < uint64(t))
j:
	if as != 0 {
		av = 1
		goto k
	}
	if l3|f|(t|0) == 0 {
		goto l
	}
	if 0 <= l4&f {
		goto m
	}
	if l4 == f {
		goto n
	}
	au = base.B2i32(f < l4)
o:
	if au != 0 {
		goto p
	}
	av = base.B2i32(l3^f|(l4^f) != 0)
k:
	k = av
b:
	if k == 0 {
		goto e
	}
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto q
	}
	aw = base.B2i32(uint64(S) < uint64(R))
r:
	T = l4 & 9223372036854775807
	U = 9223090561878065152
	if T == U {
		goto s
	}
	ax = base.B2i32(uint64(U) < uint64(T))
t:
	if aw|ax != 0 {
		goto e
	}
	ay = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	az = 32767
	L = ay & az
	if L != az {
		goto u
	}
e:
	m.StepsLeft = a - 1
	Fn6417(m, b+16, l1, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	V = *(*int64)(unsafe.Add(c, uint32(b)+16))
	W = *(*int64)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn6413(m, b, V, W, V, W)
	c = m.M
	a = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(c, uint32(b)+8))
	aR = *(*int64)(unsafe.Add(c, uint32(b)))
	g = aQ
	h = aR
a:
	*(*int64)(unsafe.Add(c, uint32(l0))) = h
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = g
	m.G0 = b + 128
	m.StepsLeft = a
	return
u:
	u = 9223372036854775807
	d = l2 & u
	e = l4 & u
	aA = 1
	v = d & u
	X = 9223090561878065152
	if v == X {
		goto v
	}
	aB = base.B2i32(uint64(X) < uint64(v))
w:
	if aB != 0 {
		N = aA
		goto f
	}
	w = e & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto x
	}
	aC = base.B2i32(uint64(Y) < uint64(w))
y:
	if aC != 0 {
		N = aA
		goto f
	}
	if l1|l3|(v|w) == 0 {
		goto z
	}
	if 0 <= d&e {
		goto A
	}
	if d == e {
		goto B
	}
	aE = base.B2i32(e < d)
C:
	if aE != 0 {
		goto D
	}
	N = base.B2i32(l1^l3|(d^e) != 0)
f:
	l = N
c:
	if l <= 0 {
		goto E
	}
	aK = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if L != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn6417(m, b+96, l1, d, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ac = *(*int64)(unsafe.Add(c, uint32(b)+104))
	aU = *(*int64)(unsafe.Add(c, uint32(b)+96))
	q = base.I32_wrap_i64(int64(uint64(ac)>>48)) - 120
	ad = ac
	z = aU
G:
	if aK == 0 {
		goto H
	}
	i = l3
	r = aK
	af = e
I:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if r < q {
		goto J
	}
	o = z
	P = q
	E = aj
K:
	F = E - ai - base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(i)))
	if F < 0 {
		goto L
	}
	an = o - i
	if F|an != 0 {
		G = an
		p = F
		goto g
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn6417(m, b+48, l1, l2, ao, ao)
	c = m.M
	a = m.StepsLeft
	aY = *(*int64)(unsafe.Add(c, uint32(b)+56))
	aZ = *(*int64)(unsafe.Add(c, uint32(b)+48))
	g = aY
	h = aZ
	goto a
i:
	as = base.B2i32(l3 != f)
	goto j
l:
	k = 0
	goto b
m:
	if l4 == f {
		goto M
	}
	at = base.B2i32(l4 < f)
N:
	if at != 0 {
		goto O
	}
	k = base.B2i32(l3^f|(l4^f) != 0)
	goto b
M:
	at = base.B2i32(uint64(l3) < uint64(f))
	goto N
O:
	k = -1
	goto b
n:
	au = base.B2i32(uint64(f) < uint64(l3))
	goto o
p:
	k = -1
	goto b
q:
	aw = base.B2i32(l3 != 0)
	goto r
s:
	ax = base.B2i32(l3 != 0)
	goto t
v:
	aB = base.B2i32(l1 != 0)
	goto w
x:
	aC = base.B2i32(l3 != 0)
	goto y
z:
	l = 0
	goto c
A:
	if d == e {
		goto P
	}
	aD = base.B2i32(d < e)
Q:
	if aD != 0 {
		goto R
	}
	l = base.B2i32(l1^l3|(d^e) != 0)
	goto c
P:
	aD = base.B2i32(uint64(l1) < uint64(l3))
	goto Q
R:
	l = -1
	goto c
B:
	aE = base.B2i32(uint64(l3) < uint64(l1))
	goto C
D:
	l = -1
	goto c
E:
	aF = 1
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto S
	}
	aG = base.B2i32(uint64(Z) < uint64(x))
T:
	if aG != 0 {
		O = aF
		goto h
	}
	y = e & 9223372036854775807
	aa = 9223090561878065152
	if y == aa {
		goto U
	}
	aH = base.B2i32(uint64(aa) < uint64(y))
V:
	if aH != 0 {
		O = aF
		goto h
	}
	if l1|l3|(x|y) == 0 {
		goto W
	}
	if 0 <= d&e {
		goto X
	}
	if d == e {
		goto Y
	}
	aJ = base.B2i32(e < d)
Z:
	if aJ != 0 {
		goto aa
	}
	O = base.B2i32(l1^l3|(d^e) != 0)
h:
	n = O
d:
	if n != 0 {
		goto ab
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn6417(m, b+112, l1, l2, ab, ab)
	c = m.M
	a = m.StepsLeft
	aS = *(*int64)(unsafe.Add(c, uint32(b)+120))
	aT = *(*int64)(unsafe.Add(c, uint32(b)+112))
	g = aS
	h = aT
	goto a
S:
	aG = base.B2i32(l1 != 0)
	goto T
U:
	aH = base.B2i32(l3 != 0)
	goto V
W:
	n = 0
	goto d
X:
	if d == e {
		goto ac
	}
	aI = base.B2i32(d < e)
ad:
	if aI != 0 {
		goto ae
	}
	n = base.B2i32(l1^l3|(d^e) != 0)
	goto d
ac:
	aI = base.B2i32(uint64(l1) < uint64(l3))
	goto ad
ae:
	n = -1
	goto d
Y:
	aJ = base.B2i32(uint64(l3) < uint64(l1))
	goto Z
aa:
	n = -1
	goto d
ab:
	g = l2
	h = l1
	goto a
F:
	q = L
	ad = d
	z = l1
	goto G
H:
	m.StepsLeft = a - 1
	Fn6417(m, b+80, l3, e, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ae = *(*int64)(unsafe.Add(c, uint32(b)+88))
	aV = *(*int64)(unsafe.Add(c, uint32(b)+80))
	i = aV
	r = base.I32_wrap_i64(int64(uint64(ae)>>48)) - 120
	af = ae
	goto I
J:
	j = z
	aL = q
	A = aj
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A - ai - base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i)))
	if 0 <= B {
		goto ag
	}
	al = j
	D = A<<1 | int64(uint64(j)>>63)
ah:
	am = al << 1
	aM = aL - 1
	if r < aM {
		j = am
		aL = aM
		A = D
		goto af
	}
	o = am
	P = r
	E = D
	goto K
ag:
	C = j - i
	if B|C != 0 {
		al = C
		D = B<<1 | int64(uint64(C)>>63)
		goto ah
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn6417(m, b+32, l1, l2, ak, ak)
	c = m.M
	a = m.StepsLeft
	aW = *(*int64)(unsafe.Add(c, uint32(b)+40))
	aX = *(*int64)(unsafe.Add(c, uint32(b)+32))
	g = aW
	h = aX
	goto a
g:
	if uint64(p) <= 281474976710655 {
		goto ai
	}
	J = G
	s = P
	K = p
aj:
	aP = ay & 32768
	if s <= 0 {
		goto ak
	}
	g = K&281474976710655 | base.I64_extend_i32_u(s|aP)<<48
	h = J
	goto a
L:
	G = o
	p = E
	goto g
ai:
	H = G
	aN = P
	ap = p
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = aN - 1
	aq = 1
	ar = H << (uint(aq) % 64)
	I = int64(uint64(H)>>63) | ap<<(uint(aq)%64)
	if uint64(I) < 281474976710656 {
		H = ar
		aN = aO
		ap = I
		goto al
	}
	J = ar
	s = aO
	K = I
	goto aj
ak:
	m.StepsLeft = a - 1
	Fn6417(m, b - -64, J, K&281474976710655|base.I64_extend_i32_u(s+120|aP)<<48, 0, 4577627546245398528)
	c = m.M
	a = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(c, uint32(b)+72))
	a1 = *(*int64)(unsafe.Add(c, uint32(b)+64))
	g = a0
	h = a1
	goto a
}
