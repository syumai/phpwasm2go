package p104

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p98"
	"math"
	"unsafe"
)

func Fn1367(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, D, f, l, n, E, o, p, j, q, r, s, F, t, u, v int32
	var w, G, H, d, e, I, J, h, K, L, c, N, O, P, Q, R int32
	var S, T, U, x, y, z, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var A, af, g, ag, ah, B, ai, k, aj, C, ak int32
	var al, am int64
	_ = Y
	i = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 1 {
		d = i
		goto c
	}
	j = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 6 {
		goto e
	}
	if q == 1 {
		d = i
		goto c
	}
	r = 2
	m.StepsLeft = b - 1
	s = Fn9631(m, j, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto c
	}
	t = 9
	u = j
	v = r
	w = 5
f:
	m.StepsLeft = b - 1
	Fn9614(m, t, v, 0, w, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	e = p - 83312
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+128)))
	*(*uint16)(unsafe.Add(a, uint32(p-83304))) = uint16(base.B2i32(J != 1))
	m.StepsLeft = b - 1
	h = Fn1327(m, e, l0+48)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	c = Fn1405(m, L, 8902268, 4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(h)
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+128)))
	m.StepsLeft = b - 1
	Fn1424(m, c)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn1424(m, c)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	x = 43
	if d != 0 {
		goto j
	}
	y = x
k:
	if Q == 1 {
		goto l
	}
	z = y
m:
	m.StepsLeft = b - 1
	V = Fn488(m, e, h, R, S+(T-U), z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn595(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+128)))
	if ad != 1 {
		goto o
	}
	am = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(f))) = am
	if d != 0 {
		goto p
	}
	A = 858
q:
	m.StepsLeft = b - 1
	Fn1110(m, e, h, A, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ag != 10 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if C&65280 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	d = H
	goto c
d:
	n = 1
	m.StepsLeft = b - 1
	Fn9613(m, n, 2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		o = 0
		t = n
		u = o
		v = i
		w = o
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	m.StepsLeft = b - 1
	Fn1408(m, c, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	y = 36
	goto k
l:
	z = x
	goto m
n:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Y = Fn10158(m, X, 8733215, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn595(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	al = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = al
	m.StepsLeft = b - 1
	Fn515(m, l0, l1, e, f+8)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
p:
	A = 843
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if B&65280 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	goto b
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aM, i, aN, U, V, q, aO, aP, W, r, d, aQ, aR, c, X int32
	var Y, aS, f, Z, aa, ab, aT, ac, ad, ae, aU, aV, s, t, af, ag int32
	var aW, ah, aX, ai, aY, j, k, aj, aZ, a0, a1, ak, al, am, a2, an int32
	var ao, a3, a4, u, v, ap, aq, a5, a6, ar, a7, l, n, a8, e, as int32
	var o, at, w, x, y, z, a9, ba, au, av, A, aw, ax, B, C, D int32
	var E, bb, bc, ay, az, F, bd, p, aA, aB, G, H, I, J, be, bf int32
	var aC, aD, K, bg, bh, aE, aF, aG, L, N, O, P, bi, bj, aH, aI int32
	var Q, bk, R, bl, bm, S, aJ, bn, bo, bp, aK, aL, bq, g int32
	var T int64
	h = 0
	aM = m.G0
	i = aM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	if l1 == h {
		g = h
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aN == 7 {
		goto s
	}
	m.StepsLeft = b - 1
	bo = Fn1493(m, l1, i+12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aK <= 0 {
		goto i
	}
	if l2 == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	g = h
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
j:
	g = -1
	goto b
s:
	U = l0 + 12
	V = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	W = 0
	r = aO
	d = aP
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto w
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aQ&4 != 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = aR
	X = d + 24
y:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y == 0 {
		goto a
	}
	if Y == 10 {
		goto z
	}
	f = d
A:
	if c == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 2 {
		s = Z
		goto l
	}
	aa = c + 16
	ab = 2
	m.StepsLeft = b - 1
	aT = Fn11893(m, aa, ab, 8844369, ab)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto B
	}
	ac = 2
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != ac {
		s = ad
		goto l
	}
	ae = 2
	m.StepsLeft = b - 1
	aU = Fn11893(m, aa, ae, 8843621, ae)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		j = ac
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = aV
l:
	t = 0
	if s != 4 {
		k = t
		goto e
	}
	af = c + 16
	ag = 4
	m.StepsLeft = b - 1
	aW = Fn11893(m, af, ag, 8854594, ag)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto C
	}
	ah = 4
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX != ah {
		k = t
		goto e
	}
	ai = 4
	m.StepsLeft = b - 1
	aY = Fn11893(m, af, ai, 8854589, ai)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		k = t
		goto e
	}
	j = ah
d:
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	k = 1
e:
	if k != 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak != 4 {
		u = ak
		goto m
	}
	al = c + 16
	am = 4
	m.StepsLeft = b - 1
	a2 = Fn11893(m, al, am, 8878633, am)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		l = 1
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != 4 {
		u = an
		goto m
	}
	ao = 4
	m.StepsLeft = b - 1
	a3 = Fn11893(m, al, ao, 8910542, ao)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		l = 2
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = a4
m:
	v = 0
	if u != 5 {
		n = v
		goto g
	}
	ap = c + 16
	aq = 5
	m.StepsLeft = b - 1
	a5 = Fn11893(m, ap, aq, 8878638, aq)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		l = 3
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a6 != 5 {
		n = v
		goto g
	}
	ar = 5
	m.StepsLeft = b - 1
	a7 = Fn11893(m, ap, ar, 8910568, ar)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		n = v
		goto g
	}
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l
	n = 1
g:
	if n == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
a:
	W = c
	r = r - 1
	d = X
	goto v
h:
	aJ = 0
	m.StepsLeft = b - 1
	Fn9113(m, aJ, 2, S, aJ)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	goto j
w:
	R = 0
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if bl == R {
		g = R
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bm != 1 {
		g = R
		goto b
	}
	S = 8583866
	goto h
x:
	c = W
	X = d + 16
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aS + 8
	goto A
k:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a8 != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if as != 2 {
		p = as
		goto n
	}
	o = e + 16
	at = 8843708
	if o == at {
		goto E
	}
	w = o
	x = at
	y = 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto G
	}
	z = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[2]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[2]))))
	if au == av {
		w = w + z
		x = x + z
		y = y - z
		goto F
	}
	A = au - av
o:
	if A == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != 2 {
		p = aw
		goto n
	}
	ax = 8843474
	if o == ax {
		goto I
	}
	B = o
	C = ax
	D = 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto K
	}
	E = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[2]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[2]))))
	if ay == az {
		B = B + E
		C = C + E
		D = D - E
		goto J
	}
	F = ay - az
p:
	if F == 0 {
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = bd
n:
	if p == 3 {
		goto M
	}
	aE = p
N:
	if aE != 7 {
		goto a
	}
	aF = e + 16
	aG = 8889625
	if aF == aG {
		goto O
	}
	L = aF
	N = aG
	O = 7
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto Q
	}
	P = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[2]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[2]))))
	if aH == aI {
		L = L + P
		N = N + P
		O = O - P
		goto P
	}
	Q = aH - aI
q:
	if Q != 0 {
		goto a
	}
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bk)
	goto a
B:
	j = 1
	goto d
C:
	j = 3
	goto d
D:
	aj = 9020281
	m.StepsLeft = b - 1
	aZ = Fn1493(m, f, U)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ != 0 {
		S = aj
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 0 < a1 {
		goto a
	}
	S = aj
	goto h
c:
	m.StepsLeft = b
	return 0
E:
	A = 0
	goto o
G:
	A = 0
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
I:
	F = 0
	goto p
K:
	F = 0
	goto p
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
M:
	aA = e + 16
	aB = 8853955
	if aA == aB {
		goto R
	}
	G = aA
	H = aB
	I = 3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto T
	}
	J = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[2]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[2]))))
	if aC == aD {
		G = G + J
		H = H + J
		I = I - J
		goto S
	}
	K = aC - aD
r:
	if K == 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = bh
	goto N
R:
	K = 0
	goto r
T:
	K = 0
	goto r
U:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bg)
	goto a
O:
	Q = 0
	goto q
Q:
	Q = 0
	goto q
i:
	aL = 0
	m.StepsLeft = b - 1
	Fn9113(m, aL, 2, 9020281, aL)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto u
}
func Fn2090(m *base.Module, l0 int32) {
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
		R = 10715008
		goto d
	}
	bI = base.I64_rem_s(k, int64(100))
	if base.B2i32(bI == 0) == 0 {
		R = 10714944
		goto d
	}
	bJ = base.I64_rem_s(k, int64(400))
	if bJ == 0 {
		goto L
	}
	aP = 10715008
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
	aS = 10715008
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
	aP = 10714944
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
		aS = 10714944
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
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[3]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8+10768752+c&127<<1))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y*12)+uint32(_consts[4])))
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
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if o < C {
		goto i
	}
	p = o
j:
	j = o
	q = 10724464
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
	ac = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[6])))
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
func Fn2467(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, c, H, n, o, I, i, J, p, q, K, L, j, r, s int32
	var t, u, v, w, x, N, e, O, P, y, Q, d, R, f, S, z int32
	var T, U, V, W, g, X, A, Y, Z, aa, ab, ac, B, ad, C, k int32
	var ae, l, af int32
	var D, E, ag, F int64
	h = 0
	D = 0
	G = m.G0
	c = G - 80
	m.G0 = c
	base.MemoryFill(m, c+32, h, int32(48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	n = 1
	if H != n {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 1 {
		goto h
	}
	q = l0 + 48
	m.StepsLeft = b - 1
	K = Fn9649(m, q, c+32, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto i
	}
	r = 9
j:
	if j != 0 {
		goto k
	}
	s = 13
l:
	t = 1
	u = q
	v = r
	w = j
	x = s
m:
	m.StepsLeft = b - 1
	Fn9614(m, v, t, w, x, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if O == 0 {
		goto n
	}
	d = e - 56
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	if base.I32_wrap_i64(F) == 75658968 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if k != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(e-40)))
	if l == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
g:
	o = 1
	m.StepsLeft = b - 1
	Fn9613(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = 0
		t = i
		u = i
		v = n
		w = h
		x = i
		goto m
	}
a:
	m.StepsLeft = b
	return
h:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	goto d
i:
	r = 11
	goto j
k:
	s = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn9650(m, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn12111(m, y, 8787561, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
o:
	f = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	z = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn9650(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e-40)))
	if g == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Z&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11380(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	goto p
u:
	m.StepsLeft = b - 1
	Fn11808(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn11808(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	B = Fn9559(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, B, C, int32(156))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
	goto t
}
func Fn2512(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, D, E, F, G, H, k, c int32
	var l, n, I, d, J, K, L, N, O, P, f, o, Q, R, S, T int32
	var U, V, W, g, X, Y, p, Z, aa, ab, ac, ad, q, r, s, t int32
	var u, ae, af, ag, ah, e, v, ai, aj, h, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	_, _, _, _, _ = B, K, ag, ap, ar
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&1 != 0 {
		goto e
	}
	j = i
f:
	if j&2 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto h
	}
	g = 23
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	m.StepsLeft = b - 1
	X = Fn9574(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = X
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z | 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&q != 0 {
		goto j
	}
	s = 2
k:
	t = r & 8
	if t != 0 {
		goto l
	}
	u = s
m:
	m.StepsLeft = b - 1
	ae = Fn13888(m, l0, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch ae {
	case 0:
		goto n
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	ar = Fn13885(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	y = Fn13884(m, l0, w, 8, x, 9, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = A
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	B = Fn13885(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D&8 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	G = Fn13884(m, l0, E, 8, F, 9, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	m.StepsLeft = b
	return k
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(n) < uint32(c) {
		goto o
	}
	f = c
	o = l
p:
	if f != 0 {
		goto q
	}
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = S - T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = U + V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(W), float64(1.015))) + 23
	goto i
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	d = Fn9575(m, l, I+(c+n))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
		N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = N + O
		P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = P
		o = d
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn13885(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, o+Q, R, f)
	goto r
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto s
	}
	h = p
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = al + (ak - h)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = am - an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn13885(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
n:
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn13885(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	s = 3
	goto k
l:
	u = q
	goto m
s:
	if e != 0 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = aj
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, v, v+ai-e, e)
	goto v
}
func Fn2595(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn9631(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn9631(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 75559732
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn9638(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn9614(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn9613(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn2591(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn2591(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn2636(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn2650(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn2646(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8817526, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8792899, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8792899, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn10179(m, af, w, 8573744, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2596(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn9631(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn9631(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 75559732
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn9638(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn9614(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn9613(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[9])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn2591(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn2591(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn2639(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn2650(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn2646(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8817526, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8792899, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8792899, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn10179(m, af, w, 8573729, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, g, s, t, u, f, v, h, i, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, j, V, W, k, X, l, d, Y, n, o, Z, p, aa, e int32
	var ab, q, ac, ad int32
	_, _, _, _, _, _, _, _, _, _, _ = w, y, A, C, E, G, I, K, N, P, R
	r = m.G0
	c = r - 336
	m.G0 = c
	g = c + 4
	base.MemoryFill(m, g, int32(0), int32(332))
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 8575407, 5, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 10887920
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	m.StepsLeft = b - 1
	f = Fn9707(m, g, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 2189
	h = 75562672
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = h
	base.MemoryCopy(m, h, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[14])) = 2190
	*(*int32)(unsafe.Add(a, _consts[15])) = 8
	i = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = i
	m.StepsLeft = b - 1
	w = Fn10120(m, 8910314, 13, i, 1, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn10120(m, 8894666, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn10120(m, 8910759, 13, 1040, 1, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn10120(m, 8909766, 18, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn10120(m, 8902975, 22, 1024, 1, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn10120(m, 8869468, 16, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn10120(m, 8906757, 17, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn10120(m, 8910735, 23, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn10120(m, 8845913, 12, 256, 1, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn10120(m, 8912226, 14, 2048, 1, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn10120(m, 8885177, 18, 16777216, 1, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	U = Fn11433(m, T, 8693459, 11)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+336))
	k = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = 0
	m.StepsLeft = b - 1
	d = Fn9819(m, j+32, W, k, base.B2i32(X != k), l, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+376))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Z&64 != 0 {
		goto b
	}
	p = 262
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = p
	aa = *(*int32)(unsafe.Add(a, uint32(n)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	m.StepsLeft = b - 1
	e = Fn9524(m, 64)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 171798691840
		*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
		base.MemoryCopy(m, e+16, int32(8401083), int32(40))
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = e
		ac = *(*int32)(unsafe.Add(a, _consts[18]))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+112))
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
		m.G0 = c + 336
		m.StepsLeft = b
		return q
	}
a:
	m.StepsLeft = b
	return 0
b:
	p = 6
	goto c
}
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, e, f, j, v, w, x, y, g, k, z, A, B, l, C int32
	var D, E, n, F, G, H, I, J, K, L, c, N, O, P, Q, R int32
	var S, T, o, U, p, V, q, W, r, X, Y, Z, aa, s, ab, h int32
	var i, ac, t, ad int32
	var ae, af, ag, ah int64
	_, _, _ = J, S, Y
	u = m.G0
	d = u - 32
	m.G0 = d
	e = d + 20
	f = -264
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = f + 12
	if j == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if v != l1 {
		f = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y == 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch D - 6 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn11861(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
i:
	if l2&268435456 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Y = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
c:
	if l3 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aa != 7 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2&134217728 != 0 {
		goto m
	}
	if s != 2 {
		goto a
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	h = Fn11433(m, ab, 8452766, 7)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if t&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	af = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	goto f
g:
	g = -264
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = g + 12
	if k == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if z != 516 {
		g = k
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
q:
	goto h
p:
	B = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	ah = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	goto q
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(E)+16))
	F = *(*int32)(unsafe.Add(a, uint32(n)+224))
	if F != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12036(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if l2&268435456 != 0 {
		goto r
	}
	if l2&134217728 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
b:
	m.StepsLeft = b
	return
r:
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	J = Fn10179(m, I, 0, 8758063, d+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	P = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == -1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	r = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	S = Fn10179(m, R, 0, 9038529, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	p = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	if o&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
x:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	if s == 1 {
		goto n
	}
	goto a
	goto a
}
func Fn3600(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aJ, ab, aK, L, e, aL, aM, q, aN, ac, ad, N, O, ae, af int32
	var aO, aP, ag, r, ah, s, ai, aj, P, ak, aQ, d, t, aR, Q, u int32
	var aS, al, am, R, S, an, ao, aT, aU, ap, v, aq, w, ar, aV, aW int32
	var T, as, aX, at, au, av, x, y, z, A, B, aY, U, aZ, aw, c int32
	var k, a0, a1, f, C, a2, a3, V, D, a4, a5, a6, a7, E, F, G int32
	var H, ax, a8, l, ay, az, aA, aB, g, h, i, n, o, a9, ba, bb int32
	var aC, bc, aD, bd, aE, be, aF, W, X, p, aG, I, J, K, Y, Z int32
	var aH, bf, aa, bg, aI, bh int32
	j = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aJ != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aQ + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn9614(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(aZ-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = k
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if a1 != 0 {
		goto d
	}
	f = 0
	C = 5156
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a2 <= f {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if a3 != 0 {
		goto p
	}
	D = k + C
	a4 = *(*int32)(unsafe.Add(a, uint32(D+1044)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-5140)))
	E = a4
	F = a5
	G = a6
	H = a7
q:
	ax = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if a8 == ax {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn9613(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aX + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if q == e {
		d = e
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aN&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+N)))
	if aP != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aS&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, _consts[25]))
	T = aW
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+R)))
	if aU != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aV
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = Z - 16
	m.StepsLeft = b - 1
	Fn12036(m, aH)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = aI
	*(*int32)(unsafe.Add(a, uint32(Z-12))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH))) = aa
	if aI&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = 0
	if ay < l {
		goto J
	}
	az = ay
K:
	aA = -1
	aB = c + 6200
	g = aB
	h = ax
	i = aA
	n = aA
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != az {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aB))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aG = X
P:
	Y = aG
	goto i
J:
	az = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if a9 != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if h == ba {
		I = i
		J = n
		K = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aC = bb - G
	bc = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aD = bc - H
	bd = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aE = bd - F
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = be - E
	W = aC*aC + aD*aD + aE*aE + aF*aF
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aG = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
	goto I
}
func Fn3601(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, ab, aL, L, e, aM, aN, q, aO, ac, ad, N, O, ae, af int32
	var aP, aQ, ag, r, ah, s, ai, aj, P, ak, aR, d, t, aS, Q, u int32
	var aT, al, am, R, S, an, ao, aU, aV, ap, v, aq, w, ar, aW, aX int32
	var T, as, aY, at, au, av, x, y, z, A, B, aZ, U, a0, aw, c int32
	var k, a1, a2, f, C, a3, a4, V, D, ax, a5, a6, a7, a8, E, F int32
	var G, H, ay, a9, l, az, aA, aB, aC, g, h, i, n, o, ba, bb int32
	var bc, aD, bd, aE, be, aF, bf, aG, W, X, p, aH, I, J, K, Y int32
	var Z, aI, bg, aa, bh, aJ, bi int32
	j = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aR + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn9614(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(a0-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if a1 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if a2 != 0 {
		goto d
	}
	f = 0
	C = 4132
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 <= f {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if a4 != 0 {
		goto p
	}
	D = k + C
	ax = 2068
	a5 = *(*int32)(unsafe.Add(a, uint32(D+ax)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-ax)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	E = a5
	F = a6
	G = a7
	H = a8
q:
	ay = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if a9 == ay {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn9613(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aS == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aY + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if q == e {
		d = e
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+N)))
	if aQ != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aT&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
	T = aX
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+R)))
	if aV != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aW
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = Z - 32
	m.StepsLeft = b - 1
	Fn12036(m, aI)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-24))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z-28))) = bh
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	if aJ&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 0
	if az < l {
		goto J
	}
	aA = az
K:
	aB = -1
	aC = c + 6200
	g = aC
	h = ay
	i = aB
	n = aB
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != aA {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aC))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aH = X
P:
	Y = aH
	goto i
J:
	aA = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	ba = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if ba != 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if h == bb {
		I = i
		J = n
		K = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aD = bc - G
	bd = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aE = bd - H
	be = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aF = be - F
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = bf - E
	W = aD*aD + aE*aE + aF*aF + aG*aG
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aH = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
	goto I
}
func Fn3704(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ag, d, ah, G, ai, q, H, I, aj, r, ak, s, t, u, v int32
	var al, am, an, ao, ap, aq, J, c, l, j, ar, as, at, K, au, L int32
	var av, N, O, n, aw, ax, e, P, Q, ay, w, x, az, k, aA, aB int32
	var aC, R, aD, S, aE, T, U, o, aF, aG, f, V, W, aH, y, z int32
	var aI, g, h, i, X, aJ, aK, p, A, aL, aM, aN, aO int32
	var aP, aQ, Y, aR, aS, Z, aT, aU, aa, ab, ac, ad, B, C, D, ae float64
	var E, af, aV float64
	F = 0
	ag = m.G0
	d = ag - 176
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 2 {
		goto h
	}
	q = l0 + 48
	H = 9
	I = 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 7 {
		s = I
		t = H
		u = q
		v = 1
		goto g
	}
	r = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 7 {
		goto i
	}
	s = I
	t = H
	u = r
	v = 2
g:
	m.StepsLeft = b - 1
	Fn9614(m, t, v, 0, s, u)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = d + 176
	m.StepsLeft = b
	return
i:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != 6 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8478193, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
h:
	G = 2
	m.StepsLeft = b - 1
	Fn9613(m, G, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		s = F
		t = 1
		u = F
		v = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8478193, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8645895, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8645895, d+16)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
k:
	J = 0
	c = J
	l = J
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 6 {
		goto o
	}
	g = d + 32
	h = d + 128
	i = d + 80
	aT = *(*float64)(unsafe.Add(a, uint32(i)+32))
	aU = *(*float64)(unsafe.Add(a, uint32(i)+40))
	aa = *(*float64)(unsafe.Add(a, uint32(h)+32))
	ab = *(*float64)(unsafe.Add(a, uint32(h)+40))
	ac = *(*float64)(unsafe.Add(a, uint32(h)))
	ad = *(*float64)(unsafe.Add(a, uint32(h)+8))
	B = *(*float64)(unsafe.Add(a, uint32(i)))
	C = *(*float64)(unsafe.Add(a, uint32(i)+16))
	D = *(*float64)(unsafe.Add(a, uint32(i)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(h)+16))
	E = *(*float64)(unsafe.Add(a, uint32(i)+24))
	af = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_add(base.F64_mul(D, ae), base.F64_mul(E, af))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(base.F64_mul(B, ae), base.F64_mul(C, af))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(base.F64_mul(ac, D), base.F64_mul(ad, E))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_mul(ac, B), base.F64_mul(ad, C))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_add(aU, base.F64_add(base.F64_mul(D, aa), base.F64_mul(E, ab)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_add(aT, base.F64_add(base.F64_mul(B, aa), base.F64_mul(C, ab)))
	m.StepsLeft = b - 1
	X = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn11446(m, X)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	p = 0
	A = d + 32
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 6 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn9673(m, l1, p, aV)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = p + 1
	A = A + 8
	goto p
o:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ar&4 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = L + (av|c)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto c
	}
	n = O + L
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if c == aw {
		goto s
	}
t:
	N = n + 12
	goto r
u:
	if e != 0 {
		goto v
	}
w:
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aA&4 != 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = S + (aE|c)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto d
	}
	o = U + S
	aF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c == aF {
		goto z
	}
A:
	T = o + 12
	goto y
e:
	goto u
c:
	e = 0
	goto e
q:
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(as) <= uint32(c) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	K = at + c<<4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if au != 0 {
		e = K
		goto e
	}
	goto c
s:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ax == 0 {
		e = n
		goto e
	}
	goto t
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P == 10 {
		goto B
	}
	w = e
	x = P
C:
	if 2 < uint32((x-4)&255) {
		goto m
	}
	if x == 5 {
		goto D
	}
	m.StepsLeft = b - 1
	aQ = Fn11868(m, w)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = aQ
E:
	*(*float64)(unsafe.Add(a, uint32(d+128+l))) = Y
	goto w
B:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	w = Q + 8
	x = ay
	goto C
D:
	aP = *(*float64)(unsafe.Add(a, uint32(w)))
	Y = aP
	goto E
F:
	if f != 0 {
		goto G
	}
H:
	c = c + 1
	l = l + 8
	goto n
f:
	goto F
d:
	f = 0
	goto f
x:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aB) <= uint32(c) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	R = aC + c<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aD != 0 {
		f = R
		goto f
	}
	goto d
z:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aG == 0 {
		f = o
		goto f
	}
	goto A
G:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 10 {
		goto I
	}
	y = f
	z = V
J:
	if 2 < uint32((z-4)&255) {
		goto l
	}
	if z == 5 {
		goto K
	}
	m.StepsLeft = b - 1
	aS = Fn11868(m, y)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Z = aS
L:
	*(*float64)(unsafe.Add(a, uint32(d+80+l))) = Z
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	y = W + 8
	z = aH
	goto J
K:
	aR = *(*float64)(unsafe.Add(a, uint32(y)))
	Z = aR
	goto L
}
func Fn3970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, au, c, av, F, aw, s, h, ax, ay, az, G, H, aA, I, t int32
	var aB, aC, aD, aE, J, o, aF, u, i, aG, aH, aI, K, L, aJ, N int32
	var v, aK, aL, aM, aN, O, p, aO, j, k, P, aP, aQ, e, l, n int32
	var aR, d, w, x, Q, R, S, T, U, f, aS, V, g, aT, aU, aV int32
	var W, X, Y, aW, Z, aX, aa, ab, ac, y, z, ad, A, ae, af, ag int32
	var ah, q, ai, aj, B, ak, al, am, C, an, ao, D, ap, aY, aZ, aq int32
	var r, a0, a1, a2, ar, as, at, a3 int32
	_, _ = aS, aU
	E = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 2 {
		goto h
	}
	s = 1
	h = l0 + 48
	m.StepsLeft = b - 1
	ax = Fn3953(m, h, c+28, s)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto i
	}
	u = 2
	i = l0 - -64
	m.StepsLeft = b - 1
	aG = Fn3953(m, i, c+24, u)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	if aI != 0 {
		j = i
		k = u
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K == 10 {
		goto k
	}
	N = i
	v = K
l:
	switch v {
	case 0:
		O = 8631108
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
	aN = Fn9609(m, v)
	a = m.M
	b = m.StepsLeft
	p = aN
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = i
	k = u
b:
	P = 0
	m.StepsLeft = b - 1
	Fn9614(m, 1, k, P, P, j)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn3942(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = m.G0
	d = aR - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
d:
	m.G0 = d + 16
	goto p
h:
	F = 2
	m.StepsLeft = b - 1
	Fn9613(m, F, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		j = E
		k = E
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	az = *(*int32)(unsafe.Add(a, _consts[30]))
	if az != 0 {
		j = h
		k = s
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G == 10 {
		goto s
	}
	I = h
	t = G
t:
	switch t {
	case 0:
		J = 8631108
		goto g
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	aE = Fn9609(m, t)
	a = m.M
	b = m.StepsLeft
	o = aE
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	j = h
	k = s
	goto b
s:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	t = aA
	goto t
g:
	o = J
	goto e
v:
	J = 8679740
	goto g
u:
	o = 8694138
	goto e
w:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	o = aD + 16
	goto e
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	v = aJ
	goto l
f:
	p = O
	goto c
n:
	O = 8679740
	goto f
m:
	p = 8694138
	goto c
o:
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	p = aM + 16
	goto c
x:
	Q = 31
	R = x >> (uint(Q) % 32)
	S = x ^ R - R
	T = 1
	U = w >> (uint(Q) % 32)
	f = w ^ U - U
	if base.B2i32(S != T)&base.B2i32(f != T) == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	D = f << 2
	if uint32(D) <= 32512 {
		goto z
	}
	m.StepsLeft = b - 1
	aY = Fn21605(m, d, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aq = aY
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	r = d + 4
	m.StepsLeft = b - 1
	Fn21625(m, r, l, n)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21619(m, r, l, r)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21633(m, e, r, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = ar >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar ^ as - as
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn21606(m, at)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto d
q:
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if x != 0 {
		goto x
	}
	goto r
y:
	aS = base.B2i32(f == 1)
	if f == 1 {
		goto B
	}
	V = l
C:
	if f == 1 {
		goto D
	}
	g = f
E:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT <= g {
		goto F
	}
G:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if f == 1 {
		goto H
	}
	Y = n
I:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.StepsLeft = b - 1
	aX = Fn21706(m, X, g, Z)
	a = m.M
	b = m.StepsLeft
	aa = base.I32_div_u_s(Z, aX)
	ab = int32(uint32(aa) >> 16)
	ac = aa & 65535
	y = W
	z = X
	ad = g
	A = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	af = 65535
	ag = ae & af
	ah = ag * ac
	q = 16
	ai = int32(uint32(ae) >> (uint(q) % 32))
	aj = ai * ac
	B = aj + ag*ab + int32(uint32(ah)>>(uint(q)%32))
	ak = ah&af + A + B<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(y))) = ak
	al = ai * ab
	if uint32(B) < uint32(aj) {
		goto K
	}
	am = al
L:
	C = int32(uint32(B)>>(uint(q)%32)) + am + base.B2i32(uint32(ak) < uint32(A))
	an = 4
	ao = ad - 1
	if ao != 0 {
		y = y + an
		z = z + an
		ad = ao
		A = C
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W+g<<2))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + base.B2i32(C != 0)
	goto d
B:
	V = n
	goto C
D:
	g = S
	goto E
F:
	m.StepsLeft = b - 1
	aU = Fn21647(m, e, g+1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto G
H:
	Y = l
	goto I
K:
	am = al + 65536
	goto L
z:
	ap = d - (D+15)&-16
	m.G0 = ap
	aq = ap
	goto A
}
func Fn4141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, d, h, x, y, e, i, z, n, A, B, C, D, E, F int32
	var f, G, H, o, I, J, g, K, L, p, N, c, j, q, O, r int32
	var P, Q, s, R, k, t, u, S, v, T, U, V, W, X int32
	var Y int64
	_, _, _ = C, U, W
	l = 0
	w = m.G0
	d = w - 48
	m.G0 = d
	base.MemoryFill(m, l0, l, int32(576))
	if l1 == l {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn11433(m, l1, 8801983, 4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = l
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 10 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	e = y + 8
f:
	m.StepsLeft = b - 1
	i = Fn11433(m, l1, 8460735, 6)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if E == 10 {
		goto j
	}
	f = i
k:
	if e != 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H != 6 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if K&64 != 0 {
		c = g
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
	c = g
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto o
	}
	if 257 <= uint32(j) {
		goto p
	}
	k = j
q:
	t = l0 + 576
	if k != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto d
	}
	if u&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	U = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	W = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
h:
	e = h
	goto f
i:
	if e == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 4 {
		goto u
	}
v:
	Y = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	C = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
u:
	n = 0
	m.StepsLeft = b - 1
	Fn9113(m, n, 8192, 8788142, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 4 {
		goto c
	}
	goto v
a:
	m.StepsLeft = b
	return
j:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	f = F + 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8592042, d+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	p = Fn11865(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	c = p
	goto g
m:
	o = 0
	m.StepsLeft = b - 1
	Fn9113(m, o, 8192, 8502795, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J != 6 {
		goto w
	}
	goto n
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8786511, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
p:
	s = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8802033, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = s
	goto q
r:
	base.MemoryCopy(m, t, c+16, k)
	goto s
t:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn4243(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, g, b, D, E, F, s, n, G, H, o, I, t, J, u, v int32
	var K, L, w, N, O, P, e, p, Q, d, f, R, S, T, j, U int32
	var V, h, W, x, y, z, A, X, Y, q, Z, k, aa, B, l, ab int32
	var ac, C, ad, i int32
	r = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + -16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + -12
	m.StepsLeft = c - 1
	E = Fn9651(m, D, 9052108, g+-48)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != -1 {
		goto g
	}
h:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(I) < 64 {
		u = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	t = 2
	m.StepsLeft = c - 1
	Fn9113(m, 0, t, 8489361, b)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = t
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto h
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = *(*int32)(unsafe.Add(a, uint32(v)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	w = Fn4244(m, g+-24, v+16, K, u, 0, L)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	Fn4234(m, w, O, 8931330)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w == 0 {
		goto j
	}
	l = 2
	if e == 0 {
		i = l
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		i = l
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		i = l
		goto b
	}
	m.StepsLeft = c - 1
	Fn9526(m, e)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = l
	goto b
i:
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	if n != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	H = Fn26323(m, 75655656)
	a = m.M
	c = m.StepsLeft
	o = H
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	u = o
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if G != 0 {
		o = n
		goto m
	}
	goto l
j:
	if e != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	k = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aa&64 != 0 {
		goto o
	}
	B = 262
p:
	i = B
	goto b
n:
	p = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+Q)+16)) = uint8(p)
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == p {
		k = p
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(R) <= uint32(f) {
		goto q
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	j = Fn9579(m, d, 1, f, 24)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V & -513
	q = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	k = q
	goto c
q:
	k = d
	goto c
e:
	m.StepsLeft = c - 1
	h = Fn9574(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(x) {
		goto r
	}
	y = x
s:
	z = y + 1
	if z != 0 {
		goto t
	}
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		q = h
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - 1
	q = h
	goto f
r:
	y = f
	goto s
t:
	A = 16
	base.MemoryCopy(m, h+A, d+A, z)
	goto u
o:
	B = 6
	goto p
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4888(m, S, e)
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
	Fn4888(m, x, j)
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
	Fn4888(m, I, c)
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
	Fn4888(m, C, l1)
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
	Fn4888(m, F, l1)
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
	Fn4888(m, W, d)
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
	Fn4888(m, P, l1)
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
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, g, F, G, H, h, I, i, J, K, L, N, j, O, k, P int32
	var Q, R, S, T, U, V, l, W, n, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, o, ag, ah, ai, p, aj, ak, f, al, am, an, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn5344(m, l0, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto j
	}
	g = c
k:
	d = g
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return c + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
e:
	c = c + 1
	goto h
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ae&16 == 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if ag&1 != 0 {
		goto o
	}
	p = o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = an
	goto c
r:
	m.StepsLeft = b - 1
	T = Fn5344(m, l0, c)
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
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	n = Fn5529(m, V, l, W-l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3658
	goto c
f:
	m.StepsLeft = b - 1
	K = Fn5344(m, l0, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = l2
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	k = Fn5529(m, N, j, O-j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3657
	goto c
g:
	if e == 62 {
		goto s
	}
	if e == 47 {
		goto r
	}
	if e != 32 {
		goto e
	}
	goto f
i:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(e) {
		goto g
	}
	if e != 0 {
		goto t
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if q == 1 {
		goto u
	}
	m.StepsLeft = b - 1
	x = Fn5344(m, l0, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	z = Fn5346(m, l0, 21808577, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = l2
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5054(m, B, c, 45)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
t:
	if int32(1)<<(uint(e)%32)&13824 == 0 {
		goto g
	}
	goto f
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	Fn5054(m, t, v, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return l2
	}
a:
	m.StepsLeft = b
	return 0
j:
	g = l2
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3647
	m.StepsLeft = b - 1
	F = Fn5344(m, l0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = l2
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	i = Fn5529(m, H, h, I-h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn5340(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5341(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = ai
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if am != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, x, S, j, T, U, y, z, V, e, k, A, B, C, W int32
	var l, n, o, p, X, Y, h, i, Z, d, aa, D, ab, c, ac, q int32
	var ad, r, s, t, E, F, G, u, H, v, ae, af, I, ag, ah, ai int32
	var J, aj, ak, al, am, K, f, an, L, ao, ap, N, aq, ar, as, O int32
	var at, au, av, P, aw, ax, ay, Q, az, aA, R int32
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto l
	}
	j = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto m
	}
	y = 1
	m.StepsLeft = b - 1
	z = Fn9631(m, j, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto c
	}
	l = 9
	n = j
	o = y
	p = 4
d:
	m.StepsLeft = b - 1
	Fn9614(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	i = Fn5565(m, h, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
p:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	h = Y
	goto b
l:
	x = 1
	m.StepsLeft = b - 1
	Fn9613(m, x, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		l = x
		n = g
		o = g
		p = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	if w == 1 {
		h = g
		goto b
	}
	k = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 6 {
		goto p
	}
	if A == 1 {
		h = g
		goto b
	}
	B = 2
	m.StepsLeft = b - 1
	C = Fn9631(m, k, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if C != 0 {
		h = C
		goto b
	}
	l = 9
	n = k
	o = B
	p = 5
	goto d
m:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto c
n:
	m.StepsLeft = b - 1
	d = Fn5581(m, e, 0, 1, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = d + 16
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn5602(m, l2, D, ab, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d != c {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	I = af - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am&64 != 0 {
		goto u
	}
	K = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	f = Fn5581(m, e, 1, -1, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 16
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	N = Fn12009(m, c+L, ao, f+L, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ar&64 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	O = as - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	P = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ax&64 != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9526(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	aA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aA&64 != 0 {
		goto w
	}
	R = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto o
q:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != ad {
		goto g
	}
	r = 0
	if q == r {
		v = r
		goto k
	}
	s = D
	t = c + 16
	E = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F == G {
		goto z
	}
	v = F - G
k:
	if v != 0 {
		goto g
	}
	goto r
z:
	u = 1
	H = E - u
	if H != 0 {
		s = s + u
		t = t + u
		E = H
		goto y
	}
	v = r
	goto k
s:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
	goto t
u:
	K = 6
	goto v
w:
	R = 6
	goto x
}
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var l, D, f, c, a, e, d, n, h, o, E, p, q, r, s, F int32
	var t, u, v, w, i, x, j, y, z, A, B, k, G, C int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + D
	c = l2
	a = l
a:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if base.B2i32(uint32(f) <= uint32(a))|base.B2i32(uint32(l2+l3<<2) <= uint32(c)) == 0 {
		goto g
	}
	i = a
	x = c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f - i
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	m.StepsLeft = g
	return (x - l2) >> 2
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	c = c + 4
	a = e
	goto a
d:
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	c = c + 4
	a = e
	goto a
i:
	if base.I32_extend8_s(d) < 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l4)))
	C = G
	goto d
j:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if 93 < uint32((j-33)&255) {
		k = -1
		goto e
	}
	if uint32(d) <= 70 {
		goto k
	}
	if base.B2i32(d == 73)|base.B2i32(125 < uint32(d)) != 0 {
		goto b
	}
	y = 22516448
	z = 188
	A = -13414
l:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A+(y+d*z+j<<1)))))
	if B != 0 {
		k = B
		goto e
	}
b:
	k = -1
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	c = c + 4
	a = a + 2
	goto a
g:
	e = a + 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 14 {
	case 0:
		goto m
	case 1:
		t = e
		goto n
	default:
	}
	if d != 27 {
		goto o
	}
	if f-e <= 2 {
		goto p
	}
	q = a + 4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if base.B2i32(r != 36)|base.B2i32(s != 41) != 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if F != 67 {
		goto f
	}
	t = q
n:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	a = t
	goto a
o:
	if 93 < uint32((d-33)&255) {
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(l4)))
	if w != 1 {
		C = w
		goto d
	}
	if e != f {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	i = f
	x = c + 4
	goto h
m:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	a = e
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	if r == 36 {
		goto q
	}
	u = a + 2
r:
	if s == 41 {
		goto s
	}
	v = u
t:
	c = c + 4
	a = v
	goto a
p:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	n = c + 4
	if uint32(f) <= uint32(e) {
		c = n
		a = e
		goto a
	}
	h = a + 2
	if uint32(h) < uint32(f) {
		goto u
	}
	o = h
v:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if E == 36 {
		goto w
	}
	p = h
x:
	c = n
	a = p
	goto a
u:
	o = a + 3
	goto v
w:
	p = o
	goto x
q:
	u = a + 3
	goto r
s:
	v = q
	goto t
k:
	if base.B2i32(d != 34)|base.B2i32(uint32(j) < 102) != 0 {
		y = 22489840
		z = 380
		A = -254
		goto l
	}
	goto b
	goto b
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.StepsLeft
	d := m.M
	var u, C, e, c, n, v, i, r, j, f, D, g, w, k, h, o int32
	var s, x, y, z, p, A, q, t, B, a, b int32
	u = *(*int32)(unsafe.Add(d, uint32(l0)))
	C = *(*int32)(unsafe.Add(d, uint32(l1)))
	e = u + C
	c = u
	n = 0
g:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if uint32(e) <= uint32(c) {
		goto d
	}
	v = l2 + n
	if uint32(l2+l3<<2) <= uint32(v) {
		goto d
	}
	i = c + 1
	r = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	j = base.I32_extend8_s(r)
	if 0 <= j {
		goto h
	}
	if 6 <= uint32((j+95)&255) {
		goto i
	}
	if uint32(e) <= uint32(i) {
		a = -1
		b = i
		goto a
	}
j:
	o = c + 2
	s = -1
	x = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 93 < uint32((x+95)&255) {
		a = s
		b = o
		goto a
	}
	y = r*94 + x
	if 23985 < uint32(y) {
		a = s
		b = o
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(d, uint32(y<<1)+uint32(_consts[33]))))
	if z == 0 {
		a = s
		b = o
		goto a
	}
	a = z
	b = o
a:
	*(*int32)(unsafe.Add(d, uint32(v))) = a
	c = b
	n = n + 4
	goto g
e:
	p = c + 4
	A = int32(*(*uint8)(unsafe.Add(d, uint32(c)+3)))
	if uint32((A+1)&255) < 162 {
		a = f
		b = p
		goto a
	}
	q = h*94 + A - 15134
	if g|base.B2i32(8852 <= uint32(q)) == 0 {
		t = 22692368
		goto f
	}
	if base.B2i32(g != 1)|base.B2i32(7811 <= uint32(q)) == 0 {
		t = 22709760
		goto f
	}
	if base.B2i32(g != 13)|base.B2i32(6750 < uint32(q)) != 0 {
		a = f
		b = p
		goto a
	}
	t = 22725072
f:
	B = int32(*(*uint16)(unsafe.Add(d, uint32(t+q<<1-322))))
	if B == 0 {
		a = f
		b = p
		goto a
	}
	a = B
	b = p
	goto a
b:
	if uint32(e) <= uint32(k) {
		a = f
		b = k
		goto a
	}
	goto e
d:
	*(*int32)(unsafe.Add(d, uint32(l1))) = e - c
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = l
	return n >> 2
h:
	a = r
	b = i
	goto a
c:
	if base.B2i32(g != 13)|base.B2i32(231 < uint32(h))|base.B2i32(uint32(e) <= uint32(k)) != 0 {
		a = f
		b = k
		goto a
	}
	goto e
k:
	if g != 1 {
		goto c
	}
	if uint32(h) < 243 {
		goto b
	}
	goto c
i:
	if base.B2i32(base.B2i32(j == -61)|base.B2i32(59 < uint32((j+62)&255)) == 0)&base.B2i32(uint32(i) < uint32(e)) != 0 {
		goto j
	}
	f = -1
	if base.B2i32(j != -114)|base.B2i32(uint32(e) <= uint32(i)) != 0 {
		a = f
		b = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	g = D - 161
	w = c + 2
	if base.B2i32(13 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&8195 == 0)|base.B2i32(uint32(e) <= uint32(w)) != 0 {
		a = f
		b = w
		goto a
	}
	k = c + 3
	h = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	if uint32(h) < 161 {
		a = f
		b = k
		goto a
	}
	if g != 0 {
		goto k
	}
	if uint32(h) < 167 {
		goto b
	}
	if base.B2i32(h == 195)|base.B2i32(60 <= uint32((h+62)&255)) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var o, z, e, b, c, j, g, k, h, p, A, B, C, l, q, r int32
	var s, t, u, v, n, i, w, x, d, D, y int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = o + z
	b = o
	c = l2
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(l2+l3<<2) <= uint32(c))|base.B2i32(uint32(e) <= uint32(b)) == 0 {
		goto g
	}
	k = b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = f
	return (c - l2) >> 2
d:
	b = h
	c = c + 4
	goto a
i:
	l = base.I32_extend8_s(g)
	q = 255
	r = (l - 33) & q
	if base.B2i32(8 < uint32(r))&base.B2i32(71 < uint32((l-48)&q))|base.B2i32(uint32(e) <= uint32(j)) == 0 {
		goto j
	}
	if l < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = D
k:
	if y != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
l:
	b = j
	c = c + 4
	goto a
m:
	h = b + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch p - 123 {
	case 0:
		goto n
	case 1:
		goto c
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	if p == 10 {
		b = h
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto d
g:
	j = b + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 126 {
		goto i
	}
	if j != e {
		goto m
	}
	k = e
	goto h
p:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 126
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	b = h
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = h
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto l
j:
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s != 1 {
		y = s
		goto k
	}
	t = -1
	if 93 < uint32(r) {
		d = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((u-33)&255) {
		d = t
		goto b
	}
	v = 192
	n = g*v + u
	i = n - v
	switch n - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if i == 6180 {
		d = 12539
		goto b
	}
r:
	if base.B2i32(i&32736 == 7200)|base.B2i32(uint32(i-6368) < 11) != 0 {
		goto f
	}
	w = n - 128
	if base.B2i32(w == 6499)|base.B2i32(uint32(i-7547) < 10) != 0 {
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[34]))))
	if x != 0 {
		d = x
		goto b
	}
f:
	d = -1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	b = b + 2
	c = c + 4
	goto a
s:
	d = 8741
	goto b
q:
	d = 8213
	goto b
}
func Fn5970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, T, c, g, U, k, V, W, D, X, Y, l, Z, aa, E, ab int32
	var ac, n, ad, ae, F, af, ag, o, p, G, H, I, J, ah, f, q int32
	var ai, aj, ak, al, d, am, an, ao, ap, aq, ar, h, K, L, as, at int32
	var au, av, aw, ax, N, ay, O, az, aA, r, P, s, t, u, i, Q int32
	var v, w, aB, aC, aD, aE, aF, aG, x, R, y, z, A, j, S, B int32
	var C, aH, aI int32
	e = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(g) {
		goto i
	}
	if g == 0 {
		goto c
	}
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 4 {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	X = Fn9638(m, k, c+12, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		o = k
		p = D
		goto d
	}
k:
	if g == 1 {
		goto c
	}
	l = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 4 {
		goto l
	}
	E = 2
	m.StepsLeft = b - 1
	ab = Fn9638(m, l, c+8, E)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		o = l
		p = E
		goto d
	}
m:
	if g != 3 {
		goto c
	}
	n = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto n
	}
	F = 3
	m.StepsLeft = b - 1
	af = Fn9638(m, n, c+4, F)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	o = n
	p = F
d:
	G = o
	H = p
	I = 9
o:
	J = 0
	m.StepsLeft = b - 1
	Fn9614(m, I, H, J, J, G)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = f - 24
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == 0 {
		goto p
	}
	d = f - 80
	am = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(f-52)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aq = Fn5971(m, ao, ap, 1, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	h = f - 88
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K&15 == 12 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	aF = Fn5973(m, h, l1, K, aD, aE, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if base.B2i32(x == 0)|base.B2i32(x != R) != 0 {
		B = x
		C = R
		goto e
	}
	y = d + 1
	z = 8994529
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if j == 0 {
		B = j
		C = A
		goto e
	}
	S = 1
	if j == A {
		y = y + S
		z = z + S
		goto r
	}
	B = j
	C = A
e:
	if B-C != 0 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	m.StepsLeft = b - 1
	Fn9613(m, 0, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		G = e
		H = e
		I = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
j:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	goto c
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8769681, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	L = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	av = Fn5972(m, h, at, au, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ax == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ay - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn12035(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if base.B2i32(r == 0)|base.B2i32(r != P) != 0 {
		v = r
		w = P
		goto h
	}
	s = d + 1
	t = 8994529
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if i == 0 {
		v = i
		w = u
		goto h
	}
	Q = 1
	if i == u {
		s = s + Q
		t = t + Q
		goto t
	}
	v = i
	w = u
h:
	if v-w != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5930(m, aB, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto v
s:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5930(m, aH, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, p, c, g, H, I, h, J, K, L, q, r, N, s, t, O int32
	var P, Q, R, S, T, i, j, u, f, v, k, U, e, V, w, W int32
	var l, X, Y, d, x, y, Z, n, aa, z, o, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, A, B, ak, al, am, C, an, D, ao, ap, E, F int32
	var aq, ar int32
	_ = al
	G = m.G0
	p = 16
	c = G - p
	m.G0 = c
	g = l1 + p
	*(*int32)(unsafe.Add(b, _consts[37])) = g
	if l5 != 1 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		goto b
	}
	I = 58
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(I)
	m.StepsLeft = a - 1
	h = Fn9583(m, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[38])) = uint8(K)
	m.StepsLeft = a - 1
	Fn11722(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(b, _consts[39])) = q
	r = 75657172
	m.StepsLeft = a - 1
	N = Fn11433(m, r, 8976233, 3)
	b = m.M
	a = m.StepsLeft
	s = 0
	*(*uint8)(unsafe.Add(b, _consts[40])) = uint8(base.B2i32(N != s))
	t = 4
	m.StepsLeft = a - 1
	O = Fn11433(m, r, 8826546, t)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, _consts[41])) = uint8(base.B2i32(O != s))
	m.StepsLeft = a - 1
	Fn11436(m, 75568900, t, 4309, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11436(m, 75568856, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11436(m, 75568580, 4, 4309, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11436(m, 75568628, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 257
	*(*uint16)(unsafe.Add(b, _consts[42])) = uint16(T)
	i = h
	j = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = c + 10
	f = c + 12
	if i != 0 {
		k = i
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	if v != 0 {
		k = v
		goto d
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
	D = 0
	*(*uint8)(unsafe.Add(b, _consts[38])) = uint8(D)
	*(*uint8)(unsafe.Add(b, _consts[43])) = uint8(D)
	m.StepsLeft = a - 1
	Fn11497(m, 75568900)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11497(m, 75568856)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 44
	base.MemoryCopy(m, int32(75568900), int32(75568580), E)
	base.MemoryCopy(m, int32(75568856), int32(75568628), E)
	F = 8
	*(*int32)(unsafe.Add(b, _consts[44])) = F
	*(*int32)(unsafe.Add(b, _consts[45])) = F
	m.StepsLeft = a - 1
	Fn11501(m, 75658392)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.MemoryFill(m, int32(75658392), int32(0), int32(44))
	m.StepsLeft = a - 1
	Fn9526(m, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	U = Fn26294(m, k, u)
	b = m.M
	a = m.StepsLeft
	e = U + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if V == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn26281(m, e, u)
	b = m.M
	a = m.StepsLeft
	l = W + e
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	d = e
	goto c
g:
	w = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = w
	d = w
	goto c
h:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Y)
	*(*int32)(unsafe.Add(b, uint32(f))) = l + 1
	d = e
	goto c
f:
	x = 58
	m.StepsLeft = a - 1
	y = Fn26278(m, d, x)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if Z == x {
		goto i
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aa = Fn26286(m, d)
	b = m.M
	a = m.StepsLeft
	z = aa
l:
	o = 0
	m.StepsLeft = a - 1
	ab = Fn6191(m, d, z, o, o, c+4, o)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(B)+232)) = j
	ak = *(*int32)(unsafe.Add(b, uint32(B)+180))
	m.StepsLeft = a - 1
	al = Fn9428(m, ak, 3)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	an = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(an)+180)) = C
	i = C
	j = j + 1
	goto e
i:
	n = y
	goto j
k:
	z = n - d
	goto l
m:
	ad = 0
	*(*uint16)(unsafe.Add(b, _consts[42])) = uint16(ad)
	m.StepsLeft = a - 1
	Fn9526(m, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11497(m, 75568580)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = 8
	m.StepsLeft = a - 1
	Fn11497(m, 75568628)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[44])) = 8
	m.StepsLeft = a - 1
	Fn11497(m, 75568900)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11497(m, 75568856)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11501(m, 75658392)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	base.MemoryFill(m, int32(75658392), A, int32(44))
	*(*uint8)(unsafe.Add(b, _consts[38])) = uint8(A)
	goto b
}
func Fn6245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, g, e, k, aG, r, aH, aI, aJ, Q, R, s, t, u, v, aK int32
	var aL, S, T, w, aM, aN, U, aO, x, d, aP, h, aQ, V, W, aR int32
	var aS, n, l, X, Y, i, aT, aU, Z, aV, aa, ab, y, aW, aX, ac int32
	var ad, aY, aZ, a0, a1, ae, z, A, B, a2, f, C, af, D, o, E int32
	var F, ag, ah, G, ai, aj, ak, al, am, an, a3, ao, ap, a4, a5, H int32
	var I, a6, aq, J, ar, p, q, a7, as, a8, a9, at, K, au, L, N int32
	var av, aw, ba, bb, bc, bd, be, ax, bf, bg, ay, bh, bi, bj, bk, az int32
	var aA, j, bl, bm, aB, bn, aC, aD, O, bo, bp, P, c, bq, aE int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI int64
	_ = a4
	aF = m.G0
	g = aF - 160
	m.G0 = g
	e = -1
	m.StepsLeft = b - 1
	k = Fn6243(m, l0, l4, l1, 8566433, l2|2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if k != 0 {
		goto h
	}
	aE = e
i:
	m.G0 = g + 160
	m.StepsLeft = b
	return aE
b:
	m.StepsLeft = b
	return 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == 0 {
		c = e
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aH == 0 {
		c = e
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aI == 0 {
		c = e
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aJ != 4 {
		c = e
		goto a
	}
	Q = r + 16
	R = 8564907
	if Q == R {
		goto j
	}
	s = Q
	t = R
	u = 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto l
	}
	v = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[2]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[2]))))
	if S == T {
		s = s + v
		t = t + v
		u = u - v
		goto k
	}
	w = S - T
d:
	if w != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn6213(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = 0
	m.StepsLeft = b - 1
	d = Fn6273(m, U+16, aO, x, x, x)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if d == 0 {
		c = e
		goto a
	}
	h = aN + 17
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 0 {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aS&8 != 0 {
		c = e
		goto a
	}
	n = d + 36
	m.StepsLeft = b - 1
	l = Fn26286(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn11433(m, n, h, l)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aX = Fn11433(m, d+80, h, l)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto o
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if aZ&8 != 0 {
		c = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if a0 == 0 {
		c = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+140))
	z = a1 * 24
	A = ae
	B = ae + 20
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		c = e
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if a2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(l) <= uint32(C) {
		goto c
	}
	if C == 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if af == 0 {
		goto r
	}
	D = f + 17
	o = h
	E = C - 1
	F = af
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(E == ag)|(base.B2i32(F != ah)|base.B2i32(ah == ag)) != 0 {
		ak = o
		al = F
		goto t
	}
	G = 1
	ai = o + G
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj != 0 {
		D = D + G
		o = ai
		E = E - G
		F = aj
		goto s
	}
	ak = ai
	al = 0
t:
	am = ak
	an = al
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ao = an - a3
v:
	if ao != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap == 0 {
		goto w
	}
	H = ap
x:
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(I+(a6|H)<<2)))
	if aq == -1 {
		goto e
	}
	J = aq + I
	ar = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ar == f {
		L = J
		goto f
	}
	p = J
	q = ar
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(a7 != H) != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if as != a8 {
		goto g
	}
	m.StepsLeft = b - 1
	a9 = Fn26273(m, q+16, f+16, as)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		L = p
		goto f
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if at == -1 {
		goto e
	}
	K = at + I
	au = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if au != f {
		p = K
		q = au
		goto y
	}
	L = K
f:
	N = L
z:
	if N == 0 {
		c = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if aw == 0 {
		c = e
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av)+106)))
	if ba&16 == 0 {
		c = e
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h + bb
	m.StepsLeft = b - 1
	bc = Fn12086(m, g+156, 4096, 8521684, g)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+156))
	ax = 0
	m.StepsLeft = b - 1
	bf = Fn9465(m, be, ax, g+8, ax)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if bf == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn9526(m, ay)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
c:
	P = 24
	z = z - P
	A = A + P
	B = B + P
	goto p
a:
	m.StepsLeft = b - 1
	Fn8362(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	aE = c
	goto i
j:
	w = 0
	goto d
l:
	w = 0
	goto d
m:
	V = 0
	base.MemoryFill(m, l3, V, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	br = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = br
	W = d + 172
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bs
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = bt
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if aR&4 == 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = V
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto C
n:
	Y = 0
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	base.MemoryFill(m, l3, Y, int32(144))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+106)))
	if aT&8 == 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aa = aV&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aa
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bw
	ab = aa
	y = i + 4
E:
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bx
	by = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = by
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if aW&4 == 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bz = int64(*(*uint16)(unsafe.Add(a, uint32(i)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = Y
	goto a
D:
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bu
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Z = aU&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = Z
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bv
	ab = Z
	y = i + 4
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ab & 65389
	goto G
o:
	ac = 0
	base.MemoryFill(m, l3, ac, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bA
	ad = d + 172
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bB
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = bC
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if aY&4 == 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = ac
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto I
q:
	ao = 0
	goto v
r:
	am = h
	an = 0
	goto u
w:
	m.StepsLeft = b - 1
	a4 = Fn11996(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = a5
	goto x
e:
	N = 0
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn6271(m, d, ay, bc, h, l)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+156))
	m.StepsLeft = b - 1
	Fn9526(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bh != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn11433(m, n, h, l)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		c = e
		goto a
	}
	aA = 0
	j = *(*int32)(unsafe.Add(a, uint32(az)))
	base.MemoryFill(m, l3, aA, int32(144))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+106)))
	if bl&8 == 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = bn&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aC
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bF
	aD = aC
	O = j + 4
K:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bG
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = bH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if bo&4 == 0 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bI = int64(*(*uint16)(unsafe.Add(a, uint32(j)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = aA
	goto a
J:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bD
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = bm&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aB
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bE
	aD = aB
	O = j + 4
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aD & 65389
	goto M
}
func Fn6800(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, af, c, d, ag, i, ah, x, j, k, l, y, z, A, n, B int32
	var o, ai, aj, C, ak, D, al, E, p, q, F, r, G, H, I, J int32
	var am, s, t, an, ao, ap, aq, K, u, ar, as, at, L, au, N, e int32
	var f, av, aw, ax, O, ay, az, P, aA, aB, g, aC, aD, aE, aF, aG int32
	var v, Q, R, aH, aI, h, aJ, S, T, aK, aL, U, aM, aN, aO, aP int32
	var V, W, X, Y, Z, aQ, aR, aS, aT, aU, aa, ab, ac, ad, ae, aV int32
	var aW, aX, aY, aZ int32
	_, _ = al, aL
	w = 0
	af = m.G0
	c = af - 4320
	m.G0 = c
	base.MemoryFill(m, c+80, w, int32(144))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w <= ag {
		goto j
	}
	if d == 0 {
		goto d
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ai&64 != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != -1 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(E-257) < 4294967040 {
		goto g
	}
	p = E
	q = l1 + 16
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	if p == F {
		I = F
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = 255
	if base.B2i32(base.B2i32(uint32((r&223-65)&G) < 26)|base.B2i32(uint32((r-48)&G) < 10) == 0)&base.B2i32(r&254 != 44) != 0 {
		goto g
	}
	H = 1
	p = p - H
	q = q + H
	goto m
a:
	m.G0 = c + 4320
	m.StepsLeft = b
	return
j:
	if d == 0 {
		goto d
	}
	if l1 == d {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != ah {
		goto e
	}
	x = 16
	j = 0
	if i == j {
		o = j
		goto i
	}
	k = l1 + x
	l = d + x
	y = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z == A {
		goto o
	}
	o = z - A
i:
	if o != 0 {
		goto e
	}
	goto a
o:
	n = 1
	B = y - n
	if B != 0 {
		k = k + n
		l = l + n
		y = B
		goto n
	}
	o = j
	goto i
b:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	al = Fn26089(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	goto l
p:
	if I == -1 {
		goto q
	}
	s = c + 224
	t = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(an) <= uint32(ao) {
		g = t
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn6709(m, l1)
	a = m.M
	b = m.StepsLeft
	if ap == -1 {
		g = t
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aq+(u+ar<<1)-4086) < 4294963199 {
		g = t
		goto c
	}
	if u != 0 {
		goto r
	}
s:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	L = s + at
	au = 47
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(au)
	N = l1 + 16
	e = L + 6
	f = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < av {
		goto u
	}
	O = e - 5
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P != 0 {
		goto v
	}
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aA))) = uint8(aB)
	g = s
c:
	if g == 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aD&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aF
	aG = m.G0
	v = aG - 16
	m.G0 = v
	m.StepsLeft = b - 1
	Q = Fn26106(m, c+224, v+12, 75681456, 75681460, 1)
	a = m.M
	b = m.StepsLeft
	R = -1
	if Q == R {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	aI = Fn26099(m, Q, aH, 352325632)
	a = m.M
	b = m.StepsLeft
	h = aI
B:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if h != -1 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = *(*int32)(unsafe.Add(a, _consts[50]))
	if ab == 0 {
		goto D
	}
	ad = ab
E:
	if uint32(aa) <= 76 {
		goto F
	}
	ae = 0
G:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[51]))))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	m.StepsLeft = b - 1
	aX = Fn26170(m, aV+57620024, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 224
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 9015710, c+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto a
h:
	goto p
g:
	I = -1
	goto h
q:
	J = 0
	m.StepsLeft = b - 1
	Fn9113(m, J, 2, 8772147, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
r:
	base.MemoryCopy(m, s, K+16, u)
	goto s
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f+N))))
	ax = 47
	*(*uint8)(unsafe.Add(a, uint32(e-4))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e-5))) = uint8(aw)
	e = e + 2
	f = f + 1
	goto t
v:
	base.MemoryCopy(m, e, N, P)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4096
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8489016, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[49])) = 44
	h = R
	goto B
C:
	m.StepsLeft = b - 1
	aJ = Fn26077(m, h, c+80)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto H
	}
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aL = Fn26089(m, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	U = 0
	m.StepsLeft = b - 1
	Fn9113(m, U, 2, 8766516, U)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
J:
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	m.StepsLeft = b - 1
	aO = Fn26072(m, aN, 2, c+48)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	W = *(*int32)(unsafe.Add(a, _consts[50]))
	if W == 0 {
		goto K
	}
	Y = W
L:
	if uint32(V) <= 76 {
		goto M
	}
	Z = 0
N:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[51]))))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aS = Fn26170(m, aQ+57620024, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 9015743, c+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto a
H:
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = base.B2i32(S == 65534)
	if base.B2i32(S == 0)|T|T != 0 {
		goto J
	}
	goto I
K:
	X = 75681764
	*(*int32)(unsafe.Add(a, _consts[50])) = X
	Y = X
	goto L
M:
	Z = V
	goto N
D:
	ac = 75681764
	*(*int32)(unsafe.Add(a, _consts[50])) = ac
	ad = ac
	goto E
F:
	ae = aa
	goto G
}
func Fn7554(m *base.Module, l0 int32, l1 int32) {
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
	Fn9614(m, E, D, 0, F, C)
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
	Z = Fn11440(m, Y)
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
	Fn9113(m, R, 2, 8790040, R)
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
	Fn9613(m, B, B)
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
	al = Fn11487(m, aj, ak, c+8)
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
	aw = Fn11469(m, L, h, c+8)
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
	au = Fn11487(m, L, at, c+8)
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
func Fn7609(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, l, aa, a8, ab, a9, ac, ba, ad, ae, af, ag, bb, j, c, bc int32
	var bd, be, bf, n, bg, bh, bi, ah, bj, ai, bk, aj, ak, o, bl, bm int32
	var C, al, D, bn, bo, bp, am, bq, an, br, ao, ap, p, bs, bt, E int32
	var aq, F, bu, bv, bw, ar, bx, as, by, at, au, q, bz, bA, G, av int32
	var bB, bC, f, bD, bE, bF, bG, aw, bH, ax, bI, ay, az, r, bJ, bK int32
	var H, aA, bL, g, aB, bM, bN, I, J, bO, aC, K, aD, s, t, bP int32
	var aE, bQ, bR, aF, L, aG, N, aH, aI, u, bS, bT, bU, aJ, bV, aK int32
	var bW, aL, aM, v, bX, bY, O, aN, e, P, Q, bZ, w, aO, k, b0 int32
	var R, S, aP, aQ, h, x, b1, b2, aR, i, y, b3, b4, b5, aS, b6 int32
	var aT, b7, aU, aV, z, b8, b9, T, aW, ca, cb, U, V, cc, aX, W int32
	var aY, A, B, cd, aZ, ce, cf, a0, X, a1, Y, a2, a3, a4 int32
	var d, a5, Z, a6 float64
	_, _ = bM, ca
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	aa = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a8 != aa {
		goto y
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba == 7 {
		goto z
	}
	ad = 6
	ae = aa
	af = l0 - -64
	ag = 9
A:
	m.StepsLeft = b - 1
	Fn9614(m, ag, ae, 0, ad, af)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
z:
	j = l0 + 48
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bc - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	default:
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8703334, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto a
y:
	ab = 2
	m.StepsLeft = b - 1
	Fn9613(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 == 0 {
		ac = 0
		ad = ac
		ae = ac
		af = 0
		ag = 1
		goto A
	}
b:
	m.StepsLeft = b
	return
G:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < P {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P <= 47 {
		goto I
	}
J:
	w = e + 16
	aO = l + 12
	k = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	R = base.B2i32(b0 == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(w+R))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(Q)) != 0 {
		i = k
		goto c
	}
	aP = Q - R
	aQ = 10
	if base.B2i32(aQ < aP)|base.B2i32(aP == aQ)&base.B2i32(51 <= S) != 0 {
		i = k
		goto c
	}
	h = S - 48
	x = R + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = h
	if Q == x {
		goto L
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+x))))
	aR = (b2 - 48) & 255
	if 9 < uint32(aR) {
		i = k
		goto c
	}
	h = h*10 + aR
	x = x + 1
	goto K
E:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bS&4 != 0 {
		goto M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = aK + (bW|u)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == -1 {
		goto e
	}
	v = aM + aK
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if u == bX {
		goto O
	}
P:
	aL = v + 12
	goto N
B:
	m.StepsLeft = b - 1
	Fn12105(m, 8192, 8807606, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[32]))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aB == 0 {
		goto Q
	}
	I = aB
R:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(J+(bO|I)<<2)))
	if aC == -1 {
		goto q
	}
	K = aC + J
	aD = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aD == g {
		N = K
		goto r
	}
	s = K
	t = aD
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(bP != I) != 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aE != bQ {
		goto s
	}
	m.StepsLeft = b - 1
	bR = Fn26273(m, t+16, g+16, aE)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		N = s
		goto r
	}
s:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aF == -1 {
		goto q
	}
	L = aF + J
	aG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aG != g {
		s = L
		t = aG
		goto S
	}
	N = L
r:
	aH = N
T:
	if aH != 0 {
		goto U
	}
	aI = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	goto a
F:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto W
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto X
	}
	f = base.I32_trunc_sat_f64_s(d)
t:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(f)) == 0 {
		goto Y
	}
Z:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bE&4 != 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = ax + (bI|f)<<2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == -1 {
		goto f
	}
	r = az + ax
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if f == bJ {
		goto ac
	}
ad:
	ay = r + 12
	goto ab
C:
	F = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu&4 != 0 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = as + (by|F)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == -1 {
		goto g
	}
	q = au + as
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if F == bz {
		goto ag
	}
ah:
	at = q + 12
	goto af
D:
	D = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bn&4 != 0 {
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = an + (br|D)<<2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto h
	}
	p = ap + an
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if D == bs {
		goto ak
	}
al:
	ao = p + 12
	goto aj
H:
	m.StepsLeft = b - 1
	Fn10264(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg&4 != 0 {
		goto am
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = ai + (bk|n)<<2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto i
	}
	o = ak + ai
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if n == bl {
		goto ao
	}
ap:
	aj = o + 12
	goto an
aq:
	if C != 0 {
		goto ar
	}
	al = 2
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto a
j:
	goto aq
i:
	C = 0
	goto j
am:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bh) <= uint32(n) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = bi + n<<4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bj != 0 {
		C = ah
		goto j
	}
	goto i
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bm == 0 {
		C = o
		goto j
	}
	goto ap
ar:
	al = 3
	goto as
at:
	if E != 0 {
		goto au
	}
	aq = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	goto a
k:
	goto at
h:
	E = 0
	goto k
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bo) <= uint32(D) {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = bp + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bq != 0 {
		E = am
		goto k
	}
	goto h
ak:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bt == 0 {
		E = p
		goto k
	}
	goto al
au:
	aq = 3
	goto av
aw:
	if G != 0 {
		goto ax
	}
	av = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	goto a
l:
	goto aw
g:
	G = 0
	goto l
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bv) <= uint32(F) {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = bw + 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bx != 0 {
		G = ar
		goto l
	}
	goto g
ag:
	bA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bA == 0 {
		G = q
		goto l
	}
	goto ah
ax:
	av = 3
	goto ay
W:
	m.StepsLeft = b - 1
	Fn11852(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	f = 0
	goto t
X:
	m.StepsLeft = b - 1
	Fn11852(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	a5 = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), a5)), d)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto az
	}
	a6 = Z
aA:
	f = base.I32_trunc_sat_f64_u(a6)
	goto t
az:
	a6 = base.F64_add(base.F64_ceil(Z), a5)
	goto aA
Y:
	m.StepsLeft = b - 1
	Fn11853(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto Z
aB:
	if H != 0 {
		goto aC
	}
	aA = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	goto a
m:
	goto aB
f:
	H = 0
	goto m
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bF) <= uint32(f) {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = bG + f<<4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bH != 0 {
		H = aw
		goto m
	}
	goto f
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bK == 0 {
		H = r
		goto m
	}
	goto ad
aC:
	aA = 3
	goto aD
Q:
	m.StepsLeft = b - 1
	bM = Fn11996(m, g)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = bN
	goto R
q:
	aH = 0
	goto T
U:
	aI = 3
	goto V
aE:
	if O != 0 {
		goto aF
	}
	aN = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	goto a
n:
	goto aE
e:
	O = 0
	goto n
M:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bT) <= uint32(u) {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = bU + u<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bV != 0 {
		O = aJ
		goto n
	}
	goto e
O:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bY == 0 {
		O = v
		goto n
	}
	goto P
aF:
	aN = 3
	goto aG
u:
	if a3 != 0 {
		goto aH
	}
	a4 = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	goto a
d:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aW == 0 {
		goto aJ
	}
	U = aW
aK:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(V+(cc|U)<<2)))
	if aX == -1 {
		goto v
	}
	W = aX + V
	aY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aY == e {
		Y = W
		goto w
	}
	A = W
	B = aY
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(cd != U) != 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aZ != ce {
		goto x
	}
	m.StepsLeft = b - 1
	cf = Fn26273(m, B+16, e+16, aZ)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		Y = A
		goto w
	}
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a0 == -1 {
		goto v
	}
	X = a0 + V
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a1 != e {
		A = X
		B = a1
		goto aL
	}
	Y = X
w:
	a2 = Y
aM:
	a3 = a2
	goto u
I:
	if P != 45 {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((bZ-58)&255) < 246 {
		goto d
	}
	goto J
aN:
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b3&4 != 0 {
		goto aO
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = aT + (b7|y)<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == -1 {
		goto o
	}
	z = aV + aT
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if y == b8 {
		goto aQ
	}
aR:
	aU = z + 12
	goto aP
c:
	goto aN
L:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b1 == 45 {
		goto aS
	}
	if h < 0 {
		i = k
		goto c
	}
aT:
	i = 1
	goto c
aS:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0 - h
	goto aT
aU:
	a3 = T
	goto u
p:
	goto aU
o:
	T = 0
	goto p
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b4) <= uint32(y) {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = b5 + y<<4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if b6 != 0 {
		T = aS
		goto p
	}
	goto o
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b9 == 0 {
		T = z
		goto p
	}
	goto aR
aJ:
	m.StepsLeft = b - 1
	ca = Fn11996(m, e)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = cb
	goto aK
v:
	a2 = 0
	goto aM
aH:
	a4 = 3
	goto aI
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, af, d, r, L, ag, k, ah, l, s, t, N, ai, u, aj, O int32
	var P, Q, ak, v, R, al, am, f, an, ao, g, ap, n, o, w, aq int32
	var S, x, y, z, T, U, V, A, W, B, p, q, C, ar, X, D int32
	var E, F, Y, Z, aa, G, ab, H, I, J, ac, as, at, i, h, au int32
	var av, aw, ax, ay, ad, az, aA, aB, aC, aD, ae, aE, aF, aG, e, aH int32
	var aI, K, aJ, aK, aL, aM, aN, aO, j int32
	_, _ = aJ, aN
	c = 0
	af = m.G0
	d = af - 608
	m.G0 = d
	if l4 == c {
		k = c
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn9472(m, l4, 8568417, 8484413)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		k = c
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(r)+8)))
	if L == 1 {
		k = c
		goto d
	}
	if L != 6 {
		l = c
		goto j
	}
	ag = *(*int32)(unsafe.Add(b, uint32(r)))
	k = ag
d:
	m.StepsLeft = a - 1
	ah = Fn8474(m, k)
	b = m.M
	a = m.StepsLeft
	l = ah
j:
	if l == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	am = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn8476(m, l, l1, am)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	ao = Fn26286(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn8476(m, l, l2, ao)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n == 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if o == 0 {
		e = c
		goto b
	}
	if n != o {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if p == 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if q == 0 {
		e = c
		goto b
	}
	if p != q {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(b, uint32(f)+16))
	J = *(*int32)(unsafe.Add(b, uint32(g)+16))
	ac = 0
	if base.B2i32(base.B2i32(I == J)|base.B2i32(I*J == ac) == ac)&base.B2i32(I+J != 21) != 0 {
		e = c
		goto b
	}
	as = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if as == 0 {
		e = c
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if at == 0 {
		e = c
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	h = Fn7862(m, l0, l1, i, l4, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = ax
	m.StepsLeft = a - 1
	Fn9446(m, h, 9103756, d+80)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ad = d + 96
	m.StepsLeft = a - 1
	az = Fn7863(m, h, ad)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if uint32(az-400) <= 4294967195 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(b, uint32(g)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = aC
	m.StepsLeft = a - 1
	Fn9446(m, h, 9103778, d - -64)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ae = d + 96
	m.StepsLeft = a - 1
	aE = Fn7863(m, h, ae)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 4294967195 < uint32(aE-300) {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = ae
	m.StepsLeft = a - 1
	Fn9412(m, l0, l4, l3, 2, 1, 25, 8530946, d+48)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	e = h
b:
	m.StepsLeft = a - 1
	Fn8477(m, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
e:
	K = 0
	if e == K {
		j = K
		goto c
	}
	m.StepsLeft = a - 1
	aJ = Fn9428(m, e, 3)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = K
c:
	m.G0 = d + 608
	m.StepsLeft = a
	return j
k:
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[52]))
	if t == s {
		v = s
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(t)+12))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ai == 1 {
		Q = N
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn10193(m, t)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	switch aj - 1 {
	case 0:
		Q = u
		goto g
	case 1:
		goto u
	default:
		v = s
	}
f:
	R = v
v:
	*(*int32)(unsafe.Add(b, uint32(d))) = R
	m.StepsLeft = a - 1
	Fn12115(m, 8584168, d)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = c
	goto c
g:
	ak = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	v = ak + 16
	goto f
u:
	O = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if O != 0 {
		goto w
	}
	P = 8607209
x:
	R = P
	goto v
w:
	P = O + 16
	goto x
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	Fn8477(m, f)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8477(m, g)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn9428(m, h, 3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = 1
	goto c
l:
	w = *(*int32)(unsafe.Add(b, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if w != aq {
		e = c
		goto b
	}
	S = 16
	x = 0
	if w == x {
		B = x
		goto h
	}
	y = n + S
	z = o + S
	T = w
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if U == V {
		goto z
	}
	B = U - V
h:
	if B != 0 {
		e = c
		goto b
	}
	goto m
z:
	A = 1
	W = T - A
	if W != 0 {
		y = y + A
		z = z + A
		T = W
		goto y
	}
	B = x
	goto h
n:
	C = *(*int32)(unsafe.Add(b, uint32(p)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if C != ar {
		e = c
		goto b
	}
	X = 16
	D = 0
	if C == D {
		H = D
		goto i
	}
	E = p + X
	F = q + X
	Y = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if Z == aa {
		goto B
	}
	H = Z - aa
i:
	if H != 0 {
		e = c
		goto b
	}
	goto o
B:
	G = 1
	ab = Y - G
	if ab != 0 {
		E = E + G
		F = F + G
		Y = ab
		goto A
	}
	H = D
	goto i
p:
	av = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = av
	m.StepsLeft = a - 1
	Fn9412(m, l0, l4, l3, 2, 1, 66, 8859250, d+16)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = c
	goto b
q:
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = ad
	m.StepsLeft = a - 1
	Fn9412(m, l0, l4, l3, 2, 1, 25, 8530946, d+32)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn8477(m, g)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8025(m *base.Module, l0 int32, l1 int32) {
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
	X = Fn9651(m, W, 8631386, c)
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
	i = Fn9587(m, Z+1, 4, 0)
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
	G = Fn9587(m, ab+1, 4, 0)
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
	Fn9526(m, i)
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
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, f)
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
func Fn8233(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9631(m, j, s)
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
	Fn9614(m, w, u, 0, x, v)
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
	Fn9621(m, 1, 8728974, e+16)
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
	Fn9613(m, q, q)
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
	Fn9626(m, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8489588, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn9574(m, f&-8+24)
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
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8728974, e)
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
	i = Fn9574(m, H&-8+24)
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
	Fn9526(m, c)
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
func Fn8247(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aC = Fn9644(m, E, 1)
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
	Fn9619(m, 1, 4, E)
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
	Fn12036(m, bh)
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
	aE = Fn9644(m, c, 2)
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
	Fn9619(m, 2, 4, c)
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
	Fn12036(m, aA)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	x = Fn9644(m, h, 1)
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
	Fn9619(m, 1, 4, h)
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
	Fn12036(m, I)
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
	z = Fn9644(m, l, 2)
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
	Fn9619(m, 2, 4, l)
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
	B = Fn9644(m, b, 3)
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
	Fn9619(m, 3, 4, b)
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
	G = Fn8273(m, j, n+C, q+C, F)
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
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn12036(m, u)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn12036(m, v)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8325(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, i, q, g, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, j, c, G, k, d, e, H, l, I, J, K int32
	var L, N, n, O, P, h, Q, R, S, T, U, V int32
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch s - 1 {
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
	}
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	i = 1
	m.StepsLeft = b - 1
	Fn9613(m, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = b - 1
	Fn9614(m, 1, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	n = Fn11509(m, 75662772, N)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	h = P
m:
	if h != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+192))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if G&4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
i:
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto a
h:
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto a
g:
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+220))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto a
f:
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
e:
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto a
d:
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+248))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto a
o:
	k = c + 16
	m.StepsLeft = b - 1
	d = Fn26286(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
	goto a
q:
	base.MemoryCopy(m, l, k, d)
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	h = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	m.StepsLeft = b - 1
	Q = Fn12088(m, 0, 9009924, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	goto a
}
func Fn8441(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9631(m, g, k)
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
	p = Fn9631(m, h, o)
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
	e = Fn8439(m, n+u, q+u)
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
	Fn9621(m, 3, 8540020, 0)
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
	Fn9614(m, J, I, 0, H, G)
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
	Fn9613(m, 2, 3)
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
	t = Fn9631(m, i, s)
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
func Fn9030(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, aQ, f, aR, aS, aT, aU, ap, aq, c, aV, aW, aX, o, J, aY int32
	var K, aZ, a0, d, a1, a2, L, N, e, a3, g, O, ar, as, at, P int32
	var Q, u, v, R, au, S, T, w, x, U, av, y, V, z, A, W int32
	var aw, X, ax, h, j, i, p, a4, Y, B, C, Z, ay, aa, az, aA int32
	var ab, D, ac, E, aB, aC, aD, ad, ae, F, aE, af, aF, aG, ag, k int32
	var n, a5, s, a6, aH, a7, a8, G, aI, a9, ba, aJ, ah, ai, bb, aK int32
	var bc, H, I, bd, be, aL, aj, l, ak, t, bf, al, bg, aM, aN, am int32
	var q, bh, bi, bj, aO, bk, bl int32
	var r, aP, an int64
	_ = bh
	ao = 0
	aQ = m.G0
	f = aQ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ao
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 28
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 20
	m.StepsLeft = b - 1
	aS = Fn9651(m, aR, 8627635, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = aU - 32
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn12115(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	aW = Fn9018(m, ap)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J+o-1))))
	if aY == 47 {
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn9577(m, o, 1, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if o != 0 {
		goto q
	}
r:
	a0 = 47
	*(*uint16)(unsafe.Add(a, uint32(K+o))) = uint16(a0)
	d = K
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if a2&2 != 0 {
		goto t
	}
	if d == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	e = Fn26286(m, d)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	g = Fn26299(m, e+2)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto x
	}
y:
	O = c + 8
	if O != 0 {
		goto z
	}
d:
	aP = -1
A:
	an = aP
B:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(bj-16))) = an
	if an == -1 {
		goto C
	}
	if c != 0 {
		goto D
	}
E:
	aO = 3
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aO
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if d == bk {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
l:
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c != 0 {
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	d = J
	goto s
q:
	base.MemoryCopy(m, K, J, o)
	goto r
t:
	L = c + 8
	if L != 0 {
		goto G
	}
H:
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = 25
	goto H
u:
	N = c + 8
	if N != 0 {
		goto I
	}
J:
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = 18
	goto J
g:
	a6 = m.G0
	aH = a6 - 16
	m.G0 = aH
	if c != 0 {
		goto K
	}
	G = 0
L:
	m.G0 = aH + 16
	if G == 0 {
		goto M
	}
	if s != 0 {
		goto N
	}
	aI = d
O:
	m.StepsLeft = b - 1
	r = Fn13485(m, c, -1, aI, G, a1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn26300(m, s)
	a = m.M
	b = m.StepsLeft
	if r < 0 {
		goto P
	}
	aJ = 3
	ah = 1107230720
	ai = 0
	m.StepsLeft = b - 1
	bb = Fn13452(m, c, r, ai, ai)
	a = m.M
	b = m.StepsLeft
	if bb == ai {
		am = -1
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aK&2 != 0 {
		goto Q
	}
	if aK&8 != 0 {
		goto R
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	H = bc + base.I32_wrap_i64(r)<<4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto S
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)+72))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	aL = bd
	aj = be
T:
	l = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if base.B2i32(aJ == aj)&base.B2i32(ah == aL) == 0 {
		goto U
	}
	al = 0
	if l == al {
		am = al
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	aM = bg & -17
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = ah
	*(*uint8)(unsafe.Add(a, uint32(l+9))) = uint8(aj)
	am = al
h:
	q = am
e:
	if 0 <= q {
		aP = r
		goto A
	}
	m.StepsLeft = b - 1
	bh = Fn13441(m, c, r)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto d
x:
	if (g^d)&3 != 0 {
		goto W
	}
	ar = 0
	as = base.B2i32(e != ar)
	if d&3 == ar {
		goto X
	}
	if e == 0 {
		goto Y
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(at)
	if at == 0 {
		goto Z
	}
	P = 1
	Q = g + P
	u = e - P
	v = 0
	R = d + P
	if base.B2i32(R&3 == v)|base.B2i32(u == v) == v {
		goto aa
	}
	h = u
	j = R
	i = Q
	p = base.B2i32(u != v)
f:
	if p == 0 {
		ag = i
		goto i
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a4 == 0 {
		goto ab
	}
	if uint32(h) < 4 {
		D = h
		ac = j
		E = i
		goto j
	}
	Y = h
	B = j
	C = i
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	ay = -2139062144
	if (16843008-Z|Z)&ay != ay {
		aB = Y
		aC = B
		aD = C
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	aa = 4
	az = C + aa
	aA = B + aa
	ab = Y - aa
	if 3 < uint32(ab) {
		Y = ab
		B = aA
		C = az
		goto ac
	}
	D = ab
	ac = aA
	E = az
j:
	if D == 0 {
		ag = E
		goto i
	}
	aB = D
	aC = ac
	aD = E
ad:
	ad = aB
	ae = aC
	F = aD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aE)
	if aE == 0 {
		goto af
	}
	af = 1
	aF = F + af
	aG = ad - af
	if aG != 0 {
		ad = aG
		ae = ae + af
		F = aF
		goto ae
	}
	ag = aF
i:
	k = 0
	n = ag
b:
	if k != 0 {
		goto ag
	}
ah:
	a5 = 47
	*(*uint16)(unsafe.Add(a, uint32(g+e))) = uint16(a5)
	s = g
	goto g
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+e-1))))
	if a3 == 47 {
		s = ao
		goto g
	}
	if 4294967293 < uint32(e) {
		goto y
	}
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = 14
	goto d
W:
	D = e
	ac = d
	E = g
	goto j
X:
	h = e
	j = d
	i = g
	p = as
	goto f
Y:
	h = e
	j = d
	i = g
	p = as
	goto f
Z:
	k = e
	n = g
	goto b
aa:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(au)
	if au == 0 {
		k = u
		n = Q
		goto b
	}
	S = 2
	T = g + S
	w = e - S
	x = 0
	U = d + S
	if base.B2i32(U&3 == x)|base.B2i32(w == x) != x {
		h = w
		j = U
		i = T
		p = base.B2i32(w != x)
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(av)
	if av == 0 {
		k = w
		n = T
		goto b
	}
	y = 3
	V = g + y
	z = e - y
	A = 0
	W = d + y
	if base.B2i32(W&y == A)|base.B2i32(z == A) != A {
		h = z
		j = W
		i = V
		p = base.B2i32(z != A)
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aw)
	if aw == 0 {
		k = z
		n = V
		goto b
	}
	X = 4
	ax = e - X
	h = ax
	j = d + X
	i = g + X
	p = base.B2i32(ax != 0)
	goto f
ab:
	k = h
	n = i
	goto b
af:
	k = ad
	n = F
	goto b
ag:
	base.MemoryFill(m, n, int32(0), k)
	goto ah
K:
	m.StepsLeft = b - 1
	a7 = Fn13521(m, 0, c+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	G = a7
	goto L
M:
	m.StepsLeft = b - 1
	Fn26300(m, s)
	a = m.M
	b = m.StepsLeft
	goto d
N:
	aI = s
	goto O
P:
	m.StepsLeft = b - 1
	Fn13551(m, G)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	an = r
	goto B
Q:
	m.StepsLeft = b - 1
	Fn13463(m, c+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	q = -1
	goto e
R:
	m.StepsLeft = b - 1
	Fn13463(m, c+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	q = -1
	goto e
S:
	aL = -2118778880
	aj = 3
	goto T
U:
	if l != 0 {
		t = l
		goto k
	}
	m.StepsLeft = b - 1
	ak = Fn13446(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ak
	if ak != 0 {
		t = ak
		goto k
	}
	m.StepsLeft = b - 1
	Fn13463(m, c+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	q = -1
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = ah
	*(*uint8)(unsafe.Add(a, uint32(t+9))) = uint8(aJ)
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bf | 16
	q = 0
	goto e
V:
	m.StepsLeft = b - 1
	Fn13448(m, l)
	a = m.M
	b = m.StepsLeft
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aN
	q = aN
	goto e
C:
	aO = 2
	goto F
D:
	m.StepsLeft = b - 1
	Fn13461(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn9542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, i, q, j, r, s, K, k, t, u, e, l, L, v int32
	var N, w, x, O, P, Q, R, S, T, f, y, n, z, U, o, V int32
	var A, g, W, B, C, D, h, E, X, F, Y, G, Z, H, I, J int32
	var aa, ab int32
	p = 8
	if uint32(l2) <= uint32(p) {
		goto e
	}
	c = l2
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) <= 3072 {
		goto g
	}
	if uint32(l2) <= 2093056 {
		goto h
	}
	m.StepsLeft = b - 1
	S = Fn9538(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
d:
	y = 0
	if f == y {
		J = y
		goto i
	}
	n = f
j:
	if l3 != 0 {
		goto k
	}
l:
	z = l1 & 2097151
	if z == 0 {
		goto m
	}
	o = l1 & -2097152
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V != l0 {
		goto b
	}
	A = int32(uint32(z) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(o|A<<2)+432))
	if g < 0 {
		goto n
	}
	if l1&4095|base.B2i32(uint32(g) <= 1073741823) != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y - G<<12
	m.StepsLeft = b - 1
	Fn9540(m, l0, o, A, G)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(H) < uint32(d) {
		goto o
	}
	I = H
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	J = n
i:
	m.StepsLeft = b
	return J
e:
	c = p
	goto f
b:
	m.StepsLeft = b - 1
	Fn9523(m, 8777421)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn9523(m, 9013470)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c - 1
	if uint32(l2) <= 64 {
		goto r
	}
	q = base.I32_clz(i)
	j = int32(uint32(i)>>(uint(29-q)%32)) - q<<2 + 104
s:
	r = j << 2
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = s + K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if uint32(k) < uint32(d) {
		goto t
	}
	t = k
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = l0 + r + 20
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	O = Fn9536(m, l0, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
	goto d
r:
	j = int32(uint32(i) >> 3)
	goto s
t:
	t = d
	goto u
v:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	n = e
	goto j
w:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = e + s - 4
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = L ^ (N ^ v)
	x = 16711935
	if l != base.I32_rotr(w&x, int32(8))|base.I32_rotr(w, int32(24))&x {
		goto b
	}
	goto x
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Q = Fn9537(m, l0, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto d
k:
	base.MemoryCopy(m, n, l1, l3)
	goto l
m:
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9539(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = g << 2 & 124
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W - C
	D = l0 + B
	h = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if l1 == h {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = l1 + C - 4
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 16711935
	*(*int32)(unsafe.Add(a, uint32(E))) = X ^ (E ^ (base.I32_rotr(h, int32(24))&F | base.I32_rotr(h&F, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(D+20))) = l1
	goto c
o:
	I = d
	goto p
}
func Fn9988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[18]))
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
	a1 = Fn11893(m, l1+ad, j, ac+ad, j)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto w
	}
	ae = 3
x:
	h = ae
b:
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	if u != 0 {
		goto y
	}
	if h != 0 {
		c = r
		goto a
	}
d:
	av = 0
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if bf&64 != 0 {
		c = av
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	aw = Fn11434(m, bg, l1)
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
	bn = Fn26273(m, o+16, l2+16, aB)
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
	bp = *(*int32)(unsafe.Add(a, _consts[55]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[54]))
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
	bw = Fn10059(m, p, q+12)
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
	aT = Fn11893(m, l1+Y, s, X+Y, s)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[18]))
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
	aX = Fn11893(m, l1+aa, g, Z+aa, g)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[18]))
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
	be = Fn26273(m, l+16, l2+16, as)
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
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	if B == A {
		C = A
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if a6&64 != 0 {
		C = A
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[54]))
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[2]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[2]))))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	a9 = Fn11996(m, l2)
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
	bi = Fn11996(m, l2)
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
	bs = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	aG = Fn11434(m, bs, S)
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
	Fn12040(m, l0)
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
func Fn10484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, i, j, p, q, r, c, k, e, z, A, B, C, s, D, E int32
	var F, G, t, H, I, J, K, L, f, N, O, P, Q, R, u, S int32
	var T, d, g, U, v, V, W, X, Y, l, Z, h, aa, ab, ac, w int32
	var ad, ae, n, af, ag, o, x, ah, ai, aj, ak int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + y
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 7 {
		goto g
	}
	if j == 10 {
		goto h
	}
	c = i
	k = j
i:
	switch k - 6 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if uint32(k) <= 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10463(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 1
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ak + 56
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(U) < 2 {
		goto m
	}
	m.StepsLeft = b - 1
	v = Fn11465(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		l = v
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X - 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Y
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn11485(m, l, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ac != 0 {
		goto o
	}
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ag
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if x&65280 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	goto b
g:
	d = i
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r == 7 {
		d = q
		goto c
	}
	c = q
	k = r
	goto i
j:
	m.StepsLeft = b - 1
	Fn10472(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F&6 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	goto b
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10461(m, e, 0, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	s = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11808(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	if j != 10 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if H == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn10270(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if O != 2 {
		d = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	m.StepsLeft = b - 1
	Fn10255(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11499(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
m:
	l = g
	goto f
n:
	m.StepsLeft = b - 1
	Fn10263(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
o:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
	goto p
}
func Fn10500(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10273(m, w, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 75657976
o:
	m.StepsLeft = b - 1
	Fn10491(m, d, y, l1, l0)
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
	e = 75657976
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
	Fn12035(m, au)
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
	Fn10273(m, n, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		f = 75657976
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
	Fn9526(m, c)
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
	j = Fn11865(m, i)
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
	Fn10273(m, s, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	i = 75657976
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
func Fn10767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, d, ak, I, al, n, am, J, K, an, L, ao, N, e, h, ap int32
	var aq, f, u, v, ar, o, O, l, as, w, x, P, Q, i, p, at int32
	var au, R, j, av, aw, ax, ay, az, c, S, aA, aB, y, z, aC, T int32
	var A, U, q, r, aD, V, aE, aF, W, B, X, C, D, aG, k, aH int32
	var aI, aJ, Y, aK, Z, aL, aa, ab, s, aM, aN, E, aO, F, aP, g int32
	var ac, ad, ae, aQ, G, af, aR, t, aS, ag, aT, aU, H, aV, ah, aW int32
	var ai, aX, aY, aZ int32
	var a0 int64
	_ = aA
	aj = m.G0
	d = aj - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch am - 7 {
	case 0:
		N = n
		goto g
	default:
		L = n
	case 3:
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn10763(m, L, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aV == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aW - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn12035(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aZ + 28
g:
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	h = I
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch ap - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	aw = Fn10268(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	switch aw - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
i:
	g = 75657976
d:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ac&65280 == 0 {
		t = g
		goto j
	}
	if ac&255 == 10 {
		goto x
	}
	G = g
y:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	t = G
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(ag))) = a0
	goto q
o:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = J + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if an == 7 {
		N = K
		goto g
	}
	L = K
	goto p
b:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH&4 != 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = Z + (aL|k)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == -1 {
		goto B
	}
	s = ab + Z
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if k == aM {
		goto C
	}
D:
	aa = s + 12
	goto A
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto E
	}
	y = S
F:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z+(aC|y)<<2)))
	if T == -1 {
		goto k
	}
	A = T + z
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U == c {
		C = A
		goto l
	}
	q = A
	r = U
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aD != y) != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != aE {
		goto m
	}
	m.StepsLeft = b - 1
	aF = Fn26273(m, r+16, c+16, V)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		C = q
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W == -1 {
		goto k
	}
	B = W + z
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X != c {
		q = B
		r = X
		goto G
	}
	C = B
l:
	D = C
H:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn10259(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto i
u:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	h = av + 8
	goto r
t:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto I
	}
J:
	o = f + 16
	O = d + 12
	l = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(as == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto a
	}
	P = v - w
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= x) != 0 {
		j = l
		goto a
	}
	i = x - 48
	p = w + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	if v == p {
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	R = (au - 48) & 255
	if 9 < uint32(R) {
		j = l
		goto a
	}
	i = i*10 + R
	p = p + 1
	goto K
s:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	goto e
I:
	if u != 45 {
		c = f
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		c = f
		goto c
	}
	goto J
M:
	if j != 0 {
		goto e
	}
	c = f
	goto c
a:
	goto M
L:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 45 {
		goto N
	}
	if i < 0 {
		j = l
		goto a
	}
O:
	j = 1
	goto a
N:
	if i-1 < 0 {
		j = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - i
	goto O
v:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	goto e
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ay
	goto c
E:
	m.StepsLeft = b - 1
	aA = Fn11996(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aB
	goto F
k:
	D = 0
	goto H
f:
	m.StepsLeft = b - 1
	Fn10257(m, F)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto i
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aI) <= uint32(k) {
		F = k
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = aJ + k<<4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aK == 0 {
		F = k
		goto f
	}
	g = Y
	goto d
P:
	if E != 0 {
		g = E
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aO
	goto f
n:
	goto P
B:
	E = 0
	goto n
C:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aN == 0 {
		E = s
		goto n
	}
	goto D
x:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = ad + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+17)))
	if aQ == 0 {
		t = ae
		goto j
	}
	G = ae
	goto y
}
func Fn10773(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, F, G, H, I, p, J, h, K, L, i, N, O, q, d int32
	var r, P, Q, R, c, S, T, U, s, V, W, t, u, v, X, j int32
	var w, Y, f, Z, x, aa, ab, e, y, ac, ad, k, l, ae, z, af int32
	var ag, n, ah, A, ai, B, aj, ak, al, o, am, C, an, D, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F != 8 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	i = Fn11865(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if i != 0 {
		q = i
		d = i
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ah == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn12035(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if am == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	D = an - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn12035(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn9607(m, g, l0+G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	r = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, q, r, r, l0+P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+W != c {
		goto j
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab != 10 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if z&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	q = L
	d = 0
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto g
	}
	if t&255 == 10 {
		goto l
	}
	j = c
m:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	f = j
g:
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(x))) = ar
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if X == 0 {
		f = v
		goto g
	}
	j = v
	goto m
k:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn9570(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, o, p, q, r, s, t, u, K, L, N, O, v, w, P int32
	var h, Q, R, i, S, T, x, d, y, U, V, W, c, X, Y, Z int32
	var z, aa, ab, A, B, C, ac, j, D, ad, g, ae, E, af, ag, e int32
	var F, ah, ai, k, l, aj, G, ak, al, n, am, H, an, I, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch o - 8 {
	case 0:
		v = f
		goto d
	default:
		t = f
		u = o
	case 2:
		goto h
	}
i:
	if u == 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn9607(m, t, l0+L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn12035(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	i = Fn11865(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if i != 0 {
		x = i
		d = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 8
	r = p + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if s == q {
		v = r
		goto d
	}
	t = r
	u = s
	goto i
j:
	m.StepsLeft = b - 1
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return 0
f:
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(w)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	c = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, x, y, y, l0+U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ab != c {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if G&65280 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	x = R
	d = 0
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 == 0 {
		g = c
		goto g
	}
	if A&255 == 10 {
		goto o
	}
	j = c
p:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
	g = j
g:
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(E))) = ar
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if ac == 0 {
		g = C
		goto g
	}
	j = C
	goto p
n:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn9570(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10817(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = Fn26273(m, l+16, j+16, J)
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
	Fn10239(m, e, 8402415)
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
	B = *(*int32)(unsafe.Add(a, _consts[59]))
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
	aa = Fn11757(m, Z, p)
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
	V = Fn10203(m)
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
	Fn10237(m, e)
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
	F = Fn11465(m, E)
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
	ay = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9570(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10956(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12111(m, Q, 8662916, Q)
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
	k = Fn10223(m, T, U, 512)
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
	Fn10266(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn10285(m, c)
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
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(au-t) < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = t + s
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
	ac = Fn11794(m, d, y, 0)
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
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn10260(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, _consts[62]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
	goto p
i:
	m.StepsLeft = b - 1
	Fn10261(m, c)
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
	av = Fn10228(m, s)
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
func Fn11348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, p, d, q, w, r, x, H, h, i, I, y, J, K, j, k int32
	var L, z, N, O, c, A, P, e, Q, R, s, S, T, U, V, B int32
	var W, f, g, X, Y, l, t, Z, C, aa, ab, D, ac, ad, ae, n int32
	var af, ag, o, u, ah, E, ai, aj, v, F, ak, al int32
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = l0 + G
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	w = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(w) < uint32(d) {
		goto f
	}
	r = w
g:
	x = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if H&4 != 0 {
		goto h
	}
	j = x + d*24
	k = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == r {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if O == 0 {
		goto k
	}
	c = j
	A = k + 1
l:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Q == 0 {
		n = e
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 10 {
		goto m
	}
	f = e
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 10 {
		goto o
	}
	l = c
p:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if C&65280 != 0 {
		goto q
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ab - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11380(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = aj + 28
d:
	m.StepsLeft = b
	return v
f:
	r = d
	goto g
e:
	m.StepsLeft = b - 1
	ak = Fn10296(m, l0, F)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	m.StepsLeft = b
	return ak
t:
	c = h
	A = i + 1
	goto l
h:
	h = x + d<<4
	i = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if K != 0 {
		goto t
	}
	h = h + 16
	i = i + 1
	goto u
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = l1 + I
	J = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if J != 1 {
		v = y
		goto d
	}
	F = y
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = l1 + L
	N = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if N == 1 {
		F = z
		goto e
	}
	v = z
	goto d
k:
	j = j + 24
	k = k + 1
	goto i
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af == 10 {
		goto w
	}
	o = c
x:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	if E&65280 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if S != 0 {
		goto y
	}
	B = s + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if W == 0 {
		n = B
		goto c
	}
	f = B
	goto n
y:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = b - 1
	Fn10277(m, e, c, 8, int32(uint32(U)>>31))
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Y + 8
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
	goto r
s:
	m.StepsLeft = b - 1
	Fn12035(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
w:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	o = ag + 8
	goto x
}
func Fn11484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = Fn11472(m, l0, 0)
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
	D = Fn11443(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	A = Fn11450(m, l0, 0)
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
	F = Fn11450(m, l0, 0)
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
	R = Fn11449(m, l0, 0)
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
	N = Fn9574(m, e<<4|8)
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
	I = Fn9524(m, e<<4|8)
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
	K = Fn9559(m)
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
func Fn11493(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9526(m, d)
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
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	aj = *(*int32)(unsafe.Add(a, _consts[65]))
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
	w = Fn11997(m, l1+16, U)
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
	Fn26300(m, d)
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
func Fn11542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ap, c, l, aq, G, H, ar, I, J, n, K, L, as, at, au int32
	var k, N, av, o, O, P, Q, R, aw, S, T, U, h, p, ax, ay int32
	var az, V, aA, aB, aC, e, W, X, aD, Y, Z, aa, ab, ac, q, r int32
	var f, aE, ad, s, aF, ae, aG, t, aH, aI, af, u, aJ, ag, aK, ah int32
	var aL, d, aM, g, ai, v, w, x, y, aN, aO, aj, ak, z, aP, aQ int32
	var i, A, aR, al, aS, aT, aU, aV, B, am, j, C, an, ao, aW, D int32
	var aX, aY, aZ, a0, E int64
	F = 0
	ap = m.G0
	c = ap - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if l&256 != 0 {
		goto i
	}
	P = F
j:
	if l&4194304 != 0 {
		goto k
	}
	S = l3
	T = l3 + 8
l:
	U = int32(uint32(l)>>18) & 2
	h = S
	p = P
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if ax&8 != 0 {
		goto n
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a0
	V = c + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V)+7)))
	if aA&1 != 0 {
		goto o
	}
	e = 0
p:
	if e == 0 {
		C = p
		goto q
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	if base.I32_wrap_i64(int64(uint64(E)>>32))&4194304 != 0 {
		goto r
	}
	Y = c + 40
	Z = c + 48
s:
	aa = e + 16
	ab = 0
	ac = ab
	q = Y
	r = ab
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = *(*int32)(unsafe.Add(a, uint32(aE)+264))
	s = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != aF {
		goto b
	}
	ae = 16
	m.StepsLeft = b - 1
	aG = Fn11893(m, f+ae, s, ad+ae, s)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if aH&2 != 0 {
		ah = t
		goto d
	}
	d = t
c:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM == g {
		goto u
	}
v:
	if r == 0 {
		goto w
	}
	i = r
x:
	m.StepsLeft = b - 1
	A = Fn11540(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	al = 0
	if base.B2i32(A == al)|base.B2i32(i == al) != 0 {
		B = 1
		goto e
	}
	m.StepsLeft = b - 1
	aS = Fn11541(m, A, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		B = ac
		goto e
	}
	m.StepsLeft = b - 1
	Fn11579(m, A, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11579(m, i, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
y:
	j = 2
f:
	if U^j == 2 {
		D = j
		goto g
	}
	C = base.B2i32(j == -1) | p
q:
	an = h + 8
	if uint32(an) < uint32(T) {
		h = an
		p = C
		goto m
	}
	if C&1 != 0 {
		goto z
	}
	ao = U
A:
	D = ao
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
B:
	m.StepsLeft = b - 1
	Fn11579(m, N, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	D = 2
	goto g
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aq&64 != 0 {
		goto C
	}
	I = l1
	J = l1 + 8
D:
	n = I
	K = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aX
	L = c + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L)+7)))
	if as&1 != 0 {
		goto F
	}
	k = 0
G:
	if k != 0 {
		goto H
	}
	o = K
I:
	O = n + 8
	if uint32(O) < uint32(J) {
		n = O
		K = o
		goto E
	}
	P = o
	goto j
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = G + 4
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	I = H
	J = H + ar<<3
	goto D
F:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	au = Fn11539(m, l0, at)
	a = m.M
	b = m.StepsLeft
	k = au
	goto G
H:
	m.StepsLeft = b - 1
	N = Fn11540(m, l0, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N != 0 {
		goto B
	}
	o = 1
	goto I
a:
	m.StepsLeft = b
	return 0
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = Q + 4
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R
	T = R + aw<<3
	goto l
n:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	m.StepsLeft = b - 1
	ay = Fn11542(m, l0, c+24, l2, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = ay
	goto f
o:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	aC = Fn11539(m, l2, aB)
	a = m.M
	b = m.StepsLeft
	e = aC
	goto p
r:
	W = base.I32_wrap_i64(E)
	X = W + 4
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = X
	Z = X + aD<<3
	goto s
J:
	j = 0 - B&1
	goto f
e:
	am = q + 8
	if uint32(am) < uint32(Z) {
		ac = B
		q = am
		r = i
		goto t
	}
	goto J
d:
	aL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aL
	goto c
b:
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+260))
	u = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != aJ {
		d = f
		goto c
	}
	ag = 16
	m.StepsLeft = b - 1
	aK = Fn11893(m, f+ag, u, af+ag, u)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		d = f
		goto c
	}
	ah = l0
	goto d
u:
	ai = d + 16
	if ai == aa {
		goto K
	}
	v = ai
	w = aa
	x = g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto M
	}
	y = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[2]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[2]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto L
	}
	z = aj - ak
h:
	if z == 0 {
		goto y
	}
	goto v
K:
	z = 0
	goto h
M:
	z = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto h
w:
	m.StepsLeft = b - 1
	aP = Fn11540(m, l2, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = aP
	goto x
z:
	ao = -1
	goto A
}
func Fn11548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, u, n, v, J, w, o, x, g, h, K, y, L, N, z int32
	var p, A, q, i, j, d, r, O, B, e, C, D, E, P, Q, R int32
	var S, T, U, V, f, W, X, Y, Z, aa, ab, s, k, ac, ad, ae int32
	var af, ag, ah, ai, t, l, aj, ak, al, F, G, H, am int32
	_ = X
	I = m.G0
	c = I - 96
	m.G0 = c
	u = l0 + 132
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n+(v|J)<<2)))
	if w == -1 {
		goto e
	}
	o = w + n
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == l2 {
		q = o
		goto f
	}
	g = o
	h = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(K != v) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if y != L {
		goto g
	}
	m.StepsLeft = b - 1
	N = Fn26273(m, h+16, l2+16, y)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		q = g
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto e
	}
	p = z + n
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l2 {
		g = p
		h = A
		goto h
	}
	q = p
f:
	i = q
i:
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == r {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B&32 != 0 {
		goto k
	}
	if l0 != r {
		goto l
	}
	e = B
	C = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = 7
	if uint32(e&E) < uint32(D&E) {
		goto n
	}
	if C|int32(uint32(e&4)>>2) == 0 {
		goto o
	}
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if P&4 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Q&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn11560(m, l1, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	switch R + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return base.B2i32(i == 0)
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if t&2 != 0 {
		goto s
	}
	if t&1 != 0 {
		goto t
	}
	if t&268435456 != 0 {
		goto u
	}
	l = 8485545
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = al
	if aj&1 != 0 {
		goto v
	}
	F = 8555228
w:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if e&4 != 0 {
		goto x
	}
	G = 8779564
y:
	if e&1 != 0 {
		goto z
	}
	H = G
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn12107(m, 64, 8524105, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s&2 != 0 {
		goto B
	}
	if s&1 != 0 {
		goto C
	}
	if s&268435456 != 0 {
		goto D
	}
	k = 8486012
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	m.StepsLeft = b - 1
	Fn12107(m, 64, 8472218, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z
	m.StepsLeft = b - 1
	Fn12107(m, 64, 8855781, c - -64)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 0
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = O
	C = base.B2i32(l0 != j)
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D & -268435457
	goto p
q:
	m.StepsLeft = b - 1
	U = Fn11556(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn9564(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b - 1
	X = Fn11485(m, U, c+80)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn11561(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
B:
	k = 8456767
	goto d
C:
	k = 8754745
	goto d
D:
	k = 8620493
	goto d
s:
	l = 8456185
	goto c
t:
	l = 8754529
	goto c
u:
	l = 8618468
	goto c
v:
	F = 9104394
	goto w
x:
	G = 8687025
	goto y
z:
	H = 8820998
	goto A
}
func Fn12179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, d, ae, b, e, af, ag, p, w, ah, ai, x, i, j, q int32
	var C, D, y, aj, ak, al, r, E, F, G, k, am, H, z, A, an int32
	var ao, ap, s, t, aq, ar, as, at, au, av, I, J, aw, B, K, L int32
	var h, l, u, ax, ay, N, O, az, aA, v, P, f, Q, R, S, aB int32
	var aC, T, U, V, W, X, aD, Y, aE, aF, aG, Z, aa, n, aH, aI int32
	var ab, ac, aJ, aK, o int32
	g = 0
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == g {
		p = g
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if af&3 != 0 {
		p = g
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = ag
e:
	if p|l2 == 0 {
		o = g
		goto a
	}
	w = 0
	if e == w {
		x = w
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ah&3 != 0 {
		x = w
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ai
f:
	i = ae
	j = p
	q = x
	C = g
	D = g
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = 0
	if b == y {
		r = y
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aj&3 != 0 {
		r = y
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = ak - al
g:
	E = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto p
	}
	F = 1073741823
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	G = 1073741823
	if uint32(G) <= uint32(r) {
		goto r
	}
	k = r
s:
	am = base.B2i32(uint32(k) < uint32(i))
	if uint32(k) < uint32(i) {
		goto t
	}
	H = i
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	if b == A {
		s = A
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if an&3 != 0 {
		s = A
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = ao + ap
h:
	t = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if aq&2 != 0 {
		goto v
	}
	if t == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+12))
	I = base.B2i32(l2 != 0) & E
	m.StepsLeft = c - 1
	J = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, av, s, d+12, q, d+8, I)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
	if I&base.B2i32(J == K) == K {
		h = J
		l = B
		goto k
	}
	if B != au {
		goto w
	}
	L = 0
x:
	h = L
	l = B
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ax&7 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ay-N) < uint32(u) {
		goto b
	}
	O = u + N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aA+O))) = uint8(az)
b:
	v = h >> 31 & h
	switch v + 4 {
	case 0:
		T = v
		goto l
	case 1, 4:
		goto y
	case 2:
		goto z
	default:
		U = v
		V = 1
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = V
	o = U
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 81
	o = v
	goto a
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if b == n {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aH&7 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aI-ab) < uint32(n) {
		goto c
	}
	ac = n + ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aK+ac))) = uint8(aJ)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	o = -1
	goto a
B:
	X = 0
	if base.B2i32(e == X)|base.B2i32(f == X) != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aD&3 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(Y) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y - f
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + f
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF - f
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = f + aG
	if uint32(Z) < uint32(f) {
		goto C
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	o = 0
	goto a
p:
	F = j
	goto q
r:
	k = G
	goto s
t:
	H = k
	goto u
v:
	if t == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	ar = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, d+12, q, d+8)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(d)+8))
		h = ar
		l = at
		goto k
	}
j:
	m.StepsLeft = c
	return 0
w:
	L = -2
	goto x
m:
	goto B
n:
	if W == 0 {
		i = i - u
		j = j - l
		q = l + q
		C = f
		D = P
		goto o
	}
	goto m
l:
	U = T
	V = 2
	goto A
y:
	P = u + D
	f = l + C
	if base.B2i32(am == 0)&base.B2i32(uint32(j) <= 1073741823) != 0 {
		goto m
	}
	Q = 0
	R = base.B2i32(h == -3)&base.B2i32(uint32(i) <= uint32(k)) | E&base.B2i32(Q <= h)
	if R != 0 {
		goto E
	}
	S = Q
F:
	if R|base.B2i32(h != -3) != 0 {
		W = S
		goto n
	}
	m.StepsLeft = c - 1
	aB = Fn12137(m, b, 4096)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto j
	}
	if 0 <= aB {
		W = 0
		goto n
	}
	T = -4
	goto l
E:
	S = 3
	goto F
C:
	aa = -1
	goto D
}
func Fn12241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aI, j, n, aa, k, aJ, p, ab, ac, ad, y, aK, aL, ae, aM int32
	var aN, aO, af, ag, d, aP, c, z, ah, ai, A, aj, ak, B, al, am int32
	var C, an, ao, D, ap, E, F, aq, ar, G, as, at, e, h, f, o int32
	var aQ, H, q, r, I, au, J, av, aw, K, s, L, t, ax, ay, az int32
	var N, O, u, aA, P, aB, aC, Q, g, i, aR, aD, aE, v, aS, R int32
	var S, aT, T, aU, aV, aF, aW, aX, aY, U, aZ, V, aG, w, a0, a1 int32
	var W, a2, a3, a4, a5, a6, X, Y, aH, x, a7, l int32
	Z = 0
	aI = m.G0
	j = aI - 32
	m.G0 = j
	n = -1
	if base.B2i32(l0 == Z)|base.B2i32(l1 == Z) != 0 {
		l = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k <= aa {
		goto h
	}
	af = aa
i:
	ag = 0
	if af != 0 {
		V = ag
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		V = ag
		goto e
	}
	aP = m.G0
	c = aP - 1024
	m.G0 = c
	if d != 0 {
		goto j
	}
	U = 0
k:
	m.G0 = c + 1024
	if U != 0 {
		V = U
		goto e
	}
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = n
c:
	m.G0 = j + 32
	m.StepsLeft = b
	return l
l:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8803484
	x = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 1, 114, 3, x, x, x, x, 8534201, j+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = n
	goto c
h:
	if k <= 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if aJ&8 != 0 {
		goto n
	}
	p = 20
o:
	if uint32(p) <= uint32(k) {
		goto l
	}
	ab = 1
	ac = int32(uint32(k+ab) >> (uint(ab) % 32))
	if uint32(p-ac) < uint32(k) {
		goto p
	}
	ad = ac + k
q:
	y = ad
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	ae = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aK, y<<2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ae == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = aO
	goto i
m:
	y = 5
	goto r
n:
	p = 40
	goto o
p:
	ad = p
	goto q
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = n
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aG == 2147483647 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(a1+W<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if W == 0 {
		goto u
	}
	X = aG
	Y = W
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = X
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = X + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + aH
	l = Y
	goto c
j:
	z = 1023
	if (c^d)&3 != 0 {
		goto w
	}
	if d&3 == 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	if ah == 0 {
		goto y
	}
	ai = 1
	A = c + ai
	aj = 1022
	ak = 0
	B = d + ai
	if base.B2i32(B&3 == ak)|0 == ak {
		goto z
	}
	e = aj
	h = B
	f = A
	o = 1
d:
	if o == 0 {
		Q = f
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 0 {
		goto A
	}
	if uint32(e) < 4 {
		s = e
		L = h
		t = f
		goto g
	}
	H = e
	q = h
	r = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	au = -2139062144
	if (16843008-I|I)&au != au {
		ax = H
		ay = q
		az = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	J = 4
	av = r + J
	aw = q + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		q = aw
		r = av
		goto B
	}
	s = K
	L = aw
	t = av
g:
	if s == 0 {
		Q = t
		goto f
	}
	ax = s
	ay = L
	az = t
C:
	N = ax
	O = ay
	u = az
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aA)
	if aA == 0 {
		goto E
	}
	P = 1
	aB = u + P
	aC = N - P
	if aC != 0 {
		N = aC
		O = O + P
		u = aB
		goto D
	}
	Q = aB
f:
	g = 0
	i = Q
b:
	if g != 0 {
		goto F
	}
G:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1023)) = uint8(aR)
	m.StepsLeft = b - 1
	aD = Fn26286(m, c)
	a = m.M
	b = m.StepsLeft
	aE = c + aD
	if aD != 0 {
		goto H
	}
	S = aE
I:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 47 {
		aF = 9004500
		goto J
	}
	T = S
K:
	if T == c {
		goto L
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aV)
M:
	aF = c
J:
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = aX
	goto k
w:
	s = z
	L = d
	t = c
	goto g
x:
	e = z
	h = d
	f = c
	o = 1
	goto d
y:
	g = z
	i = c
	goto b
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(al)
	if al == 0 {
		g = aj
		i = A
		goto b
	}
	am = 2
	C = c + am
	an = 1021
	ao = 0
	D = d + am
	if base.B2i32(D&3 == ao)|0 != ao {
		e = an
		h = D
		f = C
		o = 1
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ap)
	if ap == 0 {
		g = an
		i = C
		goto b
	}
	E = 3
	F = c + E
	aq = 1020
	ar = 0
	G = d + E
	if base.B2i32(G&E == ar)|0 != ar {
		e = aq
		h = G
		f = F
		o = 1
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(as)
	if as == 0 {
		g = aq
		i = F
		goto b
	}
	at = 4
	e = 1019
	h = d + at
	f = c + at
	o = 1
	goto d
A:
	g = e
	i = f
	goto b
E:
	g = N
	i = u
	goto b
F:
	base.MemoryFill(m, i, int32(0), g)
	goto G
H:
	v = aE
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS == 47 {
		T = v
		goto K
	}
	R = v - 1
	if uint32(c) < uint32(R) {
		v = R
		goto N
	}
	S = R
	goto I
L:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aU)
	goto M
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = 9065549
	w = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 1, 114, 3, w, w, w, w, 8534201, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = n
	goto c
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a3 = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = V
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	X = a6
	Y = a5
	goto v
}
func Fn12272(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, ab, c, u, v, ac, e, n, ad, ae, i, af, o, w, x int32
	var y, z, ag, ah, ai, A, B, p, C, aj, ak, D, q, E, F, al int32
	var G, H, I, am, j, J, K, L, an, N, O, ao, P, ap, aq, d int32
	var k, ar, as, Q, r, R, S, T, s, U, g, V, at, W, au, av int32
	var X, t, Y, Z, l, aw, ax, f, ay, az, aA, aB, aC int32
	_ = aB
	aa = m.G0
	h = aa - 16
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u & -9
	if u&2 == 0 {
		goto c
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j <= 0 {
		goto g
	}
	J = 1
	K = j - J
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != J {
		goto h
	}
	N = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = L + K<<2
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = ao
j:
	m.StepsLeft = b - 1
	Fn12339(m, P)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if k != 0 {
		goto k
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto m
	}
	r = l0 + 468
n:
	R = -1
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = S + aq
	if uint32(T) < uint32(S) {
		goto o
	}
	s = T
p:
	U = s + 20
	if uint32(U) < uint32(s) {
		goto q
	}
	g = U
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(V == 0)|base.B2i32(uint32(g) < 1000001) != 0 {
		f = d
		goto b
	}
	if g != -1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = 9096503
	l = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 1, 114, 3, l, l, l, l, 8534201, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = ax
b:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if ay&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 249 < az-aA {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ac
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = ad - ae
	if uint32(i) < 81 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	o = Fn12136(m, af, i-80)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto u
	}
	z = i
v:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	Fn12148(m, ag, e, z)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	ah = Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto c
	}
	A = -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = C + (aj - ak)
	if uint32(D) < uint32(C) {
		goto w
	}
	q = D
x:
	E = B + q
	if uint32(E) < uint32(B) {
		goto y
	}
	F = E
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al == 5 {
		goto A
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am | 2
	goto f
u:
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	x = w + o
	if uint32(x) < uint32(w) {
		goto C
	}
	y = x
D:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	z = i - o
	goto v
C:
	y = -1
	goto D
a:
	m.StepsLeft = b
	return
w:
	q = A
	goto x
y:
	F = A
	goto z
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	H = q + G
	if uint32(H) < uint32(G) {
		goto E
	}
	I = H
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = I
	goto B
E:
	I = -1
	goto F
g:
	P = 0
	goto j
h:
	an = *(*int32)(unsafe.Add(a, uint32(L+j<<2-8)))
	N = an
	goto i
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	if ar&2 != 0 {
		f = d
		goto b
	}
	goto l
m:
	r = k + 76
	goto n
o:
	s = R
	goto p
q:
	g = R
	goto r
s:
	at = base.I32_div_u_s(g, V)
	W = -1
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = Q + (au - av)
	if uint32(X) < uint32(Q) {
		goto G
	}
	t = X
H:
	Y = t + as
	if uint32(Y) < uint32(t) {
		goto I
	}
	Z = Y
J:
	if uint32(at) <= uint32(Z) {
		f = d
		goto b
	}
	goto t
G:
	t = W
	goto H
I:
	Z = W
	goto J
}
func Fn12277(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, i, g, h, p, w, x, y, z, A, B, e, d int32
	var C, D, E, F, G, H, I, J, q, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, al, j, am, an, ao, t, k, u, l, ap, aq int32
	var ar, v, as, at, au int32
	_, _, _, _, _ = z, N, P, W, aq
	n = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = o
	i = o
	g = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == 32 {
		goto c
	}
	if 2 <= uint32((h-9)&255) {
		goto i
	}
	if h != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w + p
j:
	t = g + 1
	if t < g {
		goto k
	}
	k = t
l:
	u = 1
	l = f + u
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap != 0 {
		f = l
		i = i + u
		g = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	aq = Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = k
	goto g
m:
	m.StepsLeft = b - 1
	Fn12325(m, l0, 34, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	goto m
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao + 1
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if g < 5 {
		e = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if x&64 != 0 {
		e = c
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < y-i {
		e = c
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 101 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D != 110 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 99 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if F != 111 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G != 100 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H != 105 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if I != 110 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if J != 103 {
		goto b
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + q
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	P = Fn12245(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != 61 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn12330(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn12245(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch aa - 34 {
	case 0:
		goto r
	default:
	case 5:
		goto s
	}
	m.StepsLeft = b - 1
	Fn12325(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	if h != 13 {
		goto n
	}
	goto c
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	N = Fn12327(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn12325(m, l0, 75, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn12330(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12338(m, l0, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn12330(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn12279(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 39 {
		j = s
		goto f
	}
	v = s
	goto e
r:
	m.StepsLeft = b - 1
	Fn12330(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn12279(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 34 {
		j = r
		goto f
	}
	v = r
	goto e
k:
	k = 2147483647
	goto l
}
func Fn12670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, c, s, y, e, t, z, A, l, B, d, n, f, C, g int32
	var D, E, o, F, G, H, u, I, q, J, i, K, L, N, O, P int32
	var Q, R, S, h, T, U, p, V, j, W, X, Y, Z, aa, ab, v int32
	var w, ac, ad, r int32
	k = 0
	x = m.G0
	c = x - 80
	m.G0 = c
	if l3 == k {
		d = k
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn12483(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if s != 0 {
		d = s
		n = k
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l2
	t = 1
	m.StepsLeft = a - 1
	z = Fn12209(m, e, e, e, e, l0, 20, 1650, 2, e, l2, l3, e, e, 9099515, c - -64)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		d = e
		n = t
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn12199(m, l, l, l, 20, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = e
	n = t
b:
	m.StepsLeft = a - 1
	f = Fn12483(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	if n == 0 {
		goto i
	}
d:
	if d != 0 {
		goto j
	}
k:
	u = 0
	if f != 0 {
		v = f
		w = u
		goto e
	}
	r = u
f:
	m.G0 = c + 80
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
e:
	ac = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = w
	goto f
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	q = Fn12470(m, I, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn12512(m, f, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	h = 0
	m.StepsLeft = a - 1
	T = Fn12209(m, h, h, h, h, l0, 20, 1651, 2, h, l2, l4, f, h, 9075122, c+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		j = h
		goto c
	}
	p = 0
	m.StepsLeft = a - 1
	Fn12199(m, p, p, p, 20, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = h
c:
	if d != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
g:
	if i == 0 {
		r = j
		goto f
	}
	v = i
	w = j
	goto e
h:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	D = Fn12209(m, g, g, g, g, l0, 20, 1650, 2, g, l2, l4, g, g, 9099515, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 <= D {
		goto d
	}
	o = 0
	m.StepsLeft = a - 1
	Fn12199(m, o, o, o, 20, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
j:
	G = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	L = *(*int32)(unsafe.Add(b, _consts[69]))
	if 2 <= L {
		goto p
	}
q:
	m.StepsLeft = a - 1
	R = Fn12657(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto c
p:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l2
	m.StepsLeft = a - 1
	Fn12655(m, 9099922, c+32)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	m.StepsLeft = a - 1
	Fn12655(m, 9099970, c+48)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn12657(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
	goto c
m:
	W = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	aa = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, h, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, e, I, J, c, i, j, K, L, N, O, P, Q, R, k, S int32
	var T, U, V, W, X, Y, d, f, l, Z, aa, ab, ac, ad, n, o int32
	var ae, af, ag, ah, ai, p, aj, ak, al, g, am, an, ao, q, r, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s, u, w, z, B, E, G, I, K, N, Q, U, X, ab, af, aj
	_, _, _ = am, aq, as
	m.StepsLeft = a - 1
	s = Fn12585(m, l0, 10, 9057988)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if h != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn12614(m, l0, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn12585(m, l0, 1, 9062011)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	switch D - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2, 3:
		goto l
	default:
	}
b:
	m.StepsLeft = a - 1
	as = Fn12585(m, l0, 2, 9094430)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	u = Fn12614(m, l0, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn12585(m, l0, 1, 8949356)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
l:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn12585(m, l0, 1, 9029476)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	switch i - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
d:
	d = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(l-3) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)))
	if Z == l {
		goto r
	}
s:
	m.StepsLeft = a - 1
	ab = Fn12585(m, l0, 1, 9029323)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+4))
	n = 2
	o = ad - n
	if uint32(o) <= uint32(n) {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d != ah {
		d = f
		goto q
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)))
	switch ai - 3 {
	case 0:
		p = 9061604
		goto g
	case 1:
		goto v
	default:
	}
w:
	al = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = al
e:
	if g != e {
		c = g
		goto m
	}
	m.StepsLeft = a - 1
	am = Fn12585(m, l0, 1, 9029323)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = 2
	r = ao - q
	if uint32(q) < uint32(r) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[70])))
	m.StepsLeft = a - 1
	aq = Fn12585(m, l0, 1, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	G = Fn12585(m, l0, 3, 8840308)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	E = Fn12585(m, l0, 5, 8839396)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	X = Fn12585(m, l0, 7, 8927039)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
p:
	if c == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if k == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	if S == i {
		goto x
	}
y:
	m.StepsLeft = a - 1
	U = Fn12585(m, l0, 1, 9029476)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = W
	goto e
o:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j != 0 {
		goto z
	}
A:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Q = Fn12614(m, l0, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = a - 1
	K = Fn12614(m, l0, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn12585(m, l0, 1, 8949356)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto A
x:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if T == 1 {
		goto c
	}
	goto y
r:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aa == 1 {
		goto f
	}
	goto s
t:
	ae = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[70])))
	m.StepsLeft = a - 1
	af = Fn12585(m, l0, 1, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
g:
	m.StepsLeft = a - 1
	aj = Fn12585(m, l0, 3, p)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
v:
	p = 9054808
	goto g
}
func Fn12888(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, d, s, h, i, t, u, Y, j, v, Z int32
	var aa, ab, ac, w, ad, k, l, x, n, ae, af, ag, ah, ai, y, z int32
	var A, o, B, C, aj, p, ak, al, am, an, ao, ap, q, D, aq, E int32
	var ar, as, F, at, au, c, e, G, H, I, J, av, K, L, aw, f int32
	var N, O, P, Q, R, ax, S, ay, r, az, aA, aB, aC int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if y != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if F != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if c != 0 {
		goto m
	}
n:
	aB = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < s {
		goto o
	}
	n = d
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
o:
	h = 0
	i = d
	t = s
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = *(*int32)(unsafe.Add(a, uint32(Y+h)))
	if j != 0 {
		goto r
	}
	k = i
	l = t
s:
	x = u + 1
	if x < l {
		h = h + 4
		i = k
		t = l
		u = x
		goto q
	}
	n = k
	goto p
r:
	v = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if v != 0 {
		goto t
	}
u:
	ab = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	k = w
	l = ad
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto u
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < z {
		goto v
	}
	E = y
w:
	ar = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto j
v:
	A = 0
	o = A
	B = z
	C = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	if p != 0 {
		goto y
	}
	q = B
z:
	D = C + 1
	if D < q {
		o = o + 4
		B = q
		C = D
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	E = aq
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = ap
	goto z
k:
	at = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		r = c
		goto b
	}
	G = 1
	H = e - G
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	I = c + H<<2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if e != G {
		goto A
	}
	K = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	if J == 0 {
		r = c
		goto b
	}
	L = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn12780(m, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f <= 0 {
		goto D
	}
	N = 1
	O = f - N
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Q = P + O<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if f != N {
		goto E
	}
	S = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S
	if R != 0 {
		L = R
		goto C
	}
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = ay
b:
	az = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto n
A:
	av = *(*int32)(unsafe.Add(a, uint32(c+e<<2-8)))
	K = av
	goto B
E:
	ax = *(*int32)(unsafe.Add(a, uint32(P+f<<2-8)))
	S = ax
	goto F
}
func Fn12945(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, d, B, C, o, D, c, E, F, G, H, I, J, p, g int32
	var K, q, L, j, N, r, h, O, P, Q, R, S, T, k, s, t int32
	var U, V, u, W, v, X, f, Y, w, Z, aa, e, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, l, x, an, ao, y, ap, aq, i int32
	var z int32
	n = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	m.StepsLeft = b - 1
	B = Fn13090(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	if base.B2i32(l0 == n)|base.B2i32(B < o) == o {
		goto f
	}
	z = n
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	p = 0
	base.MemoryFill(m, c, p, int32(84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	if g == p {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto j
	}
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	S = Fn12947(m, l0, h, O, P, Q, R, h, h, h, d+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	switch S + 1 {
	case 0:
		goto b
	case 1:
		goto l
	default:
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al == 0 {
		i = c
		goto d
	}
m:
	m.StepsLeft = b - 1
	Fn12921(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == l {
		i = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn12928(m, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	i = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	z = i
	goto g
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8693147, 8788087)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12199(m, G, H, I, 16, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = b - 1
	Fn12921(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	j = Fn12946(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	r = j
	goto k
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ac = Fn12948(m, l0, c, k)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	af = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	aj = Fn12949(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s != 0 {
		goto q
	}
	e = 0
	m.StepsLeft = b - 1
	Fn12934(m, l0, 1757, e, e, 8748884, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
q:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	m.StepsLeft = b - 1
	Fn12944(m, d+12, l0, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	u = Fn12633(m, V, 9031408)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	m.StepsLeft = b - 1
	v = Fn12633(m, u, 9098128)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	f = 0
	m.StepsLeft = b - 1
	Fn12935(m, l0, 2, 1757, f, f, v, s, f, f, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = b - 1
	Fn12928(m, y)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto o
}
func Fn13240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, Y, o, Z, y, aa, z, ab, ac, A, ad, ae, h, B int32
	var C, D, E, F, p, af, G, H, i, I, d, j, J, ag, ah, ai int32
	var e, K, L, N, aj, O, P, f, Q, ak, k, l, al, am, an, ao int32
	var ap, R, S, T, U, q, r, s, t, u, v, aq, V, W, w, X int32
	var x, ar, as, at, au, av, aw, ax int32
	n = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	if l0 == n {
		goto b
	}
	if l1 != 2 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 1 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if aa == 4 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn13234(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad == 4 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8706483
	m.StepsLeft = b - 1
	Fn13175(m, l0, 11, 9075594, g+-48)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8476838
	m.StepsLeft = b - 1
	Fn13175(m, l0, 12, 9075594, g+-16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8544695
	m.StepsLeft = b - 1
	Fn13175(m, l0, 23, 9075594, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if R == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = Fn26286(m, R)
	a = m.M
	b = m.StepsLeft
	T = 0
	if T < S {
		goto p
	}
	U = T
q:
	q = U
r:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if base.B2i32(r == s)|base.B2i32(q <= 0) != 0 {
		goto e
	}
	if r == 0 {
		goto s
	}
	if s == 0 {
		goto t
	}
	t = r
	u = s
	v = q - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = aq - V
	if W != 0 {
		X = W
		goto v
	}
	if v == 0 {
		goto e
	}
	w = 1
	if V != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto u
	}
e:
	X = 0
v:
	x = X
f:
	m.StepsLeft = b - 1
	ar = Fn13239(m, l0, base.B2i32(x == 0))
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13179(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13180(m, au, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13180(m, aw, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13180(m, al, k)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13180(m, an, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8706483
	m.StepsLeft = b - 1
	Fn13175(m, l0, 11, 9075594, g+-32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	I = H + i<<2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == j {
		e = i
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag == 4 {
		e = i
		goto h
	}
	m.StepsLeft = b - 1
	Fn13234(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ai
h:
	if e <= 0 {
		k = j
		l = d
		goto c
	}
	K = 1
	L = e - K
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != K {
		goto w
	}
	O = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = N + L<<2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if f == Q {
		k = j
		l = d
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == 4 {
		goto n
	}
	k = f
	l = d
	goto c
i:
	af = *(*int32)(unsafe.Add(a, uint32(p+E<<2-8)))
	G = af
	H = p
	i = F
	goto g
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto y
	}
	B = 1
	C = h - B
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == B {
		G = n
		H = D
		i = 0
		goto g
	}
	E = h
	F = C
	p = D
	goto i
l:
	z = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = o
	F = z
	p = ab
	goto i
y:
	k = 0
	l = n
	goto c
w:
	aj = *(*int32)(unsafe.Add(a, uint32(N+e<<2-8)))
	O = aj
	goto x
o:
	q = 0
	goto r
p:
	U = S
	goto q
s:
	x = -1
	goto f
t:
	x = 1
	goto f
}
func Fn13410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, s, ae, i, t, af, ag, u, f, v, d, w, x, ah, g, ai int32
	var aj, j, y, z, k, A, ak, B, C, D, E, F, G, H, I, h int32
	var J, K, L, al, N, am, O, P, e, l, n, Q, o, R, S, p int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, an, q, r, ao, ap, c int32
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	s = Fn13409(m, l0, l1, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if s != 0 {
		c = s
		goto a
	}
	i = 1024
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = i
	t = l2 + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = t
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = i
	f = l0 + 288
	v = ag
	d = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = v
	if u == 0 {
		goto d
	}
	z = f
	k = d
e:
	m.StepsLeft = b - 1
	A = Fn13888(m, l0+232, 4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if A == C {
		u = D
		f = z
		v = B
		d = k
		goto c
	}
	E = D
	F = A
	G = B
	H = k
f:
	I = E
	h = F
	J = H
	K = base.B2i32(G == 0)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	L = J - I
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
	if 2147483647 <= uint32(L+l3) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if al == 0 {
		goto i
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = P
	if base.B2i32(h == 1)&K == P {
		c = h
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 16384 < uint32(l) {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n&15 != 8 {
		c = e
		goto a
	}
	Q = n & 240
	if 112 < uint32(Q) {
		c = e
		goto a
	}
	o = int32(uint32(n) >> 4)
	R = int32(128) << (uint(o) % 32)
	if uint32(R) < uint32(l) {
		c = e
		goto a
	}
	S = o << 12
	p = o - 1
	T = Q + 8
	U = S ^ -2048
	V = S | 2048
	W = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = T - 16
	Y = 4096
	Z = U + Y
	aa = V - Y
	if p == 0 {
		goto l
	}
	ab = 1
	ac = int32(uint32(W) >> (uint(ab) % 32))
	if uint32(l) <= uint32(ac) {
		p = p - ab
		T = X
		U = Z
		V = aa
		W = ac
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(X)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	q = an & 224
	r = 31
	ao = base.I32_div_u_s(q+aa, r)
	ap = q | (q - ao*r - Z) ^ r
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(ap)
	c = e
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
d:
	w = 0
	if l3+d < w {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == 0 {
		goto n
	}
	j = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = j + 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = y
	z = j
	k = y + d
	goto e
m:
	E = w
	F = -4
	G = 0
	H = d
	goto f
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	g = Fn13330(m, l0, ah+4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		j = g
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	I = aj
	h = -4
	J = d
	K = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8657532
	m.StepsLeft = b
	return -4
i:
	N = h + 7
	if uint32(N) <= 9 {
		goto p
	}
	O = 8747028
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = O
	goto j
p:
	am = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[72])))
	O = am
	goto q
}
func Fn13566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, W, X, Y, Z, aa, ab, ac, ad, a1, k, ae, af, ag, ah int64
	var ai, aj, B, ak, al, a2, c int64
	var a3, d, e, am, a4, a5, l, an, C, a6, a7, r, ao, s, a8, ap int32
	var a9, aq, ba, bb, bc, bd, n, ar, be, bf, as, D, t, bg, g, at int32
	var E, bh, bi, u, au, v, bj, av, bk, aw, bl, bm, bn, F, bo, G int32
	var H, I, bp, ax, bq, w, ay, o, br, az, bs, aA, bt, bu, bv, aB int32
	var bw, bx, by, x, bz, bA, bB, aC, J, K, h, aD, bC, aE, aF, aG int32
	var bD, aH, bE, bF, bG, bH, bI, bJ, L, aI, bK, bL, N, bM, p, aJ int32
	var bN, bO, aK, i, bP, j, aL, O, bQ, bR, y, aM, z, bS, aN, bT int32
	var aO, bU, bV, bW, P, bX, Q, R, S, bY, aP, bZ, A, aQ, q, b0 int32
	var aR, b1, aS, b2, b3, b4, aT, b5, T, aU, b6, aV, U, aW, aX, b7 int32
	var b8, aY, aZ, b9, a0, ca, cb int32
	f = 0
	a3 = m.G0
	d = a3 - 128
	m.G0 = d
	switch l4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		c = f
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	case 14:
		goto m
	}
	m.StepsLeft = b - 1
	a2 = Fn13561(m, l0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	c = a2
a:
	m.G0 = d + 128
	m.StepsLeft = b
	return c
l:
	if l1 == 0 {
		c = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aZ = Fn26286(m, aY)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto n
	}
o:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn26300(m, b9)
	a = m.M
	b = m.StepsLeft
	a0 = l1 + 16
	ca = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	Fn26300(m, ca)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	m.StepsLeft = b - 1
	Fn26300(m, l1)
	a = m.M
	b = m.StepsLeft
	c = f
	goto a
k:
	aX = l1 + 16
	if 8 <= uint64(l3) {
		goto p
	}
	al = -1
q:
	c = al
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = -4294967276
	aU = 16
	*(*int64)(unsafe.Add(a, uint32(d+aU))) = 21474836484
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	b6 = m.G0
	aV = b6 - aU
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d
	U = d
	B = int64(1) << (uint(base.I64_extend_i32_u(int32(22))) % 64)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = U + 4
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	ak = int64(*(*int32)(unsafe.Add(a, uint32(U))))
	if 0 <= ak {
		U = aW
		B = B | int64(1)<<(uint(ak)%64)
		goto r
	}
	c = B
	goto a
j:
	b5 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(b5)
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ai | 128
	if ai&8 == 0 {
		c = f
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(aj) <= 11 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aj - 12
	c = f
	goto a
i:
	m.StepsLeft = b - 1
	k = Fn13569(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if k < 0 {
		goto t
	}
	i = l1 + 4
	bP = m.G0
	j = bP - 16
	m.G0 = j
	if k == 0 {
		goto c
	}
	if l2 == 0 {
		goto u
	}
	P = l1 + 12
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = l2
	R = l2
	ag = k
	S = bX
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aP = bY ^ int32(uint32((S|2)*(S&65533^3))>>8)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aP)
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	A = -1
	aQ = j + 15
	q = 1
	m.StepsLeft = b - 1
	b0 = Fn13882(m, bZ^A, aQ, q)
	a = m.M
	b = m.StepsLeft
	aR = b0 ^ A
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = (b1+aR&255)*134775813 + q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aS
	b2 = int32(uint32(aS) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	b4 = Fn13882(m, b3^A, aQ, q)
	a = m.M
	b = m.StepsLeft
	aT = b4 ^ A
	*(*int32)(unsafe.Add(a, uint32(P))) = aT
	ah = ag - 1
	if ah != 0 {
		Q = Q + q
		R = R + q
		ag = ah
		S = aT
		goto v
	}
c:
	m.G0 = j + 16
	c = k
	goto a
h:
	e = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 878082192
	*(*int64)(unsafe.Add(a, uint32(e))) = 2541551403134113400
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a4 = Fn26286(m, am)
	a = m.M
	b = m.StepsLeft
	V = base.I64_extend_i32_u(a4)
	a5 = m.G0
	l = a5 - 16
	m.G0 = l
	if V == 0 {
		goto w
	}
	an = l1 + 12
	C = am
	W = V
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	r = -1
	ao = l + 15
	s = 1
	m.StepsLeft = b - 1
	a8 = Fn13882(m, a7^r, ao, s)
	a = m.M
	b = m.StepsLeft
	ap = a8 ^ r
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = (a9+ap&255)*134775813 + s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	ba = int32(uint32(aq) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	bc = Fn13882(m, bb^r, ao, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an))) = bc ^ r
	X = W - 1
	if base.B2i32(X == 0) == 0 {
		C = C + s
		W = X
		goto x
	}
w:
	m.G0 = l + 16
	m.StepsLeft = b - 1
	Y = Fn13569(m, l0, d+116, 12)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if Y < 0 {
		goto y
	}
	if Y != 12 {
		goto z
	}
	t = d + 116
	Z = 12
	bg = m.G0
	g = bg - 16
	m.G0 = g
	if t == 0 {
		goto A
	}
	F = l1 + 12
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	G = t
	H = t
	ac = Z
	I = bo
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ax = bp ^ int32(uint32((I|2)*(I&65533^3))>>8)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ax)
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	w = -1
	ay = g + 15
	o = 1
	m.StepsLeft = b - 1
	br = Fn13882(m, bq^w, ay, o)
	a = m.M
	b = m.StepsLeft
	az = br ^ w
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = (bs+az&255)*134775813 + o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aA
	bt = int32(uint32(aA) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	bv = Fn13882(m, bu^w, ay, o)
	a = m.M
	b = m.StepsLeft
	aB = bv ^ w
	*(*int32)(unsafe.Add(a, uint32(F))) = aB
	ad = ac - 1
	if ad != 0 {
		G = G + o
		H = H + o
		ac = ad
		I = aB
		goto B
	}
C:
	m.G0 = g + 16
	m.StepsLeft = b - 1
	bw = Fn13574(m, l0, d+48)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw < 0 {
		c = f
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if by&32 == 0 {
		c = f
		goto a
	}
	x = d + 44
	m.StepsLeft = b - 1
	bz = Fn13555(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz <= 0 {
		goto D
	}
E:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+127)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	if aI == bK {
		c = f
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+99)))
	if bL == aI {
		c = f
		goto a
	}
	N = l1 + 16
	if N != 0 {
		goto F
	}
d:
	c = -1
	goto a
b:
	m.StepsLeft = b
	return 0
y:
	n = l1 + 16
	if l0 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	ar = Fn13542(m, l0)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = bf
H:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = as
e:
	c = -1
	goto a
G:
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 18
	as = 0
	goto H
z:
	D = l1 + 16
	if D != 0 {
		goto I
	}
J:
	c = -1
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 17
	goto J
A:
	at = l1 + 12
	E = t
	aa = Z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	u = -1
	au = g + 15
	v = 1
	m.StepsLeft = b - 1
	bj = Fn13882(m, bi^u, au, v)
	a = m.M
	b = m.StepsLeft
	av = bj ^ u
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = (bk+av&255)*134775813 + v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aw
	bl = int32(uint32(aw) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	bn = Fn13882(m, bm^u, au, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at))) = bn ^ u
	ab = aa - 1
	if base.B2i32(ab == 0) == 0 {
		E = E + v
		aa = ab
		goto K
	}
	goto C
D:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if bB&16 == 0 {
		c = f
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+88))
	aC = l1 + 16
	J = m.G0
	K = J + -64
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+56)) = a1
	m.StepsLeft = b - 1
	h = Fn26148(m, J+-8, J+-56)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto L
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aE <= 79 {
		goto M
	}
	aG = aE
N:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = 5
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = bD<<(uint(aH)%32) + bE<<11 + int32(uint32(bF)>>1)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bJ = bH + (aG<<9 + bI<<(uint(aH)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(bJ)
	L = 0
f:
	m.G0 = K - -64
	if L < 0 {
		goto d
	}
	goto E
L:
	*(*int32)(unsafe.Add(a, uint32(x))) = 2162688
	aD = -1
	if aC == 0 {
		L = aD
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	Fn13463(m, aC, 18, bC)
	a = m.M
	b = m.StepsLeft
	L = aD
	goto f
M:
	aF = 80
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aF
	aG = aF
	goto N
F:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = 27
	goto d
t:
	p = l1 + 16
	if l0 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aJ = Fn13542(m, l0)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = bO
P:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aK
g:
	c = -1
	goto a
O:
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 18
	aK = 0
	goto P
u:
	aL = l1 + 12
	O = l2
	ae = k
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	y = -1
	aM = j + 15
	z = 1
	m.StepsLeft = b - 1
	bS = Fn13882(m, bR^y, aM, z)
	a = m.M
	b = m.StepsLeft
	aN = bS ^ y
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = (bT+aN&255)*134775813 + z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aO
	bU = int32(uint32(aO) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	bW = Fn13882(m, bV^y, aM, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL))) = bW ^ y
	af = ae - 1
	if base.B2i32(af == 0) == 0 {
		O = O + z
		ae = af
		goto Q
	}
	goto c
s:
	T = l1 + 16
	if T != 0 {
		goto R
	}
S:
	c = -1
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = 33
	goto S
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b8
	al = 8
	goto q
n:
	base.MemoryFill(m, aY, int32(0), aZ)
	goto o
}
func Fn13972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, c, w, x, f, L, y, N, O, q, g, z, h, r, A int32
	var i, P, Q, R, B, s, j, S, T, U, C, k, t, u, D, l int32
	var V, W, X, E, n, F, Y, d, o, Z, aa, G, H, ab, v, ac int32
	var p, ad, ae, I, J int32
	e = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	if l0 == e {
		goto f
	}
	w = 8767860
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch x - 109 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = w
		goto b
	case 9:
		goto h
	default:
	}
	if x != 186 {
		f = w
		goto b
	}
g:
	f = 8792452
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn13920(m, 21, 8550199, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 152486
	*(*int32)(unsafe.Add(a, uint32(c))) = 8692014
	y = 21
	m.StepsLeft = b - 1
	Fn13920(m, y, 8838207, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	J = y
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	if O == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	F = Fn14140(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
o:
	v = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if ac == v {
		I = v
		goto p
	}
	p = v
c:
	m.StepsLeft = b - 1
	ad = Fn13983(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = ad
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 0
	J = I
	goto j
h:
	if l1 != 0 {
		goto k
	}
	goto i
f:
	f = 8891610
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	q = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		n = q
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 1 {
		goto q
	}
	u = q
	D = e
r:
	l = *(*int32)(unsafe.Add(a, uint32(z+D<<4)+4))
	if l == 0 {
		n = u
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X != 0 {
		goto s
	}
	E = u
t:
	n = E
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(n)
	goto m
q:
	h = z + 20
	r = q
	A = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i != 0 {
		goto v
	}
	s = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j != 0 {
		goto x
	}
	k = s
y:
	t = A + 2
	if g&2147483646 != t {
		h = h + 32
		r = k
		A = t
		goto u
	}
	if g&1 == 0 {
		n = k
		goto d
	}
	u = k
	D = t
	goto r
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R != 0 {
		goto z
	}
	B = r
A:
	s = B
	goto w
z:
	B = 0
	goto A
x:
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if U != 0 {
		goto B
	}
	C = s
C:
	k = C
	goto y
B:
	C = 0
	goto C
s:
	E = 0
	goto t
n:
	d = F
	o = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if Z != 0 {
		p = d
		goto c
	}
	if base.B2i32(d != 513)|base.B2i32(25 <= o) == 0 {
		goto E
	}
	if d != 17 {
		p = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn14141(m, l0, -1, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		G = 1
		goto e
	}
	p = 17
	goto c
e:
	m.StepsLeft = b - 1
	H = Fn14140(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if H != 0 {
		d = H
		o = G
		goto D
	}
	goto o
E:
	G = o + 1
	goto e
}
func Fn14232(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, N, l, h, O, e, n, P, Q, o, R, p int64
	var S, c, q, T, U, r, V, s, i, W, X, t, Y, u, v, w int32
	var Z, aa, x, ab, y, z, A, ac, ad, B, ae, C, D, af, ag, E int32
	var ah, ai, F, aj, G, H, g, I, J, f, ak, al, K, L, d int32
	j = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if k == j {
		goto c
	}
	l = 1
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	O = base.I64_div_s(k-l, h)
	e = (O + l) * h
	n = h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = e
	if l2 < e+n {
		d = 101
		goto a
	}
	if l1 == 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	r = m.T0[U].(func(*base.Module, int32, int32, int32, int64) int32)(m, q, c+4, 8, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if r != 0 {
		d = r
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+4))
	if Q != -2926318169871755815 {
		d = 101
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = c + 12
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.StepsLeft = b - 1
	t = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, s, i, 4, e+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if t != 0 {
		d = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = 16711935
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_rotr(u&v, int32(8)) | base.I32_rotr(u, int32(24))&v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	x = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, w, i, 4, e+12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if x != 0 {
		d = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = base.I32_rotr(y&z, int32(8)) | base.I32_rotr(y, int32(24))&z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	B = m.T0[ad].(func(*base.Module, int32, int32, int32, int64) int32)(m, A, i, 4, e+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if B != 0 {
		d = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 16711935
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_rotr(C&D, int32(8)) | base.I32_rotr(C, int32(24))&D
	o = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if base.B2i32(o == 0) == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	E = Fn14235(m, ag, e+20, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E != 0 {
		d = E
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	F = Fn14235(m, ai, e+24, c+12)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if F != 0 {
		d = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G == 0 {
		goto i
	}
	g = G
j:
	I = 101
	if uint32(g-65537) < 4294902271 {
		d = I
		goto a
	}
	J = 131071
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if (g+J)&g|base.B2i32(uint32(f-65537) < 4294901791)|(f+J)&f != 0 {
		d = I
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn14178(m, l0, c+12, -1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = f
	R = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	K = f
	L = ak
	p = R
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = p + base.I64_extend_i32_u(K)
	d = L
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	e = j
	n = N
	goto d
e:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if e == P {
		goto g
	}
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	K = af
	L = 0
	p = o
	goto k
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	g = H
	goto j
}
func Fn14552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, L, N, p, v, q, w, x, O, y, f, P, z, A, g, B int32
	var e, r, s, c, Q, h, R, C, i, S, T, U, V, j, D, E int32
	var t, F, W, k, X, G, Y, l, Z, H, u, I, aa, n, ab, J int32
	var d, K, ac int32
	_ = T
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if L != 0 {
		goto g
	}
	N = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+6)))
	if N&1056 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if p == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	if v <= 0 {
		goto d
	}
	q = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = p + 8 + q<<4
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if x == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w)+9)))
	if O&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if y == 0 {
		goto b
	}
	f = y
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if z != 0 {
		f = z
		goto j
	}
b:
	A = q + 1
	if A != v {
		q = A
		goto i
	}
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if g == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	if B <= 0 {
		goto e
	}
	e = B
	r = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 8 + r*48
	c = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if c == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(s)))
	h = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(h)))
	if Q == R {
		goto n
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if C != 0 {
		h = C
		goto m
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(s)+40))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s)+14)))
	if S&8 == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j <= 0 {
		d = e
		goto a
	}
	D = i + 4
	E = 0
	if j != 1 {
		goto p
	}
	I = E
q:
	if c == 0 {
		d = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(D+I<<2)))
	n = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(n)))
	if aa != ab {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
	d = e
a:
	K = r + 1
	if K < d {
		e = d
		r = K
		goto l
	}
e:
	m.StepsLeft = a - 1
	Fn14755(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto t
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 2
h:
	m.StepsLeft = a
	return 1
k:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	goto b
n:
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	goto f
o:
	if i == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn14110(m, l0, i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(b, uint32(g)))
		d = V
		goto a
	}
t:
	m.StepsLeft = a
	return 0
p:
	t = E
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	F = D + t<<2
	W = *(*int32)(unsafe.Add(b, uint32(F)))
	k = c
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = *(*int32)(unsafe.Add(b, uint32(k)))
	if W == X {
		goto w
	}
	G = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if G != 0 {
		k = G
		goto v
	}
x:
	if c == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = c
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	if Y != Z {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0
c:
	u = t + 2
	if u != j&2147483646 {
		t = u
		goto u
	}
	if j&1 == 0 {
		d = e
		goto a
	}
	I = u
	goto q
w:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto x
z:
	H = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if H != 0 {
		l = H
		goto y
	}
	goto c
s:
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if J != 0 {
		n = J
		goto r
	}
	d = e
	goto a
}
func Fn14694(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, h, w, i, x, y, z, A, j, B, ab, ac, C, D, E int32
	var F, G, H, I, d, ad, ae, k, l, n, J, af, ag, K, L, o int32
	var p, q, ah, ai, N, aj, e, ak, O, r, c, al, am, s, t, P int32
	var f, u, Q, R, an, S, g, T, ao, ap, U, V, W, X, Y, aq int32
	var ar, as, at, au, av, Z int32
	v = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	h = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w != 0 {
		goto f
	}
	j = v
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if B != 0 {
		goto h
	}
	D = l0 + 400
	E = l0 + 404
i:
	F = 75670236
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	if G == 0 {
		o = F
		goto c
	}
	H = E
	I = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j != ad {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = h
	l = ae
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n == J {
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[73]))))
	if af != ag {
		goto d
	}
m:
	K = 1
	k = k + K
	l = l + K
	goto k
f:
	i = h + 1
	x = w
	y = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = (y + x&223) * -1640531535
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 0 {
		i = i + 1
		x = A
		y = z
		goto n
	}
	j = z
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ac = base.I32_rem_u_s(j, ab)
	C = B + ac<<3
	D = C
	E = C + 4
	goto i
c:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah < 3 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if ai == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N != 0 {
		goto o
	}
	e = 0
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	O = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if O == 0 {
		goto b
	}
	r = O
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if am&16 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto r
	}
	if s != 0 {
		goto s
	}
	W = 0
t:
	X = W
u:
	if X != 0 {
		goto a
	}
e:
	Y = t + e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aq != 95 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32) int32)(m, Y+1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto v
	}
	if at == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av | 4096
a:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z != 0 {
		r = Z
		goto q
	}
b:
	m.StepsLeft = b
	return
w:
	o = F
	goto c
d:
	L = I - 1
	if L != 0 {
		H = d
		I = L
		goto j
	}
	goto w
l:
	if n != 0 {
		goto m
	}
	o = d
	goto c
o:
	m.StepsLeft = b - 1
	aj = Fn26286(m, N)
	a = m.M
	b = m.StepsLeft
	e = aj & 1073741823
	goto p
r:
	if s == 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	P = e + 1
	f = s
	u = t
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q != 0 {
		goto y
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[73]))))
	U = 0
	V = ap
z:
	X = U - V
	goto u
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[73]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[73]))))
	if R != S {
		U = R
		V = S
		goto z
	}
	g = 1
	T = P - g
	if uint32(g) < uint32(T) {
		P = T
		f = f + g
		u = u + g
		goto x
	}
	goto e
s:
	W = -1
	goto t
v:
	m.StepsLeft = b
	return
}
func Fn14762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, x, y, l, S, z, e, T, f, U, V, A, W, B, X int32
	var Y, g, C, Z, c, aa, ab, h, D, E, F, n, G, H, I, J int32
	var o, ac, p, d, K, ad, ae, L, N, q int32
	var O, r, s, P, i, t, Q, u, R, v, j int64
	k = l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x <= w {
		goto e
	}
	g = w
f:
	C = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k&2 == 0 {
		goto g
	}
h:
	c = Z + g*48
	if l1 == 0 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ab&8 == 0 {
		p = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = base.I64_extend_i32_s(h)
	if 8 <= uint32(h) {
		goto j
	}
	if uint32(h) < 2 {
		p = 65266
		goto a
	}
	I = 40
	u = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = u << 1
	J = I - 10
	if uint64(u) < 4 {
		I = J
		u = R
		goto k
	}
	o = J
	v = R
b:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&7<<1)+uint32(_consts[74]))))
	p = o + ac - 280
a:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(p)
	d = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&532480 == 0 {
		q = d
		goto c
	}
	if K&524288 != 0 {
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 114 {
		q = d
		goto c
	}
	L = d + 12
n:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		d = N
		goto l
	}
o:
	q = 0
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return g
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	O = base.I64_extend_i32_u(x * 96)
	m.StepsLeft = b - 1
	e = Fn13945(m, z, O|16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if e == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	A = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = W * 48
	if B != 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X << 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Y
	goto f
d:
	m.StepsLeft = b
	return 0
p:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if base.B2i32(l1 == f)|base.B2i32(k&1 == f) == f {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn13926(m, z, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto t
q:
	base.MemoryCopy(m, A, y, B)
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	goto h
i:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aa)
	goto o
j:
	D = 40
	if 256 <= uint32(h) {
		goto u
	}
	n = D
	i = r
v:
	if uint64(i) < 16 {
		o = n
		v = i
		goto b
	}
	G = n
	t = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int64(uint64(t) >> 1)
	H = G + 10
	if 31 < uint64(t) {
		G = H
		t = Q
		goto w
	}
	o = H
	v = Q
	goto b
u:
	E = D
	s = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int64(uint64(s) >> 4)
	F = E + 40
	if 4095 < uint64(s) {
		E = F
		s = P
		goto x
	}
	n = F
	i = P
	goto v
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = ad + 8
	goto n
}
func Fn14954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Z, b, c, aa, ab, ac, ad, ae, r, af, s, t, ag, u, k, v int32
	var w, x, y, z, ah, ai, aj, ak, al, l, am, A, B, an, C, ao int32
	var D, E, d, F, ap, f, aq, G, H, ar, as, I, J, at, au, av int32
	var aw, ax, n, K, i, L, ay, az, aA, aB, aC, aD, aE, aF, aG, N int32
	var O, aH, aI, aJ, aK, aL, h, j, P, aM, o, aN, aO, aP, aQ, aR int32
	var aS, aT, Q, aU, R, S, T, p, U, aV, V, aW, aX, aY, aZ, a0 int32
	var q, a1 int32
	var W, g, X, a2, a3 int64
	var Y float64
	Z = m.G0
	b = Z - 80
	m.G0 = b
	c = b + 32
	m.StepsLeft = e - 1
	aa = Fn14949(m, l0, l1, l2, c)
	a = m.M
	e = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ac != 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ad == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	if 464269060800000 <= uint64(W) {
		goto e
	}
	X = base.I64_div_u_s(W+43200000, int64(86400000))
	r = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(X), float64(32044.75)), float64(36524.25)))
	af = base.I32_div_s(r+48, int32(-4))
	s = base.I32_wrap_i64(X) + r + af + 1498
	t = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(s), float64(-122.1)), float64(365.25)))
	ag = base.I32_div_u_s(t&32767*36525, int32(100))
	u = s - ag
	k = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(u), float64(30.6001)))
	if k < 14 {
		goto f
	}
	v = -13
g:
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(k), float64(30.6001)))
	if 2 < w {
		goto h
	}
	x = -4715
i:
	y = x + t
	z = 8
j:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(c+z))) = y
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if ai == 0 {
		goto k
	}
l:
	C = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(C)
	ao = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	D = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 10
	F = base.I32_div_s(E, d)
	ap = base.I32_rem_s(F, d)
	f = 48
	aq = ap + f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aq)
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	H = base.I32_div_s(G, d)
	ar = base.I32_rem_s(H, d)
	as = ar + f
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(as)
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = base.I32_div_s(I, d)
	at = base.I32_rem_s(J, d)
	au = at + f
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(au)
	av = E - F*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(av)
	aw = G - H*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aw)
	ax = I - J*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ax)
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = n >> 31
	i = n ^ K - K
	L = base.I32_div_u_s(i, d)
	ay = base.I32_rem_u_s(L, d)
	az = ay | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(az)
	aA = base.I32_div_u_s(i, int32(100))
	aB = base.I32_rem_u_s(aA, d)
	aC = aB | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aC)
	aD = base.I32_div_u_s(i, int32(1000))
	aE = base.I32_rem_u_s(aD, d)
	aF = aE | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aF)
	aG = i - L*d | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aG)
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(D)
	O = base.I32_div_s(N, d)
	aH = N - O*d + f
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aH)
	aI = base.I32_rem_s(O, d)
	aJ = aI + f
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aJ)
	Y = *(*float64)(unsafe.Add(a, uint32(b)+64))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aK&4 != 0 {
		goto m
	}
	Q = base.I32_trunc_sat_f64_s(Y)
	aU = base.I32_div_s(Q, int32(10))
	R = 0
	S = aU
	T = Q
	p = 20
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(R)
	U = 10
	aV = base.I32_rem_s(T, U)
	V = 48
	aW = aV + V
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aW)
	aX = base.I32_rem_s(S, U)
	aY = aX + V
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aY)
	if n < 0 {
		goto o
	}
	q = 1
	m.StepsLeft = e - 1
	Fn14058(m, l0, b|q, p-q, q, -1)
	a = m.M
	e = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = e
	return
a:
	m.StepsLeft = e
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294969296
	y = 1
	z = 16
	goto j
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ae)
	goto c
f:
	v = -1
	goto g
h:
	x = -4716
	goto i
k:
	m.StepsLeft = e - 1
	Fn14950(m, c)
	a = m.M
	e = m.StepsLeft
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	al = ak & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(al)
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	a3 = base.I64_rem_s(a2+43200000, int64(86400000))
	l = base.I32_wrap_i64(a3)
	am = base.I32_div_s(l, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	A = 60000
	B = base.I32_div_s(l, A)
	an = base.I32_rem_s(base.I32_extend16_s(B), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_div(base.F64_convert_i32_s(l-B*A), float64(1000))
	goto l
m:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aL)
	h = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(Y, float64(1000)), float64(0.5)))
	j = 10
	P = base.I32_div_s(h, j)
	aM = base.I32_rem_s(P, j)
	o = 48
	aN = aM + o
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(aN)
	aO = base.I32_div_s(h, int32(100))
	aP = base.I32_rem_s(aO, j)
	aQ = aP + o
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aQ)
	aR = h - P*j + o
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aR)
	aS = base.I32_div_s(h, int32(1000))
	aT = base.I32_div_s(h, int32(10000))
	R = 46
	S = aT
	T = aS
	p = 24
	goto n
o:
	aZ = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aZ)
	m.StepsLeft = e - 1
	Fn14058(m, l0, b, p, 1, -1)
	a = m.M
	e = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, ah, r, ai, i, j, s, t, aj, u, v, w, x, y, z, d int32
	var e, ak, al, am, A, an, k, B, C, D, E, l, F, ao, G, H int32
	var I, J, ap, n, c, K, L, N, O, o, p, P, Q, aq, R, S int32
	var T, U, V, W, f, X, g, Y, Z, ar, aa, ab, as, ac, ad, q int32
	var ae, h, at, au, af, av int32
	if l3 == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	j = i & -128
	if l1 != 0 {
		goto f
	}
g:
	s = 1
	if l3 == s {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if u == 0 {
		goto c
	}
	if u != 255 {
		n = 0
		goto d
	}
	v = l3 - 1
	w = 3
	x = v & w
	y = 0
	if uint32(w) <= uint32(l3-2) {
		goto i
	}
	C = y
	D = 1
j:
	E = C
	l = D + l2
	F = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	G = E | ao
	H = 1
	I = F - H
	if I != 0 {
		E = G
		l = l + H
		F = I
		goto k
	}
	J = G
l:
	if J != 0 {
		goto c
	}
	n = 0
d:
	c = n + l3
	if l0 == 0 {
		h = c
		goto b
	}
	K = l0 + c
	L = l2 + l3
	N = 7
	O = int32(uint32(i&128) >> (uint(N) % 32))
	o = base.I32_extend8_s(i) >> (uint(N) % 32)
	if c&1 != 0 {
		goto m
	}
	S = L
	T = K
	U = O
	V = c
n:
	if c == 1 {
		h = c
		goto b
	}
	W = 2
	f = S - W
	X = V
	g = T - W
	Y = U
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 1
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f+Z))))
	aa = 255
	ab = Y + (ar^o)&aa
	*(*uint8)(unsafe.Add(b, uint32(g+Z))) = uint8(ab)
	as = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	ac = 8
	ad = (as^o)&aa + int32(uint32(ab)>>(uint(ac)%32))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(ad)
	q = 2
	ae = X - q
	if ae != 0 {
		f = f - q
		X = ae
		g = g - q
		Y = int32(uint32(ad) >> (uint(ac) % 32))
		goto o
	}
	h = c
b:
	m.StepsLeft = a
	return h
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8670661)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 222, r, r)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	goto g
p:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8670661)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 221, af, af)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if l0 == 0 {
		h = s
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if j == 0 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
		m.StepsLeft = a
		return 1
	}
	aj = 0 - t
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aj)
	m.StepsLeft = a
	return 1
c:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if j == ap&128 {
		goto p
	}
	n = -1
	goto d
i:
	z = y
	d = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l2 + d
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(e+1))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(e+2))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	A = 4
	an = int32(*(*uint8)(unsafe.Add(b, uint32(e+A))))
	k = z | ak | al | am | an
	B = d + A
	if v&-4 != B {
		z = k
		d = B
		goto q
	}
	if x == 0 {
		J = k
		goto l
	}
	C = k
	D = d + 5
	goto j
m:
	p = 1
	P = K - p
	Q = L - p
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	R = O + (aq ^ o&255)
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(R)
	S = Q
	T = P
	U = int32(uint32(R) >> 8)
	V = c - p
	goto n
}
func Fn15035(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ai, e, l, v, h, w, c, x, n, y, z, A, B, f, C, o int32
	var aj, ak, al, am, p, D, E, F, G, H, q, I, an, J, K, L int32
	var N, r, d, g, s, O, P, Q, ao, R, S, ap, T, U, V, W int32
	var X, Y, Z, i, aa, j, ab, aq, ac, ad, ar, ae, af, t, ag, k int32
	var u, ah int64
	ai = m.G0
	e = ai - 16
	u = l1
	l = 7
	v = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_wrap_i64(u)
	*(*uint8)(unsafe.Add(b, uint32(e+8+l))) = uint8(h)
	w = 1
	c = v + w
	ah = int64(uint64(u) >> 8)
	if ah != 0 {
		u = ah
		l = l - w
		v = c
		goto d
	}
	if c != 0 {
		goto e
	}
	if l0 == 0 {
		k = 1
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(ao)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return k
c:
	if c == 1 {
		k = s
		goto a
	}
	Y = 2
	Z = U
	i = X - Y
	aa = V
	j = W - Y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i+ab))))
	ac = 255
	ad = aa + (aq^d)&ac
	*(*uint8)(unsafe.Add(b, uint32(j+ab))) = uint8(ad)
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ae = 8
	af = (ar^d)&ac + int32(uint32(ad)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(af)
	t = 2
	ag = Z - t
	if ag != 0 {
		Z = ag
		i = i - t
		aa = int32(uint32(af) >> (uint(ae) % 32))
		j = j - t
		goto f
	}
	k = s
	goto a
g:
	R = c - 1
	S = Q + R
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	T = P + (ap ^ d&255)
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(T)
	U = R
	V = int32(uint32(T) >> 8)
	W = S
	X = e + 15
	goto c
e:
	if l2 == 0 {
		goto h
	}
	n = 255
	if 128 < uint32(h&n) {
		goto i
	}
	if h&255 != 128 {
		goto j
	}
	if 2 <= uint32(c) {
		goto k
	}
	r = 0
l:
	d = 0 - r
	g = r
b:
	s = g + c
	if l0 == 0 {
		k = s
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(d)
	O = 1
	P = d & O
	Q = l0 + g
	if c&O != 0 {
		goto g
	}
	U = c
	V = P
	W = Q + c
	X = e + 16
	goto c
h:
	x = 0
	d = x
	g = base.B2i32(base.I32_extend8_s(h) < x)
	goto b
i:
	d = n
	g = 1
	goto b
j:
	d = n
	g = 0
	goto b
k:
	y = c - 1
	z = 3
	A = y & z
	B = 0
	if uint32(z) <= uint32(c-2) {
		goto m
	}
	F = B
	G = 1
n:
	H = A
	q = G + e - c + 16
	I = F
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	J = I | an
	K = 1
	L = H - K
	if L != 0 {
		H = L
		q = q + K
		I = J
		goto o
	}
	N = J
p:
	r = base.B2i32(N != 0)
	goto l
m:
	f = e - c + 20
	C = B
	o = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(f-3))))
	p = aj | (ak | (al | (C | am)))
	D = 4
	E = o + D
	if y&-4 != E {
		f = f + D
		C = p
		o = E
		goto q
	}
	if A == 0 {
		N = p
		goto p
	}
	F = p
	G = o + 5
	goto n
}
func Fn15072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var f, w, x, g, U, V, y, z, e, A, n, W, B, C, D, o int32
	var p, X, q, E, F, h, i, j, k, Y, G, Z, aa, H, ab, I int32
	var c, ac, J, r, K, L, d, N, ad, O, s, t, P, u, Q, R int32
	var v, l, S, T int32
	f = l2
	if l1 != 0 {
		w = 32
	} else {
		w = 0
	}
	x = l4&192 | w
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l3 <= 30 {
		U = x | l3&31
		*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(U)
		c = g + 1
	} else {
		V = x | 31
		*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(V)
		y = -1
		z = l3
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = y + 1
			A = int32(uint32(z) >> 7)
			if A != 0 {
				y = e
				z = A
				continue
			}
			break
			break
		}
		n = e + g
		W = l3 & 127
		*(*uint8)(unsafe.Add(b, uint32(n+1))) = uint8(W)
		if e == 0 {
		} else {
			B = e & 3
			if B != 0 {
				C = 0
				D = l3
				o = C
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					p = int32(uint32(D) >> 7)
					X = p | 128
					*(*uint8)(unsafe.Add(b, uint32(o+n))) = uint8(X)
					q = o - 1
					if C-B != q {
						D = p
						o = q
						continue
					}
					break
					break
				}
				E = p
				F = e + q
			} else {
				E = l3
				F = e
			}
			if uint32(e) < 4 {
			} else {
				h = E
				i = F - 3
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					j = i + g
					k = 128
					Y = int32(uint32(h)>>14) | k
					*(*uint8)(unsafe.Add(b, uint32(j+2))) = uint8(Y)
					G = 3
					Z = int32(uint32(h)>>7) | k
					*(*uint8)(unsafe.Add(b, uint32(j+G))) = uint8(Z)
					aa = int32(uint32(h)>>21) | k
					*(*uint8)(unsafe.Add(b, uint32(j+1))) = uint8(aa)
					H = int32(uint32(h) >> 28)
					ab = H | k
					*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(ab)
					I = 4
					if I < i+G {
						h = H
						i = i - I
						continue
					}
					break
					break
				}
			}
		}
		c = n + 2
	}
	if l1 == 2 {
		ac = 128
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ac)
		*(*int32)(unsafe.Add(b, uint32(l0))) = c + 1
		m.StepsLeft = a
		return
	}
	if 128 <= f {
		J = 0
		r = 1
		K = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			L = 1
			d = J + L
			N = int32(uint32(K) >> 8)
			if N != 0 {
				J = d
				r = r + L
				K = N
				continue
			}
			break
			break
		}
		ad = d | 128
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ad)
		if d&3 != 0 {
			O = 0
			s = f
			t = O
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				*(*uint8)(unsafe.Add(b, uint32(t+(d+c)))) = uint8(s)
				P = int32(uint32(s) >> 8)
				u = t - 1
				if O-r&3 != u {
					s = P
					t = u
					continue
				}
				break
				break
			}
			Q = P
			R = d + u
		} else {
			Q = f
			R = d
		}
		if 3 <= uint32(d-1) {
			v = Q
			l = R - 3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				S = 16711935
				*(*int32)(unsafe.Add(b, uint32(l+c))) = base.I32_rotr(v, int32(24))&S | base.I32_rotr(v&S, int32(8))
				T = 4
				if T < l+3 {
					v = 0
					l = l - T
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(l0))) = d + c + 1
		m.StepsLeft = a
		return
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(l0))) = c + 1
	m.StepsLeft = a
	return
}
func Fn15111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, e, r, s, h, t, u, v, w, x, y, z, A, B, g int32
	var C, D, i, E, F, G, j, H, I, k, J, d, K, L, l, N int32
	var O, P, Q, n, R, S, T, U, V, W, X, Y, o, Z, p, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if l6 <= 0 {
		goto f
	}
	if l10 == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l10))))
	if w != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn15071(m, c, c+4, c+12, c+8, l6)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = g
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(D)
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l10)+8)) = i
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l10)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l10)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	j = G - e
	*(*int32)(unsafe.Add(a, uint32(l10)+20)) = j
	if g&129|base.B2i32(i+j <= l6) != 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8615667)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn16184(m, 13, 155, k, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(p)
	f = p
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
d:
	if l10 != 0 {
		goto i
	}
	f = 0
	goto c
f:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8615667)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn16184(m, 13, 224, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
b:
	if d&128 != 0 {
		goto j
	}
	if l7 < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == l7 {
		goto k
	}
l:
	if l9 == 0 {
		goto m
	}
	f = -1
	goto c
g:
	m.StepsLeft = b - 1
	u = Fn15071(m, c, c+4, c+12, c+8, l6)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(l10)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l10)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l10)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l10)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = e + A
	B = *(*int32)(unsafe.Add(a, uint32(l10)+4))
	d = B
	goto b
j:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8615667)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn16184(m, 13, 102, l, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8615667)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn16184(m, 13, 168, o, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
e:
	n = d & 1
	if n != 0 {
		goto n
	}
o:
	if l3 != 0 {
		goto p
	}
q:
	if l4 != 0 {
		goto r
	}
s:
	if l0 != 0 {
		goto t
	}
u:
	if l2 != 0 {
		goto v
	}
w:
	if l1 != 0 {
		goto x
	}
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = W
	f = 1
	goto c
z:
	if l10 == 0 {
		goto e
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l10))) = uint8(Q)
	goto e
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l8 == P {
		goto z
	}
	goto l
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l6 + e - R
	goto o
p:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(n)
	goto q
r:
	S = d & 32
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(S)
	goto s
t:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto u
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(U)
	goto w
x:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto y
}
func Fn15306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, c, P, Q, i, j, k, z, f, l, n, A, R, o, S, p int32
	var B, C, D, T, E, g, h, q, r, s, t, F, u, e, v, w int32
	var d, x, G, H, U, V, W, X, y, I, J, K, Y, L, N int32
	O = m.G0
	c = O - 16
	m.G0 = c
	m.StepsLeft = a - 1
	P = Fn15315(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		m.StepsLeft = a
		return 0
	}
	if P != 0 {
		i = int32(1) << (uint(l4) % 32)
		if uint32(l4) <= 3 {
			if l1 <= 0 {
			} else {
				j = l2
				k = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					z = 0
					f = j
					l = l3
					n = z
					A = z
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						R = *(*int32)(unsafe.Add(b, uint32(f)))
						if l != 0 {
							o = 0
						} else {
							o = -1
						}
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
						S = *(*int32)(unsafe.Add(b, uint32(f+4)))
						if n|1 == l3 {
							p = -1
						} else {
							p = 0
						}
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
						B = S&p | (R&o | A)
						C = 2
						D = n + C
						if D != i {
							f = f + 8
							l = l - C
							n = D
							A = B
							continue
						}
						break
						break
					}
					T = *(*int32)(unsafe.Add(b, uint32(l0)))
					*(*int32)(unsafe.Add(b, uint32(T+k<<2))) = B
					E = k + 1
					if E != l1 {
						j = j + i<<2
						k = E
						continue
					}
					break
					break
				}
			}
		} else {
			if l1 <= 0 {
			} else {
				g = l4 - 2
				h = l3 >> (uint(g) % 32)
				if h != 0 {
					q = 0
				} else {
					q = -1
				}
				if h == 3 {
					r = -1
				} else {
					r = 0
				}
				if h == 2 {
					s = -1
				} else {
					s = 0
				}
				if h == 1 {
					t = -1
				} else {
					t = 0
				}
				F = 1
				u = F << (uint(g) % 32)
				e = 2
				v = l2
				w = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					d = v
					x = l3 & (u - F)
					G = 0
					H = u
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						U = *(*int32)(unsafe.Add(b, uint32(d)))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
						V = *(*int32)(unsafe.Add(b, uint32(d+u<<(uint(e)%32))))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
						W = *(*int32)(unsafe.Add(b, uint32(d+e<<(uint(g)%32)<<(uint(e)%32))))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
						X = *(*int32)(unsafe.Add(b, uint32(d+int32(3)<<(uint(g)%32)<<(uint(e)%32))))
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
						if x != 0 {
							y = 0
						} else {
							y = -1
						}
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
						I = y&(X&r|(W&s|(V&t|U&q))) | G
						J = 1
						K = H - J
						if K != 0 {
							d = d + 4
							x = x - J
							G = I
							H = K
							continue
						}
						break
						break
					}
					Y = *(*int32)(unsafe.Add(b, uint32(l0)))
					*(*int32)(unsafe.Add(b, uint32(Y+w<<2))) = I
					L = w + 1
					if L != l1 {
						v = v + i<<(uint(e)%32)
						w = L
						continue
					}
					break
					break
				}
			}
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
		N = 1
	} else {
		N = 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return N
}
func Fn15662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, e, C, g, o, p, i, q, d, c, D, E, F, G, H, r int32
	var s, t, f, I, J, k, K, L, N, u, v, O, P, l, Q, w int32
	var R, S, T, U, j, V, x, y, W, X, Y, Z, h, aa, ab, z int32
	var ac, A, ad, n int32
	B = m.G0
	e = B - 16
	m.G0 = e
	if l5 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l5)+48))
	g = C
j:
	if l2 == 0 {
		goto k
	}
	p = 0
	if base.B2i32(l2 == 1)&base.B2i32(p < l3)|base.B2i32(l2 < p) != 0 {
		goto f
	}
	i = 0
	q = l2 + 7
	d = int32(uint32(q) >> 3)
	m.StepsLeft = a - 1
	c = Fn17006(m, d, 9104394, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		h = i
		goto b
	}
	if l0 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	O = Fn17465(m, g, c, d, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		h = i
		goto b
	}
c:
	l = q & 7
	if l3 < 0 {
		goto m
	}
	if l3 != 0 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(int64(U) | int64(int32(1)<<(uint(l)%32)))
d:
	V = j & int32(int64(int32(510)<<(uint(l)%32))^int64(int32(-1)))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(V)
	if l4 != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Y = Fn15319(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = base.B2i32(Y != 0)
b:
	m.StepsLeft = a - 1
	Fn17012(m, c, d, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = h
g:
	m.G0 = e + 16
	m.StepsLeft = a
	return n
i:
	g = 0
	goto j
f:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, z, 8761762)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16184(m, 3, 118, A, A)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = z
	goto g
k:
	if base.B2i32(l3 != -1)|l4 != 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = o
	n = 1
	goto g
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	E = Fn17460(m, g, c, d, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		h = i
		goto b
	}
	if l0 != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn17465(m, g, e+15, 1, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	if uint32(r) < 42 {
		goto q
	}
	if 83 < uint32(r) {
		goto r
	}
	s = 255
s:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(s)
r:
	if d == 1 {
		goto c
	}
	t = d - 1
	f = c
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn17465(m, g, e+15, 1, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto h
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(e)+15)))
	if k < 0 {
		goto u
	}
	if uint32(k) <= 41 {
		goto v
	}
	if 83 < uint32(k) {
		goto e
	}
	N = 255
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(N)
e:
	u = 1
	v = t - u
	if v != 0 {
		t = v
		f = f + u
		goto t
	}
	goto c
h:
	h = 0
	goto b
q:
	s = 0
	goto s
u:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(K)
	goto e
v:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(L)
	goto e
m:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = Q
	goto d
n:
	w = 1
	if l2&7 != w {
		T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		j = int32(int64(T) | int64(int32(3)<<(uint(l-1)%32)))
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	S = R | 128
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(S)
	j = w
	goto d
o:
	x = 1
	y = c + d - x
	W = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	X = W | x
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(X)
	goto p
}
func Fn16250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, e, I, i, J, j, K, L, N, O, k, P, l, Q, R int32
	var S, n, T, o, U, f, h, V, p, g, q, r, W, s, X, Y int32
	var t, u, Z, aa, ab, v, ac, w, ad, ae, af, ag, ah, x, ai, aj int32
	var y, z, A, ak, al, am, an, ao, ap, aq, ar, B, C, as, at, au int32
	var av, D, aw, ax, ay, az, E, aA, F, aB, d int32
	var G, aC, aD int64
	_ = as
	H = m.G0
	c = H - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if L != 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 1
	z = int32(uint32(aj)>>(uint(y)%32)) & y
h:
	A = 0
	if base.B2i32(z == A)|base.B2i32(l2 < A) != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, l2, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if C != 0 {
		goto i
	}
	D = B
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.StepsLeft = b - 1
	Fn17013(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = aq
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, i, 8903945)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 218, j, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if N == 0 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if R&8 != 0 {
		goto l
	}
	f = c + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8615804
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	aC = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aD
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(q != 256)&base.B2i32(q != 128) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(W)+136))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	X = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
m:
	if v < 0 {
		x = p
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = ac
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	af = *(*int32)(unsafe.Add(a, uint32(w)+84))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, l1, c+76, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = ag
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai | 2048
	d = x
	goto b
k:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, k, 8903945)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 188, l, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = k
	goto b
l:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, n, 8903945)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 188, o, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = n
	goto b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if u == 0 {
		w = t
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, Z, c+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = aa
	goto m
d:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, E, 8903945)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 178, F, F)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = E
	goto b
g:
	z = 0
	goto h
i:
	m.StepsLeft = b - 1
	as = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au | 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = av
	goto j
}
func Fn16415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, c, x, U, y, V, W, n, X, o, p, Y, Z, aa, f, z int32
	var ab, A, d, B, C, q, D, E, ac, ad, ae, af, F, ag, ah, e int32
	var G, ai, r, g, H, aj, h, ak, al, am, an, s, ao, ap, aq, I int32
	var ar, as, at, au, J, av, aw, ax, ay, K, az, aA, i, t, L, aB int32
	var aC, aD, aE, u, aF, aG, aH, N, aI, aJ, aK, aL, O, aM, P, aN int32
	var Q, aO, aP, v, w, aQ, aR, aS, aT, R, S, j, k, l, aU, aV int32
	_, _, _, _, _, _, _ = ad, ak, as, az, aB, aJ, aO
	T = m.G0
	c = T - 96
	m.G0 = c
	m.StepsLeft = a - 1
	x = Fn17280(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
j:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn15037(m, c+16, 80, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, F, 8414073)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	Fn16184(m, 6, 121, 8522226, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	R = F
m:
	S = 0
	j = R
	k = S
	l = S
b:
	m.StepsLeft = a - 1
	Fn16338(m, j)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16235(m, k)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return l
c:
	G = *(*int32)(unsafe.Add(b, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(b, uint32(e)+16))
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	g = *(*int32)(unsafe.Add(b, uint32(e)+8))
	H = 0
	if l1 == H {
		h = H
		goto d
	}
	if l2 != -1 {
		h = l2
		goto d
	}
	m.StepsLeft = a - 1
	aj = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	h = aj
d:
	if g != -1 {
		goto n
	}
	i = 0
	t = 0
o:
	if r == -1 {
		goto p
	}
	m.StepsLeft = a - 1
	aB = Fn16186(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn17272(m, r)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn16257(m, l6, aD, l7)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if u != 0 {
		Q = u
		goto e
	}
	m.StepsLeft = a - 1
	aG = Fn17272(m, r)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn16541(m, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if N != 0 {
		Q = N
		goto e
	}
	m.StepsLeft = a - 1
	aJ = Fn16189(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, O, 8414073)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 161, P, P)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		j = i
		k = O
		l = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	y = *(*int32)(unsafe.Add(b, _consts[75]))
	if y != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	z = Fn17282(m, c+16, 58547168, 34, 24, 9493)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto c
	}
	goto j
q:
	m.StepsLeft = a - 1
	Fn17720(m, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	n = Fn17710(m, W, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[75]))
	p = 0
	if base.B2i32(o == p)|base.B2i32(n < p) != 0 {
		f = p
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(o)))
	if Y <= n {
		f = 0
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	aa = *(*int32)(unsafe.Add(b, uint32(Z+n<<2)))
	f = aa
f:
	if f != 0 {
		e = f
		goto c
	}
	goto r
k:
	A = c + 16
	d = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + d
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[76]))))
	if C == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(C)
	q = d + 1
	if 79 != q {
		d = q
		goto s
	}
	D = A + q
	E = d + 8891611
u:
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(ac)
	m.StepsLeft = a - 1
	ad = Fn26286(m, E)
	b = m.M
	a = m.StepsLeft
	goto l
t:
	D = B
	E = 8891610 + d
	goto u
n:
	m.StepsLeft = a - 1
	ak = Fn16186(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn17272(m, g)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn16363(m, l6, am, l7)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if s != 0 {
		K = s
		goto g
	}
	m.StepsLeft = a - 1
	ap = Fn17272(m, g)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn16538(m, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto g
	}
	m.StepsLeft = a - 1
	as = Fn16189(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, J, 8414073)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn17272(m, g)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 6, 160, aw, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = J
	goto m
g:
	m.StepsLeft = a - 1
	az = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = s
	t = K
	goto o
h:
	if G != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	aS = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = i
	k = w
	l = aS
	goto b
p:
	L = 0
	v = L
	w = L
	goto h
e:
	m.StepsLeft = a - 1
	aO = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	v = Q
	w = u
	goto h
v:
	m.StepsLeft = a - 1
	aQ = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = i
	k = w
	l = aQ
	goto b
}
func Fn16950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, s, aN, q, dH, dI, dJ, x, G, H, y, V, dK, aO, dL, z int32
	var A, r, f, aP, dM, I, W, X, t, aQ, J, dN, u, dO, d, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, dP, K, L, B, N, Y int32
	var Z, aa, ab, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, g, bg, bh, h, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, j int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, ac, ad, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, af, ag, ah int32
	var bR, bS, bT, bU, bV, bW, bX, ai, aj, ak, bY, bZ, b0, b1, b2, b3 int32
	var al, am, an, b4, b5, b6, b7, v, b8, C, b9, ca, dQ, cb, dR, dS int32
	var ao, dT, dU, dV, ap, O, dW, dX, dY, cc, P, cd, dZ, ce, cf, aq int32
	var ar, as, at, d0, e, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var d1, Q, R, D, S, au, av, aw, ax, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, k, cF, cG, l, cH, cI, cJ, cK, cL int32
	var cM, cN, n, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, ay, az, aA, c8, c9, da, db, dc int32
	var dd, de, df, aB, aC, aD, dg, dh, di, dj, dk, dl, dm, aE, aF, aG int32
	var dn, do, dp, dq, dr, ds, aH, aI, aJ, dt, du, dv, dw, w, dx, E int32
	var dy, dz, d2, dA, d3, d4, aK, d5, d6, d7, aL, T, d8, d9, ea, dB int32
	var dC, F, dD, dE, eb, dF, ec, ed, dG, ee, ef, eg, aM, U, eh, ei int32
	var ej int32
	var p int64
	_ = dN
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		z = l1
		A = l2
		r = l3
		goto a
	}
	aN = 0
	if base.B2i32(l3 == aN)|base.B2i32(63 < uint32(s)) == aN {
		goto c
	}
	G = l1
	H = l2
	y = l3
	V = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	if y == 0 {
		goto b
	}
	if V != 64 {
		z = G
		A = H
		r = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = dK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO != 0 {
		z = G
		A = H
		r = y
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL + 1
	z = G
	A = H
	r = y
a:
	f = b + 32
	aP = r & -64
	if aP != 0 {
		goto e
	}
	aq = z
	ar = A
f:
	as = r & 63
	if as == 0 {
		goto b
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	at = b + 48
	d0 = m.G0
	e = d0 + -64
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = at
	R = at
	D = 64
	S = d1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = cq
	av = cp
	aw = co
	ax = cn
	cr = S
	cs = cm
	ct = ci
	cu = 1634760805
	cv = 857760878
	cw = 2036477234
	cx = ck
	cy = cg
	cz = cj
	cA = cl
	cB = ch
	cC = 1797285236
	cD = 22
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = ax + cC
	k = 16
	cF = base.I32_rotl(cy^cE, k)
	cG = cz + cF
	l = 12
	cH = base.I32_rotl(ax^cG, l)
	cI = cH + cE
	cJ = au + cu
	cK = base.I32_rotl(cr^cJ, k)
	cL = cs + cK
	cM = base.I32_rotl(au^cL, l)
	cN = cM + cJ
	n = 8
	cO = base.I32_rotl(cN^cK, n)
	cP = cO + cL
	o = 7
	cQ = base.I32_rotl(cP^cM, o)
	cR = cI + cQ
	cS = aw + cw
	cT = base.I32_rotl(cB^cS, k)
	cU = cx + cT
	cV = base.I32_rotl(aw^cU, l)
	cW = cV + cS
	cX = base.I32_rotl(cW^cT, n)
	cY = base.I32_rotl(cR^cX, k)
	cZ = av + cv
	c0 = base.I32_rotl(ct^cZ, k)
	c1 = cA + c0
	c2 = base.I32_rotl(av^c1, l)
	c3 = c2 + cZ
	c4 = base.I32_rotl(c3^c0, n)
	c5 = c4 + c1
	c6 = cY + c5
	c7 = base.I32_rotl(c6^cQ, l)
	ay = c7 + cR
	az = base.I32_rotl(ay^cY, n)
	aA = az + c6
	c8 = base.I32_rotl(aA^c7, o)
	c9 = base.I32_rotl(cF^cI, n)
	da = c9 + cG
	db = base.I32_rotl(da^cH, o)
	dc = cW + db
	dd = base.I32_rotl(c4^dc, k)
	de = cP + dd
	df = base.I32_rotl(de^db, l)
	aB = df + dc
	aC = base.I32_rotl(aB^dd, n)
	aD = aC + de
	dg = base.I32_rotl(aD^df, o)
	dh = cU + cX
	di = base.I32_rotl(dh^cV, o)
	dj = c3 + di
	dk = base.I32_rotl(cO^dj, k)
	dl = da + dk
	dm = base.I32_rotl(dl^di, l)
	aE = dm + dj
	aF = base.I32_rotl(aE^dk, n)
	aG = aF + dl
	dn = base.I32_rotl(aG^dm, o)
	do = base.I32_rotl(c2^c5, o)
	dp = do + cN
	dq = base.I32_rotl(c9^dp, k)
	dr = dh + dq
	ds = base.I32_rotl(dr^do, l)
	aH = ds + dp
	aI = base.I32_rotl(aH^dq, n)
	aJ = aI + dr
	dt = base.I32_rotl(aJ^ds, o)
	du = 2
	dv = cD - du
	if uint32(du) < uint32(dv) {
		au = c8
		av = dt
		aw = dn
		ax = dg
		cr = aF
		cs = aD
		ct = aC
		cu = aH
		cv = aE
		cw = aB
		cx = aJ
		cy = aI
		cz = aG
		cA = aA
		cB = az
		cC = ay
		cD = dv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aI + cg
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = az + ch
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aC + ci
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aF + S
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aG + cj
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aJ + ck
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA + cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD + cm
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dg + cn
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dn + co
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dt + cp
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8 + cq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay + 1797285236
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 2036477234
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE + 857760878
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1634760805
	dw = 64
	if uint32(dw) <= uint32(D) {
		goto i
	}
	w = D
j:
	dx = 0
	if D != 1 {
		goto k
	}
	T = dx
l:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+e))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(R+T))))
	ea = d8 ^ d9
	*(*uint8)(unsafe.Add(a, uint32(Q+T))) = uint8(ea)
m:
	dB = D - w
	if dB != 0 {
		Q = Q + w
		R = R + w
		D = dB
		S = S + 1
		goto g
	}
	dC = 0
	if as != 1 {
		goto n
	}
	U = dC
o:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(U+at))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(U+ar))))
	ej = eh ^ ei
	*(*uint8)(unsafe.Add(a, uint32(U+aq))) = uint8(ej)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
b:
	m.StepsLeft = c
	return 1
c:
	q = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q+(b+s+48)))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(q+l2))))
	dJ = dH ^ dI
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(dJ)
	x = q + 1
	if q == l3-1 {
		goto r
	}
	if uint32(q+s) < 63 {
		q = x
		goto q
	}
r:
	G = l1 + x
	H = l2 + x
	y = l3 - x
	V = x + s
	goto d
e:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = aP
	W = z
	X = A
	t = dM
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = 6
	J = t + int32(uint32(I)>>(uint(aQ)%32))
	dN = base.B2i32(uint32(J) < uint32(t))
	if uint32(J) < uint32(t) {
		goto t
	}
	u = I
u:
	if u != 0 {
		goto v
	}
w:
	if uint32(J) < uint32(t) {
		goto x
	}
	P = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	cd = I - u
	if P == 0 {
		goto z
	}
A:
	ce = W + u
	cf = X + u
	if cd != 0 {
		I = cd
		W = ce
		X = cf
		t = P
		goto s
	}
	aq = ce
	ar = cf
	goto f
t:
	u = 0 - t<<(uint(aQ)%32)
	goto u
v:
	dO = m.G0
	d = dO + -64
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	K = W
	L = X
	B = u
	N = dP
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = a1
	Z = a0
	aa = aZ
	ab = aY
	a2 = N
	a3 = aX
	a4 = aT
	a5 = 1634760805
	a6 = 857760878
	a7 = 2036477234
	a8 = aV
	a9 = aR
	ba = aU
	bb = aW
	bc = aS
	bd = 1797285236
	be = 22
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = ab + bd
	g = 16
	bg = base.I32_rotl(a9^bf, g)
	bh = ba + bg
	h = 12
	bi = base.I32_rotl(ab^bh, h)
	bj = bi + bf
	bk = Y + a5
	bl = base.I32_rotl(a2^bk, g)
	bm = a3 + bl
	bn = base.I32_rotl(Y^bm, h)
	bo = bn + bk
	i = 8
	bp = base.I32_rotl(bo^bl, i)
	bq = bp + bm
	j = 7
	br = base.I32_rotl(bq^bn, j)
	bs = bj + br
	bt = aa + a7
	bu = base.I32_rotl(bc^bt, g)
	bv = a8 + bu
	bw = base.I32_rotl(aa^bv, h)
	bx = bw + bt
	by = base.I32_rotl(bx^bu, i)
	bz = base.I32_rotl(bs^by, g)
	bA = Z + a6
	bB = base.I32_rotl(a4^bA, g)
	bC = bb + bB
	bD = base.I32_rotl(Z^bC, h)
	bE = bD + bA
	bF = base.I32_rotl(bE^bB, i)
	bG = bF + bC
	bH = bz + bG
	bI = base.I32_rotl(bH^br, h)
	ac = bI + bs
	ad = base.I32_rotl(ac^bz, i)
	ae = ad + bH
	bJ = base.I32_rotl(ae^bI, j)
	bK = base.I32_rotl(bg^bj, i)
	bL = bK + bh
	bM = base.I32_rotl(bL^bi, j)
	bN = bx + bM
	bO = base.I32_rotl(bF^bN, g)
	bP = bq + bO
	bQ = base.I32_rotl(bP^bM, h)
	af = bQ + bN
	ag = base.I32_rotl(af^bO, i)
	ah = ag + bP
	bR = base.I32_rotl(ah^bQ, j)
	bS = bv + by
	bT = base.I32_rotl(bS^bw, j)
	bU = bE + bT
	bV = base.I32_rotl(bp^bU, g)
	bW = bL + bV
	bX = base.I32_rotl(bW^bT, h)
	ai = bX + bU
	aj = base.I32_rotl(ai^bV, i)
	ak = aj + bW
	bY = base.I32_rotl(ak^bX, j)
	bZ = base.I32_rotl(bD^bG, j)
	b0 = bZ + bo
	b1 = base.I32_rotl(bK^b0, g)
	b2 = bS + b1
	b3 = base.I32_rotl(b2^bZ, h)
	al = b3 + b0
	am = base.I32_rotl(al^b1, i)
	an = am + b2
	b4 = base.I32_rotl(an^b3, j)
	b5 = 2
	b6 = be - b5
	if uint32(b5) < uint32(b6) {
		Y = bJ
		Z = b4
		aa = bY
		ab = bR
		a2 = aj
		a3 = ah
		a4 = ag
		a5 = al
		a6 = ai
		a7 = af
		a8 = an
		a9 = am
		ba = ak
		bb = ae
		bc = ad
		bd = ac
		be = b6
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am + aR
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad + aS
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ag + aT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj + N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak + aU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = an + aV
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ae + aW
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah + aX
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bR + aY
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bY + aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b4 + a0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac + 1797285236
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af + 2036477234
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai + 857760878
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1634760805
	b7 = 64
	if uint32(b7) <= uint32(B) {
		goto D
	}
	v = B
E:
	b8 = 0
	if B != 1 {
		goto F
	}
	O = b8
G:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(O+d))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	dY = dW ^ dX
	*(*uint8)(unsafe.Add(a, uint32(K+O))) = uint8(dY)
H:
	cc = B - v
	if cc != 0 {
		K = K + v
		L = L + v
		B = cc
		N = N + 1
		goto B
	}
	goto w
D:
	v = b7
	goto E
F:
	C = b8
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = K + C
	ca = C + d
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	cb = L + C
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dS = dQ ^ dR
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(dS)
	ao = 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ao))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cb+ao))))
	dV = dT ^ dU
	*(*uint8)(unsafe.Add(a, uint32(b9+ao))) = uint8(dV)
	ap = C + 2
	if v&126 != ap {
		C = ap
		goto I
	}
	if v&1 == 0 {
		goto H
	}
	O = ap
	goto G
x:
	P = 0
	goto y
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + 1
	goto A
i:
	w = dw
	goto j
k:
	E = dx
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = Q + E
	dz = E + e
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dA = R + E
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	d4 = d2 ^ d3
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(d4)
	aK = 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+aK))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+aK))))
	d7 = d5 ^ d6
	*(*uint8)(unsafe.Add(a, uint32(dy+aK))) = uint8(d7)
	aL = E + 2
	if w&126 != aL {
		E = aL
		goto J
	}
	if w&1 == 0 {
		goto m
	}
	T = aL
	goto l
n:
	F = dC
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dD = F + aq
	dE = F + b
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(dE+48))))
	dF = F + ar
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	ed = eb ^ ec
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(ed)
	dG = 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(dE+49))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(dF+dG))))
	eg = ee ^ ef
	*(*uint8)(unsafe.Add(a, uint32(dD+dG))) = uint8(eg)
	aM = F + 2
	if r&62 != aM {
		F = aM
		goto K
	}
	if r&1 == 0 {
		goto p
	}
	U = aM
	goto o
}
func Fn17029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, H, I, q, r, J, K, s, L, t, k, d, N, u, O int32
	var P, v, Q, w, x, y, z, A, e, l, B, C, R, S, f, D int32
	var T, U, h, n, g, E, F, V, W, i, o, X, Y, G, Z, p int32
	var aa int32
	c = l2
	j = 0
	if l1 == j {
		goto d
	}
	if c != 0 {
		goto e
	}
	q = 0
f:
	if base.B2i32(0 <= l1)|c != 0 {
		goto g
	}
	r = 1
h:
	if r != 0 {
		goto i
	}
	t = 1
	if c != 0 {
		goto j
	}
	k = l1<<(uint(t)%32) | t
k:
	m.StepsLeft = a - 1
	d = Fn17006(m, k, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	H = Fn17007(m, 1, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = a
		return H
	}
a:
	m.StepsLeft = a
	return 0
e:
	q = base.B2i32(1431655766 <= uint32(l1))
	goto f
g:
	r = q
	goto h
i:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8571112)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 113, s, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	k = l1 * 3
	goto k
l:
	if c != 0 {
		goto n
	}
	u = 2147483647
o:
	if uint32(u) < uint32(l1) {
		goto p
	}
	w = 1
	x = l1 * 3
	if uint32(x) <= uint32(w) {
		goto q
	}
	y = x
r:
	z = 1
	if c != 0 {
		goto s
	}
	A = l1<<(uint(z)%32) | z
t:
	if d != 0 {
		goto u
	}
v:
	p = 1
c:
	if p != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn17010(m, d, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
n:
	u = 1431655765
	goto o
p:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8571117)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 113, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	goto c
q:
	y = w
	goto r
s:
	A = y
	goto t
x:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8571117)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 116, G, G)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = 0
	goto c
u:
	if uint32(k) < uint32(A) {
		goto x
	}
	if l1 == 0 {
		i = d
		goto b
	}
	if l1 != 1 {
		goto y
	}
	g = d
	E = j
z:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0+E))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(F&15)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(b, uint32(g)+1)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(F)>>4))+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(W)
	if c == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(b, uint32(g)+2)) = uint8(c)
	i = g + 3
b:
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(i-base.B2i32(l1 != o)&base.B2i32(c != o)))) = uint8(o)
	goto v
y:
	e = d
	l = j
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = l0 + l
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(C&15)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(C)>>4))+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(S)
	if c != 0 {
		goto C
	}
	f = e + 2
D:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(B+1))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(D&15)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(b, uint32(f)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(D)>>4))+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(U)
	if c != 0 {
		goto E
	}
	h = f + 2
F:
	n = l + 2
	if l1&-2 != n {
		e = h
		l = n
		goto B
	}
	if l1&1 == 0 {
		i = h
		goto b
	}
	g = h
	E = n
	goto z
C:
	*(*uint8)(unsafe.Add(b, uint32(e)+2)) = uint8(c)
	f = e + 3
	goto D
E:
	*(*uint8)(unsafe.Add(b, uint32(f)+2)) = uint8(c)
	h = f + 3
	goto F
A:
	i = g + 2
	goto b
w:
	m.StepsLeft = a
	return d
}
func Fn17338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, A, e, d, B, C, D, q, E, F, G, r, H, I int32
	var J, s, K, L, t, N, O, i, u, c, P, Q, R, v, S, T int32
	var U, V, W, X, Y, f, Z, aa, ab, ac, ad, w, ae, af, ag, x int32
	var ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, as, at, au, y int32
	var av, aw, ax, j, k, ay, az, z, aA, aB, aC, aD, l, h, aE, aF int32
	var aG, aH, aI, aJ int32
	_, _, _ = V, aa, af
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == n {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	e = 149
j:
	if e == -1 {
		goto k
	}
	u = 0
	m.StepsLeft = a - 1
	c = Fn17355(m, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn17380(m, c, 26)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = n
		k = 120
		goto b
	}
	m.StepsLeft = a - 1
	V = Fn16186(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn17272(m, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn16363(m, 0, X, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ac = Fn17272(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn16538(m, ac)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	x = w
o:
	m.StepsLeft = a - 1
	ah = Fn15530(m, x, l3, -1, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
p:
	if g == 0 {
		j = f
		k = 524301
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	am = *(*int32)(unsafe.Add(b, uint32(al)+4))
	an = *(*int32)(unsafe.Add(b, uint32(am)+4))
	m.StepsLeft = a - 1
	Fn15168(m, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	*(*int32)(unsafe.Add(b, uint32(aq)+4)) = g
	ar = *(*int32)(unsafe.Add(b, uint32(c)+20))
	as = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(b, uint32(as)+8))
	m.StepsLeft = a - 1
	Fn15080(m, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn17342(m, g, 58618300, l4, -1, l1, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(b, uint32(aw)+4))
	*(*int32)(unsafe.Add(b, uint32(ax)+8)) = y
	if y != 0 {
		goto q
	}
	j = f
	k = 103
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8414931)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn16184(m, 35, k, z, z)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17356(m, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16338(m, j)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
c:
	h = l
r:
	if h == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aF = Fn17713(m, aE, h)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	p = Fn17705(m, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	if p == 0 {
		goto e
	}
	goto h
a:
	m.StepsLeft = a
	return 0
d:
	if o == 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn17356(m, h)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
i:
	e = l2
	goto j
k:
	m.StepsLeft = a - 1
	d = Fn15127(m, 58618912)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	F = Fn17270(m, 21)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = F
	m.StepsLeft = a - 1
	r = Fn15082(m, 4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = r
	if r != 0 {
		goto v
	}
	s = 524301
w:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8829815)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16184(m, 35, s, t, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17356(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
f:
	h = i
	goto r
u:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8829815)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16184(m, 35, 524301, q, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	goto f
v:
	m.StepsLeft = a - 1
	I = Fn15088(m, l1, 58618300, d+20)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		i = d
		goto f
	}
	s = 100
	goto w
l:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8414931)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16184(m, 35, 524301, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	goto c
q:
	m.StepsLeft = a - 1
	Fn16338(m, f)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = c
	goto c
n:
	m.StepsLeft = a - 1
	aj = Fn16545(m, e, l3, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto p
m:
	m.StepsLeft = a - 1
	aa = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = f
	goto o
s:
	aH = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn15247(m, aH)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto t
}
func Fn17416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aE, r, aF, aG, aH, aI, aJ, aK, aL, s, t, aM, B, ae, af int32
	var C, u, aN, d, aO, aP, aQ, h, aR, ag, aS, L, N, aT, aU, ah int32
	var aV, ai, v, O, P, aW, aX, aY, k, Q, aZ, aj, ak, a0, al, am int32
	var w, l, a1, an, a2, ao, x, f, D, E, R, S, a3, a4, a5, i int32
	var a6, ap, F, G, aq, ar, H, T, U, g, c, y, I, as, a7, at int32
	var au, a8, a9, av, ba, bb, bc, bd, be, bf, J, aw, ax, V, W, X int32
	var e, Y, bg, Z, aa, K, z, A, ay, az, bh, aA, j, n, bi, bj int32
	var bk, bl, bm, aB, bn, o, p, bo, aC int32
	var ab, bp, aD, ac, ad, bq, br int64
	_ = bg
	q = 0
	if l3 != 0 {
		goto t
	}
	r = q
u:
	if l0 == 0 {
		goto v
	}
	if l1 <= 0 {
		goto w
	}
	if l4 == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aG = Fn16796(m, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto y
	}
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(aL == 1) == 0 {
		goto A
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = base.I64_extend_i32_u(l1)
	t = 0
	if s == t {
		d = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aM == 0 {
		d = t
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if uint64(bp) < uint64(ab) {
		d = t
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if B == 0 {
		u = B
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae < 2 {
		u = B
		goto g
	}
	aD = base.I64_extend_i32_u(ae)
	af = B
	ac = aD
	ad = aD<<2 - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(af+base.I32_wrap_i64(int64(uint64(ab)>>(uint(ad)%64)))&15<<2)))
	if C == 0 {
		u = C
		goto g
	}
	if 2 < uint64(ac) {
		af = C
		ac = ac - 1
		ad = ad - 4
		goto B
	}
	u = C
g:
	if u == 0 {
		d = t
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(ab)&15<<2)))
	d = aN
c:
	if d == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	h = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ag = Fn16798(m, aR, 14)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ag == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(ag)))
	if L == 0 {
		goto l
	}
	if h == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	N = Fn17430(m, h, L)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16326(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if N != 0 {
		w = N
		l = N
		goto h
	}
m:
	am = 0
	o = am
	p = am
b:
	m.StepsLeft = b - 1
	Fn16326(m, p)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aC = o
G:
	m.StepsLeft = b
	return aC
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = aE
	goto u
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	aI = Fn16980(m, 64)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		aC = q
		goto G
	}
	goto z
A:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b
	return 0
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn17428(m, aO, l2, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = aP
	goto E
H:
	o = 0
	p = l
	goto b
d:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bm
	aB = 1
	if l3 == 0 {
		o = aB
		p = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bn
	o = aB
	p = n
	goto b
h:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an == 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a2
K:
	if ao <= 0 {
		goto L
	}
	x = 0
	f = -1
	D = q
	E = q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 0
	if base.B2i32(R == S)|base.B2i32(x < S) != 0 {
		i = S
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a3 <= x {
		i = 0
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+x<<2)))
	i = a5
n:
	if i == 0 {
		K = f
		z = D
		A = E
		goto i
	}
	if r != 0 {
		goto N
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G <= F {
		goto P
	}
	aq = F
	ar = F
	H = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = ap + 8 + H*24
	U = aq
	g = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = w + U*24
	y = U
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I == 2 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a7 <= H {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if au < at {
		V = y
		W = g
		goto p
	}
	if at != au {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if a8 == a9 {
		goto U
	}
	av = 1
V:
	if av == I {
		goto W
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if ba&1 != 0 {
		ax = g
		goto q
	}
	e = -1
e:
	if f < e {
		goto X
	}
	Y = f
Y:
	bg = base.B2i32(e <= f)
	if e <= f {
		goto Z
	}
	Z = i
aa:
	if e <= f {
		goto ab
	}
	aa = 1
ac:
	if e <= f {
		goto ad
	}
	if a1&1 == 0 {
		j = i
		n = l
		goto d
	}
	K = Y
	z = Z
	A = aa
i:
	ay = x + 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az == 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bh
af:
	if ay < aA {
		x = ay
		f = K
		D = z
		E = A
		goto M
	}
	if A == 0 {
		goto H
	}
	j = z
	n = l
	goto d
l:
	if h != 0 {
		w = h
		l = h
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah == 0 {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aV
ah:
	if ai <= 0 {
		goto m
	}
	v = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = 0
	if base.B2i32(O == P)|base.B2i32(v < P) != 0 {
		k = P
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if aW <= v {
		k = 0
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+v<<2)))
	k = aY
r:
	if k != 0 {
		goto aj
	}
ak:
	aj = v + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak == 0 {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a0
am:
	if aj < al {
		v = aj
		goto ai
	}
	goto m
F:
	w = L
	l = q
	goto h
ag:
	ai = -1
	goto ah
aj:
	Q = 0
	if r == Q {
		j = k
		n = Q
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if aZ == r {
		j = k
		n = Q
		goto d
	}
	goto ak
al:
	al = -1
	goto am
J:
	ao = -1
	goto K
L:
	o = 0
	p = l
	goto b
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 != r {
		K = f
		z = D
		A = E
		goto i
	}
	goto O
P:
	e = 0
	goto e
an:
	e = X
	goto e
j:
	goto an
p:
	if V < G {
		aq = V
		ar = W
		H = H + 1
		goto Q
	}
	X = W
	goto j
ao:
	V = y + 1
	W = ax
	goto p
T:
	as = y + 1
	if as < G {
		c = c + 24
		y = as
		goto S
	}
	X = g
	goto j
q:
	goto ao
o:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	switch bb {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
s:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if bf&1 != 0 {
		J = g
		goto k
	}
	e = -1
	goto e
U:
	bq = *(*int64)(unsafe.Add(a, uint32(c+24)))
	br = *(*int64)(unsafe.Add(a, uint32(T)+16))
	av = base.B2i32(bq != br)
	goto V
W:
	ax = g + 1
	goto q
k:
	aw = y + 1
	if aw < G {
		U = aw
		g = J
		goto R
	}
	X = J
	goto j
f:
	J = g + 1
	goto k
ap:
	switch I {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		goto f
	}
aq:
	if I == 1 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if bc&1 != 0 {
		J = g
		goto k
	}
	e = -1
	goto e
ar:
	be = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if be != 2 {
		goto s
	}
	goto f
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bd != 2 {
		goto f
	}
	goto s
X:
	Y = e
	goto Y
Z:
	Z = D
	goto aa
ab:
	aa = E
	goto ac
ad:
	K = Y
	z = Z
	A = aa
	goto i
ae:
	aA = -1
	goto af
I:
	o = 0
	p = n
	goto b
}
func Fn17742(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var Z, ac, aA, aB, cJ, cK, cL, aC, aD, aE, aF, cM, b, aG, k, aH int32
	var at, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, n, f, q, ad, d, g, ae int32
	var r, af, s, ag, t, dH, dI, dJ, dK, dL, dM, dN, dO, ah, ai, aj int32
	var ak, aI, aa, aJ, au, aK, dP, aL, dQ, aM, dR, dS, av, aN, dT, dU int32
	var dV, dW, aO, aP, aw, aQ, aR, p, u, v, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, dX, c, a1, l, a2, ax, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, o, h, w, al, e, i, am, x, an, y, ao, z, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, ap, aq, ar, as, a3, ab, a4, ay, a5, e0, a6 int32
	var e1, a7, e2, e3, az, a8, e4, e5, e6, e7, a9, ba, e8 int32
	var bb, bc, bd, be, bf, bg, bh, bi, e9, bj, bk, bl, bm, bn, bo, bp int64
	var bq, fa, br, fb, bs, fc, bt, fd, bu, fe, bv, ff, bw, fg, bx, fh int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, I, J, K, L, N, O, P int64
	var Q, A, fi, B, fj, C, fk, D, fl, fm, fn, fo, fp, bH, fq, fr int64
	var fs, ft, fu, fv, fw, fx, bI, fy, fz, fA, fB, fC, fD, fE, fF, bJ int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, bK, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, bL, fW, fX, fY, fZ, f0, f1, f2, f3, bM, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, bN, gc, gd, ge, gf, gg, gh, gi, gj, bO, gk, gl, gm int64
	var gn, gp, gq, gr, gs, bP, gt, gu, gv, gw, gx, gy, gz, gA, bQ, gB int64
	var gC, gD, gE, gF, gG, gH, gI, bR, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var bS, gR, gS, gT, gU, gV, gW, gX, gY, bT, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, bU, g7, g8, g9, ha, hb, hc, hd, he, hf, bV, hg, hh, hi int64
	var hj, hk, hl, hm, hn, bW, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, bX, bY, bZ, b0, b1, b2, b3, b4, hE, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, hF, cd, hG, ce, hH, cf, hI, cg, hJ int64
	var ch, hK, ci, hL, cj, hM, ck, cl, cm, cn, co, cp, cq, cr, cs, R int64
	var S, T, U, V, W, X, Y, E, hN, F, hO, G, hP, H, hQ, hR int64
	var hS, hT, hU, ct, hV, hW, hX, hY, hZ, h0, h1, h2, cu, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, cv, ib, ic, id, ie, ig, ih, ii, ij, cw, ik int64
	var il, im, in, io, ip, iq, ir, cx, is, it, iu, iv, iw, ix, iy, iz int64
	var cy, iA, iB, iC, iD, iE, iF, iG, iH, cz, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, cA, iQ, iR, iS, iT, iU, iV, iW, iX, cB, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, cC, i6, i7, i8, i9, ja, jb, jc, jd, cD, je, jf int64
	var jg, jh, ji, jj, jk, jl, cE, jm, jn, jo, jp, jq, jr, js, jt, cF int64
	var ju, jv, jw, jx, jy, jz, jA, jB, cG, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, cH, jL, jM, jN, jO, jP, jQ, jR, jS, cI, jT, jU, jV, jW int64
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg int64
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ac = int32(uint32(Z) >> 3)
	aA = Z & 7
	if aA != 0 {
		goto c
	}
	cL = 128
	*(*uint8)(unsafe.Add(a, uint32(l1+ac)+64)) = uint8(cL)
d:
	aC = ac + 1
	if 256 <= uint32(Z) {
		goto e
	}
	if 247 < uint32(Z) {
		goto a
	}
	aw = aC
f:
	aQ = 32 - aw
	if aQ == 0 {
		goto a
	}
	base.MemoryFill(m, l1+aw - -64, int32(0), aQ)
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	p = 16711935
	u = 8
	v = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = base.I32_rotr(aR&p, u) | base.I32_rotr(aR, v)&p
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = base.I32_rotr(aS&p, u) | base.I32_rotr(aS, v)&p
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = base.I32_rotr(aT&p, u) | base.I32_rotr(aT, v)&p
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = base.I32_rotr(aU&p, u) | base.I32_rotr(aU, v)&p
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = base.I32_rotr(aV&p, u) | base.I32_rotr(aV, v)&p
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = base.I32_rotr(aW&p, u) | base.I32_rotr(aW, v)&p
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = base.I32_rotr(aX&p, u) | base.I32_rotr(aX, v)&p
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = base.I32_rotr(aY&p, u) | base.I32_rotr(aY, v)&p
	aZ = -64
	a0 = l1 - aZ
	dX = m.G0
	c = dX + aZ
	a1 = a0 & 7
	l = a0
	a2 = 1
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if a1 != 0 {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	hF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cc ^ hF
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd ^ hG
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	hH = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ce ^ hH
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	hI = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cf ^ hI
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	hJ = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cg ^ hJ
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	hK = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ch ^ hK
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hL = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ci ^ hL
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	hM = *(*int64)(unsafe.Add(a, uint32(l)+56))
	ck = cc
	cl = cd
	cm = ce
	cn = cf
	co = cg
	cp = ch
	cq = ci
	cr = cj
	cs = cj ^ hM
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cs
	ax = 16384
	R = ck
	S = cl
	T = cm
	U = cn
	V = co
	W = cp
	X = cq
	Y = cr
j:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = 29
	o = 2040
	h = 3
	hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	F = 37
	hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	G = 45
	hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	H = 53
	w = 56
	hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	al = base.I32_wrap_i64(U)
	e = 6
	i = 16320
	hR = *(*int64)(unsafe.Add(a, uint32(al<<(uint(e)%32)&i)+uint32(_consts[81])))
	am = base.I32_wrap_i64(T)
	x = 2
	hS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(x)%32))&i)+uint32(_consts[82])))
	an = base.I32_wrap_i64(S)
	y = 10
	hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(y)%32))&i)+uint32(_consts[83])))
	ao = base.I32_wrap_i64(R)
	z = 18
	hU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(z)%32))&i)+uint32(_consts[84])))
	ct = hN ^ (hO ^ (hP ^ (hQ ^ (hR ^ (hS ^ (hT ^ hU))))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	hV = *(*int64)(unsafe.Add(a, uint32(eS<<(uint(e)%32))+uint32(_consts[78])))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	hW = *(*int64)(unsafe.Add(a, uint32(eT<<(uint(e)%32))+uint32(_consts[79])))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	hX = *(*int64)(unsafe.Add(a, uint32(eU<<(uint(e)%32))+uint32(_consts[80])))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	hY = *(*int64)(unsafe.Add(a, uint32(eV<<(uint(e)%32))+uint32(_consts[85])))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	hZ = *(*int64)(unsafe.Add(a, uint32(eW<<(uint(e)%32))+uint32(_consts[81])))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	h0 = *(*int64)(unsafe.Add(a, uint32(eX<<(uint(e)%32))+uint32(_consts[82])))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	h1 = *(*int64)(unsafe.Add(a, uint32(eY<<(uint(e)%32))+uint32(_consts[84])))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	h2 = *(*int64)(unsafe.Add(a, uint32(eZ<<(uint(e)%32))+uint32(_consts[83])))
	cu = ct ^ (hV ^ (hW ^ (hX ^ (hY ^ (hZ ^ (h0 ^ (h1 ^ h2)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cu
	ap = base.I32_wrap_i64(Y)
	h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(z)%32))&i)+uint32(_consts[84])))
	h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	h8 = *(*int64)(unsafe.Add(a, uint32(am<<(uint(e)%32)&i)+uint32(_consts[81])))
	h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(x)%32))&i)+uint32(_consts[82])))
	ia = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(y)%32))&i)+uint32(_consts[83])))
	cv = h3 ^ (h4 ^ (h5 ^ (h6 ^ (h7 ^ (h8 ^ (h9 ^ ia))))))
	ib = *(*int64)(unsafe.Add(a, uint32(eK<<(uint(e)%32))+uint32(_consts[84])))
	ic = *(*int64)(unsafe.Add(a, uint32(eL<<(uint(e)%32))+uint32(_consts[78])))
	id = *(*int64)(unsafe.Add(a, uint32(eM<<(uint(e)%32))+uint32(_consts[79])))
	ie = *(*int64)(unsafe.Add(a, uint32(eN<<(uint(e)%32))+uint32(_consts[80])))
	ig = *(*int64)(unsafe.Add(a, uint32(eO<<(uint(e)%32))+uint32(_consts[85])))
	ih = *(*int64)(unsafe.Add(a, uint32(eP<<(uint(e)%32))+uint32(_consts[81])))
	ii = *(*int64)(unsafe.Add(a, uint32(eQ<<(uint(e)%32))+uint32(_consts[83])))
	ij = *(*int64)(unsafe.Add(a, uint32(eR<<(uint(e)%32))+uint32(_consts[82])))
	cw = cv ^ (ib ^ (ic ^ (id ^ (ie ^ (ig ^ (ih ^ (ii ^ ij)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
	ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(y)%32))&i)+uint32(_consts[83])))
	aq = base.I32_wrap_i64(X)
	il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(z)%32))&i)+uint32(_consts[84])))
	im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	iq = *(*int64)(unsafe.Add(a, uint32(an<<(uint(e)%32)&i)+uint32(_consts[81])))
	ir = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(x)%32))&i)+uint32(_consts[82])))
	cx = ik ^ (il ^ (im ^ (in ^ (io ^ (ip ^ (iq ^ ir))))))
	is = *(*int64)(unsafe.Add(a, uint32(eC<<(uint(e)%32))+uint32(_consts[83])))
	it = *(*int64)(unsafe.Add(a, uint32(eD<<(uint(e)%32))+uint32(_consts[84])))
	iu = *(*int64)(unsafe.Add(a, uint32(eE<<(uint(e)%32))+uint32(_consts[78])))
	iv = *(*int64)(unsafe.Add(a, uint32(eF<<(uint(e)%32))+uint32(_consts[79])))
	iw = *(*int64)(unsafe.Add(a, uint32(eG<<(uint(e)%32))+uint32(_consts[80])))
	ix = *(*int64)(unsafe.Add(a, uint32(eH<<(uint(e)%32))+uint32(_consts[85])))
	iy = *(*int64)(unsafe.Add(a, uint32(eI<<(uint(e)%32))+uint32(_consts[82])))
	iz = *(*int64)(unsafe.Add(a, uint32(eJ<<(uint(e)%32))+uint32(_consts[81])))
	cy = cx ^ (is ^ (it ^ (iu ^ (iv ^ (iw ^ (ix ^ (iy ^ iz)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	iA = *(*int64)(unsafe.Add(a, uint32(ap<<(uint(e)%32)&i)+uint32(_consts[81])))
	iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(x)%32))&i)+uint32(_consts[82])))
	ar = base.I32_wrap_i64(W)
	iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(y)%32))&i)+uint32(_consts[83])))
	as = base.I32_wrap_i64(V)
	iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(z)%32))&i)+uint32(_consts[84])))
	iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	iG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	iH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	cz = iA ^ (iB ^ (iC ^ (iD ^ (iE ^ (iF ^ (iG ^ iH))))))
	iI = *(*int64)(unsafe.Add(a, uint32(eu<<(uint(e)%32))+uint32(_consts[81])))
	iJ = *(*int64)(unsafe.Add(a, uint32(ev<<(uint(e)%32))+uint32(_consts[82])))
	iK = *(*int64)(unsafe.Add(a, uint32(ew<<(uint(e)%32))+uint32(_consts[83])))
	iL = *(*int64)(unsafe.Add(a, uint32(ex<<(uint(e)%32))+uint32(_consts[84])))
	iM = *(*int64)(unsafe.Add(a, uint32(ey<<(uint(e)%32))+uint32(_consts[78])))
	iN = *(*int64)(unsafe.Add(a, uint32(ez<<(uint(e)%32))+uint32(_consts[79])))
	iO = *(*int64)(unsafe.Add(a, uint32(eA<<(uint(e)%32))+uint32(_consts[85])))
	iP = *(*int64)(unsafe.Add(a, uint32(eB<<(uint(e)%32))+uint32(_consts[80])))
	cA = cz ^ (iI ^ (iJ ^ (iK ^ (iL ^ (iM ^ (iN ^ (iO ^ iP)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cA
	iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	iR = *(*int64)(unsafe.Add(a, uint32(aq<<(uint(e)%32)&i)+uint32(_consts[81])))
	iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32))&i)+uint32(_consts[82])))
	iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(y)%32))&i)+uint32(_consts[83])))
	iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(z)%32))&i)+uint32(_consts[84])))
	iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	iW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	iX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	cB = iQ ^ (iR ^ (iS ^ (iT ^ (iU ^ (iV ^ (iW ^ iX))))))
	iY = *(*int64)(unsafe.Add(a, uint32(em<<(uint(e)%32))+uint32(_consts[85])))
	iZ = *(*int64)(unsafe.Add(a, uint32(en<<(uint(e)%32))+uint32(_consts[81])))
	i0 = *(*int64)(unsafe.Add(a, uint32(eo<<(uint(e)%32))+uint32(_consts[82])))
	i1 = *(*int64)(unsafe.Add(a, uint32(ep<<(uint(e)%32))+uint32(_consts[83])))
	i2 = *(*int64)(unsafe.Add(a, uint32(eq<<(uint(e)%32))+uint32(_consts[84])))
	i3 = *(*int64)(unsafe.Add(a, uint32(er<<(uint(e)%32))+uint32(_consts[78])))
	i4 = *(*int64)(unsafe.Add(a, uint32(es<<(uint(e)%32))+uint32(_consts[80])))
	i5 = *(*int64)(unsafe.Add(a, uint32(et<<(uint(e)%32))+uint32(_consts[79])))
	cC = cB ^ (iY ^ (iZ ^ (i0 ^ (i1 ^ (i2 ^ (i3 ^ (i4 ^ i5)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cC
	i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	i8 = *(*int64)(unsafe.Add(a, uint32(ar<<(uint(e)%32)&i)+uint32(_consts[81])))
	i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(x)%32))&i)+uint32(_consts[82])))
	ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(y)%32))&i)+uint32(_consts[83])))
	jb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(z)%32))&i)+uint32(_consts[84])))
	jc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	jd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	cD = i6 ^ (i7 ^ (i8 ^ (i9 ^ (ja ^ (jb ^ (jc ^ jd))))))
	je = *(*int64)(unsafe.Add(a, uint32(ee<<(uint(e)%32))+uint32(_consts[80])))
	jf = *(*int64)(unsafe.Add(a, uint32(ef<<(uint(e)%32))+uint32(_consts[85])))
	jg = *(*int64)(unsafe.Add(a, uint32(eg<<(uint(e)%32))+uint32(_consts[81])))
	jh = *(*int64)(unsafe.Add(a, uint32(eh<<(uint(e)%32))+uint32(_consts[82])))
	ji = *(*int64)(unsafe.Add(a, uint32(ei<<(uint(e)%32))+uint32(_consts[83])))
	jj = *(*int64)(unsafe.Add(a, uint32(ej<<(uint(e)%32))+uint32(_consts[84])))
	jk = *(*int64)(unsafe.Add(a, uint32(ek<<(uint(e)%32))+uint32(_consts[79])))
	jl = *(*int64)(unsafe.Add(a, uint32(el<<(uint(e)%32))+uint32(_consts[78])))
	cE = cD ^ (je ^ (jf ^ (jg ^ (jh ^ (ji ^ (jj ^ (jk ^ jl)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cE
	jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	jn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	jo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	jp = *(*int64)(unsafe.Add(a, uint32(as<<(uint(e)%32)&i)+uint32(_consts[81])))
	jq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(x)%32))&i)+uint32(_consts[82])))
	jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(y)%32))&i)+uint32(_consts[83])))
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(z)%32))&i)+uint32(_consts[84])))
	jt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	cF = jm ^ (jn ^ (jo ^ (jp ^ (jq ^ (jr ^ (js ^ jt))))))
	ju = *(*int64)(unsafe.Add(a, uint32(d6<<(uint(e)%32))+uint32(_consts[79])))
	jv = *(*int64)(unsafe.Add(a, uint32(d7<<(uint(e)%32))+uint32(_consts[80])))
	jw = *(*int64)(unsafe.Add(a, uint32(d8<<(uint(e)%32))+uint32(_consts[85])))
	jx = *(*int64)(unsafe.Add(a, uint32(d9<<(uint(e)%32))+uint32(_consts[81])))
	jy = *(*int64)(unsafe.Add(a, uint32(ea<<(uint(e)%32))+uint32(_consts[82])))
	jz = *(*int64)(unsafe.Add(a, uint32(eb<<(uint(e)%32))+uint32(_consts[83])))
	jA = *(*int64)(unsafe.Add(a, uint32(ec<<(uint(e)%32))+uint32(_consts[78])))
	jB = *(*int64)(unsafe.Add(a, uint32(ed<<(uint(e)%32))+uint32(_consts[84])))
	cG = cF ^ (ju ^ (jv ^ (jw ^ (jx ^ (jy ^ (jz ^ (jA ^ jB)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cG
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(x)%32))&i)+uint32(_consts[82])))
	jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(y)%32))&i)+uint32(_consts[83])))
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(z)%32))&i)+uint32(_consts[84])))
	jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[78])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[79])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[80])))
	jI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[81])))
	jJ = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[81])))
	jK = *(*int64)(unsafe.Add(a, uint32(ao<<(uint(e)%32)&i)+uint32(_consts[81])))
	cH = jC ^ (jD ^ (jE ^ (jF ^ (jG ^ (jH ^ (jI ^ (jJ ^ jK)))))))
	jL = *(*int64)(unsafe.Add(a, uint32(dY<<(uint(e)%32))+uint32(_consts[82])))
	jM = *(*int64)(unsafe.Add(a, uint32(dZ<<(uint(e)%32))+uint32(_consts[83])))
	jN = *(*int64)(unsafe.Add(a, uint32(d0<<(uint(e)%32))+uint32(_consts[84])))
	jO = *(*int64)(unsafe.Add(a, uint32(d1<<(uint(e)%32))+uint32(_consts[78])))
	jP = *(*int64)(unsafe.Add(a, uint32(d2<<(uint(e)%32))+uint32(_consts[79])))
	jQ = *(*int64)(unsafe.Add(a, uint32(d3<<(uint(e)%32))+uint32(_consts[80])))
	jR = *(*int64)(unsafe.Add(a, uint32(d4<<(uint(e)%32))+uint32(_consts[81])))
	jS = *(*int64)(unsafe.Add(a, uint32(d5<<(uint(e)%32))+uint32(_consts[85])))
	cI = cH ^ (jL ^ (jM ^ (jN ^ (jO ^ (jP ^ (jQ ^ (jR ^ jS)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = cI
	a3 = ax + 8
	if a3 != 16464 {
		ax = a3
		R = cH
		S = cx
		T = cv
		U = ct
		V = cF
		W = cD
		X = cB
		Y = cz
		goto j
	}
	if a1 != 0 {
		goto k
	}
	jT = *(*int64)(unsafe.Add(a, uint32(l)))
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = jT ^ jU ^ cI
	jV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	jW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = jV ^ jW ^ cy
	jX = *(*int64)(unsafe.Add(a, uint32(l)+16))
	jY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = jX ^ jY ^ cw
	jZ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = jZ ^ j0 ^ cu
	j1 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = j1 ^ j2 ^ cG
	j3 = *(*int64)(unsafe.Add(a, uint32(l)+40))
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = j3 ^ j4 ^ cE
	j5 = *(*int64)(unsafe.Add(a, uint32(l)+48))
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = j5 ^ j6 ^ cC
	j7 = *(*int64)(unsafe.Add(a, uint32(l)+56))
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = j7 ^ j8 ^ cA
l:
	ba = a2 - 1
	if ba != 0 {
		l = l - -64
		a2 = ba
		goto g
	}
	if l0 == 0 {
		goto m
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	m.StepsLeft = j - 1
	Fn17013(m, l1, 168)
	a = m.M
	j = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto n
	}
	m.StepsLeft = j
	return 1
c:
	aB = l1 + ac
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+64)))
	cK = cJ | int32(base.Ui32(int32(128))>>(uint(aA)%32))
	*(*uint8)(unsafe.Add(a, uint32(aB)+64)) = uint8(cK)
	goto d
e:
	if 503 < uint32(Z) {
		goto b
	}
	aD = 63 - ac
	if aD == 0 {
		goto b
	}
	base.MemoryFill(m, l1+aC - -64, int32(0), aD)
b:
	aE = -64
	aF = l1 - aE
	cM = m.G0
	b = cM + aE
	aG = aF & 7
	k = aF
	aH = 1
o:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if aG != 0 {
		goto p
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	fa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq ^ fa
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br ^ fb
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	fc = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs ^ fc
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	fd = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt ^ fd
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	fe = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu ^ fe
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ff = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv ^ ff
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	fg = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw ^ fg
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	fh = *(*int64)(unsafe.Add(a, uint32(k)+56))
	by = bq
	bz = br
	bA = bs
	bB = bt
	bC = bu
	bD = bv
	bE = bw
	bF = bx
	bG = bx ^ fh
q:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	at = 16384
	I = by
	J = bz
	K = bA
	L = bB
	N = bC
	O = bD
	P = bE
	Q = bF
r:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	A = 29
	n = 2040
	f = 3
	fi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	B = 37
	fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	C = 45
	fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	D = 53
	q = 56
	fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	ad = base.I32_wrap_i64(L)
	d = 6
	g = 16320
	fm = *(*int64)(unsafe.Add(a, uint32(ad<<(uint(d)%32)&g)+uint32(_consts[81])))
	ae = base.I32_wrap_i64(K)
	r = 2
	fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(r)%32))&g)+uint32(_consts[82])))
	af = base.I32_wrap_i64(J)
	s = 10
	fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(s)%32))&g)+uint32(_consts[83])))
	ag = base.I32_wrap_i64(I)
	t = 18
	fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(t)%32))&g)+uint32(_consts[84])))
	bH = fi ^ (fj ^ (fk ^ (fl ^ (fm ^ (fn ^ (fo ^ fp))))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	fq = *(*int64)(unsafe.Add(a, uint32(dH<<(uint(d)%32))+uint32(_consts[78])))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	fr = *(*int64)(unsafe.Add(a, uint32(dI<<(uint(d)%32))+uint32(_consts[79])))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	fs = *(*int64)(unsafe.Add(a, uint32(dJ<<(uint(d)%32))+uint32(_consts[80])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	ft = *(*int64)(unsafe.Add(a, uint32(dK<<(uint(d)%32))+uint32(_consts[85])))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	fu = *(*int64)(unsafe.Add(a, uint32(dL<<(uint(d)%32))+uint32(_consts[81])))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	fv = *(*int64)(unsafe.Add(a, uint32(dM<<(uint(d)%32))+uint32(_consts[82])))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	fw = *(*int64)(unsafe.Add(a, uint32(dN<<(uint(d)%32))+uint32(_consts[84])))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	fx = *(*int64)(unsafe.Add(a, uint32(dO<<(uint(d)%32))+uint32(_consts[83])))
	bI = bH ^ (fq ^ (fr ^ (fs ^ (ft ^ (fu ^ (fv ^ (fw ^ fx)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	ah = base.I32_wrap_i64(Q)
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(t)%32))&g)+uint32(_consts[84])))
	fz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	fD = *(*int64)(unsafe.Add(a, uint32(ae<<(uint(d)%32)&g)+uint32(_consts[81])))
	fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(r)%32))&g)+uint32(_consts[82])))
	fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(s)%32))&g)+uint32(_consts[83])))
	bJ = fy ^ (fz ^ (fA ^ (fB ^ (fC ^ (fD ^ (fE ^ fF))))))
	fG = *(*int64)(unsafe.Add(a, uint32(dz<<(uint(d)%32))+uint32(_consts[84])))
	fH = *(*int64)(unsafe.Add(a, uint32(dA<<(uint(d)%32))+uint32(_consts[78])))
	fI = *(*int64)(unsafe.Add(a, uint32(dB<<(uint(d)%32))+uint32(_consts[79])))
	fJ = *(*int64)(unsafe.Add(a, uint32(dC<<(uint(d)%32))+uint32(_consts[80])))
	fK = *(*int64)(unsafe.Add(a, uint32(dD<<(uint(d)%32))+uint32(_consts[85])))
	fL = *(*int64)(unsafe.Add(a, uint32(dE<<(uint(d)%32))+uint32(_consts[81])))
	fM = *(*int64)(unsafe.Add(a, uint32(dF<<(uint(d)%32))+uint32(_consts[83])))
	fN = *(*int64)(unsafe.Add(a, uint32(dG<<(uint(d)%32))+uint32(_consts[82])))
	bK = bJ ^ (fG ^ (fH ^ (fI ^ (fJ ^ (fK ^ (fL ^ (fM ^ fN)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(s)%32))&g)+uint32(_consts[83])))
	ai = base.I32_wrap_i64(P)
	fP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(t)%32))&g)+uint32(_consts[84])))
	fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	fU = *(*int64)(unsafe.Add(a, uint32(af<<(uint(d)%32)&g)+uint32(_consts[81])))
	fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(r)%32))&g)+uint32(_consts[82])))
	bL = fO ^ (fP ^ (fQ ^ (fR ^ (fS ^ (fT ^ (fU ^ fV))))))
	fW = *(*int64)(unsafe.Add(a, uint32(dr<<(uint(d)%32))+uint32(_consts[83])))
	fX = *(*int64)(unsafe.Add(a, uint32(ds<<(uint(d)%32))+uint32(_consts[84])))
	fY = *(*int64)(unsafe.Add(a, uint32(dt<<(uint(d)%32))+uint32(_consts[78])))
	fZ = *(*int64)(unsafe.Add(a, uint32(du<<(uint(d)%32))+uint32(_consts[79])))
	f0 = *(*int64)(unsafe.Add(a, uint32(dv<<(uint(d)%32))+uint32(_consts[80])))
	f1 = *(*int64)(unsafe.Add(a, uint32(dw<<(uint(d)%32))+uint32(_consts[85])))
	f2 = *(*int64)(unsafe.Add(a, uint32(dx<<(uint(d)%32))+uint32(_consts[82])))
	f3 = *(*int64)(unsafe.Add(a, uint32(dy<<(uint(d)%32))+uint32(_consts[81])))
	bM = bL ^ (fW ^ (fX ^ (fY ^ (fZ ^ (f0 ^ (f1 ^ (f2 ^ f3)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	f4 = *(*int64)(unsafe.Add(a, uint32(ah<<(uint(d)%32)&g)+uint32(_consts[81])))
	f5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(r)%32))&g)+uint32(_consts[82])))
	aj = base.I32_wrap_i64(O)
	f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(s)%32))&g)+uint32(_consts[83])))
	ak = base.I32_wrap_i64(N)
	f7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(t)%32))&g)+uint32(_consts[84])))
	f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	bN = f4 ^ (f5 ^ (f6 ^ (f7 ^ (f8 ^ (f9 ^ (ga ^ gb))))))
	gc = *(*int64)(unsafe.Add(a, uint32(dj<<(uint(d)%32))+uint32(_consts[81])))
	gd = *(*int64)(unsafe.Add(a, uint32(dk<<(uint(d)%32))+uint32(_consts[82])))
	ge = *(*int64)(unsafe.Add(a, uint32(dl<<(uint(d)%32))+uint32(_consts[83])))
	gf = *(*int64)(unsafe.Add(a, uint32(dm<<(uint(d)%32))+uint32(_consts[84])))
	gg = *(*int64)(unsafe.Add(a, uint32(dn<<(uint(d)%32))+uint32(_consts[78])))
	gh = *(*int64)(unsafe.Add(a, uint32(do<<(uint(d)%32))+uint32(_consts[79])))
	gi = *(*int64)(unsafe.Add(a, uint32(dp<<(uint(d)%32))+uint32(_consts[85])))
	gj = *(*int64)(unsafe.Add(a, uint32(dq<<(uint(d)%32))+uint32(_consts[80])))
	bO = bN ^ (gc ^ (gd ^ (ge ^ (gf ^ (gg ^ (gh ^ (gi ^ gj)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	gl = *(*int64)(unsafe.Add(a, uint32(ai<<(uint(d)%32)&g)+uint32(_consts[81])))
	gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(r)%32))&g)+uint32(_consts[82])))
	gn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32))&g)+uint32(_consts[83])))
	gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(t)%32))&g)+uint32(_consts[84])))
	gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	bP = gk ^ (gl ^ (gm ^ (gn ^ (gp ^ (gq ^ (gr ^ gs))))))
	gt = *(*int64)(unsafe.Add(a, uint32(db<<(uint(d)%32))+uint32(_consts[85])))
	gu = *(*int64)(unsafe.Add(a, uint32(dc<<(uint(d)%32))+uint32(_consts[81])))
	gv = *(*int64)(unsafe.Add(a, uint32(dd<<(uint(d)%32))+uint32(_consts[82])))
	gw = *(*int64)(unsafe.Add(a, uint32(de<<(uint(d)%32))+uint32(_consts[83])))
	gx = *(*int64)(unsafe.Add(a, uint32(df<<(uint(d)%32))+uint32(_consts[84])))
	gy = *(*int64)(unsafe.Add(a, uint32(dg<<(uint(d)%32))+uint32(_consts[78])))
	gz = *(*int64)(unsafe.Add(a, uint32(dh<<(uint(d)%32))+uint32(_consts[80])))
	gA = *(*int64)(unsafe.Add(a, uint32(di<<(uint(d)%32))+uint32(_consts[79])))
	bQ = bP ^ (gt ^ (gu ^ (gv ^ (gw ^ (gx ^ (gy ^ (gz ^ gA)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	gB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	gC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	gD = *(*int64)(unsafe.Add(a, uint32(aj<<(uint(d)%32)&g)+uint32(_consts[81])))
	gE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(r)%32))&g)+uint32(_consts[82])))
	gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(s)%32))&g)+uint32(_consts[83])))
	gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(t)%32))&g)+uint32(_consts[84])))
	gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	bR = gB ^ (gC ^ (gD ^ (gE ^ (gF ^ (gG ^ (gH ^ gI))))))
	gJ = *(*int64)(unsafe.Add(a, uint32(c3<<(uint(d)%32))+uint32(_consts[80])))
	gK = *(*int64)(unsafe.Add(a, uint32(c4<<(uint(d)%32))+uint32(_consts[85])))
	gL = *(*int64)(unsafe.Add(a, uint32(c5<<(uint(d)%32))+uint32(_consts[81])))
	gM = *(*int64)(unsafe.Add(a, uint32(c6<<(uint(d)%32))+uint32(_consts[82])))
	gN = *(*int64)(unsafe.Add(a, uint32(c7<<(uint(d)%32))+uint32(_consts[83])))
	gO = *(*int64)(unsafe.Add(a, uint32(c8<<(uint(d)%32))+uint32(_consts[84])))
	gP = *(*int64)(unsafe.Add(a, uint32(c9<<(uint(d)%32))+uint32(_consts[79])))
	gQ = *(*int64)(unsafe.Add(a, uint32(da<<(uint(d)%32))+uint32(_consts[78])))
	bS = bR ^ (gJ ^ (gK ^ (gL ^ (gM ^ (gN ^ (gO ^ (gP ^ gQ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	gR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	gS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	gU = *(*int64)(unsafe.Add(a, uint32(ak<<(uint(d)%32)&g)+uint32(_consts[81])))
	gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(r)%32))&g)+uint32(_consts[82])))
	gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(s)%32))&g)+uint32(_consts[83])))
	gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(t)%32))&g)+uint32(_consts[84])))
	gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	bT = gR ^ (gS ^ (gT ^ (gU ^ (gV ^ (gW ^ (gX ^ gY))))))
	gZ = *(*int64)(unsafe.Add(a, uint32(cV<<(uint(d)%32))+uint32(_consts[79])))
	g0 = *(*int64)(unsafe.Add(a, uint32(cW<<(uint(d)%32))+uint32(_consts[80])))
	g1 = *(*int64)(unsafe.Add(a, uint32(cX<<(uint(d)%32))+uint32(_consts[85])))
	g2 = *(*int64)(unsafe.Add(a, uint32(cY<<(uint(d)%32))+uint32(_consts[81])))
	g3 = *(*int64)(unsafe.Add(a, uint32(cZ<<(uint(d)%32))+uint32(_consts[82])))
	g4 = *(*int64)(unsafe.Add(a, uint32(c0<<(uint(d)%32))+uint32(_consts[83])))
	g5 = *(*int64)(unsafe.Add(a, uint32(c1<<(uint(d)%32))+uint32(_consts[78])))
	g6 = *(*int64)(unsafe.Add(a, uint32(c2<<(uint(d)%32))+uint32(_consts[84])))
	bU = bT ^ (gZ ^ (g0 ^ (g1 ^ (g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(r)%32))&g)+uint32(_consts[82])))
	g8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(s)%32))&g)+uint32(_consts[83])))
	g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(t)%32))&g)+uint32(_consts[84])))
	ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[78])))
	hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[79])))
	hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[80])))
	hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[81])))
	he = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[81])))
	hf = *(*int64)(unsafe.Add(a, uint32(ag<<(uint(d)%32)&g)+uint32(_consts[81])))
	bV = g7 ^ (g8 ^ (g9 ^ (ha ^ (hb ^ (hc ^ (hd ^ (he ^ hf)))))))
	hg = *(*int64)(unsafe.Add(a, uint32(cN<<(uint(d)%32))+uint32(_consts[82])))
	hh = *(*int64)(unsafe.Add(a, uint32(cO<<(uint(d)%32))+uint32(_consts[83])))
	hi = *(*int64)(unsafe.Add(a, uint32(cP<<(uint(d)%32))+uint32(_consts[84])))
	hj = *(*int64)(unsafe.Add(a, uint32(cQ<<(uint(d)%32))+uint32(_consts[78])))
	hk = *(*int64)(unsafe.Add(a, uint32(cR<<(uint(d)%32))+uint32(_consts[79])))
	hl = *(*int64)(unsafe.Add(a, uint32(cS<<(uint(d)%32))+uint32(_consts[80])))
	hm = *(*int64)(unsafe.Add(a, uint32(cT<<(uint(d)%32))+uint32(_consts[81])))
	hn = *(*int64)(unsafe.Add(a, uint32(cU<<(uint(d)%32))+uint32(_consts[85])))
	bW = bV ^ (hg ^ (hh ^ (hi ^ (hj ^ (hk ^ (hl ^ (hm ^ hn)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	aI = at + 8
	if aI != 16464 {
		at = aI
		I = bV
		J = bL
		K = bJ
		L = bH
		N = bT
		O = bR
		P = bP
		Q = bN
		goto r
	}
	if aG != 0 {
		goto s
	}
	ho = *(*int64)(unsafe.Add(a, uint32(k)))
	hp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ho ^ hp ^ bW
	hq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	hr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = hq ^ hr ^ bM
	hs = *(*int64)(unsafe.Add(a, uint32(k)+16))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = hs ^ ht ^ bK
	hu = *(*int64)(unsafe.Add(a, uint32(k)+24))
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = hu ^ hv ^ bI
	hw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = hw ^ hx ^ bU
	hy = *(*int64)(unsafe.Add(a, uint32(k)+40))
	hz = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = hy ^ hz ^ bS
	hA = *(*int64)(unsafe.Add(a, uint32(k)+48))
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hA ^ hB ^ bQ
	hC = *(*int64)(unsafe.Add(a, uint32(k)+56))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = hC ^ hD ^ bO
t:
	aP = aH - 1
	if aP != 0 {
		k = k - -64
		aH = aP
		goto o
	}
	aw = 0
	goto f
p:
	bb = *(*int64)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi ^ e9
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj ^ bh
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk ^ bg
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl ^ bf
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm ^ be
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn ^ bd
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo ^ bc
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	by = bi
	bz = bj
	bA = bk
	bB = bl
	bC = bm
	bD = bn
	bE = bo
	bF = bp
	bG = bp ^ bb
	goto q
s:
	aa = -64
u:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	aJ = l1 + aa
	au = -64
	aK = aJ - au
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = k + aa
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL-au))))
	aM = b + aa
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aM-au))))
	dS = dP ^ (dQ ^ dR)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dS)
	av = 65
	aN = aJ + av
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aL+av))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+av))))
	dW = dT ^ (dU ^ dV)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dW)
	aO = aa + 2
	if aO != 0 {
		aa = aO
		goto u
	}
	goto t
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	hE = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ hE
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b5 ^ b3
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b6 ^ b2
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b7 ^ b1
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b8 ^ b0
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b9 ^ bZ
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ca ^ bY
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	ck = b4
	cl = b5
	cm = b6
	cn = b7
	co = b8
	cp = b9
	cq = ca
	cr = cb
	cs = cb ^ bX
	goto i
k:
	ab = -64
v:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a4 = l1 + ab
	ay = -64
	a5 = a4 - ay
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = l + ab
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6-ay))))
	a7 = c + ab
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(a7-ay))))
	e3 = e0 ^ (e1 ^ e2)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(e3)
	az = 65
	a8 = a4 + az
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+az))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+az))))
	e7 = e4 ^ (e5 ^ e6)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(e7)
	a9 = ab + 2
	if a9 != 0 {
		ab = a9
		goto v
	}
	goto l
m:
	m.StepsLeft = j
	return 0
n:
	m.StepsLeft = j
	return 0
}
func Fn17907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, F, c, G, q, r, s, h, H, I, k, J, K, L, f, t int32
	var N, u, e, i, O, P, l, n, Q, R, S, j, T, U, V, W int32
	var X, Y, Z, aa, g, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, w, o, am, an, ao, ap, aq, ar, x, as, at, y, z, A, au int32
	var B, av, aw, ax, ay, az, aA, aB, C, D, aC, E, d int32
	p = 0
	F = m.G0
	c = F - 80
	m.G0 = c
	if l1 == p {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = G
g:
	if q <= 0 {
		d = 1
		goto b
	}
	r = l3 + 8
	s = l3 + 4
	h = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 9104394
	m.StepsLeft = a - 1
	H = Fn15250(m, l2, 9094926, c - -64)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto i
	}
	k = 0
	if base.B2i32(l1 == k)|base.B2i32(h < k) != 0 {
		f = k
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J <= h {
		f = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K+h<<2)))
	f = L
d:
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(b, uint32(t)))
	u = N
k:
	if 0 < u {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9104394
	m.StepsLeft = a - 1
	av = Fn15250(m, l2, 9060218, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	ay = Fn17972(m, l2, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto o
	}
	m.StepsLeft = a - 1
	aA = Fn15235(m, l2, 9104343)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		d = 0
		goto b
	}
	C = 1
	D = h + C
	if l1 == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = aC
q:
	if D < E {
		h = D
		goto h
	}
	d = C
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return d
f:
	q = -1
	goto g
a:
	m.StepsLeft = a
	return 0
i:
	d = 0
	goto b
j:
	u = -1
	goto k
l:
	e = 0
	i = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 9104394
	m.StepsLeft = a - 1
	O = Fn15250(m, l2, 9094872, c+48)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(i < n) != 0 {
		j = n
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	if Q <= i {
		j = 0
		goto e
	}
	R = *(*int32)(unsafe.Add(b, uint32(l)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R+i<<2)))
	j = S
e:
	T = *(*int32)(unsafe.Add(b, uint32(j)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	default:
		d = e
		goto b
	}
u:
	goto m
c:
	z = i + 1
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(b, uint32(A)))
	B = au
w:
	if z < B {
		i = z
		goto r
	}
	goto u
t:
	g = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	v = Fn18040(m, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn17280(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 9104394
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = r
	m.StepsLeft = a - 1
	ae = Fn15250(m, l2, 9059730, c+32)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn15038(m, l2, v)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn15235(m, l2, 9104343)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		d = e
		goto b
	}
	if g == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	al = Fn17717(m, ak)
	b = m.M
	a = m.StepsLeft
	w = al
y:
	if w <= 0 {
		goto c
	}
	o = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn18041(m, g, o)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn18157(m, l2, ac, am, l3+12)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	aq = Fn15235(m, l2, 9104343)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto A
	}
	d = e
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9104394
	m.StepsLeft = a - 1
	U = Fn15250(m, l2, 9060715, c+16)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		d = e
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	X = Fn15038(m, l2, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Z = Fn15235(m, l2, 9104343)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		d = e
		goto b
	}
	goto c
x:
	w = 0
	goto y
A:
	x = o + 1
	if g == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	at = Fn17717(m, as)
	b = m.M
	a = m.StepsLeft
	y = at
C:
	if y <= x {
		goto c
	}
	o = x
	goto z
B:
	y = 0
	goto C
v:
	B = -1
	goto w
n:
	d = 0
	goto b
o:
	d = 0
	goto b
p:
	E = -1
	goto q
}
func Fn18056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, L, c, o, N, O, P, l, k, n, Q, f, R, u, S, T int32
	var v, w, U, V, x, W, X, Y, Z, aa, y, ab, ac, z, A, ad int32
	var ae, B, af, j, ag, C, D, g, ah, ai, p, aj, ak, al, h, am int32
	var an, ao, ap, aq, q, E, ar, r, as, F, G, H, I, at, au, J int32
	var av, e, i, aw, K, s, d int32
	t = 0
	L = m.G0
	c = L - 96
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	if l3&196608 == t {
		goto e
	}
	if l1 != 0 {
		goto i
	}
	o = 0
	if base.B2i32(l2 == o)|0 != 0 {
		l = o
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(l2)))
	if N <= o {
		l = 0
		goto f
	}
	O = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(b, uint32(O+0)))
	l = P
f:
	if l == 0 {
		goto j
	}
	k = l
	n = 1
k:
	Q = *(*int32)(unsafe.Add(b, uint32(k)+44))
	m.StepsLeft = a - 1
	f = Fn18194(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 != 0 {
		goto l
	}
	u = 57
	if f == 0 {
		d = u
		goto b
	}
	m.StepsLeft = a - 1
	S = Fn16644(m, f, 8923221)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = u
		goto b
	}
	v = 58
	w = c + 16
	m.StepsLeft = a - 1
	U = Fn16648(m, f, w, c+12)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = v
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn17281(m, w)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x == 415 {
		goto m
	}
	if x != 715 {
		d = v
		goto b
	}
	if l3&131072 != 0 {
		goto e
	}
	d = 60
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
c:
	aw = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if l3 == aw {
		goto n
	}
	K = 61
o:
	if e == 60 {
		goto p
	}
	s = e
q:
	if l0 == 0 {
		d = s
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i - base.B2i32(i != 0)&base.B2i32(uint32(e-59) < 2)
	d = s
	goto b
e:
	d = 0
	goto b
g:
	if l2 == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l2)))
	C = ag
s:
	if n < C {
		goto t
	}
	G = k
	H = n
	I = f
u:
	m.StepsLeft = a - 1
	at = Fn18220(m, G)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn18057(m, I, at, c+8)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if J != 0 {
		e = J
		i = H
		goto c
	}
	goto e
d:
	e = j
	i = 0
	goto c
v:
	y = 57
	if f == 0 {
		j = y
		goto d
	}
	m.StepsLeft = a - 1
	ab = Fn16644(m, f, 8923221)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		j = y
		goto d
	}
	z = 58
	A = c + 16
	m.StepsLeft = a - 1
	ad = Fn16648(m, f, A, c+12)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		j = z
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn17281(m, A)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if B != 415 {
		goto w
	}
	if l3&65536 != 0 {
		goto g
	}
x:
	j = 60
	goto d
y:
	m.StepsLeft = a - 1
	Z = Fn18084(m, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 2 {
		goto z
	}
	j = 57
	goto d
l:
	m.StepsLeft = a - 1
	X = Fn18084(m, k)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 2 {
		goto v
	}
	e = 56
	i = 0
	goto c
m:
	if l3&65536 != 0 {
		goto e
	}
	d = 60
	goto b
j:
	if l2 != 0 {
		goto y
	}
	d = 57
	goto b
i:
	k = l1
	n = 0
	goto k
a:
	m.StepsLeft = a
	return 0
z:
	e = 56
	i = t
	goto c
w:
	if B != 715 {
		j = z
		goto d
	}
	if l3&131072 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3 & -65537
	goto g
r:
	C = -1
	goto s
t:
	D = k
	g = n
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn18220(m, D)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = 0
	if base.B2i32(l2 == p)|base.B2i32(g < p) != 0 {
		h = p
		goto h
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)))
	if aj <= g {
		h = 0
		goto h
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(b, uint32(ak+g<<2)))
	h = al
h:
	m.StepsLeft = a - 1
	am = Fn18084(m, h)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 2 {
		goto B
	}
	if h != 0 {
		goto C
	}
	q = 0
D:
	m.StepsLeft = a - 1
	E = Fn18057(m, q, ah, c+8)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if E != 0 {
		e = E
		i = g
		goto c
	}
	r = g + 1
	if l2 == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(b, uint32(l2)))
	F = as
F:
	if r < F {
		D = h
		g = r
		goto A
	}
	G = h
	H = r
	I = q
	goto u
B:
	e = 56
	i = g
	goto c
C:
	ao = *(*int32)(unsafe.Add(b, uint32(h)+44))
	m.StepsLeft = a - 1
	ap = Fn18194(m, ao)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = ap
	goto D
E:
	F = -1
	goto F
n:
	K = 60
	goto o
p:
	s = K
	goto q
}
func Fn18112(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, aa, aI, o, ab, aJ, k, D, E, aK, aL, aM, h, aN int32
	var p, aO, ac, aP, aQ, ad, ae, F, af, G, H, aR, aS, aT, I, ag int32
	var aU, aV, aW, c, q, ah, aX, J, e, r, aY, ai, s, K, t, aZ int32
	var aj, u, L, v, a0, N, w, O, x, a1, ak, al, f, g, l, am int32
	var a2, y, P, a3, an, ao, ap, aq, Q, ar, R, i, j, z, as, a4 int32
	var at, au, av, n, a5, aw, ax, a6, a7, S, ay, az, T, U, a8, a9 int32
	var ba, V, aA, aB, bb, bc, bd, W, be, aC, bf, bg, aD, aE, aF, X int32
	var Y, bh, bi, bj, Z, aG, aH, bk, bl, bm, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if C == 0 {
		goto d
	}
	aa = d + 52
	if C == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	o = aI
o:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ab != 0 {
		goto p
	}
q:
	if 0 < o {
		goto r
	}
	if o == 0 {
		goto d
	}
s:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = F
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == F {
		goto t
	}
	ag = af
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 62
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ag
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		A = F
		goto e
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ah = -2
	if c == 0 {
		S = ah
		goto g
	}
	if q == 0 {
		goto v
	}
	J = 1
	if q == J {
		goto w
	}
	e = q - J
x:
	r = 0
	if base.B2i32(c&3 == r)|base.B2i32(e == r) == r {
		goto y
	}
	f = c
	g = e
	l = base.B2i32(e != r)
c:
	if l == 0 {
		goto h
	}
	am = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(am == a2)|base.B2i32(uint32(g) < 4) == am {
		goto z
	}
	ar = f
	R = g
A:
	if R == 0 {
		goto h
	}
	i = ar
	j = R
b:
	z = i
	as = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 0 == a4 {
		goto C
	}
	at = 1
	au = as - at
	if au != 0 {
		z = z + at
		as = au
		goto B
	}
h:
	av = 0
D:
	if av != 0 {
		S = ah
		goto g
	}
	n = q
E:
	if 2 <= uint32(n) {
		goto F
	}
	aw = n
G:
	ax = 0
	m.StepsLeft = b - 1
	a6 = Fn18017(m, B, c, aw, ax, 1, ax)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = a6
g:
	if 0 < S {
		goto f
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az == ay {
		goto H
	}
	aA = az
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 63
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aA
	aB = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, aB, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		A = aB
		goto e
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if W == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if W == 0 {
		aD = -2
		goto J
	}
	aC = 0
	m.StepsLeft = b - 1
	bf = Fn18017(m, B, W, be, aC, 7, aC)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aD = bf
J:
	if 0 < aD {
		goto i
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF == aE {
		goto K
	}
	aG = aF
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aG
	aH = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, aH, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		A = aH
		goto e
	}
i:
	A = 1
e:
	m.StepsLeft = b
	return A
n:
	o = -1
	goto o
p:
	m.StepsLeft = b - 1
	Fn17010(m, ab, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		*(*int32)(unsafe.Add(a, uint32(aa))) = 0
		goto q
	}
a:
	m.StepsLeft = b
	return 0
r:
	k = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = 0
	if base.B2i32(D == E)|base.B2i32(k < E) != 0 {
		h = E
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK <= k {
		h = 0
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+k<<2)))
	h = aM
j:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if h != 0 {
		goto N
	}
	ad = -2
O:
	if 0 < ad {
		goto d
	}
	ae = k + 1
	if ae != o {
		k = ae
		goto M
	}
	goto s
N:
	m.StepsLeft = b - 1
	p = Fn26286(m, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(p) {
		goto P
	}
	ac = p
Q:
	m.StepsLeft = b - 1
	aP = Fn18017(m, B, h, ac, aN, 2, aa)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ad = aP
	goto O
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h+p-1))))
	ac = p - base.B2i32(aO == 0)
	goto Q
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = 0
	if base.B2i32(G == H)|0 != 0 {
		I = H
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR <= H {
		I = 0
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+0)))
	I = aT
k:
	ag = I
	goto u
v:
	m.StepsLeft = b - 1
	aX = Fn26286(m, c)
	a = m.M
	b = m.StepsLeft
	n = aX
	goto E
w:
	e = J
	goto x
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 0 {
		goto R
	}
	ai = 1
	s = e - ai
	K = 0
	t = c + ai
	if base.B2i32(t&3 == K)|base.B2i32(s == K) != 0 {
		f = t
		g = s
		l = base.B2i32(s != K)
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aZ == 0 {
		i = t
		j = s
		goto b
	}
	aj = 2
	u = e - aj
	L = 0
	v = c + aj
	if base.B2i32(v&3 == L)|base.B2i32(u == L) != 0 {
		f = v
		g = u
		l = base.B2i32(u != L)
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a0 == 0 {
		i = v
		j = u
		goto b
	}
	N = 3
	w = e - N
	O = 0
	x = c + N
	if base.B2i32(x&N == O)|base.B2i32(w == O) != 0 {
		f = x
		g = w
		l = base.B2i32(w != O)
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1 == 0 {
		i = x
		j = w
		goto b
	}
	ak = 4
	al = e - ak
	f = c + ak
	g = al
	l = base.B2i32(al != 0)
	goto c
R:
	i = c
	j = e
	goto b
z:
	y = f
	P = g
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	an = a3 ^ 0
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		i = y
		j = P
		goto b
	}
	ap = 4
	aq = y + ap
	Q = P - ap
	if 3 < uint32(Q) {
		y = aq
		P = Q
		goto S
	}
	ar = aq
	R = Q
	goto A
C:
	av = z
	goto D
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+c-1))))
	aw = n - base.B2i32(a5 == 0)
	goto G
H:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	U = 0
	if base.B2i32(T == U)|0 != 0 {
		V = U
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a8 <= U {
		V = 0
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+0)))
	V = ba
l:
	aA = V
	goto I
K:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Y = 0
	if base.B2i32(X == Y)|0 != 0 {
		Z = Y
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if bh <= Y {
		Z = 0
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+0)))
	Z = bj
m:
	aG = Z
	goto L
}
func Fn18181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, c, i, l, J, K, t, L, u, v, n, w, N, O, o int32
	var f, P, Q, R, S, T, U, V, W, X, e, Y, Z, aa, ab, ac int32
	var x, ad, ae, y, af, z, g, p, q, ag, ah, ai, d, aj, A, h int32
	var r, ak, al, am, j, an, ao, ap, aq, ar, B, as, C, D, E, at int32
	var F, au, av, aw, ax, ay, az, aA, aB, aC, G, aD, H, aE, s int32
	_ = aq
	k = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = c + 8
	if l == k {
		goto h
	}
	u = 1048576
	if u <= l2 {
		goto i
	}
	v = l2
j:
	n = 0
	m.StepsLeft = b - 1
	w = Fn15106(m, l, c+12, v, 58639896, l4, l5, l6, l7, n, n, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if w <= 0 {
		goto k
	}
l:
	o = w
m:
	if o <= 0 {
		s = o
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	W = Fn18179(m, c+4, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aa = Fn15403(m, Y, Z-i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ac - i
	if x != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	z = af
s:
	if 0 < z {
		goto t
	}
u:
	m.StepsLeft = b - 1
	au = Fn18182(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17716(m, aw, 10375)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	s = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8581414)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn16184(m, 13, 786690, t, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		o = 0
		goto m
	}
a:
	m.StepsLeft = b
	return 0
i:
	v = u
	goto j
k:
	m.StepsLeft = b - 1
	Fn15126(m, l, 58639896)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn15402(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn17716(m, R, 10144)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn17010(m, T, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, f, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto o
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17716(m, aA, 10376)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, G, 8645749)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	Fn16184(m, 13, 524554, H, H)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = G
	goto c
b:
	m.StepsLeft = b - 1
	Fn15122(m, e, 58639832)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
d:
	if e == 0 {
		goto e
	}
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, ae, i, x)
	goto q
r:
	z = -1
	goto s
t:
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	if base.B2i32(p == q)|base.B2i32(g < q) != 0 {
		d = q
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag <= g {
		d = 0
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g<<2)))
	d = ai
f:
	if d == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aj
x:
	if 0 < A {
		goto y
	}
z:
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at
B:
	if D < F {
		g = D
		goto v
	}
	goto u
w:
	A = -1
	goto x
y:
	h = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(h < r) != 0 {
		j = r
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= h {
		j = 0
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+h<<2)))
	j = am
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	ao = Fn17713(m, an, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn17719(m, d, h, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = h + 1
	if d == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	C = as
E:
	if B < C {
		h = B
		goto C
	}
	goto z
D:
	C = -1
	goto E
A:
	F = -1
	goto B
}
func Fn19451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aY, l, c, aZ, h, ab, ac, ad, ae, af, g, i, a0, a1, j int32
	var y, a2, z, A, ag, a3, ah, ai, aj, B, C, a4, D, ak, E, F int32
	var al, a5, G, d, a6, a7, a8, f, H, a9, ba, I, J, am, bb, an int32
	var ao, ap, K, L, bc, N, aq, o, e, bd, be, bf, ar, p, as, bg int32
	var bh, bi, bj, at, O, bk, au, P, av, bl, bm, bn, aw, q, ax, bo int32
	var bp, bq, br, ay, Q, bs, az, R, aA, bt, bu, bv, aB, r, aC, bw int32
	var bx, by, bz, aD, S, bA, aE, T, aF, bB, bC, bD, aG, s, aH, bE int32
	var bF, bG, bH, aI, U, bI, aJ, V, aK, bJ, bK, bL, aL, t, aM, bM int32
	var bN, bO, bP, aN, W, bQ, aO, X, aP, bR, bS, bT, aQ, u, aR, bU int32
	var bV, bW, bX, aS, Y, bY, aT, Z, aU, aV, bZ, b0, b1, b2, k, aW int32
	var n, aX, b3, aa int32
	var v, w int64
	_, _ = a0, a7
	x = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	m.StepsLeft = b - 1
	c = Fn17007(m, 56, 9104394, x)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if c == 0 {
		aa = x
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1 + 240
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 192
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1 + 144
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 48
	if l3 != 0 {
		goto o
	}
p:
	aa = c
e:
	m.G0 = l + 16
	m.StepsLeft = b
	return aa
a:
	m.StepsLeft = b
	return 0
o:
	ab = c + 40
	ac = c + 32
	ad = c + 24
	ae = c + 16
	af = c + 8
	g = l3
	i = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 9004817
	a1 = m.G0
	j = a1 - 32
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	y = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if y == 0 {
		goto r
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if a2 != 0 {
		goto s
	}
	F = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = F + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	if a5 == y {
		F = al
		goto t
	}
	G = al - 1
f:
	d = G + g
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 != 0 {
		goto u
	}
	if i != 0 {
		aX = i
		goto g
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn17010(m, c, 9104394, aV)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8559409)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	m.StepsLeft = b - 1
	Fn16184(m, 57, 245, 8798687, l)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = aV
	goto e
v:
	m.StepsLeft = b - 1
	Fn26266(m, c, 6, 8, 12346)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+aX<<3))) = 0
	goto p
g:
	goto v
c:
	if n < 6 {
		g = d + e
		i = n
		goto q
	}
	aX = n
	goto g
b:
	aW = i + 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	n = aW
	goto c
r:
	G = 0
	goto f
s:
	z = 9004818
	A = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = j + int32(uint32(A)>>3)&28
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = int32(int64(a3) | int64(ah<<(uint(A)%32)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai != 0 {
		z = z + ah
		A = ai
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 0 {
		E = g
		goto h
	}
	B = g
	C = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(C)>>3)&28)))
	if int32(uint32(a4)>>(uint(C)%32))&1 == 0 {
		E = B
		goto h
	}
	D = B + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak != 0 {
		B = D
		C = ak
		goto x
	}
	E = D
h:
	G = E - g
	goto f
u:
	a7 = 9004817
	a8 = m.G0
	f = a8 - 32
	m.G0 = f
	H = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if H != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	ba = Fn26278(m, d, base.I32_extend8_s(H))
	a = m.M
	b = m.StepsLeft
	o = ba
d:
	m.G0 = f + 32
	e = o - d
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd <= 0 {
		goto A
	}
B:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl <= 0 {
		goto C
	}
D:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bt <= 0 {
		goto E
	}
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bB <= 0 {
		goto G
	}
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bJ <= 0 {
		goto I
	}
J:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < bR {
		n = i
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aQ = 0
	if e == aQ {
		goto K
	}
	u = aQ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = bT + u
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	bV = Fn16832(m, bU)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d+u))))
	m.StepsLeft = b - 1
	bX = Fn16832(m, bW)
	a = m.M
	b = m.StepsLeft
	aS = bV - bX
	if aS != 0 {
		Z = aS
		goto i
	}
	Y = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bY == Y {
		Z = Y
		goto i
	}
	aT = u + 1
	if uint32(aT) < uint32(e) {
		u = aT
		goto L
	}
	Z = Y
i:
	aU = Z
M:
	if aU == 0 {
		k = ab
		goto b
	}
	n = i
	goto c
N:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	I = 9004818
	J = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = f + int32(uint32(J)>>3)&28
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(bb) | int64(an<<(uint(J)%32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao != 0 {
		I = I + an
		J = ao
		goto O
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 0 {
		o = d
		goto d
	}
	K = d
	L = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(L)>>3)&28)))
	if int32(uint32(bc)>>(uint(L)%32))&1 != 0 {
		o = K
		goto d
	}
	N = K + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq != 0 {
		K = N
		L = aq
		goto P
	}
	o = N
	goto d
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if a9 != 0 {
		goto N
	}
	goto z
A:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ar = 0
	if e == ar {
		goto Q
	}
	p = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = bf + p
	bg = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	bh = Fn16832(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	m.StepsLeft = b - 1
	bj = Fn16832(m, bi)
	a = m.M
	b = m.StepsLeft
	at = bh - bj
	if at != 0 {
		P = at
		goto j
	}
	O = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bk == O {
		P = O
		goto j
	}
	au = p + 1
	if uint32(au) < uint32(e) {
		p = au
		goto R
	}
	P = O
j:
	av = P
S:
	if av == 0 {
		k = c
		goto b
	}
	goto B
Q:
	av = 0
	goto S
C:
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aw = 0
	if e == aw {
		goto T
	}
	q = aw
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bn + q
	bo = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	bp = Fn16832(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d+q))))
	m.StepsLeft = b - 1
	br = Fn16832(m, bq)
	a = m.M
	b = m.StepsLeft
	ay = bp - br
	if ay != 0 {
		R = ay
		goto k
	}
	Q = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bs == Q {
		R = Q
		goto k
	}
	az = q + 1
	if uint32(az) < uint32(e) {
		q = az
		goto U
	}
	R = Q
k:
	aA = R
V:
	if aA == 0 {
		k = af
		goto b
	}
	goto D
T:
	aA = 0
	goto V
E:
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aB = 0
	if e == aB {
		goto W
	}
	r = aB
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bv + r
	bw = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	bx = Fn16832(m, bw)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*int8)(unsafe.Add(a, uint32(d+r))))
	m.StepsLeft = b - 1
	bz = Fn16832(m, by)
	a = m.M
	b = m.StepsLeft
	aD = bx - bz
	if aD != 0 {
		T = aD
		goto l
	}
	S = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bA == S {
		T = S
		goto l
	}
	aE = r + 1
	if uint32(aE) < uint32(e) {
		r = aE
		goto X
	}
	T = S
l:
	aF = T
Y:
	if aF == 0 {
		k = ae
		goto b
	}
	goto F
W:
	aF = 0
	goto Y
G:
	bC = *(*int32)(unsafe.Add(a, uint32(ad)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aG = 0
	if e == aG {
		goto Z
	}
	s = aG
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = bD + s
	bE = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	m.StepsLeft = b - 1
	bF = Fn16832(m, bE)
	a = m.M
	b = m.StepsLeft
	bG = int32(*(*int8)(unsafe.Add(a, uint32(d+s))))
	m.StepsLeft = b - 1
	bH = Fn16832(m, bG)
	a = m.M
	b = m.StepsLeft
	aI = bF - bH
	if aI != 0 {
		V = aI
		goto m
	}
	U = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bI == U {
		V = U
		goto m
	}
	aJ = s + 1
	if uint32(aJ) < uint32(e) {
		s = aJ
		goto aa
	}
	V = U
m:
	aK = V
ab:
	if aK == 0 {
		k = ad
		goto b
	}
	goto H
Z:
	aK = 0
	goto ab
I:
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aL = 0
	if e == aL {
		goto ac
	}
	t = aL
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bL + t
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	m.StepsLeft = b - 1
	bN = Fn16832(m, bM)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d+t))))
	m.StepsLeft = b - 1
	bP = Fn16832(m, bO)
	a = m.M
	b = m.StepsLeft
	aN = bN - bP
	if aN != 0 {
		X = aN
		goto n
	}
	W = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bQ == W {
		X = W
		goto n
	}
	aO = t + 1
	if uint32(aO) < uint32(e) {
		t = aO
		goto ad
	}
	X = W
n:
	aP = X
ae:
	if aP == 0 {
		k = ac
		goto b
	}
	goto J
ac:
	aP = 0
	goto ae
K:
	aU = 0
	goto M
}
func Fn20761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, l, g, N, h, O, c, P, Q, R, S, e, T, t, i int32
	var u, v, U, w, x, y, z, V, W, X, n, Y, Z, aa, A, ab int32
	var o, p, ac, B, j, C, D, k, ad, E, ae, F, af, ag, ah, q int32
	var G, ai, H, aj, ak, I, r, J, s, K, L, al, am, an, ao, ap int32
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if g <= f {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	h = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if g == 0 {
		c = h
		goto c
	}
	base.MemoryFill(m, h, int32(0), g)
	c = h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l0
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Q != 0 {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	e = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, 68)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	t = 0
	base.MemoryFill(m, e, t, int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	if l4 <= t {
		goto d
	}
	i = l5
	u = l4
	v = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == 1768842098 {
		goto n
	}
	x = 0
o:
	y = u - 1
	if y != 0 {
		i = i + 8
		u = y
		v = x
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if z != 0 {
		goto p
	}
	n = f
q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = int32(uint32(Z)>>10) & 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aa)
	if n != 0 {
		o = n
		goto b
	}
	m.StepsLeft = b - 1
	A = Fn20759(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if uint32(A-1) <= 36 {
		o = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = c
	m.StepsLeft = b
	return 0
e:
	L = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if L != 0 {
		goto r
	}
s:
	if s != 0 {
		goto t
	}
u:
	if K == 0 {
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	m.StepsLeft = b
	return J
g:
	r = 0
	J = I
	s = f
	K = 1
	goto e
h:
	if g == 0 {
		c = f
		goto c
	}
	I = 6
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	I = 64
	goto g
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R | 1024
	goto k
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 0 < ac {
		goto w
	}
	if p == 0 {
		goto x
	}
	H = p
y:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, d, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
x:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	r = c
	J = o
	s = e
	K = 0
	goto e
l:
	o = 64
	goto b
n:
	w = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = w
	x = w
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	W = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, V, c, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = W
	goto q
w:
	B = 0
	j = B
	C = B
	D = p
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+D)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+100))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if F != 0 {
		goto A
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, E, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(q+j))) = 0
	G = C + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G < ai {
		j = j + 4
		C = G
		D = q
		goto z
	}
	H = q
	goto y
A:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto B
r:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, d, s)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
v:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, d, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn21143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, E int32
	var b, F, G, H, I, J, K int64
	c = l2
	d = 0
	base.MemoryFill(m, l0, d, int32(656))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1 + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1 + 24
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if c != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
		F = *(*int64)(unsafe.Add(a, _consts[88]))
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = F
		*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
		*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(n)
		*(*uint16)(unsafe.Add(a, uint32(l0)+45)) = uint16(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+540)) = l1 + 1508
		o = *(*int32)(unsafe.Add(a, uint32(l1)+1348))
		*(*int32)(unsafe.Add(a, uint32(l0)+604)) = o
		p = *(*int32)(unsafe.Add(a, uint32(l1)+1352))
		*(*int32)(unsafe.Add(a, uint32(l0)+584)) = p
		q = *(*int32)(unsafe.Add(a, uint32(l1)+1356))
		*(*int32)(unsafe.Add(a, uint32(l0)+580)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l1)+1472))
		*(*int32)(unsafe.Add(a, uint32(l0)+588)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l1)+1468))
		*(*int32)(unsafe.Add(a, uint32(l0)+644)) = s
		t = *(*int32)(unsafe.Add(a, uint32(l1)+1364))
		*(*int32)(unsafe.Add(a, uint32(l0)+556)) = t
		u = *(*int32)(unsafe.Add(a, uint32(l1)+1368))
		G = *(*int64)(unsafe.Add(a, uint32(l1)+1372))
		*(*int64)(unsafe.Add(a, uint32(l0)+612)) = G
		*(*int32)(unsafe.Add(a, uint32(l0)+572)) = u
		H = *(*int64)(unsafe.Add(a, uint32(l1)+1496))
		*(*int64)(unsafe.Add(a, uint32(l0)+648)) = H
		v = *(*int32)(unsafe.Add(a, uint32(l1)+1360))
		*(*int32)(unsafe.Add(a, uint32(l0)+608)) = v
		return
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	I = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = I
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+748))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = A
	J = *(*int64)(unsafe.Add(a, uint32(l1)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+556)) = J
	B = *(*int32)(unsafe.Add(a, uint32(l1)+744))
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+736))
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = l1 + 584
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = e + 3100
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+593)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+548)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+760))
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = E
	K = *(*int64)(unsafe.Add(a, uint32(l1)+772))
	*(*int64)(unsafe.Add(a, uint32(l0)+596)) = K
	return
}
func Fn21170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var d, g, T, q, r, c, s, e, f, U, V, t, h, u, v, W int32
	var w, x, y, i, z, j, X, Y, A, B, C, k, D, E, Z, F int32
	var G, H, l, I, n, aa, ab, J, K, L, N, O, ac, o, P, p int32
	var Q, ad, R, S int32
	_ = T
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = base.B2i32(l4 == 12)
	if l4 == 12 {
		goto f
	}
	q = 128
g:
	if l4 == 12 {
		goto h
	}
	r = 256
i:
	c = l1
	s = l2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e&16 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = (U | V) & l4
	if t&10 != 0 {
		goto k
	}
	if t != 0 {
		goto l
	}
	if e&64 == 0 {
		goto a
	}
	if e&r != 0 {
		goto m
	}
	if e&q == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	l = g
	I = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = f - (aa + ab)
	K = 0
	if base.B2i32(J < l3)&base.B2i32(K-J < l3) == K {
		goto o
	}
	N = n
	O = 1040
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O | e
b:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac|base.B2i32(d == 0) != 0 {
		goto a
	}
	o = g
	P = d
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if f < Q {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ad+Q < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
a:
	S = s - 1
	if S != 0 {
		c = c + 44
		s = S
		goto j
	}
	goto e
f:
	q = 256
	goto g
h:
	r = 128
	goto i
k:
	if d == 0 {
		goto a
	}
	h = g
	u = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	w = f - W
	x = 0
	if base.B2i32(w < l3)&base.B2i32(x-w < l3) != x {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e | 528
		goto a
	}
	y = u - 1
	if y != 0 {
		h = h + 4
		u = y
		goto r
	}
	goto a
l:
	if d == 0 {
		goto a
	}
	i = g
	z = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = f - (X + Y)
	B = 0
	if base.B2i32(A < l3)&base.B2i32(B-A < l3) != B {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e | 1040
		goto a
	}
	C = z - 1
	if C != 0 {
		i = i + 4
		z = C
		goto s
	}
	goto a
m:
	if d == 0 {
		goto a
	}
	k = g
	D = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	F = f - Z
	G = 0
	if base.B2i32(F < l3)&base.B2i32(G-F < l3) != G {
		N = E
		O = 528
		goto p
	}
	H = D - 1
	if H != 0 {
		k = k + 4
		D = H
		goto t
	}
	goto b
o:
	L = I - 1
	if L != 0 {
		l = l + 4
		I = L
		goto n
	}
	goto b
c:
	R = P - 1
	if R != 0 {
		o = o + 4
		P = R
		goto q
	}
	goto a
	goto a
}
func Fn21252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var B, i, V, W, C, p, j, X, Y, D, Z, q, k, g, l, r int32
	var aa, ab, ac, ad, h, E, F, s, G, H, n, c, I, t, ae, af int32
	var u, J, e, o, v, K, ag, ah, L, N, ai, O, w, x, aj, P int32
	var y, Q, f, d, R, z, S, T, U, A int32
	B = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	C = V<<8 | W
	p = int32(uint32(C) >> 1)
	if p == B {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+524))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+528))
	D = X + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = C & 65534
	k = Z + l2
	g = i + q + 16
	l = i + 14
	r = B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	h = ac<<8 | ad
	if base.B2i32(uint32(h) <= uint32(k))|l2 == 0 {
		goto g
	}
	E = 2
	F = 65535
	s = aa<<8 | ab
	if uint32(h) < uint32(k) {
		goto h
	}
	G = h
i:
	H = g + q
	n = H + q
	c = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < uint32(c) {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	t = 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = ae | af<<(uint(t)%32)
	J = base.B2i32(h == F) & base.B2i32(s == F) & base.B2i32(uint32(p-1) <= uint32(r)) & base.B2i32(u != 0) & base.B2i32(uint32(D) < uint32(u+n+2))
	if J != 0 {
		goto k
	}
	e = base.I32_extend16_s(I<<(uint(t)%32) | int32(uint32(I)>>(uint(t)%32)))
l:
	if J != 0 {
		goto m
	}
	o = u
n:
	if o != 0 {
		goto o
	}
	w = c + e
	x = w & 65535
	if l2 == 0 {
		A = x
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(x) < uint32(aj) {
		f = x
		d = c
		goto b
	}
	P = e + s
	y = 0
	if base.B2i32(P < y)|base.B2i32(y <= w) == y {
		goto p
	}
	if base.B2i32(P < 65536)|base.B2i32(65535 < w) != 0 {
		goto a
	}
	f = 0
	d = 65536 - e
b:
	if base.B2i32(l2 == 0)|f != 0 {
		z = f
		S = d
		goto d
	}
	if uint32(d) <= 65534 {
		c = d + 1
		goto j
	}
	T = 0
	U = d
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	A = T
c:
	m.StepsLeft = b
	return A
e:
	m.StepsLeft = b
	return 0
d:
	if l2 == 0 {
		A = z
		goto c
	}
	T = z
	U = S
	goto q
r:
	z = 0
	S = c
	goto d
g:
	m.StepsLeft = b
	return 0
h:
	G = k
	goto i
a:
	R = r + 1
	if R != p {
		k = c
		g = g + E
		l = l + E
		r = R
		goto f
	}
	goto r
k:
	e = 1
	goto l
m:
	o = 0
	goto n
o:
	if o == 65535 {
		goto a
	}
	v = o + n + (c-h)<<1
	if uint32(D) < uint32(v) {
		goto s
	}
	K = 0
t:
	if K != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	L = ag | ah<<8
	if L == 0 {
		goto u
	}
	N = (L + e) & 65535
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(N) < uint32(ai) {
		goto v
	}
	O = 0
w:
	f = O
	d = c
	goto b
s:
	K = l2
	goto t
u:
	f = 0
	d = c
	goto b
v:
	O = N
	goto w
p:
	Q = 0
	f = Q
	d = Q - e
	goto b
}
func Fn21291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, z, g, ak, al, am, A, k, h, B, l, C, e, D, E int32
	var an, ao, n, ap, aq, o, F, G, H, I, p, J, K, ar, L, N int32
	var O, P, i, Q, as, at, R, au, av, j, f, q, S, aw, ax, ay int32
	var T, r, U, s, t, u, V, W, X, Y, Z, aa, v, ab, c, d int32
	var ac, ad, w, ae, af, x, ag, ah, ai int32
	y = 0
	aj = m.G0
	z = 16
	g = aj - z
	m.G0 = g
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = ak<<(uint(z)%32) | al<<24 | am<<8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	h = A | k
	if h != 0 {
		goto a
	}
	i = 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	if uint32(i) <= uint32(Q) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	R = Fn20779(m, l2, 4, Q, i, at, g+12)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if av != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = R
f:
	if h != 0 {
		goto g
	}
	ah = j
h:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = j
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return ai
a:
	B = 3
	l = k & B
	C = l1 + 7
	if uint32(B) <= uint32(k|A-1) {
		goto j
	}
	H = C
	I = y
k:
	p = H
	J = I
	K = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = 1
	N = J + ar + L
	O = K - L
	if O != 0 {
		p = p + 4
		J = N
		K = O
		goto l
	}
	P = N
m:
	i = P + 1
	goto b
j:
	e = C
	D = y
	E = h - l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	n = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = an + (ao + (ap + (D + aq))) + n
	F = e + 16
	G = E - n
	if G != 0 {
		e = F
		D = o
		E = G
		goto n
	}
	if l == 0 {
		P = o
		goto m
	}
	H = F
	I = o
	goto k
e:
	ai = 0
	goto i
c:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = as
	goto f
d:
	m.StepsLeft = b
	return 0
g:
	f = l1
	q = j
	S = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	T = aw | (ax<<8 | ay<<16)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	U = r + 1
	s = U & 7
	if s != 0 {
		goto p
	}
	aa = T
	v = q
	ab = U
q:
	if 7 <= uint32(r) {
		goto r
	}
	x = v
s:
	ag = S - 1
	if ag != 0 {
		f = f + 4
		q = x
		S = ag
		goto o
	}
	ah = x
	goto h
p:
	t = T
	u = q
	V = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	W = u + 4
	X = 1
	Y = t + X
	Z = V - X
	if Z != 0 {
		t = Y
		u = W
		V = Z
		goto t
	}
	aa = Y
	v = W
	ab = r - s + 1
	goto q
r:
	c = aa
	d = v
	ac = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + ad
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	w = 8
	*(*int32)(unsafe.Add(a, uint32(d+w))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(d+ad))) = c + 1
	ae = d + 32
	af = ac - w
	if af != 0 {
		c = c + w
		d = ae
		ac = af
		goto u
	}
	x = ae
	goto s
}
func Fn21315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, S, p, w, B, u, v, g, r, l, h, n, i, o, T, U int32
	var V, W, X, C, Y, D, Z, c, d, e, j, k, E, t, F, G int32
	var H, I, J, x, y, K, f, aa, L, z, ab, N, ac, ad, ae, O int32
	var af, P, ag, Q, ah, ai, A, aj, R, ak, al, q, am int32
	s = 0
	S = m.G0
	p = S - 16
	m.G0 = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+358)))
	if B == s {
		q = s
		goto b
	}
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	g = v
	r = s
	l = u
	h = u
	n = u
	i = u
	o = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if T != l1 {
		c = l
		d = h
		e = n
		j = i
		k = o
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g+8))))
	if U == 0 {
		c = l
		d = h
		e = n
		j = i
		k = o
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch V {
	case 0, 2:
		goto h
	case 1:
		goto i
	case 3:
		goto j
	default:
		c = l
		d = h
		e = n
		j = i
		k = o
	}
a:
	E = r + 1
	if B != E {
		g = g + 20
		r = E
		l = c
		h = d
		n = e
		i = j
		o = k
		goto g
	}
	if e < 0 {
		goto k
	}
	t = e
l:
	if 0 <= d {
		goto m
	}
	if 0 <= t {
		x = t
		y = 13894
		goto d
	}
	J = 0
	if c < J {
		q = J
		goto b
	}
	x = c
	y = 13895
d:
	if v == 0 {
		goto n
	}
	K = y
	f = v + x*20
o:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aa != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	z = 0
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	m.StepsLeft = b - 1
	N = Fn20779(m, w, 1, z, ab, z, p+12)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ad != 0 {
		A = N
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	O = Fn20796(m, L, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if O != 0 {
		A = P
		goto f
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	m.StepsLeft = b - 1
	Q = Fn20794(m, L, P, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Q
	if Q == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = ai
f:
	m.StepsLeft = b - 1
	Fn20723(m, w, A)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	q = z
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.G0 = p + 16
	m.StepsLeft = b
	return am
j:
	if h != -1 {
		goto p
	}
q:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if base.B2i32(10 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&1027 == 0) != 0 {
		c = l
		d = h
		e = n
		j = i
		k = o
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	c = l
	d = r
	e = n
	j = i
	k = base.B2i32(Z&1023 == 9)
	goto a
i:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if W == 0 {
		goto r
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if X != 0 {
		goto s
	}
	C = r
t:
	c = l
	d = h
	e = n
	j = C
	k = o
	goto a
h:
	c = r
	d = h
	e = n
	j = i
	k = o
	goto a
r:
	c = l
	d = h
	e = r
	j = i
	k = o
	goto a
s:
	C = i
	goto t
p:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if Y&1023 != 9 {
		c = l
		d = h
		e = n
		j = i
		k = o
		goto a
	}
	goto q
k:
	t = j
	goto l
n:
	q = 0
	goto b
m:
	F = 0
	if base.B2i32(t < F)|k == F {
		x = t
		y = 13894
		goto d
	}
	G = 0
	H = v + d*20
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if 10 < uint32(I) {
		q = G
		goto b
	}
	if int32(1)<<(uint(I)%32)&1027 != 0 {
		K = 13895
		f = H
		goto o
	}
	q = G
	goto b
e:
	m.StepsLeft = b - 1
	ak = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		q = ak
		goto b
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn21451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, e, p, k, Q, q, R, S, r, l, T, s, U, V, W int32
	var X, i, t, j, n, u, v, Y, Z, w, x, aa, ab, ac, y, ad int32
	var z, ae, A, B, C, af, f, h, D, E, F, ag, G, H, ah, I int32
	var ai, g, J, aj, K, o, ak, al, L, am, an, N, ao, O, ap, aq int32
	var d int32
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	k = Fn20796(m, e, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		d = k
		goto a
	}
	q = c + 12
	m.StepsLeft = b - 1
	R = Fn20812(m, e, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		d = r
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn20812(m, e, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		d = s
		goto a
	}
	switch R {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = 8
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		d = t
		goto a
	}
	if 63 < uint32(l) {
		goto g
	}
	j = int32(uint32(l) >> 4)
	n = j + 1
	if uint32(l4) < uint32(i*n) {
		goto h
	}
	u = 0
	v = c + 12
	m.StepsLeft = b - 1
	Y = Fn20726(m, p, 4, u, i, u, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Y
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		d = w
		goto a
	}
	x = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ab = Fn20726(m, p, 4, x, aa, x, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ab
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		d = y
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	z = Fn20804(m, e, ad*n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if z != 0 {
		d = 8
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn20806(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aq
	goto a
f:
	m.StepsLeft = b - 1
	W = Fn20799(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	i = W
	goto d
e:
	m.StepsLeft = b - 1
	U = Fn20795(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	i = U
	goto d
g:
	d = 8
	goto a
h:
	d = 8
	goto a
i:
	B = l & 15
	C = 1
	af = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = af
	h = 0
	D = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j == 0 {
		g = E
		goto c
	}
	F = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	G = ag | E<<8
	if j == F {
		g = G
		goto c
	}
	H = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	I = ah | G<<8
	if j == H {
		g = I
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	g = ai | I<<8
c:
	if g == -1 {
		goto l
	}
	K = 8
	o = int32(uint32(g) >> (uint(B+C) % 32))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(ak) <= uint32(o) {
		d = K
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(al+h))) = o
	L = g & (int32(2)<<(uint(B)%32) - C)
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+o*20)))
	if uint32(an) <= uint32(L) {
		d = K
		goto a
	}
	N = L
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+h))) = N
	O = D - 1
	if O != 0 {
		f = f + n
		h = h + 4
		D = O
		goto k
	}
	goto j
l:
	J = 65535
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(aj+h))) = J
	N = J
	goto m
}
func Fn21562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, R, d, q, r, S, s, T, j, t, U, V, u, W, X, v int32
	var w, b, x, Y, l, Z, aa, e, y, f, z, A, B, n, o, C int32
	var D, E, F, G, H, I, J, g, h, K, L, k, N, O, P, ab int32
	var Q, ac, ad, i int32
	var ae, af, ag int64
	p = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	if l0 == p {
		goto e
	}
	q = 0
	if base.B2i32(l1 == q)|base.B2i32(l2 == q) != 0 {
		i = 6
		goto b
	}
	if l1 == l2 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r < 0 {
		goto g
	}
	s = 0
	if r == s {
		j = s
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = int32(uint32(T) >> 31)
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = c - 1
	Fn20723(m, t, U)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ag
	if j != 0 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X == 0 {
		i = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = v >> 31
	b = v ^ w - w
	x = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	l = Fn20779(m, t, b, x, Y, x, d+12)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = ab * b
	if Q == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, l, ac, Q)
a:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ad
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return i
e:
	i = 33
	goto b
f:
	i = 0
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = base.B2i32(0 < S)
	goto c
d:
	m.StepsLeft = c
	return 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0 - W
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto a
	}
	y = 0
	f = y - b
	z = l + (e-1)*b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = e & 3
	if B == y {
		goto k
	}
	n = A
	o = z
	C = B
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b != 0 {
		goto m
	}
n:
	D = o + f
	E = n + b
	F = C - 1
	if F != 0 {
		n = E
		o = D
		C = F
		goto l
	}
	G = E
	H = D
	I = e & -4
o:
	if uint32(e) < 4 {
		goto a
	}
	J = b << 1
	g = G
	h = H
	K = I
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = 0
	k = base.B2i32(b == L)
	if k == L {
		goto q
	}
r:
	N = g + b
	O = h + f
	if k == 0 {
		goto s
	}
t:
	if k == 0 {
		goto u
	}
v:
	if k == 0 {
		goto w
	}
x:
	P = K - 4
	if P != 0 {
		g = b + N + b + b
		h = f + O + f + f
		K = P
		goto p
	}
	goto a
k:
	G = A
	H = z
	I = e
	goto o
m:
	base.MemoryCopy(m, o, n, b)
	goto n
q:
	base.MemoryCopy(m, h, g, b)
	goto r
s:
	base.MemoryCopy(m, O, N, b)
	goto t
u:
	base.MemoryCopy(m, h+(0-J), g+J, b)
	goto v
w:
	base.MemoryCopy(m, h+b*-3, g+b*3, b)
	goto x
}
func Fn21612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, d, f, q, r, s, t, g, L, u, v, N, O, h, w int32
	var i, x, y, P, Q, z, A, o, p, e, R, j, B, C, D, E int32
	var k, S, F, G, T, U, l, H, n, I, J, V, W, X, Y, Z int32
	K = m.G0
	c = K - 16
	m.G0 = c
	if uint32(l3-l4) <= 4 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	A = 1
	o = int32(uint32(l3+l4) >> (uint(A) % 32))
	p = o + A
	if l5 != 0 {
		goto d
	}
	e = c + 4
e:
	m.StepsLeft = a - 1
	Fn21612(m, l0, l1, l2, l3, p, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(b, uint32(j)))
	C = 2
	D = p << (uint(C) % 32)
	E = B + D + C
	*(*int32)(unsafe.Add(b, uint32(j))) = E
	if uint32(E) < uint32(B) {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(b, uint32(j+G<<2)))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = T + G
	m.StepsLeft = a - 1
	Fn21609(m, l2, l1, D)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = H - p
	if uint32(H) <= uint32(o) {
		goto h
	}
b:
	J = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(b, uint32(l+J<<2-4)))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = J - base.B2i32(V == 0)
	m.StepsLeft = a - 1
	Fn21649(m, e, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21612(m, e, l1, l2, o, l4, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21633(m, l0, l0, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21614(m, c+4)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	d = l3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = 2
	s = d << (uint(r) % 32)
	t = q + s + r
	*(*int32)(unsafe.Add(b, uint32(f))) = t
	if uint32(t) < uint32(q) {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(b, uint32(f+v<<2)))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = N + v
	m.StepsLeft = a - 1
	Fn21609(m, l2, l1, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = w - d
	if uint32(w) < uint32(d) {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(b, uint32(h+y<<2-4)))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = y - base.B2i32(P == 0)
	m.StepsLeft = a - 1
	Fn21633(m, l0, l0, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = d - 1
	if uint32(l4) < uint32(z) {
		d = z
		goto j
	}
	goto i
k:
	g = f + 4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(g)))
	u = L + 1
	*(*int32)(unsafe.Add(b, uint32(g))) = u
	if u == 0 {
		g = g + 4
		goto o
	}
	goto l
a:
	m.StepsLeft = a
	return
m:
	i = h + 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = x - 1
	if x == 0 {
		i = i + 4
		goto p
	}
	goto n
d:
	e = l5
	goto e
f:
	k = j + 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	F = S + 1
	*(*int32)(unsafe.Add(b, uint32(k))) = F
	if F == 0 {
		k = k + 4
		goto q
	}
	goto g
h:
	n = l + 4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = I - 1
	if I == 0 {
		n = n + 4
		goto r
	}
	goto b
	goto b
}
func Fn21696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var h, ah, d, f, ai, i, c, e, v, w, x, g, j, y, z, A int32
	var k, l, n, B, C, o, D, p, q, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, r, s, V, t, W, u, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag int32
	h = 0
	if l3&1 == h {
		if l3&254 == 0 {
			if l3&65280 == 0 {
				if l3&16711680 != 0 {
					d = int32(uint32(l3) >> 16)
					f = 14
				} else {
					if l3 != 0 {
						d = int32(uint32(l3) >> 24)
						f = 22
					} else {
						d = h
						f = 30
					}
				}
			} else {
				d = int32(uint32(l3) >> 8)
				f = 6
			}
			ai = int32(*(*uint8)(unsafe.Add(b, uint32(d&(0-d))+uint32(_consts[89]))))
			i = f + ai
		} else {
			ah = int32(*(*uint8)(unsafe.Add(b, uint32(l3&(0-l3))+uint32(_consts[89]))))
			i = ah - 2
		}
		c = int32(uint32(l3) >> (uint(i) % 32))
		e = i
	} else {
		c = l3
		e = h
	}
	v = 2
	w = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c)>>1)&127)+uint32(_consts[90]))))
	x = (v - c*w) * w
	g = x * (v - c*x)
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e != 0 {
		y = 0
		if 2 <= l2 {
			z = int32(uint32(c) >> 16)
			A = c & 65535
			k = l1 + 4
			l = y
			n = l0
			B = j
			C = l2 - 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = *(*int32)(unsafe.Add(b, uint32(k)))
				D = int32(int64(int32(uint32(B)>>(uint(e)%32))) | int64(o<<(uint(32-e)%32)))
				p = (D - l) * g
				*(*int32)(unsafe.Add(b, uint32(n))) = p
				q = 16
				E = int32(uint32(p) >> (uint(q) % 32))
				F = E * A
				G = p & 65535
				H = F + G*z + int32(uint32(A*G)>>(uint(q)%32))
				I = z * E
				if uint32(H) < uint32(F) {
					J = I + 65536
				} else {
					J = I
				}
				K = int32(uint32(H)>>(uint(q)%32)) + base.B2i32(uint32(D) < uint32(l)) + J
				L = 4
				N = C - 1
				if N != 0 {
					k = k + L
					l = K
					n = n + L
					B = o
					C = N
					continue
				}
				break
				break
			}
			O = K
			P = o
		} else {
			O = y
			P = j
		}
		*(*int32)(unsafe.Add(b, uint32(l0+l2<<2-4))) = (int32(uint32(P)>>(uint(e)%32)) - O) * g
		m.StepsLeft = a
		return
	}
	Q = j * g
	*(*int32)(unsafe.Add(b, uint32(l0))) = Q
	if 2 <= l2 {
		R = 4
		S = int32(uint32(c) >> 16)
		T = c & 65535
		U = l2 - 1
		r = l1 + R
		s = Q
		V = 0
		t = l0 + R
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			W = *(*int32)(unsafe.Add(b, uint32(r)))
			u = 16
			X = int32(uint32(s) >> (uint(u) % 32))
			Y = X * T
			Z = s & 65535
			aa = Y + Z*S + int32(uint32(T*Z)>>(uint(u)%32))
			ab = S * X
			if uint32(aa) < uint32(Y) {
				ac = ab + 65536
			} else {
				ac = ab
			}
			ad = V + int32(uint32(aa)>>(uint(u)%32)) + ac
			ae = (W - ad) * g
			*(*int32)(unsafe.Add(b, uint32(t))) = ae
			af = 4
			ag = U - 1
			if ag != 0 {
				U = ag
				r = r + af
				s = ae
				V = base.B2i32(uint32(W) < uint32(ad))
				t = t + af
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
func Fn21753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ak, al, am, g, h, i, an, ao, ap, cu, A, aq, B, ar, cv, C int32
	var as, D, E, at, au, av, aw, ax, ay, az, aA, aB, cw, F, aC, aD int32
	var G, aE, aF, aG, j, k, l, aH, aI, aJ, cx, H, aK, I, aL, cy int32
	var J, aM, K, L, aN, aO, aP, aQ, aR, aS, aT, aU, aV, cz, N, aW int32
	var aX, aY, aZ, a0, O, P, Q, cA, a1, a2, a3, a4, d, R, a5, a6 int32
	var a7, S, T, cB, a8, a9, U, ba, bb, e, f, bc, cC, V, cD, bd int32
	var cE, be, cF, bf, bg, bh, bi, bj, c, n, bk, bl, bm, bn, bo, o int32
	var p, q, bp, W, bq, br, bs, X, bt, bu, bv, bw, bx, Y, by, bz int32
	var bA, bB, bC, bD, bE, bF, cG, cH, bG, r, s, t, bH, bI, bJ, cI int32
	var Z, bK, aa, bL, cJ, ab, bM, bN, ac, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, cK, cL, bW, u, v, w, bX, ad, bY, bZ, b0, ae, b1, b2, b3 int32
	var b4, b5, af, b6, b7, b8, b9, ca, cb, cc, cd, cM, cN, ce, x, y int32
	var z, cf, cg, ch, cO, ag, ci, ah, cj, cP, ai, ck, cl, aj, cm, cn int32
	var co, cp, cq, cr, cs, ct, cQ, cR int32
	ak = 0
	al = l3 << 2
	am = l2 + l3<<3
	if l3 != 1 {
		goto d
	}
	ax = l0
	ay = l2
	az = am
	aA = ak
e:
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	cw = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = aB + cw
	aC = F + aA
	*(*int32)(unsafe.Add(a, uint32(ax))) = aC
	aD = base.B2i32(uint32(F) < uint32(aB)) | base.B2i32(uint32(aC) < uint32(F))
f:
	*(*int32)(unsafe.Add(a, uint32(l0+al))) = aD
	G = l2 + al
	aE = 0
	if l4 == aE {
		d = aE
		goto a
	}
	aF = l2 + l3*12
	aG = 0
	if l4 != 1 {
		goto g
	}
	aR = l5
	aS = G
	aT = aF
	aU = aG
h:
	aV = *(*int32)(unsafe.Add(a, uint32(aT)))
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = aV + cz
	aW = N + aU
	*(*int32)(unsafe.Add(a, uint32(aR))) = aW
	aX = base.B2i32(uint32(N) < uint32(aV)) | base.B2i32(uint32(aW) < uint32(N))
i:
	if aX == 0 {
		goto j
	}
	aY = 2
	aZ = l4 << (uint(aY) % 32)
	if l3 < l4 {
		goto k
	}
	a0 = l3
l:
	O = l2 + (aZ + l3<<(uint(aY)%32))
	P = l5 + aZ
	Q = l4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == a0 {
		bh = 1
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	a1 = 1
	a2 = cA + a1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	a3 = 4
	a4 = Q + a1
	if a2 == 0 {
		O = O + a3
		P = P + a3
		Q = a4
		goto m
	}
	d = a4
a:
	if base.B2i32(l5 == G)|base.B2i32(l3 <= d) != 0 {
		goto b
	}
	R = (l3 - d) & 3
	if R != 0 {
		goto o
	}
	U = d
p:
	if 4294967292 < uint32(d-l3) {
		goto b
	}
	ba = 2
	bb = U << (uint(ba) % 32)
	e = l2 + (bb + l3<<(uint(ba)%32))
	f = bb + l5
	bc = l3 - U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	V = 4
	cD = *(*int32)(unsafe.Add(a, uint32(e+V)))
	*(*int32)(unsafe.Add(a, uint32(f+V))) = cD
	bd = 8
	cE = *(*int32)(unsafe.Add(a, uint32(e+bd)))
	*(*int32)(unsafe.Add(a, uint32(f+bd))) = cE
	be = 12
	cF = *(*int32)(unsafe.Add(a, uint32(e+be)))
	*(*int32)(unsafe.Add(a, uint32(f+be))) = cF
	bf = 16
	bg = bc - V
	if bg != 0 {
		e = e + bf
		f = f + bf
		bc = bg
		goto q
	}
b:
	bh = 0
n:
	bi = 2
	bj = l3 << (uint(bi) % 32)
	*(*int32)(unsafe.Add(a, uint32(l5+bj))) = bh
	c = l3 + 1
	n = bj
	bk = l3 + bi
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = bk - 1
	if bl <= 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	bn = *(*int32)(unsafe.Add(a, uint32(l5+n)))
	if bm == bn {
		n = n - 4
		bk = bl
		goto r
	}
	if uint32(bn) < uint32(bm) {
		goto c
	}
	bo = 0
	if c != 1 {
		goto s
	}
	bC = l1
	bD = l5
	bE = l0
	bF = bo
t:
	cG = *(*int32)(unsafe.Add(a, uint32(bD)))
	cH = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cG - cH - bF
u:
	bG = 0
	if c != 1 {
		goto v
	}
	bS = l0
	bT = l0
	bU = l5
	bV = bG
w:
	cK = *(*int32)(unsafe.Add(a, uint32(bU)))
	cL = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = cK + cL + bV
x:
	m.StepsLeft = b
	return -1
d:
	g = l0
	h = l2
	i = am
	an = l3 & -2
	ao = ak
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	A = ap + cu
	aq = ao + A
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	B = 4
	ar = *(*int32)(unsafe.Add(a, uint32(i+B)))
	cv = *(*int32)(unsafe.Add(a, uint32(h+B)))
	C = ar + cv
	as = C + (base.B2i32(uint32(A) < uint32(ap)) | base.B2i32(uint32(aq) < uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g+B))) = as
	D = base.B2i32(uint32(C) < uint32(ar)) | base.B2i32(uint32(as) < uint32(C))
	E = 8
	at = g + E
	au = i + E
	av = h + E
	aw = an - 2
	if aw != 0 {
		g = at
		h = av
		i = au
		an = aw
		ao = D
		goto y
	}
	if l3&1 == 0 {
		aD = D
		goto f
	}
	ax = at
	ay = av
	az = au
	aA = D
	goto e
g:
	j = l5
	k = G
	l = aF
	aH = l4 & -2
	aI = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	H = aJ + cx
	aK = aI + H
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	I = 4
	aL = *(*int32)(unsafe.Add(a, uint32(l+I)))
	cy = *(*int32)(unsafe.Add(a, uint32(k+I)))
	J = aL + cy
	aM = J + (base.B2i32(uint32(H) < uint32(aJ)) | base.B2i32(uint32(aK) < uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(j+I))) = aM
	K = base.B2i32(uint32(J) < uint32(aL)) | base.B2i32(uint32(aM) < uint32(J))
	L = 8
	aN = j + L
	aO = l + L
	aP = k + L
	aQ = aH - 2
	if aQ != 0 {
		j = aN
		k = aP
		l = aO
		aH = aQ
		aI = K
		goto z
	}
	if l4&1 == 0 {
		aX = K
		goto i
	}
	aR = aN
	aS = aP
	aT = aO
	aU = K
	goto h
j:
	d = l4
	goto a
k:
	a0 = l4
	goto l
o:
	a5 = 2
	a6 = d << (uint(a5) % 32)
	a7 = R
	S = l2 + (a6 + l3<<(uint(a5)%32))
	T = l5 + a6
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cB
	a8 = 4
	a9 = a7 - 1
	if a9 != 0 {
		a7 = a9
		S = S + a8
		T = T + a8
		goto A
	}
	U = R + d
	goto p
c:
	bW = 0
	if c != 1 {
		goto B
	}
	ca = l1
	cb = l0
	cc = l5
	cd = bW
C:
	cM = *(*int32)(unsafe.Add(a, uint32(cb)))
	cN = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cM - cN - cd
D:
	ce = 0
	if c != 1 {
		goto E
	}
	cq = l0
	cr = l0
	cs = l5
	ct = ce
F:
	cQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	cR = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cQ + cR + ct
G:
	m.StepsLeft = b
	return 0
s:
	o = l1
	p = l5
	q = l0
	bp = c & -2
	W = bo
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = bq - br
	*(*int32)(unsafe.Add(a, uint32(o))) = bs - W
	X = 4
	bt = *(*int32)(unsafe.Add(a, uint32(p+X)))
	bu = *(*int32)(unsafe.Add(a, uint32(q+X)))
	bv = bt - bu
	bw = base.B2i32(uint32(bq) < uint32(br)) | base.B2i32(uint32(bs) < uint32(W))
	*(*int32)(unsafe.Add(a, uint32(o+X))) = bv - bw
	bx = base.B2i32(uint32(bt) < uint32(bu)) | base.B2i32(uint32(bv) < uint32(bw))
	Y = 8
	by = o + Y
	bz = q + Y
	bA = p + Y
	bB = bp - 2
	if bB != 0 {
		o = by
		p = bA
		q = bz
		bp = bB
		W = bx
		goto H
	}
	if c&1 == 0 {
		goto u
	}
	bC = by
	bD = bA
	bE = bz
	bF = bx
	goto t
v:
	r = l0
	s = l0
	t = l5
	bH = c & -2
	bI = bG
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = bJ + cI
	bK = bI + Z
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	aa = 4
	bL = *(*int32)(unsafe.Add(a, uint32(t+aa)))
	cJ = *(*int32)(unsafe.Add(a, uint32(s+aa)))
	ab = bL + cJ
	bM = ab + (base.B2i32(uint32(Z) < uint32(bJ)) | base.B2i32(uint32(bK) < uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(r+aa))) = bM
	bN = base.B2i32(uint32(ab) < uint32(bL)) | base.B2i32(uint32(bM) < uint32(ab))
	ac = 8
	bO = r + ac
	bP = t + ac
	bQ = s + ac
	bR = bH - 2
	if bR != 0 {
		r = bO
		s = bQ
		t = bP
		bH = bR
		bI = bN
		goto I
	}
	if c&1 == 0 {
		goto x
	}
	bS = bO
	bT = bQ
	bU = bP
	bV = bN
	goto w
B:
	u = l1
	v = l0
	w = l5
	bX = c & -2
	ad = bW
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	b0 = bY - bZ
	*(*int32)(unsafe.Add(a, uint32(u))) = b0 - ad
	ae = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(v+ae)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w+ae)))
	b3 = b1 - b2
	b4 = base.B2i32(uint32(bY) < uint32(bZ)) | base.B2i32(uint32(b0) < uint32(ad))
	*(*int32)(unsafe.Add(a, uint32(u+ae))) = b3 - b4
	b5 = base.B2i32(uint32(b1) < uint32(b2)) | base.B2i32(uint32(b3) < uint32(b4))
	af = 8
	b6 = u + af
	b7 = w + af
	b8 = v + af
	b9 = bX - 2
	if b9 != 0 {
		u = b6
		v = b8
		w = b7
		bX = b9
		ad = b5
		goto J
	}
	if c&1 == 0 {
		goto D
	}
	ca = b6
	cb = b8
	cc = b7
	cd = b5
	goto C
E:
	x = l0
	y = l0
	z = l5
	cf = c & -2
	cg = ce
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = ch + cO
	ci = cg + ag
	*(*int32)(unsafe.Add(a, uint32(x))) = ci
	ah = 4
	cj = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	cP = *(*int32)(unsafe.Add(a, uint32(y+ah)))
	ai = cj + cP
	ck = ai + (base.B2i32(uint32(ag) < uint32(ch)) | base.B2i32(uint32(ci) < uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(x+ah))) = ck
	cl = base.B2i32(uint32(ai) < uint32(cj)) | base.B2i32(uint32(ck) < uint32(ai))
	aj = 8
	cm = x + aj
	cn = z + aj
	co = y + aj
	cp = cf - 2
	if cp != 0 {
		x = cm
		y = co
		z = cn
		cf = cp
		cg = cl
		goto K
	}
	if c&1 == 0 {
		goto G
	}
	cq = cm
	cr = co
	cs = cn
	ct = cl
	goto F
}
func Fn21780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var v, R, S, T, w, U, c, V, x, W, X, Y, Z, y, f, aa int32
	var z, ab, g, d, A, ac, h, i, j, ad, ae, af, bc, B, ag, C int32
	var ah, bd, D, ai, E, F, aj, ak, al, am, an, ao, ap, aq, ar, be int32
	var G, as, at, au, av, k, bf, aw, l, H, ax, n, o, p, ay, I int32
	var az, aA, aB, J, aC, aD, aE, aF, K, L, aG, aH, aI, aJ, aK, aL int32
	var aM, N, aN, aO, aP, aQ, aR, aS, q, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, e, r, a1, a2, O, P, a3, Q, a4, a5, s, bg, a6, t, a7 int32
	var u, a8, a9, ba, bb int32
	v = 0
	R = 1
	S = l3 - R
	T = S * l2
	w = 2
	U = T << (uint(w) % 32)
	c = l1 + U
	V = *(*int32)(unsafe.Add(a, uint32(c+l2<<(uint(w)%32))))
	x = l0 + U
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	W = v - l2
	X = v - l2<<3
	Y = 4
	Z = int32(uint32(S) >> (uint(R) % 32))
	y = x + Y
	f = x
	aa = c
	z = l2*(l3<<(uint(w)%32)-8) + l0 + Y
	ab = Z
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = W << 2
	d = f + g
	A = aa + g
	ac = 0
	if l2 != 1 {
		goto c
	}
	an = d
	ao = A
	ap = c
	aq = ac
d:
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	G = ar + be
	as = G + aq
	*(*int32)(unsafe.Add(a, uint32(an))) = as
	at = base.B2i32(uint32(G) < uint32(ar)) | base.B2i32(uint32(as) < uint32(G))
e:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = au + (at + V)
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if uint32(av) < uint32(au) {
		goto f
	}
g:
	l = g + d
	H = A + g
	ax = 0
	if l2 != 1 {
		goto h
	}
	aK = l
	aL = H
	aM = c
	N = ax
i:
	aN = *(*int32)(unsafe.Add(a, uint32(aL)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = aN - aO
	*(*int32)(unsafe.Add(a, uint32(aK))) = aP - N
	aQ = base.B2i32(uint32(aN) < uint32(aO)) | base.B2i32(uint32(aP) < uint32(N))
j:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = aQ + V
	*(*int32)(unsafe.Add(a, uint32(d))) = aR - aS
	if uint32(aR) < uint32(aS) {
		goto k
	}
l:
	aU = ab - 1
	if aU != 0 {
		y = y + X
		f = l
		aa = H
		z = z + X
		ab = aU
		goto b
	}
	aV = T << 2
	aW = l + aV
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	h = d
	i = A
	j = c
	ad = l2 & -2
	ae = ac
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	B = af + bc
	ag = ae + B
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	C = 4
	ah = *(*int32)(unsafe.Add(a, uint32(j+C)))
	bd = *(*int32)(unsafe.Add(a, uint32(i+C)))
	D = ah + bd
	ai = D + (base.B2i32(uint32(B) < uint32(af)) | base.B2i32(uint32(ag) < uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(h+C))) = ai
	E = base.B2i32(uint32(D) < uint32(ah)) | base.B2i32(uint32(ai) < uint32(D))
	F = 8
	aj = h + F
	ak = j + F
	al = i + F
	am = ad - 2
	if am != 0 {
		h = aj
		i = al
		j = ak
		ad = am
		ae = E
		goto o
	}
	if l2&1 == 0 {
		at = E
		goto e
	}
	an = aj
	ao = al
	ap = ak
	aq = E
	goto d
f:
	k = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = bf + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw == 0 {
		k = k + 4
		goto p
	}
	goto g
h:
	n = l
	o = H
	p = c
	ay = l2 & -2
	I = ax
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = az - aA
	*(*int32)(unsafe.Add(a, uint32(n))) = aB - I
	J = 4
	aC = *(*int32)(unsafe.Add(a, uint32(o+J)))
	aD = *(*int32)(unsafe.Add(a, uint32(p+J)))
	aE = aC - aD
	aF = base.B2i32(uint32(az) < uint32(aA)) | base.B2i32(uint32(aB) < uint32(I))
	*(*int32)(unsafe.Add(a, uint32(n+J))) = aE - aF
	K = base.B2i32(uint32(aC) < uint32(aD)) | base.B2i32(uint32(aE) < uint32(aF))
	L = 8
	aG = n + L
	aH = p + L
	aI = o + L
	aJ = ay - 2
	if aJ != 0 {
		n = aG
		o = aI
		p = aH
		ay = aJ
		I = K
		goto q
	}
	if l2&1 == 0 {
		aQ = K
		goto j
	}
	aK = aG
	aL = aI
	aM = aH
	N = K
	goto i
k:
	q = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aT - 1
	if aT == 0 {
		q = q + 4
		goto r
	}
	goto l
m:
	aY = 4
	aZ = l2 << 3
	a0 = 0 - aZ
	e = aW
	r = aX
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	a1 = Z
	a2 = e
	O = e + (aY - aZ)
	P = e + (aY - l2<<2)
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = W << 2
	Q = a2 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a5 = a4 + r
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if uint32(a5) < uint32(a4) {
		goto u
	}
v:
	t = Q + a3
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a7 - r
	if uint32(a7) < uint32(r) {
		goto w
	}
a:
	a9 = a1 - 1
	if a9 != 0 {
		a1 = a9
		a2 = t
		O = O + a0
		P = a0 + P
		goto t
	}
	ba = t + aV
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 0 {
		e = ba
		r = bb
		goto s
	}
	goto n
u:
	s = P
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = bg + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 == 0 {
		s = s + 4
		goto x
	}
	goto v
w:
	u = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a8 - 1
	if a8 == 0 {
		u = u + 4
		goto y
	}
	goto a
	goto a
}
func Fn22753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, e, aJ, aK, aL, K, L, aM, f, aN, d, N, aO, aP, aQ int32
	var g, aR, O, aS, aT, P, Q, R, p, h, q, r, S, T, s, U int32
	var V, W, X, Y, Z, aU, i, aa, t, ab, ac, u, j, v, w, ad int32
	var ae, x, af, ag, ah, ai, aj, ak, aV, al, aW, y, aX, am, an, ao int32
	var z, k, A, B, ap, aq, C, ar, as, at, au, av, aw, aY, l, ax int32
	var ay, D, az, aA, E, F, G, n, aB, H, I, aC, aD, o, aZ, a0 int32
	var a1, a2, a3, a4, aE, a5, a6, a7, aF, a8, J, a9, ba, bb, bc, aG int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var aH int64
	_, _, _, _ = aP, a2, a6, bi
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aI {
		goto d
	}
	c = l0 + 80
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aJ == e {
		goto k
	}
	K = 58
	m.StepsLeft = b - 1
	L = Fn26278(m, e, K)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aM == K {
		goto l
	}
	f = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	d = f - e
f:
	if d == 0 {
		goto g
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = N
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(N)
	m.StepsLeft = b - 1
	aP = Fn21878(m, c, e, d, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aR = Fn26286(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn26274(m, g, 47, aR+1)
	a = m.M
	b = m.StepsLeft
	aS = base.B2i32(d < 4)
	if d < 4 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if aT == 0 {
		goto b
	}
	P = g + d - 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if R == 0 {
		goto o
	}
	p = P + 1
	h = Q
	q = 3
	r = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(q == S)|(base.B2i32(r != T)|base.B2i32(T == S)) != 0 {
		W = h
		X = r
		goto q
	}
	s = 1
	U = h + s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if V != 0 {
		p = p + s
		h = U
		q = q - s
		r = V
		goto p
	}
	W = U
	X = 0
q:
	Y = W
	Z = X
r:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z-aU != 0 {
		goto b
	}
	if O != 0 {
		goto s
	}
	i = g
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto u
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ab == 0 {
		goto v
	}
	ac = 1
	u = i + ac
	j = aa
	v = t - ac
	w = ab
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(v == ad)|(base.B2i32(w != ae)|base.B2i32(ae == ad)) != 0 {
		ah = j
		ai = w
		goto x
	}
	x = 1
	af = j + x
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag != 0 {
		u = u + x
		j = af
		v = v - x
		w = ag
		goto w
	}
	ah = af
	ai = 0
x:
	aj = ah
	ak = ai
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	al = ak - aV
z:
	if al != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn26286(m, i)
	a = m.M
	b = m.StepsLeft
	if aW == t+4 {
		goto h
	}
b:
	y = g + d
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y-1))))
	if aX != 47 {
		goto A
	}
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aE = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	m.StepsLeft = b - 1
	a6 = Fn21878(m, c, a4+aE, a5-aE, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto h
	}
	if 5 <= aF {
		goto C
	}
D:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bi = Fn21878(m, c, base.I32_wrap_i64(aH), base.I32_wrap_i64(int64(uint64(aH)>>32)), l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return bk
d:
	m.StepsLeft = b
	return 0
g:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		goto j
	}
	goto d
k:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	m.StepsLeft = b - 1
	aL = Fn26286(m, e)
	a = m.M
	b = m.StepsLeft
	d = aL
	goto f
l:
	f = L
	goto m
n:
	m.StepsLeft = b - 1
	aN = Fn26286(m, e)
	a = m.M
	b = m.StepsLeft
	d = aN
	goto f
a:
	m.StepsLeft = b
	return 0
o:
	Y = Q
	Z = 0
	goto r
s:
	i = O + 1
	goto t
u:
	al = 0
	goto z
v:
	aj = aa
	ak = 0
	goto y
A:
	if aS == 0 {
		goto E
	}
F:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if base.B2i32(l == 0)|base.B2i32(d <= l) != 0 {
		goto e
	}
	ax = y - l
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(D == 0)|base.B2i32(D != az) != 0 {
		H = D
		I = az
		goto i
	}
	aA = 1
	E = ax + aA
	F = ay + aA
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if n == 0 {
		H = n
		I = G
		goto i
	}
	aB = 1
	if n == G {
		E = E + aB
		F = F + aB
		goto G
	}
	H = n
	I = G
i:
	if H-I != 0 {
		goto e
	}
	aC = d - l
	aD = 0
	if aD < aC {
		goto H
	}
	o = aD
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if o < aZ {
		goto J
	}
e:
	m.StepsLeft = b - 1
	a2 = Fn21877(m, c, 47, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto B
E:
	am = y - 4
	an = 8470234
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ao == 0 {
		goto K
	}
	z = am + 1
	k = an
	A = 3
	B = ao
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(A == ap)|(base.B2i32(B != aq)|base.B2i32(aq == ap)) != 0 {
		at = k
		au = B
		goto M
	}
	C = 1
	ar = k + C
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 0 {
		z = z + C
		k = ar
		A = A - C
		B = as
		goto L
	}
	at = ar
	au = 0
M:
	av = at
	aw = au
N:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw-aY == 0 {
		goto g
	}
	goto F
K:
	av = an
	aw = 0
	goto N
H:
	o = aC
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+o))) = uint8(a1)
	goto e
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a8 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if J <= 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+J-1))))
	if ba == 47 {
		goto c
	}
	m.StepsLeft = b - 1
	bb = Fn21873(m, c, J+2, 0, l1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG + 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = 47
	*(*uint8)(unsafe.Add(a, uint32(aG+bd))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(bf+bg))) = uint8(bh)
c:
	goto D
}
func Fn22780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var l, f, h, a, i, d, n, g, e, j int32
	var o, k, p float32
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l <= 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+49)) = uint8(f)
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15387
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 15386
	if l1 < 8 {
		a = f
		goto a
	}
	if uint32(l1) < 14 {
		a = 1
		goto a
	}
	if uint32(l1) < 32 {
		a = 2
		goto a
	}
	if uint32(l1) < 62 {
		a = 3
		goto a
	}
	if uint32(l1) < 128 {
		a = 4
		goto a
	}
	if uint32(l1) < 252 {
		a = 5
		goto a
	}
	if uint32(l1) < 510 {
		a = 6
		goto a
	}
	if uint32(l1) < 1022 {
		a = 7
		goto a
	}
	if uint32(l1) < 2040 {
		a = 8
		goto a
	}
	if uint32(l1) < 4094 {
		a = 9
		goto a
	}
	if uint32(l1) < 8192 {
		a = 10
		goto a
	}
	if uint32(l1) < 16382 {
		a = 11
		goto a
	}
	if uint32(l1) < 32750 {
		a = 12
		goto a
	}
	if uint32(l1) < 65522 {
		a = 13
		goto a
	}
	if uint32(l1) < 131072 {
		a = 14
		goto a
	}
	if uint32(l1) < 262140 {
		a = 15
		goto a
	}
	if uint32(l1) < 524288 {
		a = 16
		goto a
	}
	if uint32(l1) < 1048574 {
		a = 17
		goto a
	}
	if uint32(l1) < 2097144 {
		a = 18
		goto a
	}
	if uint32(l1) < 4194302 {
		a = 19
		goto a
	}
	if uint32(l1) < 8388594 {
		a = 20
		goto a
	}
	if uint32(l1) < 16777214 {
		a = 21
		goto a
	}
	if uint32(l1) < 33554394 {
		a = 22
		goto a
	}
	if uint32(l1) < 67108860 {
		a = 23
		goto a
	}
	if uint32(l1) < 134217690 {
		a = 24
		goto a
	}
	if uint32(l1) < 268435400 {
		a = 25
		goto a
	}
	if uint32(l1) < 536870910 {
		a = 26
		goto a
	}
	if 1073741789 < uint32(l1) {
		goto e
	}
	h = 27
f:
	a = h
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+48)) = uint8(a)
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = 1056964608
	i = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = i
	m.StepsLeft = c - 1
	d = Fn21882(m, i*12)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 0 < g {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = 0
	o = *(*float32)(unsafe.Add(b, uint32(l0)+44))
	k = base.F32_convert_i32_s(g)
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(o, k))
	p = *(*float32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(p, k))
	goto d
e:
	h = 28
	goto f
g:
	m.StepsLeft = c
	return
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = c
	return
i:
	e = d
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(b, uint32(e))) = 2147483649
	*(*int32)(unsafe.Add(b, uint32(e+8))) = 0
	j = e + 12
	if uint32(j) < uint32(d+g*12) {
		e = j
		goto j
	}
	goto b
	goto b
}
func Fn22900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, c, e, Q, o, f, R, s, t, j, u, p, S, k, l int32
	var v, g, d, T, U, V, q, W, X, Y, Z, w, x, h, y, z int32
	var A, aa, B, r, C, D, E, F, G, ab, H, I, ac, ad, ae, af int32
	var J, K, ag, L, ah, N, ai, O, aj, P, ak int32
	_ = S
	i = 0
	if i < l1 {
		goto f
	}
	n = i
g:
	if 1114111 <= n {
		goto h
	}
	c = n
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= c {
		goto j
	}
	d = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if T|U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if V&1 != 0 {
		goto a
	}
	q = e + d<<2
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if W-1 == c {
		goto l
	}
	if d <= 0 {
		goto e
	}
	I = q - 4
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if c != ac {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c + 1
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21884(m, P)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.StepsLeft = b
	return l0
f:
	n = l1
	goto g
h:
	c = 1114111
	goto i
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o - 1
	if o < 2 {
		g = f
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+o<<2-8)))
	if R <= c {
		g = f
		goto d
	}
	s = int32(uint32(f) >> 1)
	if s == 0 {
		g = f
		goto d
	}
	t = f
	j = s
	u = i
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+j<<2)))
	S = base.B2i32(c < p)
	if c < p {
		goto n
	}
	k = j
o:
	if c < p {
		goto p
	}
	l = t
q:
	v = int32(uint32(k+l) >> 1)
	if k != v {
		t = l
		j = v
		u = k
		goto m
	}
	g = l
d:
	if g&1 != 0 {
		goto a
	}
	d = g
	goto k
n:
	k = u
	goto o
p:
	l = j
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if 1114111 <= l1 {
		goto r
	}
	h = e
s:
	if d <= 0 {
		goto b
	}
	y = d << 2
	z = h + y
	A = z - 4
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if c != aa {
		goto b
	}
	B = z + 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(B) < uint32(h+r<<2) {
		goto t
	}
	H = r
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H - 2
	goto b
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Y = Fn22898(m, l0, X+1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(x+w<<2))) = 1114112
	h = x
	goto s
c:
	m.StepsLeft = b
	return 0
t:
	C = y + h
	D = C + 8
	E = r<<2 + h
	if uint32(E) < uint32(D) {
		goto v
	}
	F = E
w:
	G = (F-C-5)&-4 + 4
	if G != 0 {
		goto x
	}
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = ab
	goto u
v:
	F = D
	goto w
x:
	base.MemoryCopy(m, A, B, G)
	goto y
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ae = Fn22898(m, l0, ad+2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae == 0 {
		goto a
	}
	J = 2
	K = d << (uint(J) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = (ag - d) << (uint(J) % 32)
	if L != 0 {
		goto z
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = ai + K
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O+4))) = c + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj + 2
	goto b
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = ah + K
	base.MemoryCopy(m, N+8, N, L)
	goto A
}
func Fn23005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, h, F, o, i, p, G, f, q, H, r, j, I, s, k int32
	var J, K, l, e, L, t, u, v, N, O, d, w, P, x, y, z int32
	var Q, R, S, T, U, g, V, W, X, Y, Z, A, B, C, aa, ab int32
	var n, D int64
	_ = W
	E = m.G0
	b = E - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 <= h {
		goto g
	}
h:
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
i:
	m.G0 = b + 80
	m.StepsLeft = c
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 2147483647 {
		goto k
	}
	q = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25677816
	if f <= 28 {
		goto l
	}
	if 2147483636 < uint32(f) {
		goto b
	}
	r = (q<<1 + 21) & -16
	m.StepsLeft = c - 1
	j = Fn21882(m, r)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	k = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32(r-k) >> (uint(s) % 32))
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < 0 {
		goto m
	}
	e = l >> 5
n:
	if e != 0 {
		goto o
	}
	d = b + 12
p:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if w&17 != 0 {
		g = d
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = int64(uint64(n) >> 32)
	if D == 0 {
		g = d
		goto c
	}
	if n < 0 {
		goto q
	}
	m.StepsLeft = c - 1
	T = Fn23002(m, d, base.I32_wrap_i64(n), 0, base.I32_wrap_i64(D))
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
c:
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	m.StepsLeft = c - 1
	W = Fn23003(m, l0, g, 0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25677816
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y&4 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = Z - 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B - C
	if B != C {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn21884(m, aa-4)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	goto i
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if o < 0 {
		goto r
	}
	i = o >> 5
s:
	p = i + h
	*(*int32)(unsafe.Add(a, uint32(b+76))) = p
	if base.B2i32(h < 0)^base.B2i32(p < i) == 0 {
		goto j
	}
	goto h
r:
	i = F
	goto s
b:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25677816
	goto b
l:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(H)
	goto d
a:
	m.StepsLeft = c
	return
m:
	e = K
	goto n
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto t
	}
	t = L
u:
	u = 0
	if u < e {
		goto v
	}
	v = u
w:
	m.StepsLeft = c - 1
	N = Fn23002(m, b+12, t, e>>31&e, v)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto p
t:
	t = l1 + 6
	goto u
v:
	v = e
	goto w
q:
	if w&4 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = P - 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y - z
	if y != z {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn21884(m, Q-4)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	g = d
	goto c
}
func Fn23347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, g, o, p, q, r, s, t, d, u, h, v, w, x int32
	var i, y, z, A, j, B, C, e, D, E, b, F, G, H, I, J int32
	var K, k, f, L, N int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if uint32(l1) <= 55295 {
			n = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>4)&268435454))))
			d = l1&31 + n<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					g = 640
				} else {
					g = 0
				}
				o = int32(*(*uint16)(unsafe.Add(a, uint32(c+g+int32(uint32(l1)>>4)&268435454))))
				d = l1&31 + o<<2
			} else {
				if 1114112 <= uint32(l1) {
					p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					d = p + 128
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
					if q <= l1 {
						r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
						d = r
					} else {
						s = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>10)&4194302)+uint32(_consts[92]))))
						t = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>4)&126+s<<1))))
						d = l1&31 + t<<2
					}
				}
			}
		}
		u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1))))
		return u
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		if uint32(l1) <= 55295 {
			v = *(*int32)(unsafe.Add(a, uint32(l0)))
			w = int32(*(*uint16)(unsafe.Add(a, uint32(v+int32(uint32(l1)>>4)&268435454))))
			e = l1&31 + w<<2
		} else {
			if uint32(l1) <= 65535 {
				x = *(*int32)(unsafe.Add(a, uint32(l0)))
				if uint32(l1) < 56320 {
					i = 640
				} else {
					i = 0
				}
				y = int32(*(*uint16)(unsafe.Add(a, uint32(x+i+int32(uint32(l1)>>4)&268435454))))
				e = l1&31 + y<<2
			} else {
				if 1114111 < uint32(l1) {
					e = 128
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
					if z <= l1 {
						A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
						e = A
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)))
						B = int32(*(*uint16)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>10)&4194302)+uint32(_consts[92]))))
						C = int32(*(*uint16)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>4)&126+B<<1))))
						e = l1&31 + C<<2
					}
				}
			}
		}
		D = *(*int32)(unsafe.Add(a, uint32(h+e<<2)))
		return D
	}
	if 1114112 <= uint32(l1) {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		return E
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if F <= l1 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
		H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
		I = *(*int32)(unsafe.Add(a, uint32(G+H<<2-16)))
		return I
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if l1&2096128 == 55296 {
		k = int32(uint32(l1)>>5) + 320
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l1)>>9)&8388604)))
		k = K + int32(uint32(l1)>>5)&63
	}
	f = 2
	L = *(*int32)(unsafe.Add(a, uint32(b+k<<(uint(f)%32)+2176)))
	N = *(*int32)(unsafe.Add(a, uint32(J+L<<(uint(f)%32)+l1&31<<(uint(f)%32))))
	return N
}
func Fn23536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n int64
	var C, h, D, E, F, G, H, I, o, p, J, c, q, e, K, L int32
	var N, O, d, P, Q, f, i, r, R, S, T, U, V, s, W, X int32
	var t, g, Y, u, j, v, Z, aa, ab, ac, ad, ae, k int32
	var l, w, x, y, z, A, B float64
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < C {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn23537(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < E {
		goto b
	}
	if l3 < h {
		goto e
	}
	m.StepsLeft = b - 1
	H = Fn23537(m, l1, l2+1, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = h
	p = H
f:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = 1
	m.StepsLeft = b - 1
	e = Fn23532(m, c, base.F64_convert_i32_s(o+q), q, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn23532(m, c, base.F64_convert_i32_s(p+1), 0, l4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < O {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn23532(m, c, base.F64_convert_i32_s(l3+1), 0, l4)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Q {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, _consts[96]))
	w = base.F64_div(base.F64_convert_i32_s(d-e), l)
	if base.F64_ge(w, float64(0)) != 0 {
		goto g
	}
	x = float64(-0.5)
h:
	f = base.I32_trunc_sat_f64_s(base.F64_add(w, x))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	y = base.F64_div(base.F64_convert_i32_s(L-e), l)
	if base.F64_ge(y, float64(0)) != 0 {
		goto i
	}
	z = float64(-0.5)
j:
	i = base.I32_trunc_sat_f64_s(base.F64_add(y, z))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(base.B2i32(i == 12))
	m.StepsLeft = b - 1
	r = Fn23535(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < S {
		goto b
	}
	if l3 < r {
		goto k
	}
	s = r
l:
	if i != 12 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	W = Fn23539(m, c, e, d, l4)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = f
		goto c
	}
	t = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	g = t
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto b
	}
	if g <= 0 {
		goto m
	}
n:
	u = 0
	A = base.F64_div(base.F64_convert_i32_s(d-s), l)
	if base.F64_ge(A, float64(0)) != 0 {
		goto o
	}
	B = float64(-0.5)
p:
	j = base.I32_trunc_sat_f64_s(base.F64_add(A, B))
	if j < 0 {
		goto q
	}
	v = j
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if i != 12 {
		k = u
		goto d
	}
	m.StepsLeft = b - 1
	Z = Fn23538(m, c, d, l4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		k = u
		goto d
	}
	m.StepsLeft = b - 1
	ab = Fn23532(m, c, base.F64_convert_i32_s(d-25), 0, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn23539(m, c, e, ab, l4)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = base.B2i32(ad == 0)
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(k)
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	F = Fn23537(m, l1, l2-1, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
	p = h
	goto f
g:
	x = float64(0.5)
	goto h
i:
	z = float64(0.5)
	goto j
k:
	m.StepsLeft = b - 1
	T = Fn23535(m, l1, l2-1, l4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < V {
		goto b
	}
	s = T
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 12
	goto n
o:
	B = float64(0.5)
	goto p
q:
	v = j + 12
	goto r
}
func Fn24062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, a0, f, a1, a2, a3, a4, a5, a6, a7, a8, c, j, a9, u, ba int32
	var am, an, bb, bc, bd, be, k, v, ao, bf, ap, bg, aq, w, ar, as int32
	var x, bh, at, y, L, au, bi, av, aw, ax, bj, bk, bl, bm, bn, bo int32
	var bp, bq, h, q, N, br, ay, r, az, O, bs, bt, z, bu, P, bv int32
	var bw, s, A, aA, Q, aB, bx, aC, by, bz, aD, R, i, bA, bB, S int32
	var aE, T, U, V, B, aF, W, X, Y, aG, Z, aa, ab, C, aH, ac int32
	var ad, ae, aI, af, ag, ah, D, aJ, ai, aj, t, bC, e, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, d, l, bN, E, bO, aK, aL, bP, bQ int32
	var bR, bS, n, F, aM, bT, aN, bU, aO, G, aP, aQ, H, bV, aR, I int32
	var ak, aS, bW, aT, aU, aV, bX, bY, bZ, b0, b1, b2, b3, b4, aW, g int32
	var o, J, b5, aX, aY, b6, b7, b8, b9, p, K, aZ, ca, cb, cc, cd int32
	var ce, cf int32
	_, _, _, _, _, _ = bj, bl, bX, bZ, cb, cd
	al = 0
	a0 = m.G0
	f = a0 - 112
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = l1
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 3 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+44))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32, int32, int32))(m, f+16, l2, l4)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bq {
		goto b
	}
	h = al
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = f + 16
	N = 0
	if h < N {
		R = N
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if br <= h {
		R = N
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bu+h<<2)))
	if 0 <= P {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = z
	A = bw + P&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(f+104))) = A
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aA != 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(by+h<<2)))
	aD = bz
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aD
	R = 1
f:
	if R == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bA == 50 {
		goto y
	}
z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if base.B2i32(S == 0)|base.B2i32(S != aE) != 0 {
		W = S
		X = aE
		goto g
	}
	T = i + 1
	U = 8761731
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if B == 0 {
		W = B
		X = V
		goto g
	}
	aF = 1
	if B == V {
		T = T + aF
		U = U + aF
		goto A
	}
	W = B
	X = V
g:
	if W-X == 0 {
		t = l0 + 196
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if base.B2i32(Y == 0)|base.B2i32(Y != aG) != 0 {
		ac = Y
		ad = aG
		goto h
	}
	Z = i + 1
	aa = 8722221
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if C == 0 {
		ac = C
		ad = ab
		goto h
	}
	aH = 1
	if C == ab {
		Z = Z + aH
		aa = aa + aH
		goto B
	}
	ac = C
	ad = ab
h:
	if ac-ad == 0 {
		t = l0 + 132
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if base.B2i32(ae == 0)|base.B2i32(ae != aI) != 0 {
		ai = ae
		aj = aI
		goto i
	}
	af = i + 1
	ag = 8436571
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if D == 0 {
		ai = D
		aj = ah
		goto i
	}
	aJ = 1
	if D == ah {
		af = af + aJ
		ag = ag + aJ
		goto C
	}
	ai = D
	aj = ah
i:
	if ai-aj != 0 {
		goto D
	}
	t = l0 + 68
d:
	bC = m.G0
	e = bC - 144
	m.G0 = e
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if 31 < uint32(bD) {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 3 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, l2, e+140, l4)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = b3
	aW = 8
	g = e + aW
	o = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	J = *(*int32)(unsafe.Add(a, uint32(e+136)))
	if J == 0 {
		goto F
	}
	aX = -1
	aY = base.B2i32(o == aX)
	if aY&0|base.B2i32(o < aX) != 0 {
		goto j
	}
	if aY|0 != 0 {
		goto G
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(J+o<<1))))
	if b6 != 0 {
		goto j
	}
	p = o
	K = 8
k:
	if p <= 1023 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	aZ = K | -32
I:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p + 1
l:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ca
	m.StepsLeft = b - 1
	cb = Fn23029(m, t, g)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
e:
	m.G0 = e + 144
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cf <= 0 {
		h = h + 1
		goto t
	}
b:
	m.G0 = f + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, l2, f+16, l4)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = a7
	c = f + 40
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	u = *(*int32)(unsafe.Add(a, uint32(f+108)))
	if u == 0 {
		goto J
	}
	am = -1
	an = base.B2i32(j == am)
	if an&0|base.B2i32(j < am) != 0 {
		goto m
	}
	if an|0 != 0 {
		goto K
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(u+j<<1))))
	if bb != 0 {
		goto m
	}
	k = j
	v = 8
n:
	if k <= 1023 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	ao = v | -32
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
o:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bf
	ap = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aq < ap {
		goto N
	}
	w = aq >> 5
O:
	ar = w >> 31 & w
	m.StepsLeft = b - 1
	as = Fn23048(m, c, 57572528, ap, 12, ar, w-ar)
	a = m.M
	b = m.StepsLeft
	if 0 <= as {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	bl = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
J:
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ba)
	goto o
K:
	if j != -1 {
		k = j
		v = 8
		goto n
	}
	m.StepsLeft = b - 1
	bd = Fn23270(m, u)
	a = m.M
	b = m.StepsLeft
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = bd
	v = be
	goto n
m:
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
L:
	ao = v&31 | k<<5
	goto M
N:
	w = bg
	goto O
P:
	x = as + 12
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if at < 0 {
		goto R
	}
	y = at >> 5
S:
	if x < y {
		goto T
	}
	L = y
U:
	m.StepsLeft = b - 1
	au = Fn23049(m, c, 47, L, y-L)
	a = m.M
	b = m.StepsLeft
	if au < 0 {
		goto V
	}
	ax = au
W:
	m.StepsLeft = b - 1
	bj = Fn23044(m, c, x, ax-x, l0+260, 25)
	a = m.M
	b = m.StepsLeft
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(bk)
	goto Q
R:
	y = bh
	goto S
T:
	L = x
	goto U
V:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if av < 0 {
		goto X
	}
	aw = av >> 5
Y:
	ax = aw
	goto W
X:
	aw = bi
	goto Y
u:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(r)+20))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ay+h<<1))))
	if !(O < az) {
		bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
		s = r
		A = bt + O - az
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	A = bs + O
	goto c
v:
	bv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	s = z
	A = bv + P
	goto c
w:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(aA+h<<1))))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if aB <= Q {
		goto Z
	}
	aC = Q
aa:
	aD = aC | 1610612736
	goto x
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aC = bx + (Q - aB)
	goto aa
y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bB == 0 {
		t = l0 + 4
		goto d
	}
	goto z
E:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if bI != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, l2, e+8, l4)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bL
	d = e + 72
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	E = *(*int32)(unsafe.Add(a, uint32(e+140)))
	if E == 0 {
		goto ab
	}
	aK = -1
	aL = base.B2i32(l == aK)
	if aL&0|base.B2i32(l < aK) != 0 {
		goto p
	}
	if aL|0 != 0 {
		goto ac
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(E+l<<1))))
	if bP != 0 {
		goto p
	}
	n = l
	F = 8
q:
	if n <= 1023 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	aM = F | -32
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 1
r:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	aN = 0
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aO < aN {
		goto af
	}
	G = aO >> 5
ag:
	aP = G >> 31 & G
	m.StepsLeft = b - 1
	aQ = Fn23048(m, d, 57572528, aN, 12, aP, G-aP)
	a = m.M
	b = m.StepsLeft
	if 0 <= aQ {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	bZ = Fn23021(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto e
ab:
	bO = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bO)
	goto r
ac:
	if l != -1 {
		n = l
		F = 8
		goto q
	}
	m.StepsLeft = b - 1
	bR = Fn23270(m, E)
	a = m.M
	b = m.StepsLeft
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = bR
	F = bS
	goto q
p:
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto r
ad:
	aM = F&31 | n<<5
	goto ae
af:
	G = bU
	goto ag
ah:
	H = aQ + 12
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aR < 0 {
		goto aj
	}
	I = aR >> 5
ak:
	if H < I {
		goto al
	}
	ak = I
am:
	m.StepsLeft = b - 1
	aS = Fn23049(m, d, 47, ak, I-ak)
	a = m.M
	b = m.StepsLeft
	if aS < 0 {
		goto an
	}
	aV = aS
ao:
	m.StepsLeft = b - 1
	bX = Fn23044(m, d, H, aV-H, l0+260, 25)
	a = m.M
	b = m.StepsLeft
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(bY)
	goto ai
aj:
	I = bV
	goto ak
al:
	ak = H
	goto am
an:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aT < 0 {
		goto ap
	}
	aU = aT >> 5
aq:
	aV = aU
	goto ao
ap:
	aU = bW
	goto aq
F:
	b5 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(b5)
	goto l
G:
	if o != -1 {
		p = o
		K = 8
		goto k
	}
	m.StepsLeft = b - 1
	b8 = Fn23270(m, J)
	a = m.M
	b = m.StepsLeft
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	p = b8
	K = b9
	goto k
j:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(b7)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto l
H:
	aZ = K&31 | p<<5
	goto I
}
func Fn24224(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, D, E, v, F, G, H, I, J, k, w, i int32
	var x, y, d, K, L, N, e, l, O, P, n, o, Q, p, R, S int32
	var T, f, U, V, q, j, W, X, Y, g, r, Z, aa, s, t, ab int32
	var u, ac, ad, ae, h, af, ag int32
	var ah, ai int64
	_, _, _, _, _, _ = D, G, L, U, X, af
	z = m.G0
	c = z - 16
	m.G0 = c
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if B&1 != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = I + J
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if k < w {
		goto h
	}
	i = w
i:
	x = k + v
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y < x {
		goto j
	}
	d = y
k:
	if d <= 0 {
		goto l
	}
	e = d - 1
	l = d<<2 - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n = O + P
	o = e - n
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if Q == 1 {
		goto n
	}
	if 15 < uint32(o) {
		f = 0
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	f = base.I32_wrap_i64(int64(uint64(ah)>>(uint(base.I64_extend_i32_u(l-n<<2))%64))) & 15
b:
	m.StepsLeft = b - 1
	U = Fn23032(m, l0, base.I32_extend8_s(f)+48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 1
	if q < e+q {
		e = e - q
		l = l - 4
		goto m
	}
	j = -1
o:
	if i < 0 {
		goto p
	}
q:
	if j < i {
		goto d
	}
	g = j
	r = j << 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	s = Z + aa
	t = g - s
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ab == 1 {
		goto s
	}
	if 15 < uint32(t) {
		h = 0
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	h = base.I32_wrap_i64(int64(uint64(ai)>>(uint(base.I64_extend_i32_u(r-s<<2))%64))) & 15
c:
	m.StepsLeft = b - 1
	af = Fn23032(m, l0, base.I32_extend8_s(h)+48)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if i < g {
		g = g - 1
		r = r - 4
		goto r
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	C = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(C)
	m.StepsLeft = b - 1
	D = Fn23002(m, l0, c+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	F = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(F)
	m.StepsLeft = b - 1
	G = Fn23002(m, l0, c+10, 0, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
h:
	i = k
	goto i
j:
	d = x
	goto k
l:
	K = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(K)
	m.StepsLeft = b - 1
	L = Fn23002(m, l0, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = d - 1
	goto o
n:
	p = 0
	if o < p {
		f = p
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R <= o {
		f = p
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S-n+e))))
	f = T
	goto b
p:
	W = 46
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(W)
	m.StepsLeft = b - 1
	X = Fn23002(m, l0, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
s:
	u = 0
	if t < u {
		h = u
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac <= t {
		h = u
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad-s+g))))
	h = ae
	goto c
}
func Fn24248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, o, p, q, r, J, K, L, N, O, f, P, d int32
	var Q, R, S, s, t, T, i, u, U, g, V, e, W, X, Y, j int32
	var v, w, x, k, y, l, Z, z, aa, ab, n, A, B, ac, C, ad int32
	var D, h, ae, af, ag, E, ah, ai, aj, ak, al, F, am, an int32
	var ao int64
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o < p {
		goto e
	}
	q = o
f:
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn22410(m, J, r, 8, 15697, K, 0, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	if 0 <= d {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f-d))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+(d^-1)))))
	s = R | S<<8
	t = 1 - d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + f
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T < 2 {
		goto c
	}
	i = 8
	u = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(V+i)))
	if 0 <= e {
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g-e))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+(e^-1)))))
	j = X | Y<<8
	v = 1 - e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = v + g
	w = c + 8
	x = 0
	k = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if k != j {
		n = x
		goto d
	}
	if k == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	l = k - 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	if Z != aa {
		n = x
		goto d
	}
	m.StepsLeft = b - 1
	ab = Fn26273(m, y, z, l)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(ab == 0)
d:
	A = n
n:
	if A != 0 {
		goto o
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	B = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B < ac {
		i = i + 8
		u = B
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	C = 1024
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if D <= C {
		goto p
	}
	h = D
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ae < h {
		goto r
	}
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	Fn22473(m, l1, 0, ai, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
a:
	m.G0 = c + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al <= 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	q = I
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto a
b:
	m.StepsLeft = b
	return
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	s = Q
	t = d + 1
	goto i
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	j = W
	v = e + 1
	goto l
m:
	A = 1
	goto n
p:
	h = C
	goto q
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn21884(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn21882(m, h)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = E
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + (an - F)
	goto u
}
func Fn24287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, c, aT, aU, aV, aW, aX, aY, aZ, z, ag, h, a0, ah, i, ai int32
	var A, a1, a2, r, a3, aj, B, a4, a5, j, s, ak, C, al, a6, am int32
	var a7, a8, an, ao, d, D, E, ap, F, G, H, t, aq, I, J, a9 int32
	var ba, bb, u, K, bc, bd, be, bf, e, bg, bh, bi, bj, ar, as, at int32
	var au, v, av, L, N, aw, O, bk, bl, ax, P, ay, Q, R, az, bm int32
	var S, T, U, w, V, bn, bo, aA, aB, W, X, Y, Z, aC, aa, aD int32
	var bp, aE, bq, br, aF, k, bs, bt, bu, bv, l, bw, aG, bx, by, bz int32
	var bA, bB, bC, bD, bE, aH, aI, f, bF, g, bG, bH, bI, aJ, aK, aL int32
	var bJ, n, bK, bL, bM, bN, o, ab, bO, aM, p, aN, ac, bP, bQ, x int32
	var bR, ad, bS, bT, q, y, aO, ae, aP, bU, aQ, bV, bW, aR, af, bX int32
	var bY, bZ, b0 int32
	var b1 int64
	_ = bZ
	aS = m.G0
	c = aS - 144
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32, int32))(m, c+120, l2, l4)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aW {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aX < aY+aZ {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = -1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ag
	h = c + 120
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a0 <= z {
		ao = z
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = 0
	B = *(*int32)(unsafe.Add(a, uint32(a3+aj)))
	if aj <= B {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = r
	s = a5 + B&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = s
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak != 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+0)))
	an = a8
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = an
	ao = 1
l:
	if ao == 0 {
		goto b
	}
	d = 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+100))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if base.B2i32(E == 0)|base.B2i32(E != ap) != 0 {
		I = E
		J = ap
		goto h
	}
	F = D + 1
	G = 8625969
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if t == 0 {
		I = t
		J = H
		goto h
	}
	aq = 1
	if t == H {
		F = F + aq
		G = G + aq
		goto r
	}
	I = t
	J = H
h:
	if I-J != 0 {
		goto s
	}
t:
	o = c + 120
	ab = 0
	if d < ab {
		af = ab
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bO <= d {
		af = ab
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM != 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bR+d<<2)))
	if 0 <= ad {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = x
	y = bT + ad&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = y
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aO != 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+d<<2)))
	aR = bW
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aR
	af = 1
i:
	if af != 0 {
		d = d + 1
		goto q
	}
b:
	m.StepsLeft = b - 1
	bZ = Fn21969(m, c+104)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	m.G0 = c + 144
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	goto g
m:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ah+0))))
	if !(A < ai) {
		a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		s = a2 + A - ai
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	s = a1 + A
	goto e
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = r
	s = a4 + B
	goto e
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(ak+0))))
	al = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if al <= C {
		goto y
	}
	am = C
z:
	an = am | 1610612736
	goto p
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	am = a6 + (C - al)
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	m.StepsLeft = b - 1
	Fn21834(m, c+8)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn21834(m, c+8)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(a9+ba<<2))) = D
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = c + 92
	K = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	if K == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bc = Fn26286(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bc
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b1 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b1
	m.StepsLeft = b - 1
	Fn24246(m, bb, c, bd+be, l4)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = c + 68
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32, int32, int32))(m, e, l2, l4)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bj {
		goto b
	}
	ar = 8461447
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if az <= 0 {
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = az
	U = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(uint32(T+U) >> 1)
	V = *(*int32)(unsafe.Add(a, uint32(bm+w<<2)))
	if 0 <= V {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aA = bo + V&2147483647
I:
	m.StepsLeft = b - 1
	aB = Fn26279(m, ar, aA)
	a = m.M
	b = m.StepsLeft
	if aB < 0 {
		goto J
	}
	if aB == 0 {
		Y = w
		Z = S
		goto j
	}
	W = T
	X = w + 1
K:
	if X < W {
		T = W
		U = X
		goto G
	}
	k = 0
c:
	if k == 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l2, c - -64, l4)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	l = c + 8
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l))) = c + 17
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(aG)
	by = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn21881(m, l, bu, by, l4)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = -1
	bB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	bE = Fn21973(m, c+104, bC, bD)
	a = m.M
	b = m.StepsLeft
	if bE < 2 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aI = 1
	f = aH + aI
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	g = int32(uint32(bF) >> (uint(aI) % 32))
	if g <= 80 {
		goto M
	}
	if uint32(g) <= 107 {
		goto N
	}
	if uint32(g) <= 125 {
		goto O
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 126 {
		goto P
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	n = bJ | (aK<<16 | aL<<24 | aJ<<8)
d:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(bK+bL<<2))) = n
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bM + 1
	m.StepsLeft = b - 1
	Fn21834(m, l)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto t
C:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	goto D
j:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aC != 0 {
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq+Y<<2)))
	aF = br
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aF
	k = 1
	goto c
E:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if au <= 0 {
		goto S
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(v)+20))
	L = au
	N = as
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = L + N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(at+aw&-2))))
	if O < av {
		goto U
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ax = bl + O + (0 - av)
V:
	P = int32(uint32(aw) >> 1)
	m.StepsLeft = b - 1
	ay = Fn26279(m, ar, ax)
	a = m.M
	b = m.StepsLeft
	if ay < 0 {
		goto W
	}
	if ay == 0 {
		Y = P
		Z = v
		goto j
	}
	Q = L
	R = P + 1
X:
	if R < Q {
		L = Q
		N = R
		goto T
	}
	k = 0
	goto c
S:
	k = 0
	goto c
U:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ax = bk + O
	goto V
W:
	Q = P
	R = N
	goto X
F:
	k = 0
	goto c
H:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aA = bn + V
	goto I
J:
	W = w
	X = U
	goto K
Q:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(aC+Y<<1))))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if aD <= aa {
		goto Y
	}
	aE = aa
Z:
	aF = aE | 1610612736
	goto R
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aE = bp + (aa - aD)
	goto Z
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto b
M:
	n = g - 16
	goto d
N:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = bG | g<<8 - 20736
	goto d
O:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = bH | (g<<16 | bI<<8) - 7077888
	goto d
P:
	n = aK<<8 | aL<<16 | aJ
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aM+d<<1))))
	if !(ac < aN) {
		bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
		q = p
		y = bQ + ac - aN
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	y = bP + ac
	goto f
v:
	bS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = x
	y = bS + ad
	goto f
w:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aO+d<<1))))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if aP <= ae {
		goto aa
	}
	aQ = ae
ab:
	aR = aQ | 1610612736
	goto x
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aQ = bU + (ae - aP)
	goto ab
}
func Fn25198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aD, aE, aF, U, I, q, J, aG, aH, aI, K, V, e, aJ, W int32
	var L, N, O, aK, X, f, aL, aM, aN, aO, aP, aQ, aR, aS, Y, r int32
	var d, s, t, Z, aT, aU, aa, ab, ac, aV, ad, aW, g, j, aX, aY int32
	var ae, aZ, u, a0, a1, a2, c, P, a3, a4, a5, a6, a7, af, a8, Q int32
	var v, w, k, ag, ah, a9, ba, x, bb, y, z, h, A, l, B, bc int32
	var ai, aj, bd, i, ak, al, n, C, D, o, am, E, be, an, ao, bf int32
	var R, ap, aq, bg, F, ar, as, G, at, au, av, H, aw, ax, ay, az int32
	var aA, p, S, aB, bh, bi, bj int32
	var aC int64
	T = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if l1 == aF {
		S = l1
		goto h
	}
	U = -1
	I = int32(uint32(l1) >> 16)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(q)+68))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	if uint32(I) < uint32(aG) {
		r = U
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+72))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(J+aH<<1-2))))
	if uint32(aI) <= uint32(I) {
		r = U
		goto c
	}
	K = J + 4
	V = T
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = V + 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(aJ) <= uint32(I) {
		K = K + 2
		V = e
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+64))
	L = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if 0 < L {
		goto k
	}
l:
	f = W + L<<1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if e == aL {
		d = 4096
		goto a
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if e == aM {
		d = 4097
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if e == aN {
		d = 4098
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	if e == aO {
		d = 4099
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f+8))))
	if e == aP {
		d = 4100
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+10))))
	if e == aQ {
		d = 4101
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(f+12))))
	if e == aR {
		d = 4102
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(f+14))))
	if aS == e {
		goto m
	}
	Y = -1
n:
	r = Y
c:
	d = r
a:
	if uint32(d-4100) <= 4294967291 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 0
	if d < t {
		g = t
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if d < Z {
		goto p
	}
	if d&2147483640 != 4096 {
		g = t
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+64))
	aa = 1
	ab = aU + Z<<(uint(aa)%32) + d<<(uint(aa)%32) + -8192
q:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if ac == 0 {
		g = t
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+68))
	ad = 1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+ac<<(uint(ad)%32))+2)))
	g = aW<<16 - ad
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if g == aX {
		S = g
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aY < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	ae = Fn21882(m, 824)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	if ae == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	u = Fn24945(m, ae, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn23403(m, j)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a2 + 1
	c = u
t:
	P = d - 4096
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a6 <= 0 {
		goto u
	}
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a8 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 0
	w = -1
	k = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	if k == v {
		p = w
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ag&12 != 0 {
		goto v
	}
	x = 3071
w:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bb != 0 {
		goto x
	}
	aq = 1
y:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = c + 56 + F
	as = k + bg<<1 + F
	G = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if uint32(x) < uint32(G) {
		goto A
	}
	at = 0
B:
	if 4095 < uint32(G) {
		goto C
	}
	au = at
D:
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(au)
	av = 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(as+av))))
	if uint32(x) < uint32(H) {
		goto E
	}
	aw = 0
F:
	if 4095 < uint32(H) {
		goto G
	}
	ax = aw
H:
	*(*uint16)(unsafe.Add(a, uint32(ar+av))) = uint16(ax)
	ay = F + 4
	if ay != 768 {
		F = ay
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = 0
	if aq&base.B2i32(az&2 == aA) == aA {
		goto I
	}
J:
	p = az | x<<16
b:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	S = g
h:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if bj == S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aB | 256
g:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
k:
	N = W
	O = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aK == e {
		r = O
		goto c
	}
	X = O + 1
	if L != X {
		N = N + 2
		O = X
		goto L
	}
	goto l
m:
	Y = 4103
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
p:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+64))
	ab = aT + d<<1
	goto q
r:
	c = j
	goto t
e:
	m.StepsLeft = b
	return
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af | P<<4
	goto f
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = a7 & -113
	if uint32(P) < 4 {
		goto M
	}
	if P != -1 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af | a5&112
	goto f
v:
	ah = int32(uint32(ag)>>4)&7 + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(a9) <= uint32(ah) {
		p = w
		goto b
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(k+ah<<1))))
	x = ba
	goto w
x:
	y = 4096
	z = 0
	h = v
	A = v
	l = v
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	B = Fn24832(m, Q, y)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(B)>>24)))))
	aj = 0
	if base.B2i32(2 <= uint32(B))&base.B2i32(ai == aj) == aj {
		goto O
	}
	m.StepsLeft = b - 1
	bd = Fn24950(m, c, B)
	a = m.M
	b = m.StepsLeft
	i = bd
P:
	if y == 4100 {
		goto Q
	}
	if i == 0 {
		n = z
		C = h
		D = A
		o = l
		goto i
	}
	if uint32(i) < uint32(h) {
		p = w
		goto b
	}
	if h == A {
		goto R
	}
	ak = 0
S:
	if base.B2i32(z == 0)|l != 0 {
		goto T
	}
	al = ak
U:
	n = z
	C = i
	D = A
	o = al
i:
	am = y + 1
	if am != 4104 {
		y = am
		z = n
		h = C
		A = D
		l = o
		goto N
	}
	m.StepsLeft = b - 1
	E = Fn24832(m, Q, 25)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(E)>>24)))))
	ao = 0
	if base.B2i32(2 <= uint32(E))&base.B2i32(an == ao) == ao {
		goto V
	}
	m.StepsLeft = b - 1
	bf = Fn24950(m, c, E)
	a = m.M
	b = m.StepsLeft
	R = bf
W:
	if uint32(R) < uint32(C) {
		p = w
		goto b
	}
	if o != 0 {
		goto X
	}
	ap = R
Y:
	aq = base.B2i32(uint32(n) < uint32(ap)) & base.B2i32(uint32(D) < uint32(n))
	goto y
O:
	i = B&16777215 | ai<<24
	goto P
Q:
	n = i
	C = h
	D = h
	o = l
	goto i
R:
	ak = i
	goto S
T:
	al = l
	goto U
V:
	R = E&16777215 | an<<24
	goto W
X:
	ap = o
	goto Y
A:
	at = G & 4088
	goto B
C:
	au = G & 64512
	goto D
E:
	aw = H & 4088
	goto F
G:
	ax = H & 64512
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c+160))) = aC
	*(*int64)(unsafe.Add(a, uint32(c+152))) = aC
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aB & -257
	m.StepsLeft = b
	return
}
func Fn25246(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, x, b, y, z, A, B, C, j, D, E, F, G, k, d, H int32
	var I, l, g, J, K, L, N, O, P, n, Q, o, R, S, T, U int32
	var p, q, V, W, X, Y, r, e, Z, aa, s, h, ab, ac, ad, ae int32
	var af, ag int32
	var t, f, u, v, w float64
	i = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	if i < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	m.StepsLeft = c - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = B
	j = b + 8
	t = base.F64_convert_i32_s(int32(86400000))
	f = base.F64_floor(base.F64_div(l1, t))
	if j != 0 {
		goto f
	}
g:
	if base.F64_gt(f, float64(2.147483647e+09))|base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn23941(m, base.I32_trunc_sat_f64_s(f), b+24, b+20, b+16, b+12, b+28, l6)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d&3 != 0 {
		g = i
		goto d
	}
	H = base.I32_rem_s(d, int32(100))
	if H != 0 {
		g = 12
		goto d
	}
	I = base.I32_rem_s(d, int32(400))
	if I != 0 {
		goto i
	}
	l = 12
j:
	g = l
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(k+57566352+g))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, d, k, G, F&255, E, J, l6)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = N - P
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < Q {
		goto a
	}
	if 0 < n {
		goto k
	}
	switch l3&3 - 1 {
	case 0:
		goto a
	default:
	case 2:
		goto c
	}
	if l3&12 != 4 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	m.StepsLeft = c - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	u = base.F64_sub(l1, base.F64_convert_i32_s(T))
	p = b + 8
	v = base.F64_convert_i32_s(int32(86400000))
	w = base.F64_floor(base.F64_div(u, v))
	if p != 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	Fn23941(m, base.I32_trunc_sat_f64_s(w), b+24, b+20, b+16, b+12, b+28, l6)
	a = m.M
	c = m.StepsLeft
	q = 0
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if q < V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e&3 != 0 {
		h = q
		goto e
	}
	Z = base.I32_rem_s(e, int32(100))
	if Z != 0 {
		h = 12
		goto e
	}
	aa = base.I32_rem_s(e, int32(400))
	if aa != 0 {
		goto n
	}
	s = 12
o:
	h = s
e:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(r+57566352+h))))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	m.StepsLeft = c - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, e, r, Y, X&255, W, ab, l6)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae - ag
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l1), base.F64_mul(f, t)))
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
i:
	l = 0
	goto j
k:
	switch l2&3 - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto a
	}
	o = 12
	if l2&o != o {
		goto c
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(u), base.F64_mul(w, v)))
	goto m
n:
	s = 0
	goto o
}
func Fn25269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, k, C, D, l, E, F, p, G, H, f, I, g, q, i, J int32
	var h, r, s, j, K, t, u, v, c, d, e, w, x, n, o, L int32
	var N, y, z, A, O, P int32
	_, _ = L, O
	B = m.G0
	k = B + -64
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C <= 0 {
		goto d
	}
e:
	m.G0 = k - -64
	m.StepsLeft = b
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	l = Fn23013(m, k, D, -1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	p = Fn22786(m, F, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
b:
	m.StepsLeft = b - 1
	O = Fn23021(m, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	m.StepsLeft = b - 1
	f = Fn22786(m, H, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if 67108863 < uint32(g) {
		goto h
	}
	q = g<<6 | 4
i:
	m.StepsLeft = b - 1
	i = Fn21882(m, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	h = i + 4
	if g == 0 {
		goto j
	}
	r = 7
	if f&r != r {
		goto k
	}
	v = h
l:
	if 7 <= uint32(f&67108863) {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if f <= 0 {
		goto b
	}
	x = f + 1
	n = p
	o = i + 68
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	L = Fn23027(m, o, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = -64
	z = 1
	A = x - z
	if uint32(z) < uint32(A) {
		x = A
		n = n - y
		o = o - y
		goto n
	}
	goto b
h:
	q = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto b
k:
	s = (f + 1) & 7
	j = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(j+4))) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(j))) = 25677816
	t = j - -64
	u = s - 1
	if u != 0 {
		s = u
		j = t
		goto o
	}
	v = t
	goto l
m:
	c = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(d)
	e = 25677816
	*(*int32)(unsafe.Add(a, uint32(c+448))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	w = c + 512
	if w != h+g<<6 {
		c = w
		goto p
	}
	goto c
	goto c
}
func Fn25413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, W, X, Y, u, Z, v, aa, w, h, ab, i, x, y, ac int32
	var z, ad, ae, A, af, B, ag, C, ah, D, j, ai, k, E, F, aj int32
	var G, ak, al, H, am, I, an, ao, ap, aq, ar, e, l, f, J, as int32
	var g, K, at, L, n, au, o, N, O, av, P, aw, ax, Q, ay, p int32
	var R, q, r, s, S, T, U, V, d int32
	c = 0
	t = 320
	W = *(*int32)(unsafe.Add(a, uint32(l1+t)+32))
	X = *(*int32)(unsafe.Add(a, uint32(l0+t)+32))
	m.StepsLeft = b - 1
	Y = Fn26279(m, W, X)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(Y == c) == 0 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+540)))
	if u&1 != 0 {
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+540)))
	if v&1 != 0 {
		d = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	w = base.I32_extend16_s(u)
	if w < 0 {
		goto e
	}
	h = w >> 5
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	i = base.I32_extend16_s(v)
	if i < 0 {
		goto g
	}
	x = i >> 5
h:
	if h != x {
		d = c
		goto a
	}
	y = l0 + 536
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+552))
	if i&2 != 0 {
		goto i
	}
	z = ac
j:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if ae&2 != 0 {
		goto k
	}
	A = ad
l:
	m.StepsLeft = b - 1
	af = Fn26273(m, A, z, h<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(af == 0) == 0 {
		d = c
		goto a
	}
m:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1028)))
	if B&1 != 0 {
		goto n
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1028)))
	if C&1 != 0 {
		d = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	D = base.I32_extend16_s(B)
	if D < 0 {
		goto o
	}
	j = D >> 5
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+1032))
	k = base.I32_extend16_s(C)
	if k < 0 {
		goto q
	}
	E = k >> 5
r:
	if j != E {
		d = c
		goto a
	}
	F = l0 + 1024
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+1040))
	if k&2 != 0 {
		goto s
	}
	G = aj
t:
	ak = *(*int32)(unsafe.Add(a, uint32(F)+16))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if al&2 != 0 {
		goto u
	}
	H = ak
v:
	m.StepsLeft = b - 1
	am = Fn26273(m, H, G, j<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(am == 0) == 0 {
		d = c
		goto a
	}
w:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+528))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, I, an)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto x
	}
	if aq == 0 {
		d = c
		goto a
	}
	e = c
	l = c
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l0 + e
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f+604))))
	if J&1 != 0 {
		goto z
	}
	g = l1 + e
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+604))))
	if K&1 != 0 {
		d = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+608)))
	L = base.I32_extend16_s(J)
	if L < 0 {
		goto A
	}
	n = L >> 5
B:
	au = *(*int32)(unsafe.Add(a, uint32(g+608)))
	o = base.I32_extend16_s(K)
	if o < 0 {
		goto C
	}
	N = o >> 5
D:
	if n != N {
		d = c
		goto a
	}
	O = f + 600
	av = *(*int32)(unsafe.Add(a, uint32(g+616)))
	if o&2 != 0 {
		goto E
	}
	P = av
F:
	aw = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if ax&2 != 0 {
		goto G
	}
	Q = aw
H:
	m.StepsLeft = b - 1
	ay = Fn26273(m, Q, P, n<<1)
	a = m.M
	b = m.StepsLeft
	p = base.B2i32(base.B2i32(ay == 0) != 0)
I:
	if p != 0 {
		goto J
	}
b:
	if p == 0 {
		d = c
		goto a
	}
	R = 984
	q = l0 + R
	r = l1 + R
	s = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = base.B2i32(S == T)
	if 8 < uint32(s) {
		d = U
		goto a
	}
	V = 4
	if T == S {
		q = q + V
		r = r + V
		s = s + 1
		goto K
	}
	d = U
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 0
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+540)))
	if Z&1 != 0 {
		goto m
	}
	m.StepsLeft = b
	return 0
e:
	h = aa
	goto f
g:
	x = ab
	goto h
i:
	z = l1 + 542
	goto j
k:
	A = l0 + 542
	goto l
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1028)))
	if ag&1 != 0 {
		goto w
	}
	m.StepsLeft = b
	return 0
o:
	j = ah
	goto p
q:
	E = ai
	goto r
s:
	G = l1 + 1030
	goto t
u:
	H = l0 + 1030
	goto v
x:
	m.StepsLeft = b
	return 0
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e+604))))
	p = as & 1
	goto I
A:
	n = at
	goto B
C:
	N = au
	goto D
E:
	P = g + 606
	goto F
G:
	Q = f + 606
	goto H
J:
	if uint32(l) < 5 {
		e = e - -64
		l = l + 1
		goto y
	}
	goto b
	goto b
}
func Fn25431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, l, K, L, N, n, O, o, p, q, f, P, r int32
	var e, Q, s, R, S, t, T, j, u, U, h, V, g, v, W, X int32
	var Y, Z, i, w, aa, ab, ac, ad, x, ae, y, z, af, ag, ah, ai int32
	var A, B, k, aj, ak, d, al, am, an, C, ao, ap, aq, ar, as, at int32
	var D, au, E, F, av, aw, ax, ay, az int32
	var G int64
	_, _ = J, av
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = *(*int32)(unsafe.Add(a, _consts[101]))
	if I == 2 {
		goto c
	}
	J = 75680584
	l = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if K == l {
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, _consts[101]))
	if N == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	if O != 1 {
		o = l
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn23004(m, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak <= 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return l2
c:
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	if B <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto b
m:
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn22872(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[104])) = 16727
	*(*int32)(unsafe.Add(a, _consts[105])) = 16558
	p = 0
	q = c + 12
	m.StepsLeft = b - 1
	f = Fn25383(m, 1, p, p, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r <= 0 {
		goto n
	}
	z = r
o:
	if f == 0 {
		A = z
		goto p
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ai
p:
	*(*int32)(unsafe.Add(a, _consts[103])) = A
	*(*int32)(unsafe.Add(a, _consts[101])) = 2
	goto b
g:
	m.StepsLeft = b - 1
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(L)
	goto h
d:
	goto m
i:
	n = 1
	*(*int32)(unsafe.Add(a, _consts[101])) = n
	o = n
	goto d
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	e = Fn21882(m, 32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		y = 7
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
		*(*int32)(unsafe.Add(a, _consts[106])) = 0
		z = y
		goto o
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e))) = 57608972
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(s)
	*(*int32)(unsafe.Add(a, _consts[106])) = e
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	m.StepsLeft = b - 1
	t = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	j = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	u = Fn25390(m, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = 0
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	m.StepsLeft = b - 1
	v = Fn26025(m, j, g+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		i = h
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < X {
		i = h
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn26036(m, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = Y
f:
	m.G0 = g + 16
	w = 0
	if base.B2i32(u == h)|base.B2i32(i == w) == w {
		goto r
	}
s:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	m.StepsLeft = b - 1
	x = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if x != 0 {
		j = x
		goto q
	}
	goto e
r:
	aa = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	Fn25513(m, aa, i, u, c+12)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if as&1 != 0 {
		goto u
	}
v:
	D = 0
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if E < D {
		goto w
	}
	F = E >> 5
x:
	m.StepsLeft = b - 1
	av = Fn23018(m, l2, D, F, ar, 0, -1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C + k
	goto l
j:
	m.StepsLeft = b - 1
	d = Fn21882(m, 12)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if d != 0 {
		goto y
	}
z:
	am = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	Fn25516(m, am, l0, k, d, c+12)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < C {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto k
y:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 57608040
	goto z
u:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(at)
	goto v
w:
	F = au
	goto x
}
func Fn25655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, x, c, y, k, z, l, A, f, B, n, C, o, D, E int32
	var F, G, H, I, J, p, K, L, N, O, d, P, g, h, Q, q int32
	var R, r, s, S, i, T, U, t, u, V, W, X, Y, Z, aa, v int32
	var ab, ac, w, ad, ae int32
	_, _ = E, Y
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch e {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	if e < 3 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if g < 0 {
		goto h
	}
	h = g >> 5
i:
	if d == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d + 1
	if uint32(d) < uint32(h) {
		goto j
	}
	r = 65535
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac+w>>5<<1))))
	ae = *(*int32)(unsafe.Add(a, uint32(ab+ad<<4+w&31<<2)))
	m.StepsLeft = b
	return ae
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 0
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if I == J {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	K = *(*int32)(unsafe.Add(a, uint32(p)+44))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = O + 1
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	x = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	c = m.T0[x].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if 0 <= c {
		goto l
	}
m:
	m.StepsLeft = b
	return 192
b:
	m.StepsLeft = b
	return 0
l:
	if uint32(c) < 192 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>5))+uint32(_consts[107]))))
	if k == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[108])))
	if int32(uint32(z)>>(uint(c)%32))&1 == 0 {
		goto a
	}
	if c&2096897 != 3841 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	D = *(*int32)(unsafe.Add(a, uint32(o)+48))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn25656(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto m
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	A = *(*int32)(unsafe.Add(a, uint32(l)+40))
	m.StepsLeft = b - 1
	f = m.T0[A].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if f < 768 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>5))+uint32(_consts[109]))))
	if n == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[110])))
	if int32(uint32(C)>>(uint(f)%32))&1 == 0 {
		goto a
	}
	goto o
d:
	switch e - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = aa
	goto e
h:
	h = P
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if g&2 != 0 {
		goto s
	}
	q = Q
t:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+q))))
	r = R
	goto k
s:
	q = l0 + 406
	goto t
q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	X = *(*int32)(unsafe.Add(a, uint32(u)+28))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, u, V-W, 1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto r
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	S = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	i = m.T0[S].(func(*base.Module, int32, int32) int32)(m, s, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = i
	U = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if i != U {
		goto u
	}
	t = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = t
	goto c
u:
	t = 2
	goto v
}
func Fn25990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, k, s, t, u, O, P, Q, R, f, e, v, w, x, y int32
	var i, S, T, z, d, A, U, V, l, W, X, Y, Z, aa, n, B int32
	var C, ab, ac, ad, ae, D, af, ag, ah, ai, aj, E, ak, F, al, G int32
	var o, am, p, H, I, an, J, ao, ap, K, aq, ar, as, at, au, L int32
	var q, g, h, r, j, av, aw, ax, ay, az, aA int32
	_, _, _, _ = S, ah, ax, az
	N = m.G0
	c = N - 144
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k < s {
		goto e
	}
f:
	m.G0 = c + 144
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(t)
	u = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = k
	e = s
	v = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if w&1 != 0 {
		goto h
	}
	x = w & 30
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(x)
	y = f
	i = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	S = Fn23032(m, c+76, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if uint32(i) < 65536 {
		goto k
	}
	z = 2
l:
	d = z + y
	if e <= d {
		n = i
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+40))
	m.StepsLeft = b - 1
	l = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, A, l)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		y = d
		i = l
		goto j
	}
	n = l
m:
	B = 0
	if base.B2i32(l3 == B)|base.B2i32(d != e) == B {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, c+76, c+12, c+140)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if 0 < aj {
		goto p
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if E&1 != 0 {
		goto q
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if F&1 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	G = base.I32_extend16_s(E)
	if G < 0 {
		goto r
	}
	o = G >> 5
s:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = base.I32_extend16_s(F)
	if p < 0 {
		goto t
	}
	H = p >> 5
u:
	if o != H {
		goto b
	}
	I = c + 76
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p&2 != 0 {
		goto v
	}
	J = an
w:
	ao = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if ap&2 != 0 {
		goto x
	}
	K = ao
y:
	m.StepsLeft = b - 1
	aq = Fn26273(m, K, J, o<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aq == 0) == 0 {
		goto b
	}
	g = e
	h = d
c:
	if h < g {
		f = h
		e = g
		v = n
		goto g
	}
	r = h
	j = g
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	av = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = j
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aw + (j - av)
	m.StepsLeft = b - 1
	ax = Fn23021(m, c+12)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn23021(m, c+76)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	x = 2
	goto i
k:
	z = 1
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, C, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		r = f
		j = e
		goto d
	}
	goto o
p:
	r = d
	j = e
	goto d
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32, int32, int32))(m, l1, f, d, c+12)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if L < 0 {
		goto z
	}
	q = L >> 5
A:
	g = q + (f + e - d)
	h = q + f
	goto c
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak&1 == 0 {
		goto b
	}
	g = e
	h = d
	goto c
r:
	o = al
	goto s
t:
	H = am
	goto u
v:
	J = c + 18
	goto w
x:
	K = c + 82
	goto y
z:
	q = au
	goto A
}
func Fn26044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, n, o, e, f, A, B, p, q, r, s, C, D, E, F int32
	var t, l, u, G, H, I, J, v, w, K, L, N, i, O, P, Q int32
	var x, R, y, S, z, T, U, V, W, X, d int32
	var j, k, g int64
	h = m.G0
	b = h + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n-8)))
	e = l0 + o
	f = *(*int32)(unsafe.Add(a, uint32(n-4)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A == B {
		goto e
	}
	if l3 < 0 {
		goto c
	}
	l = l0 - l3
	if l < e {
		goto c
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = k
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, f, h+-60, e, e, 1, u)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		d = l
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+51)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32))(m, f, h+-60, e, w, v)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	i = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch O {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = i
	}
a:
	m.G0 = b - -64
	m.StepsLeft = c
	return d
e:
	p = 0
	if p <= l3 {
		goto h
	}
	if l3 == -2 {
		d = p
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = j
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, h+-60, e, e, 1, s)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 1 {
		goto i
	}
	t = 0
j:
	d = t
	goto a
h:
	q = 0
	if o == q-l3 {
		goto k
	}
	r = q
l:
	d = r
	goto a
k:
	r = e
	goto l
b:
	m.StepsLeft = c
	return 0
i:
	t = e
	goto j
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 1 {
		goto m
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = X
	goto a
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q == 1 {
		goto n
	}
	x = 0
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 1 {
		goto p
	}
	y = 0
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 1 {
		goto r
	}
	z = 0
s:
	d = z
	goto a
n:
	x = P
	goto o
p:
	y = x
	goto q
r:
	z = y
	goto s
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if U != 0 {
		d = i
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 1 {
		d = i
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W != 1 {
		d = i
		goto a
	}
	goto d
	goto d
}
func Fn26051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ab, ac, s, t, j, u, v, k, l, n, g, w, o, p, ad int32
	var ae, af, x, y, ag, z, A, ah, ai, aj, ak, al, am, B, q, C int32
	var D, E, an, ao, F, G, H, ap, aq, ar, I, J, K, L, h, N int32
	var O, c, d, as, at, au, av, aw, r, P, Q, ax, ay, R, S, T int32
	var az, aA, aB, U, V, W, X, Y, Z, e, f, aa, aC, aD int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto i
	}
	if l0 == i {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(j == 0)|base.B2i32(j != u) != 0 {
		o = j
		p = u
		goto d
	}
	v = 1
	k = s + v
	l = t + v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == 0 {
		o = g
		p = n
		goto d
	}
	w = 1
	if g == n {
		k = k + w
		l = l + w
		goto j
	}
	o = g
	p = n
d:
	if o-p != 0 {
		goto e
	}
c:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != ae {
		goto a
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(af)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x == 0 {
		goto k
	}
	if x == l2 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ai + 1
f:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(aj)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(am)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = q >> 8
	D = l0 + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if q&1 != 0 {
		goto m
	}
	F = C
n:
	G = 2
	if q&G != 0 {
		goto o
	}
	H = G
p:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, E, l1, l2, F+l3, H, l5)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto g
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	J = al | I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	L = ak | K
	if uint32(B) < 2 {
		e = J
		f = L
		goto b
	}
	h = l0 + 24
	N = K
	O = I
	c = J
	d = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if as != 0 {
		e = c
		f = d
		goto b
	}
	if O&1 != 0 {
		goto r
	}
	if N&1 == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if av&1 == 0 {
		e = c
		f = d
		goto b
	}
h:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(aw)
	r = *(*int32)(unsafe.Add(a, uint32(h+4)))
	P = r >> 8
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if r&1 != 0 {
		goto s
	}
	R = P
t:
	S = 2
	if r&S != 0 {
		goto u
	}
	T = S
v:
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, Q, l1, l2, R+l3, T, l5)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	V = 1
	W = (U | d) & V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	Y = (X | c) & V
	Z = h + 8
	if uint32(Z) < uint32(D+B<<3) {
		h = Z
		N = U
		O = X
		c = Y
		d = W
		goto q
	}
	e = Y
	f = W
b:
	aa = 1
	aC = f & aa
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(aC)
	aD = e & aa
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(aD)
	goto a
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab == ac {
		goto c
	}
	goto e
k:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != y {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ag == 1 {
		goto f
	}
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if z == 2 {
		goto w
	}
	A = z
x:
	if A != 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ah == 1 {
		goto f
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	A = l4
	goto x
m:
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+C)))
	F = ao
	goto n
o:
	H = l4
	goto p
g:
	m.StepsLeft = b
	return
r:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if at == 1 {
		e = c
		f = d
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if au&2 != 0 {
		goto h
	}
	e = c
	f = d
	goto b
s:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+P)))
	R = ay
	goto t
u:
	T = l4
	goto v
}
func Fn26062(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b int32
	a = 1
	if uint32(l1) <= uint32(a) {
		b = a
	} else {
		b = l1
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l0
	{
		m.ExcTag = uint32(int32(0))
		m.ExcVals[0] = uint64(uint32(l0 + 8))
		m.ExcPending = 1
	}
	return
}
func Fn26197(m *base.Module, l0 float64) float64 {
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
	H = *(*float64)(unsafe.Add(a, _consts[122]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[127]))
	O = *(*float64)(unsafe.Add(a, _consts[128]))
	P = *(*float64)(unsafe.Add(a, _consts[129]))
	Q = *(*float64)(unsafe.Add(a, _consts[130]))
	R = *(*float64)(unsafe.Add(a, _consts[131]))
	S = *(*float64)(unsafe.Add(a, _consts[132]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[111]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[112]))
	y = *(*float64)(unsafe.Add(a, _consts[113]))
	z = *(*float64)(unsafe.Add(a, _consts[114]))
	A = *(*float64)(unsafe.Add(a, _consts[115]))
	B = *(*float64)(unsafe.Add(a, _consts[116]))
	C = *(*float64)(unsafe.Add(a, _consts[117]))
	D = *(*float64)(unsafe.Add(a, _consts[118]))
	E = *(*float64)(unsafe.Add(a, _consts[119]))
	F = *(*float64)(unsafe.Add(a, _consts[120]))
	G = *(*float64)(unsafe.Add(a, _consts[121]))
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
