package p74

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p68"
	"unsafe"
)

func Fn592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, r, aV, c, aW, aX, s, Z, t, aa, u, aY, aZ, ab, a0, a1 int32
	var j, k, ac, ad, ae, a2, af, v, l, a3, a4, ag, a5, ah, ai, aj int32
	var ak, f, a6, a7, a8, a9, al, ba, am, an, w, ao, n, x, ap, aq int32
	var bb, y, bc, bd, o, ar, z, as, at, be, A, B, C, bf, bg, bh int32
	var au, bi, av, aw, D, E, g, F, bj, bk, bl, G, bm, H, bn, I int32
	var bo, bp, bq, h, ax, br, ay, az, J, K, bs, bt, bu, aA, bv, aB int32
	var aC, aD, bw, L, bx, N, by, O, bz, bA, bB, i, aE, bC, aF, P int32
	var Q, R, bD, bE, bF, aG, bG, aH, aI, aJ, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, d, bP, aK, bQ, bR, S, T, bS, aL, U, aM, p, q, bT int32
	var aN, bU, bV, aO, V, aP, W, X, bW, aQ, bX, aR, bY, bZ, e, b0 int32
	var aS, b1, b2, b3, b4, b5, aT, b6, aU, b7 int32
	var b8 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aW, aY, a3, a7, bg, bo, bt, bz, bE, bP, bQ, b4
	m.StepsLeft = b - 1
	Y = Fn11618(m, 8580975, 27)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto i
	}
	r = 0
j:
	aV = m.G0
	c = aV - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aW = Fn11965(m, c+8, 128, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = Z + 9
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(t) < uint32(aa) {
		j = s
		k = t
		ac = Z
		ad = aa
		goto l
	}
	u = t
m:
	m.StepsLeft = b - 1
	aY = Fn11965(m, c+8, u, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ab
	k = u
	ac = a0
	ad = a1
l:
	ae = j + ac
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(ae)+24)) = uint8(a2)
	b8 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(af)+12))
	l = v + k
	if uint32(ad) <= uint32(l) {
		goto n
	}
	ah = j
	ai = k
o:
	if v != 0 {
		goto p
	}
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = l
	f = l + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(a6) <= uint32(f) {
		goto r
	}
	al = ak
s:
	ba = 58
	*(*uint8)(unsafe.Add(a, uint32(al+f+15))) = uint8(ba)
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = f
	an = c + 47
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w < 0 {
		goto t
	}
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bd)
	o = w
	ar = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = ar - 1
	as = 10
	at = base.I32_div_u_s(o, as)
	be = o - at*as | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(be)
	if 9 < uint32(o) {
		o = at
		ar = z
		goto u
	}
	A = z
v:
	B = an - A
	C = B + f
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bf) <= uint32(C) {
		goto w
	}
	av = f
	aw = am
x:
	if B != 0 {
		goto y
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	if r != 0 {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(D+bN)+16)) = uint8(bO)
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 48
	bP = 75658436
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK == 0 {
		goto B
	}
	S = aK
C:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = *(*int32)(unsafe.Add(a, uint32(T+(bS|S)<<2)))
	if aL == -1 {
		goto e
	}
	U = aL + T
	aM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aM == d {
		W = U
		goto f
	}
	p = U
	q = aM
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(bT != S) != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aN != bU {
		goto g
	}
	m.StepsLeft = b - 1
	bV = Fn26273(m, q+16, d+16, aN)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		W = p
		goto f
	}
g:
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aO == -1 {
		goto e
	}
	V = aO + T
	aP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aP != d {
		p = V
		q = aP
		goto D
	}
	W = V
f:
	X = W
E:
	if X != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	e = Fn9603(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aS = 0
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	b4 = Fn11728(m, d+16, b2, e, b3)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aT&64 != 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto h
	}
	if aT&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
h:
	m.StepsLeft = b
	return e
i:
	r = Y + 16
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	u = 9
	goto m
n:
	m.StepsLeft = b - 1
	a3 = Fn11965(m, c+8, l, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	ai = a5
	goto o
p:
	aj = 16
	base.MemoryCopy(m, ah+ai+aj, af+aj, v)
	goto q
r:
	m.StepsLeft = b - 1
	a7 = Fn11965(m, c+8, f, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = a9
	goto s
t:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ao)
	n = ao - w
	x = c + 46
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 10
	aq = base.I32_div_u_s(n, ap)
	bb = n - aq*ap | 48
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bb)
	y = x - 1
	if 9 < uint32(n) {
		n = aq
		x = y
		goto H
	}
	bc = 45
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bc)
	A = y
	goto v
w:
	m.StepsLeft = b - 1
	bg = Fn11965(m, c+8, C, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = bi
	aw = au
	goto x
y:
	base.MemoryCopy(m, av+aw+16, A, B)
	goto z
A:
	E = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if g != 97 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn620(m, c+8, bK, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	E = E + 1
	goto I
J:
	if g != 105 {
		goto K
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bl == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(H) < uint32(bn) {
		h = H
		ax = G
		goto M
	}
	I = H
N:
	m.StepsLeft = b - 1
	bo = Fn11965(m, c+8, I, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = I
	ax = bq
M:
	br = 58
	*(*uint8)(unsafe.Add(a, uint32(h+ax+15))) = uint8(br)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = h
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, uint32(az)+12))
	K = J + h
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bs) <= uint32(K) {
		goto O
	}
	aB = h
	aC = ay
P:
	if J != 0 {
		goto Q
	}
R:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = K
	goto b
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn620(m, c+8, 0, bI)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
T:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto U
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bx + 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(N) < uint32(by) {
		i = N
		aE = L
		goto V
	}
	O = N
W:
	m.StepsLeft = b - 1
	bz = Fn11965(m, c+8, O, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
	aE = bB
V:
	bC = 58
	*(*uint8)(unsafe.Add(a, uint32(i+aE+15))) = uint8(bC)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = i
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = Q + i
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bD) <= uint32(R) {
		goto X
	}
	aH = i
	aI = aF
Y:
	if Q != 0 {
		goto Z
	}
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = R
	goto b
K:
	if g == 112 {
		goto S
	}
	if g == 117 {
		goto T
	}
	if g != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(F+bj)+16)) = uint8(bk)
	goto d
L:
	I = 1
	goto N
O:
	m.StepsLeft = b - 1
	bt = Fn11965(m, c+8, K, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bv
	aC = aA
	goto P
Q:
	aD = 16
	base.MemoryCopy(m, aB+aC+aD, az+aD, J)
	goto R
U:
	O = 1
	goto W
X:
	m.StepsLeft = b - 1
	bE = Fn11965(m, c+8, R, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = bG
	aI = aG
	goto Y
Z:
	aJ = 16
	base.MemoryCopy(m, aH+aI+aJ, P+aJ, Q)
	goto aa
B:
	m.StepsLeft = b - 1
	bQ = Fn11996(m, d)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = bR
	goto C
e:
	X = 0
	goto E
F:
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ&64 != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = bX - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto c
	}
	if aQ&128 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	m.StepsLeft = b
	return bZ
ab:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
G:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return e
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, n, F, G, H, I, J, K, t, L, u, N, O int32
	var P, d, v, Q, w, R, S, T, e, U, V, W, X, j, Y, g int32
	var Z, aa, ab, ac, ad, h, f, x, ae, y, af, ag, k, ah, i, ai int32
	var aj, ak, al, am, l, an, z, ao, A, ap, aq, ar, o, as, p, at int32
	var q, au, av, r, aw, ax, ay, az, s int32
	var B, aA, aB int64
	_ = ay
	C = m.G0
	c = C - 32
	m.G0 = c
	m.StepsLeft = b - 1
	D = Fn604(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		goto e
	}
	n = c + 16
	B = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn605(m, n, B)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn653(m, l1, B, 0, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if K == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12035(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+128)))
	if P != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
n:
	s = -1
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return s
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+128)))
	if aw == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ay = Fn11485(m, ax, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = 0
	goto g
i:
	r = 6
	goto h
m:
	m.StepsLeft = b - 1
	Fn9678(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto n
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	if v&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	T = Fn11433(m, S, 8602586, 17)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	j = Fn11433(m, X, 8548349, 6)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	h = ad
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ae - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto d
	}
	if x&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn9526(m, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	k = Fn11433(m, ag, 8603609, 7)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	l = am
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = l
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if an == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ao - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12035(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar == 22 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if at&64 != 0 {
		goto i
	}
	q = p
w:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	r = 262
	goto h
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	I = Fn660(m, n)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto p
	}
	goto l
q:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
r:
	m.StepsLeft = b - 1
	e = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(V)
	aA = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	W = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(W)
	h = e
	goto c
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Y == 6 {
		goto x
	}
	m.StepsLeft = b - 1
	ab = Fn11869(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = ab
	goto c
x:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Z&64 != 0 {
		h = g
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
	h = g
	goto c
t:
	m.StepsLeft = b - 1
	Fn26300(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ah == 6 {
		goto y
	}
	m.StepsLeft = b - 1
	ak = Fn11869(m, k)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = ak
	goto f
y:
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ai&64 != 0 {
		l = i
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	l = i
	goto f
v:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if as&64 == 0 {
		q = o
		goto w
	}
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	s = 0
	goto g
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, D, g, h, ar, E, as, d, at, F, i, au, x, G, H int32
	var av, I, y, s, J, j, k, aw, K, L, N, ax, ay, az, aA, O int32
	var aB, P, aC, aD, t, z, aE, Q, aF, R, aG, aH, aI, S, aJ, T int32
	var aK, U, aL, aM, u, aN, V, l, n, aO, W, aP, v, e, aQ, o int32
	var aR, X, Y, aS, aT, Z, aU, aV, A, p, w, aa, ab, f, q, aW int32
	var ac, ad, aX, ae, B, aY, af, aZ, ag, a0, ah, a1, a2, a3, a4, a5 int32
	var ai, a6, aj, a7, a8, ak, al, C, r, a9, am, ba, an, bb, bc, bd int32
	var be, ao, bf, ap, bg, bh, bi int32
	_, _ = ay, a3
	aq = m.G0
	c = aq - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	g = Fn26286(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn9574(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if g != 0 {
		goto j
	}
k:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn9582(m, l4, 16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = l1&-8 + 24
	m.StepsLeft = b - 1
	i = Fn9574(m, F)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	G = i + 16
	H = base.B2i32(l1 == x)
	if H == x {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+G))) = uint8(av)
	I = 4
	y = l5 + I
	s = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != l4<<(uint(I)%32)-16 {
		goto o
	}
	m.StepsLeft = b - 1
	ay = Fn10206(m, l2, c+32, c, l4, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aA == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aB - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn12035(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	t = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l4<<4 != t {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 7 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	l = Fn26286(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn9574(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	W = n + 16
	if l != 0 {
		goto s
	}
t:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l+W))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	v = aN + 1
	m.StepsLeft = b - 1
	e = Fn9582(m, v, 16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn9574(m, F)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l1
	X = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	Y = o + 16
	if H == X {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+Y))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Z = 1
	aU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	A = aV
	p = aU
	w = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto x
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aZ == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12035(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	a3 = Fn10206(m, l3, c+16, c, v, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if a5 == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12035(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	ak = 0
	if ak < v {
		goto y
	}
	al = ak
z:
	C = al
	r = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if be == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bf - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12035(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn1107(m, l0, l1, l3, l7)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return base.B2i32(S == 7)
a:
	m.StepsLeft = b
	return 0
j:
	base.MemoryCopy(m, E, D, g)
	goto k
l:
	base.MemoryCopy(m, G, l0, l1)
	goto m
o:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	j = Fn26286(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn9574(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	K = k + 16
	if j != 0 {
		goto C
	}
D:
	L = d + s
	*(*int32)(unsafe.Add(a, uint32(L+24))) = 262
	N = 16
	*(*int32)(unsafe.Add(a, uint32(L+N))) = k
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(j+K))) = uint8(ax)
	y = y + 4
	s = s + N
	goto n
C:
	base.MemoryCopy(m, K, J, j)
	goto D
q:
	z = t + d
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if aE == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aF - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn12035(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	t = t + 16
	goto p
r:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aJ == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12035(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
s:
	base.MemoryCopy(m, W, V, l)
	goto t
u:
	base.MemoryCopy(m, Y, l0, l1)
	goto v
x:
	aa = p + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ab != 0 {
		goto E
	}
	af = w
F:
	A = A - 1
	p = p + (aT<<(uint(Z)%32)&8 ^ 24)
	w = af
	goto w
E:
	f = e + w<<4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if ab != 10 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ae&65280 == 0 {
		goto h
	}
	B = ad
H:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
h:
	af = w + 1
	goto F
G:
	aW = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if ac&65280 != 0 {
		B = q
		goto H
	}
	goto h
y:
	al = v
	goto z
B:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if a9 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	an = ba - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn12035(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
i:
	C = C - 1
	r = r + 16
	goto A
}
func Fn1503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bu, c, v, au, bv, w, bw, bx, av, aw, by, ax, x, bz, ay int32
	var az, bA, bB, aA, aB, aC, aD, l, n, o, p, aE, bC, bD, h, q int32
	var bE, bF, y, bG, bH, bI, bJ, bK, i, aF, z, bL, bM, d, aG, aH int32
	var bN, e, bO, j, aI, aJ, aK, A, B, C, D, bP, bQ, aL, aM, E int32
	var bR, bS, F, aN, aO, G, H, I, J, bT, bU, aP, aQ, K, bV, aR int32
	var aS, aT, L, N, O, P, bW, bX, aU, aV, Q, bY, aW, aX, aY, bZ int32
	var aZ, a0, a1, b0, b1, R, S, a2, a3, b2, a4, b3, a5, b4, r, s int32
	var b5, b6, b7, b8, b9, a6, ca, a7, a8, a9, T, U, V, W, cb, cc int32
	var ba, bb, X, bc, cd, ce, Y, bd, be, Z, aa, ab, ac, cf, cg, bf int32
	var bg, ad, ch, ae, bh, bi, af, ag, ah, ai, ci, cj, bj, bk, aj, ck int32
	var cl, cm, bl, t, bm, ak, al, am, an, cn, co, bn, bo, ao, cp, cq int32
	var cr, cs, bp, ap, aq, ar, as, ct, cu, bq, br, at, cv, cw, cx, cy int32
	var cz, cA, bs, cB, cC, cD, cE, f, cF, cG, cH, bt, u, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, k int32
	var cR float64
	_ = cG
	g = 0
	bu = m.G0
	c = bu - 96
	m.G0 = c
	base.MemoryFill(m, c+16, g, int32(72))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-4) <= 4294967292 {
		goto y
	}
	w = l0 + 48
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bw == 6 {
		goto z
	}
	av = 1
	m.StepsLeft = b - 1
	aw = Fn9631(m, w, av)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aw != 0 {
		ax = aw
		goto i
	}
	l = av
	n = 9
	o = w
	p = 4
e:
	aE = 0
	m.StepsLeft = b - 1
	Fn9614(m, n, l, aE, p, o)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	k = aE
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto A
	}
B:
	if h == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = bK
	aF = 0
	z = bJ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cy != 0 {
		goto E
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if cA != 1 {
		goto f
	}
	bs = 8854552
F:
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, bs, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
j:
	k = 0
	goto c
G:
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	h = bD
	goto d
y:
	au = 1
	m.StepsLeft = b - 1
	Fn9613(m, au, 3)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		l = 0
		n = au
		o = g
		p = g
		goto e
	}
a:
	m.StepsLeft = b
	return 0
i:
	if v == 1 {
		h = g
		goto d
	}
	x = l0 - -64
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch bz - 1 {
	case 0:
		goto H
	default:
	case 3, 4:
		ay = x
		goto k
	}
	az = 2
	m.StepsLeft = b - 1
	bA = Fn9642(m, x, c+12, az)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto l
	}
	l = az
	n = 9
	o = x
	p = 23
	goto e
z:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = bx
	goto i
l:
	aA = 3
	if v != aA {
		h = g
		goto d
	}
	aB = l0 + 80
	aC = 7
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aD == aC {
		goto G
	}
	if aD == 1 {
		h = g
		goto d
	}
	l = aA
	n = 9
	o = aB
	p = aC
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	goto l
H:
	ay = 0
	goto k
A:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch bE - 4 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	y = 0
	m.StepsLeft = b - 1
	Fn9113(m, y, 2, 8468655, y)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = y
	goto c
m:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bI)
	goto B
I:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bH
	goto m
J:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bF)
	cR = *(*float64)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = cR
	goto m
f:
	m.StepsLeft = b - 1
	f = Fn1405(m, l2, 8844028, 6)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cG = Fn1413(m, f, ax)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bt = c + 24
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if u == 1 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1505(m, f, 8849513, 5, 0, bt)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
L:
	m.StepsLeft = b - 1
	Fn1505(m, f, 8917046, 6, u, c+40)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1505(m, f, 8917039, 6, u, c+56)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cM == 1 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1491(m, f, c+72)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if cP == 1 {
		goto O
	}
n:
	if u == 0 {
		k = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 19
	k = f
	goto c
b:
	i = aG
	aF = d
	z = z - 1
	goto C
P:
	m.StepsLeft = b - 1
	cD = Fn11883(m, e)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(cD)
	goto b
Q:
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(cC)
	goto b
D:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bL&4 != 0 {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d = bM
	aG = i + 24
S:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aH == 0 {
		goto b
	}
	if aH == 10 {
		goto T
	}
	e = i
U:
	if d == 0 {
		goto V
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aW != 2 {
		R = aW
		goto o
	}
	aX = d + 16
	aY = 2
	m.StepsLeft = b - 1
	bZ = Fn11893(m, aX, aY, 8844369, aY)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto W
	}
	aZ = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 != aZ {
		R = a0
		goto o
	}
	a1 = 2
	m.StepsLeft = b - 1
	b0 = Fn11893(m, aX, a1, 8843621, a1)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		r = aZ
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = b1
o:
	S = 0
	if R != 4 {
		s = S
		goto h
	}
	a2 = d + 16
	a3 = 4
	m.StepsLeft = b - 1
	b2 = Fn11893(m, a2, a3, 8854594, a3)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto X
	}
	a4 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b3 != a4 {
		s = S
		goto h
	}
	a5 = 4
	m.StepsLeft = b - 1
	b4 = Fn11893(m, a2, a5, 8854589, a5)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		s = S
		goto h
	}
	r = a4
g:
	*(*int32)(unsafe.Add(a, uint32(c+92))) = r
	s = 1
h:
	if s != 0 {
		goto Y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a7 != 7 {
		Y = a7
		goto p
	}
	a8 = d + 16
	a9 = 8847645
	if a8 == a9 {
		goto Z
	}
	T = a8
	U = a9
	V = 7
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto ab
	}
	W = 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[8]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[8]))))
	if ba == bb {
		T = T + W
		U = U + W
		V = V - W
		goto aa
	}
	X = ba - bb
q:
	if X != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	bc = Fn11883(m, e)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(bc)
	if bc == 0 {
		goto b
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto b
R:
	d = aF
	aG = i + 16
	goto S
T:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	e = bN + 8
	goto U
p:
	if Y == 8 {
		goto ae
	}
	ae = Y
af:
	if ae == 3 {
		goto ag
	}
	bl = ae
ah:
	if bl != 6 {
		goto b
	}
	t = d + 16
	bm = 8917046
	if t == bm {
		goto ai
	}
	ak = t
	al = bm
	am = 6
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		goto ak
	}
	an = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[8]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[8]))))
	if bn == bo {
		ak = ak + an
		al = al + an
		am = am - an
		goto aj
	}
	ao = bn - bo
r:
	if ao == 0 {
		goto al
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cs != 6 {
		goto b
	}
	bp = 8917039
	if t == bp {
		goto am
	}
	ap = t
	aq = bp
	ar = 6
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto ao
	}
	as = 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[8]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[8]))))
	if bq == br {
		ap = ap + as
		aq = aq + as
		ar = ar - as
		goto an
	}
	at = bq - br
s:
	if at != 0 {
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	m.StepsLeft = b - 1
	cw = Fn1504(m, c+56, cv, 8917039, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto j
	}
	goto b
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = ce
	goto p
V:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bO != 6 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aI == 7 {
		goto ap
	}
	F = aI
aq:
	if F == 8 {
		goto ar
	}
	aR = F
as:
	if aR != 3 {
		goto b
	}
	aS = j + 16
	aT = 8843707
	if aS == aT {
		goto at
	}
	L = aS
	N = aT
	O = 3
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto av
	}
	P = 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[8]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[8]))))
	if aU == aV {
		L = L + P
		N = N + P
		O = O - P
		goto au
	}
	Q = aU - aV
t:
	if Q != 0 {
		goto b
	}
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+85)) = uint8(bY)
	goto b
ap:
	aJ = j + 16
	aK = 8847645
	if aJ == aK {
		goto aw
	}
	A = aJ
	B = aK
	C = 7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto ay
	}
	D = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[8]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[8]))))
	if aL == aM {
		A = A + D
		B = B + D
		C = C - D
		goto ax
	}
	E = aL - aM
u:
	if E == 0 {
		goto az
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = bS
	goto aq
aw:
	E = 0
	goto u
ay:
	E = 0
	goto u
az:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(bR)
	goto ad
ar:
	aN = j + 16
	aO = 8907644
	if aN == aO {
		goto aA
	}
	G = aN
	H = aO
	I = 8
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto aC
	}
	J = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[8]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[8]))))
	if aP == aQ {
		G = G + J
		H = H + J
		I = I - J
		goto aB
	}
	K = aP - aQ
v:
	if K == 0 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = bV
	goto as
aA:
	K = 0
	goto v
aC:
	K = 0
	goto v
at:
	Q = 0
	goto t
av:
	Q = 0
	goto t
W:
	r = 1
	goto g
X:
	r = 3
	goto g
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if b6 == 4 {
		goto aD
	}
	m.StepsLeft = b - 1
	b8 = Fn11856(m, e, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a6 = b8
aE:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6
	goto b
aD:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = b7
	goto aE
Z:
	X = 0
	goto q
ab:
	X = 0
	goto q
ae:
	bd = d + 16
	be = 8907644
	if bd == be {
		goto aF
	}
	Z = bd
	aa = be
	ab = 8
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto aH
	}
	ac = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[8]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[8]))))
	if bf == bg {
		Z = Z + ac
		aa = aa + ac
		ab = ab - ac
		goto aG
	}
	ad = bf - bg
w:
	if ad == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = ch
	goto af
aF:
	ad = 0
	goto w
aH:
	ad = 0
	goto w
ag:
	bh = d + 16
	bi = 8843707
	if bh == bi {
		goto aI
	}
	af = bh
	ag = bi
	ah = 3
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto aK
	}
	ai = 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[8]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[8]))))
	if bj == bk {
		af = af + ai
		ag = ag + ai
		ah = ah - ai
		goto aJ
	}
	aj = bj - bk
x:
	if aj == 0 {
		goto aL
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = cm
	goto ah
aI:
	aj = 0
	goto x
aK:
	aj = 0
	goto x
aL:
	m.StepsLeft = b - 1
	ck = Fn11883(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+85)) = uint8(ck)
	goto b
ai:
	ao = 0
	goto r
ak:
	ao = 0
	goto r
al:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	m.StepsLeft = b - 1
	cq = Fn1504(m, c+40, cp, 8917046, e)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto b
	}
	goto j
am:
	at = 0
	goto s
ao:
	at = 0
	goto s
E:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < cz {
		goto f
	}
	bs = 8991797
	goto F
K:
	m.StepsLeft = b - 1
	Fn1505(m, f, 8854792, 7, 1, bt)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn1406(m, f, 8907644, 8)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1406(m, f, 8843707, 3)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn1572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ak, c, q, al, w, am, an, I, J, ao, K, x, ap, aq, L int32
	var ar, as, y, N, at, au, av, aw, z, ax, ay, O, az, aA, aB, P int32
	var Q, R, aC, g, aD, S, T, U, aE, i, aF, aG, aH, V, aI, W int32
	var j, k, A, aJ, aK, aL, B, aM, d, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, h, aV, aW, l, X, aX, Y, aY, n, Z, aZ, aa, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, C, ab, a8, a9, ba, bb, bc, bd, o, ac, be int32
	var ad, bf, p, ae, bg, af, bh, bi, bj, D, bk, bl, bm, r, E, bn int32
	var bo, bp, F, bq, br, ag, ah, ai, G, H, s, t, u, v, aj, bs int32
	var f int32
	e = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-9) <= 4294967291 {
		goto q
	}
	w = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 6 {
		goto r
	}
	I = 1
	m.StepsLeft = b - 1
	J = Fn9631(m, w, I)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if J != 0 {
		K = J
		goto i
	}
	s = I
	t = w
	u = 4
	v = 9
g:
	aj = 0
	m.StepsLeft = b - 1
	Fn9614(m, v, s, aj, u, t)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = aj
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
q:
	m.StepsLeft = b - 1
	Fn9613(m, 5, 8)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		s = 0
		t = e
		u = e
		v = 1
		goto g
	}
a:
	m.StepsLeft = b
	return 0
i:
	x = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto s
	}
	L = 2
	m.StepsLeft = b - 1
	ar = Fn9638(m, x, c+16, L)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		G = L
		H = x
		goto h
	}
t:
	y = l0 + 96
	N = 4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at == N {
		goto u
	}
	m.StepsLeft = b - 1
	av = Fn9638(m, y, c+20, 4)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		G = N
		H = y
		goto h
	}
v:
	z = l0 + 112
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ax == 4 {
		goto w
	}
	O = 5
	m.StepsLeft = b - 1
	az = Fn9638(m, z, c+12, O)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		G = O
		H = z
		goto h
	}
x:
	if q == 5 {
		j = e
		k = e
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aB - 2 {
	case 0:
		goto y
	case 1:
		g = 1
		goto j
	default:
	}
	P = 6
	Q = l0 + 128
	m.StepsLeft = b - 1
	R = Fn9635(m, Q, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if R == 2 {
		ag = P
		ah = Q
		ai = 2
		goto k
	}
	g = base.B2i32(R != 0)
j:
	if uint32(q) < 7 {
		j = g
		k = e
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	switch aD - 2 {
	case 0:
		goto z
	case 1:
		i = 1
		goto l
	default:
	}
	S = 7
	T = l0 + 144
	m.StepsLeft = b - 1
	U = Fn9635(m, T, S)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if U == 2 {
		ag = S
		ah = T
		ai = 2
		goto k
	}
	i = base.B2i32(U != 0)
l:
	if q != 8 {
		j = g
		k = i
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aF == 1 {
		j = g
		k = i
		goto c
	}
	m.StepsLeft = b - 1
	aG = Fn579(m, l0+160, c+28, c+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		j = g
		k = i
		goto c
	}
	V = 0
	m.StepsLeft = b - 1
	Fn9113(m, V, 2, 8503643, V)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	j = g
	k = i
c:
	A = l0 + 80
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aJ != 7 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL != 0 {
		goto m
	}
	B = 0
	m.StepsLeft = b - 1
	Fn9113(m, B, 2, 8391144, B)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = B
	goto b
r:
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	K = an
	goto i
h:
	s = G
	t = H
	u = e
	v = 9
	goto g
s:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	goto x
k:
	s = ag
	t = ah
	u = ai
	v = 9
	goto g
y:
	g = 0
	goto j
z:
	i = 0
	goto l
m:
	m.StepsLeft = b - 1
	d = Fn1405(m, l2, 8907653, 7)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1408(m, d, K)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1409(m, d, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aR == 7 {
		goto A
	}
	m.StepsLeft = b - 1
	aT = Fn1412(m, d, A)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto n
	}
	h = 0
	m.StepsLeft = b - 1
	Fn9113(m, h, 2, 9051937, h)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn595(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if X&64 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = aX - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto d
	}
	if X&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9526(m, l)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == 0 {
		f = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Z&64 != 0 {
		f = h
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		f = h
		goto b
	}
	if Z&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn9526(m, n)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = h
	goto b
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn1409(m, d, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1409(m, d, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if j != 0 {
		goto D
	}
E:
	if k != 0 {
		goto F
	}
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(a7 == C)|base.B2i32(ab == C) == C {
		goto H
	}
	if ab == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1406(m, d, 8897391, 4)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
J:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1408(m, d, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
I:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ac&64 != 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = be - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto e
	}
	if ac&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn9526(m, o)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ae&64 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	af = bg - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto f
	}
	if ae&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn9526(m, p)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
f:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bi != 7 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1406(m, d, 8862177, 4)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	bk = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+20))
	r = bl
	E = bm
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto o
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if bn == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bo = Fn1412(m, d, r)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto p
	}
	F = 0
	m.StepsLeft = b - 1
	Fn9113(m, F, 2, 9051937, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1407(m, d, 1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = F
	goto b
A:
	m.StepsLeft = b - 1
	Fn1406(m, d, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto n
B:
	m.StepsLeft = b - 1
	Fn26300(m, l)
	a = m.M
	b = m.StepsLeft
	goto d
C:
	m.StepsLeft = b - 1
	Fn26300(m, n)
	a = m.M
	b = m.StepsLeft
	f = h
	goto b
D:
	m.StepsLeft = b - 1
	Fn1406(m, d, 8840166, 4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn1406(m, d, 8915711, 7)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn1406(m, d, 8978326, 5)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn1408(m, d, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn26300(m, o)
	a = m.M
	b = m.StepsLeft
	goto e
L:
	m.StepsLeft = b - 1
	Fn26300(m, p)
	a = m.M
	b = m.StepsLeft
	goto f
o:
	f = d
	goto b
p:
	r = r + (bk<<1&8 ^ 24)
	E = E - 1
	goto M
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, aY, b8, C, b9, ca, aZ, a0, cb, a1, a2, cc, x, a3, a4, a5 int32
	var y, z, A, B, cd, ce, w, cf, a6, cg, D, ch, ci, E, a7, d int32
	var F, i, e, f, g, j, s, h, cj, ck, t, a8, a9, ba, bb, bc int32
	var G, H, I, J, cl, cm, bd, be, K, cn, co, cp, cq, L, bf, bg int32
	var N, O, P, Q, cr, cs, bh, bi, R, ct, S, bj, bk, T, U, V int32
	var W, cu, cv, bl, bm, X, cw, cx, cy, cz, cA, cB, cC, Y, bn, bo int32
	var Z, aa, ab, ac, cD, cE, bp, bq, ad, cF, ae, br, bs, af, ag, ah int32
	var ai, cG, cH, bt, bu, aj, cI, cJ, cK, bv, bw, bx, ak, al, am, an int32
	var cL, cM, by, bz, ao, cN, cO, ap, bA, bB, bC, aq, ar, as, at, cP int32
	var cQ, bD, bE, au, bF, cR, av, aw, bG, bH, ax, ay, az, aA, cS, cT int32
	var bI, bJ, aB, bK, cU, aC, aD, bL, bM, aE, aF, aG, aH, cV, cW, bN int32
	var bO, aI, bP, cX, aJ, aK, bQ, bR, aL, aM, aN, aO, cY, cZ, bS, bT int32
	var aP, bU, c0, bV, bW, bX, bY, bZ, aQ, aR, aS, aT, c1, c2, b0, b1 int32
	var aU, b2, c3, c4, k, l, n, o, p, q, r, v, aV, aW, aX, b3 int32
	var b4, b5, c, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, b6, dr, b7, ds int32
	_ = c6
	u = 0
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(aY-5) <= 4294967293 {
		goto u
	}
	C = l0 + 48
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if b9 == 6 {
		goto v
	}
	aZ = 1
	m.StepsLeft = a - 1
	a0 = Fn9631(m, C, aZ)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if a0 != 0 {
		a1 = a0
		goto g
	}
	y = C
	z = aZ
	A = 4
	B = 9
c:
	m.StepsLeft = a - 1
	Fn9614(m, B, z, 0, A, y)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	cf = *(*int32)(unsafe.Add(b, uint32(x)+24))
	if cf == 0 {
		goto w
	}
	if w == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(b, uint32(w)+20))
	ci = *(*int32)(unsafe.Add(b, uint32(w)+16))
	E = -1
	a7 = 0
	d = u
	F = ch
	i = ci
	e = E
	f = E
	g = E
	j = u
	s = u
	h = u
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		v = d
		aV = e
		aW = f
		aX = g
		b3 = j
		b4 = s
		b5 = h
		goto h
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(w)+8)))
	if cj&4 != 0 {
		goto z
	}
	ck = *(*int32)(unsafe.Add(b, uint32(i)+20))
	t = ck
	a8 = i + 24
A:
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if a9 == 0 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	if t != 0 {
		goto B
	}
	if a9 != 6 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(i)))
	bA = *(*int32)(unsafe.Add(b, uint32(ap)+12))
	if bA == 6 {
		goto C
	}
	av = bA
	aw = ap
D:
	if av == 4 {
		goto E
	}
	aC = av
	aD = aw
F:
	if aC == 7 {
		goto G
	}
	aJ = aC
	aK = aD
H:
	if aJ == 2 {
		goto I
	}
	bV = aK
	bW = aJ
J:
	if bW != 3 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	bX = 3
	bY = bV + 16
	bZ = 8885645
	if bY == bZ {
		goto K
	}
	aQ = bY
	aR = bZ
	aS = bX
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aS == 0 {
		goto M
	}
	aT = 1
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(c2)+uint32(_consts[8]))))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(c1)+uint32(_consts[8]))))
	if b0 == b1 {
		aQ = aQ + aT
		aR = aR + aT
		aS = aS - aT
		goto L
	}
	aU = b0 - b1
i:
	if aU != 0 {
		goto N
	}
	b2 = bX
O:
	k = d
	l = e
	n = f
	o = g
	p = b2
	q = s
	r = h
b:
	a7 = t
	d = k
	F = F - 1
	i = a8
	e = l
	f = n
	g = o
	j = p
	s = q
	h = r
	goto y
P:
	ce = *(*int32)(unsafe.Add(b, uint32(a3)))
	w = ce
	goto d
u:
	m.StepsLeft = a - 1
	Fn9613(m, 3, 4)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 == 0 {
		y = 0
		z = u
		A = u
		B = 1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
g:
	a2 = 9
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if cc != 7 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if aY == 3 {
		w = u
		goto d
	}
	a3 = l0 + 96
	a4 = 7
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if a5 == a4 {
		goto P
	}
	if a5 == 1 {
		w = u
		goto d
	}
	y = a3
	z = 4
	A = a4
	B = a2
	goto c
v:
	ca = *(*int32)(unsafe.Add(b, uint32(C)))
	a1 = ca
	goto g
Q:
	y = l0 - -64
	z = 2
	A = 6
	B = a2
	goto c
w:
	a6 = 0
	m.StepsLeft = a - 1
	Fn9113(m, a6, 2, 8788583, a6)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	c = Fn1405(m, l2, 8921059, 4)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c6 = Fn1413(m, c, a1)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if 0 <= aX {
		goto R
	}
S:
	if b4&1 != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	Fn1406(m, c, 8979640, 4)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1606(m, c, x)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
U:
	m.StepsLeft = a - 1
	Fn1418(m, c, l0+80)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if b5&1 != 0 {
		goto V
	}
W:
	switch b3 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
e:
	if 0 <= aW {
		goto aa
	}
ab:
	if v != 0 {
		goto ac
	}
ad:
	if 0 <= aV {
		goto ae
	}
af:
	if v == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if b6&64 != 0 {
		goto f
	}
	dr = *(*int32)(unsafe.Add(b, uint32(v)))
	b7 = dr - 1
	*(*int32)(unsafe.Add(b, uint32(v))) = b7
	if b7 != 0 {
		goto f
	}
	if b6&128 != 0 {
		goto ag
	}
	m.StepsLeft = a - 1
	Fn9526(m, v)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return c
x:
	D = -1
	v = u
	aV = D
	aW = D
	aX = D
	b3 = u
	b4 = u
	b5 = u
	goto h
z:
	t = a7
	a8 = i + 16
	goto A
ah:
	m.StepsLeft = a - 1
	c3 = Fn11883(m, i)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	k = d
	l = e
	n = f
	o = g
	p = j
	q = s
	r = c3
	goto b
B:
	ba = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if ba == 6 {
		goto ai
	}
	L = ba
aj:
	if L == 1 {
		goto ak
	}
	S = L
al:
	if S != 2 {
		Y = S
		goto j
	}
	bj = t + 16
	bk = 8905057
	if bj == bk {
		goto am
	}
	T = bj
	U = bk
	V = 2
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 0 {
		goto ao
	}
	W = 1
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(cv)+uint32(_consts[8]))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(cu)+uint32(_consts[8]))))
	if bl == bm {
		T = T + W
		U = U + W
		V = V - W
		goto an
	}
	X = bl - bm
k:
	if X != 0 {
		goto ap
	}
	m.StepsLeft = a - 1
	cw = Fn1603(m, t, i)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	cy = *(*int32)(unsafe.Add(b, uint32(i)))
	k = d
	l = e
	n = cy
	o = g
	p = j
	q = s
	r = h
	goto b
ai:
	bb = t + 16
	bc = 8915004
	if bb == bc {
		goto aq
	}
	G = bb
	H = bc
	I = 6
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		goto as
	}
	J = 1
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(cm)+uint32(_consts[8]))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(cl)+uint32(_consts[8]))))
	if bd == be {
		G = G + J
		H = H + J
		I = I - J
		goto ar
	}
	K = bd - be
l:
	if K == 0 {
		goto at
	}
	cq = *(*int32)(unsafe.Add(b, uint32(t)+12))
	L = cq
	goto aj
aq:
	K = 0
	goto l
as:
	K = 0
	goto l
at:
	m.StepsLeft = a - 1
	cn = Fn1603(m, t, i)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	cp = *(*int32)(unsafe.Add(b, uint32(i)))
	k = d
	l = e
	n = f
	o = cp
	p = j
	q = s
	r = h
	goto b
j:
	if Y == 3 {
		goto au
	}
	ae = Y
av:
	if ae == 6 {
		goto aw
	}
	bv = ae
ax:
	if bv != 7 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	bw = t + 16
	bx = 8870835
	if bw == bx {
		goto ay
	}
	ak = bw
	al = bx
	am = 7
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am == 0 {
		goto aA
	}
	an = 1
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	by = int32(*(*uint8)(unsafe.Add(b, uint32(cM)+uint32(_consts[8]))))
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(cL)+uint32(_consts[8]))))
	if by == bz {
		ak = ak + an
		al = al + an
		am = am - an
		goto az
	}
	ao = by - bz
m:
	if ao != 0 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	m.StepsLeft = a - 1
	cN = Fn1604(m, i)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	k = cN
	l = e
	n = f
	o = g
	p = j
	q = s
	r = h
	goto b
ap:
	cC = *(*int32)(unsafe.Add(b, uint32(t)+12))
	Y = cC
	goto j
aB:
	m.StepsLeft = a - 1
	cz = Fn1603(m, t, i)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		k = d
		l = e
		n = f
		o = g
		p = j
		q = s
		r = h
		goto b
	}
	cB = *(*int32)(unsafe.Add(b, uint32(i)))
	k = d
	l = cB
	n = f
	o = g
	p = j
	q = s
	r = h
	goto b
ak:
	bf = t + 16
	bg = 8889520
	if bf == bg {
		goto aC
	}
	N = bf
	O = bg
	P = 1
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto aE
	}
	Q = 1
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(cs)+uint32(_consts[8]))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(cr)+uint32(_consts[8]))))
	if bh == bi {
		N = N + Q
		O = O + Q
		P = P - Q
		goto aD
	}
	R = bh - bi
n:
	if R == 0 {
		goto aB
	}
	ct = *(*int32)(unsafe.Add(b, uint32(t)+12))
	S = ct
	goto al
aC:
	R = 0
	goto n
aE:
	R = 0
	goto n
am:
	X = 0
	goto k
ao:
	X = 0
	goto k
au:
	bn = t + 16
	bo = 8870263
	if bn == bo {
		goto aF
	}
	Z = bn
	aa = bo
	ab = 3
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ab == 0 {
		goto aH
	}
	ac = 1
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(cE)+uint32(_consts[8]))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(cD)+uint32(_consts[8]))))
	if bp == bq {
		Z = Z + ac
		aa = aa + ac
		ab = ab - ac
		goto aG
	}
	ad = bp - bq
o:
	if ad == 0 {
		goto ah
	}
	cF = *(*int32)(unsafe.Add(b, uint32(t)+12))
	ae = cF
	goto av
aF:
	ad = 0
	goto o
aH:
	ad = 0
	goto o
aw:
	br = t + 16
	bs = 8868244
	if br == bs {
		goto aI
	}
	af = br
	ag = bs
	ah = 6
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah == 0 {
		goto aK
	}
	ai = 1
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(cH)+uint32(_consts[8]))))
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(cG)+uint32(_consts[8]))))
	if bt == bu {
		af = af + ai
		ag = ag + ai
		ah = ah - ai
		goto aJ
	}
	aj = bt - bu
p:
	if aj == 0 {
		goto aL
	}
	cK = *(*int32)(unsafe.Add(b, uint32(t)+12))
	bv = cK
	goto ax
aI:
	aj = 0
	goto p
aK:
	aj = 0
	goto p
aL:
	m.StepsLeft = a - 1
	cI = Fn11883(m, i)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	k = d
	l = e
	n = f
	o = g
	p = j
	q = cI
	r = h
	goto b
ay:
	ao = 0
	goto m
aA:
	ao = 0
	goto m
C:
	bB = ap + 16
	bC = 8868244
	if bB == bC {
		goto aM
	}
	aq = bB
	ar = bC
	as = 6
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if as == 0 {
		goto aO
	}
	at = 1
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(cQ)+uint32(_consts[8]))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(cP)+uint32(_consts[8]))))
	if bD == bE {
		aq = aq + at
		ar = ar + at
		as = as - at
		goto aN
	}
	au = bD - bE
q:
	if au == 0 {
		goto aP
	}
	bF = *(*int32)(unsafe.Add(b, uint32(i)))
	cR = *(*int32)(unsafe.Add(b, uint32(bF)+12))
	av = cR
	aw = bF
	goto D
aM:
	au = 0
	goto q
aO:
	au = 0
	goto q
aP:
	k = d
	l = e
	n = f
	o = g
	p = j
	q = 1
	r = h
	goto b
E:
	bG = aw + 16
	bH = 8979640
	if bG == bH {
		goto aQ
	}
	ax = bG
	ay = bH
	az = 4
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if az == 0 {
		goto aS
	}
	aA = 1
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(cT)+uint32(_consts[8]))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(cS)+uint32(_consts[8]))))
	if bI == bJ {
		ax = ax + aA
		ay = ay + aA
		az = az - aA
		goto aR
	}
	aB = bI - bJ
r:
	if aB == 0 {
		goto aT
	}
	bK = *(*int32)(unsafe.Add(b, uint32(i)))
	cU = *(*int32)(unsafe.Add(b, uint32(bK)+12))
	aC = cU
	aD = bK
	goto F
aQ:
	aB = 0
	goto r
aS:
	aB = 0
	goto r
aT:
	k = d
	l = e
	n = f
	o = g
	p = j
	q = 0
	r = h
	goto b
G:
	bL = aD + 16
	bM = 8851206
	if bL == bM {
		goto aU
	}
	aE = bL
	aF = bM
	aG = 7
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG == 0 {
		goto aW
	}
	aH = 1
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(cW)+uint32(_consts[8]))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(cV)+uint32(_consts[8]))))
	if bN == bO {
		aE = aE + aH
		aF = aF + aH
		aG = aG - aH
		goto aV
	}
	aI = bN - bO
s:
	if aI == 0 {
		goto aX
	}
	bP = *(*int32)(unsafe.Add(b, uint32(i)))
	cX = *(*int32)(unsafe.Add(b, uint32(bP)+12))
	aJ = cX
	aK = bP
	goto H
aU:
	aI = 0
	goto s
aW:
	aI = 0
	goto s
aX:
	k = d
	l = e
	n = f
	o = g
	p = 1
	q = s
	r = h
	goto b
I:
	bQ = aK + 16
	bR = 8952167
	if bQ == bR {
		goto aY
	}
	aL = bQ
	aM = bR
	aN = 2
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aN == 0 {
		goto a0
	}
	aO = 1
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(cZ)+uint32(_consts[8]))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(cY)+uint32(_consts[8]))))
	if bS == bT {
		aL = aL + aO
		aM = aM + aO
		aN = aN - aO
		goto aZ
	}
	aP = bS - bT
t:
	if aP == 0 {
		goto a1
	}
	bU = *(*int32)(unsafe.Add(b, uint32(i)))
	c0 = *(*int32)(unsafe.Add(b, uint32(bU)+12))
	bV = bU
	bW = c0
	goto J
aY:
	aP = 0
	goto t
a0:
	aP = 0
	goto t
a1:
	k = d
	l = e
	n = f
	o = g
	p = 2
	q = s
	r = h
	goto b
K:
	aU = 0
	goto i
M:
	aU = 0
	goto i
N:
	b2 = j
	goto O
R:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8915004, 6)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1409(m, c, aX)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8868244, 6)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(b, uint32(x)+24))
	m.StepsLeft = a - 1
	Fn1409(m, c, db)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1605(m, c, x)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8870263, 3)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto W
X:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8851206, 7)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto e
Z:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8885645, 3)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto e
Y:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8952167, 2)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto e
aa:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8905057, 2)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1409(m, c, aW)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ab
ac:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8870835, 7)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1408(m, c, v)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ad
ae:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8889520, 1)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1409(m, c, aV)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto af
ag:
	m.StepsLeft = a - 1
	Fn26300(m, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn2394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, c, d, C, D, E, l, u, F, G, ay, az, aA, aB, aC, H int32
	var I, v, J, K, w, aD, aE, aF, L, N, g, x, O, P, n, aG int32
	var Q, R, e, h, aH, S, aI, aJ, aK, aL, o, aM, T, y, U, aN int32
	var aO, aP, aQ, aR, V, W, z, X, Y, Z, aS, aT, aU, aV, aW, aa int32
	var ab, p, ac, ad, aX, aY, aZ, a0, ae, af, ag, ah, A, ai, a1, a2 int32
	var aj, ak, q, al, am, r, a3, an, ao, f, i, a4, ap, a5, a6, a7 int32
	var a8, s, a9, aq, B, ba, bb, bc, ar, as, at, au, bd, be, bf, j int32
	var k, bg, av, bh, bi, bj, bk, aw, t int32
	_, _, _, _, _, _ = aP, aS, aU, ba, bd, bi
	ax = m.G0
	c = ax - 16
	m.G0 = c
	d = l7 & 512
	C = l7 & 256
	if l3 != 0 {
		goto i
	}
	if C != 0 {
		goto j
	}
	aj = 0
	if aj < l5 {
		goto k
	}
	ak = aj
l:
	q = l2
	al = ak + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al - 1
	if am != 0 {
		goto n
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ar = l4 - l5
	if uint32(ar) <= uint32(l4) {
		goto o
	}
	as = 0
p:
	at = as + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at - 1
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bd = Fn11486(m, l0, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
	if bf == 0 {
		at = au
		goto q
	}
c:
	t = -1
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
b:
	if l6 != 0 {
		goto r
	}
s:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	if bk != 0 {
		goto t
	}
	aw = 0
u:
	t = aw
	goto d
i:
	if C != 0 {
		goto v
	}
	L = 0
	if L < l5 {
		goto w
	}
	N = L
x:
	g = l2
	x = l3
	O = N + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O - 1
	if P != 0 {
		goto z
	}
	if d == 0 {
		goto b
	}
	V = l4 - l5
	if uint32(V) <= uint32(l4) {
		goto A
	}
	W = 0
B:
	z = l3 + l5<<2
	X = W + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X - 1
	if Y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	aU = Fn11486(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	if aW == 0 {
		z = z + 4
		X = Y
		goto C
	}
	goto c
v:
	D = 0
	if D < l5 {
		goto F
	}
	E = D
G:
	l = l2
	u = l3
	F = E + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G != 0 {
		goto I
	}
	if d == 0 {
		goto b
	}
	H = l4 - l5
	if uint32(H) <= uint32(l4) {
		goto J
	}
	I = 0
K:
	v = l3 + l5<<2
	J = I + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K == 0 {
		goto b
	}
	w = -1
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn2393(m, l0, 0, w, w, aD, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	if aF == 0 {
		v = v + 4
		J = K
		goto L
	}
	t = w
	goto d
F:
	E = l5
	goto G
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn2393(m, l0, l1, ay, az, aA, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	if aC == 0 {
		l = l + 8
		u = u + 4
		F = G
		goto H
	}
	goto c
a:
	m.StepsLeft = b
	return 0
J:
	I = H
	goto K
w:
	N = l5
	goto x
z:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == -1 {
		goto M
	}
	Q = l1 + n
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	e = R - n
	if 2 <= uint32(e) {
		goto N
	}
	if n == R {
		goto O
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[10])))
	o = aL
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aM&64 != 0 {
		goto P
	}
	T = 262
Q:
	y = T
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	aP = Fn11486(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	if aR == 0 {
		g = g + 8
		x = x + 4
		O = P
		goto y
	}
	goto c
M:
	if d != 0 {
		y = 1
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	y = 6
	goto f
N:
	m.StepsLeft = b - 1
	h = Fn9577(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	S = h + 16
	if e != 0 {
		goto T
	}
U:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(e+S))) = uint8(aI)
	o = h
	goto e
T:
	base.MemoryCopy(m, S, Q, e)
	goto U
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	o = aJ
	goto e
P:
	T = 6
	goto Q
R:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn2397(m, l0, U, c, base.B2i32(aN == -1))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto S
A:
	W = V
	goto B
D:
	m.StepsLeft = b - 1
	aS = Fn11468(m, l0, Z, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto E
j:
	aa = 0
	if aa < l5 {
		goto V
	}
	ab = aa
W:
	p = l2
	ac = ab + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = ac - 1
	if ad != 0 {
		goto Y
	}
	if d == 0 {
		goto b
	}
	ae = l4 - l5
	if uint32(ae) <= uint32(l4) {
		goto Z
	}
	af = 0
aa:
	ag = af + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = ag - 1
	if ah == 0 {
		goto b
	}
	A = -1
	ai = 0
	m.StepsLeft = b - 1
	Fn2393(m, l0, ai, A, A, ai, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a2 == 0 {
		ag = ah
		goto ab
	}
	t = A
	goto d
V:
	ab = l5
	goto W
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	m.StepsLeft = b - 1
	Fn2393(m, l0, l1, aX, aY, 0, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a0 == 0 {
		p = p + 8
		ac = ad
		goto X
	}
	goto c
Z:
	af = ae
	goto aa
k:
	ak = l5
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto ac
	}
	an = l1 + r
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = ao - r
	if 2 <= uint32(f) {
		goto ad
	}
	if r == ao {
		goto ae
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[10])))
	s = a8
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a9&64 != 0 {
		goto af
	}
	aq = 262
ag:
	B = aq
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	ba = Fn11486(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	if bc == 0 {
		q = q + 8
		al = am
		goto m
	}
	goto c
ac:
	if d != 0 {
		B = 1
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	B = 6
	goto h
ad:
	m.StepsLeft = b - 1
	i = Fn9577(m, f, 1, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ap = i + 16
	if f != 0 {
		goto ah
	}
ai:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ap))) = uint8(a5)
	s = i
	goto g
ah:
	base.MemoryCopy(m, ap, an, f)
	goto ai
ae:
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	s = a6
	goto g
af:
	aq = 6
	goto ag
o:
	as = ar
	goto p
r:
	m.StepsLeft = b - 1
	j = Fn26286(m, l6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn9574(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	av = k + 16
	if j != 0 {
		goto aj
	}
ak:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av))) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	bi = Fn11476(m, l0, 8894546, 4, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto s
aj:
	base.MemoryCopy(m, av, l6, j)
	goto ak
t:
	aw = -1
	goto u
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bz, d, bA, aF, bB, w, n, bC, bD, x, bE, aG, aH, O, P int32
	var aI, aJ, bF, bG, aK, y, aL, z, aM, bH, Q, aN, r, aO, aP, A int32
	var s, bI, aQ, aR, R, S, aS, aT, bJ, bK, aU, B, aV, C, aW, bL int32
	var bM, aX, bN, aY, bO, bP, D, T, bQ, bR, aZ, bS, bT, a0, bU, bV int32
	var bW, U, a1, bX, bY, bZ, b0, a2, V, b1, b2, a3, a4, b3, W, X int32
	var b4, a5, a6, b5, b6, a7, g, h, i, j, k, b7, b8, t, a8, b9 int32
	var E, ca, a9, cb, ba, cc, cd, o, u, Y, f, e, bb, ce, cf, cg int32
	var ch, ci, cj, bc, ck, c, Z, cl, bd, be, bf, bg, aa, F, G, H int32
	var bh, cm, cn, co, cp, bi, bj, cq, ab, ac, p, ad, ae, cr, af, ag int32
	var ah, ai, bk, aj, ak, bl, al, I, J, am, cs, ct, cu, bm, bn, bo int32
	var cv, an, ao, l, ap, aq, cw, ar, as, bp, bq, br, at, au, bs, av int32
	var K, v, cx, cy, cz, bt, bu, cA, aw, cB, ax, ay, az, aA, bv, aB int32
	var aC, bw, aD, L, N, aE, cC, cD, cE, bx, by, cF int32
	q = 0
	bz = m.G0
	d = bz - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bA != 6 {
		goto q
	}
	w = l0 + 48
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bC == 8 {
		goto r
	}
	Q = n
s:
	aN = 1
	if Q != 0 {
		goto t
	}
	g = 18
	h = aN
	i = q
	j = w
	k = 9
b:
	m.StepsLeft = b - 1
	Fn9614(m, k, h, i, g, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	a8 = W + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	E = *(*int32)(unsafe.Add(a, uint32(b9-40)))
	if uint32(l2) <= 1 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	ba = Fn9584(m, a8, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn26286(m, ba)
	a = m.M
	b = m.StepsLeft
	o = q
	u = ba
	Y = cd
w:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		goto x
	}
	switch bb - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	default:
	}
	if bb <= 0 {
		goto D
	}
	bc = 57677396
E:
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	c = ck
c:
	switch l2 - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < aw {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB+aw <= o {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = f + ay
	if base.B2i32(f < 0)^base.B2i32(az < ay) != 0 {
		goto I
	}
	aA = az
J:
	if f < aA {
		goto K
	}
	bv = f
L:
	aB = e + ax
	if base.B2i32(e < 0)^base.B2i32(aB < ax) != 0 {
		goto M
	}
	aC = aB
N:
	if e < aC {
		goto O
	}
	bw = e
P:
	aD = e
	L = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == bw-e {
		goto e
	}
	N = f
	aE = (o - aw) * (ax * ay)
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != bv {
		goto S
	}
	by = 1
	aD = aD + by
	L = L + by
	goto Q
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = b8
	goto k
q:
	aF = 6
	m.StepsLeft = b - 1
	Fn9613(m, aF, aF)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		g = 0
		h = q
		i = q
		j = q
		k = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	U = l0 + 96
	a1 = 4
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bX == a1 {
		goto U
	}
	m.StepsLeft = b - 1
	bZ = Fn9638(m, U, d+8, 4)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto m
	}
	a2 = 0
	g = a2
	h = a1
	i = a2
	j = U
	k = 9
	goto b
V:
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	g = 0
	h = aY
	i = bW + 16
	j = r
	k = 7
	goto b
t:
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g = 0
	h = aN
	i = bU + 16
	j = w
	k = 3
	goto b
f:
	r = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO == 8 {
		goto W
	}
	aX = aO
X:
	if aX&255 == 4 {
		goto Y
	}
	aY = 2
	m.StepsLeft = b - 1
	bO = Fn9638(m, r, d, aY)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto V
	}
Z:
	D = 0
n:
	T = l0 + 80
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bQ == 4 {
		goto aa
	}
	aZ = 3
	m.StepsLeft = b - 1
	bS = Fn9638(m, T, d+12, aZ)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto l
	}
	a0 = 0
	g = a0
	h = aZ
	i = a0
	j = T
	k = 9
	goto b
r:
	if n == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if x == n {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bE&1 != 0 {
		goto ab
	}
	aK = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = base.B2i32(y == n)
	if y == n {
		z = aL
		goto g
	}
	if y != 0 {
		aK = y
		goto ac
	}
	z = aL
g:
	aM = z
ad:
	if aM != 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = bH
	goto s
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aG == 0 {
		goto ae
	}
	aH = aG + 1
	O = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = aH - 1
	aI = 0
	aJ = base.B2i32(P != aI)
	if P == aI {
		z = aJ
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)+288))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+O)))
	if bG != n {
		aH = P
		O = O + 4
		goto af
	}
	z = aJ
	goto g
ae:
	aM = 0
	goto ad
W:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	if A == s {
		D = aP
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if bI&1 != 0 {
		goto ag
	}
	aU = A
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = base.B2i32(B == s)
	if B == s {
		C = aV
		goto h
	}
	if B != 0 {
		aU = B
		goto ah
	}
	C = aV
h:
	aW = C
ai:
	if aW != 0 {
		goto aj
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aX = bM
	goto X
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aQ == 0 {
		goto ak
	}
	aR = aQ + 1
	R = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aR - 1
	aS = 0
	aT = base.B2i32(S != aS)
	if S == aS {
		C = aT
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+288))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+R)))
	if bK != s {
		aR = S
		R = R + 4
		goto al
	}
	C = aT
	goto h
ak:
	aW = 0
	goto ai
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	D = bL
	goto n
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	goto Z
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bR
	goto l
m:
	V = l0 + 112
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b1 == 6 {
		goto am
	}
	a3 = 5
	m.StepsLeft = b - 1
	a4 = Fn9631(m, V, a3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if a4 != 0 {
		W = a4
		goto o
	}
	g = 4
	h = a3
	i = 0
	j = V
	k = 9
	goto b
U:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bY
	goto m
o:
	X = l0 + 128
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b4 == 4 {
		goto an
	}
	a6 = 6
	m.StepsLeft = b - 1
	b5 = Fn9638(m, X, d+4, a6)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto T
	}
	a7 = 0
	g = a7
	h = a6
	i = a7
	j = X
	k = 9
	goto b
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = b2
	goto o
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	t = a5
	goto k
v:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = 0
	o = ca
	u = a9
	Y = a9
	goto w
x:
	ce = *(*int32)(unsafe.Add(a, uint32(D-8)))
	c = ce
	goto c
C:
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	c = cj
	goto c
B:
	ci = *(*int32)(unsafe.Add(a, _consts[14]))
	c = ci
	goto c
A:
	ch = *(*int32)(unsafe.Add(a, _consts[15]))
	c = ch
	goto c
z:
	cg = *(*int32)(unsafe.Add(a, _consts[16]))
	c = cg
	goto c
y:
	cf = *(*int32)(unsafe.Add(a, _consts[17]))
	c = cf
	goto c
D:
	bc = 57763796
	goto E
d:
	if u != 0 {
		goto ao
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto u
H:
	an = Y
	ao = u
	l = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aq < ap {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw+ap <= aq {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = l - ar
	if bp < l {
		goto aq
	}
	bq = l
ar:
	if l < ar|-2147483648 {
		goto as
	}
	br = bq
at:
	at = f + as
	if base.B2i32(f < 0)^base.B2i32(at < as) != 0 {
		goto au
	}
	au = at
av:
	if f < au {
		goto aw
	}
	bs = f
ax:
	av = l
	K = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == l-br {
		goto i
	}
	v = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v+(f-bs) != 0 {
		goto aA
	}
	bt = 1
	av = av - bt
	K = K + bt
	goto ay
G:
	ab = Y
	ac = u
	p = f
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad < ae {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr+ae <= ad {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = p + ag
	if base.B2i32(p < 0)^base.B2i32(ah < ag) != 0 {
		goto aC
	}
	ai = ah
aD:
	if p < ai {
		goto aE
	}
	bk = p
aF:
	aj = e + af
	if base.B2i32(e < 0)^base.B2i32(aj < af) != 0 {
		goto aG
	}
	ak = aj
aH:
	if e < ak {
		goto aI
	}
	bl = e
aJ:
	al = e
	I = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == bl-e {
		goto j
	}
	J = p
	am = (ad - ae) * (af * ag)
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != bk {
		goto aM
	}
	bn = 1
	al = al + bn
	I = I + bn
	goto aK
F:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < Z {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl+Z <= o {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = bd
	bg = be
	aa = 0
	F = e
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= e-bf {
		goto d
	}
	G = 0
	H = bg
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = G + f
	if !(bh < H+f) {
		bj = 1
		cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
		bf = cq
		bg = H
		aa = aa + bj
		F = F - bj
		goto aN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+bd*(be*(o-Z))+cn*G+aa))))
	if co != 0 {
		goto aP
	}
	bi = H
aQ:
	G = G + 1
	H = bi
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3877(m, E, bh, F, t)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = cp
	goto aQ
aR:
	bo = 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = ab - bo
	ac = ac + bo
	p = cv + p
	goto aB
j:
	goto aR
aC:
	ai = ah>>31 ^ -2147483648
	goto aD
aE:
	bk = ai
	goto aF
aG:
	ak = aj>>31 ^ -2147483648
	goto aH
aI:
	bl = ak
	goto aJ
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(cs+I*ct+am))))
	if cu != 0 {
		goto aS
	}
aT:
	bm = 1
	J = J + bm
	am = am + bm
	goto aL
aS:
	m.StepsLeft = b - 1
	Fn3877(m, E, J, al, t)
	a = m.M
	b = m.StepsLeft
	goto aT
i:
	bu = 1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = an - bu
	ao = ao + bu
	l = l - cA
	goto ap
aq:
	bq = bp
	goto ar
as:
	br = -2147483648
	goto at
au:
	au = at>>31 ^ -2147483648
	goto av
aw:
	bs = au
	goto ax
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx+(aq-ap)*(ar*as)+cy*v+K))))
	if cz != 0 {
		goto aU
	}
aV:
	v = v + 1
	goto az
aU:
	m.StepsLeft = b - 1
	Fn3877(m, E, v+f, av, t)
	a = m.M
	b = m.StepsLeft
	goto aV
e:
	goto d
I:
	aA = az>>31 ^ -2147483648
	goto J
K:
	bv = aA
	goto L
M:
	aC = aB>>31 ^ -2147483648
	goto N
O:
	bw = aC
	goto P
S:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cC+L*cD+aE))))
	if cE != 0 {
		goto aW
	}
aX:
	bx = 1
	N = N + bx
	aE = aE + bx
	goto R
aW:
	m.StepsLeft = b - 1
	Fn3877(m, E, N, aD, t)
	a = m.M
	b = m.StepsLeft
	goto aX
ao:
	m.StepsLeft = b - 1
	Fn9526(m, u)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn5618(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, f, L, ad, bn, N, bo, bp, ae, af, bq, O, P, br, bs int32
	var ag, ah, bt, Q, bu, R, ai, aj, ak, bv, bw, s, al, z, i, A int32
	var x, bx, by, am, S, B, an, T, U, ao, ap, aq, ar, bz, as, bA int32
	var bB, bC, bD, bE, V, at, au, W, X, Y, Z, bF, e, C, D, bG int32
	var E, av, bH, aw, ax, o, bI, bJ, bK, ay, F, t, j, k, az, aa int32
	var c, aA, ab, u, y, aB, aC, aD, aE, aF, aG, G, bL, bM, bN, bO int32
	var bP, bQ, aH, ac, bR, bS, bT, bU, bV, aI, aJ, bW, bX, aK, aL, v int32
	var aM, aN, aO, aP, bY, aQ, aR, aS, bZ, aT, aU, p, g, aV, H, b0 int32
	var b1, l, aW, d, aX, aY, aZ, a0, a1, a2, b2, a3, b3, a4, a5, b4 int32
	var b5, a6, a7, w, a8, a9, ba, bb, b6, bc, bd, be, b7, bf, bg, q int32
	var h, bh, b8, I, J, bi, b9, ca, cb, bj, cc, K, bk, n, cd, ce int32
	var cf, cg, ch, bl int32
	var ci int64
	r = 0
	bm = m.G0
	f = bm - 848
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-4) <= 4294967292 {
		goto C
	}
	N = l0 + 48
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bo == 6 {
		goto D
	}
	ae = 1
	m.StepsLeft = b - 1
	af = Fn9631(m, N, ae)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if af == 0 {
		at = N
		au = ae
		goto l
	}
	O = af
E:
	if L == 1 {
		goto F
	}
	P = l0 - -64
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 6 {
		goto G
	}
	ag = 2
	m.StepsLeft = b - 1
	ah = Fn9631(m, P, ag)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if ah == 0 {
		at = P
		au = ag
		goto l
	}
	Q = ah
H:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if L != 3 {
		s = r
		goto h
	}
	R = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 6 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	s = bw
h:
	al = Q + 16
	z = al
	i = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(al+bu) {
		goto K
	}
	am = i & int32(uint32(i)>>8) & 255
	if am != 0 {
		goto L
	}
	as = 48
	if i&as == as {
		goto M
	}
	if i&8192 != 0 {
		goto N
	}
	if i&4096 == 0 {
		e = i
		C = s
		goto g
	}
	if i&128 != 0 {
		goto O
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8504500, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
d:
	m.G0 = f + 848
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	D = Fn5565(m, C, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = O + 16
	E = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	ci = *(*int64)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	av = Fn9574(m, E+17)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_rotl(ci, int64(32))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = av
	aw = av + 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = E + aw
	ax = E
	o = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != 0 {
		goto Q
	}
	K = f + 40
	bk = 0
	n = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cd - n - 16
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(bk)
	if D != 22933904 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if cf == 4 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cg | 512
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ch&64 != 0 {
		goto R
	}
	bl = 262
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	goto d
i:
	m.StepsLeft = b - 1
	Fn9614(m, W, Y, 0, Z, X)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	goto d
C:
	ad = 1
	m.StepsLeft = b - 1
	Fn9613(m, ad, 3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn == 0 {
		W = ad
		X = r
		Y = r
		Z = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
l:
	W = 9
	X = at
	Y = au
	Z = 4
	goto i
D:
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bp
	goto E
F:
	e = 65552
	C = r
	goto g
G:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bs
	goto H
I:
	if ai == 1 {
		s = r
		goto h
	}
	aj = 3
	m.StepsLeft = b - 1
	ak = Fn9631(m, R, aj)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if ak != 0 {
		s = ak
		goto h
	}
	W = 9
	X = R
	Y = aj
	Z = 5
	goto i
j:
	z = z + 1
	i = V | i
	goto J
T:
	V = 1792
	goto j
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == 65 {
		V = 7
		goto j
	}
	if A == 97 {
		goto T
	}
	x = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 17 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_extend8_s(A)
	m.StepsLeft = b - 1
	Fn9621(m, 2, 9038121, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto d
W:
	V = int32(1) << (uint(x) % 32)
	goto j
V:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))))
	if A == bx {
		goto W
	}
	x = x + 1
	goto U
L:
	S = am
	B = 58499392
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S&1 == 0 {
		goto Y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch U - 78 {
	case 0, 4:
		goto Z
	default:
		ap = U
	}
aa:
	switch T - 110 {
	case 0, 4:
		goto ab
	default:
		ar = T
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_extend8_s(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_extend8_s(ap)
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8504570, f+16)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	goto d
Y:
	an = 1
	S = int32(uint32(S) >> (uint(an) % 32))
	B = B + an
	goto X
Z:
	if i&1 != 0 {
		goto ad
	}
	ao = U
ae:
	ap = ao
	goto aa
ad:
	ao = 65
	goto ae
ab:
	if i&256 != 0 {
		goto af
	}
	aq = T
ag:
	ar = aq
	goto ac
af:
	aq = 97
	goto ag
M:
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8504607, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	goto d
N:
	if i&128 != 0 {
		goto ah
	}
	if i&32768 == 0 {
		e = i
		C = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8504535, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto d
ah:
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8504677, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	goto d
O:
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8504642, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	goto d
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+32))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f+72, f+68, f+592+o<<2, 64-o, f+76)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	ay = bJ + o
	if ay != 0 {
		goto ai
	}
	bj = o
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ax = cc
	o = bj
	goto P
ai:
	F = ay - 1
	t = 0
	j = f + 80
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(t) {
		goto ak
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+35)) = uint8(k)
	az = f + 592
	aa = 2
	c = *(*int32)(unsafe.Add(a, uint32(az+t<<(uint(aa)%32))))
	aA = 1
	ab = t + aA
	u = *(*int32)(unsafe.Add(a, uint32(az+ab<<(uint(aa)%32))))
	y = f + 35
	aB = f + 36
	aC = 92
	if base.B2i32(base.B2i32(e&aA == k)|(base.B2i32(c == aC)|base.B2i32(c == 39)|(base.B2i32(c == 34)|base.B2i32(uint32(aC) < uint32(c-33)))) == k)|(base.B2i32(base.B2i32(e&aa == k)|base.B2i32(25 < uint32(c&-33-65)) == k)|base.B2i32(base.B2i32(e&4 == k)|base.B2i32(9 < uint32(c-48)) == k)) == k {
		goto al
	}
	g = c + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	aV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aV != 0 {
		goto am
	}
	H = j + 4
an:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if b0 != 1 {
		goto ao
	}
	if ab != F {
		goto ap
	}
	I = H
	J = 0
k:
	bi = f + 80
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ca = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32, int32, int32, int32))(m, bi, (I-bi)>>2, f+40, base.B2i32(b9 == 0))
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	bj = J
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if b1 == 0 {
		goto aq
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+592+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+592)) = b8
	I = j
	J = 1
	goto k
ar:
	g = c - 65248
	goto a
al:
	aD = 0
	if base.B2i32(e&8 == aD)|base.B2i32(c != 32) == aD {
		goto as
	}
	if e&48 == 0 {
		goto o
	}
	aE = c - 65377
	aF = base.B2i32(62 < uint32(aE))
	aG = 65552
	if aF|base.B2i32(e&aG != aG) == 0 {
		goto at
	}
	aH = 65568
	if aF|base.B2i32(e&aH != aH) == 0 {
		goto au
	}
	aI = base.B2i32(62 < uint32(aE))
	aJ = 0
	if aI|base.B2i32(e&16 == aJ) == aJ {
		goto av
	}
	if aI|base.B2i32(e&32 == 0) != 0 {
		goto o
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	g = bX | 12288
	goto a
as:
	g = 12288
	goto a
o:
	if e&64 == 0 {
		goto p
	}
	if c != 34 {
		goto aw
	}
	g = 8221
	goto a
at:
	G = c - 65376
	if 62 < uint32(u-65377) {
		goto q
	}
	if u == 65438 {
		goto ax
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bO = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bO)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[21]))))
		g = bP + 12290
		goto a
	}
q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[21]))))
	g = bQ | 12288
	goto a
ax:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) == 0 {
		goto ay
	}
	if G != 19 {
		goto q
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bN)
	g = 12532
	goto a
ay:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[21]))))
	g = bM + 12289
	goto a
au:
	ac = c - 65376
	if 62 < uint32(u-65377) {
		goto r
	}
	if u == 65438 {
		goto az
	}
	if base.B2i32(u != 65439)|base.B2i32(4 < uint32(c-65418)) == 0 {
		bT = 1
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bT)
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))))
		g = bU + 12290
		goto a
	}
r:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))))
	g = bV | 12288
	goto a
az:
	if base.B2i32(4 < uint32(c-65418))&base.B2i32(15 <= uint32(c-65398)) != 0 {
		goto r
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))))
	g = bS + 12289
	goto a
av:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	g = bW | 12288
	goto a
e:
	g = p
	goto a
aA:
	p = 34
	goto e
s:
	g = 126
	goto a
t:
	g = 65507
	goto a
p:
	if e&3840 == 0 {
		goto u
	}
	aL = e & 256
	v = 0
	if base.B2i32(base.B2i32(aL == v)|(base.B2i32(c == 65340)|base.B2i32(c == 65287)|(base.B2i32(c == 65282)|base.B2i32(92 < uint32(c-65281)))) == v)|(base.B2i32(base.B2i32(e&512 == v)|base.B2i32(25 < uint32(c-65345))&base.B2i32(26 <= uint32(c-65313)) == v)|base.B2i32(base.B2i32(e&1024 == v)|base.B2i32(9 < uint32(c-65296)) == v)) != 0 {
		goto ar
	}
	aM = 0
	if base.B2i32(e&2048 == aM)|base.B2i32(c != 12288) == aM {
		goto aB
	}
	if base.B2i32(aL == 0)|base.B2i32(c != 8722) != 0 {
		goto u
	}
	g = 45
	goto a
aw:
	if c == 8254 {
		goto t
	}
	aK = 65509
	if c == 92 {
		p = aK
		goto e
	}
	if c == 126 {
		goto t
	}
	if c == 165 {
		p = aK
		goto e
	}
	if c != 39 {
		goto p
	}
	g = 8217
	goto a
u:
	if e&12288 == 0 {
		goto aC
	}
	aN = 0
	if base.B2i32(e&4096 == aN)|base.B2i32(83 < uint32(c-12449)) == aN {
		goto aD
	}
	aQ = 0
	if base.B2i32(e&8192 == aQ)|base.B2i32(82 < uint32(c-12353)) == aQ {
		goto aE
	}
	switch c - 12289 {
	case 0:
		p = 65380
		goto e
	case 1:
		goto aF
	default:
	}
	switch c - 12300 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	switch c - 12443 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	switch c - 12539 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
aC:
	if e&32896 == 0 {
		goto v
	}
	aT = 0
	if base.B2i32(e&128 == aT)|base.B2i32(1 < uint32(c-12445))&base.B2i32(83 <= uint32(c-12353)) == aT {
		goto aM
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(c-12541))&base.B2i32(83 <= uint32(c-12449)) != 0 {
		goto v
	}
	g = c - 96
	goto a
aB:
	g = 32
	goto a
aD:
	aO = c << 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[24]))))
	if aP != 0 {
		goto aN
	}
aO:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[25]))))
	g = bY | 65280
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aP | 65280
	goto aO
aE:
	aR = c << 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[26]))))
	if aS != 0 {
		goto aP
	}
aQ:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[27]))))
	g = bZ | 65280
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aS | 65280
	goto aQ
aK:
	g = 65381
	goto a
aL:
	g = 65392
	goto a
aJ:
	g = 65439
	goto a
aI:
	g = 65438
	goto a
aH:
	g = 65379
	goto a
aG:
	g = 65378
	goto a
aF:
	g = 65377
	goto a
v:
	if e&16384 == 0 {
		goto aR
	}
	aU = 92
	switch c - 65507 {
	case 0:
		goto s
	case 1:
		goto aS
	case 2:
		p = aU
		goto e
	default:
	}
	if c == 8254 {
		goto s
	}
	if c == 65340 {
		p = aU
		goto e
	}
aS:
	switch c&-2 - 8216 {
	case 0:
		p = 39
		goto e
	default:
	case 4:
		goto aA
	}
aR:
	g = c
	goto a
aM:
	g = c + 96
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aV
	H = j + 8
	goto an
ao:
	t = ab
	j = H
	goto n
ap:
	t = t + 2
	j = H
	goto n
aq:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	aW = 2
	d = *(*int32)(unsafe.Add(a, uint32(f+592+F<<(uint(aW)%32))))
	aX = f + 36
	aY = 92
	if base.B2i32(base.B2i32(e&1 == l)|(base.B2i32(d == aY)|base.B2i32(d == 39)|(base.B2i32(d == 34)|base.B2i32(uint32(aY) < uint32(d-33)))) == l)|(base.B2i32(base.B2i32(e&aW == l)|base.B2i32(25 < uint32(d&-33-65)) == l)|base.B2i32(base.B2i32(e&4 == l)|base.B2i32(9 < uint32(d-48)) == l)) == l {
		goto aT
	}
	h = d + 65248
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bh == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bh
	I = j + 8
	J = o
	goto k
aV:
	h = d - 65248
	goto b
aT:
	aZ = 0
	if base.B2i32(e&8 == aZ)|base.B2i32(d != 32) == aZ {
		goto aW
	}
	if e&48 == 0 {
		goto w
	}
	a0 = d - 65377
	a1 = base.B2i32(62 < uint32(a0))
	a2 = 65552
	if a1|base.B2i32(e&a2 != a2) == 0 {
		goto aX
	}
	a3 = 65568
	if a1|base.B2i32(e&a3 != a3) == 0 {
		goto aY
	}
	a4 = base.B2i32(62 < uint32(a0))
	a5 = 0
	if a4|base.B2i32(e&16 == a5) == a5 {
		goto aZ
	}
	if a4|base.B2i32(e&32 == 0) != 0 {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	h = b5 | 12288
	goto b
aW:
	h = 12288
	goto b
w:
	if e&64 == 0 {
		goto x
	}
	if d != 34 {
		goto a0
	}
	h = 8221
	goto b
aX:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[21]))))
	h = b2 | 12288
	goto b
aY:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d-65376)+uint32(_consts[22]))))
	h = b3 | 12288
	goto b
aZ:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	h = b4 | 12288
	goto b
f:
	h = q
	goto b
a1:
	q = 34
	goto f
y:
	h = 126
	goto b
z:
	h = 65507
	goto b
x:
	if e&3840 == 0 {
		goto A
	}
	a7 = e & 256
	w = 0
	if base.B2i32(base.B2i32(a7 == w)|(base.B2i32(d == 65340)|base.B2i32(d == 65287)|(base.B2i32(d == 65282)|base.B2i32(92 < uint32(d-65281)))) == w)|(base.B2i32(base.B2i32(e&512 == w)|base.B2i32(25 < uint32(d-65345))&base.B2i32(26 <= uint32(d-65313)) == w)|base.B2i32(base.B2i32(e&1024 == w)|base.B2i32(9 < uint32(d-65296)) == w)) != 0 {
		goto aV
	}
	a8 = 0
	if base.B2i32(e&2048 == a8)|base.B2i32(d != 12288) == a8 {
		goto a2
	}
	if base.B2i32(a7 == 0)|base.B2i32(d != 8722) != 0 {
		goto A
	}
	h = 45
	goto b
a0:
	if d == 8254 {
		goto z
	}
	a6 = 65509
	if d == 92 {
		q = a6
		goto f
	}
	if d == 126 {
		goto z
	}
	if d == 165 {
		q = a6
		goto f
	}
	if d != 39 {
		goto x
	}
	h = 8217
	goto b
A:
	if e&12288 == 0 {
		goto a3
	}
	a9 = 0
	if base.B2i32(e&4096 == a9)|base.B2i32(83 < uint32(d-12449)) == a9 {
		goto a4
	}
	bc = 0
	if base.B2i32(e&8192 == bc)|base.B2i32(82 < uint32(d-12353)) == bc {
		goto a5
	}
	switch d - 12289 {
	case 0:
		q = 65380
		goto f
	case 1:
		goto a6
	default:
	}
	switch d - 12300 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	switch d - 12443 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch d - 12539 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
a3:
	if e&32896 == 0 {
		goto B
	}
	bf = 0
	if base.B2i32(e&128 == bf)|base.B2i32(1 < uint32(d-12445))&base.B2i32(83 <= uint32(d-12353)) == bf {
		goto bd
	}
	if base.B2i32(e&32768 == 0)|base.B2i32(1 < uint32(d-12541))&base.B2i32(83 <= uint32(d-12449)) != 0 {
		goto B
	}
	h = d - 96
	goto b
a2:
	h = 32
	goto b
a4:
	ba = d << 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[24]))))
	if bb != 0 {
		goto be
	}
bf:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[25]))))
	h = b6 | 65280
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bb | 65280
	goto bf
a5:
	bd = d << 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[26]))))
	if be != 0 {
		goto bg
	}
bh:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[27]))))
	h = b7 | 65280
	goto b
bg:
	*(*int32)(unsafe.Add(a, uint32(aX))) = be | 65280
	goto bh
bb:
	h = 65381
	goto b
bc:
	h = 65392
	goto b
ba:
	h = 65439
	goto b
a9:
	h = 65438
	goto b
a8:
	h = 65379
	goto b
a7:
	h = 65378
	goto b
a6:
	h = 65377
	goto b
B:
	if e&16384 == 0 {
		goto bi
	}
	bg = 92
	switch d - 65507 {
	case 0:
		goto y
	case 1:
		goto bj
	case 2:
		q = bg
		goto f
	default:
	}
	if d == 8254 {
		goto y
	}
	if d == 65340 {
		q = bg
		goto f
	}
bj:
	switch d&-2 - 8216 {
	case 0:
		q = 39
		goto f
	default:
	case 4:
		goto a1
	}
bi:
	h = d
	goto b
bd:
	h = d + 96
	goto b
aU:
	I = j + 4
	J = o
	goto k
R:
	bl = 6
	goto S
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, e, A, B, C, D, E, F, l, f, G int32
	var H, I, J, K, n, o, L, N, p, q, d, r, s, t, u, O int32
	var v, w, x, P, y, z, c int32
	b = 0
	g = 92
	if base.B2i32(base.B2i32(l4&1 == b)|(base.B2i32(l0 == g)|base.B2i32(l0 == 39)|(base.B2i32(l0 == 34)|base.B2i32(uint32(g) < uint32(l0-33)))) == b)|(base.B2i32(base.B2i32(l4&2 == b)|base.B2i32(25 < uint32(l0&-33-65)) == b)|base.B2i32(base.B2i32(l4&4 == b)|base.B2i32(9 < uint32(l0-48)) == b)) == b {
		goto j
	}
	return l0 + 65248
k:
	return l0 - 65248
j:
	h = 0
	if base.B2i32(l4&8 == h)|base.B2i32(l0 != 32) == h {
		goto l
	}
	if l4&48 == 0 {
		goto b
	}
	i = l0 - 65377
	j = base.B2i32(62 < uint32(i))
	k = 65552
	if j|base.B2i32(l4&k != k) == 0 {
		goto m
	}
	l = 65568
	if j|base.B2i32(l4&l != l) == 0 {
		goto n
	}
	n = base.B2i32(62 < uint32(i))
	o = 0
	if n|base.B2i32(l4&16 == o) == o {
		goto o
	}
	if n|base.B2i32(l4&32 == 0) != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	return N | 12288
l:
	return 12288
b:
	if l4&64 == 0 {
		goto c
	}
	if l0 != 34 {
		goto p
	}
	return 8221
m:
	e = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto d
	}
	if l1 == 65438 {
		goto q
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(D)
		E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
		return E + 12290
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	return F | 12288
q:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) == 0 {
		goto r
	}
	if e != 19 {
		goto d
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	return 12532
r:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	return B + 12289
n:
	f = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto e
	}
	if l1 == 65438 {
		goto s
	}
	if base.B2i32(l1 != 65439)|base.B2i32(4 < uint32(l0-65418)) == 0 {
		I = 1
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
		J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
		return J + 12290
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	return K | 12288
s:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) != 0 {
		goto e
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	return H + 12289
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))))
	return L | 12288
a:
	return c
t:
	c = 34
	goto a
f:
	return 126
g:
	return 65507
c:
	if l4&3840 == 0 {
		goto h
	}
	q = l4 & 256
	d = 0
	if base.B2i32(base.B2i32(q == d)|(base.B2i32(l0 == 65340)|base.B2i32(l0 == 65287)|(base.B2i32(l0 == 65282)|base.B2i32(92 < uint32(l0-65281)))) == d)|(base.B2i32(base.B2i32(l4&512 == d)|base.B2i32(25 < uint32(l0-65345))&base.B2i32(26 <= uint32(l0-65313)) == d)|base.B2i32(base.B2i32(l4&1024 == d)|base.B2i32(9 < uint32(l0-65296)) == d)) != 0 {
		goto k
	}
	r = 0
	if base.B2i32(l4&2048 == r)|base.B2i32(l0 != 12288) == r {
		goto u
	}
	if base.B2i32(q == 0)|base.B2i32(l0 != 8722) != 0 {
		goto h
	}
	return 45
p:
	if l0 == 8254 {
		goto g
	}
	p = 65509
	if l0 == 92 {
		c = p
		goto a
	}
	if l0 == 126 {
		goto g
	}
	if l0 == 165 {
		c = p
		goto a
	}
	if l0 != 39 {
		goto c
	}
	return 8217
h:
	if l4&12288 == 0 {
		goto v
	}
	s = 0
	if base.B2i32(l4&4096 == s)|base.B2i32(83 < uint32(l0-12449)) == s {
		goto w
	}
	v = 0
	if base.B2i32(l4&8192 == v)|base.B2i32(82 < uint32(l0-12353)) == v {
		goto x
	}
	switch l0 - 12289 {
	case 0:
		c = 65380
		goto a
	case 1:
		goto y
	default:
	}
	switch l0 - 12300 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	switch l0 - 12443 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch l0 - 12539 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
v:
	if l4&32896 == 0 {
		goto i
	}
	y = 0
	if base.B2i32(l4&128 == y)|base.B2i32(1 < uint32(l0-12445))&base.B2i32(83 <= uint32(l0-12353)) == y {
		goto F
	}
	if base.B2i32(l4&32768 == 0)|base.B2i32(1 < uint32(l0-12541))&base.B2i32(83 <= uint32(l0-12449)) != 0 {
		goto i
	}
	return l0 - 96
u:
	return 32
w:
	t = l0 << 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))))
	if u != 0 {
		goto G
	}
H:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[25]))))
	return O | 65280
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u | 65280
	goto H
x:
	w = l0 << 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))))
	if x != 0 {
		goto I
	}
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))))
	return P | 65280
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x | 65280
	goto J
D:
	return 65381
E:
	return 65392
C:
	return 65439
B:
	return 65438
A:
	return 65379
z:
	return 65378
y:
	return 65377
i:
	if l4&16384 == 0 {
		goto K
	}
	z = 92
	switch l0 - 65507 {
	case 0:
		goto f
	case 1:
		goto L
	case 2:
		c = z
		goto a
	default:
	}
	if l0 == 8254 {
		goto f
	}
	if l0 == 65340 {
		c = z
		goto a
	}
L:
	switch l0&-2 - 8216 {
	case 0:
		c = 39
		goto a
	default:
	case 4:
		goto t
	}
K:
	return l0
F:
	return l0 + 96
}
func Fn5755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, ac, k, N, d, l, n, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, g, u, O, p, P, v, Q int32
	var w, at, R, x, S, q, T, y, U, z, au, V, A, W, r, X int32
	var B, Y, C, av, f, e, Z, D, E, aw, h, F, j, G, s, H int32
	var ax, ay, az, i, I, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, aa, a2, a3, a4, a5, a6, a7, a8, a9, ab, K, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, c int32
	t = l0 << 1
	if uint32(l0) <= 1119 {
		k = t + 22287312
		goto g
	}
	if uint32(l0+-8192) <= 4351 {
		k = t + 22273168
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		k = t + 22258320
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[28]))
	if l0 < L {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if ac <= l0 {
		goto j
	}
	k = (l0-L)<<1 + 22340240
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		d = N
		goto d
	}
j:
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 != 65340 {
		goto t
	}
	d = 8512
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l&15 != 1 {
		goto u
	}
	n = l & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	if l0 == 8419 {
		goto v
	}
	if l&65280 != 0 {
		goto w
	}
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, ap)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	g = 0
y:
	if base.B2i32(l0 != 35)&base.B2i32(9 < uint32(l0-48)) == 0 {
		goto z
	}
	if l0 == 169 {
		f = g
		e = 10204
		goto e
	}
	if l0 == 174 {
		f = g
		e = 10205
		goto e
	}
	if uint32(l0-8194) <= 4759 {
		goto A
	}
	if uint32(l0-126980) <= 1724 {
		goto B
	}
	if 1565 < uint32(l0-1042477) {
		goto c
	}
	V = l0 - 983040
	A = 14
	W = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = W
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= r {
		goto E
	}
	X = r + (A - 1)
	B = int32(uint32(X) >> 1)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X&-2)+uint32(_consts[30]))))
	if V < Y {
		goto F
	}
	if uint32(V) <= uint32(Y) {
		C = B
		goto k
	}
	r = B + 1
	goto D
s:
	d = 8780
	goto d
r:
	d = 8562
	goto d
q:
	d = 8561
	goto d
G:
	d = 8541
	goto d
H:
	d = 8514
	goto d
t:
	if l0 == 8741 {
		goto H
	}
	if l0 == 65293 {
		goto G
	}
	if l0 != 165 {
		d = 0
		goto d
	}
	d = 8559
	goto d
b:
	m.StepsLeft = b
	return c
f:
	c = 0
	goto b
h:
	G = 0
	if base.B2i32(F&base.B2i32(41376 < h) == G)&base.B2i32(G < h) == G {
		goto I
	}
	if uint32(h) <= 127 {
		ab = h
		goto l
	}
	i = h
J:
	if uint32(i-161) <= 62 {
		goto K
	}
	if 32382 < uint32(i) {
		goto f
	}
	if j&65280 != 512 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	aa = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, int32(uint32(i)>>8), a2)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		c = aa
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i&127, a6)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		goto f
	}
	c = aa
	goto b
c:
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if E&255 != D {
		h = d
		F = D
		j = E
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aw != 0 {
		goto f
	}
	h = d
	F = D
	j = E
	goto h
e:
	Z = base.I32_div_s(e, int32(94))
	h = Z<<8 + 8448 | (e + Z*-94 + 33) - 5632
	F = 0
	j = f
	goto h
u:
	g = l
	goto y
v:
	if o == 35 {
		f = n
		e = 9660
		goto e
	}
	if o == 48 {
		f = n
		e = 10288
		goto e
	}
	f = n
	e = o + 10101
	goto e
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, 27, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, 40, ah)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 66, al)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		goto c
	}
	goto x
a:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g | 1
	goto c
A:
	u = 112
	O = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u <= p {
		goto P
	}
	P = p + (u - 1)
	v = int32(uint32(P) >> 1)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P&-2)+uint32(_consts[31]))))
	if l0 < Q {
		goto Q
	}
	if uint32(l0) <= uint32(Q) {
		w = v
		goto m
	}
	p = v + 1
	goto O
R:
	if w < 0 {
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[32]))))
	f = g
	e = at
	goto e
m:
	goto R
P:
	w = -1
	goto m
Q:
	u = v
	O = p
	goto N
B:
	R = l0 - 65536
	x = 508
	S = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = S
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x <= q {
		goto U
	}
	T = q + (x - 1)
	y = int32(uint32(T) >> 1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T&-2)+uint32(_consts[33]))))
	if R < U {
		goto V
	}
	if uint32(R) <= uint32(U) {
		z = y
		goto n
	}
	q = y + 1
	goto T
W:
	if z < 0 {
		goto c
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[34]))))
	f = g
	e = au
	goto e
n:
	goto W
U:
	z = -1
	goto n
V:
	x = y
	S = q
	goto S
X:
	if C < 0 {
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[35]))))
	f = g
	e = av
	goto e
k:
	goto X
E:
	C = -1
	goto k
F:
	A = B
	W = r
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto f
i:
	m.StepsLeft = b
	return -1
l:
	if j&65280 != 0 {
		goto Z
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, ab, bm)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 <= bo {
		goto Y
	}
	goto i
p:
	ab = 0
	goto l
I:
	s = 11553
	H = 22340704
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 11647 {
		goto ab
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if ax != l0 {
		goto ac
	}
	if l0 != 0 {
		i = s
		goto J
	}
	goto p
ab:
	if l0 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ay = Fn5875(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		goto i
	}
	goto f
ac:
	s = s + 1
	H = H + 2
	goto aa
K:
	if j&65280 != 256 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i&127, aM)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto i
	}
	goto f
ad:
	I = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, 27, aA)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		c = I
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 40, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		c = I
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, 73, aI)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		c = I
		goto b
	}
	goto ae
L:
	J = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, 27, aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		c = J
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 36, aU)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		c = J
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, 66, aY)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		c = J
		goto b
	}
	goto M
Z:
	K = -1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 27, ba)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		c = K
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, 40, be)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg < 0 {
		c = K
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, 66, bi)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk < 0 {
		c = K
		goto b
	}
	goto o
	goto o
}
func Fn6226(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, aj, b, D, e, f, d, E, r, ak, al, am, q, F, s, G int32
	var H, an, t, I, J, u, K, L, ao, l, v, ap, aq, i, ar, as int32
	var j, at, w, N, au, av, aw, ax, ay, n, O, az, P, aA, aB, k int32
	var Q, aC, R, aD, aE, aF, S, T, aG, aH, U, aI, aJ, aK, aL, aM int32
	var V, aN, aO, aP, W, aQ, aR, h, aS, aT, x, X, Y, g, o, y int32
	var Z, aU, aa, aV, ab, z, ac, aW, ad, aX, aY, aZ, ae, af, A, ag int32
	var B, ah, a0, C, a1, a2, a3, a4, ai int32
	var a5 int64
	_, _, _ = aN, aQ, aS
	p = 0
	aj = m.G0
	b = aj - 240
	m.G0 = b
	D = -1
	e = p
	f = p
	d = p
	E = p
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 1 {
		goto i
	}
	if l0 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	ak = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ai = al
l:
	m.G0 = b + 240
	m.StepsLeft = c
	return ai
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto m
a:
	aZ = int32(m.ExcTag)
	a5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aZ == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	m.StepsLeft = c
	return 0
g:
	Z = 0
	if y == Z {
		goto q
	}
	ab = Z
	z = d
r:
	*(*int32)(unsafe.Add(a, _consts[37])) = o
	if g == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac&64 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = aW - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto c
	}
	if ac&128 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn9526(m, g)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	if y == 0 {
		ai = ab
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	m.StepsLeft = c - 1
	Fn12096(m)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
i:
	g = e
	o = f
	y = E
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	q = r + 16
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 0 {
		goto v
	}
	G = s - 1
	H = G + q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != 47 {
		s = G
		goto u
	}
	t = H
w:
	if t != 0 {
		goto x
	}
	I = q
y:
	J = I
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	u = Fn26295(m, J, 8564508)
	a = m.M
	c = m.StepsLeft
	K = 0
	if u == K {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if L != 46 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	ao = Fn26295(m, q, 8998807)
	a = m.M
	c = m.StepsLeft
	l = 0
	if ao != 0 {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	v = 0
	m.StepsLeft = c - 1
	ap = Fn6191(m, q, F, v, v, b+224, v)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		h = l
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+236)))
	if ar&96 != 0 {
		goto D
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+170)))
	if aH&240 == 0 {
		h = l
		goto b
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4316
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4317
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+237)))
	if aJ&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(i)+180))
	W = 0
	m.StepsLeft = c - 1
	aQ = Fn9447(m, aP, W, W)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = l
b:
	aS = 75658232
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	x = b + 16
	*(*int32)(unsafe.Add(a, _consts[37])) = x
	X = b + 12
	Y = 0
	if 0|base.B2i32(X == Y) == Y {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto t
	}
	goto k
v:
	t = 0
	goto w
x:
	I = t + 1
	goto y
A:
	h = 0
	goto b
B:
	if L != 0 {
		J = u + 5
		goto z
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8571044
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	m.StepsLeft = c - 1
	j = Fn12088(m, 4096, 8523670, b)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	w = b + 184
	N = 0
	base.MemoryFill(m, w, N, int32(40))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 == N {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = c - 1
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		h = j
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+204))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if O&64 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto e
	}
	if O&128 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn9526(m, n)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto d
	}
	if Q&128 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	Fn9526(m, k)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aF != 2 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32))(m, T)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	base.MemoryCopy(m, l0, b+184, int32(40))
	h = j
	goto b
G:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
	goto H
I:
	m.StepsLeft = c - 1
	Fn26300(m, n)
	a = m.M
	c = m.StepsLeft
	goto e
J:
	m.StepsLeft = c - 1
	Fn26300(m, k)
	a = m.M
	c = m.StepsLeft
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+232))
	aM = *(*int32)(unsafe.Add(a, uint32(aK+aL*12)))
	V = 0
	m.StepsLeft = c - 1
	aN = Fn9447(m, aM, V, V)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = l
	goto b
K:
	g = h
	o = aT
	y = K
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	goto K
q:
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g
	aU = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	aa = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ab = aa
	z = aa
	goto r
s:
	m.StepsLeft = c - 1
	Fn26300(m, g)
	a = m.M
	c = m.StepsLeft
	goto c
o:
	ae = int32(a5)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 12
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.B2i32(ah == B)|base.B2i32(ag == B) == B {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if C != 0 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn26062(m, A, af)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a0 == ag {
		goto O
	}
	C = 0
P:
	goto M
O:
	C = ah
	goto P
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	D = C
	e = a1
	f = a2
	d = a3
	E = af
	goto h
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bc, c, bd, be, at, au, bf, X, K, w, bg, j, Y, L, av int32
	var x, Z, aw, ax, ay, y, bh, az, bi, z, N, p, bj, k, aa, aA int32
	var aB, bk, ab, O, aC, A, ac, aD, aE, f, bl, bm, ad, ae, bn, af int32
	var bo, bp, bq, br, ag, g, bs, bt, bu, bv, bw, h, bx, by, bz, aF int32
	var bA, bB, aG, bC, l, bD, bE, bF, aH, aI, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, aJ, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var B, q, b1, aK, b2, b3, b4, P, Q, r, b5, n, ah, aL, aM, b6 int32
	var ai, R, aN, C, aj, aO, aP, s, b7, D, ak, S, aQ, aR, aS, aT int32
	var aU, aV, aW, E, T, U, b8, b9, ca, cb, cc, o, cd, ce, cf, al int32
	var F, i, cg, t, am, aX, ch, an, aY, aZ, G, ci, ao, H, cj, a0 int32
	var ap, e, d, I, a1, a2, aq, ck, a3, V, a4, cl, cm, a5, a6, a7 int32
	var a8, a9, cn, co, cp, cq, W, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, u, cJ, cK, v, J, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, ba int32
	var ar, bb, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	_, _, _, _, _, _, _, _, _, _ = bd, bq, bt, bA, bN, bV, ci, cl, co, cR
	as = 0
	bc = m.G0
	c = bc - 1376
	m.G0 = c
	m.StepsLeft = b - 1
	bd = Fn9447(m, l1, as, as)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = l0 + 200
	au = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if au != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	switch X - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	if uint32(X-16) < 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 3
m:
	z = c + 80
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(z))) = -4942790177982912921
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = c + 352
	m.StepsLeft = b - 1
	p = Fn9434(m, l1, N, 1024)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn26536(m, c+288, c+80, 32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bm)
	cU = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cX
	v = f
	J = 32
c:
	m.StepsLeft = b - 1
	cL = Fn6290(m, v+16, J, at)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = cL
	ba = v
r:
	m.G0 = c + 1376
	m.StepsLeft = b
	return ba
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn9526(m, au)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	goto j
b:
	ba = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn16632(m, g)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16240(m, h)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, l)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cQ + 16
	m.StepsLeft = b - 1
	cR = Fn12086(m, l2, 0, 9042667, c+32)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
k:
	al = c + 80
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = c + 352
	m.StepsLeft = b - 1
	i = Fn9434(m, l1, F, 1024)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if i != 0 {
		goto u
	}
	e = c + 288
	d = c + 80
	I = c + 104
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = 63
	aq = a1 & a2
	ck = 128
	*(*uint8)(unsafe.Add(a, uint32(I+aq))) = uint8(ck)
	a3 = aq + 1
	V = aq ^ a2
	if 7 < uint32(V) {
		goto v
	}
	if V != 0 {
		goto w
	}
x:
	a4 = 64
	m.StepsLeft = b - 1
	cl = Fn8096(m, d, I, a4)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = 0
	a6 = a4
	a7 = cm
y:
	a8 = a6 - 8
	if a8 != 0 {
		goto z
	}
A:
	a9 = a7 << 3
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cn
	m.StepsLeft = b - 1
	co = Fn8096(m, d, I, 64)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = 8
	cr = int32(uint32(cq) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cr)
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cs)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = int32(uint32(cv) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cB = int32(uint32(cA) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cG = int32(uint32(cF) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cI)
	m.StepsLeft = b - 1
	Fn26271(m, d, 152)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(cK)
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = c1
	v = u
	J = 16
	goto c
l:
	P = c + 80
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(P))) = -1167088121787636991
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = c + 352
	m.StepsLeft = b - 1
	r = Fn9434(m, l1, Q, 1024)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if r != 0 {
		goto C
	}
	s = c + 80
	b7 = m.G0
	D = b7 - 16
	m.G0 = D
	ak = *(*int32)(unsafe.Add(a, uint32(s)+20))
	S = 16711935
	aQ = 8
	aR = 24
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = base.I32_rotr(ak&S, aQ) | base.I32_rotr(ak, aR)&S
	aS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = base.I32_rotr(aS&S, aQ) | base.I32_rotr(aS, aR)&S
	aT = 56
	aU = int32(uint32(ak)>>3) & 63
	if uint32(aU) < uint32(aT) {
		goto D
	}
	aV = 120
E:
	m.StepsLeft = b - 1
	Fn8151(m, s, 23201040, aV-aU)
	a = m.M
	b = m.StepsLeft
	aW = 8
	m.StepsLeft = b - 1
	Fn8151(m, s, D+aW, aW)
	a = m.M
	b = m.StepsLeft
	E = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 20 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn26271(m, s, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + 16
	m.StepsLeft = b - 1
	o = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(ce)
	cY = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cZ
	cf = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cf
	v = o
	J = 20
	goto c
o:
	switch X - 17 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	ad = 58548012
e:
	ae = *(*int32)(unsafe.Add(a, _consts[41]))
	if ae != 0 {
		goto J
	}
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 16
	m.StepsLeft = b - 1
	bq = Fn12086(m, l2, 0, 8696839, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn26537(m, c+80, 7640891576956012808, -4942790177534073029, 4354685564936845355, -6534734903238641935, 5840696475078001361, -7276294671716946913, 2270897969802886507, 6620516959819538809)
	a = m.M
	b = m.StepsLeft
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + 352
	m.StepsLeft = b - 1
	w = Fn9434(m, l1, K, 1024)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if w != 0 {
		goto M
	}
	ay = c + 288
	m.StepsLeft = b - 1
	Fn26538(m, ay, c+80, 64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn9556(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	az = 64
	base.MemoryCopy(m, y+16, ay, az)
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+80)) = uint8(bi)
	v = y
	J = az
	goto c
M:
	j = c + 80
	ar = *(*int64)(unsafe.Add(a, uint32(j)+64))
	bb = ar + base.I64_extend_i32_u(w)<<3
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = bb
	Y = int32(uint32(base.I32_wrap_i64(ar))>>3) & 127
	if uint64(bb) < uint64(ar) {
		goto N
	}
O:
	L = 128 - Y
	if uint32(w) < uint32(L) {
		goto P
	}
	av = c + 160
	if L != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn4014(m, j, av)
	a = m.M
	b = m.StepsLeft
	x = L
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(x+127) {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4014(m, j, K+x)
	a = m.M
	b = m.StepsLeft
	x = x + 128
	goto S
N:
	cT = *(*int64)(unsafe.Add(a, uint32(j)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = cT + 1
	goto O
f:
	ax = w - Z
	if ax != 0 {
		goto U
	}
V:
	goto L
P:
	Z = 0
	aw = Y
	goto f
Q:
	base.MemoryCopy(m, Y+av, K, L)
	goto R
T:
	Z = x
	aw = 0
	goto f
U:
	base.MemoryCopy(m, j+aw+80, K+Z, ax)
	goto V
q:
	k = c + 80
	aa = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aA = 3
	aB = aa + p<<(uint(aA)%32)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aB
	bk = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bk + base.B2i32(uint32(aB) < uint32(aa)) + int32(uint32(p)>>29)
	ab = int32(uint32(aa)>>(uint(aA)%32)) & 63
	O = 64 - ab
	if uint32(p) < uint32(O) {
		goto W
	}
	aC = c + 120
	if O != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn4008(m, k, aC)
	a = m.M
	b = m.StepsLeft
	A = O
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(A+63) {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4008(m, k, N+A)
	a = m.M
	b = m.StepsLeft
	A = A - -64
	goto Z
g:
	aE = p - ac
	if aE != 0 {
		goto ab
	}
ac:
	goto p
W:
	ac = 0
	aD = ab
	goto g
X:
	base.MemoryCopy(m, ab+aC, N, O)
	goto Y
aa:
	ac = A
	aD = 0
	goto g
ab:
	base.MemoryCopy(m, k+aD+40, N+ac, aE)
	goto ac
H:
	ad = 58548276
	goto e
I:
	ad = 58548804
	goto e
ad:
	ag = 0
	m.StepsLeft = b - 1
	g = Fn17322(m, af, ag, 9104394, ag, ag, 135)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn15221(m, af)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if g == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	h = Fn16239(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if h == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aG = Fn16654(m, g)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG
	m.StepsLeft = b - 1
	l = Fn9574(m, aG+1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bE = Fn16245(m, h, ad)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto s
	}
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = c + 352
	m.StepsLeft = b - 1
	aI = Fn9434(m, l1, aH, 1024)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aI == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bH = Fn16247(m, h, aH, aI)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn16632(m, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16240(m, h)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, l)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM + 16
	m.StepsLeft = b - 1
	bN = Fn12086(m, l2, 0, 9042720, c - -64)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
J:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	af = Fn15266(m, ae+16, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if af != 0 {
		goto ad
	}
	goto K
ae:
	m.StepsLeft = b - 1
	bv = Fn9583(m, 8404827)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv
	goto b
af:
	m.StepsLeft = b - 1
	Fn16632(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz + aF
	m.StepsLeft = b - 1
	bA = Fn12086(m, l2, 0, 9042667, c+aF)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
ah:
	aJ = 0
	m.StepsLeft = b - 1
	bP = Fn16657(m, h, l, c+80, g, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bX))) = uint8(bY)
	m.StepsLeft = b - 1
	Fn16632(m, g)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16240(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	q = Fn9574(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aK = q + 16
	if B != 0 {
		goto aj
	}
ak:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aK))) = uint8(b2)
	m.StepsLeft = b - 1
	Fn9526(m, l)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	v = q
	J = b4
	goto c
ai:
	m.StepsLeft = b - 1
	Fn16632(m, g)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16240(m, h)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, l)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU + 16
	m.StepsLeft = b - 1
	bV = Fn12086(m, l2, 0, 8696901, c+48)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
aj:
	base.MemoryCopy(m, aK, l, B)
	goto ak
C:
	n = c + 80
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aL = 3
	aM = ah + r<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b6 + base.B2i32(uint32(aM) < uint32(ah)) + int32(uint32(r)>>29)
	ai = int32(uint32(ah)>>(uint(aL)%32)) & 63
	R = 64 - ai
	if uint32(r) < uint32(R) {
		goto al
	}
	aN = c + 108
	if R != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn8153(m, n, aN)
	a = m.M
	b = m.StepsLeft
	C = R
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(C+63) {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn8153(m, n, Q+C)
	a = m.M
	b = m.StepsLeft
	C = C - -64
	goto ao
h:
	aP = r - aj
	if aP != 0 {
		goto aq
	}
ar:
	goto B
al:
	aj = 0
	aO = ai
	goto h
am:
	base.MemoryCopy(m, ai+aN, Q, R)
	goto an
ap:
	aj = C
	aO = 0
	goto h
aq:
	base.MemoryCopy(m, n+aO+28, Q+aj, aP)
	goto ar
D:
	aV = aT
	goto E
G:
	T = c + 288 + E
	U = s + E
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b8)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	cb = int32(uint32(ca) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(cc)
	E = E + 4
	goto F
u:
	t = c + 80
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = (am + i) & 536870911
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ch + base.B2i32(uint32(aX) < uint32(am)) + int32(uint32(i)>>29)
	an = am & 63
	if an != 0 {
		goto as
	}
	ao = F
	H = i
at:
	if uint32(H) < 64 {
		goto au
	}
	m.StepsLeft = b - 1
	cj = Fn8096(m, t, ao, H&-64)
	a = m.M
	b = m.StepsLeft
	a0 = cj
	ap = H & 63
av:
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, c+104, a0, ap)
d:
	goto t
as:
	aY = c + 104
	aZ = aY + an
	G = 64 - an
	if uint32(i) < uint32(G) {
		goto aw
	}
	if G != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	ci = Fn8096(m, t, aY, 64)
	a = m.M
	b = m.StepsLeft
	ao = F + G
	H = i - G
	goto at
aw:
	if i == 0 {
		goto d
	}
	base.MemoryCopy(m, aZ, F, i)
	goto d
ax:
	base.MemoryCopy(m, aZ, F, G)
	goto ay
au:
	a0 = ao
	ap = H
	goto av
v:
	a5 = a3
	a6 = V
	a7 = a1
	goto y
w:
	base.MemoryFill(m, a3+I, int32(0), V)
	goto x
z:
	base.MemoryFill(m, a5+I, int32(0), a8)
	goto A
}
func Fn7536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aS, c, N, aT, A, B, aU, O, aV, aW, ae, aX, aY, aZ, a0 int32
	var P, af, a1, a2, ag, ah, ai, a3, a4, aj, a5, ak, al, am, a6, p int32
	var a7, an, Q, ao, k, R, C, ap, aq, S, D, E, T, U, ar, a8 int32
	var F, d, l, as, q, a9, at, au, G, V, H, ba, av, aw, ax, I int32
	var W, J, bb, ay, az, X, e, K, bc, bd, Y, aA, be, bf, bg, bh int32
	var bi, bj, bk, f, bl, bm, r, aB, Z, bn, aC, bo, aD, aE, aF, s int32
	var aa, aG, bp, g, bq, aH, h, t, i, br, aI, aJ, bs, n, ab, bt int32
	var bu, bv, aK, aL, aM, u, ac, L, bw, bx, by, o, bz, bA, bB, v int32
	var aN, ad, bC, aO, bD, aP, aQ, aR, bE, bF, w, x, y, z, bG int32
	var bH int64
	j = 0
	aS = m.G0
	c = aS - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-5) <= 4294967292 {
		goto n
	}
	A = l0 + 48
	B = 9
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU != 7 {
		goto o
	}
	O = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 4 {
		goto p
	}
	ae = 2
	m.StepsLeft = b - 1
	aX = Fn9638(m, O, c+12, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto g
	}
	w = O
	x = j
	y = ae
	z = B
c:
	m.StepsLeft = b - 1
	Fn9614(m, z, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn9613(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		w = j
		x = j
		y = j
		z = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
o:
	w = A
	x = 6
	y = 1
	z = B
	goto c
g:
	if N == 2 {
		goto q
	}
	P = l0 + 80
	af = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - af {
	case 0:
		ag = af
		ah = j
		goto h
	default:
	case 3:
		goto r
	}
	ai = 3
	m.StepsLeft = b - 1
	a3 = Fn9638(m, P, c+8, ai)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto s
	}
	aj = 0
t:
	if N != 4 {
		p = 0
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch a5 - 2 {
	case 0:
		goto u
	case 1:
		p = 1
		goto d
	default:
	}
	ak = 4
	al = l0 + 96
	m.StepsLeft = b - 1
	am = Fn9635(m, al, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if am == 2 {
		w = al
		x = 2
		y = ak
		z = B
		goto c
	}
	p = base.B2i32(am != 0)
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if aj == 0 {
		k = an
		R = p
		goto v
	}
	Q = an
	ao = p
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	k = Q
	R = ao
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < C {
		goto x
	}
	if C < 0 {
		goto y
	}
	D = C
z:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 0 {
		goto A
	}
	if uint32(E+D) <= uint32(k) {
		U = E
		goto B
	}
	T = k - D
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	U = T
B:
	if U <= 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ar = Fn11440(m, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(F)+16))
	l = *(*int32)(unsafe.Add(a, uint32(F)+20))
	as = *(*int32)(unsafe.Add(a, uint32(F)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if a9&4 != 0 {
		goto E
	}
	if as == l {
		goto F
	}
	ax = l * 24
	I = d
	W = ax
	J = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		X = d + ax
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if bb != 0 {
		goto H
	}
	ay = J
I:
	az = 24
	I = I + az
	W = W - az
	J = ay
	goto G
p:
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	goto g
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	Q = a0
	ao = 0
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	aj = ag
	goto t
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	ag = 0
	ah = a2
	goto h
s:
	w = P
	x = 1
	y = ai
	z = B
	goto c
u:
	p = 0
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013224
	goto b
y:
	ap = k + C
	aq = 0
	if aq < ap {
		goto J
	}
	S = aq
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	D = S
	goto z
J:
	S = ap
	goto K
A:
	T = k - D + E
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013224
	goto b
f:
	aa = 0
	aG = d + l<<4
	if R&(base.B2i32(q != aa)|at) == aa {
		goto L
	}
	u = s
	ac = (s - d) >> 4
	L = aa
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aG {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bw != 0 {
		goto N
	}
	aR = L
O:
	u = u + 16
	ac = ac + 1
	L = aR
	goto M
E:
	at = base.B2i32(as != l)
	if at == 0 {
		goto P
	}
	au = l << 4
	G = d
	V = au
	H = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		s = d + au
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if ba != 0 {
		goto R
	}
	av = H
S:
	aw = 16
	G = G + aw
	V = V - aw
	H = av
	goto Q
P:
	s = d + q<<4
	goto f
R:
	if !(q <= H) {
		av = H + 1
		goto S
	}
	s = G
	goto f
e:
	e = X
	K = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d+l*24 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bc != 0 {
		goto U
	}
	aF = K
V:
	e = e + 24
	K = aF
	goto T
F:
	X = d + q*24
	goto e
H:
	if !(q <= J) {
		ay = J + 1
		goto I
	}
	X = I
	goto e
U:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd <= K {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if aA != 0 {
		goto W
	}
	if R != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bj = Fn11486(m, Y, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = bj
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bl == 0 {
		goto j
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(bm != 10)|base.B2i32(aB != 1) == 0 {
		goto Y
	}
	aD = aB
	aE = r
Z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
j:
	aF = K + 1
	goto V
W:
	m.StepsLeft = b - 1
	be = Fn11471(m, Y, aA, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
	goto i
X:
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bh = Fn11484(m, Y, bg, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto i
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if aC&65280 == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aD = bo
	aE = Z
	goto Z
k:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	bF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bF + (i - bE)
	goto b
L:
	m.StepsLeft = b - 1
	Fn11446(m, ar)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = s
	t = bq + aH<<4
	i = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aG {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(br) <= uint32(i) {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aI != 0 {
		goto ab
	}
	aL = t
	aM = i
ac:
	h = h + 16
	t = aL
	i = aM
	goto aa
ab:
	if aI != 10 {
		n = h
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bs != 1 {
		n = h
		goto l
	}
	n = aJ + 8
l:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bt != 0 {
		goto ad
	}
	aK = ab
ae:
	bH = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	aL = t + 16
	aM = i + 1
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = bv
	goto ae
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx <= L {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn11484(m, by, ac, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bA == 0 {
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(bB != 10)|base.B2i32(aN != 1) == 0 {
		goto af
	}
	aP = aN
	aQ = v
ag:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
m:
	aR = L + 1
	goto O
af:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if aO&65280 == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	aP = bD
	aQ = ad
	goto ag
}
func Fn7543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, e, C, Y, aI, Z, D, aa, aJ, r, aK, ab, ac, ad, aL int32
	var ae, s, c, f, t, aM, aN, af, ag, E, d, ah, u, aO, aP, aQ int32
	var ai, i, aj, ak, v, aR, aS, aT, aU, p, q, aV, aW, F, aX, al int32
	var G, H, I, am, an, ao, J, ap, K, aY, aZ, a0, a1, a2, a3, a4 int32
	var L, a5, a6, a7, aq, a8, a9, g, ba, N, ar, as, bb, bc, bd, w int32
	var x, O, be, bf, n, o, y, at, P, z, bg, bh, bi, j, au, av int32
	var aw, bj, bk, bl, Q, ax, ay, A, bm, bn, R, h, az, B, bo, bp int32
	var bq, aA, k, aB, aC, S, aD, br, aE, aF, aG, bs, bt, bu, bv, bw int32
	var T, bx, by, bz, U, V, W, X, bA int32
	var bB, bC, bD, bE float64
	_, _ = a6, by
	l = 0
	aH = m.G0
	e = aH - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-4) <= 4294967292 {
		goto p
	}
	D = l0 + 48
	aa = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ != 7 {
		goto q
	}
	if C == 1 {
		ae = l
		goto i
	}
	r = l0 - -64
	if C != 3 {
		s = l
		c = r
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aK - 2 {
	case 0:
		ae = r
		goto i
	case 1:
		s = 1
		c = r
		goto e
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	ad = Fn9635(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ad == 2 {
		U = ac
		V = 2
		W = ab
		X = aa
		goto f
	}
	s = base.B2i32(ad != 0)
	c = r
e:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn11440(m, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	m.StepsLeft = b - 1
	Fn11446(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = 4
	as = ba + N<<(uint(ar)%32)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bb&ar == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc != bd {
		goto j
	}
	w = as
	x = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 4
	w = w + 16
	x = x + 1
	goto t
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn9614(m, X, W, 0, V, U)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn9613(m, Y, 3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		Z = 0
		U = Z
		V = Z
		W = l
		X = Y
		goto f
	}
a:
	m.StepsLeft = b
	return
q:
	U = D
	V = 6
	W = 1
	X = aa
	goto f
i:
	s = 0
	c = ae
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013224
	goto d
v:
	R = af
	h = ag
	az = l
	B = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bo&4 != 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aA = bq
	k = bp
	aB = B
	aC = h + 24
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 0 {
		goto g
	}
	if S == 10 {
		goto z
	}
	aE = h
	aF = S
A:
	aG = aF & 255
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aG != bs {
		goto g
	}
	if 4 <= uint32(aG) {
		goto B
	}
C:
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	T = 4
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	by = Fn11486(m, bx, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	R = R - 1
	h = aC
	az = k
	B = aB
	goto w
s:
	m.StepsLeft = b - 1
	aM = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto v
	}
	E = af
	d = ag
	ah = l
	u = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aO&4 != 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aQ
	i = aP
	aj = u
	ak = d + 24
G:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aR - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
h:
	m.StepsLeft = b - 1
	a0 = Fn11900(m, c, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
b:
	E = E - 1
	d = ak
	ah = i
	u = aj
	goto E
F:
	ai = u
	i = ah
	aj = u + 1
	ak = d + 16
	goto G
c:
	if i != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	L = 4
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a6 = Fn11486(m, a5, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
L:
	bE = *(*float64)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(bE, base.F64_convert_i32_s(a2)) != 0 {
		goto b
	}
	goto c
J:
	if v != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == q {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if aV <= 57 {
		goto M
	}
N:
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if F != aX {
		goto b
	}
	al = 16
	G = 0
	if F == G {
		K = G
		goto m
	}
	H = p + al
	I = q + al
	am = F
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an == ao {
		goto P
	}
	K = an - ao
m:
	if K == 0 {
		goto c
	}
	goto b
I:
	switch v - 4 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto h
	}
H:
	switch v - 4 {
	case 0:
	case 1:
		goto L
	default:
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == aT {
		goto c
	}
	goto b
Q:
	bD = *(*float64)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bD, base.F64_convert_i32_s(aU)) != 0 {
		goto c
	}
	goto b
R:
	bB = *(*float64)(unsafe.Add(a, uint32(c)))
	bC = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bB, bC) != 0 {
		goto c
	}
	goto b
S:
	m.StepsLeft = b - 1
	aY = Fn11931(m, p, q)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto c
	}
	goto b
M:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if aW < 58 {
		goto S
	}
	goto N
P:
	J = 1
	ap = am - J
	if ap != 0 {
		H = H + J
		I = I + J
		am = ap
		goto O
	}
	K = G
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a3&64 != 0 {
		L = 6
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
	L = 262
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bn + (A - bm)
	goto d
u:
	A = N + t
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	be = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	n = as
	o = bf
	y = N
	at = 0
	P = be
	z = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		A = y
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bg&4 != 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	j = bh
	au = z
	av = bi
	aw = o + 24
V:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bj != 0 {
		goto W
	}
	ax = n
	ay = y
X:
	n = ax
	o = aw
	y = ay
	at = j
	P = P - 1
	z = au
	goto T
U:
	j = at
	au = z + 1
	av = z
	aw = o + 16
	goto V
W:
	if j != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	Q = 4
o:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	ax = n + 16
	ay = y + 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bk&64 != 0 {
		Q = 6
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
	Q = 262
	goto o
x:
	aA = B
	k = az
	aB = B + 1
	aC = h + 16
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	aE = aD + 8
	aF = br
	goto A
B:
	m.StepsLeft = b - 1
	bt = Fn11906(m, c, aE)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto g
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bv&64 != 0 {
		T = 6
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
	T = 262
	goto k
}
func Fn7821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, aQ, c, aR, aS, ak, al, aT, j, aU, aV, B, aW, aX, aY int32
	var aZ, g, am, R, an, S, p, q, T, a0, a1, ao, ap, aq, C, D int32
	var a2, a3, a4, ar, U, as, V, r, s, W, a5, a6, at, au, av, E int32
	var F, a7, a8, a9, aw, X, ax, Y, t, u, Z, ba, bb, ay, az, aA int32
	var G, H, bc, bd, be, I, aB, aC, aa, v, w, ab, bf, bg, aD, aE int32
	var aF, J, K, bh, bi, bj, aG, L, bk, h, bl, bm, bn, bo, aH, ac int32
	var N, bp, bq, O, x, br, bs, bt, i, l, bu, bv, bw, bx, e, ad int32
	var by, bz, bA, bB, aI, bC, bD, bE, bF, bG, k, aJ, bH, bI, bJ, bK int32
	var P, aK, bL, bM, bN, bO, bP, bQ, bR, bS, y, ae, bT, bU, bV, af int32
	var bW, ag, bX, bY, Q, n, ah, bZ, b0, b1, b2, d, ai, b3, b4, b5 int32
	var b6, aL, b7, aM, b8, b9, aj, ca, cb, z, cc, cd, ce, o int32
	var aN, aO, aP int64
	f = l2
	A = 0
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	if l1 == A {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aR == 7 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8551841, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = A
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
l:
	ak = 46
	m.StepsLeft = b - 1
	al = Fn26278(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aT == ak {
		goto u
	}
	j = 0
v:
	if j == 0 {
		o = A
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn9344(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		o = A
		goto b
	}
	B = j + 1
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aY = Fn9559(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = aY
x:
	am = 8746035
	R = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == R {
		C = am
		D = R
		goto e
	}
	S = j + 2
	p = am
	q = an
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T == 0 {
		goto z
	}
	if q == T {
		goto m
	}
	m.StepsLeft = b - 1
	a0 = Fn26168(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn26168(m, T)
	a = m.M
	b = m.StepsLeft
	if a0 == a1 {
		goto m
	}
	C = p
	D = q
e:
	m.StepsLeft = b - 1
	a2 = Fn26168(m, D)
	a = m.M
	b = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	m.StepsLeft = b - 1
	a4 = Fn26168(m, a3)
	a = m.M
	b = m.StepsLeft
	if a2-a4 == 0 {
		L = 1
		goto f
	}
	ar = 8746595
	U = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if as == U {
		E = ar
		F = U
		goto g
	}
	V = j + 2
	r = ar
	s = as
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 0 {
		goto B
	}
	if s == W {
		goto n
	}
	m.StepsLeft = b - 1
	a5 = Fn26168(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a6 = Fn26168(m, W)
	a = m.M
	b = m.StepsLeft
	if a5 == a6 {
		goto n
	}
	E = r
	F = s
g:
	m.StepsLeft = b - 1
	a7 = Fn26168(m, F)
	a = m.M
	b = m.StepsLeft
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	m.StepsLeft = b - 1
	a9 = Fn26168(m, a8)
	a = m.M
	b = m.StepsLeft
	if a7-a9 == 0 {
		L = 2
		goto f
	}
	aw = 8746011
	X = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ax == X {
		G = aw
		H = X
		goto h
	}
	Y = j + 2
	t = aw
	u = ax
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z == 0 {
		goto D
	}
	if u == Z {
		goto o
	}
	m.StepsLeft = b - 1
	ba = Fn26168(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn26168(m, Z)
	a = m.M
	b = m.StepsLeft
	if ba == bb {
		goto o
	}
	G = t
	H = u
h:
	m.StepsLeft = b - 1
	bc = Fn26168(m, H)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	m.StepsLeft = b - 1
	be = Fn26168(m, bd)
	a = m.M
	b = m.StepsLeft
	if bc-be == 0 {
		L = 3
		goto f
	}
	I = 0
	aB = 8746571
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aC == I {
		J = aB
		K = I
		goto i
	}
	aa = j + 2
	v = aB
	w = aC
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ab == 0 {
		goto F
	}
	if w == ab {
		goto p
	}
	m.StepsLeft = b - 1
	bf = Fn26168(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bg = Fn26168(m, ab)
	a = m.M
	b = m.StepsLeft
	if bf == bg {
		goto p
	}
	J = v
	K = w
i:
	m.StepsLeft = b - 1
	bh = Fn26168(m, K)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	m.StepsLeft = b - 1
	bj = Fn26168(m, bi)
	a = m.M
	b = m.StepsLeft
	if bh-bj != 0 {
		goto G
	}
	aG = 4
H:
	L = aG
f:
	if l1 != 0 {
		goto I
	}
	h = 0
J:
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(f)
	if f != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bn = Fn9583(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aH = bn
L:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aH
	switch L - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aj != 0 {
		goto R
	}
	if f == 0 {
		goto q
	}
S:
	m.StepsLeft = b - 1
	Fn26300(m, g)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto b
a:
	m.StepsLeft = b
	return 0
u:
	j = al
	goto v
w:
	m.StepsLeft = b - 1
	aW = Fn9524(m, 144)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = aW
	goto x
T:
	C = ap
	D = R
	goto e
z:
	C = p
	D = q
	goto e
m:
	ao = 1
	ap = p + ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aq != 0 {
		S = S + ao
		p = ap
		q = aq
		goto y
	}
	goto T
U:
	E = au
	F = U
	goto g
B:
	E = r
	F = s
	goto g
n:
	at = 1
	au = r + at
	av = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if av != 0 {
		V = V + at
		r = au
		s = av
		goto A
	}
	goto U
V:
	G = az
	H = X
	goto h
D:
	G = t
	H = u
	goto h
o:
	ay = 1
	az = t + ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aA != 0 {
		Y = Y + ay
		t = az
		u = aA
		goto C
	}
	goto V
W:
	J = aE
	K = I
	goto i
F:
	J = v
	K = w
	goto i
p:
	aD = 1
	aE = v + aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aF != 0 {
		aa = aa + aD
		v = aE
		w = aF
		goto E
	}
	goto W
G:
	aG = I
	goto H
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bk
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn9604(m, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aH = bl
	goto L
r:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	cd = Fn9343(m, 23039300, g, f, 1, cc)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	o = cd
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	goto r
s:
	if f != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	b1 = Fn9552(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d = b1
Y:
	if n != 0 {
		goto Z
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5909
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5910
	*(*int32)(unsafe.Add(a, uint32(d))) = 5911
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	z = d
	goto c
k:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	Q = aK
	n = ag
	ah = bX | bY<<1&2
	goto s
t:
	ag = 0
	goto k
aa:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 5903
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5904
	*(*int32)(unsafe.Add(a, uint32(e))) = 5905
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = aO
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	z = e
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if h != 0 {
		goto ab
	}
ac:
	if f != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bR = Fn9552(m)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = bR
ae:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ae != 0 {
		goto af
	}
	af = 0
	m.StepsLeft = b - 1
	Fn7830(m, y, af, af, af, f)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto r
	}
	goto Q
O:
	if h == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn7822(m, h, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7823(m, h, c+28)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7829(m, h, c+19, 8398506, 7)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7829(m, h, c+18, 8426592, 19)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aK) <= 3 {
		goto ai
	}
	if P != 0 {
		ag = P
		goto k
	}
	m.StepsLeft = b - 1
	bM = Fn9583(m, 9104265)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	ag = bM
	goto k
N:
	if f != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bF = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = bF
ak:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 5906
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5907
	*(*int32)(unsafe.Add(a, uint32(k))) = 5908
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = aN
	z = k
	goto c
M:
	N = 0
	if h == N {
		i = N
		l = ac
		goto d
	}
	m.StepsLeft = b - 1
	Fn7822(m, h, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7823(m, h, c+28)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(x) <= 3 {
		goto al
	}
	if O != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bs = Fn9583(m, 9104265)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	i = bs
	l = x
d:
	if f != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bw = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = bw
ao:
	if i == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 5903
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5904
	*(*int32)(unsafe.Add(a, uint32(e))) = 5905
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	bA = Fn9584(m, i, ad)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aI = bA
aq:
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	m.StepsLeft = b - 1
	Fn9526(m, i)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	z = e
	goto c
al:
	if O == 0 {
		i = N
		l = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn9526(m, O)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = N
	l = x
	goto d
am:
	i = O
	l = x
	goto d
an:
	m.StepsLeft = b - 1
	bu = Fn9524(m, 40)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = bu
	goto ao
ap:
	m.StepsLeft = b - 1
	by = Fn9585(m, i, ad)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = by
	goto aq
aj:
	m.StepsLeft = b - 1
	bD = Fn9524(m, 28)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = bD
	goto ak
ah:
	aJ = 0
	Q = aJ
	n = ac
	ah = aJ
	goto s
ai:
	if P == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn9526(m, P)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto t
ab:
	m.StepsLeft = b - 1
	Fn7822(m, h, c+28, c+24)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	bP = Fn9524(m, 44)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	y = bP
	goto ae
af:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn7830(m, y, ae, bT, 1, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, ae)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ag
X:
	m.StepsLeft = b - 1
	bZ = Fn9524(m, 48)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = bZ
	goto Y
ar:
	m.StepsLeft = b - 1
	Fn9526(m, n)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	if f != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
Z:
	if uint32(Q) < 4 {
		goto ar
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5909
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5910
	*(*int32)(unsafe.Add(a, uint32(d))) = 5911
	if f != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	b5 = Fn9584(m, n, ai)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aL = b5
au:
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	m.StepsLeft = b - 1
	Fn9526(m, n)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	z = d
	goto c
at:
	m.StepsLeft = b - 1
	b3 = Fn9585(m, n, ai)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aL = b3
	goto au
as:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto j
q:
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	o = 0
	goto b
av:
	m.StepsLeft = b - 1
	Fn9526(m, aj)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto q
R:
	if f == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn26300(m, aj)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn7832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, au, av, bh, bi, bj, bk, bl, bm, bn, G, H, I, J, K, L int32
	var N, s, t, u, v, w, x, y, k, p, z, l, q, n, A, r int32
	var aw, ax, ay, bo, bp, O, B, az, bq, br, bs, aA, aB, aC, aD, aE int32
	var aF, aG, ah, ai, aj, P, ak, al, Q, aH, c, d, e, g, f, h int32
	var i, am, bt, bu, bv, j, bw, bx, by, aI, an, bz, bA, bB, aJ, aK int32
	var aL, R, S, C, ao, bC, aM, bD, aN, aO, bE, bF, bG, bH, aP, ap int32
	var bI, bJ, bK, D, T, U, aq, aQ, aR, aS, bL, bM, bN, aT, ar, bO int32
	var bP, bQ, o, E, V, bR, bS, bT, as, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, at, a9, ba, bb, bc, bd, be, bf int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, bg int32
	F = 0
	if base.B2i32(l1 == F)|base.B2i32(l2 == F) == F {
		goto p
	}
	bg = F
q:
	m.StepsLeft = b
	return bg
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = au & 1
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = bi
	H = bh
	I = bl
	J = bm
	K = bk
	L = bj
	N = bn
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
	y = N
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = s
	z = v
	l = t
	q = w
	n = y
	A = u
	r = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		ah = s
		ai = t
		aj = u
		P = v
		ak = w
		al = x
		Q = y
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 0
	if base.B2i32(ax == ay)|base.B2i32(r == ay) != 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(n+aw))))
	if bo != bp {
		goto s
	}
	O = n + 1
	if uint32(O) < uint32(ax) {
		goto t
	}
	if uint32(l) < uint32(O) {
		Z = p
		aa = z
		ab = l
		ac = q
		ad = n
		ae = A
		af = r
		ag = 2
		goto a
	}
	B = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = p + B
	if B != O {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aA = 0
	aB = az
	aC = aA
	aD = l + (n ^ -1)
	aE = bs
	aF = aA
w:
	aG = 1
	p = aB
	z = aC
	l = aD
	q = q + aG
	n = aF
	A = aE
	r = r - aG
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	bg = ag
	goto q
b:
	Z = W
	aa = g
	ab = X
	ac = f
	ad = i
	ae = Y
	af = h
	ag = 2
	goto a
x:
	Z = be
	aa = g
	ab = 0
	ac = f
	ad = i
	ae = bf
	af = h
	ag = 2
	goto a
h:
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	at = 1
	a9 = e - at
	ba = d - at
	bb = c + at
	if am == 0 {
		goto z
	}
	bc = 1
	bd = 0
	G = bb
	H = ba
	I = a9
	J = bd
	K = f + bc
	L = h - bc
	N = bd
	goto c
i:
	am = base.B2i32(uint32(i) <= uint32(g))
	if am == 0 {
		goto A
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = bv
B:
	if base.B2i32(j != 32)&base.B2i32(j != 9)|(k|av) == 0 {
		goto C
	}
	if au&2 != 0 {
		goto D
	}
E:
	if base.B2i32(64 < uint32(j-62))&base.B2i32(28 <= uint32(j-33)) != 0 {
		goto j
	}
	if 1 < uint32(e) {
		D = c
		T = d
		U = e
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bF == 0 {
		D = c
		T = d
		U = e
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bG+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bH = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	aP = c + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap != 0 {
		goto F
	}
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = ap + aP
	T = d + (bJ ^ -1)
	U = bK
k:
	if T == 0 {
		be = D
		bf = U
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(j)
	aq = 1
	aQ = U - aq
	aR = T - aq
	aS = D + aq
	if uint32(i) <= uint32(g) {
		aZ = aS
		a0 = aR
		a1 = aQ
		a2 = k
		goto l
	}
	a5 = aS
	a6 = aR
	a7 = aQ
	a8 = k
H:
	s = a5
	t = a6
	u = a7
	v = g + 1
	w = f
	x = h
	y = i
	k = a8
	goto d
f:
	if base.B2i32(uint32(P) < uint32(Q))|al != 0 {
		c = ah
		d = ai
		e = aj
		g = P
		f = ak
		h = al
		i = Q
		goto i
	}
	aH = 0
	Z = ah
	aa = P
	ab = ai
	ac = ak
	ad = Q
	ae = aj
	af = aH
	ag = aH
	goto a
I:
	ah = p
	ai = l
	aj = A
	P = z
	ak = q
	al = r
	Q = n
	goto f
g:
	goto I
s:
	c = p
	d = l
	e = A
	g = z
	f = q
	h = r
	i = n
	goto i
t:
	aB = p
	aC = z
	aD = l
	aE = A
	aF = O
	goto w
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+B))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(br)
	B = B + 1
	goto u
e:
	goto y
A:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt+g))))
	j = bu
	goto B
C:
	if 1 < uint32(e) {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bx+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	by = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(by)
	aI = c + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto J
	}
K:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = an + aI
	H = d + (bA ^ -1)
	I = bB
	J = g
	K = f
	L = h
	N = i
	goto c
m:
	if d == 0 {
		be = c
		bf = e
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aJ == 0 {
		goto e
	}
	aK = 1
	aL = 0
	R = aL
	S = aL
	C = aK
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h-aK != S {
		goto M
	}
N:
	if C != 0 {
		s = c
		t = d
		u = e
		v = g
		w = f
		x = h
		y = i
		k = C
		goto d
	}
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aI, bz, an)
	goto K
n:
	R = aN
	S = S + 1
	C = aO
	goto L
O:
	if base.B2i32(ao != 32)&base.B2i32(ao != 9)|R != 0 {
		goto e
	}
	aN = 0
	aO = C + 1
	goto n
M:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aJ+R))))
	if ao != bC {
		goto O
	}
	aM = R + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aM) < uint32(bD) {
		aN = aM
		aO = C
		goto n
	}
	goto N
l:
	a3 = 1
	a4 = 0
	s = aZ
	t = a0
	u = a1
	v = a4
	w = f + a3
	x = h - a3
	y = a4
	k = a2
	goto d
j:
	if 3 < uint32(e) {
		o = c
		E = d
		V = e
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bL == 0 {
		o = c
		E = d
		V = e
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d) < uint32(bM+1) {
		W = c
		X = d
		Y = e
		goto b
	}
	bN = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bN)
	aT = c + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar != 0 {
		goto P
	}
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = ar + aT
	E = d + (bP ^ -1)
	V = bQ
o:
	if uint32(E) < 3 {
		W = o
		X = E
		Y = V
		goto b
	}
	bR = 61
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bT)
	as = 3
	aU = V - as
	aV = E - as
	aW = o + as
	aX = 0
	aY = k - base.B2i32(k != aX)
	if am == aX {
		a5 = aW
		a6 = aV
		a7 = aU
		a8 = aY
		goto H
	}
	aZ = aW
	a0 = aV
	a1 = aU
	a2 = aY
	goto l
D:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bE) <= uint32(e) {
		goto j
	}
	goto E
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aP, bI, ap)
	goto G
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aT, bO, ar)
	goto Q
z:
	G = bb
	H = ba
	I = a9
	J = g + 1
	K = f
	L = h
	N = i
	goto c
}
func Fn8627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, h, l, g, S, e, T, n, aM, U, V, aN, aO, W, aP int32
	var aQ, B, aR, aS, w, q, d, X, o, C, Y, aT, aU, D, aV, aW int32
	var Z, aX, aY, aZ, a0, aa, ab, ac, a1, ad, x, ae, a2, f, a3, af int32
	var E, r, y, ag, ah, a4, ai, a5, a6, j, s, a7, F, k, aj, i int32
	var z, a8, a9, ak, al, am, ba, bb, t, bc, bd, be, an, bf, bg, bh int32
	var ao, bi, G, H, ap, aq, ar, I, as, bj, bk, bl, J, bm, bn, bo int32
	var at, bp, K, au, bq, br, bs, A, bt, bu, bv, av, bw, aw, bx, by int32
	var bz, ax, bA, bB, ay, u, p, bC, az, aA, bD, aB, aC, bE, aD, aE int32
	var bF, bG, aF, aG, v, L, N, bH, bI, aH, bJ, aI, bK, bL, aJ, O int32
	var aK, P, Q, bM, R int32
	var bN, bO int64
	_, _ = aM, bt
	aL = m.G0
	c = aL - 16416
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 16384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = l1
	h = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = c
	l = c
	g = c
	S = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(h) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = l3
	X = g + (l-g)&-4
	o = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(X) {
		goto v
	}
w:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aZ)
	if uint32(o) < uint32(X) {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	br = Fn8628(m, g, (bq-g)>>2, c+16388)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = br
h:
	if g == c {
		R = A
		goto i
	}
	m.StepsLeft = b - 1
	bt = Fn5527(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = A
i:
	m.G0 = c + 16416
	m.StepsLeft = b
	return R
y:
	R = 2
	goto i
z:
	m.StepsLeft = b - 1
	bv = Fn8617(m, d)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+2)))
	if av != 0 {
		goto A
	}
	aw = 2
B:
	switch aw&255&255 - 3 {
	case 0:
		P = l
		Q = g
		goto j
	case 1:
		goto C
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if uint32(l) < uint32(bJ) {
		goto D
	}
	m.StepsLeft = b - 1
	aI = Fn8626(m, g, c, c+16408, c+16404, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aI == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	aJ = aI
	O = bL
E:
	aK = O + 4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = aK
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	P = aK
	Q = aJ
j:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	l = P
	g = Q
	S = bM
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	T = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = T & 255
	if 0 <= T {
		goto F
	}
	if n&224 == 192 {
		goto G
	}
	if n&240 == 224 {
		goto H
	}
	if n&248 == 240 {
		goto I
	}
	w = e + 1
g:
	q = w
	d = 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = q
	if uint32(d) <= 1114111 {
		goto z
	}
	A = 12
	goto h
F:
	aM = base.B2i32(h-e <= 0)
	if h-e <= 0 {
		goto J
	}
	U = e + 1
K:
	if h-e <= 0 {
		goto L
	}
	V = n
M:
	q = U
	d = V
	goto d
J:
	U = h
	goto K
L:
	V = 2097151
	goto M
G:
	if h-e < 2 {
		w = h
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 2
	d = n<<6&1984 | aN&127
	goto d
H:
	if h-e < 3 {
		w = h
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	W = 127
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	q = e + 3
	d = aO&W | (n<<12&61440 | aP&W<<6)
	goto d
I:
	if h-e < 4 {
		w = h
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	B = 127
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	q = e + 4
	d = aQ&B | (n<<18&1835008 | aR&B<<12 | aS&B<<6)
	goto d
v:
	C = o + 4
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	aT = Fn8617(m, Y)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	D = aU << 3
	if D+23815888 != 23815888 {
		goto N
	}
	if 11171 < uint32(Y-44032) {
		o = C
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if aY&36 == 0 {
		o = C
		goto f
	}
l:
	goto w
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[49]))))
	if aV&aW != 0 {
		goto l
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[50]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if uint32(Z) < uint32(aX) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	o = C
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	aa = 2
	ab = c + 16388
	ac = 0
	a1 = m.G0
	ad = 16
	x = a1 - ad
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 6163
	ae = x + 12
	a2 = m.G0
	f = a2 - ad
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	E = ac
	r = af
	y = g
	ag = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ai = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ag, f+4, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		goto P
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	K = 2
n:
	au = 16
	m.G0 = f + au
	m.G0 = x + au
	A = K
	goto h
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 0
	r = j
	y = bp
	goto m
R:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		J = r
		goto o
	}
	as = r - 8
	if I == as {
		J = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, I, as, r)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bl
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	bn = Fn8616(m, l0, bm, ab)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	K = bn
	goto n
O:
	if uint32(g+(a0-g)>>(uint(aa)%32)<<(uint(aa)%32)) <= uint32(y) {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y + 4
	E = 1
	ag = ah
	goto m
a:
	m.StepsLeft = b
	return 0
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = a6
	s = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(j) {
		goto Q
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a7 != 0 {
		goto S
	}
	F = j - 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, aj, F, j+8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc == 2097151 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32((t-k)>>3) < uint32(bd) {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	an = Fn8616(m, l0, be, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if an != 0 {
		K = an
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	G = k
	H = k + (s - ao)
r:
	ap = G + 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	j = ap
	s = H
	goto p
S:
	G = j
	H = s
	goto r
T:
	i = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(k) < uint32(i)) {
		al = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
		am = al + 8
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
		j = am
		goto p
	}
	z = i - 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if uint32(a8) <= uint32(a9) {
		i = z
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(i)))
	bO = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bO
	*(*int64)(unsafe.Add(a, uint32(z))) = bN
	if uint32(i) < uint32(F) {
		goto U
	}
	ak = z
V:
	i = ak
	goto s
U:
	ak = i + 8
	goto V
q:
	G = t
	H = s
	goto r
k:
	goto y
W:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = v
	P = v
	Q = aG
	goto j
C:
	if 1114110 < uint32(d) {
		u = 23215264
		goto e
	}
	if uint32(d) <= 210041 {
		goto X
	}
	if uint32(d) < 917505 {
		goto b
	}
	if uint32(d) <= 983040 {
		goto Y
	}
	if uint32(d) < 1048573 {
		goto b
	}
	ay = 23215488
	if uint32(d) < 1048577 {
		u = ay
		goto e
	}
	if uint32(d) < 1114109 {
		goto b
	}
	if d != 1114110 {
		u = ay
		goto e
	}
b:
	u = 23215264
e:
	p = u
c:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	az = bC << 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[51]))))
	if aA != 0 {
		goto Z
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = aB
	aC = aB
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if uint32(bE) < uint32(l+aD<<2) {
		goto ab
	}
	aF = l
	aG = g
ac:
	v = aF
	L = 0
	N = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if uint32(bH) <= uint32(L) {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	aH = 4
	v = v + aH
	L = L + 1
	N = N + aH
	goto ad
A:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[53]))))
	aw = bw
	goto B
X:
	if uint32(d) <= 83526 {
		goto ae
	}
	if uint32(d) < 90368 {
		goto b
	}
	if uint32(d) <= 101874 {
		goto af
	}
	if uint32(d) < 110576 {
		goto b
	}
	ax = 2
	bA = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ax)%32))+uint32(_consts[54])))
	p = bA<<(uint(ax)%32) + 23215264
	goto c
ae:
	if uint32(d) <= 57344 {
		goto ag
	}
	if uint32(d) < 63743 {
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[55]))))
	p = by<<2 + 23215264
	goto c
ag:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[56]))))
	p = bx<<2 + 23215264
	goto c
af:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[57]))))
	p = bz<<2 + 23215264
	goto c
Y:
	if uint32(d) <= 917999 {
		goto ah
	}
	if d != 983040 {
		goto b
	}
	u = 23215488
	goto e
ah:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[58]))))
	p = bB<<2 + 23215264
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = aA
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(az)+uint32(_consts[59]))))
	aC = bD<<2 + 23900688
	goto aa
ab:
	m.StepsLeft = b - 1
	aE = Fn8626(m, g, c, c+16408, c+16404, aD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aE == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	aF = bG
	aG = aE
	goto ac
D:
	aJ = g
	O = l
	goto E
}
func Fn8766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, j, Z, C, aa, ab, D, l, ac, ad, c, v, E, ae, af int32
	var ag, F, d, ah, ai, aj, G, ak, H, al, am, an, ao, I, ap, aq int32
	var ar, J, as, at, au, av, aw, ax, K, ay, az, aA, L, aB, aC, aD int32
	var aE, aF, aG, aH, aI, w, k, x, e, N, aJ, q, g, O, h, r int32
	var aK, s, aL, P, t, aM, aN, f, aO, aP, aQ, aR, aS, aT, aU, Q int32
	var aV, aW, R, aX, aY, aZ, n, a0, a1, S, o, a2, y, a3, a4, T int32
	var U, i, p, a5, V, W, z, a6, a7, a8, a9, u, ba, bb, bc, bd int32
	var A, be, bf, bg, bh, bi, B, bj int32
	if uint32(l2) <= uint32(l1) {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Y == 47 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bc)+72)) = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bd - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto l
	default:
		B = l1
	}
h:
	m.StepsLeft = b
	return B
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = 1
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn8765(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
k:
	j = l1 + 1
	if uint32(l2) <= uint32(j) {
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ab - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	case 58:
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = Q
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = Q
	i = j
c:
	p = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(p) {
		goto q
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a5 != 47 {
		goto r
	}
	V = 0
	W = p + 1
	m.StepsLeft = b - 1
	z = Fn8760(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if z == 0 {
		u = V
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn8761(m, l0, W, z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		p = z
		goto p
	}
	m.StepsLeft = b - 1
	Fn8765(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	u = V
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn8732(m, ba, 23215152)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = C
	i = l2
	goto c
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = D
	if uint32(l2) <= uint32(l) {
		T = l2
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 != 58 {
		goto u
	}
	S = l + 1
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(l2) {
		goto w
	}
	y = l2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+40)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+44)) = y
	T = y
t:
	U = T
y:
	i = U
	goto c
e:
	if n == 0 {
		goto d
	}
	i = n
	goto c
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = R
	m.StepsLeft = b - 1
	aY = Fn8773(m, l0, d+1, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = aY
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j
	c = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto B
	default:
	}
	if v != 64 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = c + 1
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = K
	m.StepsLeft = b - 1
	ay = Fn8774(m, l0, K, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = ay
	goto e
o:
	D = l1 + 2
	m.StepsLeft = b - 1
	l = Fn8770(m, l0, D, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l != 0 {
		goto s
	}
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	if c == j {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c
	aE = 23215152
	aF = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aE, 4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = aG
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if k != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn8765(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	E = Fn8771(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	c = E
	goto A
C:
	if v != 58 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = c + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = F
	d = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aj - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto z
	default:
	case 4:
		goto H
	case 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto I
	case 31:
		goto J
	}
	m.StepsLeft = b - 1
	au = Fn8772(m, l0, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	i = d
	goto c
J:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = I
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = d + 1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = J
	m.StepsLeft = b - 1
	as = Fn8774(m, l0, J, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = as
	goto e
H:
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = G
	m.StepsLeft = b - 1
	H = Fn8758(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		B = G
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn8773(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = am
	goto e
G:
	m.StepsLeft = b - 1
	ah = Fn8772(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		i = l2
		goto c
	}
	goto f
I:
	d = d + 1
	goto F
D:
	m.StepsLeft = b - 1
	Fn8767(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
E:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = 0
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	g = 1
	if base.B2i32(k == N)|base.B2i32(x == N)|base.B2i32(uint32(e) <= uint32(x)) != 0 {
		f = g
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(O)
	h = q + 12
	m.StepsLeft = b - 1
	r = Fn8755(m, h, x, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(r == O)|base.B2i32(uint32(e) <= uint32(r)) != 0 {
		f = g
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn8752(m, h, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn8755(m, h, r+1, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(s == 0)|base.B2i32(uint32(e) <= uint32(s)) != 0 {
		f = g
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aL != 46 {
		f = g
		goto b
	}
	P = 1
	m.StepsLeft = b - 1
	Fn8752(m, h, k+P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn8755(m, h, s+P, e)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(t == 0)|base.B2i32(uint32(e) <= uint32(t)) != 0 {
		f = g
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM != 46 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn8752(m, h, k+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aN = Fn8755(m, h, t+1, e)
	a = m.M
	b = m.StepsLeft
	if aN != e {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn8752(m, h, k+3)
	a = m.M
	b = m.StepsLeft
	f = 0
b:
	m.G0 = q + 16
	if f == 0 {
		i = c
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	aQ = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, 23215152, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 0
	i = c
	goto c
u:
	U = l
	goto y
K:
	o = o + 1
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((a2-48)&255) <= 9 {
		goto K
	}
	y = o
	goto x
q:
	u = l2
	goto g
r:
	u = p
	goto g
l:
	m.StepsLeft = b - 1
	A = Fn8764(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bf = Fn8761(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn8762(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = bh
	goto h
}
func Fn8969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ae, c, af, ag, ah, A, ai, aj, ak, al, d, B, am, an, C int32
	var ao, ap, aq, D, ar, r, j, s, q, t, as, w, x, u, E, F int32
	var at, G, au, H, av, I, aw, J, ax, ay, g, h, az, aA, K, aB int32
	var aC, v, aD, k, aE, aF, f, aG, y, aH, aI, l, aJ, aK, aL, n int32
	var aM, aN, aO, o, aP, aQ, aR, L, aS, aT, N, O, aU, aV, P, aW int32
	var aX, Q, aY, R, aZ, S, a0, T, a1, U, a2, a3, V, W, a4, a5 int32
	var X, a6, a7, Y, a8, z, a9, Z, ba, bb, aa, bc, e, ab, bd, i int32
	var ac, ad int32
	_, _, _, _, _ = az, aE, aJ, aM, aP
	p = 0
	ae = m.G0
	c = ae - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+99)) = uint8(p)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ah = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c+36))) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c + 99
	*(*int32)(unsafe.Add(a, uint32(c+44))) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c+60))) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 116
	if ag == 8 {
		goto f
	}
	A = p
g:
	m.StepsLeft = b - 1
	ai = Fn9652(m, af, A, 9052354, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if d == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+124))
	C = 0
	m.StepsLeft = b - 1
	ao = Fn26352(m, an, C, C)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+124))
	j = -1
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = 0
	as = base.B2i32(s|q == t)
	w = *(*int32)(unsafe.Add(a, uint32(c)+120))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+99)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if u != 0 {
		goto j
	}
	E = t
k:
	if as&base.B2i32(w == t)|E != 0 {
		i = j
		goto c
	}
	if s|q == t {
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn13157(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J == -1 {
		i = j
		goto c
	}
	ay = m.G0
	g = ay - 80
	m.G0 = g
	if d == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	v = aC
o:
	if v == 0 {
		goto p
	}
	f = -1
	if v == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	y = aG
r:
	if y == 0 {
		e = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	switch aH - 13 {
	case 0:
		goto e
	default:
	case 2:
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9102903
	n = 0
	m.StepsLeft = b - 1
	aM = Fn12209(m, n, n, n, aL, n, 25, 1, 3, n, n, n, n, n, 8534201, g+32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = f
b:
	m.G0 = g + 80
	if e < 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn13139(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ab == -1 {
		i = j
		goto c
	}
	i = e + J + ab
c:
	ac = i
t:
	if ac == -1 {
		goto u
	}
	ad = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
d:
	m.G0 = c + 128
	m.StepsLeft = b
	return
f:
	A = l0 + 16
	goto g
a:
	m.StepsLeft = b
	return
h:
	B = 0
	m.StepsLeft = b - 1
	Fn12111(m, B, 8465396, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8715606
	aq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	if ap == 8 {
		goto w
	}
	D = 2
x:
	m.StepsLeft = b - 1
	Fn9621(m, D, 8613803, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
w:
	D = 1
	goto x
j:
	E = x
	goto k
l:
	F = 0
	if base.B2i32(r == F)|base.B2i32(w == F) != 0 {
		i = j
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn13157(m, d, x, r)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if G == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn13142(m, d, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if H == -1 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn13139(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == -1 {
		i = j
		goto c
	}
	ac = G + H + I
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 9103179
	h = 0
	m.StepsLeft = b - 1
	az = Fn12209(m, h, h, h, h, h, 25, 1, 3, h, h, h, h, h, 8534201, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = -1
	goto b
n:
	v = 0
	goto o
p:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9102903
	k = 0
	m.StepsLeft = b - 1
	aE = Fn12209(m, k, k, k, aD, k, 25, 1, 3, k, k, k, k, k, 8534201, g+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = -1
	goto b
q:
	y = 0
	goto r
e:
	if s != 0 {
		goto y
	}
	R = 0
	if q == R {
		z = R
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	S = Fn12614(m, aZ, 8888323)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if S < 0 {
		e = f
		goto b
	}
	T = S
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	U = Fn12614(m, a1, 9062011)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if U < 0 {
		e = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = d + 28
	m.StepsLeft = b - 1
	W = Fn12585(m, a3, 1, V)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if W < 0 {
		e = f
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	X = Fn12614(m, a5, q)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if X < 0 {
		e = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Y = Fn12585(m, a7, 1, V)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if Y < 0 {
		e = f
		goto b
	}
	z = T + U + W + X + Y
z:
	if u == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Z = Fn12614(m, a9, 9059151)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if Z < 0 {
		e = f
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aa = Fn12614(m, bb, u)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if aa < 0 {
		e = f
		goto b
	}
	e = z + Z + aa
	goto b
s:
	if u == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 9102589
	l = 0
	m.StepsLeft = b - 1
	aJ = Fn12209(m, l, l, l, aI, l, 25, 1, 3, l, l, l, l, l, 8534201, g - -64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = f
	goto b
y:
	if q == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	L = Fn12614(m, aR, 9059142)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if L < 0 {
		e = f
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	N = d + 28
	m.StepsLeft = b - 1
	O = Fn12585(m, aT, 1, N)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if O < 0 {
		e = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	P = Fn12614(m, aV, s)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if P < 0 {
		e = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn12585(m, aX, 1, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if Q < 0 {
		e = f
		goto b
	}
	T = L + O + P + Q
	goto A
C:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 9103251
	o = 0
	m.StepsLeft = b - 1
	aP = Fn12209(m, o, o, o, aO, o, 25, 1, 3, o, o, o, o, o, 8534201, g+48)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = f
	goto b
B:
	e = z
	goto b
u:
	ad = 2
	goto v
}
func Fn10726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, c, R, S, T, h, U, t, V, u, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, j, k, al, am, l int32
	var v, an, ao, ap, aq, ar, as, w, at, au, av, x, aw, y, ax, ay int32
	var az, z, n, aA, o, aB, aC, d, A, aD, aE, aF, aG, B, aH, aI int32
	var aJ, C, aK, g, aL, D, f, aM, aN, E, F, aO, p, aP, G, aQ int32
	var H, aR, aS, aT, aU, aV, aW, aX, aY, e, q, aZ, a0, a1, I, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, J int32
	var bi, bj, r, bk, K, bl, L, bm, bn, bo, bp, bq, s, br, N, bs int32
	var O, bt, bu, bv, bw int32
	_, _, _, _, _ = aY, a3, a5, a9, bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn10723(m, l0+P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[64]))
	if S != 0 {
		goto m
	}
	switch c + 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ag != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ah != 62 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ai != 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[65]))
	if aj != 6797 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + am
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if v&65280 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
f:
	m.StepsLeft = b - 1
	Fn11838(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11833(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9572(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if br == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bs - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12035(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bv + 28
a:
	m.StepsLeft = b
	return 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bw
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn12035(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	if uint32(c-1) <= 4294967293 {
		goto p
	}
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto d
p:
	m.StepsLeft = b - 1
	Fn11833(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9572(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 2
	goto b
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 3
	goto b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto r
	}
	w = 0
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = av + 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aw & 776
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay != 1 {
		goto t
	}
	z = x
u:
	n = z << 4
	aA = *(*int32)(unsafe.Add(a, _consts[66]))
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(aA-o) < uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = o + n
	d = o
	A = y | 1114112
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aD&16 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aF = Fn10225(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = aF
y:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C != 0 {
		f = C
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn9574(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		f = g
		goto i
	}
	base.MemoryFill(m, g, int32(0), D)
	f = g
i:
	if f&1 != 0 {
		goto B
	}
	E = f
C:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[68])) = d
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	if F == 6797 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV | 131072
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aX&4 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = d
e:
	m.StepsLeft = b - 1
	Fn11838(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11833(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9572(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
	if bh == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if bi != 149 {
		goto F
	}
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bk == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bl - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn12035(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
j:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bo&6 == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bp)+8)) = 0
	goto d
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + as
	goto s
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = az + x
	goto u
v:
	m.StepsLeft = b - 1
	aB = Fn10228(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	A = y | 1376256
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aE
	goto y
z:
	m.StepsLeft = b - 1
	Fn10226(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, _consts[69]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+f)))
	E = aN
	goto C
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aP == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn12035(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
k:
	aT = *(*int32)(unsafe.Add(a, _consts[68]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b
	return aU | 1
E:
	aY = 75658288
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[67])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, _consts[66])) = a0
	*(*int32)(unsafe.Add(a, _consts[70])) = q
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = a1 - e
	if I == 16384 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[71]))
	if 31 < uint32(a7) {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[72]))
	if I == a8 {
		a9 = 75659396
		ba = *(*int32)(unsafe.Add(a, _consts[73]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
		*(*int32)(unsafe.Add(a, _consts[73])) = e
		bb = 75659400
		bc = *(*int32)(unsafe.Add(a, _consts[71]))
		*(*int32)(unsafe.Add(a, _consts[71])) = bc + 1
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[74]))
	if 31 < uint32(a2) {
		goto l
	}
	a3 = 75659404
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, _consts[75])) = e
	a5 = 75659408
	a6 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = a6 + 1
	goto e
F:
	*(*int32)(unsafe.Add(a, _consts[76])) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 75658664
	goto G
}
func Fn11012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, l, ao, p, C, D, ap, c, q, E, aq, d, F, G, ar, f int32
	var as, at, H, i, I, au, J, av, h, aw, K, ax, ay, az, aA, r int32
	var aB, aC, aD, aE, s, aF, L, aG, N, aH, aI, t, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, u, aS, O, aT, P, aU, aV, Q, aW, g, aX int32
	var aY, R, j, S, aZ, T, a0, v, k, U, a1, a2, a3, V, a4, a5 int32
	var a6, a7, n, a8, a9, W, ba, bb, bc, bd, w, be, X, bf, Y, bg int32
	var bh, bi, Z, bj, bk, bl, bm, bn, x, bo, aa, bp, ab, bq, br, bs int32
	var bt, bu, bv, y, bw, ac, bx, ad, by, bz, bA, ae, bB, af, ag, bC int32
	var ah, z, bD, bE, bF, bG, ai, o, bH, bI, aj, bJ, bK, A, bL, ak int32
	var bM, al, bN, bO, bP, am, bQ, B, bR, bS, bT, e int32
	var bU, bV, bW, bX int64
	_ = aM
	an = m.G0
	l = an - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ao
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto o
	}
	c = p
	q = C
p:
	if q&255 == 10 {
		goto q
	}
	d = c
	F = q
r:
	switch F&255 - 7 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af == 10 {
		goto u
	}
	ah = d
	z = af
v:
	switch z {
	case 0:
		ai = 8631108
		goto e
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	bG = Fn9609(m, z)
	a = m.M
	b = m.StepsLeft
	o = bG
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8609982, l)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bI)+8)) = aj
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+12)) = -1
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bL == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bM - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn12035(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	bP = *(*int32)(unsafe.Add(a, _consts[64]))
	if bP != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if bQ != 1 {
		e = am
		goto b
	}
	B = am
g:
	m.StepsLeft = b - 1
	bR = Fn10296(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = bR
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
o:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	c = D
	q = ap
	goto p
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bT
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+256))
	if aK == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bt = Fn10749(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bw == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn12035(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
h:
	bA = *(*int32)(unsafe.Add(a, _consts[64]))
	if bA != 0 {
		goto c
	}
	if bt != 0 {
		goto A
	}
	e = l1 + 28
	goto b
s:
	if c != d {
		goto B
	}
	m.StepsLeft = b - 1
	f = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	bU = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	H = f
	i = f + 8
	I = 2
C:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bV = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(J))) = bV
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aw) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	K = Fn11465(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		r = K
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aA
i:
	m.StepsLeft = b - 1
	aB = Fn11461(m, r, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+12)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aF == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12035(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
j:
	e = l1 + 28
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	d = E + 8
	F = aq
	goto r
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	i = d
	I = ar + 1
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	r = h
	goto i
z:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(aL) < 1073741824 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn11706(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[64]))
	if aO == 0 {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP&6 != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aS == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn12035(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
k:
	if c != d {
		goto G
	}
	m.StepsLeft = b - 1
	g = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	R = g
	j = g + 8
	S = 2
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(T))) = bX
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if k == 0 {
		n = v
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) < 2 {
		n = v
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a1&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	V = a3
J:
	m.StepsLeft = b - 1
	a4 = Fn11465(m, V)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = a4
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	n = a7
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	m.StepsLeft = b - 1
	W = m.T0[a9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bb == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bk = Fn11461(m, W, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+12)) = bk
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bo == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bp - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn12035(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bs + 28
	goto b
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Q
	j = d
	S = aW + 1
	goto H
I:
	V = k
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+12)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if be == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn12035(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	bi = *(*int32)(unsafe.Add(a, _consts[64]))
	if bi != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if bj == 1 {
		B = Z
		goto g
	}
	e = Z
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if bB == 1 {
		B = ae
		goto g
	}
	e = ae
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	ah = ag + 8
	z = bC
	goto v
e:
	o = ai
	goto d
x:
	ai = 8679740
	goto e
w:
	o = 8694138
	goto d
y:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	o = bF + 16
	goto d
}
func Fn12382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ax, e, i, ay, az, P, x, n, Q, R, S, T, y, U, V int32
	var z, aA, aB, r, aC, W, A, X, Y, Z, B, C, aD, aE, aF, h int32
	var aa, D, E, ab, aG, ac, s, aH, aI, aJ, aK, F, aL, aM, aN, ad int32
	var aO, aP, c, aQ, ae, aR, aS, af, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, t, a3, a4, a5, a6, a7, a8, u, a9, ba, bb, bc, ag, bd int32
	var be, v, bf, j, bg, bh, bi, bj, bk, bl, bm, G, bn, bo, bp, bq int32
	var br, bs, bt, o, bu, bv, bw, bx, ah, by, bz, bA, bB, bC, bD, p int32
	var bE, bF, bG, bH, bI, H, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ai, I, aj, ak, bT, bU, bV, bW, w, bX, bY, k, bZ, b0, b1, b2 int32
	var al, b3, J, b4, b5, b6, b7, b8, b9, am, ca, cb, cc, cd, ce, an int32
	var K, f, ao, q, L, cf, cg, ap, ch, N, aq, ci, cj, ar, as, at int32
	var ck, cl, au, av, cm, g, cn, co, cp, aw, cq, cr, d int32
	var l int64
	_, _, _, _ = aC, b6, cd, co
	O = 0
	ax = m.G0
	e = ax - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = O
	if l2 == O {
		goto g
	}
	i = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == ay {
		h = i
		goto e
	}
	if l2 != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if Z == 2147483647 {
		h = i
		goto e
	}
	B = Z
	C = Y
r:
	aD = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if B < aD {
		h = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+B*20)))
	h = aF
e:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = h
	if h != 0 {
		goto g
	}
	aa = 8630059
	if l2 == aa {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	D = l2
	E = aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ab != aG {
		goto v
	}
	ac = 1
	if ab != 0 {
		D = D + ac
		E = E + ac
		goto u
	}
	s = 1
i:
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	aI = Fn12451(m, aH, l2, e+76)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if F != 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	ad = m.T0[aN].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ad != 0 {
		c = ad
		goto k
	}
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = e + 80
	m.StepsLeft = b
	return d
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	P = Fn12156(m, az, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	n = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if n == 0 {
		h = i
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = (n - 1) & P
	S = Q + R<<3
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		h = i
		goto e
	}
	y = S
	U = R
	V = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(z == 2147483647)|base.B2i32(P != V) == 0 {
		goto y
	}
z:
	r = U + 1
	aC = base.B2i32(r == n)
	if r == n {
		goto A
	}
	W = r
B:
	if r == n {
		goto C
	}
	A = y + 8
D:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != 0 {
		y = A
		U = W
		V = X
		goto x
	}
	h = i
	goto e
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+z<<3)))
	if aB == l2 {
		B = z
		C = x
		goto r
	}
	goto z
A:
	W = 0
	goto B
C:
	A = Q
	goto D
s:
	s = 1
	goto i
t:
	s = 0
	goto i
v:
	s = 0
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if aS != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	af = Fn12619(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	if af != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	aV = *(*int32)(unsafe.Add(a, _consts[79]))
	if aV == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	if aW == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a0 != 0 {
		goto n
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if a1 != 0 {
		goto F
	}
	if uint32(l4) <= uint32(l3) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	a5 = Fn12416(m, a4, c, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 <= a5 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ba != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bb == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bc == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	if bd == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	H = Fn12618(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if H == 0 {
		goto H
	}
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if bM != 0 {
		goto J
	}
K:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bQ = Fn12567(m, l0+108, bO, bP, c, H)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bQ & bS
	ai = 136
	I = H
	aj = -9
L:
	ak = l0 + ai
	bT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bT & aj
	if I != 0 {
		aw = I
		goto o
	}
	d = c
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = aM - 1
	c = F
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto l
n:
	if l3 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	u = Fn12383(m, l0, a8, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	goto d
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	t = Fn12383(m, l0, a2, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = c
	goto d
o:
	cq = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = c
	goto b
f:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if bU&8 != 0 {
		d = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	if bW != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		d = c
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bX != 3 {
		d = c
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bY != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 != bZ {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b0 != 105 {
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b1 != 100 {
		goto h
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if b2 != 0 {
		goto h
	}
	al = 1
	m.StepsLeft = b - 1
	b3 = Fn26352(m, k, al, al)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto M
	}
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b6 = Fn12551(m, l0+108, b5, k, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = c
	goto b
G:
	v = l3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l4) <= uint32(v) {
		goto P
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bf != 38 {
		v = v + 1
		goto O
	}
	m.StepsLeft = b - 1
	j = Fn12251(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if j != 0 {
		goto Q
	}
P:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bh == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	G = Fn12618(m, l3, l4-l3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if G == 0 {
		goto S
	}
T:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	br = Fn12567(m, l0+108, bp, bq, c, G)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = 100
	I = G
	aj = br
	goto L
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if bt == 0 {
		p = j
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn12395(m, l1, l2, e+16, 50)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if o == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	ah = Fn12565(m, l0+108, bw, bx, o, j)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if bz != 1 {
		goto V
	}
W:
	if base.B2i32(o == e+16)|base.B2i32(l1 == o) == 0 {
		goto X
	}
Y:
	if ah == 0 {
		p = j
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = ah
j:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bG = Fn12567(m, l0+108, bE, bF, c, p)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bG & bI
	aw = p
	goto o
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bk = Fn12567(m, l0+108, bi, bj, c, l3)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bk & bm
	d = c
	goto b
S:
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = j
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto W
X:
	bA = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto Y
H:
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto I
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bN | 8
	goto K
h:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	am = Fn12553(m, b8, b9, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if am < 0 {
		goto Z
	}
	if am != 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 0
	if c == f {
		g = f
		goto c
	}
	if an == 0 {
		goto ab
	}
	q = an
ac:
	L = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if L == 0 {
		goto ad
	}
ae:
	if K == 0 {
		g = f
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cg == 13 {
		g = f
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap != 0 {
		goto af
	}
	N = 0
ag:
	if L == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if aq == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	ar = Fn12227(m, aq, ci, N, cj)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		av = ar
		goto ah
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if as == 0 {
		g = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+44))
	if at == 0 {
		g = f
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	au = Fn12227(m, at, ck, N, cl)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		g = f
		goto c
	}
	av = au
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(av)+40))
	g = base.B2i32(uint32(cm-3) < 2)
c:
	if g == 0 {
		d = c
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	co = Fn12557(m, l0+108, cn, k, c)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = c
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	J = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 1, 539, 2, k, J, J, J, 9081496, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto N
Z:
	m.StepsLeft = b - 1
	Fn12320(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = c
	goto b
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cd = Fn12551(m, l0+108, cc, k, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = c
	goto b
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ao == 0 {
		g = f
		goto c
	}
	q = ao
	goto ac
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if cf == 0 {
		g = f
		goto c
	}
	goto ae
af:
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	N = ch
	goto ag
}
func Fn12854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a4, X, Y, Z, aa, ab, ac, ad, a5, e, a6, ae, j, o, af int32
	var y, a7, z, a8, a9, ba, bb, bc, bd, be, bf, ag, ah, ai, f, aj int32
	var bg, c, bh, bi, bj, ak, A, B, d, C, al, am, D, r, bk, E int32
	var an, ao, g, F, p, G, bl, ap, H, bm, bn, bo, I, aq, ar, as int32
	var at, bp, au, bq, av, aw, ax, J, br, s, bs, K, ay, az, h, L int32
	var q, N, bt, aA, O, bu, bv, bw, P, aB, aC, aD, aE, bx, aF, by int32
	var aG, aH, aI, aJ, Q, R, aK, k, t, S, bz, bA, bB, bC, aL, l int32
	var u, bD, bE, bF, aM, aN, bG, bH, bI, aO, bJ, bK, aP, bL, bM, bN int32
	var aQ, bO, bP, bQ, bR, bS, T, bT, bU, aR, aS, i, aT, aU, v, aV int32
	var bV, bW, U, w, bX, aW, aX, aY, bY, aZ, bZ, b0, b1, V, x, a0 int32
	var W, a1, b2, b3, b4, a2, b5, b6, a3, b7, b8 int32
	n = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a4 != 0 {
		goto e
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto o
	}
	ad = X
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	e = m.T0[a5].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if e == 0 {
		aW = n
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae != 0 {
		goto q
	}
	f = n
	aj = 1
r:
	bg = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	c = m.T0[bg].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		U = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	bi = Fn12214(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	if f == 0 {
		goto s
	}
	ak = 1
	A = n
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+A<<2)))
	d = A + 1
	if uint32(d) < uint32(f) {
		goto u
	}
v:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if R == Q {
		v = Q
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK == 0 {
		v = Q
		goto h
	}
	k = ak
	t = aK
	S = R
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	switch bz - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		i = -1
	}
d:
	aT = S + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		k = i
		t = aU
		S = aT
		goto w
	}
	v = i
h:
	if d != f {
		ak = v
		A = d
		goto t
	}
	aV = v
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if aj == 0 {
		goto A
	}
B:
	switch aV - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
e:
	m.StepsLeft = b
	return
o:
	Z = X
	aa = Y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z + 4
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if ac != 0 {
		Z = ab
		aa = ac
		goto E
	}
	ad = ab
	goto p
i:
	if V != 0 {
		goto F
	}
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
f:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aY == aX {
		goto H
	}
	aZ = aX
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn12199(m, aY, aZ, b0, 18, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	V = aW
	goto i
a:
	m.StepsLeft = b
	return
g:
	if l1 != 0 {
		aW = U
		goto f
	}
	w = 0
	m.StepsLeft = b - 1
	Fn12199(m, w, w, w, 18, w)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	V = U
	goto i
q:
	j = ae
	o = e
	af = n
	y = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	z = m.T0[a7].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	if z == 0 {
		U = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ba = Fn12865(m, l1, j, 2)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	m.StepsLeft = b - 1
	bd = Fn12865(m, l1, j, 1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	ag = y + 1
	ah = af + base.B2i32(a9 == 3)
	ai = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ai != 0 {
		j = ai
		o = o + 4
		af = ah
		y = ag
		goto J
	}
	f = ag
	aj = base.B2i32(ah == 0)
	goto r
s:
	aV = 1
	goto z
u:
	C = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e + C<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if D == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if r == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if bk == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto c
	}
	an = r + 4
	ao = 0
	g = D
	F = E
	p = an
	G = base.B2i32(base.B2i32(E == ao) == ao)
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bn = Fn12866(m, bm, F)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = p + 4
	if I == 0 {
		av = g
		aw = I
		ax = aq
		goto k
	}
	ar = g
	as = I
	at = aq
N:
	g = ar
	F = as
	p = at
	G = 1
	goto j
b:
	aJ = C + 1
	if aJ != f {
		C = aJ
		goto K
	}
	goto v
c:
	J = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if J == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	s = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if s == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if bs == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		goto b
	}
	ay = s + 4
	az = 0
	h = J
	L = K
	q = ay
	N = base.B2i32(base.B2i32(K == az) == az)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bv = Fn12866(m, bu, L)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto P
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = q + 4
	if P == 0 {
		aG = h
		aH = P
		aI = aB
		goto m
	}
	aC = h
	aD = P
	aE = aB
Q:
	h = aC
	L = aD
	q = aE
	N = 1
	goto l
k:
	g = av
	F = aw
	p = ax
	G = 0
	goto j
M:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 0
	m.StepsLeft = b - 1
	Fn12850(m, l1, bp, 1021, 9079060, au, au)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
L:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl == 0 {
		goto c
	}
	ap = g + 4
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		av = ap
		aw = H
		ax = p
		goto k
	}
	ar = ap
	as = H
	at = an
	goto N
m:
	h = aG
	L = aH
	q = aI
	N = 0
	goto l
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = 0
	m.StepsLeft = b - 1
	Fn12850(m, l1, bx, 1001, 9079101, aF, aF)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
O:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt == 0 {
		goto b
	}
	aA = h + 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O == 0 {
		aG = aA
		aH = O
		aI = q
		goto m
	}
	aC = aA
	aD = O
	aE = ay
	goto Q
y:
	l = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u != 0 {
		goto R
	}
	if l == 0 {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bO == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bR = Fn12224(m, aQ, 8399150, l, d)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	T = bR
n:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	if bU != 0 {
		goto U
	}
	aR = k
V:
	if T != 0 {
		goto W
	}
	aS = aR
X:
	i = aS
	goto d
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bB = Fn12224(m, bA, 8425097, 0, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto Y
	}
	aL = k
Z:
	i = aL
	goto d
Y:
	aL = -1
	goto Z
R:
	if l == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bG == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bJ = Fn12224(m, aN, u, l, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto ac
	}
	aP = k
ad:
	i = aP
	goto d
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bE = Fn12224(m, bD, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto ae
	}
	aM = k
af:
	i = aM
	goto d
ae:
	aM = -1
	goto af
ab:
	m.StepsLeft = b - 1
	bH = Fn12224(m, aN, u, 0, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto ag
	}
	aO = k
ah:
	i = aO
	goto d
ag:
	aO = -1
	goto ah
ac:
	aP = -1
	goto ad
S:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bM = Fn12224(m, bL, 8399150, 0, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	T = bM
	goto n
T:
	m.StepsLeft = b - 1
	bP = Fn12224(m, aQ, 8399150, 0, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	T = bP
	goto n
U:
	aR = 2
	goto V
W:
	aS = -1
	goto X
A:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bW = bV | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bW)
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b
	return
H:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = bY
	goto I
F:
	x = e
	a0 = V
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if W != 0 {
		goto aj
	}
ak:
	a3 = a0 - 1
	if a3 != 0 {
		x = x + 4
		a0 = a3
		goto ai
	}
	goto G
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a1 != 0 {
		goto al
	}
	a2 = W
am:
	b5 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ak
al:
	b2 = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = b4
	goto am
}
func Fn12924(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ao, e, c, E, ap, f, F, aq, ar, g, G, as, at, H, au int32
	var av, aw, h, I, ax, ay, i, J, az, aA, K, aB, aC, aD, aE, aF int32
	var j, L, aG, aH, k, N, aI, aJ, O, aK, P, aL, aM, aN, l, Q int32
	var aO, aP, n, R, aQ, aR, aS, aT, o, S, aU, aV, p, T, aW, aX int32
	var aY, aZ, q, U, a0, a1, r, V, a2, a3, s, W, a4, a5, a6, a7 int32
	var a8, a9, t, X, ba, bb, u, Y, bc, bd, be, bf, v, Z, bg, bh int32
	var w, aa, bi, bj, ab, x, ac, bk, bl, ad, bm, bn, bo, bp, y, ae int32
	var bq, br, z, af, bs, bt, A, ag, bu, bv, ah, bw, bx, ai, d, aj int32
	var ak, by, bz, bA, bB, bC, B, al, bD, bE, C, am, bF, bG, bH, bI int32
	var bJ, bK, an, bL int32
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return
n:
	if 0 < D {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto o
p:
	ao = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(ao+e<<2)))
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	switch E - 2 {
	case 0, 19:
		goto s
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto b
	case 2, 3:
		goto t
	case 4, 5, 6:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 20, 21, 22:
		goto A
	case 23:
		goto B
	case 24:
		goto C
	default:
	}
	switch E - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	an = e + 1
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if an < bL {
		e = an
		goto r
	}
	goto q
D:
	bJ = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bJ].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
z:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if B == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(b, uint32(B)))
	bD = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bD].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	C = al
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(C)))
	bF = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bF].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if am != 0 {
		C = am
		goto F
	}
c:
	bH = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bH].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
A:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if y == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(y)))
	bq = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bq].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	z = ae
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(z)))
	bs = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bs].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if af != 0 {
		z = af
		goto G
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if A != 0 {
		goto H
	}
I:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if ai != 0 {
		goto J
	}
K:
	bB = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bB].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
s:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if v == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(b, uint32(v)))
	bg = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bg].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	w = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(w)))
	bi = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bi].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aa != 0 {
		w = aa
		goto L
	}
e:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if ab != 0 {
		goto M
	}
N:
	ad = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if ad != 0 {
		goto O
	}
P:
	bo = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bo].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
y:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(b, uint32(t)))
	ba = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[ba].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	u = X
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)))
	bc = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bc].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Y != 0 {
		u = Y
		goto Q
	}
f:
	be = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[be].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
x:
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if q == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(q)))
	a0 = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[a0].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if U == 0 {
		goto g
	}
	r = U
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(r)))
	a2 = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if V != 0 {
		r = V
		goto R
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if s != 0 {
		goto S
	}
T:
	a8 = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[a8].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
u:
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(o)))
	aU = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aU].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	p = S
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(p)))
	aW = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aW].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if T != 0 {
		p = T
		goto U
	}
h:
	aY = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aY].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	aO = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aO].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Q == 0 {
		goto i
	}
	n = Q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(n)))
	aQ = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if R != 0 {
		n = R
		goto V
	}
i:
	aS = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aS].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
v:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(b, uint32(j)))
	aG = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aG].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L == 0 {
		goto j
	}
	k = L
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(k)))
	aI = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aI].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N != 0 {
		k = N
		goto W
	}
j:
	O = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if O != 0 {
		goto X
	}
Y:
	P = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if P != 0 {
		goto Z
	}
aa:
	aM = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aM].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	aE = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aE].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
C:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	ax = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	i = I
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	az = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[az].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if J != 0 {
		i = J
		goto ab
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if K != 0 {
		goto ac
	}
ad:
	aC = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aC].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	aq = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[aq].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	g = F
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	as = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[as].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if G != 0 {
		g = G
		goto ae
	}
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if H != 0 {
		goto af
	}
ag:
	av = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[av].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	Fn12920(m, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
af:
	m.StepsLeft = a - 1
	Fn13099(m, H)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto ag
ac:
	m.StepsLeft = a - 1
	Fn13099(m, K)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto ad
X:
	m.StepsLeft = a - 1
	Fn12806(m, O)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = a - 1
	Fn13099(m, P)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto aa
S:
	W = *(*int32)(unsafe.Add(b, uint32(s)))
	if W != 0 {
		goto ah
	}
ai:
	a6 = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[a6].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto T
ah:
	a4 = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, W)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto ai
M:
	x = ab
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(x)))
	bk = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bk].(func(*base.Module, int32))(m, x)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ac != 0 {
		x = ac
		goto aj
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bm].(func(*base.Module, int32))(m, ad)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto P
H:
	ag = *(*int32)(unsafe.Add(b, uint32(A)+16))
	if ag != 0 {
		goto ak
	}
	ah = A
al:
	bw = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bw].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto I
ak:
	m.StepsLeft = a - 1
	Fn12720(m, ag)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(c)+24))
	ah = bv
	goto al
J:
	d = ai
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)))
	ak = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if ak != 0 {
		goto an
	}
m:
	bz = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[bz].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aj != 0 {
		d = aj
		goto am
	}
	goto K
an:
	m.StepsLeft = a - 1
	Fn12720(m, ak)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn13923(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, p, q, e, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, k, d, l, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, n, o, i, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, E, X, Z, as, au, aJ, aL, a3, a5, bj, bl
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if j == 0 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	m.StepsLeft = c - 1
	Fn13928(m, j, p<<1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(r) <= uint32(e) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(s) <= uint32(e) {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(e) < uint32(u) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if k != 0 {
		goto p
	}
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if ad == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	m.StepsLeft = c - 1
	Fn13928(m, ae, af)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if f == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(ah) <= uint32(f) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ai) <= uint32(f) {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(f) < uint32(ak) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if g == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(ay) <= uint32(g) {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(az) <= uint32(g) {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(g) < uint32(aB) {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = c - 1
	Fn13929(m, b, aP, aQ)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if h == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(aS) <= uint32(h) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aT) <= uint32(h) {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(h) < uint32(aV) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if n != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(a9) <= uint32(l0) {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ba) <= uint32(l0) {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(l0) < uint32(bc) {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if w != 0 {
		goto v
	}
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	if y != 0 {
		goto w
	}
x:
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	goto b
v:
	m.StepsLeft = c - 1
	Fn13925(m, b, e)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
w:
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 75669840
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = D - A
	E = 75669876
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = F - 1
	goto x
p:
	d = k
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	Fn13929(m, b, I, J)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(L) <= uint32(d) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(N) <= uint32(d) {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(d) < uint32(P) {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
f:
	if l != 0 {
		d = l
		goto y
	}
	goto q
m:
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	if T != 0 {
		goto A
	}
B:
	ab = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if R == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn13925(m, b, d)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
z:
	O = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d
	goto f
A:
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 75669840
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = Y - V
	Z = 75669876
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = aa - 1
	goto B
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if am != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	if ao != 0 {
		goto D
	}
E:
	aw = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	goto d
C:
	m.StepsLeft = c - 1
	Fn13925(m, b, f)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
D:
	ap = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 75669840
	at = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = at - aq
	au = 75669876
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = av - 1
	goto E
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aD != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, _consts[82]))
	if aF != 0 {
		goto G
	}
H:
	aN = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	m.T0[aN].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	goto c
F:
	m.StepsLeft = c - 1
	Fn13925(m, b, g)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
G:
	aG = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 75669840
	aK = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aK - aH
	aL = 75669876
	aM = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = aM - 1
	goto H
j:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aX != 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[82]))
	if aZ != 0 {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	m.T0[a7].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
t:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h
	goto e
I:
	m.StepsLeft = c - 1
	Fn13925(m, b, h)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 75669840
	a4 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = a4 - a1
	a5 = 75669876
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = a6 - 1
	goto K
l:
	if n != 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, _consts[82]))
	if bf != 0 {
		goto M
	}
N:
	bn = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = c - 1
	m.T0[bn].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = c
	return
u:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l0
	m.StepsLeft = c
	return
L:
	m.StepsLeft = c - 1
	Fn13925(m, b, l0)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = c
	return
M:
	bg = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 75669840
	bk = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bk - bh
	bl = 75669876
	bm = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = bm - 1
	goto N
}
func Fn14233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, f, i, J, o, aG, aH, K, aI, L, aJ, aK, aL, N, aM, O int32
	var P, c, aN, z, aO, Q, aP, l, j, A, R, S, aQ, T, U, V int32
	var W, X, Y, B, Z, aR, aa, aS, C, ab, D, ac, ad, ae, af, E int32
	var ag, ah, aT, ai, aj, ak, F, v, al, w, am, aU, aV, aW, aX, an int32
	var ao, G, aY, ap, aZ, aq, a0, ar, a1, a2, a3, n, a4, p, x, a5 int32
	var a6, d, a7, a8, q, a9, as, h, ba, bb, r, at, au, av, bc, aw int32
	var bd, be, ax, bf, bg, bh, bi, ay, bj, bk, bl, g, y, az, bm, k int32
	var H, bn, bo, bp, bq, s, t, I, aA, br, bs, bt, bu, bv, e int32
	var bw, bx, by, bz, aB, u, bA, aC, bB, bC, aD, bD, bE, bF, aE, bG int64
	var bH int64
	aF = m.G0
	f = aF - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l3 != 0 {
		goto l
	}
	J = 72
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	m.StepsLeft = b - 1
	K = m.T0[aH].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, f+12, 4, bw)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if K != 0 {
		e = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	m.StepsLeft = b - 1
	N = m.T0[aL].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, i, aJ, bx+4)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if N != 0 {
		e = N
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aB = by + (bz + base.I64_extend_i32_u(l3<<2+4))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	O = 101
	P = 16711935
	c = base.I32_rotr(L, int32(24))&P | base.I32_rotr(L&P, int32(8))
	if c == 0 {
		e = O
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c == aN {
		e = O
		goto a
	}
	z = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aO) < uint32(c) {
		e = z
		goto a
	}
	if l2 == 0 {
		goto c
	}
	Q = c - 1
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aP) <= uint32(Q) {
		goto c
	}
	l = l2
	j = Q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A != 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4001 <= uint32(aQ) {
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(j)>>3))+12)))
	if int32(uint32(aR)>>(uint(j&7)%32))&1 != 0 {
		e = z
		goto a
	}
c:
	if l3 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aa = Fn14235(m, o, aB-4, f+4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aa != 0 {
		e = aa
		goto a
	}
	if l4 != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	D = ab - 200
	if D <= 0 {
		G = C
		goto i
	}
	ac = ab - 201
	ad = base.I32_div_u_s(ac, int32(200))
	ae = 3
	if ad&ae != ae {
		goto q
	}
	ak = D
	F = C
r:
	if uint32(ac) < 600 {
		G = F
		goto i
	}
	v = ak - 600
	al = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v + i
	am = 600
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+400))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+200))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	an = al + aU + aV + aW + aX
	ao = 800
	if ao < v+am {
		v = v - ao
		al = an
		goto s
	}
	G = an
i:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G != aY {
		e = 101
		goto a
	}
h:
	if l2 != 0 {
		goto t
	}
u:
	if c != 1 {
		goto j
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+150)))
	if aq == a0 {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+150)) = uint16(aq)
j:
	ar = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	n = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a2, c, ar)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if n != 0 {
		goto v
	}
	as = ar
w:
	h = as
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	if l3 != 0 {
		goto y
	}
	if h == 0 {
		r = 1
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	r = base.B2i32(bb&8 == 0)
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if uint32(av) <= 3 {
		goto z
	}
	if r == 0 {
		goto f
	}
A:
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	bc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	aw = m.T0[bc].(func(*base.Module, int32, int32, int32, int64) int32)(m, at, i, base.I32_wrap_i64(aE), aE*base.I64_extend_i32_u(c-1))
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(be) < uint32(c) {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ax == 0 {
		s = aw
		t = h
		goto g
	}
	m.StepsLeft = b - 1
	Fn14236(m, ax, c, i)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	s = aw
	t = h
g:
	if t == 0 {
		e = s
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aA != 0 {
		goto D
	}
E:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if c == 1 {
		goto F
	}
G:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn13977(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	e = s
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
l:
	J = 68
	goto m
b:
	m.StepsLeft = b
	return 0
o:
	R = base.I32_div_u_s(j, A)
	S = *(*int32)(unsafe.Add(a, uint32(l+R<<2)+12))
	if S != 0 {
		l = S
		j = j - A*R
		goto n
	}
	goto c
p:
	T = l + 12
	U = base.I32_rem_u_s(j, int32(125))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<2)))
	if V == 0 {
		goto c
	}
	W = V
	X = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == j+1 {
		e = z
		goto a
	}
	Y = X + 1
	if Y != 125 {
		goto I
	}
	B = 0
J:
	Z = *(*int32)(unsafe.Add(a, uint32(T+B<<2)))
	if Z != 0 {
		W = Z
		X = B
		goto H
	}
	goto c
I:
	B = Y
	goto J
q:
	af = (ad + 1) & 3
	E = D
	ag = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = E - 200
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E+i))))
	ai = ag + aT
	aj = af - 1
	if aj != 0 {
		af = aj
		E = ah
		ag = ai
		goto K
	}
	ak = ah
	F = ai
	goto r
t:
	m.StepsLeft = b - 1
	ap = Fn14181(m, l2, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if ap != 0 {
		e = ap
		goto a
	}
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a5 != 0 {
		bC = *(*int64)(unsafe.Add(a, uint32(p)+16))
		aD = 1
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = bC + aD
		bD = *(*int64)(unsafe.Add(a, uint32(x)+32))
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = bD + aD
		as = x
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a9 == 0 {
		d = q
		goto L
	}
	bA = *(*int64)(unsafe.Add(a, uint32(p)+16))
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bA + aC
	bB = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = bB + aC
	h = q
	goto x
y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ba != 0 {
		r = 1
		goto e
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	r = base.B2i32(bE <= bF)
	goto e
f:
	if l3|h != 0 {
		s = 0
		t = h
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bh = bg | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	ay = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, f+8, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bl = bk & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bl)
	if ay != 0 {
		e = ay
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+28)))
	if y&17 == 0 {
		goto d
	}
	az = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(az)
	if y&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	bm = az ^ 3
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bm)
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	if H != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if bn == 0 {
		goto k
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(bo)
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	if y&8 != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bp != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
d:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	t = bq
	goto g
z:
	if base.B2i32(av == 0)&r != 0 {
		goto A
	}
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	goto C
M:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = g
	goto k
D:
	base.MemoryCopy(m, I, i, aA)
	goto E
F:
	bG = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bH
	goto G
}
func Fn14298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bA, c, D, am, an, bB, E, F, bC, bD, bE, bF, ao, G, ap int32
	var bG, bH, bI, aq, bJ, bK, bL, bM, ar, as, bN, H, I, at, bO, bP int32
	var bQ, J, au, av, K, L, aw, n, N, ax, bR, bS, bT, r, ay, bU int32
	var O, e, bV, az, aA, bW, aB, P, aC, bX, Q, bY, aD, aE, aF, aG int32
	var aH, aI, o, aJ, R, S, aK, aL, T, bZ, aM, s, t, U, V, aN int32
	var b0, g, aO, W, aP, b1, X, b2, aQ, aR, aS, aT, aU, aV, p, aW int32
	var Y, Z, aX, y, aY, aa, aZ, b3, q, a0, a1, ab, b4, a2, b5, d int32
	var f, a3, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, a4, cg, a5, ch int32
	var ci, cj, ck, a6, a7, a8, cl, ac, cm, cn, ad, ae, co, cp, a9, cq int32
	var cr, ba, cs, u, ct, bb, bc, i, h, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, bd, cE, z, A, be, bf, af, bg, bh, cF, cG, j, cH int32
	var bi, ag, B, v, bj, w, bk, ah, bl, bm, bn, bo, bp, cI, k, bq int64
	var C, br, ai, bs, bt, bu, bv, bw, cJ, l, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aj int64
	var bx, ak, al, by, bz int64
	_, _ = cy, cA
	x = 0
	bi = 0
	bA = m.G0
	c = bA - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if D == x {
		j = x
		goto c
	}
	am = 64
	if uint32(am) <= uint32(D) {
		goto o
	}
	an = D
p:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = bB
	ag = bi
	B = bi
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*int16)(unsafe.Add(a, uint32(E))))
	if F != -2 {
		goto r
	}
s:
	v = int64(1)<<(uint(ag)%64) | B
j:
	bj = ag + 1
	if base.I64_extend_i32_u(an) != bj {
		E = E + 2
		ag = bj
		B = v
		goto q
	}
	if v == 0 {
		j = x
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF != 0 {
		j = x
		goto c
	}
	ao = 0
	G = ao
	ap = ao
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bI = bH & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bI)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if aq != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	bL = Fn14313(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	H = bL
	I = ar
	at = base.B2i32(ar == 0)
w:
	if at != 0 {
		goto x
	}
y:
	if H == 101 {
		goto z
	}
	J = H
	au = 20
	av = I
A:
	if av&255 != 0 {
		j = J
		goto c
	}
	K = J
	L = au
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K != 0 {
		z = K
		A = aw
		goto g
	}
	n = aw
	N = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	bf = n
	af = 0
E:
	bg = 0
	if l4|base.B2i32(L < bg)|(af|base.B2i32(bf == bg)) != 0 {
		j = af
		goto c
	}
	m.StepsLeft = b - 1
	bh = Fn14075(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cG == 0 {
		K = bh
		L = -1
		goto B
	}
	j = bh
c:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cH
	m.G0 = c + 96
	m.StepsLeft = b
	return j
o:
	an = am
	goto p
r:
	if F < 0 {
		v = B
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+F*12)+10)))
	if bE&32 == 0 {
		v = B
		goto j
	}
	goto s
F:
	as = 1
	bN = aq - as
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(bN)
	H = 0
	I = ap
	at = as
	goto w
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+8)))
	if bK != 0 {
		goto F
	}
	goto v
a:
	m.StepsLeft = b
	return 0
x:
	if uint32(G) < 9 {
		G = G + 1
		ap = I
		goto t
	}
	goto y
z:
	m.StepsLeft = b - 1
	bO = Fn14075(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	J = bO
	au = -1
	av = bQ
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	if z != 101 {
		goto G
	}
	be = 0
H:
	bf = A
	af = be
	goto E
I:
	z = bd
	A = h
	goto g
d:
	cu = *(*int32)(unsafe.Add(a, _consts[82]))
	if cu != 0 {
		goto J
	}
K:
	cC = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if i|base.B2i32(h == 0) != 0 {
		z = i
		A = h
		goto g
	}
	m.StepsLeft = b - 1
	bd = Fn14074(m, l0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bd == 0 {
		n = h
		N = N + 1
		goto C
	}
	goto I
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(bZ)+8)))
	if bq == 0 {
		goto L
	}
	s = aL
	t = T
	U = 20
	V = 0
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(s) {
		goto N
	}
	g = s + e
	aO = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= aO {
		goto O
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	aP = W & 255
	if 0 <= W {
		goto P
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= X {
		goto Q
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	br = base.I64_extend_i32_u(aQ) & 255
	if 0 <= aQ {
		l = br
		p = g
		goto e
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ai = 255
	bs = base.I64_extend_i32_u(aR)&ai ^ (base.I64_extend_i32_u(W)&ai<<14 ^ base.I64_extend_i32_u(X)&ai<<7 ^ br<<21) ^ 270548992
	if 0 <= aR {
		l = bs
		p = g + 3
		goto e
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	bt = base.I64_extend_i32_u(aS)&255 ^ bs<<7 ^ 16384
	if 0 <= aS {
		l = bt
		p = g + 4
		goto e
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bu = base.I64_extend_i32_u(aT)&255 ^ bt<<7 ^ 16384
	if 0 <= aT {
		l = bu
		p = g + 5
		goto e
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	bv = base.I64_extend_i32_u(aU)&255 ^ bu<<7 ^ 16384
	if 0 <= aU {
		l = bv
		p = g + 6
		goto e
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	bw = base.I64_extend_i32_u(aV)&255 ^ bv<<7 ^ 16384
	if 0 <= aV {
		l = bw
		p = g + 7
		goto e
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	l = cJ | bw<<8 ^ 32768
	p = g + 8
e:
	if 4294967296 <= uint64(l) {
		goto R
	}
	aW = base.I32_wrap_i64(l)
S:
	Y = aW
	Z = p - g + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = Y
	aX = Z&255 + s
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(y) < 128 {
		aa = y
		aZ = aX
		goto m
	}
	aY = 1
	q = y
	a0 = aX
	a1 = aY
	ab = int32(uint32(y-12) >> (uint(aY) % 32))
T:
	b4 = base.B2i32(uint32(ab+t) <= uint32(r))
	if b4 == 0 {
		goto U
	}
	d = t + e
	f = c + 56
	switch q {
	case 0, 11:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8, 9:
		goto ad
	case 10:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(q-12) >> (uint(ac) % 32))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(q&ac<<(uint(ac)%32))+uint32(_consts[88]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cm)
b:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = cn + V
	if base.B2i32(int64(uint64(v)>>(uint(C)%64))&1 == 0)|base.B2i32(63 < uint64(C)) != 0 {
		goto h
	}
	ae = 0
	if l4 == ae {
		u = ae
		goto i
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if co&8 == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cp&8 == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(ad)))
	al = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(al) < uint64(ak) {
		goto af
	}
	by = al - ak
ag:
	if uint64(by) < 3 {
		u = ae
		goto i
	}
h:
	a9 = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+U)))
	m.StepsLeft = b - 1
	ba = Fn14290(m, c+56, ad, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ba != 0 {
		i = a9
		h = ba
		goto d
	}
	u = a9
i:
	if a1 != 0 {
		goto ah
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[89]))))
	bb = ct
ai:
	bc = 0
	bz = C + 1
	if uint64(bq) <= uint64(bz) {
		i = u
		h = bc
		goto d
	}
	if uint32(ab+t) <= uint32(r) {
		s = a0
		t = bb + t
		U = U + 4
		V = V + 40
		C = bz
		goto M
	}
	i = u
	h = bc
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	j = 7
	goto c
D:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	m.StepsLeft = b - 1
	Fn14076(m, l0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r < 0 {
		goto ak
	}
	O = r + 5
	m.StepsLeft = b - 1
	e = Fn13931(m, base.I64_extend_i32_u(O))
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	if O != 0 {
		goto al
	}
am:
	az = 0
	m.StepsLeft = b - 1
	aA = Fn14133(m, l0, az, r, e, az)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aA != 0 {
		i = aA
		h = n
		goto d
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aB {
		goto an
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aC = P & 255
	if 0 <= P {
		goto ao
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= Q {
		goto ap
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bk = base.I64_extend_i32_u(aD) & 255
	if 0 <= aD {
		k = bk
		o = e
		goto f
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ah = 255
	bl = base.I64_extend_i32_u(aE)&ah ^ (base.I64_extend_i32_u(P)&ah<<14 ^ base.I64_extend_i32_u(Q)&ah<<7 ^ bk<<21) ^ 270548992
	if 0 <= aE {
		k = bl
		o = e + 3
		goto f
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	bm = base.I64_extend_i32_u(aF)&255 ^ bl<<7 ^ 16384
	if 0 <= aF {
		k = bm
		o = e + 4
		goto f
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bn = base.I64_extend_i32_u(aG)&255 ^ bm<<7 ^ 16384
	if 0 <= aG {
		k = bn
		o = e + 5
		goto f
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bo = base.I64_extend_i32_u(aH)&255 ^ bn<<7 ^ 16384
	if 0 <= aH {
		k = bo
		o = e + 6
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bp = base.I64_extend_i32_u(aI)&255 ^ bo<<7 ^ 16384
	if 0 <= aI {
		k = bp
		o = e + 7
		goto f
	}
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	k = cI | bp<<8 ^ 32768
	o = e + 8
f:
	if 4294967296 <= uint64(k) {
		goto aq
	}
	aJ = base.I32_wrap_i64(k)
ar:
	R = aJ
	S = o - e + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(aK) <= 98307 {
		aL = S & 255
		T = aK
		goto k
	}
	i = 11
	h = n
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8583499
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 94520
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964847
	ay = 11
	m.StepsLeft = b - 1
	Fn13920(m, ay, 8838207, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	j = ay
	goto c
al:
	base.MemoryFill(m, e, int32(0), O)
	goto am
an:
	aL = 1
	T = aB
	goto k
ao:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = bX&127<<7 | aC
	S = 2
	goto n
ap:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = Q&255 | (aC<<7&16256 | bY&127<<14)
	S = 3
	goto n
aq:
	aJ = -1
	goto ar
L:
	aM = 0
	i = aM
	h = aM
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 94551
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8583499
	aN = 11
	m.StepsLeft = b - 1
	Fn13920(m, aN, 8838207, c+32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	i = aN
	h = 0
	goto d
m:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[89]))))
	q = aa
	a0 = aZ
	a1 = 0
	ab = b3
	goto T
O:
	aa = aO
	aZ = s + 1
	goto m
P:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = b1&127<<7 | aP
	Z = 2
	goto l
Q:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Y = X&255 | (aP<<7&16256 | b2&127<<14)
	Z = 3
	goto l
R:
	aW = -1
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 94557
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8583499
	a2 = 11
	m.StepsLeft = b - 1
	Fn13920(m, a2, 8838207, c+16)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	u = a2
	goto i
ad:
	cl = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(q - 8)
	goto b
ac:
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aj = cX + (cY<<48 | cZ<<56 | c0<<40 | c1<<32 | c2<<24 | c3<<16 | c4<<8)
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	a6 = 8
	if aj&4503599627370495 != 0 {
		goto as
	}
	a7 = a6
at:
	bx = 9218868437227405312
	if aj&bx != bx {
		goto au
	}
	a8 = a7
av:
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a8)
	goto b
ab:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ck = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(f))) = cP + (cV<<48 | cW<<56 | cU<<40 | cT<<32 | cS<<24 | cR<<16 | cQ<<8)
	goto b
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cj = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(f))) = cL | (cN<<16 | cO<<24 | cM<<8) | base.I64_extend_i32_u(ch|ci<<8)<<32
	goto b
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cg)
	a5 = 16711935
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(base.I32_rotr(a4, int32(24))&a5 | base.I32_rotr(a4&a5, int32(8)))
	goto b
Y:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cf = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(cc | (cd<<8 | ce<<16))
	goto b
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cb = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(b9 | ca<<8)
	goto b
W:
	cK = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	b8 = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(f))) = cK
	goto b
V:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b7)
	goto b
ae:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	b6 = 1025
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	goto b
as:
	a7 = 1
	goto at
au:
	a8 = a6
	goto av
af:
	by = ak - al
	goto ag
ah:
	bb = int32(uint32(q-12) >> 1)
	goto ai
J:
	cv = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = 75669840
	cz = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = cz - cw
	cA = 75669876
	cB = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = cB - 1
	goto K
G:
	be = z
	goto H
}
func Fn14889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aY, f, ac, aZ, a0, a1, a2, b, ad, C, a3, a4, a5, u, D, a6 int32
	var ae, af, ag, ah, ai, j, E, a7, a8, aj, p, a9, ba, bb, bc, k int32
	var F, bd, be, ak, q, bf, bg, bh, bi, bj, c, v, w, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, bk, bl, x, G, bm, aw, ax, ay int32
	var az, aA, l, H, bn, bo, aB, r, bp, bq, br, bs, bt, bu, bv, d int32
	var y, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var bw, aN, bx, I, by, aO, i, aP, bz, bA, aQ, bB, s, J, A, t int64
	var bC, aR, bD, g, aS, bE, bF, bG, aT, bH, h, B, aU, aV, bI int64
	var aW, bJ, bK, n, K, bL, bM, bN, bO, bP, L, N, O, P, bQ, bR float64
	var bS, bT, bU, Q, R, bV, bW, bX, bY, bZ, S, T, b0, b1, b2, b3 float64
	var b4, b5, b6, o, U, b7, b8, b9, ca, cb, V, aX, W, X, cc, cd float64
	var ce, cf, cg, Y, Z, ch, ci, cj, ck, cl, aa, ab, cm, cn, co, cp float64
	var cq float64
	_, _, _ = bc, bi, bs
	aY = m.G0
	f = aY - 32
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(ac)+16)))
	if 0 <= aZ {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b = a2
l:
	ad = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = int64(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	aN = int64(1) << (uint(bw) % 64)
	if base.B2i32(aN&1125899907104772 == 0) == ad {
		goto m
	}
	I = aN
n:
	if base.B2i32(b == ad)|base.B2i32(I&6148914691236517205 == 0) != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by + 1
	aO = I & 1347440720
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a4 == 0 {
		goto o
	}
	if base.B2i32(aO == 0) == 0 {
		goto p
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bl)
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	if G&8 != 0 {
		goto q
	}
	if G&36 != 0 {
		goto r
	}
	if G&18 == 0 {
		o = float64(0)
		goto e
	}
	m.StepsLeft = e - 1
	b6 = Fn13937(m, x)
	a = m.M
	e = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto f
	}
	o = b6
e:
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = o
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(U, o)
	aw = f + 16
	ax = f + 24
	ay = base.F64_gt(base.F64_abs(U), base.F64_abs(o))
	if ay != 0 {
		goto s
	}
	az = ax
t:
	b7 = *(*float64)(unsafe.Add(a, uint32(az)))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto u
	}
	aA = aw
v:
	b9 = *(*float64)(unsafe.Add(a, uint32(aA)))
	ca = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(b8, base.F64_add(b9, base.F64_sub(b7, ca)))
	cb = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cb
a:
	m.G0 = f + 32
	m.StepsLeft = e
	return
k:
	m.StepsLeft = e - 1
	a0 = Fn14081(m, l0, 40)
	a = m.M
	e = m.StepsLeft
	a1 = m.ExcPending
	if a1 == 0 {
		b = a0
		goto l
	}
f:
	m.StepsLeft = e
	return
m:
	m.StepsLeft = e - 1
	Fn14102(m, C, 0)
	a = m.M
	e = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	bx = int64(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	I = int64(1) << (uint(bx) % 64)
	goto n
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	if H&36 != 0 {
		goto w
	}
	if H&8 != 0 {
		goto x
	}
	aT = 0
	if H&18 == 0 {
		h = aT
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bn == 0 {
		h = aT
		goto b
	}
	bo = m.G0
	aB = 16
	r = bo - aB
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	m.StepsLeft = e - 1
	bs = Fn14104(m, bp, r+8, bq, br)
	a = m.M
	e = m.StepsLeft
	bH = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + aB
	h = bH
b:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bt)
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(B-4503599627370496) <= 18437736874454810624 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(B)
	aX = float64(0)
z:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aX
	bv = m.G0
	d = bv - 32
	if uint64(h-4503599627370496) <= 18437736874454810624 {
		goto A
	}
	aa = base.F64_convert_i64_s(h)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aa
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ab
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ab, aa)
	aI = d + 16
	aJ = d + 24
	aK = base.F64_gt(base.F64_abs(ab), base.F64_abs(aa))
	if aK != 0 {
		goto B
	}
	aL = aJ
C:
	cm = *(*float64)(unsafe.Add(a, uint32(aL)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aK != 0 {
		goto D
	}
	aM = aI
E:
	co = *(*float64)(unsafe.Add(a, uint32(aM)))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(cn, base.F64_add(co, base.F64_sub(cm, cp)))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cq
F:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI + h
	goto a
o:
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aO == 0 {
		goto G
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if E&36 != 0 {
		goto H
	}
	if E&8 != 0 {
		goto I
	}
	aQ = 0
	if E&18 == 0 {
		t = aQ
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a7 == 0 {
		t = aQ
		goto d
	}
	a8 = m.G0
	aj = 16
	p = a8 - aj
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	m.StepsLeft = e - 1
	bc = Fn14104(m, a9, p+8, ba, bb)
	a = m.M
	e = m.StepsLeft
	bB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + aj
	s = bB
i:
	if s < 0 {
		A = s
		goto j
	}
	J = s
J:
	if base.B2i32(i <= 0)|base.B2i32(uint64(J) <= uint64(i^9223372036854775807)) != 0 {
		t = J
		goto d
	}
	goto h
G:
	if uint64(i-4503599627370496) <= 18437736874454810624 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(i)
	aW = float64(0)
L:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aW
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	if D&8 != 0 {
		goto M
	}
	if D&36 != 0 {
		goto N
	}
	if D&18 == 0 {
		n = float64(0)
		goto g
	}
	m.StepsLeft = e - 1
	bK = Fn13937(m, u)
	a = m.M
	e = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	n = bK
g:
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = n
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = K
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(K, n)
	ae = f + 16
	af = f + 24
	ag = base.F64_gt(base.F64_abs(K), base.F64_abs(n))
	if ag != 0 {
		goto O
	}
	ah = af
P:
	bL = *(*float64)(unsafe.Add(a, uint32(ah)))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ag != 0 {
		goto Q
	}
	ai = ae
R:
	bN = *(*float64)(unsafe.Add(a, uint32(ai)))
	bO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bM, base.F64_add(bN, base.F64_sub(bL, bO)))
	bP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bP
	goto a
K:
	aP = base.I64_rem_s(i, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(i - aP)
	aW = base.F64_convert_i64_s(aP)
	goto L
M:
	bJ = *(*float64)(unsafe.Add(a, uint32(u)))
	n = bJ
	goto g
N:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	n = base.F64_convert_i64_s(bz)
	goto g
O:
	ah = ae
	goto P
Q:
	ai = af
	goto R
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t + i
	goto a
j:
	if 0 <= i {
		t = A
		goto d
	}
	if A+1 < -9223372036854775807-i {
		goto h
	}
	t = A
	goto d
H:
	bA = *(*int64)(unsafe.Add(a, uint32(j)))
	s = bA
	goto i
I:
	L = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(L, float64(-9.223372036854775e+18)) != 0 {
		A = int64(-9223372036854775807 - 1)
		goto j
	}
	if base.F64_gt(L, float64(9.223372036854775e+18)) != 0 {
		J = 9223372036854775807
		goto J
	}
	s = base.I64_trunc_sat_f64_s(L)
	goto i
p:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if F&36 != 0 {
		goto S
	}
	if F&8 != 0 {
		goto T
	}
	aR = 0
	if F&18 == 0 {
		g = aR
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bd == 0 {
		g = aR
		goto c
	}
	be = m.G0
	ak = 16
	q = be - ak
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = e - 1
	bi = Fn14104(m, bf, q+8, bg, bh)
	a = m.M
	e = m.StepsLeft
	bD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + ak
	g = bD
c:
	bj = m.G0
	c = bj - 32
	if uint64(g-4503599627370496) <= 18437736874454810624 {
		goto U
	}
	S = base.F64_convert_i64_s(g)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(T, S)
	ar = c + 16
	as = c + 24
	at = base.F64_gt(base.F64_abs(T), base.F64_abs(S))
	if at != 0 {
		goto V
	}
	au = as
W:
	b0 = *(*float64)(unsafe.Add(a, uint32(au)))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto X
	}
	av = ar
Y:
	b2 = *(*float64)(unsafe.Add(a, uint32(av)))
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(b1, base.F64_add(b2, base.F64_sub(b0, b3)))
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = b4
Z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bk == 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE + g
	goto a
S:
	bC = *(*int64)(unsafe.Add(a, uint32(k)))
	g = bC
	goto c
T:
	N = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto aa
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto ab
	}
	g = base.I64_trunc_sat_f64_s(N)
	goto c
aa:
	g = int64(-9223372036854775807 - 1)
	goto c
ab:
	g = 9223372036854775807
	goto c
U:
	aS = base.I64_rem_s(g, int64(16384))
	O = base.F64_convert_i64_s(g - aS)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(P, O)
	v = c + 16
	w = c + 24
	al = base.F64_gt(base.F64_abs(P), base.F64_abs(O))
	if al != 0 {
		goto ac
	}
	am = w
ad:
	bQ = *(*float64)(unsafe.Add(a, uint32(am)))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if al != 0 {
		goto ae
	}
	an = v
af:
	bS = *(*float64)(unsafe.Add(a, uint32(an)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bR, base.F64_add(bS, base.F64_sub(bQ, bT)))
	bU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bU
	Q = base.F64_convert_i64_s(aS)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = R
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(R, Q)
	ao = base.F64_gt(base.F64_abs(R), base.F64_abs(Q))
	if ao != 0 {
		goto ag
	}
	ap = w
ah:
	bV = *(*float64)(unsafe.Add(a, uint32(ap)))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ao != 0 {
		goto ai
	}
	aq = v
aj:
	bX = *(*float64)(unsafe.Add(a, uint32(aq)))
	bY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bW, base.F64_add(bX, base.F64_sub(bV, bY)))
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bZ
	goto Z
ac:
	am = v
	goto ad
ae:
	an = w
	goto af
ag:
	ap = v
	goto ah
ai:
	aq = w
	goto aj
V:
	au = ar
	goto W
X:
	av = as
	goto Y
q:
	b5 = *(*float64)(unsafe.Add(a, uint32(x)))
	o = b5
	goto e
r:
	bF = *(*int64)(unsafe.Add(a, uint32(x)))
	o = base.F64_convert_i64_s(bF)
	goto e
s:
	az = aw
	goto t
u:
	aA = ax
	goto v
w:
	bG = *(*int64)(unsafe.Add(a, uint32(l)))
	h = bG
	goto b
x:
	V = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(V, float64(-9.223372036854775e+18)) != 0 {
		goto ak
	}
	if base.F64_gt(V, float64(9.223372036854775e+18)) != 0 {
		goto al
	}
	h = base.I64_trunc_sat_f64_s(V)
	goto b
ak:
	h = int64(-9223372036854775807 - 1)
	goto b
al:
	h = 9223372036854775807
	goto b
y:
	aU = base.I64_rem_s(B, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(B - aU)
	aX = base.F64_convert_i64_s(aU)
	goto z
A:
	aV = base.I64_rem_s(h, int64(16384))
	W = base.F64_convert_i64_s(h - aV)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = X
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(X, W)
	y = d + 16
	z = d + 24
	aC = base.F64_gt(base.F64_abs(X), base.F64_abs(W))
	if aC != 0 {
		goto am
	}
	aD = z
an:
	cc = *(*float64)(unsafe.Add(a, uint32(aD)))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aC != 0 {
		goto ao
	}
	aE = y
ap:
	ce = *(*float64)(unsafe.Add(a, uint32(aE)))
	cf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(cd, base.F64_add(ce, base.F64_sub(cc, cf)))
	cg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cg
	Y = base.F64_convert_i64_s(aV)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = Y
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(Z, Y)
	aF = base.F64_gt(base.F64_abs(Z), base.F64_abs(Y))
	if aF != 0 {
		goto aq
	}
	aG = z
ar:
	ch = *(*float64)(unsafe.Add(a, uint32(aG)))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aF != 0 {
		goto as
	}
	aH = y
at:
	cj = *(*float64)(unsafe.Add(a, uint32(aH)))
	ck = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ci, base.F64_add(cj, base.F64_sub(ch, ck)))
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = cl
	goto F
am:
	aD = y
	goto an
ao:
	aE = z
	goto ap
aq:
	aG = y
	goto ar
as:
	aH = z
	goto at
B:
	aL = aI
	goto C
D:
	aM = aJ
	goto E
}
func Fn14892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Q, aF, R, aG, y, aH, g, aI, aJ, i, q, S, r, z, s, T int64
	var aK, U, aL, t, n, u, V, W, aM, X, aN int64
	var aO, c, Y, aP, aQ, aR, aS, b, Z, A, aT, aU, h, B, aV, aW int32
	var aa, o, aX, aY, aZ, a0, a1, f, j, a2, a3, ab, p, a4, a5, a6 int32
	var a7, a8, d, v, w, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var k, l, an, ao, ap, aq, ar, as, at, au, av, a9, ba, bb, aw, ax int32
	var ay, az, aA int32
	var C, aB, D, E, F, bc, bd, be, bf, bg, G, H, bh, bi, bj, bk float64
	var bl, I, J, bm, bn, bo, bp, bq, K, aC, br, bs, bt, bu, bv, L float64
	var aD, bw, bx, by, bz, bA, N, aE, bB, bC, bD, bE, bF, bG, bH, bI float64
	var bJ, x, O, P, bK, bL, bM, bN, bO float64
	_, _ = a0, a7
	Q = 0
	aO = m.G0
	c = aO - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(Y)+16)))
	if 0 <= aP {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b = aS
m:
	Z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	R = int64(1) << (uint(aF) % 64)
	if base.B2i32(R&1125899907104772 == 0) == Z {
		goto n
	}
	y = R
o:
	if base.B2i32(b == Z)|base.B2i32(y&6148914691236517205 == 0) != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aU == 0 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if base.B2i32(y&1347440720 == 0) == 0 {
		goto r
	}
	if j&8 != 0 {
		goto s
	}
	if j&36 != 0 {
		goto t
	}
	if j&18 == 0 {
		x = float64(0)
		goto b
	}
	m.StepsLeft = e - 1
	bJ = Fn13937(m, f)
	a = m.M
	e = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	x = bJ
b:
	O = base.F64_neg(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(P, O)
	aw = c + 16
	ax = c + 24
	ay = base.F64_gt(base.F64_abs(P), base.F64_abs(O))
	if ay != 0 {
		goto u
	}
	az = ax
v:
	bK = *(*float64)(unsafe.Add(a, uint32(az)))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto w
	}
	aA = aw
x:
	bM = *(*float64)(unsafe.Add(a, uint32(aA)))
	bN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bL, base.F64_add(bM, base.F64_sub(bK, bN)))
	bO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bO
a:
	m.G0 = c + 32
	m.StepsLeft = e
	return
l:
	m.StepsLeft = e - 1
	aQ = Fn14081(m, l0, 40)
	a = m.M
	e = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		b = aQ
		goto m
	}
f:
	m.StepsLeft = e
	return
n:
	m.StepsLeft = e - 1
	Fn14102(m, A, 0)
	a = m.M
	e = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aG = int64(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	y = int64(1) << (uint(aG) % 64)
	goto o
p:
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if B&36 != 0 {
		goto y
	}
	if B&8 != 0 {
		goto z
	}
	if B&18 == 0 {
		q = Q
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aV == 0 {
		q = Q
		goto c
	}
	aW = m.G0
	aa = 16
	o = aW - aa
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = e - 1
	a0 = Fn14104(m, aX, o+8, aY, aZ)
	a = m.M
	e = m.StepsLeft
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + aa
	i = aJ
g:
	if i != int64(-9223372036854775807-1) {
		goto A
	}
B:
	if !(0 <= g) {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g & 9223372036854775807
		goto a
	}
h:
	a1 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(a1)
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(s-4503599627370496) <= 18437736874454810624 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s)
	aB = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aB
	goto q
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g - z
	goto a
i:
	if 0 <= g {
		z = r
		goto d
	}
	if 1-r < -9223372036854775807-g {
		goto h
	}
	z = r
	goto d
c:
	S = 0
	if base.B2i32(g <= S)|base.B2i32(uint64(S-q) <= uint64(g^9223372036854775807)) != 0 {
		z = q
		goto d
	}
	goto h
A:
	if 0 < i {
		r = i
		goto i
	}
	q = i
	goto c
y:
	aI = *(*int64)(unsafe.Add(a, uint32(h)))
	i = aI
	goto g
z:
	C = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(C, float64(-9.223372036854775e+18)) != 0 {
		goto B
	}
	if base.F64_gt(C, float64(9.223372036854775e+18)) != 0 {
		r = 9223372036854775807
		goto i
	}
	i = base.I64_trunc_sat_f64_s(C)
	goto g
C:
	T = base.I64_rem_s(s, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(s - T)
	aB = base.F64_convert_i64_s(T)
	goto D
r:
	if j&36 != 0 {
		goto E
	}
	if j&8 != 0 {
		goto F
	}
	U = 0
	if j&18 == 0 {
		n = U
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a2 == 0 {
		n = U
		goto e
	}
	a3 = m.G0
	ab = 16
	p = a3 - ab
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = e - 1
	a7 = Fn14104(m, a4, p+8, a5, a6)
	a = m.M
	e = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + ab
	t = aL
j:
	if t == int64(-9223372036854775807-1) {
		goto k
	}
	n = t
e:
	u = 0 - n
	a8 = m.G0
	d = a8 - 32
	if uint64(u-4503599627370496) <= 18437736874454810624 {
		goto G
	}
	I = base.F64_convert_i64_s(u)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	J = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(J, I)
	ai = d + 16
	aj = d + 24
	ak = base.F64_gt(base.F64_abs(J), base.F64_abs(I))
	if ak != 0 {
		goto H
	}
	al = aj
I:
	bm = *(*float64)(unsafe.Add(a, uint32(al)))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ak != 0 {
		goto J
	}
	am = ai
K:
	bo = *(*float64)(unsafe.Add(a, uint32(am)))
	bp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bn, base.F64_add(bo, base.F64_sub(bm, bp)))
	bq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bq
L:
	W = n
M:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if a9 == 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	X = aM - W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	bG = *(*float64)(unsafe.Add(a, uint32(b)))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(base.F64_add(bG, bH), base.F64_convert_i64_s(X)), float64(5.421010862427522e-20))), float64(0.5)) == 0 {
		goto a
	}
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ba)
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4890909195324358640
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = K
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(K, aC)
	k = c + 16
	l = c + 24
	an = base.F64_gt(base.F64_abs(K), base.F64_abs(aC))
	if an != 0 {
		goto N
	}
	ao = l
O:
	br = *(*float64)(unsafe.Add(a, uint32(ao)))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if an != 0 {
		goto P
	}
	ap = k
Q:
	bt = *(*float64)(unsafe.Add(a, uint32(ap)))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bs, base.F64_add(bt, base.F64_sub(br, bu)))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4670232263827390464
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = L
	aD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(L, aD)
	aq = base.F64_gt(base.F64_abs(L), base.F64_abs(aD))
	if aq != 0 {
		goto R
	}
	ar = l
S:
	bw = *(*float64)(unsafe.Add(a, uint32(ar)))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		goto T
	}
	as = k
U:
	by = *(*float64)(unsafe.Add(a, uint32(as)))
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bx, base.F64_add(by, base.F64_sub(bw, bz)))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = N
	aE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(N, aE)
	at = base.F64_gt(base.F64_abs(N), base.F64_abs(aE))
	if at != 0 {
		goto V
	}
	au = l
W:
	bB = *(*float64)(unsafe.Add(a, uint32(au)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto X
	}
	av = k
Y:
	bD = *(*float64)(unsafe.Add(a, uint32(av)))
	bE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bC, base.F64_add(bD, base.F64_sub(bB, bE)))
	bF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bF
	W = int64(-9223372036854775807 - 1)
	goto M
E:
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	t = aK
	goto j
F:
	D = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(D, float64(-9.223372036854775e+18)) != 0 {
		goto k
	}
	if base.F64_gt(D, float64(9.223372036854775e+18)) != 0 {
		n = 9223372036854775807
		goto e
	}
	t = base.I64_trunc_sat_f64_s(D)
	goto j
G:
	V = base.I64_rem_s(u, int64(16384))
	E = base.F64_convert_i64_s(u - V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(F, E)
	v = d + 16
	w = d + 24
	ac = base.F64_gt(base.F64_abs(F), base.F64_abs(E))
	if ac != 0 {
		goto Z
	}
	ad = w
aa:
	bc = *(*float64)(unsafe.Add(a, uint32(ad)))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		goto ab
	}
	ae = v
ac:
	be = *(*float64)(unsafe.Add(a, uint32(ae)))
	bf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bd, base.F64_add(be, base.F64_sub(bc, bf)))
	bg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bg
	G = base.F64_convert_i64_s(V)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = G
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(H, G)
	af = base.F64_gt(base.F64_abs(H), base.F64_abs(G))
	if af != 0 {
		goto ad
	}
	ag = w
ae:
	bh = *(*float64)(unsafe.Add(a, uint32(ag)))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if af != 0 {
		goto af
	}
	ah = v
ag:
	bj = *(*float64)(unsafe.Add(a, uint32(ah)))
	bk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(bi, base.F64_add(bj, base.F64_sub(bh, bk)))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = bl
	goto L
Z:
	ad = v
	goto aa
ab:
	ae = w
	goto ac
ad:
	ag = v
	goto ae
af:
	ah = w
	goto ag
H:
	al = ai
	goto I
J:
	am = aj
	goto K
N:
	ao = k
	goto O
P:
	ap = l
	goto Q
R:
	ar = k
	goto S
T:
	as = l
	goto U
V:
	au = k
	goto W
X:
	av = l
	goto Y
s:
	bI = *(*float64)(unsafe.Add(a, uint32(f)))
	x = bI
	goto b
t:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	x = base.F64_convert_i64_s(aN)
	goto b
u:
	az = aw
	goto v
w:
	aA = ax
	goto x
}
func Fn15204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, p, c, w, ak, al, x, am, an, ao, ap, aq, i, y, z, A int32
	var j, B, q, k, ar, l, as, at, au, r, s, C, D, E, F, t int32
	var av, G, H, I, J, K, aw, ax, L, N, ay, az, aA, aB, O, u int32
	var aC, aD, aE, P, aF, aG, aH, f, g, Q, R, aI, S, T, aJ, e int32
	var aK, v, U, aL, aM, aN, n, V, aO, W, X, aP, aQ, aR, aS, aT int32
	var aU, Y, aV, aW, aX, Z, aY, aZ, aa, ab, a0, a1, a2, o, a3, ac int32
	var a4, a5, a6, a7, a8, a9, ad, ba, bb, bc, ae, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, af, h, bo, bp, ag, bq, br, bs, bt, ah int32
	var bu, bv, bw, d int32
	var ai int64
	_ = bm
	aj = m.G0
	p = aj - 16
	m.G0 = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4, 5, 6, 7, 8, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 28:
		goto n
	default:
	}
	switch l1 - 101 {
	case 0:
		goto o
	default:
	case 15:
		goto p
	case 16:
		goto q
	case 21:
		goto r
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ag == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bq = Fn15234(m, ag, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	d = bq
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return d
t:
	m.StepsLeft = b - 1
	bs = Fn15234(m, Z, 11, l2, l3)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bv | bw&15
	d = bs
	goto a
n:
	m.StepsLeft = b - 1
	bm = Fn15201(m, l0, p+15, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 < af {
		goto u
	}
	h = af
v:
	if h == 0 {
		d = h
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, l3, bo+bp, h)
	d = h
	goto a
l:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bh = Fn15239(m, l3, bg, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if 0 < bh {
		goto w
	}
x:
	d = 0
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aY <= 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aZ & -16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < aa {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	bb = Fn15234(m, ba, 11, l2, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = be | bf&15
	d = bb
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aQ == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aR & -16
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	aT = Fn15234(m, aS, 101, l2, l3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aW | aX&15
	d = aT
	goto a
q:
	if l3 == 0 {
		f = l2
		g = l2
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aH
	g = l2
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < 4097 {
		e = R
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == aI {
		e = R
		goto e
	}
	if l2 <= 0 {
		goto D
	}
	S = 0
	m.StepsLeft = b - 1
	T = Fn17006(m, l2, 9104394, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if T == 0 {
		d = S
		goto a
	}
	e = T
e:
	if g < 4097 {
		n = Q
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == aK {
		n = Q
		goto c
	}
	v = 0
	m.StepsLeft = b - 1
	U = Fn17006(m, l2, 9104394, v)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if U != 0 {
		n = U
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == aM {
		d = v
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, e, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	d = v
	goto a
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 <= aA {
		goto E
	}
	if l2 <= 0 {
		goto F
	}
	O = 0
	m.StepsLeft = b - 1
	u = Fn17006(m, l2, 9104394, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if u == 0 {
		d = O
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17010(m, aD, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	P = u
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 != 0 {
		goto H
	}
I:
	d = 1
	goto a
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		d = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ay = Fn15234(m, N, 10, l2, l3)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	d = ay
	goto a
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		d = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if K == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aw = Fn15234(m, K, 13, l2, l3)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = aw
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i <= 0 {
		goto L
	}
	y = i & 3
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = 0
	if 4 <= uint32(i) {
		goto M
	}
	C = j
	D = j
N:
	E = y
	F = C
	t = A + (D + z)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = F + base.B2i32(av == 10)
	H = 1
	I = E - H
	if I != 0 {
		E = I
		F = G
		t = t + H
		goto O
	}
	d = G
	goto a
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = aq
	goto a
g:
	x = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x < am {
		d = x
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	ao = Fn15234(m, an, 2, l2, l3)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = ao
	goto a
f:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if w == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ak = Fn15234(m, w, 1, l2, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = ak
	goto a
P:
	d = 0
	goto a
b:
	m.StepsLeft = b
	return 0
L:
	d = 0
	goto a
M:
	B = j
	q = j
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + (A + z)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 10
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	r = B + base.B2i32(ar == l) + base.B2i32(as == l) + base.B2i32(at == l) + base.B2i32(au == l)
	s = q + 4
	if i&2147483644 != s {
		B = r
		q = s
		goto Q
	}
	if y == 0 {
		d = r
		goto a
	}
	C = r
	D = s
	goto N
K:
	d = 0
	goto a
J:
	d = 0
	goto a
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = aB
	goto G
F:
	d = 0
	goto a
H:
	base.MemoryCopy(m, P, l3, l2)
	goto I
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = l2
	g = aG
	goto d
D:
	d = 0
	goto a
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != V {
		goto R
	}
S:
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X == n {
		d = W
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, X, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	d = W
	goto a
R:
	m.StepsLeft = b - 1
	Fn17010(m, V, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto S
B:
	d = 0
	goto a
y:
	d = 0
	goto a
z:
	ab = aa
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	o = Fn15231(m, a0, a1+a2, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a5 | a6&15
	if o <= 0 {
		d = o
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7 + o
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8 - o
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a9 & -16
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < ad {
		ab = ad
		goto T
	}
	goto A
w:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bk = Fn15239(m, l3, bj, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if 0 < bk {
		d = 1
		goto a
	}
	goto x
u:
	h = l2
	goto v
s:
	d = 0
	goto a
}
func Fn15668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, ds, dt, E, du, F, bc, bd, be, bf, bg, l, bh, bi, bj int32
	var bk, n, d, dv, bl, dw, dx, bm, dy, dz, o, bn, bo, f, bp, bq int32
	var p, br, bs, bt, bu, bv, q, bw, j, r, bx, G, by, dA, dB, H int32
	var dC, bz, bA, bB, bC, dD, dE, I, J, K, dF, bD, dG, L, s, bE int32
	var bF, bG, N, bH, bI, O, P, bJ, bK, Q, R, bL, S, T, bM, U int32
	var V, bN, bO, bP, bQ, bR, bS, bT, bU, dH, W, bV, bW, X, bX, Y int32
	var Z, bY, aa, ab, bZ, ac, ad, b0, b1, ae, b2, b3, dI, dJ, dK, b4 int32
	var af, dL, b5, dM, dN, ag, b6, dO, dP, ah, b7, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, ai, aj, ak, d0, b8, d1, al, t, b9, ca, cb int32
	var am, cc, cd, an, ao, ce, cf, ap, aq, cg, ar, as, ch, at, au, ci int32
	var cj, ck, cl, cm, cn, co, cp, d2, av, cq, cr, aw, cs, ax, ay, ct int32
	var az, aA, cu, aB, aC, cv, cw, aD, cx, d3, d4, aE, d5, d6, u, cy int32
	var cz, g, cA, cB, v, cC, cD, cE, cF, cG, w, cH, k, x, cI, aF int32
	var cJ, d7, d8, aG, d9, cK, cL, ea, eb, aH, cM, cN, ec, ed, cO, ee int32
	var cP, aI, ef, y, aJ, z, aK, cQ, aL, cR, eg, eh, aM, aN, cS, aO int32
	var ei, ej, aP, ek, el, cT, cU, em, en, cV, eo, cW, aQ, ep, A, aR int32
	var B, aS, cX, aT, cY, eq, er, aU, aV, cZ, aW, es, et, aX, eu, ev int32
	var c0, c1, c2, ew, c3, ex, ey, ez, eA, eB, aY, aZ, c4, eC, eD, eE int32
	var c5, h, eF, eG, eH, eI, eJ, c6, eK, eL, eM, eN, eO, c7, c8, c int32
	var eP, c9, eQ, da, a0, eR, C, a1, D, a2, db, a3, dc, eS, eT, a4 int32
	var a5, dd, a6, eU, eV, a7, eW, eX, de, df, dg, eY, eZ, dh, e0 int32
	var di, a8, dj, e1, e2, dk, e3, a9, dl, e4, e5, dm, dn, ba, do, e6 int64
	var e7, dp, e8, bb, dq, e9, fa, dr int64
	e = 0
	if base.B2i32(base.B2i32(l1 == 3)|base.B2i32(5 < uint32(l1))|(base.B2i32(l2 == e)|l3) == e)|base.B2i32(l1 <= 1) == e {
		goto F
	}
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8976293)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	dh = 0
	m.StepsLeft = b - 1
	Fn16184(m, 3, 118, dh, dh)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
F:
	m.StepsLeft = b - 1
	i = Fn17007(m, 4096, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if i != 0 {
		goto G
	}
	dg = e
H:
	m.StepsLeft = b
	return dg
a:
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	Fn15289(m, l6)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn15291(m, l6)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if E == 0 {
		c = e
		goto b
	}
	if 2048 < l1 {
		goto I
	}
	F = 64
J:
	if l2 != 0 {
		goto K
	}
	bc = 3
L:
	if l2 != 0 {
		goto M
	}
	bd = 1
N:
	if uint32(l1) < 513 {
		goto O
	}
	be = 128
P:
	if uint32(l1) < 4097 {
		goto Q
	}
	bf = 2048
R:
	if uint32(l1) < 2049 {
		goto S
	}
	bg = bf
T:
	if uint32(l1) < 1025 {
		goto U
	}
	l = bg
V:
	bh = 1
	bi = l - bh
	bj = l << (uint(bh) % 32)
	bk = base.B2i32(uint32(l1) < 32)
	n = e
	d = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn15289(m, l6)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[90]))))
	m.StepsLeft = b - 1
	af = Fn15291(m, l6)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b5 {
		goto X
	}
	if b5 != 1 {
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l3)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ag = dN
g:
	if uint32(b4) < uint32(ag) {
		goto Z
	}
	b7 = b4
aa:
	m.StepsLeft = b - 1
	dQ = Fn15661(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		goto c
	}
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dS = Fn15301(m, 0, af, l0, l3, l6)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dU = Fn15353(m, l0, l0, af)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto c
	}
	if l4 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	dY = Fn15350(m, l0, l0, l4)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto c
	}
ad:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = aj - 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d0&4 != 0 {
		goto ae
	}
	if aj == 0 {
		goto af
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d2+ak<<2)))
	cq = 0
	cr = 16
	aw = int32(uint32(av) >> (uint(cr) % 32))
	if aw != 0 {
		goto ag
	}
	cs = cq
ah:
	if aw != 0 {
		goto ai
	}
	ax = av
aj:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto ak
	}
	ct = 0
al:
	if ay != 0 {
		goto am
	}
	az = ax
an:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto ao
	}
	cu = 0
ap:
	if aA != 0 {
		goto aq
	}
	aB = az
ar:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto as
	}
	cv = 0
at:
	if aC != 0 {
		goto au
	}
	cw = aB
av:
	aD = ak<<5 | base.B2i32(av != cq) | cs | ct | cu | cv + base.B2i32(1 < uint32(cw))
h:
	if l1 <= aD {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	d5 = Fn15350(m, l0, l0, l3)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto c
	}
ay:
	u = 2
	cy = 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[91]))))
	dn = 0
	if cz == 0 {
		goto aA
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= 0 {
		goto aB
	}
	ba = base.I64_extend_i32_u(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto aC
	}
	cG = g
	dq = dn
aD:
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(cA+cG<<2-4))))
	fa = base.I64_rem_u_s(e9|dq<<32, ba)
	dr = fa
aE:
	w = base.I32_wrap_i64(dr)
i:
	if w == -1 {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(w)
	cH = cy + 1
	if l != cH {
		u = u + 2
		cy = cH
		goto az
	}
	k = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 2
	cI = bi
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[91]))))
	if bk&base.B2i32(0 <= k) != 0 {
		goto aH
	}
aI:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(x+i))))
	cK = base.I32_rem_u_s(k+d9, aF)
	if l2 != 0 {
		goto aJ
	}
	if cK != 0 {
		goto j
	}
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < cL {
		goto aL
	}
	if cL != 1 {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aH = eb
k:
	cM = aH + k
	if uint32(b7^-1) < uint32(cM) {
		goto aN
	}
	k = cM
	goto aF
b:
	m.StepsLeft = b - 1
	Fn17010(m, i, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if l6 != 0 {
		goto aO
	}
l:
	dg = c
	goto H
I:
	F = 128
	goto J
K:
	bc = 5
	goto L
M:
	bd = 3
	goto N
O:
	be = 64
	goto P
Q:
	bf = 1024
	goto R
S:
	bg = 384
	goto T
U:
	l = be
	goto V
aP:
	c = c7
	goto b
m:
	if l5 == 0 {
		goto d
	}
	c2 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch ew - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		c = c2
		goto b
	}
W:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+uint32(_consts[90]))))
	bl = 1
	m.StepsLeft = b - 1
	dw = Fn15663(m, l0, l1, bl, bl, l6)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		c = n
		goto b
	}
	bm = n
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dy = Fn15329(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		goto n
	}
	c = bm
	goto b
aT:
	c = b2
	goto b
n:
	o = 2
	bn = 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))))
	di = 0
	if bo == 0 {
		goto aV
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= 0 {
		goto aW
	}
	a8 = base.I64_extend_i32_u(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 1 {
		goto aX
	}
	bv = f
	dl = di
aY:
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(bp+bv<<2-4))))
	e5 = base.I64_rem_u_s(e4|dl<<32, a8)
	dm = e5
aZ:
	q = base.I32_wrap_i64(dm)
o:
	if q == -1 {
		goto a0
	}
	*(*uint16)(unsafe.Add(a, uint32(o+i))) = uint16(q)
	bw = bn + 1
	if l != bw {
		o = o + 2
		bn = bw
		goto aU
	}
	j = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 2
	bx = bi
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))))
	if bk&base.B2i32(0 <= j) != 0 {
		goto a3
	}
a4:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(r+i))))
	bz = base.I32_rem_u_s(j+dC, G)
	if l2 != 0 {
		goto a5
	}
	if bz != 0 {
		goto p
	}
	bA = 2
a6:
	bB = bA + j
	if uint32(bB) <= uint32(dv^-1) {
		j = bB
		goto a1
	}
a7:
	b2 = 0
	b3 = 1
	m.StepsLeft = b - 1
	dI = Fn15663(m, l0, l1, b3, b3, l6)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		bm = b2
		goto aS
	}
	goto aT
aV:
	q = -1
	goto o
aW:
	q = 0
	goto o
aX:
	bq = f & 2147483646
	p = f<<2 + bp - 8
	br = f
	dj = di
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(p+4))))
	dk = 32
	e3 = base.I64_rem_u_s(e2|dj<<(uint(dk)%64), a8)
	a9 = base.I64_rem_u_s(e1|e3<<(uint(dk)%64), a8)
	bs = 2
	bt = br - bs
	bu = bq - bs
	if bu != 0 {
		bq = bu
		p = p - 8
		br = bt
		dj = a9
		goto a8
	}
	if f&1 == 0 {
		dm = a9
		goto aZ
	}
	bv = bt
	dl = a9
	goto aY
a0:
	c = 0
	goto b
a9:
	m.StepsLeft = b - 1
	dD = Fn15398(m, l0, j)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		goto ba
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = J - 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dF&4 != 0 {
		goto bb
	}
	if J == 0 {
		goto bc
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(dH+K<<2)))
	bV = 0
	bW = 16
	X = int32(uint32(W) >> (uint(bW) % 32))
	if X != 0 {
		goto bd
	}
	bX = bV
be:
	if X != 0 {
		goto bf
	}
	Y = W
bg:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto bh
	}
	bY = 0
bi:
	if Z != 0 {
		goto bj
	}
	aa = Y
bk:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto bl
	}
	bZ = 0
bm:
	if ab != 0 {
		goto bn
	}
	ac = aa
bo:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto bp
	}
	b0 = 0
bq:
	if ad != 0 {
		goto br
	}
	b1 = ac
bs:
	ae = K<<5 | base.B2i32(W != bV) | bX | bY | bZ | b0 + base.B2i32(1 < uint32(b1))
q:
	if ae == l1 {
		goto m
	}
	goto a7
r:
	goto a9
a3:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < by {
		goto bt
	}
	if by != 1 {
		goto bu
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	H = dB
s:
	if uint32(H+j) < uint32(G*G) {
		goto r
	}
	goto a4
bt:
	H = -1
	goto s
bu:
	H = 0
	goto s
p:
	bC = bx - 1
	if bC != 0 {
		r = r + 2
		bx = bC
		goto a2
	}
	goto r
a5:
	if 2 <= uint32(bz) {
		goto p
	}
	bA = 4
	goto a6
ba:
	c = 0
	goto b
bb:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < bD {
		goto bv
	}
	bT = I
bw:
	if J != 0 {
		goto bx
	}
	bU = 0
by:
	ae = bU
	goto q
bv:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = dG
	s = K
	bE = I
	bF = bD
	bG = I
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto bA
	}
	N = -1
bB:
	bH = 0
	bI = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(bI) % 32))
	if P != 0 {
		goto bC
	}
	bJ = bH
bD:
	bK = 0
	if P != 0 {
		goto bE
	}
	Q = O
bF:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto bG
	}
	bL = bK
bH:
	if R != 0 {
		goto bI
	}
	S = Q
bJ:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto bK
	}
	bM = 0
bL:
	if T != 0 {
		goto bM
	}
	U = S
bN:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto bO
	}
	bN = 0
bP:
	if V != 0 {
		goto bQ
	}
	bO = U
bR:
	if s != 0 {
		goto bS
	}
	bP = bJ | base.B2i32(O != bK) | bL | bM | bN + base.B2i32(1 < uint32(bO))
bT:
	bQ = (N^-1)&32 + bE + bP
	bR = 1
	bS = bF - bR
	if bS != 0 {
		L = L + 4
		s = s - bR
		bE = bQ
		bF = bS
		bG = N
		goto bz
	}
	bT = bQ
	goto bw
bA:
	N = bG
	goto bB
bC:
	bJ = bI
	goto bD
bE:
	Q = P
	goto bF
bG:
	bL = 8
	goto bH
bI:
	S = R
	goto bJ
bK:
	bM = 4
	goto bL
bM:
	U = T
	goto bN
bO:
	bN = 2
	goto bP
bQ:
	bO = V
	goto bR
bS:
	bP = bH
	goto bT
bx:
	bU = bT
	goto by
bc:
	ae = 0
	goto q
bd:
	bX = bW
	goto be
bf:
	Y = X
	goto bg
bh:
	bY = 8
	goto bi
bj:
	aa = Z
	goto bk
bl:
	bZ = 4
	goto bm
bn:
	ac = ab
	goto bo
bp:
	b0 = 2
	goto bq
br:
	b1 = ad
	goto bs
c:
	if l6 != 0 {
		goto bU
	}
t:
	c = 0
	goto b
X:
	ag = -1
	goto g
Y:
	ag = 0
	goto g
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b6 {
		goto bV
	}
	if b6 != 1 {
		goto bW
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ah = dP
u:
	b7 = ah
	goto aa
bV:
	ah = -1
	goto u
bW:
	ah = 0
	goto u
ac:
	m.StepsLeft = b - 1
	dW = Fn15398(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		goto ad
	}
	goto c
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < b8 {
		goto bX
	}
	co = ai
bY:
	if aj != 0 {
		goto bZ
	}
	cp = 0
b0:
	aD = cp
	goto h
bX:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = d1
	t = ak
	b9 = ai
	ca = b8
	cb = ai
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto b2
	}
	am = -1
b3:
	cc = 0
	cd = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(cd) % 32))
	if ao != 0 {
		goto b4
	}
	ce = cc
b5:
	cf = 0
	if ao != 0 {
		goto b6
	}
	ap = an
b7:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto b8
	}
	cg = cf
b9:
	if aq != 0 {
		goto ca
	}
	ar = ap
cb:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto cc
	}
	ch = 0
cd:
	if as != 0 {
		goto ce
	}
	at = ar
cf:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto cg
	}
	ci = 0
ch:
	if au != 0 {
		goto ci
	}
	cj = at
cj:
	if t != 0 {
		goto ck
	}
	ck = ce | base.B2i32(an != cf) | cg | ch | ci + base.B2i32(1 < uint32(cj))
cl:
	cl = (am^-1)&32 + b9 + ck
	cm = 1
	cn = ca - cm
	if cn != 0 {
		al = al + 4
		t = t - cm
		b9 = cl
		ca = cn
		cb = am
		goto b1
	}
	co = cl
	goto bY
b2:
	am = cb
	goto b3
b4:
	ce = cd
	goto b5
b6:
	ap = ao
	goto b7
b8:
	cg = 8
	goto b9
ca:
	ar = aq
	goto cb
cc:
	ch = 4
	goto cd
ce:
	at = as
	goto cf
cg:
	ci = 2
	goto ch
ci:
	cj = au
	goto cj
ck:
	ck = cc
	goto cl
bZ:
	cp = co
	goto b0
af:
	aD = 0
	goto h
ag:
	cs = cr
	goto ah
ai:
	ax = aw
	goto aj
ak:
	ct = 8
	goto al
am:
	az = ay
	goto an
ao:
	cu = 4
	goto ap
aq:
	aB = aA
	goto ar
as:
	cv = 2
	goto at
au:
	cw = aC
	goto av
aw:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cx {
		goto cm
	}
	if cx != 1 {
		goto cn
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aE = d4
v:
	if uint32(bc) <= uint32(aE) {
		goto ay
	}
	goto ax
cm:
	aE = -1
	goto v
cn:
	aE = 0
	goto v
aA:
	w = -1
	goto i
aB:
	w = 0
	goto i
aC:
	cB = g & 2147483646
	v = g<<2 + cA - 8
	cC = g
	do = dn
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(v+4))))
	dp = 32
	e8 = base.I64_rem_u_s(e7|do<<(uint(dp)%64), ba)
	bb = base.I64_rem_u_s(e6|e8<<(uint(dp)%64), ba)
	cD = 2
	cE = cC - cD
	cF = cB - cD
	if cF != 0 {
		cB = cF
		v = v - 8
		cC = cE
		do = bb
		goto co
	}
	if g&1 == 0 {
		dr = bb
		goto aE
	}
	cG = cE
	dq = bb
	goto aD
aN:
	m.StepsLeft = b - 1
	em = Fn15661(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		goto ab
	}
	goto c
cp:
	m.StepsLeft = b - 1
	ec = Fn15398(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if l6 != 0 {
		goto cq
	}
w:
	if ec != 0 {
		goto m
	}
	c = 0
	goto b
x:
	goto cp
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cJ {
		goto cr
	}
	if cJ != 1 {
		goto cs
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aG = d8
y:
	if uint32(aG+k) < uint32(aF*aF) {
		goto x
	}
	goto aI
cr:
	aG = -1
	goto y
cs:
	aG = 0
	goto y
j:
	cN = cI - 1
	if cN != 0 {
		x = x + 2
		cI = cN
		goto aG
	}
	goto x
aJ:
	if uint32(cK) < 2 {
		goto aK
	}
	goto j
aL:
	aH = -1
	goto k
aM:
	aH = 0
	goto k
cq:
	cO = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cO != 0 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cP = ee - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cP
	aI = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	y = *(*int32)(unsafe.Add(a, uint32(ef+cP<<2)))
	if uint32(aI) <= uint32(y) {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	z = aI - y
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aJ - z
	aK = 1
	cQ = (aJ - aK) & 15
	if z&aK == 0 {
		aM = z
		aN = cQ
		goto A
	}
	aL = 1
	cR = z - aL
	if aJ&15 != aL {
		aM = cR
		aN = cQ - aL
		goto A
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eh
	aM = cR
	aN = 15
A:
	if aI == y+aK {
		goto z
	}
	cS = aM
	aO = aN
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto cv
	}
	aP = aO - 1
cw:
	if aP != 0 {
		goto cx
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = el
	cT = 15
cy:
	cU = cS - 2
	if cU != 0 {
		cS = cU
		aO = cT
		goto cu
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = y
	goto w
ct:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cO - 1
	goto w
cv:
	ei = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ej
	aP = 15
	goto cw
cx:
	cT = aP - 1
	goto cy
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cV != 0 {
		goto cz
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cW = eo - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cW
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	A = *(*int32)(unsafe.Add(a, uint32(ep+cW<<2)))
	if uint32(aQ) <= uint32(A) {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	B = aQ - A
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = aR - B
	aS = 1
	cX = (aR - aS) & 15
	if B&aS == 0 {
		aU = B
		aV = cX
		goto C
	}
	aT = 1
	cY = B - aT
	if aR&15 != aT {
		aU = cY
		aV = cX - aT
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = er
	aU = cY
	aV = 15
C:
	if aQ == A+aS {
		goto B
	}
	cZ = aU
	aW = aV
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto cB
	}
	aX = aW - 1
cC:
	if aX != 0 {
		goto cD
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ev
	c0 = 15
cE:
	c1 = cZ - 2
	if c1 != 0 {
		cZ = c1
		aW = c0
		goto cA
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = A
	goto t
cz:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cV - 1
	goto t
cB:
	es = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = et
	aX = 15
	goto cC
cD:
	c0 = aX - 1
	goto cE
d:
	aY = d + 1
	if l2 == 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	eD = Fn15387(m, E, l0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto cG
	}
	c5 = F
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	m.StepsLeft = b - 1
	eF = Fn15669(m, l0, 1, l6, h, l5)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	switch eF + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	m.StepsLeft = b - 1
	eH = Fn15669(m, E, 1, l6, 0, l5)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	switch eH + 1 {
	case 0:
		c = h
		goto b
	case 1:
		n = h
		d = aY
		goto f
	default:
	}
	if l5 == 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch eJ - 1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	default:
		c = h
		goto b
	}
aR:
	ez = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 0, d, l5)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		c = c2
		goto b
	}
	goto d
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c3 == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32, int32, int32))(m, 0, d, ex)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto d
cF:
	aZ = 0
	m.StepsLeft = b - 1
	c4 = Fn15669(m, l0, F, l6, aZ, l5)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if c4 == 0 {
		n = aZ
		d = aY
		goto f
	}
	if c4 == -1 {
		c = aZ
		goto b
	}
	c = 1
	goto b
cG:
	c = 0
	goto b
e:
	c7 = 1
	c8 = c5 - c7
	if c8 != 0 {
		c5 = c8
		goto cH
	}
	goto aP
cJ:
	eM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, 2, d, l5)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		c = h
		goto b
	}
	goto e
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c6 == 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32, int32, int32))(m, 2, d, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto e
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if c9 != 0 {
		goto cK
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	da = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = da
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	C = *(*int32)(unsafe.Add(a, uint32(eR+da<<2)))
	if uint32(a0) <= uint32(C) {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	D = a0 - C
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = a1 - D
	a2 = 1
	db = (a1 - a2) & 15
	if D&a2 == 0 {
		a4 = D
		a5 = db
		goto E
	}
	a3 = 1
	dc = D - a3
	if a1&15 != a3 {
		a4 = dc
		a5 = db - a3
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eT
	a4 = dc
	a5 = 15
E:
	if a0 == C+a2 {
		goto D
	}
	dd = a4
	a6 = a5
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		goto cM
	}
	a7 = a6 - 1
cN:
	if a7 != 0 {
		goto cO
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eX
	de = 15
cP:
	df = dd - 2
	if df != 0 {
		dd = df
		a6 = de
		goto cL
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = C
	goto l
cK:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = c9 - 1
	goto l
cM:
	eU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eV
	a7 = 15
	goto cN
cO:
	de = a7 - 1
	goto cP
}
func Fn16894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O ^ P
	d = 14
	c = 1020
	Q = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024))
	e = 22
	R = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(e)%32))&c)))
	f = 6
	S = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048))
	g = 255
	h = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+i&g<<(uint(h)%32))+3072))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Q + R ^ S + T ^ (U ^ V)
	W = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024))
	X = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(e)%32))&c)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048))
	Z = *(*int32)(unsafe.Add(a, uint32(b+j&g<<(uint(h)%32))+3072))
	k = N ^ (W + X ^ Y + Z) ^ i
	aa = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024))
	ab = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(e)%32))&c)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048))
	ad = *(*int32)(unsafe.Add(a, uint32(b+k&g<<(uint(h)%32))+3072))
	l = L ^ (aa + ab ^ ac + ad) ^ j
	ae = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024))
	af = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048))
	ah = *(*int32)(unsafe.Add(a, uint32(b+l&g<<(uint(h)%32))+3072))
	n = K ^ (ae + af ^ ag + ah) ^ k
	ai = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048))
	al = *(*int32)(unsafe.Add(a, uint32(b+n&g<<(uint(h)%32))+3072))
	o = J ^ (ai + aj ^ ak + al) ^ l
	am = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024))
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048))
	ap = *(*int32)(unsafe.Add(a, uint32(b+o&g<<(uint(h)%32))+3072))
	p = I ^ (am + an ^ ao + ap) ^ n
	aq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048))
	at = *(*int32)(unsafe.Add(a, uint32(b+p&g<<(uint(h)%32))+3072))
	q = H ^ (aq + ar ^ as + at) ^ o
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048))
	ax = *(*int32)(unsafe.Add(a, uint32(b+q&g<<(uint(h)%32))+3072))
	r = G ^ (au + av ^ aw + ax) ^ p
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024))
	az = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048))
	aB = *(*int32)(unsafe.Add(a, uint32(b+r&g<<(uint(h)%32))+3072))
	s = F ^ (ay + az ^ aA + aB) ^ q
	aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024))
	aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048))
	aF = *(*int32)(unsafe.Add(a, uint32(b+s&g<<(uint(h)%32))+3072))
	t = E ^ (aC + aD ^ aE + aF) ^ r
	aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024))
	aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+t&g<<(uint(h)%32))+3072))
	u = D ^ (aG + aH ^ aI + aJ) ^ s
	aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024))
	aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048))
	aN = *(*int32)(unsafe.Add(a, uint32(b+u&g<<(uint(h)%32))+3072))
	v = C ^ (aK + aL ^ aM + aN) ^ t
	aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024))
	aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048))
	aR = *(*int32)(unsafe.Add(a, uint32(b+v&g<<(uint(h)%32))+3072))
	w = B ^ (aO + aP ^ aQ + aR) ^ u
	aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024))
	aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048))
	aV = *(*int32)(unsafe.Add(a, uint32(b+w&g<<(uint(h)%32))+3072))
	x = A ^ (aS + aT ^ aU + aV) ^ v
	aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024))
	aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+x&g<<(uint(h)%32))+3072))
	y = z ^ (aW + aX ^ aY + aZ) ^ w
	a0 = *(*int32)(unsafe.Add(a, uint32(b+y&g<<(uint(h)%32))+3072))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn16895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O ^ P
	d = 14
	c = 1020
	Q = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024))
	e = 22
	R = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(e)%32))&c)))
	f = 6
	S = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048))
	g = 255
	h = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+i&g<<(uint(h)%32))+3072))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Q + R ^ S + T ^ (U ^ V)
	W = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024))
	X = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(e)%32))&c)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048))
	Z = *(*int32)(unsafe.Add(a, uint32(b+j&g<<(uint(h)%32))+3072))
	k = N ^ (W + X ^ Y + Z) ^ i
	aa = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024))
	ab = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(e)%32))&c)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048))
	ad = *(*int32)(unsafe.Add(a, uint32(b+k&g<<(uint(h)%32))+3072))
	l = L ^ (aa + ab ^ ac + ad) ^ j
	ae = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024))
	af = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048))
	ah = *(*int32)(unsafe.Add(a, uint32(b+l&g<<(uint(h)%32))+3072))
	n = K ^ (ae + af ^ ag + ah) ^ k
	ai = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048))
	al = *(*int32)(unsafe.Add(a, uint32(b+n&g<<(uint(h)%32))+3072))
	o = J ^ (ai + aj ^ ak + al) ^ l
	am = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024))
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048))
	ap = *(*int32)(unsafe.Add(a, uint32(b+o&g<<(uint(h)%32))+3072))
	p = I ^ (am + an ^ ao + ap) ^ n
	aq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048))
	at = *(*int32)(unsafe.Add(a, uint32(b+p&g<<(uint(h)%32))+3072))
	q = H ^ (aq + ar ^ as + at) ^ o
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048))
	ax = *(*int32)(unsafe.Add(a, uint32(b+q&g<<(uint(h)%32))+3072))
	r = G ^ (au + av ^ aw + ax) ^ p
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024))
	az = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048))
	aB = *(*int32)(unsafe.Add(a, uint32(b+r&g<<(uint(h)%32))+3072))
	s = F ^ (ay + az ^ aA + aB) ^ q
	aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024))
	aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048))
	aF = *(*int32)(unsafe.Add(a, uint32(b+s&g<<(uint(h)%32))+3072))
	t = E ^ (aC + aD ^ aE + aF) ^ r
	aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024))
	aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+t&g<<(uint(h)%32))+3072))
	u = D ^ (aG + aH ^ aI + aJ) ^ s
	aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024))
	aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048))
	aN = *(*int32)(unsafe.Add(a, uint32(b+u&g<<(uint(h)%32))+3072))
	v = C ^ (aK + aL ^ aM + aN) ^ t
	aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024))
	aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048))
	aR = *(*int32)(unsafe.Add(a, uint32(b+v&g<<(uint(h)%32))+3072))
	w = B ^ (aO + aP ^ aQ + aR) ^ u
	aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024))
	aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048))
	aV = *(*int32)(unsafe.Add(a, uint32(b+w&g<<(uint(h)%32))+3072))
	x = A ^ (aS + aT ^ aU + aV) ^ v
	aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024))
	aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+x&g<<(uint(h)%32))+3072))
	y = z ^ (aW + aX ^ aY + aZ) ^ w
	a0 = *(*int32)(unsafe.Add(a, uint32(b+y&g<<(uint(h)%32))+3072))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn17343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bi, g, y, P, bj, h, bk, i, aj, z, A, ak, n, B, al int32
	var o, am, an, ao, ap, aq, Q, R, ar, as, at, au, av, C, D, r int32
	var e, S, T, E, s, bl, U, aw, ax, ay, t, V, az, j, F, aA int32
	var aB, bm, W, aC, bn, bo, bp, aD, aE, X, aF, G, Y, aG, bq, aH int32
	var br, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, Z, bs, k, H, p, I int32
	var aR, q, aS, aT, aU, aV, aW, aa, ab, aX, aY, aZ, a0, a1, J, K int32
	var u, f, x, a2, a3, bt, a4, bu, bv, bw, a5, ac, a6, a7, ad, bx int32
	var a8, ae, a9, ba, v, l, by, bz, bb, bc, bA, c, L, af, bB, ag int32
	var bC, bD, w, ah, bE, N, bF, bd, d, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, O, bO, bP, bQ, bR, be, bS, bf, bT, bg int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, bh, b2, b3 int64
	ai = 0
	bi = m.G0
	g = bi - 16
	m.G0 = g
	if l0 == ai {
		goto k
	}
	P = 0
	bj = m.G0
	h = bj - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	if l1 == -1 {
		goto l
	}
	i = l1
m:
	aj = g + 12
	z = g + 8
	if 0 < i {
		goto n
	}
	a7 = 2
	m.StepsLeft = b - 1
	ad = Fn17006(m, a7, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ad == 0 {
		l = P
		goto d
	}
	a8 = ad
	ae = ad
	a9 = a7
o:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(ba)
	if z == ba {
		v = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	v = ae
g:
	if aj == 0 {
		l = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	l = v
d:
	m.G0 = h + 16
	if l == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = by
	bc = bz
q:
	bA = m.G0
	c = bA - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l4
	L = 0
	if l6 <= L {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	af = Fn16458(m, l9, 8905123, l10)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if af == 0 {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn16454(m, af)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16460(m, af)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ag == 0 {
		O = L
		goto h
	}
	w = c + 32
	m.StepsLeft = b - 1
	ah = Fn16401(m, l8)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	N = 0
	if base.B2i32(ah == N)|N == N {
		goto r
	}
	bd = N
s:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(w))) = 8432509
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8484089
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bG
	bU = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8453104
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bH
	bW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bX
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 156
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8769354
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bI
	bY = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bZ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8551095
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bJ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bK
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = b3
	m.StepsLeft = b - 1
	bL = Fn16456(m, ag, l7, l6, w)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16455(m, ag)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	O = base.B2i32(bL != 0)
h:
	m.G0 = c + 160
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn17012(m, bO, bP, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bg = O
t:
	m.G0 = g + 16
	m.StepsLeft = b
	return bg
p:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, be, 8414995)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bf = 0
	m.StepsLeft = b - 1
	Fn16184(m, 35, 524323, bf, bf)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bg = be
	goto t
k:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	bb = y
	bc = y
	goto q
l:
	m.StepsLeft = b - 1
	bk = Fn26286(m, l0)
	a = m.M
	b = m.StepsLeft
	i = bk
	goto m
n:
	A = P
	ak = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A + l0
	B = i - A
	if B <= 0 {
		goto v
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = al & 255
	if 0 <= al {
		C = o
		D = 1
		goto i
	}
	if o&224 == 192 {
		goto w
	}
	if o&240 == 224 {
		goto x
	}
	if o&248 != 240 {
		goto y
	}
	if uint32(B) < 4 {
		goto z
	}
	R = -3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ar&192 != 128 {
		r = R
		goto e
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < as {
		r = R
		goto e
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	if -65 < at {
		r = R
		goto e
	}
	au = ar<<12&258048 | o<<18&1835008
	if uint32(au-1114112) < 4293918720 {
		goto A
	}
	av = 63
	C = at&av | as&av<<6 | au
	D = 4
i:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = C
	r = D
e:
	e = r
b:
	if e < 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1114111 < uint32(aL) {
		goto C
	}
	if 65535 < uint32(aL) {
		goto D
	}
	aM = 2
E:
	aN = aM + ak
	aO = A + e
	if aO < i {
		A = aO
		ak = aN
		goto u
	}
	aP = 0
	aQ = aN + 2
	m.StepsLeft = b - 1
	Z = Fn17006(m, aQ, 9104394, aP)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if Z == 0 {
		l = aP
		goto d
	}
	k = Z
	H = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = H + l0
	I = i - H
	if I <= 0 {
		goto G
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = aR & 255
	if 0 <= aR {
		J = q
		K = 1
		goto j
	}
	if q&224 == 192 {
		goto H
	}
	if q&240 == 224 {
		goto I
	}
	if q&248 != 240 {
		goto J
	}
	if uint32(I) < 4 {
		goto K
	}
	ab = -3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aX&192 != 128 {
		u = ab
		goto f
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aY {
		u = ab
		goto f
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	if -65 < aZ {
		u = ab
		goto f
	}
	a0 = aX<<12&258048 | q<<18&1835008
	if uint32(a0-1114112) < 4293918720 {
		goto L
	}
	a1 = 63
	J = aZ&a1 | aY&a1<<6 | a0
	K = 4
j:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	u = K
f:
	f = u
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 65536 <= uint32(x) {
		goto M
	}
	bv = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = bw
	ac = k + 2
N:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(a5)
	a6 = H + f
	if a6 < i {
		k = ac
		H = a6
		goto F
	}
	a8 = ac
	ae = Z
	a9 = aQ
	goto o
v:
	e = 0
	goto b
w:
	if B == 1 {
		goto O
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if am&192 != 128 {
		goto P
	}
	an = o << 6 & 1984
	if uint32(an) < 128 {
		goto Q
	}
	C = am&63 | an
	D = 2
	goto i
O:
	e = -1
	goto b
P:
	e = -3
	goto b
Q:
	e = -4
	goto b
x:
	if uint32(B) < 3 {
		goto R
	}
	ao = -3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ap&192 != 128 {
		r = ao
		goto e
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < aq {
		r = ao
		goto e
	}
	Q = ap<<6&4032 | o<<12&61440
	if uint32(Q) < 2048 {
		goto S
	}
	if Q&63488 != 55296 {
		goto T
	}
	e = -2
	goto b
R:
	e = -1
	goto b
S:
	e = -4
	goto b
T:
	C = Q | aq&63
	D = 3
	goto i
y:
	e = -2
	goto b
z:
	e = -1
	goto b
A:
	e = -4
	goto b
B:
	S = 0
	if 1073741823 < uint32(i) {
		l = S
		goto d
	}
	T = i << 1
	E = T + 2
	if E < T {
		l = S
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn17006(m, E, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s == 0 {
		l = S
		goto d
	}
	U = 1
	aw = int32(uint32(T-U)>>(uint(U)%32)) + U
	ax = aw & 3
	ay = 0
	if 4 <= uint32(i) {
		goto U
	}
	X = ay
V:
	aF = 1
	G = X + s
	Y = l0 + int32(uint32(X)>>(uint(aF)%32))
	aG = ax << (uint(aF) % 32)
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bq)
	aH = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(G+aH))) = uint8(br)
	aI = 2
	aJ = aG - aI
	if aJ != 0 {
		G = G + aI
		Y = Y + aH
		aG = aJ
		goto W
	}
X:
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(s+E-2))) = uint16(aK)
	if z == aK {
		v = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	v = s
	goto g
a:
	m.StepsLeft = b
	return 0
U:
	t = l0
	V = ay
	az = aw & -4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = V + s
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(F)
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(j+aA))) = uint8(F)
	aB = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(j+aB))) = uint8(bm)
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(j+W))) = uint8(F)
	aC = 3
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t+aB))))
	*(*uint8)(unsafe.Add(a, uint32(j+aC))) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(F)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t+aA))))
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t+aC))))
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(bp)
	aD = V + 8
	aE = az - W
	if aE != 0 {
		t = t + W
		V = aD
		az = aE
		goto Y
	}
	if ax == 0 {
		goto X
	}
	X = aD
	goto V
C:
	l = 0
	goto d
D:
	aM = 4
	goto E
G:
	f = 0
	goto c
H:
	if I == 1 {
		goto Z
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aS&192 != 128 {
		goto aa
	}
	aT = q << 6 & 1984
	if uint32(aT) < 128 {
		goto ab
	}
	J = aS&63 | aT
	K = 2
	goto j
Z:
	f = -1
	goto c
aa:
	f = -3
	goto c
ab:
	f = -4
	goto c
I:
	if uint32(I) < 3 {
		goto ac
	}
	aU = -3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aV&192 != 128 {
		u = aU
		goto f
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aW {
		u = aU
		goto f
	}
	aa = aV<<6&4032 | q<<12&61440
	if uint32(aa) < 2048 {
		goto ad
	}
	if aa&63488 != 55296 {
		goto ae
	}
	f = -2
	goto c
ac:
	f = -1
	goto c
ad:
	f = -4
	goto c
ae:
	J = aa | aW&63
	K = 3
	goto j
J:
	f = -2
	goto c
K:
	f = -1
	goto c
L:
	f = -4
	goto c
M:
	a2 = x - 65536
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a2
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(x)
	a3 = 8
	bt = int32(uint32(x)>>(uint(a3)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bt)
	a4 = int32(uint32(a2) >> 10)
	bu = int32(uint32(a4+55296) >> (uint(a3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bu)
	a5 = a4
	ac = k + 4
	goto N
r:
	m.StepsLeft = b - 1
	bF = Fn26286(m, ah)
	a = m.M
	b = m.StepsLeft
	bd = bF
	goto s
}
func Fn17875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, F, c, G, s, t, d, l, n, i, H, I, o, J, K, L int32
	var e, N, u, j, O, P, p, Q, R, S, f, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, k, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, h, aW, aX, v, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, x, bm, bn, bo, bp, y, bq, z, br, bs, bt, bu, bv, bw int32
	var bx, by, A, bz, B, C, bA, D int32
	var E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, O, U, X, Z, ac, ae, ag, aj, am, ap, ar, at, av, az, aC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aH, aJ, aM, aP, aR, aU, a2, a5, a8, ba, bh, br, bv, bx
	r = 0
	F = m.G0
	c = F - 288
	m.G0 = c
	if l1 == r {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = G
h:
	if 0 < s {
		goto i
	}
j:
	m.G0 = c + 288
	m.StepsLeft = b
	return 1
g:
	s = -1
	goto h
i:
	t = l3 + 12
	d = l3 + 8
	l = l3 + 6
	n = l3 + 4
	i = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 9104394
	m.StepsLeft = b - 1
	H = Fn15250(m, l2, 9094756, c+256)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	if base.B2i32(l1 == o)|base.B2i32(i < o) != 0 {
		e = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J <= i {
		e = 0
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+i<<2)))
	e = L
e:
	if e == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	u = N
m:
	if 0 < u {
		goto n
	}
o:
	C = i + 1
	if l1 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = bA
q:
	if C < D {
		i = C
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	u = -1
	goto m
n:
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l3 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 9104394
	m.StepsLeft = b - 1
	O = Fn15250(m, l2, 9094744, c+240)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	if base.B2i32(e == p)|base.B2i32(j < p) != 0 {
		f = p
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= j {
		f = 0
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
	f = S
f:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	A = j + 1
	if e == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	B = bz
x:
	if A < B {
		j = A
		goto r
	}
	goto o
b:
	m.StepsLeft = b - 1
	bx = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 9104394
	m.StepsLeft = b - 1
	ae = Fn15250(m, l2, 9094640, c+224)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	m.StepsLeft = b - 1
	ag = Fn15250(m, l2, 8520986, c+208)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn15235(m, l2, 9095203)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 9104394
	m.StepsLeft = b - 1
	at = Fn15250(m, l2, 9087674, c+176)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9104394
	m.StepsLeft = b - 1
	av = Fn15250(m, l2, 9060402, c+160)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn15094(m, l2, k+4)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	az = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aB != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9104394
	m.StepsLeft = b - 1
	aJ = Fn15250(m, l2, 9087699, c+128)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aL != 0 {
		goto B
	}
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 9104394
	m.StepsLeft = b - 1
	aU = Fn15250(m, l2, 9095164, c+96)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 0
	if h == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aZ = Fn15032(m, c+280, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+280))
	if uint64(E) <= 2 {
		goto E
	}
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a4 != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9104394
	m.StepsLeft = b - 1
	bc = Fn15250(m, l2, 9060339, c+48)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto b
	}
	q = h + 20
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	bf = Fn15038(m, l2, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bh = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	bj = Fn15250(m, l2, 9060608, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		goto b
	}
	w = h + 28
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	x = Fn17280(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bn = Fn17289(m, x, c+272, c+276)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	y = Fn15068(m, 0, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	br = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, q, w, t, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9104394
	m.StepsLeft = b - 1
	Z = Fn15250(m, l2, 9060190, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	ac = Fn17972(m, l2, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9104394
	m.StepsLeft = b - 1
	U = Fn15250(m, l2, 9060768, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	X = Fn17972(m, l2, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 9104394
	m.StepsLeft = b - 1
	am = Fn15250(m, l2, 9094961, c+192)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	ap = Fn18028(m, l2, ao, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9104394
	m.StepsLeft = b - 1
	aC = Fn15250(m, l2, 9061065, c+144)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	aF = Fn17863(m, l2, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 9104394
	m.StepsLeft = b - 1
	aM = Fn15250(m, l2, 9060768, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	aP = Fn17972(m, l2, aO)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8881779)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn16184(m, 13, 786690, v, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9104394
	a1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)<<2)+uint32(_consts[92])))
	m.StepsLeft = b - 1
	a2 = Fn15250(m, l2, a1, c+80)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9104394
	m.StepsLeft = b - 1
	a5 = Fn15250(m, l2, 9060058, c - -64)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	a8 = Fn15038(m, l2, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ba = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto H
d:
	m.StepsLeft = b - 1
	bt = Fn15231(m, l2, 9104343, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn17760(m, l2, w, t)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
w:
	B = -1
	goto x
p:
	D = -1
	goto q
}
func Fn18271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ay, h, az, aA, aB, d, i, aC, aD, B, aE, aF, aG, C, aH int32
	var aI, aJ, D, aK, c, aL, aM, aN, aO, aP, aQ, aR, E, aS, aT, F int32
	var aU, r, aV, aW, aX, aY, G, aZ, H, a0, a1, a2, a3, a4, s, a5 int32
	var a6, I, a7, a8, a9, t, ba, f, bb, bc, J, bd, be, bf, bg, bh int32
	var K, bi, L, N, O, P, bj, bk, Q, l, R, n, bl, S, bm, T int32
	var bn, U, bo, V, u, W, X, Y, v, Z, aa, bp, ab, ac, ad, ae int32
	var af, w, ag, ah, x, ai, aj, ak, bq, al, am, an, ao, ap, j, o int32
	var k, aq, br, ar, bs, as, bt, y, bu, bv, bw, at, au, z, av, bx int32
	var by, bz, aw, ax, bA, bB, A, bC, p, q, e int32
	g = 0
	ay = m.G0
	h = ay - 16
	m.G0 = h
	az = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(b, uint32(az)+20))
	m.StepsLeft = a - 1
	aB = Fn15308(m, aA)
	b = m.M
	a = m.StepsLeft
	d = base.I32_div_s(aB+7, int32(8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i == 7 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(d) {
		goto g
	}
	if i != 4 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	c = Fn17006(m, d, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aN = Fn17556(m, l5, l4, c, aM, 3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != d {
		goto j
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aT == 4 {
		goto k
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if s == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	ba = m.G0
	f = ba + -64
	m.G0 = f
	if base.B2i32(58 < uint32(d))&base.B2i32(48 <= uint32(l3)) == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	be = Fn17460(m, a9, f, 48, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto n
	}
	L = d - 51
	N = 3
	O = L & N
	P = 0
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	Q = P - base.B2i32(bj == P)&base.B2i32(bk == 2)
	if uint32(N) <= uint32(d-52) {
		goto o
	}
	X = Q
	Y = 2
p:
	v = Y + c
	Z = X
	aa = O
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bp != 0 {
		goto r
	}
	ab = -256
s:
	ac = ab & Z
	ad = 1
	ae = aa - ad
	if ae != 0 {
		v = v + ad
		Z = ac
		aa = ae
		goto q
	}
	af = ac
t:
	w = d + c
	ag = w - 48
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	x = 255
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(w-47))))
	aj = base.B2i32(ah == int32(uint32(s)>>8)&x) & base.B2i32(ai == s&x)
	ak = 0
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(w-49))))
	if bq != 0 {
		goto u
	}
	al = x
v:
	am = 0
	an = 255
	if am < t {
		goto w
	}
	ao = aj
x:
	if ao != 0 {
		goto y
	}
	ap = am
z:
	j = ap & af
	o = j ^ -1
	k = ak
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = k + ag
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	ar = f + k
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = o
	as = l1 + k
	bt = bs&o | br&j
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bt)
	y = 1
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(ar+y))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(aq+y))))
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = o
	bw = bu&o | bv&j
	*(*uint8)(unsafe.Add(b, uint32(as+y))) = uint8(bw)
	at = 48
	au = k + 2
	if au != at {
		k = au
		goto A
	}
	z = at
c:
	m.G0 = f - -64
	av = z
B:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	A = av
C:
	bC = *(*int32)(unsafe.Add(b, uint32(l2)))
	p = A >> 31
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	q = p ^ -1
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(b, uint32(l2))) = q&A | bC&p
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
	e = q & 1
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return e
h:
	by = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if bz != 0 {
		goto D
	}
	aw = 8
E:
	if i == 1 {
		goto F
	}
	ax = i
G:
	m.StepsLeft = a - 1
	bA = Fn17556(m, l5, l4, l1, by, ax)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	A = bA
	goto C
e:
	if l1 == 0 {
		goto H
	}
	if 47 < uint32(l3) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437718)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 142, B, B)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = g
	goto b
H:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 48
	e = 1
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = d
		e = 1
		goto b
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437718)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 158, C, C)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = g
	goto b
g:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437718)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 142, D, D)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = g
	goto b
j:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437718)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 162, E, E)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = g
	goto b
k:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if F != 0 {
		H = F
		goto d
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	r = Fn16257(m, aU, 8991152, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = r
	if r != 0 {
		H = r
		goto d
	}
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437718)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 786691, G, G)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = g
	goto b
d:
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	a2 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	a3 = Fn17598(m, l1, l3, c, d, d, a0, a1, H, a2)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	av = a3
	goto B
l:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437718)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 161, I, I)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = g
	goto b
m:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8866375)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 159, J, J)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = -1
	goto c
n:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8866375)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 786691, K, K)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = -1
	goto c
o:
	l = 0
	R = Q
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + c
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(n+5))))
	if bl != 0 {
		goto J
	}
	S = -256
K:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(n+2))))
	if bm != 0 {
		goto L
	}
	T = -256
M:
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(n+3))))
	if bn != 0 {
		goto N
	}
	U = -256
O:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(n+4))))
	if bo != 0 {
		goto P
	}
	V = -256
Q:
	u = S & (T & R & U & V)
	W = l + 4
	if L&-4 != W {
		l = W
		R = u
		goto I
	}
	if O == 0 {
		af = u
		goto t
	}
	X = u
	Y = l + 6
	goto p
J:
	S = -1
	goto K
L:
	T = -1
	goto M
N:
	U = -1
	goto O
P:
	V = -1
	goto Q
r:
	ab = -1
	goto s
u:
	al = ak
	goto v
w:
	ao = aj | base.B2i32(ah == int32(uint32(t)>>8)&an)&base.B2i32(ai == t&an)
	goto x
y:
	ap = al
	goto z
D:
	aw = i
	goto E
F:
	ax = aw
	goto G
}
func Fn18281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a0, a1, cp, a2, cq, K, cr, L, a3, Z, cs, ct, cu, a4, cv int32
	var cw, cx, cy, a5, N, a6, cz, O, H, y, aa, ab, ac, cA, a7, cB int32
	var ad, P, a8, a9, ba, ae, bb, bc, af, ag, bd, be, ah, ai, bf, aj int32
	var ak, bg, al, am, bh, bi, bj, bk, bl, bm, bn, bo, cC, an, bp, bq int32
	var ao, br, ap, aq, bs, ar, as, bt, at, au, bu, bv, av, cD, v, x int32
	var cE, bw, cF, bx, by, c, cG, aw, bz, cH, bA, u, cI, bB, bC, d int32
	var cJ, cK, bD, cL, ax, cM, e, cN, bE, f, cO, g, cP, w, h, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bF, bG, c1, bH, bI, c2 int32
	var c3, bJ, bK, ay, bL, Q, c4, c5, c6, c7, az, aA, bM, bN, aB, bO int32
	var bP, c8, bQ, bR, bS, bT, bU, I, bV, bW, c9, bX, da, db, aC, dc int32
	var dd, de, aD, R, df, dg, dh, z, t, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, J, bY, S, bZ, T, dt, U, du, b0, dv, dw, b1 int32
	var dx, dy, b2, dz, dA, aE, aF, aG, b3, aH, aI, b4, b5, dB, dC, b6 int32
	var aJ, b7, b8, b9, V, W, ca, cb, cc, cd, ce, j, k, l, n, o int32
	var p, q, r, dD, dE, cf, dF, A, B, C, D, E, F, G, aK, cg int32
	var aL, aM, i, aN, aO, aP, aQ, aR, dG, dH, dI, dJ, ch, dK, ci, aS int32
	var dL, X, aT, Y, aU, cj, aV, ck, dM, dN, aW, aX, cl, aY, dO, dP int32
	var aZ, dQ, dR, cm, cn, dS, dT, dU, co int32
	s = 0
	a0 = l0 + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == s {
		goto k
	}
	K = a1
l:
	if l1 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = 0
	cz = m.G0
	O = cz - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l4
	H = *(*int32)(unsafe.Add(a, uint32(N)+12))
	y = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if y != 0 {
		goto n
	}
	v = a6
o:
	m.StepsLeft = b - 1
	x = Fn16403(m, K)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)+48))
	cF = *(*int32)(unsafe.Add(a, uint32(N)+52))
	bx = 0
	if base.B2i32(v == bx)|base.B2i32(x <= bx) != 0 {
		A = a6
		B = s
		C = s
		D = s
		E = s
		F = s
		G = s
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if by != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	c = Fn15108(m, 0, O+12, l5, 58672360)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	aw = 104
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cH != x {
		V = aw
		W = c
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(cI) < uint32(u) {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	m.StepsLeft = b - 1
	d = Fn15284(m, bw)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn15289(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn15291(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn15291(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if ax == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	e = Fn17007(m, u, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bE = v << 1
	m.StepsLeft = b - 1
	f = Fn17007(m, bE, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn17007(m, x, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	if g == 0 {
		goto x
	}
	w = 0
	m.StepsLeft = b - 1
	h = Fn15909(m, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if h == 0 {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	cT = Fn15922(m, H, h, cR, cS, d)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto z
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.StepsLeft = b - 1
	cW = Fn15929(m, H, h, 0, h, cV, d)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	cY = Fn15924(m, H, h, bD, ax, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto B
	}
	if v < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	c0 = Fn15322(m, bD, f, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bF = c0
D:
	if bF < 0 {
		goto E
	}
	bG = v + f
	if v < 0 {
		goto F
	}
	m.StepsLeft = b - 1
	c1 = Fn15322(m, ax, bG, v, 0, 1)
	a = m.M
	b = m.StepsLeft
	bH = c1
G:
	if bH < 0 {
		goto H
	}
	bI = 0
	m.StepsLeft = b - 1
	c2 = Fn16698(m, e, u, f, bE, bI, bI, K, bw, cF)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto I
	}
	if u == 0 {
		j = w
		k = aw
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	bJ = u & 3
	bK = 0
	if 4 <= uint32(u) {
		goto J
	}
	bM = w
	bN = bK
K:
	aB = bM + e
	bO = bN
	bP = bJ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bQ = c8 | bO
	bR = 1
	bS = bP - bR
	if bS != 0 {
		aB = aB + bR
		bO = bQ
		bP = bS
		goto L
	}
	bT = bQ
M:
	if bT&255 == 0 {
		goto N
	}
	bU = 0
	if u != 1 {
		goto O
	}
	R = bU
P:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(R+e))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(R+bC))))
	dh = df ^ dg
	*(*uint8)(unsafe.Add(a, uint32(l1+R))) = uint8(dh)
Q:
	z = 524294
	m.StepsLeft = b - 1
	t = Fn16239(m)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if t == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	dj = Fn16245(m, t, K)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dl = Fn16247(m, t, f, v)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dn = Fn16247(m, t, l1, u)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dp = Fn16247(m, t, bG, v)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	m.StepsLeft = b - 1
	dr = Fn16248(m, t, g, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		j = t
		k = z
		l = d
		n = e
		o = h
		p = c
		q = f
		r = g
		goto b
	}
	J = 0
	if x == J {
		goto S
	}
	bY = x & 3
	if 4 <= uint32(x) {
		goto T
	}
	aG = J
	b3 = J
U:
	aH = g + aG
	aI = bB + aG
	b4 = b3
	b5 = bY
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b6 = dB ^ dC | b4
	aJ = 1
	b7 = b5 - aJ
	if b7 != 0 {
		aH = aH + aJ
		aI = aI + aJ
		b4 = b6
		b5 = b7
		goto V
	}
	b8 = b6
W:
	b9 = b8 & 255
X:
	if b9 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	aL = t
	aM = 1
	i = d
	aN = e
	aO = h
	aP = c
	aQ = f
	aR = g
e:
	m.StepsLeft = b - 1
	Fn17010(m, aN, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, aQ, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, aR, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15906(m, aO)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if i != 0 {
		goto Z
	}
f:
	m.StepsLeft = b - 1
	Fn15288(m, i)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15122(m, aP, 58672360)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16240(m, aL)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.G0 = O + 16
	co = aM
aa:
	m.StepsLeft = b
	return co
k:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a2 = Fn18259(m, a0, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a2 == 0 {
		co = s
		goto aa
	}
	K = a2
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	cr = m.G0
	L = cr - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l4
	a3 = 0
	m.StepsLeft = b - 1
	Z = Fn15108(m, a3, L+12, l5, 58672360)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if Z == 0 {
		goto ab
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cx
	m.StepsLeft = b - 1
	Fn15122(m, Z, 58672360)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a5 = 1
ac:
	m.G0 = L + 16
	m.StepsLeft = b
	return base.B2i32(a5 != 0)
ab:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8673962)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn16184(m, 53, 104, a4, a4)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a5 = a3
	goto ac
n:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ac = ab - 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if cA&4 != 0 {
		goto ad
	}
	if ab == 0 {
		goto ae
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(cC+ac<<2)))
	bp = 0
	bq = 16
	ao = int32(uint32(an) >> (uint(bq) % 32))
	if ao != 0 {
		goto af
	}
	br = bp
ag:
	if ao != 0 {
		goto ah
	}
	ap = an
ai:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto aj
	}
	bs = 0
ak:
	if aq != 0 {
		goto al
	}
	ar = ap
am:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto an
	}
	bt = 0
ao:
	if as != 0 {
		goto ap
	}
	at = ar
aq:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto ar
	}
	bu = 0
as:
	if au != 0 {
		goto at
	}
	bv = at
au:
	av = ac<<5 | base.B2i32(an != bp) | br | bs | bt | bu + base.B2i32(1 < uint32(bv))
g:
	cD = base.I32_div_s(av+7, int32(8))
	v = cD
	goto o
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < a7 {
		goto av
	}
	bn = aa
aw:
	if ab != 0 {
		goto ax
	}
	bo = 0
ay:
	av = bo
	goto g
av:
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = cB
	P = ac
	a8 = aa
	a9 = a7
	ba = aa
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto aA
	}
	ae = -1
aB:
	bb = 0
	bc = 16
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = int32(uint32(af) >> (uint(bc) % 32))
	if ag != 0 {
		goto aC
	}
	bd = bb
aD:
	be = 0
	if ag != 0 {
		goto aE
	}
	ah = af
aF:
	ai = int32(uint32(ah) >> 8)
	if ai != 0 {
		goto aG
	}
	bf = be
aH:
	if ai != 0 {
		goto aI
	}
	aj = ah
aJ:
	ak = int32(uint32(aj) >> 4)
	if ak != 0 {
		goto aK
	}
	bg = 0
aL:
	if ak != 0 {
		goto aM
	}
	al = aj
aN:
	am = int32(uint32(al) >> 2)
	if am != 0 {
		goto aO
	}
	bh = 0
aP:
	if am != 0 {
		goto aQ
	}
	bi = al
aR:
	if P != 0 {
		goto aS
	}
	bj = bd | base.B2i32(af != be) | bf | bg | bh + base.B2i32(1 < uint32(bi))
aT:
	bk = (ae^-1)&32 + a8 + bj
	bl = 1
	bm = a9 - bl
	if bm != 0 {
		ad = ad + 4
		P = P - bl
		a8 = bk
		a9 = bm
		ba = ae
		goto az
	}
	bn = bk
	goto aw
aA:
	ae = ba
	goto aB
aC:
	bd = bc
	goto aD
aE:
	ah = ag
	goto aF
aG:
	bf = 8
	goto aH
aI:
	aj = ai
	goto aJ
aK:
	bg = 4
	goto aL
aM:
	al = ak
	goto aN
aO:
	bh = 2
	goto aP
aQ:
	bi = am
	goto aR
aS:
	bj = bb
	goto aT
ax:
	bo = bn
	goto ay
ae:
	av = 0
	goto g
af:
	br = bq
	goto ag
ah:
	ap = ao
	goto ai
aj:
	bs = 8
	goto ak
al:
	ar = aq
	goto am
an:
	bt = 4
	goto ao
ap:
	at = as
	goto aq
ar:
	bu = 2
	goto as
at:
	bv = au
	goto au
c:
	aK = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cg == aK {
		aL = A
		aM = aK
		i = B
		aN = C
		aO = D
		aP = E
		aQ = F
		aR = G
		goto e
	}
	base.MemoryFill(m, l1, int32(0), cg)
	aL = A
	aM = aK
	i = B
	aN = C
	aO = D
	aP = E
	aQ = F
	aR = G
	goto e
p:
	base.MemoryFill(m, l1, int32(255), by)
	goto q
b:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8437795)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	cf = 0
	m.StepsLeft = b - 1
	Fn16184(m, 53, k, cf, cf)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	A = j
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	goto c
h:
	j = 0
	k = cb
	l = cc
	n = s
	o = ce
	p = cd
	q = s
	r = s
	goto b
d:
	ca = 0
	cb = V
	cc = ca
	cd = W
	ce = ca
	goto h
r:
	V = 100
	W = 0
	goto d
s:
	V = 107
	W = c
	goto d
t:
	V = 524291
	W = c
	goto d
u:
	cb = 524291
	cc = d
	cd = c
	ce = 0
	goto h
v:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
w:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
x:
	A = 0
	B = d
	C = e
	D = s
	E = c
	F = f
	G = g
	goto c
y:
	j = w
	k = 524304
	l = d
	n = e
	o = 0
	p = c
	q = f
	r = g
	goto b
z:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
A:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
B:
	j = w
	k = 524304
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
C:
	bF = -1
	goto D
E:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
F:
	bH = -1
	goto G
H:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
I:
	j = w
	k = 786691
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
J:
	ay = w
	bL = bK
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ay + e
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = c4 | (c5 | (c6 | (c7 | bL)))
	aA = ay + 4
	if u&-4 != aA {
		ay = aA
		bL = az
		goto aU
	}
	if bJ == 0 {
		bT = az
		goto M
	}
	bM = aA
	bN = az
	goto K
N:
	j = 0
	k = aw
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
O:
	I = bU
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = l1 + I
	bW = I + e
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = I + bC
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	db = c9 ^ da
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(db)
	aC = 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bW+aC))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bX+aC))))
	de = dc ^ dd
	*(*uint8)(unsafe.Add(a, uint32(bV+aC))) = uint8(de)
	aD = I + 2
	if u&-2 != aD {
		I = aD
		goto aV
	}
	if u&1 == 0 {
		goto Q
	}
	R = aD
	goto P
R:
	j = 0
	k = z
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
S:
	b9 = 0
	goto X
T:
	S = J
	bZ = J
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = g + S
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = bB + S
	du = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b0 = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(T+b0))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(U+b0))))
	b1 = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(T+b1))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(U+b1))))
	b2 = 3
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(T+b2))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U+b2))))
	aE = bZ | (dt ^ du) | (dv ^ dw) | (dx ^ dy) | (dz ^ dA)
	aF = S + 4
	if x&-4 != aF {
		S = aF
		bZ = aE
		goto aW
	}
	if bY == 0 {
		b8 = aE
		goto W
	}
	aG = aF
	b3 = aE
	goto U
Y:
	j = t
	k = 102
	l = d
	n = e
	o = h
	p = c
	q = f
	r = g
	goto b
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ch != 0 {
		goto aX
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = dK - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ci
	aS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	X = *(*int32)(unsafe.Add(a, uint32(dL+ci<<2)))
	if uint32(aS) <= uint32(X) {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = aS - X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT - Y
	aU = 1
	cj = (aT - aU) & 15
	if Y&aU == 0 {
		aW = Y
		aX = cj
		goto j
	}
	aV = 1
	ck = Y - aV
	if aT&15 != aV {
		aW = ck
		aX = cj - aV
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dN
	aW = ck
	aX = 15
j:
	if aS == X+aU {
		goto i
	}
	cl = aW
	aY = aX
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto aZ
	}
	aZ = aY - 1
a0:
	if aZ != 0 {
		goto a1
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dR
	cm = 15
a2:
	cn = cl - 2
	if cn != 0 {
		cl = cn
		aY = cm
		goto aY
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = X
	goto f
aX:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ch - 1
	goto f
aZ:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dP
	aZ = 15
	goto a0
a1:
	cm = aZ - 1
	goto a2
}
func Fn18567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, ap, l, r, aq, ar, as, at, g, G, H, au, av, aw int32
	var ax, I, w, ay, n, h, az, aA, aB, aC, J, K, aD, aE, aF, aG int32
	var L, x, aH, aI, aJ, aK, N, O, P, Q, R, aL, aM, aN, aO, S int32
	var s, aP, T, o, U, aQ, aR, aS, aT, V, W, e, y, aU, aV, aW int32
	var aX, X, Y, Z, aa, ab, aY, aZ, a0, a1, ac, z, i, c, d, a2 int32
	var a3, a4, a5, ad, ae, A, a6, a7, a8, a9, t, B, C, ba, bb, bc int32
	var bd, af, u, ag, p, ah, ai, be, aj, bf, bg, ak, bh, bi, bj, D int32
	var v, bk, bl, bm, bn, bo, bp, bq, q, br, bs, bt, bu, al, bv, bw int32
	var am, bx, by, f, bz, bA, an, j int32
	var bB, bC, bD, ao, bE, bF, bG, bH, bI int64
	k = 0
	if base.B2i32(uint32(l5) < 16)|base.B2i32(uint32(l3) < uint32(l5)) != 0 {
		j = k
		goto c
	}
	if l1 != 0 {
		goto h
	}
	an = l5
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	j = 1
c:
	m.StepsLeft = b
	return j
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if E&16 != 0 {
		j = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if E&2 != 0 {
		goto j
	}
	switch F {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		j = k
		goto c
	}
b:
	if f == 0 {
		j = k
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	bA = bz | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bA)
	an = f
	goto i
j:
	switch F {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
	default:
		j = k
		goto c
	}
	aP = m.G0
	T = 16
	o = aP - T
	m.G0 = o
	if l5 == T {
		goto p
	}
	W = l5 & 15
	if W != 0 {
		goto q
	}
	e = 16
r:
	y = l5 - e
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, y)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		z = 0
		goto f
	}
	X = 16 - e
	if X != 0 {
		goto s
	}
t:
	Y = 0
	Z = base.B2i32(e == Y)
	if Z == Y {
		goto u
	}
v:
	aa = l1 + y
	ab = aa - 16
	if Z == 0 {
		goto w
	}
x:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ab, o, 16)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto y
	}
	ac = 0
z:
	z = ac
f:
	m.G0 = o + 16
	f = z
	goto b
o:
	ay = m.G0
	n = ay - 16
	m.G0 = n
	h = l5 & 15
	if h == 0 {
		goto A
	}
	if l5 == 16 {
		goto B
	}
	x = l5 & -16
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, x)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		s = 0
		goto e
	}
	N = 16 - h
	if N != 0 {
		goto C
	}
D:
	O = 0
	P = base.B2i32(h == O)
	if P == O {
		goto E
	}
F:
	Q = l1 + x
	R = Q - 16
	if P == 0 {
		goto G
	}
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, R, n, 16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto I
	}
	S = 0
J:
	s = S
e:
	m.G0 = n + 16
	f = s
	goto b
n:
	ap = m.G0
	l = ap - 16
	m.G0 = l
	r = l5 & -16
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto K
	}
	g = l5 & 15
	if g == 0 {
		w = r
		goto g
	}
	G = 16 - g
	if G != 0 {
		goto L
	}
M:
	if g != 0 {
		goto N
	}
O:
	H = 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+r+g-H, l, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto P
	}
	I = 0
Q:
	w = I
g:
	m.G0 = l + 16
	f = w
	goto b
a:
	m.StepsLeft = b
	return 0
K:
	w = 0
	goto g
L:
	base.MemoryFill(m, g+l, int32(0), G)
	goto M
N:
	base.MemoryCopy(m, l, r+l4, g)
	goto O
P:
	I = l5
	goto Q
A:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto R
	}
	J = 0
S:
	s = J
	goto e
R:
	J = l5
	goto S
B:
	K = 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, K)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto T
	}
	L = 0
U:
	s = L
	goto e
T:
	L = K
	goto U
C:
	base.MemoryFill(m, h+n, int32(0), N)
	goto D
E:
	base.MemoryCopy(m, n, l4+x, h)
	goto F
G:
	base.MemoryCopy(m, Q, R, h)
	goto H
I:
	S = l5
	goto J
p:
	U = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, U)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto V
	}
	V = 0
W:
	z = V
	goto f
V:
	V = U
	goto W
q:
	e = W
	goto r
s:
	base.MemoryFill(m, e+o, int32(0), X)
	goto t
u:
	base.MemoryCopy(m, o, l4+y, e)
	goto v
w:
	base.MemoryCopy(m, aa, ab, e)
	goto x
y:
	ac = l5
	goto z
m:
	m.StepsLeft = b - 1
	bx = Fn18568(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bx
	goto b
l:
	if l5&15 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bv = Fn18568(m, l0, l4, l1, l5)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = bv
Y:
	f = am
	goto b
k:
	i = m.G0
	c = i + -64
	m.G0 = c
	d = l5 & 15
	if d == 0 {
		goto Z
	}
	ae = d | 16
	if ae != l5 {
		goto aa
	}
	t = l1
	B = l4
ab:
	C = B + d
	bB = *(*int64)(unsafe.Add(a, uint32(C)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(C)))
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, C, 16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto ac
	}
	if d != 0 {
		goto ad
	}
ae:
	af = 16 - d
	if af != 0 {
		goto af
	}
ag:
	u = l0 + 32
	ag = 0
	if d != 1 {
		goto ah
	}
	v = ag
ai:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+-32+v))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(t+16+v))) = uint8(bm)
aj:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(u))) = bG
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, t, i+-32, 16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto ak
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = bI
	q = l5
d:
	m.G0 = c - -64
	f = q
	goto b
Z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto al
	}
	ad = 0
am:
	q = ad
	goto d
al:
	ad = l5
	goto am
aa:
	A = l5 - ae
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		t = l1 + A
		B = l4 + A
		goto ab
	}
	q = 0
	goto d
ac:
	q = 0
	goto d
ad:
	base.MemoryCopy(m, i+-32, B, d)
	goto ae
af:
	base.MemoryCopy(m, i+-32+d, c+d, af)
	goto ag
ah:
	p = ag
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = t + p
	ai = c + p
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = i + -32 + p
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(ah+16))) = uint8(bg)
	ak = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ak))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ak))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(ah+17))) = uint8(bj)
	D = p + 2
	if l5&14 != D {
		p = D
		goto an
	}
	if l5&1 == 0 {
		goto aj
	}
	v = D
	goto ai
ak:
	q = 0
	goto d
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto ao
	}
	al = 0
ap:
	am = al
	goto Y
ao:
	al = l5
	goto ap
}
func Fn19625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, as, f, at, au, av, aw, ax, ay, G, az, aA, aB, aC, aD, aE int32
	var aF, aG, H, aH, aI, aJ, aK, I, aL, u, aM, aN, J, aO, v, w int32
	var aP, aQ, K, aR, x, aS, aT, aU, L, aV, aW, aX, y, N, O, P int32
	var Q, R, S, T, U, V, aY, d, W, X, z, A, Y, aZ, a0, Z int32
	var a1, aa, a2, a3, g, a4, l, a5, a6, a7, B, ab, ac, ad, C, a8 int32
	var a9, ba, bb, D, ae, r, bc, bd, be, h, i, bf, bg, af, bh, ag int32
	var bi, ah, bj, bk, ai, aj, ak, al, bl, o, am, an, bm, ao, bn, ap int32
	var bo, p, bp, k, bq, q, br, bs, bt, bu, bv, s, n, t, bw, bx int32
	var by, bz, E, bA, bB, aq, bC, bD, ar, bE, bF, e, bG, bH, bI, F int32
	var bJ, j int32
	c = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	m.StepsLeft = a - 1
	at = Fn19626(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		j = c
		goto c
	}
	av = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if av == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aw == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678454)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 198, G, G)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = c
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
f:
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aB != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aC != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aD != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if aE == 0 {
		goto g
	}
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678454)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 115, H, H)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = c
	goto c
g:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aI == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if u == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if v != 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678454)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 144, K, K)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = c
	goto c
k:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678454)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 132, I, I)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = c
	goto c
l:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678454)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 129, J, J)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = c
	goto c
o:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if uint32(aS) < 1073741824 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678454)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 200, L, L)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = c
	goto c
m:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if w != 0 {
		goto o
	}
	goto n
h:
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if aW != 0 {
		goto p
	}
	y = 0
q:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	aY = m.G0
	d = aY - 48
	m.G0 = d
	W = 0
	*(*int32)(unsafe.Add(b, uint32(d)+44)) = W
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = W
	if uint32(y) <= 16777215 {
		goto r
	}
	af = c
s:
	m.G0 = d + 48
	if af == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(b, uint32(f)+4))
	al = *(*int32)(unsafe.Add(b, uint32(f)+12))
	bl = m.G0
	o = bl + -64
	m.G0 = o
	am = 1073741824
	an = 0
	if base.B2i32(base.B2i32(uint32(am) < uint32(ai))|base.B2i32(uint32(am) < uint32(ak)) == an)&base.B2i32(3221225471 < uint32(l2-1073741825)) == an {
		goto u
	}
	m.StepsLeft = a - 1
	p = Fn16403(m, u)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if p <= 0 {
		goto v
	}
	m.StepsLeft = a - 1
	k = Fn16239(m)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn16239(m)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if k == 0 {
		goto w
	}
	if q == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	bs = Fn16245(m, q, u)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(al))) = 16777216
	m.StepsLeft = a - 1
	bu = Fn16254(m, k, q)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto z
	}
	s = l1
	n = l2
	t = 2
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bw = Fn16247(m, k, bk, ai)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	by = Fn16247(m, k, aj, ak)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto C
	}
	if uint32(p) <= uint32(n) {
		goto D
	}
	aq = 0
	m.StepsLeft = a - 1
	bC = Fn16249(m, k, o, aq)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		e = aq
		goto b
	}
	if n != 0 {
		goto E
	}
F:
	e = 1
b:
	m.StepsLeft = a - 1
	Fn16240(m, k)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16240(m, q)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17013(m, o, 64)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	F = e
i:
	m.G0 = o - -64
	m.StepsLeft = a - 1
	Fn17010(m, aj, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = F
	goto c
p:
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	y = aX
	goto q
r:
	X = 12
	z = d + X
	A = 0
	Y = y << 3
	m.StepsLeft = a - 1
	aZ = Fn19630(m, z, A, A, v, w, N, O, x, P, Q, R, S, T, U, V, Y, A)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		h = c
		i = c
		goto d
	}
	Z = d + 40
	if Z == 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(z)+12))
	*(*int32)(unsafe.Add(b, uint32(Z))) = a1
	aa = 1
H:
	if aa == 0 {
		h = c
		i = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn17050(m, z)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	g = Fn17007(m, a3, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if g == 0 {
		goto I
	}
	l = d + 12
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	a6 = Fn19630(m, l, g, a5, v, w, N, O, x, P, Q, R, S, T, U, V, Y, d+44)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		h = c
		i = g
		goto d
	}
	B = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ab == B {
		goto J
	}
	C = ab
K:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l)+24)))
	if a8&1 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l)+8))
	D = C + bb
j:
	ae = D
M:
	if ae != g {
		h = c
		i = g
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if r == 0 {
		h = c
		i = g
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if bc != 4 {
		h = c
		i = g
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(r)+1)))
	if bd != 4 {
		h = c
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f+X))) = r + 2
	be = *(*int32)(unsafe.Add(b, uint32(d)+40))
	*(*int32)(unsafe.Add(b, uint32(f+4))) = be
	*(*int32)(unsafe.Add(b, uint32(f+8))) = g
	h = 1
	i = 0
d:
	m.StepsLeft = a - 1
	Fn17010(m, i, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17050(m, d+12)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = h
	goto s
G:
	aa = 0
	goto H
I:
	h = c
	i = 0
	goto d
J:
	ac = *(*int32)(unsafe.Add(b, uint32(l)))
	if ac == 0 {
		D = B
		goto j
	}
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	if ad == 0 {
		D = B
		goto j
	}
	C = ad
	goto K
L:
	a9 = *(*int32)(unsafe.Add(b, uint32(l)+16))
	ba = *(*int32)(unsafe.Add(b, uint32(l)+8))
	ae = C + a9 - ba
	goto M
t:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, ag, 8678454)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 141, ah, ah)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	j = ag
	goto c
u:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, ao, 8625495)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 142, ap, ap)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	F = ao
	goto i
v:
	F = 0
	goto i
w:
	e = 0
	goto b
x:
	e = 0
	goto b
y:
	e = 0
	goto b
z:
	e = 0
	goto b
N:
	e = E
	goto b
B:
	e = 0
	goto b
C:
	e = 0
	goto b
O:
	ar = 16711935
	*(*int32)(unsafe.Add(b, uint32(al))) = base.I32_rotr(t, int32(24))&ar | base.I32_rotr(t&ar, int32(8))
	m.StepsLeft = a - 1
	bE = Fn16254(m, k, q)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		s = s + p
		n = n - p
		t = t + 1
		goto A
	}
	goto N
D:
	E = 0
	m.StepsLeft = a - 1
	bA = Fn16249(m, k, s, E)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		e = E
		goto b
	}
	if n != p {
		goto O
	}
	e = 1
	goto b
E:
	base.MemoryCopy(m, s, o, n)
	goto F
}
func Fn20930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, c, h, at, L, au, av, aw, d, ax, ay, az, N, aA, aB, aC int32
	var n, O, aD, P, o, aE, Q, p, q, aF, R, r, S, aG, i, T int32
	var s, aH, U, t, u, aI, V, v, W, aJ, j, X, aK, w, aL, aM int32
	var Y, aN, Z, aa, aO, ab, aP, x, ac, aQ, ad, aR, ae, aS, aT, aU int32
	var aV, af, y, aW, aX, aY, aZ, a0, a1, a2, a3, e, z, a4, k, f int32
	var ag, a5, ah, a6, a7, a8, a9, ba, A, ai, bb, aj, B, bc, ak, C int32
	var D, bd, al, E, am, be, l, an, F, bf, ao, G, H, bg, ap, I int32
	var aq, bh, J, g, bi, bj, ar, bk, bl, K, bm int32
	as = m.G0
	c = as - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	L = Fn20738(m, l1, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	j = l0 + 108
	m.StepsLeft = b - 1
	X = Fn20738(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if X == 0 {
		goto i
	}
	af = X
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if y == aW {
		goto k
	}
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = a2 + a3<<4
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 82 <= uint32(z) {
		goto m
	}
	k = z<<4 + 25231584
n:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	switch ag - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		g = f
	}
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	ar = Fn20737(m, g, bi, bj, h)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	if ar != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bl + 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return bm
a:
	m.StepsLeft = b
	return 0
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	d = av + aw<<4
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch ax - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
	default:
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(aH)>>(uint(s&7)%32))&1 == 0 {
		goto t
	}
	U = s
	t = 0
	u = l2 + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496727 < uint32(t) {
		goto v
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[94]))))
	V = aI + t*10
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	W = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(aJ)>>(uint(v&7)%32))&W != 0 {
		U = v
		t = V
		u = u + W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	goto b
s:
	n = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aD = base.B2i32(O == 45)
	P = l2 + aD
	o = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(aE)>>(uint(o&7)%32))&1 == n {
		i = n
		goto e
	}
	Q = o
	p = n
	q = P + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748362 < p {
		goto x
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[94]))))
	R = aF + p*10
	r = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	S = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(aG)>>(uint(r&7)%32))&S != 0 {
		Q = r
		p = R
		q = q + S
		goto w
	}
	i = R
e:
	if O == 45 {
		goto y
	}
	T = i
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	goto b
r:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn20723(m, h, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	if l2 == N {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aA == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn20825(m, h, l2, c+8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	goto b
x:
	i = 2147483647
	goto e
y:
	T = 0 - i
	goto z
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	aL = Fn20738(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aU = Fn20738(m, l1, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = aU
	goto j
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Z = c + 12
	m.StepsLeft = b - 1
	aa = Fn20779(m, w, 16, Y, Y+1, aN, Z)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != 0 {
		K = ab
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = aa + aP<<4
	m.StepsLeft = b - 1
	ac = Fn20825(m, w, l1, Z)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != 0 {
		K = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	ae = Fn20737(m, ac, aR+82, j, w)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ae != 0 {
		K = ae
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aT + 1
	goto B
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	aY = Fn20779(m, h, 16, y, y+1, aX, c+8)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a1 + 1
	goto l
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	k = a4 + z<<4 - 1312
	goto n
q:
	F = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(bf)>>(uint(F&7)%32))&1 == 0 {
		goto C
	}
	ao = F
	G = 0
	H = l2 + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496727 < uint32(G) {
		goto E
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[94]))))
	ap = bg + G*10
	I = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aq = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(bh)>>(uint(I&7)%32))&aq != 0 {
		ao = I
		G = ap
		H = H + aq
		goto D
	}
	J = ap
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	g = f
	goto c
p:
	A = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bb = base.B2i32(ai == 45)
	aj = l2 + bb
	B = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(bc)>>(uint(B&7)%32))&1 == A {
		l = A
		goto g
	}
	ak = B
	C = aj + 1
	D = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 214748362 < D {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[94]))))
	al = bd + D*10
	E = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	am = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E&248)>>3))+uint32(_consts[93]))))
	if int32(uint32(be)>>(uint(E&7)%32))&am != 0 {
		ak = E
		C = C + am
		D = al
		goto F
	}
	l = al
g:
	if ai == 45 {
		goto H
	}
	an = l
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	g = f
	goto c
o:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if l2 == ah {
		g = f
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a6 == 0 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	a7 = Fn20825(m, h, l2, c+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ba
	goto c
G:
	l = 2147483647
	goto g
H:
	an = 0 - l
	goto I
C:
	J = 0
	goto f
E:
	J = -1
	goto f
}
func Fn21355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, g, aN, aO, aP, X, aQ, C, aR, o, aS, D, p, aT, E, q int32
	var aU, F, r, aV, G, aW, Y, s, Z, t, u, aa, ab, ac, aX, ad int32
	var aY, aZ, a0, a1, H, I, ae, a2, af, a3, ag, a4, a5, ah, a6, a7 int32
	var a8, a9, ba, bb, ai, v, bc, bd, J, be, w, bf, bg, bh, bi, c int32
	var h, i, j, bj, K, bk, bl, bm, bn, aj, ak, bo, al, bp, am, L int32
	var an, ao, N, ap, O, e, aq, d, bq, k, x, br, bs, bt, ar, bu int32
	var bv, P, bw, bx, as, at, by, bz, bA, bB, bC, bD, bE, bF, au, av int32
	var bG, bH, Q, R, aw, bI, ax, ay, l, bJ, bK, bL, y, az, S, T int32
	var aA, aB, U, aC, aD, aE, f, z, bM, bN, A, bO, bP, aF, bQ, bR int32
	var bS, aG, bT, bU, bV, aH, bW, bX, bY, bZ, n, aI, b0, b1, aJ, V int32
	var W, aK, b2, aL, B int32
	var b3 int64
	aM = m.G0
	g = aM - 16
	m.G0 = g
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if aN == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	D = o - aS
	p = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	E = p - aT
	q = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	F = q + aU
	r = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	G = r + aV
	if base.B2i32(base.B2i32(G < F)|base.B2i32(q < r)|base.B2i32(p < o) == 0)&base.B2i32(E <= D) != 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if F < G {
		goto g
	}
	Y = F
h:
	if r < q {
		goto i
	}
	s = q
j:
	Z = Y - s
	t = Z << 2
	if o < p {
		goto k
	}
	u = o
l:
	if E < D {
		goto m
	}
	aa = D
n:
	ab = u - aa
	m.StepsLeft = b - 1
	ac = Fn20726(m, aW, t, 0, ab, 0, g+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != 0 {
		B = ad
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if aY != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn20747(m, l2, ac)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(l2)+72)) = 1651078259
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+156))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a6 | 1
e:
	if l1 == 65535 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	w = be + l1<<2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	c = bf
	h = bh
	i = bg
	j = bi
d:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aj = bj + K*(bk-bl) + (bm-bn)<<2
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+94)))
	switch bo - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		B = 18
	}
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return B
f:
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(l2)+94)) = uint8(aO)
	aP = 256
	*(*uint16)(unsafe.Add(a, uint32(l2)+92)) = uint16(aP)
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+100))
	*(*int64)(unsafe.Add(a, uint32(l2)+100)) = b3
	X = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = X << 2
	m.StepsLeft = b - 1
	C = Fn20748(m, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	if C == 0 {
		goto e
	}
	B = C
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	Y = G
	goto h
i:
	s = r
	goto j
k:
	u = p
	goto l
m:
	aa = E
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	H = ac + (u-aZ)*t + (a0-s)<<2
	I = a1
	ae = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	af = a2 << 2
	if af != 0 {
		goto u
	}
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ag = ae + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if uint32(ag) < uint32(a4) {
		H = H + t
		I = I + a3
		ae = ag
		goto t
	}
	goto p
u:
	base.MemoryCopy(m, H, I, af)
	goto v
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+728)))
	if a7 != 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	if ai != 0 {
		goto x
	}
y:
	J = 0
	c = 255
	h = J
	i = J
	j = J
	goto d
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+730)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+729)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+731)))
	c = a8
	h = ba
	i = a9
	j = bb
	goto d
x:
	v = 255
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+720)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bc<<1))))
	if bd&2 != 0 {
		c = v
		h = v
		i = v
		j = v
		goto d
	}
	goto y
a:
	B = 0
	goto c
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if ay == 0 {
		goto a
	}
	l = 255
	bJ = base.I32_div_u_s(j&l*c, l)
	bK = base.I32_div_u_s(c*i, l)
	bL = base.I32_div_u_s(c*h, l)
	y = c ^ l
	az = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	S = az
	T = aj
	aA = K
	aB = az
	U = ak
	aC = ay
	aD = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto A
	}
	aJ = S
	V = aA
	W = aC
	aK = 0
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aL = aD + 1
	if uint32(aL) < uint32(W) {
		S = aJ
		T = T + V
		aA = V
		aB = aK
		U = U + b2
		aC = W
		aD = aL
		goto z
	}
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if al == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	am = al
	L = aj
	an = K
	ao = bp
	N = ak
	ap = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 0 {
		goto D
	}
	Q = am
	R = an
	aw = 0
E:
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	ax = ap + 1
	if uint32(ax) < uint32(Q) {
		am = Q
		L = L + R
		an = R
		ao = aw
		N = N + bI
		ap = ax
		goto C
	}
	goto a
D:
	O = 0
	e = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = e + 3
	d = 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	k = base.I32_div_u_s(bq*c, d)
	x = d - k
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bs = base.I32_div_u_s(x*br, d)
	bt = bs + k
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bt)
	ar = e + 2
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bv = base.I32_div_u_s(x*bu, d)
	P = 65535
	bw = base.I32_div_u_s(k*(j&255)&P, d)
	bx = bv + bw
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bx)
	as = 1
	at = e + as
	by = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bz = base.I32_div_u_s(x*by, d)
	bA = base.I32_div_u_s(k*i&P, d)
	bB = bz + bA
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bB)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bD = base.I32_div_u_s(x*bC, d)
	bE = base.I32_div_u_s(k*h&P, d)
	bF = bD + bE
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bF)
	au = O + as
	av = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	if uint32(au) < uint32(av) {
		O = au
		e = e + 4
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	Q = bH
	R = bG
	aw = av
	goto E
A:
	aE = S
	f = T
	z = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(z)>>3)))))
	if bM<<(uint(z&7)%32)&128 != 0 {
		goto H
	}
	n = aE
I:
	aI = z + 1
	if uint32(aI) < uint32(n) {
		aE = n
		f = f + 4
		z = aI
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aJ = n
	V = b1
	W = b0
	aK = n
	goto B
H:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = 255
	bO = base.I32_div_u_s(y*bN, A)
	bP = bO + bL
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bP)
	aF = f + 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bR = base.I32_div_u_s(y*bQ, A)
	bS = c + bR
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bS)
	aG = f + 2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bU = base.I32_div_u_s(y*bT, A)
	bV = bU + bJ
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bV)
	aH = f + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bX = base.I32_div_u_s(y*bW, A)
	bY = bX + bK
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	n = bZ
	goto I
}
func Fn21535(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, i, aR, d, aS, aT, c, j, l, aU, aV, aW, n, aX, aY, aZ int32
	var g, P, e, Q, a0, a1, a2, R, S, a3, T, U, a4, a5, V, W int32
	var a6, a7, X, a8, a9, u, ba, Y, Z, k, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, v, aa, w, ab, bn, bo, bp, ac, ad, bq int32
	var br, ae, bs, f, h, af, x, bt, bu, bv, ag, bw, bx, by, bz, bA int32
	var ah, bB, bC, bD, o, y, bE, p, bF, bG, ai, bH, aj, bI, ak, bJ int32
	var bK, bL, bM, z, A, bN, bO, al, q, B, am, an, C, r, D, E int32
	var ao, ap, F, aq, ar, as, at, au, av, bP, aw, ax, G, s, H, I int32
	var ay, az, J, aA, aB, aC, aD, aE, aF, bQ, aG, aH, K, t, L, N int32
	var aI, aJ, O, aK, aL, aM, aN, aO, aP, bR int32
	_, _, _, _, _ = bc, bf, bi, bl, bo
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(c) {
		goto n
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(j != 91)&base.B2i32(9 < uint32((j-48)&255)) == 0 {
		goto o
	}
	if uint32(d) <= uint32(c+17) {
		goto f
	}
	am = 8667854
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an == 0 {
		goto p
	}
	C = c + 1
	r = am
	D = 15
	E = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(D == ao)|(base.B2i32(E != ap)|base.B2i32(ap == ao)) != 0 {
		as = r
		at = E
		goto r
	}
	F = 1
	aq = r + F
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ar != 0 {
		C = C + F
		r = aq
		D = D - F
		E = ar
		goto q
	}
	as = aq
	at = 0
r:
	au = as
	av = at
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av-bP != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 2
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	goto b
o:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 91 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = aV
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(aZ) {
		goto b
	}
	g = l1 + 100
	P = 256
	if P <= n {
		goto v
	}
	e = n
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if Q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn20723(m, l, Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn20723(m, l, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if S == R {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = e
	T = 0
	U = i + 12
	m.StepsLeft = b - 1
	a4 = Fn20779(m, l, 2, T, e, T, U)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = a4
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V != 0 {
		B = V
		goto d
	}
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn20779(m, l, 4, W, e, W, U)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a6
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X != 0 {
		B = X
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	u = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, g, e, l)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	if u != 0 {
		B = u
		goto d
	}
	if n <= 0 {
		goto h
	}
	Y = e & 3
	Z = 0
	if 4 <= uint32(e) {
		goto x
	}
	aa = Z
y:
	w = aa
	ab = Y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, w, 8673032, 8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 1
	ad = ab - ac
	if ad != 0 {
		w = w + ac
		ab = ad
		goto z
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ae) {
		q = c
		goto e
	}
	bs = base.B2i32(j == 91)
	f = ae
	h = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch af - 93 {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
c:
	ag = 0
	if base.B2i32(bs == ag)&base.B2i32(9 < uint32((af-48)&255)) == ag {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bD != 0 {
		goto b
	}
	z = f
	A = h
i:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bN].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(al) < uint32(d) {
		f = al
		h = A
		goto A
	}
	q = z
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	n = 256
	goto u
v:
	e = P
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	goto b
x:
	k = Z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, 8673032, 8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+1, 8673032, 8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+2, 8673032, 8)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k+3, 8673032, 8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	v = k + 4
	if v != e&-4 {
		k = v
		goto E
	}
	if Y == 0 {
		goto h
	}
	aa = v
	goto y
B:
	q = f + 1
	goto e
C:
	x = f + 3
	if uint32(d) <= uint32(x) {
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bt != 101 {
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bu != 102 {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch bv {
	case 0, 9, 10, 12, 13, 32, 37, 40, 41, 47, 60, 62, 91, 93, 123, 125:
		q = x
		goto e
	default:
		goto c
	}
j:
	if uint32(d) <= uint32(o+2) {
		goto k
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(bE != 47)|base.B2i32(n <= h) != 0 {
		goto k
	}
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(ai) {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bH != 0 {
		goto b
	}
	if h < e {
		goto F
	}
G:
	z = p
	A = h + 1
	goto i
D:
	if j == 91 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != ah {
		o = ah
		y = bx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
H:
	o = f
	y = h
	goto j
k:
	if j != 91 {
		z = o
		A = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
F:
	aj = ai - p
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	m.StepsLeft = b - 1
	ak = m.T0[bI].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, y, p, aj+1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ak
	if ak != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+y<<2)))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bL+aj))) = uint8(bM)
	goto G
f:
	if uint32(d) <= uint32(c+15) {
		goto l
	}
	aw = 8667689
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax == 0 {
		goto I
	}
	G = c + 1
	s = aw
	H = 13
	I = ax
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(H == ay)|(base.B2i32(I != az)|base.B2i32(az == ay)) != 0 {
		aC = s
		aD = I
		goto K
	}
	J = 1
	aA = s + J
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aB != 0 {
		G = G + J
		s = aA
		H = H - J
		I = aB
		goto J
	}
	aC = aA
	aD = 0
K:
	aE = aC
	aF = aD
L:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF-bQ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 4
	goto b
p:
	au = am
	av = 0
	goto s
l:
	if uint32(d) <= uint32(c+18) {
		goto m
	}
	aG = 8667871
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH == 0 {
		goto M
	}
	K = c + 1
	t = aG
	L = 16
	N = aH
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(L == aI)|(base.B2i32(N != aJ)|base.B2i32(aJ == aI)) != 0 {
		aM = t
		aN = N
		goto O
	}
	O = 1
	aK = t + O
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aL != 0 {
		K = K + O
		t = aK
		L = L - O
		N = aL
		goto N
	}
	aM = aK
	aN = 0
O:
	aO = aM
	aP = aN
P:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aP-bR != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 3
	goto b
I:
	aE = aw
	aF = 0
	goto L
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 162
	goto b
M:
	aO = aG
	aP = 0
	goto P
}
func Fn21720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, ay, az, aA, cz, aB, cA, cB, l, aC, aD, n, C, aE, aF, aG int32
	var aH, aI, aJ, aK, o, aL, aM, D, E, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, cC, cD, cE, aV, aW, p, G, aX, aY, aZ, a0, a1, a2, a3 int32
	var q, a4, a5, H, I, a6, a7, a8, J, a9, ba, cF, cG, bb, cH, cI int32
	var cJ, k, bc, bd, K, be, bf, bg, L, f, r, N, cK, cL, cM, cN int32
	var c, O, bh, bi, cO, cP, cQ, cR, g, bj, d, bk, s, t, u, bl int32
	var bm, bn, cS, P, bo, Q, bp, cT, R, bq, S, T, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, cU, U, bA, bB, bC, bD, V, W, X, cV, bE int32
	var bF, bG, bH, h, Y, bI, Z, aa, bJ, cW, bK, bL, ab, bM, ac, ad int32
	var bN, v, w, cX, ae, cY, bO, cZ, bP, c0, bQ, bR, af, bS, c1, c2 int32
	var c3, c4, i, bT, e, bU, x, y, z, bV, bW, bX, c5, ag, bY, ah int32
	var bZ, c6, ai, b0, aj, ak, b1, b2, b3, b4, b5, b6, b7, b8, b9, c7 int32
	var al, ca, cb, cc, cd, am, an, ao, c8, ce, cf, cg, ch, j, ap, ci int32
	var cj, aq, ar, c9, ck, cl, as, cm, at, cn, au, A, B, da, av, db int32
	var co, dc, cp, dd, cq, cr, aw, cs, ct, cu, de, cv, cw, df, dg, dh int32
	var cx, cy int32
	_, _, _, _ = cO, cQ, c1, c3
	if l2 == 1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = l2 + k
	if k < bc {
		goto h
	}
	bd = bc
i:
	K = l0 + 16
	be = 2
	bf = (1 - l3) << (uint(be) % 32)
	bg = l0 + 8
	L = bg + bf
	f = k
	r = k<<(uint(be)%32) - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = f + l2
	if N <= k {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+r)))
	if cL != 0 {
		c = N
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K+bf)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+r)))
	if cN == 0 {
		f = f - 1
		r = r - 4
		goto j
	}
	c = N
b:
	O = bg + l3<<2
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	bi = base.B2i32(f < l2)
	if bi == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cQ = Fn21679(m, l4, l1, l2, bh, f)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == bj {
		h = bj
		goto c
	}
	bk = 0
	if d != 1 {
		goto n
	}
	bv = g
	bw = l4
	bx = g
	by = bk
o:
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	U = bz + cU
	bA = U + by
	*(*int32)(unsafe.Add(a, uint32(bv))) = bA
	bB = base.B2i32(uint32(U) < uint32(bz)) | base.B2i32(uint32(bA) < uint32(U))
p:
	if bB == 0 {
		goto q
	}
	if c < d {
		goto r
	}
	bC = c
s:
	bD = d << 2
	V = d
	W = l4 + bD
	X = g + bD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bC {
		af = 1
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	bE = 1
	bF = cV + bE
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	bG = 4
	bH = V + bE
	if bF == 0 {
		V = bH
		W = W + bG
		X = X + bG
		goto t
	}
	h = bH
c:
	if base.B2i32(l4 == g)|base.B2i32(c <= h) != 0 {
		goto d
	}
	Y = (c - h) & 3
	if Y != 0 {
		goto v
	}
	ab = h
w:
	if 4294967292 < uint32(h-c) {
		goto d
	}
	bM = ab << 2
	ac = l4
	ad = g
	bN = c - ab
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ad + bM
	w = ac + bM
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	ae = 4
	cY = *(*int32)(unsafe.Add(a, uint32(w+ae)))
	*(*int32)(unsafe.Add(a, uint32(v+ae))) = cY
	bO = 8
	cZ = *(*int32)(unsafe.Add(a, uint32(w+bO)))
	*(*int32)(unsafe.Add(a, uint32(v+bO))) = cZ
	bP = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(w+bP)))
	*(*int32)(unsafe.Add(a, uint32(v+bP))) = c0
	bQ = 16
	bR = bN - ae
	if bR != 0 {
		ac = ac + bQ
		ad = ad + bQ
		bN = bR
		goto x
	}
d:
	af = 0
u:
	bS = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if bi == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	c3 = Fn21679(m, l4, l1, l2, bS, f)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
z:
	i = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bT = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == bT {
		j = bT
		goto e
	}
	bU = 0
	if e != 1 {
		goto A
	}
	b5 = i
	b6 = l4
	b7 = i
	b8 = bU
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	al = b9 + c7
	ca = al + b8
	*(*int32)(unsafe.Add(a, uint32(b5))) = ca
	cb = base.B2i32(uint32(al) < uint32(b9)) | base.B2i32(uint32(ca) < uint32(al))
C:
	if cb == 0 {
		goto D
	}
	if c < e {
		goto E
	}
	cc = c
F:
	cd = e << 2
	am = e
	an = l4 + cd
	ao = i + cd
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == am {
		aw = 1
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	ce = 1
	cf = c8 + ce
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf
	cg = 4
	ch = am + ce
	if cf == 0 {
		am = ch
		an = an + cg
		ao = ao + cg
		goto G
	}
	j = ch
e:
	if base.B2i32(l4 == i)|base.B2i32(c <= j) != 0 {
		goto f
	}
	ap = (c - j) & 3
	if ap != 0 {
		goto I
	}
	as = j
J:
	if 4294967292 < uint32(j-c) {
		goto f
	}
	cm = as << 2
	at = l4
	cn = c - as
	au = i
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = cm + au
	B = at + cm
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	av = 4
	db = *(*int32)(unsafe.Add(a, uint32(B+av)))
	*(*int32)(unsafe.Add(a, uint32(A+av))) = db
	co = 8
	dc = *(*int32)(unsafe.Add(a, uint32(B+co)))
	*(*int32)(unsafe.Add(a, uint32(A+co))) = dc
	cp = 12
	dd = *(*int32)(unsafe.Add(a, uint32(B+cp)))
	*(*int32)(unsafe.Add(a, uint32(A+cp))) = dd
	cq = 16
	cr = cn - av
	if cr != 0 {
		at = at + cq
		cn = cr
		au = au + cq
		goto K
	}
f:
	aw = 0
H:
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw|af != 0 {
		goto L
	}
	cv = 2
	cw = c<<(uint(cv)%32) - 4
	df = *(*int32)(unsafe.Add(a, uint32(K+l3<<(uint(cv)%32))))
	dg = *(*int32)(unsafe.Add(a, uint32(cw+df)))
	dh = *(*int32)(unsafe.Add(a, uint32(cw+cs)))
	if dg|dh != 0 {
		goto M
	}
	cx = -1
N:
	cy = cx
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy + c
	m.StepsLeft = b
	return
g:
	ax = l0 + 8
	ay = 2
	az = l3 << (uint(ay) % 32)
	aA = ax + az
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = (1 - l3) << (uint(ay) % 32)
	cA = *(*int32)(unsafe.Add(a, uint32(ax+aB)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = int32(uint32(l) >> 16)
	aD = l & 65535
	n = cz
	C = cA
	aE = cB
	aF = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = 65535
	aJ = aH & aI
	aK = aJ * aD
	o = 16
	aL = int32(uint32(aH) >> (uint(o) % 32))
	aM = aL * aD
	D = aM + aJ*aC + int32(uint32(aK)>>(uint(o)%32))
	E = aG + aK&aI + D<<(uint(o)%32)
	aN = aF + E
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	aO = aC * aL
	if uint32(D) < uint32(aM) {
		goto Q
	}
	aP = aO
R:
	F = int32(uint32(D)>>(uint(o)%32)) + aP + base.B2i32(uint32(E) < uint32(aG)) + base.B2i32(uint32(aN) < uint32(E))
	aQ = 4
	aR = aE - 1
	if aR != 0 {
		n = n + aQ
		C = C + aQ
		aE = aR
		aF = F
		goto P
	}
	aS = 16
	aT = l0 + aS
	aU = az + aT
	cC = *(*int32)(unsafe.Add(a, uint32(aU)))
	cD = *(*int32)(unsafe.Add(a, uint32(aB+aT)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = int32(uint32(l) >> (uint(aS) % 32))
	aW = l & 65535
	p = cC
	G = cD
	aX = cE
	aY = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	a1 = 65535
	a2 = a0 & a1
	a3 = a2 * aW
	q = 16
	a4 = int32(uint32(a0) >> (uint(q) % 32))
	a5 = a4 * aW
	H = a5 + a2*aV + int32(uint32(a3)>>(uint(q)%32))
	I = aZ + a3&a1 + H<<(uint(q)%32)
	a6 = aY + I
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	a7 = aV * a4
	if uint32(H) < uint32(a5) {
		goto T
	}
	a8 = a7
U:
	J = int32(uint32(H)>>(uint(q)%32)) + a8 + base.B2i32(uint32(I) < uint32(aZ)) + base.B2i32(uint32(a6) < uint32(I))
	a9 = 4
	ba = aX - 1
	if ba != 0 {
		p = p + a9
		G = G + a9
		aX = ba
		aY = J
		goto S
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aA)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = 2
	*(*int32)(unsafe.Add(a, uint32(cF+cG<<(uint(bb)%32)))) = F
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cH+cI<<(uint(bb)%32)))) = J
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ + base.B2i32(F|J != 0)
	m.StepsLeft = b
	return
Q:
	aP = aO + 65536
	goto R
T:
	a8 = a7 + 65536
	goto U
h:
	bd = k
	goto i
k:
	c = bd
	goto b
l:
	m.StepsLeft = b - 1
	cO = Fn21679(m, l4, bh, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
n:
	s = g
	t = l4
	u = g
	bl = d & -2
	bm = bk
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	P = bn + cS
	bo = bm + P
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	Q = 4
	bp = *(*int32)(unsafe.Add(a, uint32(u+Q)))
	cT = *(*int32)(unsafe.Add(a, uint32(t+Q)))
	R = bp + cT
	bq = R + (base.B2i32(uint32(P) < uint32(bn)) | base.B2i32(uint32(bo) < uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(s+Q))) = bq
	S = base.B2i32(uint32(R) < uint32(bp)) | base.B2i32(uint32(bq) < uint32(R))
	T = 8
	br = s + T
	bs = u + T
	bt = t + T
	bu = bl - 2
	if bu != 0 {
		s = br
		t = bt
		u = bs
		bl = bu
		bm = S
		goto V
	}
	if d&1 == 0 {
		bB = S
		goto p
	}
	bv = br
	bw = bt
	bx = bs
	by = S
	goto o
q:
	h = d
	goto c
r:
	bC = d
	goto s
v:
	bI = h << 2
	Z = g + bI
	aa = l4 + bI
	bJ = Y
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	bK = 4
	bL = bJ - 1
	if bL != 0 {
		Z = Z + bK
		aa = aa + bK
		bJ = bL
		goto W
	}
	ab = h + Y
	goto w
y:
	m.StepsLeft = b - 1
	c1 = Fn21679(m, l4, bS, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto z
A:
	x = i
	y = l4
	z = i
	bV = e & -2
	bW = bU
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = bX + c5
	bY = bW + ag
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	ah = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	c6 = *(*int32)(unsafe.Add(a, uint32(y+ah)))
	ai = bZ + c6
	b0 = ai + (base.B2i32(uint32(ag) < uint32(bX)) | base.B2i32(uint32(bY) < uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(x+ah))) = b0
	aj = base.B2i32(uint32(ai) < uint32(bZ)) | base.B2i32(uint32(b0) < uint32(ai))
	ak = 8
	b1 = x + ak
	b2 = z + ak
	b3 = y + ak
	b4 = bV - 2
	if b4 != 0 {
		x = b1
		y = b3
		z = b2
		bV = b4
		bW = aj
		goto X
	}
	if e&1 == 0 {
		cb = aj
		goto C
	}
	b5 = b1
	b6 = b3
	b7 = b2
	b8 = aj
	goto B
D:
	j = e
	goto e
E:
	cc = e
	goto F
I:
	ci = j << 2
	cj = ap
	aq = ci + i
	ar = l4 + ci
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	ck = 4
	cl = cj - 1
	if cl != 0 {
		cj = cl
		aq = aq + ck
		ar = ar + ck
		goto Y
	}
	as = ap + j
	goto J
L:
	ct = 2
	cu = c << (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(cs+cu))) = af
	de = *(*int32)(unsafe.Add(a, uint32(K+l3<<(uint(ct)%32))))
	*(*int32)(unsafe.Add(a, uint32(de+cu))) = aw
	cy = 1
	goto O
M:
	cx = 0
	goto N
}
func Fn21760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	a := m.M
	var eu, bw, e, c, F, G, H, ev, ew, ex, pT, bx, ey, by, ez, pU int32
	var bz, eA, eB, bA, eC, eD, eE, eF, eG, eH, eI, eJ, pV, pW, eK, I int32
	var J, K, eL, eM, eN, pX, bB, eO, bC, eP, pY, bD, eQ, eR, bE, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, pZ, p0, e0, L, N, O, e1, bF, e2 int32
	var e3, e4, bG, e5, e6, e7, e8, e9, bH, fa, fb, fc, fd, fe, ff, fg int32
	var fh, p1, p2, g, y, p3, bI, P, fi, bJ, fj, fk, fl, fm, fn, bK int32
	var fo, fp, fq, fr, fs, ft, bL, fu, bM, fv, k, l, fw, fx, fy, fz int32
	var bN, fA, fB, fC, fD, fE, fF, fG, fH, bO, bP, fI, Q, R, S, fJ int32
	var bQ, fK, fL, fM, bR, fN, fO, fP, fQ, bS, bT, fR, fS, fT, fU, fV int32
	var fW, fX, bU, fY, fZ, f0, f1, f2, p4, f3, T, U, V, f4, bV, f5 int32
	var f6, f7, bW, f8, f9, ga, gb, gc, bX, gd, ge, gf, gg, gh, gi, gj int32
	var gk, p5, p6, n, z, p7, bY, W, gl, bZ, gm, gn, gp, gq, gr, b0 int32
	var gs, gt, gu, gv, gw, gx, b1, gy, b2, gz, o, p, gA, gB, gC, gD int32
	var b3, gE, gF, gG, gH, gI, gJ, gK, gL, b4, b5, b6, X, f, A, Y int32
	var gM, gN, gO, b7, b8, gP, gQ, gR, gS, b9, ca, gT, gU, Z, gV, aa int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, cb, cc, q, g4, ab, ac, ad, g5 int32
	var cd, g6, g7, g8, ce, g9, ha, hb, hc, cf, cg, hd, he, hf, hg, hh int32
	var hi, hj, ch, hk, hl, hm, hn, ho, ae, hp, hq, hr, hs, af, ht, ag int32
	var ah, ai, hu, hv, hw, p8, ci, hx, cj, hy, p9, ck, hz, hA, cl, hB int32
	var hC, hD, hE, hF, hG, hH, hI, qa, qb, hJ, aj, ak, al, hK, cm, hL int32
	var hM, hN, cn, hO, hP, hQ, hR, hS, co, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, qc, qd, h, B, qe, cp, am, h1, cq, h2, h3, h4, h5, h6, cr int32
	var h7, h8, h9, ia, ib, ic, cs, id, ct, ie, r, s, ig, ih, ii, ij int32
	var cu, ik, il, im, in, io, ip, iq, ir, cv, cw, d, is, an, ao, ap int32
	var it, cx, iu, iv, iw, cy, ix, iy, iz, iA, iB, cz, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, qf, qg, iK, cA, aq, cB, iL, cC, iM, iN, ar, iO int32
	var iP, iQ, iR, iS, cD, iT, iU, iV, iW, iX, iY, iZ, as, at, au, i0 int32
	var cE, i1, i2, i3, cF, i4, i5, i6, i7, cG, cH, i8, i9, ja, jb, jc int32
	var jd, je, cI, jf, jg, jh, ji, jj, av, jk, jl, jm, jn, aw, ax, ay int32
	var jo, cJ, jp, jq, jr, cK, js, jt, ju, jv, cL, cM, jw, jx, jy, jz int32
	var jA, jB, jC, cN, jD, jE, jF, jG, jH, qh, jI, cO, az, cP, jJ, jK int32
	var jL, jM, jN, jO, jP, aA, jQ, jR, cQ, cR, jS, jT, jU, jV, jW, i int32
	var C, qi, cS, aB, jX, cT, jY, jZ, j0, j1, j2, cU, j3, j4, j5, j6 int32
	var j7, j8, cV, j9, cW, ka, t, u, kb, kc, kd, ke, cX, kf, kg, kh int32
	var ki, kj, kk, kl, km, cY, cZ, kn, aC, aD, aE, ko, c0, kp, kq, kr int32
	var c1, ks, kt, ku, kv, kw, c2, kx, ky, kz, kA, kB, kC, kD, kE, qj int32
	var qk, kF, kG, c3, c4, kH, c5, kI, aF, aG, kJ, c6, c7, kK, kL, kM int32
	var kN, kO, kP, aH, aI, aJ, kQ, c8, kR, kS, kT, c9, kU, kV, kW, kX int32
	var kY, da, kZ, k0, k1, k2, k3, k4, k5, k6, ql, qm, k7, aK, aL, aM int32
	var k8, db, k9, la, lb, dc, lc, ld, le, lf, lg, dd, lh, li, lj, lk int32
	var ll, lm, ln, lo, qn, qo, aN, de, lp, df, lq, lr, qp, dg, dh, ls int32
	var lt, lu, lv, di, dj, lw, lx, aO, ly, aP, lz, lA, lB, lC, lD, lE int32
	var lF, lG, dk, dl, lH, aQ, aR, aS, lI, dm, lJ, lK, lL, dn, lM, lN int32
	var lO, lP, lQ, do, lR, lS, lT, lU, lV, lW, lX, lY, qq, qr, lZ, l9 int32
	var ma, mb, mc, qs, md, me, dp, mf, mg, dq, dr, mh, ds, mi, dt, mj int32
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, aT, aU, aV, mu, du, mv int32
	var mw, mx, dv, my, mz, mA, mB, mC, dw, mD, mE, mF, mG, mH, mI, mJ int32
	var mK, qt, qu, mL, mM, dx, dy, mN, dz, mO, aW, aX, mP, dA, dB, mQ int32
	var mR, mS, mT, mU, mV, aY, aZ, a0, mW, mX, mY, qv, dC, mZ, dD, m0 int32
	var qw, dE, m1, m2, dF, m3, m4, m5, m6, m7, m8, m9, na, qx, qy, j int32
	var D, qz, dG, a1, nb, dH, nc, nd, ne, nf, ng, dI, nh, ni, nj, nk int32
	var nl, nm, dJ, nn, dK, no, v, w, np, nq, nr, ns, dL, nt, nu, nv int32
	var nw, nx, ny, nz, nA, dM, dN, nB, a2, a3, a4, nC, dO, nD, nE, nF int32
	var dP, nG, nH, nI, nJ, nK, dQ, nL, nM, nN, nO, nP, nQ, nR, nS, qA int32
	var qB, dR, nT, a5, nU, a6, a7, a8, nV, nW, nX, qC, dS, nY, dT, nZ int32
	var qD, dU, n0, dV, dW, n1, n2, n3, n4, n5, n6, n7, n8, n9, qE, dX int32
	var oa, ob, oc, od, a9, qF, oe, ba, of, bb, bc, bd, og, oh, oi, qG int32
	var dY, oj, dZ, ok, qH, d0, ol, d1, d2, om, on, oo, op, oq, or, os int32
	var ot, ou, qI, d3, ov, d4, be, qJ, ow, qK, ox, qL, bf, qM, oy, oz int32
	var oA, bg, bh, bi, oB, oC, oD, qN, d5, oE, d6, oF, qO, d7, oG, d8 int32
	var d9, oH, oI, oJ, oK, oL, oM, oN, oO, oP, qP, ea, oQ, eb, oR, oS int32
	var E, qQ, oT, oU, qR, oV, qS, bj, qT, oW, oX, oY, bk, bl, bm, oZ int32
	var o0, o1, qU, ec, o2, ed, o3, qV, ee, o4, ef, eg, o5, o6, o7, o8 int32
	var o9, pa, pb, pc, pd, qW, eh, pe, ei, x, qX, pf, qY, pg, qZ, bn int32
	var q0, ph, bo, ej, pi, bp, bq, br, pj, pk, pl, q1, ek, pm, el, pn int32
	var q2, em, po, en, eo, pp, pq, pr, ps, pt, pu, pv, pw, px, q3, ep int32
	var py, pz, pA, pB, bs, q4, pC, pD, bt, bu, bv, pE, pF, pG, q5, eq int32
	var pH, er, pI, q6, es, pJ, pK, et, pL, pM, pN, pO, pP, pQ, pR, pS int32
	var q7, q8 int32
	eu = 0
	bw = 1
	e = l1 << (uint(bw) % 32)
	c = e | bw
	if c != bw {
		goto o
	}
	eG = l6
	eH = l6
	eI = l5
	eJ = eu
p:
	pV = *(*int32)(unsafe.Add(a, uint32(eI)))
	pW = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = pV + pW + eJ
q:
	if l2&1 != 0 {
		goto r
	}
	e0 = 0
	if c != 1 {
		goto s
	}
	fe = l3
	ff = l5
	fg = l3
	fh = e0
t:
	p1 = *(*int32)(unsafe.Add(a, uint32(ff)))
	p2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = p1 - p2 - fh
d:
	g = 1
	y = 31
	p3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bI = int32(uint32(p3) >> (uint(g) % 32))
	P = c - g
	if P == 0 {
		bO = l3
		bP = bI
		goto e
	}
	fi = P & 3
	if fi != 0 {
		goto u
	}
	bL = l3
	fu = l3
	bM = bI
	fv = P
v:
	if uint32(c-2) < 3 {
		bO = bL
		bP = bM
		goto e
	}
	k = bL
	l = fu + 16
	fw = bM
	fx = fv
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = 12
	fz = *(*int32)(unsafe.Add(a, uint32(l-fy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fz<<(uint(y)%32) + fw
	bN = 4
	fA = 8
	fB = *(*int32)(unsafe.Add(a, uint32(l-fA)))
	*(*int32)(unsafe.Add(a, uint32(k+bN))) = fB<<(uint(y)%32) | int32(uint32(fz)>>(uint(g)%32))
	fC = *(*int32)(unsafe.Add(a, uint32(l-bN)))
	*(*int32)(unsafe.Add(a, uint32(k+fA))) = fC<<(uint(y)%32) | int32(uint32(fB)>>(uint(g)%32))
	fD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k+fy))) = fD<<(uint(y)%32) | int32(uint32(fC)>>(uint(g)%32))
	fE = 16
	fF = k + fE
	fG = int32(uint32(fD) >> (uint(g) % 32))
	fH = fx - bN
	if fH != 0 {
		k = fF
		l = l + fE
		fw = fG
		fx = fH
		goto w
	}
	bO = fF
	bP = fG
e:
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if l1 == 0 {
		goto f
	}
	fI = 0
	if e != 1 {
		goto x
	}
	fV = l5
	fW = l5
	fX = l0
	bU = fI
y:
	fY = *(*int32)(unsafe.Add(a, uint32(fW)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fX)))
	f0 = fY - fZ
	*(*int32)(unsafe.Add(a, uint32(fV))) = f0 - bU
	f1 = base.B2i32(uint32(fY) < uint32(fZ)) | base.B2i32(uint32(f0) < uint32(bU))
z:
	if f1 == 0 {
		goto f
	}
	f2 = l5 + e<<2
	p4 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p4 - 1
f:
	f3 = 0
	if c != 1 {
		goto A
	}
	gh = l5
	gi = l5
	gj = l3
	gk = f3
B:
	p5 = *(*int32)(unsafe.Add(a, uint32(gi)))
	p6 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = p5 - p6 - gk
C:
	n = 2
	z = 30
	p7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	bY = int32(uint32(p7) >> (uint(n) % 32))
	W = c - 1
	if W == 0 {
		b4 = l5
		b5 = bY
		goto g
	}
	gl = W & 3
	if gl != 0 {
		goto D
	}
	b1 = l5
	gy = l5
	b2 = bY
	gz = W
E:
	if uint32(c-2) < 3 {
		b4 = b1
		b5 = b2
		goto g
	}
	o = b1
	p = gy + 16
	gA = b2
	gB = gz
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = 12
	gD = *(*int32)(unsafe.Add(a, uint32(p-gC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = gD<<(uint(z)%32) + gA
	b3 = 4
	gE = 8
	gF = *(*int32)(unsafe.Add(a, uint32(p-gE)))
	*(*int32)(unsafe.Add(a, uint32(o+b3))) = gF<<(uint(z)%32) | int32(uint32(gD)>>(uint(n)%32))
	gG = *(*int32)(unsafe.Add(a, uint32(p-b3)))
	*(*int32)(unsafe.Add(a, uint32(o+gE))) = gG<<(uint(z)%32) | int32(uint32(gF)>>(uint(n)%32))
	gH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o+gC))) = gH<<(uint(z)%32) | int32(uint32(gG)>>(uint(n)%32))
	gI = 16
	gJ = o + gI
	gK = int32(uint32(gH) >> (uint(n) % 32))
	gL = gB - b3
	if gL != 0 {
		o = gJ
		p = p + gI
		gA = gK
		gB = gL
		goto F
	}
	b4 = gJ
	b5 = gK
g:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = l7 << 2
	X = l8 + b6
	f = l0 + l1*24
	A = 4
	Y = 28
	gM = f + b6
	gN = gM - A
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	b7 = gO << (uint(A) % 32)
	b8 = l7 - 1
	if b8 == 0 {
		cb = b7
		cc = X
		goto h
	}
	if b8&1 != 0 {
		goto G
	}
	gS = gN
	b9 = b7
	ca = X
	gT = b8
H:
	if l7 == 2 {
		cb = b9
		cc = ca
		goto h
	}
	gU = 8
	Z = gS - gU
	gV = b9
	aa = ca - gU
	gW = gT
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = 4
	gY = *(*int32)(unsafe.Add(a, uint32(Z+gX)))
	*(*int32)(unsafe.Add(a, uint32(aa+gX))) = gV | int32(uint32(gY)>>(uint(Y)%32))
	gZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY<<(uint(A)%32) | int32(uint32(gZ)>>(uint(Y)%32))
	g0 = 8
	g1 = aa - g0
	g2 = gZ << (uint(A) % 32)
	g3 = gW - 2
	if g3 != 0 {
		Z = Z - g0
		gV = g2
		aa = g1
		gW = g3
		goto I
	}
	cb = g2
	cc = g1 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = cb
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(uint32(gO) >> (uint(Y) % 32))
	q = l7 + 1
	if q == 0 {
		goto a
	}
	g4 = 0
	if q != 1 {
		goto J
	}
	hh = l5
	hi = l5
	hj = l8
	ch = g4
K:
	hk = *(*int32)(unsafe.Add(a, uint32(hi)))
	hl = *(*int32)(unsafe.Add(a, uint32(hj)))
	hm = hk - hl
	*(*int32)(unsafe.Add(a, uint32(hh))) = hm - ch
	hn = base.B2i32(uint32(hk) < uint32(hl)) | base.B2i32(uint32(hm) < uint32(ch))
L:
	if hn == 0 {
		goto a
	}
	if c < q {
		goto M
	}
	ho = c
N:
	ae = l5 + b6 + 4
	hp = ho - l7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = hp - 1
	if hq == 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = hr - 1
	if hr == 0 {
		ae = ae + 4
		hp = hq
		goto O
	}
a:
	hs = 2
	af = l0 + e<<(uint(hs)%32)
	if l2&hs != 0 {
		goto P
	}
	hJ = 0
	if c != 1 {
		goto Q
	}
	hX = l4
	hY = af
	hZ = l4
	h0 = hJ
R:
	qc = *(*int32)(unsafe.Add(a, uint32(hY)))
	qd = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = qc - qd - h0
i:
	h = 1
	B = 31
	qe = *(*int32)(unsafe.Add(a, uint32(l4)))
	cp = int32(uint32(qe) >> (uint(h) % 32))
	am = c - h
	if am == 0 {
		cv = l4
		cw = cp
		goto j
	}
	h1 = am & 3
	if h1 != 0 {
		goto S
	}
	cs = l4
	id = l4
	ct = cp
	ie = am
T:
	if uint32(c-2) < 3 {
		cv = cs
		cw = ct
		goto j
	}
	r = cs
	s = id + 16
	ig = ct
	ih = ie
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = 12
	ij = *(*int32)(unsafe.Add(a, uint32(s-ii)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ij<<(uint(B)%32) + ig
	cu = 4
	ik = 8
	il = *(*int32)(unsafe.Add(a, uint32(s-ik)))
	*(*int32)(unsafe.Add(a, uint32(r+cu))) = il<<(uint(B)%32) | int32(uint32(ij)>>(uint(h)%32))
	im = *(*int32)(unsafe.Add(a, uint32(s-cu)))
	*(*int32)(unsafe.Add(a, uint32(r+ik))) = im<<(uint(B)%32) | int32(uint32(il)>>(uint(h)%32))
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r+ii))) = in<<(uint(B)%32) | int32(uint32(im)>>(uint(h)%32))
	io = 16
	ip = r + io
	iq = int32(uint32(in) >> (uint(h) % 32))
	ir = ih - cu
	if ir != 0 {
		r = ip
		s = s + io
		ig = iq
		ih = ir
		goto U
	}
	cv = ip
	cw = iq
j:
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	d = l0 + e<<2
	is = 0
	if c != 1 {
		goto V
	}
	iG = d
	iH = d
	iI = l4
	iJ = is
W:
	qf = *(*int32)(unsafe.Add(a, uint32(iH)))
	qg = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = qf - qg - iJ
X:
	iK = 65
	cA = 0
	aq = l6
	cB = d
	iL = c
	cC = cA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aq)))
	iN = *(*int32)(unsafe.Add(a, uint32(cB)))
	ar = 16
	iO = int32(uint32(iN) >> (uint(ar) % 32))
	iP = iO * iK
	iQ = 65535
	iR = iN & iQ
	iS = iR * iK
	cD = iP + iR*cA + int32(uint32(iS)>>(uint(ar)%32))
	iT = cD<<(uint(ar)%32) | iS&iQ
	iU = iM - iT
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU - cC
	iV = iO * cA
	if uint32(cD) < uint32(iP) {
		goto Z
	}
	iW = iV
aa:
	iX = 4
	iY = iL - 1
	if iY != 0 {
		aq = aq + iX
		cB = cB + iX
		iL = iY
		cC = int32(uint32(cD)>>(uint(ar)%32)) + iW + base.B2i32(uint32(iM) < uint32(iT)) + base.B2i32(uint32(iU) < uint32(cC))
		goto Y
	}
	if l7 == 0 {
		goto b
	}
	iZ = 0
	if l7 != 1 {
		goto ab
	}
	jc = d
	jd = d
	je = f
	cI = iZ
ac:
	jf = *(*int32)(unsafe.Add(a, uint32(jd)))
	jg = *(*int32)(unsafe.Add(a, uint32(je)))
	jh = jf - jg
	*(*int32)(unsafe.Add(a, uint32(jc))) = jh - cI
	ji = base.B2i32(uint32(jf) < uint32(jg)) | base.B2i32(uint32(jh) < uint32(cI))
ad:
	if ji == 0 {
		goto b
	}
	if c < l7 {
		goto ae
	}
	jj = c
af:
	av = l0 + (l1<<3 + l7<<2)
	jk = jj - l7 + 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = jk - 1
	if jl == 0 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = jm - 1
	if jm == 0 {
		av = av + 4
		jk = jl
		goto ag
	}
b:
	if l1 == 0 {
		goto k
	}
	jn = 0
	if e != 1 {
		goto ah
	}
	jA = d
	jB = d
	jC = l0
	cN = jn
ai:
	jD = *(*int32)(unsafe.Add(a, uint32(jB)))
	jE = *(*int32)(unsafe.Add(a, uint32(jC)))
	jF = jD - jE
	*(*int32)(unsafe.Add(a, uint32(jA))) = jF - cN
	jG = base.B2i32(uint32(jD) < uint32(jE)) | base.B2i32(uint32(jF) < uint32(cN))
aj:
	if jG == 0 {
		goto k
	}
	jH = d + e<<2
	qh = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = qh - 1
k:
	jI = 45
	cO = 0
	az = l6
	cP = d
	jJ = c
	jK = cO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(az)))
	jM = *(*int32)(unsafe.Add(a, uint32(cP)))
	jN = 65535
	jO = jM & jN
	jP = jO * jI
	aA = 16
	jQ = int32(uint32(jM) >> (uint(aA) % 32))
	jR = jQ * jI
	cQ = jR + jO*cO + int32(uint32(jP)>>(uint(aA)%32))
	cR = jL + jP&jN + cQ<<(uint(aA)%32)
	jS = jK + cR
	*(*int32)(unsafe.Add(a, uint32(az))) = jS
	jT = cO * jQ
	if uint32(cQ) < uint32(jR) {
		goto al
	}
	jU = jT
am:
	jV = 4
	jW = jJ - 1
	if jW != 0 {
		az = az + jV
		cP = cP + jV
		jJ = jW
		jK = int32(uint32(cQ)>>(uint(aA)%32)) + jU + base.B2i32(uint32(cR) < uint32(jL)) + base.B2i32(uint32(jS) < uint32(cR))
		goto ak
	}
	i = 1
	C = 31
	qi = *(*int32)(unsafe.Add(a, uint32(l6)))
	cS = int32(uint32(qi) >> (uint(i) % 32))
	aB = c - i
	if aB == 0 {
		cY = l6
		cZ = cS
		goto l
	}
	jX = aB & 3
	if jX != 0 {
		goto an
	}
	cV = l6
	j9 = l6
	cW = cS
	ka = aB
ao:
	if uint32(c-2) < 3 {
		cY = cV
		cZ = cW
		goto l
	}
	t = cV
	u = j9 + 16
	kb = cW
	kc = ka
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = 12
	ke = *(*int32)(unsafe.Add(a, uint32(u-kd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ke<<(uint(C)%32) + kb
	cX = 4
	kf = 8
	kg = *(*int32)(unsafe.Add(a, uint32(u-kf)))
	*(*int32)(unsafe.Add(a, uint32(t+cX))) = kg<<(uint(C)%32) | int32(uint32(ke)>>(uint(i)%32))
	kh = *(*int32)(unsafe.Add(a, uint32(u-cX)))
	*(*int32)(unsafe.Add(a, uint32(t+kf))) = kh<<(uint(C)%32) | int32(uint32(kg)>>(uint(i)%32))
	ki = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t+kd))) = ki<<(uint(C)%32) | int32(uint32(kh)>>(uint(i)%32))
	kj = 16
	kk = t + kj
	kl = int32(uint32(ki) >> (uint(i) % 32))
	km = kc - cX
	if km != 0 {
		t = kk
		u = u + kj
		kb = kl
		kc = km
		goto ap
	}
	cY = kk
	cZ = kl
l:
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	kn = 0
	if c != 1 {
		goto aq
	}
	kB = l5
	kC = l5
	kD = d
	kE = kn
ar:
	qj = *(*int32)(unsafe.Add(a, uint32(kC)))
	qk = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = qj - qk - kE
as:
	kF = 0
	if kF < c {
		goto at
	}
au:
	kP = 0
	if c != 1 {
		goto av
	}
	k3 = d
	k4 = d
	k5 = l5
	k6 = kP
aw:
	ql = *(*int32)(unsafe.Add(a, uint32(k4)))
	qm = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = ql - qm - k6
ax:
	k7 = 0
	if c != 1 {
		goto ay
	}
	ll = l3
	lm = l6
	ln = l3
	lo = k7
az:
	qn = *(*int32)(unsafe.Add(a, uint32(lm)))
	qo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = qn - qo - lo
aA:
	aN = 3
	de = 29
	lp = c << 2
	df = l8 + lp
	lq = l4 + lp
	lr = lq - 4
	qp = *(*int32)(unsafe.Add(a, uint32(lr)))
	dg = qp << (uint(aN) % 32)
	dh = c - 1
	if dh == 0 {
		dk = dg
		dl = df
		goto m
	}
	if dh&1 != 0 {
		goto aB
	}
	lv = lr
	di = dg
	dj = df
	lw = dh
aC:
	if c == 2 {
		dk = di
		dl = dj
		goto m
	}
	lx = 8
	aO = lv - lx
	ly = di
	aP = dj - lx
	lz = lw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lA = 4
	lB = *(*int32)(unsafe.Add(a, uint32(aO+lA)))
	*(*int32)(unsafe.Add(a, uint32(aP+lA))) = ly | int32(uint32(lB)>>(uint(de)%32))
	lC = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = lB<<(uint(aN)%32) | int32(uint32(lC)>>(uint(de)%32))
	lD = 8
	lE = aP - lD
	lF = lC << (uint(aN) % 32)
	lG = lz - 2
	if lG != 0 {
		aO = aO - lD
		ly = lF
		aP = lE
		lz = lG
		goto aD
	}
	dk = lF
	dl = lE + 8
m:
	*(*int32)(unsafe.Add(a, uint32(dl-4))) = dk
	lH = 0
	if c != 1 {
		goto aE
	}
	lV = l6
	lW = l6
	lX = l8
	lY = lH
aF:
	qq = *(*int32)(unsafe.Add(a, uint32(lW)))
	qr = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = qq - qr - lY
aG:
	lZ = 9
	l9 = 2
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	mb = (l9 - lZ*ma) * ma
	mc = mb * (l9 - lZ*mb)
	qs = *(*int32)(unsafe.Add(a, uint32(l6)))
	md = qs * mc
	*(*int32)(unsafe.Add(a, uint32(l6))) = md
	if 2 <= c {
		goto aH
	}
aI:
	mt = 0
	if c != 1 {
		goto aJ
	}
	mH = l4
	mI = l4
	mJ = l6
	mK = mt
aK:
	qt = *(*int32)(unsafe.Add(a, uint32(mI)))
	qu = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = qt - qu - mK
aL:
	mL = 0
	if mL < c {
		goto aM
	}
aN:
	mV = 0
	if c != 1 {
		goto aO
	}
	m7 = l3
	m8 = l3
	m9 = l6
	na = mV
aP:
	qx = *(*int32)(unsafe.Add(a, uint32(m9)))
	qy = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = qx + qy + na
aQ:
	j = 1
	D = 31
	qz = *(*int32)(unsafe.Add(a, uint32(l3)))
	dG = int32(uint32(qz) >> (uint(j) % 32))
	a1 = c - j
	if a1 == 0 {
		dM = l3
		dN = dG
		goto n
	}
	nb = a1 & 3
	if nb != 0 {
		goto aR
	}
	dJ = l3
	nn = l3
	dK = dG
	no = a1
aS:
	if uint32(c-2) < 3 {
		dM = dJ
		dN = dK
		goto n
	}
	v = dJ
	w = nn + 16
	np = dK
	nq = no
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = 12
	ns = *(*int32)(unsafe.Add(a, uint32(w-nr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ns<<(uint(D)%32) + np
	dL = 4
	nt = 8
	nu = *(*int32)(unsafe.Add(a, uint32(w-nt)))
	*(*int32)(unsafe.Add(a, uint32(v+dL))) = nu<<(uint(D)%32) | int32(uint32(ns)>>(uint(j)%32))
	nv = *(*int32)(unsafe.Add(a, uint32(w-dL)))
	*(*int32)(unsafe.Add(a, uint32(v+nt))) = nv<<(uint(D)%32) | int32(uint32(nu)>>(uint(j)%32))
	nw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v+nr))) = nw<<(uint(D)%32) | int32(uint32(nv)>>(uint(j)%32))
	nx = 16
	ny = v + nx
	nz = int32(uint32(nw) >> (uint(j) % 32))
	nA = nq - dL
	if nA != 0 {
		v = ny
		w = w + nx
		np = nz
		nq = nA
		goto aT
	}
	dM = ny
	dN = nz
n:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	nB = 0
	if c != 1 {
		goto aU
	}
	nP = l6
	nQ = l6
	nR = l3
	nS = nB
aV:
	qA = *(*int32)(unsafe.Add(a, uint32(nQ)))
	qB = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = qA - qB - nS
aW:
	dR = l1 << 2
	nT = d + dR
	a5 = l0 + dR
	nU = 0
	if c != 1 {
		goto aX
	}
	n5 = a5
	n6 = a5
	n7 = l3
	n8 = nU
aY:
	n9 = *(*int32)(unsafe.Add(a, uint32(n7)))
	qE = *(*int32)(unsafe.Add(a, uint32(n6)))
	dX = n9 + qE
	oa = dX + n8
	*(*int32)(unsafe.Add(a, uint32(n5))) = oa
	ob = base.B2i32(uint32(dX) < uint32(n9)) | base.B2i32(uint32(oa) < uint32(dX))
aZ:
	oc = *(*int32)(unsafe.Add(a, uint32(nT)+4))
	od = ob + oc
	*(*int32)(unsafe.Add(a, uint32(nT)+4)) = od
	if uint32(od) < uint32(oc) {
		goto a0
	}
a1:
	ba = l0 + l1*12
	of = 0
	if l1 != 1 {
		goto a2
	}
	oq = ba
	or = ba
	os = l4
	ot = of
a3:
	ou = *(*int32)(unsafe.Add(a, uint32(os)))
	qI = *(*int32)(unsafe.Add(a, uint32(or)))
	d3 = ou + qI
	ov = d3 + ot
	*(*int32)(unsafe.Add(a, uint32(oq))) = ov
	d4 = base.B2i32(uint32(d3) < uint32(ou)) | base.B2i32(uint32(ov) < uint32(d3))
a4:
	be = l4 + dR
	qJ = *(*int32)(unsafe.Add(a, uint32(be)))
	ow = d + e<<2
	qK = *(*int32)(unsafe.Add(a, uint32(ow)))
	ox = qJ + (d4 + qK)
	*(*int32)(unsafe.Add(a, uint32(be))) = ox
	qL = *(*int32)(unsafe.Add(a, uint32(ow)))
	if uint32(ox) < uint32(d4+qL) {
		goto a5
	}
a6:
	oz = l0 + l1<<4
	oA = 0
	if l1 != 1 {
		goto a7
	}
	oL = oz
	oM = be
	oN = l5
	oO = oA
a8:
	oP = *(*int32)(unsafe.Add(a, uint32(oN)))
	qP = *(*int32)(unsafe.Add(a, uint32(oM)))
	ea = oP + qP
	oQ = ea + oO
	*(*int32)(unsafe.Add(a, uint32(oL))) = oQ
	eb = base.B2i32(uint32(ea) < uint32(oP)) | base.B2i32(uint32(oQ) < uint32(ea))
a9:
	oR = 2
	oS = l1 << (uint(oR) % 32)
	E = l5 + oS
	qQ = *(*int32)(unsafe.Add(a, uint32(E)))
	oT = e << (uint(oR) % 32)
	oU = l4 + oT
	qR = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = qQ + (eb + qR)
	*(*int32)(unsafe.Add(a, uint32(E))) = oV
	qS = *(*int32)(unsafe.Add(a, uint32(oU)))
	if uint32(oV) < uint32(eb+qS) {
		goto ba
	}
bb:
	oX = l0 + l1*20
	oY = 0
	if l1 != 1 {
		goto bc
	}
	o9 = oX
	pa = E
	pb = l6
	pc = oY
bd:
	pd = *(*int32)(unsafe.Add(a, uint32(pb)))
	qW = *(*int32)(unsafe.Add(a, uint32(pa)))
	eh = pd + qW
	pe = eh + pc
	*(*int32)(unsafe.Add(a, uint32(o9))) = pe
	ei = base.B2i32(uint32(eh) < uint32(pd)) | base.B2i32(uint32(pe) < uint32(eh))
be:
	x = l6 + oS
	qX = *(*int32)(unsafe.Add(a, uint32(x)))
	pf = l5 + oT
	qY = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = qX + (ei + qY)
	*(*int32)(unsafe.Add(a, uint32(x))) = pg
	qZ = *(*int32)(unsafe.Add(a, uint32(pf)))
	if uint32(pg) < uint32(ei+qZ) {
		goto bf
	}
bg:
	bo = l1 + 1
	if bo < l7 {
		goto bh
	}
	pD = 0
	if l7 != 1 {
		goto bi
	}
	pP = f
	pQ = f
	pR = x
	pS = pD
bj:
	q7 = *(*int32)(unsafe.Add(a, uint32(pR)))
	q8 = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = q7 + q8 + pS
c:
	m.StepsLeft = b
	return
o:
	F = l6
	G = l6
	H = l5
	ev = c & -2
	ew = eu
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	pT = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = ex + pT
	ey = ew + bx
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	by = 4
	ez = *(*int32)(unsafe.Add(a, uint32(H+by)))
	pU = *(*int32)(unsafe.Add(a, uint32(G+by)))
	bz = ez + pU
	eA = bz + (base.B2i32(uint32(bx) < uint32(ex)) | base.B2i32(uint32(ey) < uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(F+by))) = eA
	eB = base.B2i32(uint32(bz) < uint32(ez)) | base.B2i32(uint32(eA) < uint32(bz))
	bA = 8
	eC = F + bA
	eD = H + bA
	eE = G + bA
	eF = ev - 2
	if eF != 0 {
		F = eC
		G = eE
		H = eD
		ev = eF
		ew = eB
		goto bk
	}
	if c&1 == 0 {
		goto q
	}
	eG = eC
	eH = eE
	eI = eD
	eJ = eB
	goto p
r:
	eK = 0
	if c != 1 {
		goto bl
	}
	eW = l3
	eX = l3
	eY = l5
	eZ = eK
bm:
	pZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	p0 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = pZ + p0 + eZ
bn:
	goto d
bl:
	I = l3
	J = l3
	K = l5
	eL = c & -2
	eM = eK
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(K)))
	pX = *(*int32)(unsafe.Add(a, uint32(J)))
	bB = eN + pX
	eO = eM + bB
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	bC = 4
	eP = *(*int32)(unsafe.Add(a, uint32(K+bC)))
	pY = *(*int32)(unsafe.Add(a, uint32(J+bC)))
	bD = eP + pY
	eQ = bD + (base.B2i32(uint32(bB) < uint32(eN)) | base.B2i32(uint32(eO) < uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(I+bC))) = eQ
	eR = base.B2i32(uint32(bD) < uint32(eP)) | base.B2i32(uint32(eQ) < uint32(bD))
	bE = 8
	eS = I + bE
	eT = K + bE
	eU = J + bE
	eV = eL - 2
	if eV != 0 {
		I = eS
		J = eU
		K = eT
		eL = eV
		eM = eR
		goto bo
	}
	if c&1 == 0 {
		goto bn
	}
	eW = eS
	eX = eU
	eY = eT
	eZ = eR
	goto bm
s:
	L = l3
	N = l5
	O = l3
	e1 = c & -2
	bF = e0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	e4 = e2 - e3
	*(*int32)(unsafe.Add(a, uint32(L))) = e4 - bF
	bG = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(N+bG)))
	e6 = *(*int32)(unsafe.Add(a, uint32(O+bG)))
	e7 = e5 - e6
	e8 = base.B2i32(uint32(e2) < uint32(e3)) | base.B2i32(uint32(e4) < uint32(bF))
	*(*int32)(unsafe.Add(a, uint32(L+bG))) = e7 - e8
	e9 = base.B2i32(uint32(e5) < uint32(e6)) | base.B2i32(uint32(e7) < uint32(e8))
	bH = 8
	fa = L + bH
	fb = O + bH
	fc = N + bH
	fd = e1 - 2
	if fd != 0 {
		L = fa
		N = fc
		O = fb
		e1 = fd
		bF = e9
		goto bp
	}
	if c&1 == 0 {
		goto d
	}
	fe = fa
	ff = fc
	fg = fb
	fh = e9
	goto t
u:
	bJ = l3
	fj = l3
	fk = fi
	fl = bI
	fm = P
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = 4
	bK = fj + fn
	fo = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fl + fo<<(uint(y)%32)
	fp = 1
	fq = fm - fp
	fr = bJ + fn
	fs = int32(uint32(fo) >> (uint(g) % 32))
	ft = fk - fp
	if ft != 0 {
		bJ = fr
		fj = bK
		fk = ft
		fl = fs
		fm = fq
		goto bq
	}
	bL = fr
	fu = bK
	bM = fs
	fv = fq
	goto v
x:
	Q = l5
	R = l5
	S = l0
	fJ = e & -2
	bQ = fI
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	fL = *(*int32)(unsafe.Add(a, uint32(S)))
	fM = fK - fL
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM - bQ
	bR = 4
	fN = *(*int32)(unsafe.Add(a, uint32(R+bR)))
	fO = *(*int32)(unsafe.Add(a, uint32(S+bR)))
	fP = fN - fO
	fQ = base.B2i32(uint32(fK) < uint32(fL)) | base.B2i32(uint32(fM) < uint32(bQ))
	*(*int32)(unsafe.Add(a, uint32(Q+bR))) = fP - fQ
	bS = base.B2i32(uint32(fN) < uint32(fO)) | base.B2i32(uint32(fP) < uint32(fQ))
	bT = 8
	fR = Q + bT
	fS = S + bT
	fT = R + bT
	fU = fJ - 2
	if fU != 0 {
		Q = fR
		R = fT
		S = fS
		fJ = fU
		bQ = bS
		goto br
	}
	if e&1 == 0 {
		f1 = bS
		goto z
	}
	fV = fR
	fW = fT
	fX = fS
	bU = bS
	goto y
A:
	T = l5
	U = l5
	V = l3
	f4 = c & -2
	bV = f3
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(U)))
	f6 = *(*int32)(unsafe.Add(a, uint32(V)))
	f7 = f5 - f6
	*(*int32)(unsafe.Add(a, uint32(T))) = f7 - bV
	bW = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(U+bW)))
	f9 = *(*int32)(unsafe.Add(a, uint32(V+bW)))
	ga = f8 - f9
	gb = base.B2i32(uint32(f5) < uint32(f6)) | base.B2i32(uint32(f7) < uint32(bV))
	*(*int32)(unsafe.Add(a, uint32(T+bW))) = ga - gb
	gc = base.B2i32(uint32(f8) < uint32(f9)) | base.B2i32(uint32(ga) < uint32(gb))
	bX = 8
	gd = T + bX
	ge = V + bX
	gf = U + bX
	gg = f4 - 2
	if gg != 0 {
		T = gd
		U = gf
		V = ge
		f4 = gg
		bV = gc
		goto bs
	}
	if c&1 == 0 {
		goto C
	}
	gh = gd
	gi = gf
	gj = ge
	gk = gc
	goto B
D:
	bZ = l5
	gm = l5
	gn = gl
	gp = bY
	gq = W
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = 4
	b0 = gm + gr
	gs = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gp + gs<<(uint(z)%32)
	gt = 1
	gu = gq - gt
	gv = bZ + gr
	gw = int32(uint32(gs) >> (uint(n) % 32))
	gx = gn - gt
	if gx != 0 {
		bZ = gv
		gm = b0
		gn = gx
		gp = gw
		gq = gu
		goto bt
	}
	b1 = gv
	gy = b0
	b2 = gw
	gz = gu
	goto E
G:
	gP = X - 4
	gQ = gM - 8
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = b7 | int32(uint32(gR)>>(uint(Y)%32))
	gS = gQ
	b9 = gR << (uint(A) % 32)
	ca = gP
	gT = l7 - 2
	goto H
J:
	ab = l5
	ac = l5
	ad = l8
	g5 = q & -2
	cd = g4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = g6 - g7
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8 - cd
	ce = 4
	g9 = *(*int32)(unsafe.Add(a, uint32(ac+ce)))
	ha = *(*int32)(unsafe.Add(a, uint32(ad+ce)))
	hb = g9 - ha
	hc = base.B2i32(uint32(g6) < uint32(g7)) | base.B2i32(uint32(g8) < uint32(cd))
	*(*int32)(unsafe.Add(a, uint32(ab+ce))) = hb - hc
	cf = base.B2i32(uint32(g9) < uint32(ha)) | base.B2i32(uint32(hb) < uint32(hc))
	cg = 8
	hd = ab + cg
	he = ad + cg
	hf = ac + cg
	hg = g5 - 2
	if hg != 0 {
		ab = hd
		ac = hf
		ad = he
		g5 = hg
		cd = cf
		goto bu
	}
	if q&1 == 0 {
		hn = cf
		goto L
	}
	hh = hd
	hi = hf
	hj = he
	ch = cf
	goto K
M:
	ho = q
	goto N
P:
	ht = 0
	if c != 1 {
		goto bv
	}
	hF = l4
	hG = l4
	hH = af
	hI = ht
bw:
	qa = *(*int32)(unsafe.Add(a, uint32(hH)))
	qb = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = qa + qb + hI
bx:
	goto i
bv:
	ag = l4
	ah = l4
	ai = af
	hu = c & -2
	hv = ht
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ai)))
	p8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = hw + p8
	hx = hv + ci
	*(*int32)(unsafe.Add(a, uint32(ag))) = hx
	cj = 4
	hy = *(*int32)(unsafe.Add(a, uint32(ai+cj)))
	p9 = *(*int32)(unsafe.Add(a, uint32(ah+cj)))
	ck = hy + p9
	hz = ck + (base.B2i32(uint32(ci) < uint32(hw)) | base.B2i32(uint32(hx) < uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ag+cj))) = hz
	hA = base.B2i32(uint32(ck) < uint32(hy)) | base.B2i32(uint32(hz) < uint32(ck))
	cl = 8
	hB = ag + cl
	hC = ai + cl
	hD = ah + cl
	hE = hu - 2
	if hE != 0 {
		ag = hB
		ah = hD
		ai = hC
		hu = hE
		hv = hA
		goto by
	}
	if c&1 == 0 {
		goto bx
	}
	hF = hB
	hG = hD
	hH = hC
	hI = hA
	goto bw
Q:
	aj = l4
	ak = af
	al = l4
	hK = c & -2
	cm = hJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ak)))
	hM = *(*int32)(unsafe.Add(a, uint32(al)))
	hN = hL - hM
	*(*int32)(unsafe.Add(a, uint32(aj))) = hN - cm
	cn = 4
	hO = *(*int32)(unsafe.Add(a, uint32(ak+cn)))
	hP = *(*int32)(unsafe.Add(a, uint32(al+cn)))
	hQ = hO - hP
	hR = base.B2i32(uint32(hL) < uint32(hM)) | base.B2i32(uint32(hN) < uint32(cm))
	*(*int32)(unsafe.Add(a, uint32(aj+cn))) = hQ - hR
	hS = base.B2i32(uint32(hO) < uint32(hP)) | base.B2i32(uint32(hQ) < uint32(hR))
	co = 8
	hT = aj + co
	hU = al + co
	hV = ak + co
	hW = hK - 2
	if hW != 0 {
		aj = hT
		ak = hV
		al = hU
		hK = hW
		cm = hS
		goto bz
	}
	if c&1 == 0 {
		goto i
	}
	hX = hT
	hY = hV
	hZ = hU
	h0 = hS
	goto R
S:
	cq = l4
	h2 = l4
	h3 = h1
	h4 = cp
	h5 = am
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = 4
	cr = h2 + h6
	h7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = h4 + h7<<(uint(B)%32)
	h8 = 1
	h9 = h5 - h8
	ia = cq + h6
	ib = int32(uint32(h7) >> (uint(h) % 32))
	ic = h3 - h8
	if ic != 0 {
		cq = ia
		h2 = cr
		h3 = ic
		h4 = ib
		h5 = h9
		goto bA
	}
	cs = ia
	id = cr
	ct = ib
	ie = h9
	goto T
V:
	an = d
	ao = d
	ap = l4
	it = c & -2
	cx = is
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ao)))
	iv = *(*int32)(unsafe.Add(a, uint32(ap)))
	iw = iu - iv
	*(*int32)(unsafe.Add(a, uint32(an))) = iw - cx
	cy = 4
	ix = *(*int32)(unsafe.Add(a, uint32(ao+cy)))
	iy = *(*int32)(unsafe.Add(a, uint32(ap+cy)))
	iz = ix - iy
	iA = base.B2i32(uint32(iu) < uint32(iv)) | base.B2i32(uint32(iw) < uint32(cx))
	*(*int32)(unsafe.Add(a, uint32(an+cy))) = iz - iA
	iB = base.B2i32(uint32(ix) < uint32(iy)) | base.B2i32(uint32(iz) < uint32(iA))
	cz = 8
	iC = an + cz
	iD = ap + cz
	iE = ao + cz
	iF = it - 2
	if iF != 0 {
		an = iC
		ao = iE
		ap = iD
		it = iF
		cx = iB
		goto bB
	}
	if c&1 == 0 {
		goto X
	}
	iG = iC
	iH = iE
	iI = iD
	iJ = iB
	goto W
Z:
	iW = iV + 65536
	goto aa
ab:
	as = d
	at = d
	au = f
	i0 = l7 & -2
	cE = iZ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(at)))
	i2 = *(*int32)(unsafe.Add(a, uint32(au)))
	i3 = i1 - i2
	*(*int32)(unsafe.Add(a, uint32(as))) = i3 - cE
	cF = 4
	i4 = *(*int32)(unsafe.Add(a, uint32(at+cF)))
	i5 = *(*int32)(unsafe.Add(a, uint32(au+cF)))
	i6 = i4 - i5
	i7 = base.B2i32(uint32(i1) < uint32(i2)) | base.B2i32(uint32(i3) < uint32(cE))
	*(*int32)(unsafe.Add(a, uint32(as+cF))) = i6 - i7
	cG = base.B2i32(uint32(i4) < uint32(i5)) | base.B2i32(uint32(i6) < uint32(i7))
	cH = 8
	i8 = as + cH
	i9 = au + cH
	ja = at + cH
	jb = i0 - 2
	if jb != 0 {
		as = i8
		at = ja
		au = i9
		i0 = jb
		cE = cG
		goto bC
	}
	if l7&1 == 0 {
		ji = cG
		goto ad
	}
	jc = i8
	jd = ja
	je = i9
	cI = cG
	goto ac
ae:
	jj = l7
	goto af
ah:
	aw = d
	ax = d
	ay = l0
	jo = e & -2
	cJ = jn
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ax)))
	jq = *(*int32)(unsafe.Add(a, uint32(ay)))
	jr = jp - jq
	*(*int32)(unsafe.Add(a, uint32(aw))) = jr - cJ
	cK = 4
	js = *(*int32)(unsafe.Add(a, uint32(ax+cK)))
	jt = *(*int32)(unsafe.Add(a, uint32(ay+cK)))
	ju = js - jt
	jv = base.B2i32(uint32(jp) < uint32(jq)) | base.B2i32(uint32(jr) < uint32(cJ))
	*(*int32)(unsafe.Add(a, uint32(aw+cK))) = ju - jv
	cL = base.B2i32(uint32(js) < uint32(jt)) | base.B2i32(uint32(ju) < uint32(jv))
	cM = 8
	jw = aw + cM
	jx = ay + cM
	jy = ax + cM
	jz = jo - 2
	if jz != 0 {
		aw = jw
		ax = jy
		ay = jx
		jo = jz
		cJ = cL
		goto bD
	}
	if e&1 == 0 {
		jG = cL
		goto aj
	}
	jA = jw
	jB = jy
	jC = jx
	cN = cL
	goto ai
al:
	jU = jT + 65536
	goto am
an:
	cT = l6
	jY = l6
	jZ = jX
	j0 = cS
	j1 = aB
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = 4
	cU = jY + j2
	j3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = j0 + j3<<(uint(C)%32)
	j4 = 1
	j5 = j1 - j4
	j6 = cT + j2
	j7 = int32(uint32(j3) >> (uint(i) % 32))
	j8 = jZ - j4
	if j8 != 0 {
		cT = j6
		jY = cU
		jZ = j8
		j0 = j7
		j1 = j5
		goto bE
	}
	cV = j6
	j9 = cU
	cW = j7
	ka = j5
	goto ao
aq:
	aC = l5
	aD = l5
	aE = d
	ko = c & -2
	c0 = kn
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aD)))
	kq = *(*int32)(unsafe.Add(a, uint32(aE)))
	kr = kp - kq
	*(*int32)(unsafe.Add(a, uint32(aC))) = kr - c0
	c1 = 4
	ks = *(*int32)(unsafe.Add(a, uint32(aD+c1)))
	kt = *(*int32)(unsafe.Add(a, uint32(aE+c1)))
	ku = ks - kt
	kv = base.B2i32(uint32(kp) < uint32(kq)) | base.B2i32(uint32(kr) < uint32(c0))
	*(*int32)(unsafe.Add(a, uint32(aC+c1))) = ku - kv
	kw = base.B2i32(uint32(ks) < uint32(kt)) | base.B2i32(uint32(ku) < uint32(kv))
	c2 = 8
	kx = aC + c2
	ky = aE + c2
	kz = aD + c2
	kA = ko - 2
	if kA != 0 {
		aC = kx
		aD = kz
		aE = ky
		ko = kA
		c0 = kw
		goto bF
	}
	if c&1 == 0 {
		goto as
	}
	kB = kx
	kC = kz
	kD = ky
	kE = kw
	goto ar
at:
	kG = 21845
	c3 = l5
	c4 = l5
	kH = c
	c5 = kF
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c4)))
	aF = 16
	aG = int32(uint32(kI)>>(uint(aF)%32)) * kG
	kJ = 65535
	c6 = kI & kJ * kG
	c7 = aG + c6 + int32(uint32(c6)>>(uint(aF)%32))
	kK = c7<<(uint(aF)%32) | c6&kJ
	kL = c5 - kK
	*(*int32)(unsafe.Add(a, uint32(c3))) = kL
	if uint32(c7) < uint32(aG) {
		goto bH
	}
	kM = aG
bI:
	kN = 4
	kO = kH - 1
	if kO != 0 {
		c3 = c3 + kN
		c4 = c4 + kN
		kH = kO
		c5 = kL - (int32(uint32(c7)>>(uint(aF)%32)) + kM) - base.B2i32(uint32(c5) < uint32(kK))
		goto bG
	}
	goto au
bH:
	kM = aG + 65536
	goto bI
av:
	aH = d
	aI = d
	aJ = l5
	kQ = c & -2
	c8 = kP
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aI)))
	kS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	kT = kR - kS
	*(*int32)(unsafe.Add(a, uint32(aH))) = kT - c8
	c9 = 4
	kU = *(*int32)(unsafe.Add(a, uint32(aI+c9)))
	kV = *(*int32)(unsafe.Add(a, uint32(aJ+c9)))
	kW = kU - kV
	kX = base.B2i32(uint32(kR) < uint32(kS)) | base.B2i32(uint32(kT) < uint32(c8))
	*(*int32)(unsafe.Add(a, uint32(aH+c9))) = kW - kX
	kY = base.B2i32(uint32(kU) < uint32(kV)) | base.B2i32(uint32(kW) < uint32(kX))
	da = 8
	kZ = aH + da
	k0 = aJ + da
	k1 = aI + da
	k2 = kQ - 2
	if k2 != 0 {
		aH = kZ
		aI = k1
		aJ = k0
		kQ = k2
		c8 = kY
		goto bJ
	}
	if c&1 == 0 {
		goto ax
	}
	k3 = kZ
	k4 = k1
	k5 = k0
	k6 = kY
	goto aw
ay:
	aK = l3
	aL = l6
	aM = l3
	k8 = c & -2
	db = k7
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	la = *(*int32)(unsafe.Add(a, uint32(aM)))
	lb = k9 - la
	*(*int32)(unsafe.Add(a, uint32(aK))) = lb - db
	dc = 4
	lc = *(*int32)(unsafe.Add(a, uint32(aL+dc)))
	ld = *(*int32)(unsafe.Add(a, uint32(aM+dc)))
	le = lc - ld
	lf = base.B2i32(uint32(k9) < uint32(la)) | base.B2i32(uint32(lb) < uint32(db))
	*(*int32)(unsafe.Add(a, uint32(aK+dc))) = le - lf
	lg = base.B2i32(uint32(lc) < uint32(ld)) | base.B2i32(uint32(le) < uint32(lf))
	dd = 8
	lh = aK + dd
	li = aM + dd
	lj = aL + dd
	lk = k8 - 2
	if lk != 0 {
		aK = lh
		aL = lj
		aM = li
		k8 = lk
		db = lg
		goto bK
	}
	if c&1 == 0 {
		goto aA
	}
	ll = lh
	lm = lj
	ln = li
	lo = lg
	goto az
aB:
	ls = df - 4
	lt = lq - 8
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = dg | int32(uint32(lu)>>(uint(de)%32))
	lv = lt
	di = lu << (uint(aN) % 32)
	dj = ls
	lw = c - 2
	goto aC
aE:
	aQ = l6
	aR = l6
	aS = l8
	lI = c & -2
	dm = lH
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	lK = *(*int32)(unsafe.Add(a, uint32(aS)))
	lL = lJ - lK
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lL - dm
	dn = 4
	lM = *(*int32)(unsafe.Add(a, uint32(aR+dn)))
	lN = *(*int32)(unsafe.Add(a, uint32(aS+dn)))
	lO = lM - lN
	lP = base.B2i32(uint32(lJ) < uint32(lK)) | base.B2i32(uint32(lL) < uint32(dm))
	*(*int32)(unsafe.Add(a, uint32(aQ+dn))) = lO - lP
	lQ = base.B2i32(uint32(lM) < uint32(lN)) | base.B2i32(uint32(lO) < uint32(lP))
	do = 8
	lR = aQ + do
	lS = aS + do
	lT = aR + do
	lU = lI - 2
	if lU != 0 {
		aQ = lR
		aR = lT
		aS = lS
		lI = lU
		dm = lQ
		goto bL
	}
	if c&1 == 0 {
		goto aG
	}
	lV = lR
	lW = lT
	lX = lS
	lY = lQ
	goto aF
aH:
	me = l6 + 4
	dp = 0
	mf = 9
	mg = c - 1
	dq = me
	dr = md
	mh = dp
	ds = me
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = *(*int32)(unsafe.Add(a, uint32(dq)))
	dt = 16
	mj = int32(uint32(dr) >> (uint(dt) % 32))
	mk = mj * mf
	ml = dr & 65535
	mm = mk + ml*dp + int32(uint32(mf*ml)>>(uint(dt)%32))
	mn = dp * mj
	if uint32(mm) < uint32(mk) {
		goto bN
	}
	mo = mn
bO:
	mp = mh + int32(uint32(mm)>>(uint(dt)%32)) + mo
	mq = (mi - mp) * mc
	*(*int32)(unsafe.Add(a, uint32(ds))) = mq
	mr = 4
	ms = mg - 1
	if ms != 0 {
		mg = ms
		dq = dq + mr
		dr = mq
		mh = base.B2i32(uint32(mi) < uint32(mp))
		ds = ds + mr
		goto bM
	}
	goto aI
bN:
	mo = mn + 65536
	goto bO
aJ:
	aT = l4
	aU = l4
	aV = l6
	mu = c & -2
	du = mt
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aU)))
	mw = *(*int32)(unsafe.Add(a, uint32(aV)))
	mx = mv - mw
	*(*int32)(unsafe.Add(a, uint32(aT))) = mx - du
	dv = 4
	my = *(*int32)(unsafe.Add(a, uint32(aU+dv)))
	mz = *(*int32)(unsafe.Add(a, uint32(aV+dv)))
	mA = my - mz
	mB = base.B2i32(uint32(mv) < uint32(mw)) | base.B2i32(uint32(mx) < uint32(du))
	*(*int32)(unsafe.Add(a, uint32(aT+dv))) = mA - mB
	mC = base.B2i32(uint32(my) < uint32(mz)) | base.B2i32(uint32(mA) < uint32(mB))
	dw = 8
	mD = aT + dw
	mE = aV + dw
	mF = aU + dw
	mG = mu - 2
	if mG != 0 {
		aT = mD
		aU = mF
		aV = mE
		mu = mG
		du = mC
		goto bP
	}
	if c&1 == 0 {
		goto aL
	}
	mH = mD
	mI = mF
	mJ = mE
	mK = mC
	goto aK
aM:
	mM = 4369
	dx = l3
	dy = l3
	mN = c
	dz = mL
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = *(*int32)(unsafe.Add(a, uint32(dy)))
	aW = 16
	aX = int32(uint32(mO)>>(uint(aW)%32)) * mM
	mP = 65535
	dA = mO & mP * mM
	dB = aX + dA + int32(uint32(dA)>>(uint(aW)%32))
	mQ = dB<<(uint(aW)%32) | dA&mP
	mR = dz - mQ
	*(*int32)(unsafe.Add(a, uint32(dx))) = mR
	if uint32(dB) < uint32(aX) {
		goto bR
	}
	mS = aX
bS:
	mT = 4
	mU = mN - 1
	if mU != 0 {
		dx = dx + mT
		dy = dy + mT
		mN = mU
		dz = mR - (int32(uint32(dB)>>(uint(aW)%32)) + mS) - base.B2i32(uint32(dz) < uint32(mQ))
		goto bQ
	}
	goto aN
bR:
	mS = aX + 65536
	goto bS
aO:
	aY = l3
	aZ = l3
	a0 = l6
	mW = c & -2
	mX = mV
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = *(*int32)(unsafe.Add(a, uint32(a0)))
	qv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dC = mY + qv
	mZ = mX + dC
	*(*int32)(unsafe.Add(a, uint32(aY))) = mZ
	dD = 4
	m0 = *(*int32)(unsafe.Add(a, uint32(a0+dD)))
	qw = *(*int32)(unsafe.Add(a, uint32(aZ+dD)))
	dE = m0 + qw
	m1 = dE + (base.B2i32(uint32(dC) < uint32(mY)) | base.B2i32(uint32(mZ) < uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aY+dD))) = m1
	m2 = base.B2i32(uint32(dE) < uint32(m0)) | base.B2i32(uint32(m1) < uint32(dE))
	dF = 8
	m3 = aY + dF
	m4 = a0 + dF
	m5 = aZ + dF
	m6 = mW - 2
	if m6 != 0 {
		aY = m3
		aZ = m5
		a0 = m4
		mW = m6
		mX = m2
		goto bT
	}
	if c&1 == 0 {
		goto aQ
	}
	m7 = m3
	m8 = m5
	m9 = m4
	na = m2
	goto aP
aR:
	dH = l3
	nc = l3
	nd = nb
	ne = dG
	nf = a1
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ng = 4
	dI = nc + ng
	nh = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = ne + nh<<(uint(D)%32)
	ni = 1
	nj = nf - ni
	nk = dH + ng
	nl = int32(uint32(nh) >> (uint(j) % 32))
	nm = nd - ni
	if nm != 0 {
		dH = nk
		nc = dI
		nd = nm
		ne = nl
		nf = nj
		goto bU
	}
	dJ = nk
	nn = dI
	dK = nl
	no = nj
	goto aS
aU:
	a2 = l6
	a3 = l6
	a4 = l3
	nC = c & -2
	dO = nB
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = *(*int32)(unsafe.Add(a, uint32(a3)))
	nE = *(*int32)(unsafe.Add(a, uint32(a4)))
	nF = nD - nE
	*(*int32)(unsafe.Add(a, uint32(a2))) = nF - dO
	dP = 4
	nG = *(*int32)(unsafe.Add(a, uint32(a3+dP)))
	nH = *(*int32)(unsafe.Add(a, uint32(a4+dP)))
	nI = nG - nH
	nJ = base.B2i32(uint32(nD) < uint32(nE)) | base.B2i32(uint32(nF) < uint32(dO))
	*(*int32)(unsafe.Add(a, uint32(a2+dP))) = nI - nJ
	nK = base.B2i32(uint32(nG) < uint32(nH)) | base.B2i32(uint32(nI) < uint32(nJ))
	dQ = 8
	nL = a2 + dQ
	nM = a4 + dQ
	nN = a3 + dQ
	nO = nC - 2
	if nO != 0 {
		a2 = nL
		a3 = nN
		a4 = nM
		nC = nO
		dO = nK
		goto bV
	}
	if c&1 == 0 {
		goto aW
	}
	nP = nL
	nQ = nN
	nR = nM
	nS = nK
	goto aV
aX:
	a6 = a5
	a7 = a5
	a8 = l3
	nV = c & -2
	nW = nU
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(a8)))
	qC = *(*int32)(unsafe.Add(a, uint32(a7)))
	dS = nX + qC
	nY = nW + dS
	*(*int32)(unsafe.Add(a, uint32(a6))) = nY
	dT = 4
	nZ = *(*int32)(unsafe.Add(a, uint32(a8+dT)))
	qD = *(*int32)(unsafe.Add(a, uint32(a7+dT)))
	dU = nZ + qD
	n0 = dU + (base.B2i32(uint32(dS) < uint32(nX)) | base.B2i32(uint32(nY) < uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(a6+dT))) = n0
	dV = base.B2i32(uint32(dU) < uint32(nZ)) | base.B2i32(uint32(n0) < uint32(dU))
	dW = 8
	n1 = a6 + dW
	n2 = a8 + dW
	n3 = a7 + dW
	n4 = nV - 2
	if n4 != 0 {
		a6 = n1
		a7 = n3
		a8 = n2
		nV = n4
		nW = dV
		goto bW
	}
	if c&1 == 0 {
		ob = dV
		goto aZ
	}
	n5 = n1
	n6 = n3
	n7 = n2
	n8 = dV
	goto aY
a0:
	a9 = l1*12 + l0 + 8
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = *(*int32)(unsafe.Add(a, uint32(a9)))
	oe = qF + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = oe
	if oe == 0 {
		a9 = a9 + 4
		goto bX
	}
	goto a1
a2:
	bb = ba
	bc = ba
	bd = l4
	og = l1 & -2
	oh = of
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bd)))
	qG = *(*int32)(unsafe.Add(a, uint32(bc)))
	dY = oi + qG
	oj = oh + dY
	*(*int32)(unsafe.Add(a, uint32(bb))) = oj
	dZ = 4
	ok = *(*int32)(unsafe.Add(a, uint32(bd+dZ)))
	qH = *(*int32)(unsafe.Add(a, uint32(bc+dZ)))
	d0 = ok + qH
	ol = d0 + (base.B2i32(uint32(dY) < uint32(oi)) | base.B2i32(uint32(oj) < uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(bb+dZ))) = ol
	d1 = base.B2i32(uint32(d0) < uint32(ok)) | base.B2i32(uint32(ol) < uint32(d0))
	d2 = 8
	om = bb + d2
	on = bd + d2
	oo = bc + d2
	op = og - 2
	if op != 0 {
		bb = om
		bc = oo
		bd = on
		og = op
		oh = d1
		goto bY
	}
	if l1&1 == 0 {
		d4 = d1
		goto a4
	}
	oq = om
	or = oo
	os = on
	ot = d1
	goto a3
a5:
	bf = l1<<2 + l4 + 4
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bf)))
	oy = qM + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oy
	if oy == 0 {
		bf = bf + 4
		goto bZ
	}
	goto a6
a7:
	bg = oz
	bh = be
	bi = l5
	oB = l1 & -2
	oC = oA
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bi)))
	qN = *(*int32)(unsafe.Add(a, uint32(bh)))
	d5 = oD + qN
	oE = oC + d5
	*(*int32)(unsafe.Add(a, uint32(bg))) = oE
	d6 = 4
	oF = *(*int32)(unsafe.Add(a, uint32(bi+d6)))
	qO = *(*int32)(unsafe.Add(a, uint32(bh+d6)))
	d7 = oF + qO
	oG = d7 + (base.B2i32(uint32(d5) < uint32(oD)) | base.B2i32(uint32(oE) < uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bg+d6))) = oG
	d8 = base.B2i32(uint32(d7) < uint32(oF)) | base.B2i32(uint32(oG) < uint32(d7))
	d9 = 8
	oH = bg + d9
	oI = bi + d9
	oJ = bh + d9
	oK = oB - 2
	if oK != 0 {
		bg = oH
		bh = oJ
		bi = oI
		oB = oK
		oC = d8
		goto b0
	}
	if l1&1 == 0 {
		eb = d8
		goto a9
	}
	oL = oH
	oM = oJ
	oN = oI
	oO = d8
	goto a8
ba:
	bj = E + 4
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bj)))
	oW = qT + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oW
	if oW == 0 {
		bj = bj + 4
		goto b1
	}
	goto bb
bc:
	bk = oX
	bl = E
	bm = l6
	oZ = l1 & -2
	o0 = oY
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	qU = *(*int32)(unsafe.Add(a, uint32(bl)))
	ec = o1 + qU
	o2 = o0 + ec
	*(*int32)(unsafe.Add(a, uint32(bk))) = o2
	ed = 4
	o3 = *(*int32)(unsafe.Add(a, uint32(bm+ed)))
	qV = *(*int32)(unsafe.Add(a, uint32(bl+ed)))
	ee = o3 + qV
	o4 = ee + (base.B2i32(uint32(ec) < uint32(o1)) | base.B2i32(uint32(o2) < uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bk+ed))) = o4
	ef = base.B2i32(uint32(ee) < uint32(o3)) | base.B2i32(uint32(o4) < uint32(ee))
	eg = 8
	o5 = bk + eg
	o6 = bm + eg
	o7 = bl + eg
	o8 = oZ - 2
	if o8 != 0 {
		bk = o5
		bl = o7
		bm = o6
		oZ = o8
		o0 = ef
		goto b2
	}
	if l1&1 == 0 {
		ei = ef
		goto be
	}
	o9 = o5
	pa = o7
	pb = o6
	pc = ef
	goto bd
bf:
	bn = l1<<2 + l6 + 4
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ph = q0 + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ph
	if ph == 0 {
		bn = bn + 4
		goto b3
	}
	goto bg
bh:
	ej = l0 + l1*28
	pi = 0
	if bo != 1 {
		goto b4
	}
	pt = f
	pu = f
	pv = x
	pw = pi
b5:
	px = *(*int32)(unsafe.Add(a, uint32(pv)))
	q3 = *(*int32)(unsafe.Add(a, uint32(pu)))
	ep = px + q3
	py = ep + pw
	*(*int32)(unsafe.Add(a, uint32(pt))) = py
	pz = base.B2i32(uint32(ep) < uint32(px)) | base.B2i32(uint32(py) < uint32(ep))
b6:
	pA = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	pB = pz + pA
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = pB
	if uint32(pA) <= uint32(pB) {
		goto c
	}
	bs = ej + 8
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	pC = q4 + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pC
	if pC == 0 {
		bs = bs + 4
		goto b7
	}
	goto c
b4:
	bp = f
	bq = f
	br = x
	pj = bo & -2
	pk = pi
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int32)(unsafe.Add(a, uint32(br)))
	q1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	ek = pl + q1
	pm = pk + ek
	*(*int32)(unsafe.Add(a, uint32(bp))) = pm
	el = 4
	pn = *(*int32)(unsafe.Add(a, uint32(br+el)))
	q2 = *(*int32)(unsafe.Add(a, uint32(bq+el)))
	em = pn + q2
	po = em + (base.B2i32(uint32(ek) < uint32(pl)) | base.B2i32(uint32(pm) < uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bp+el))) = po
	en = base.B2i32(uint32(em) < uint32(pn)) | base.B2i32(uint32(po) < uint32(em))
	eo = 8
	pp = bp + eo
	pq = br + eo
	pr = bq + eo
	ps = pj - 2
	if ps != 0 {
		bp = pp
		bq = pr
		br = pq
		pj = ps
		pk = en
		goto b8
	}
	if bo&1 == 0 {
		pz = en
		goto b6
	}
	pt = pp
	pu = pr
	pv = pq
	pw = en
	goto b5
bi:
	bt = f
	bu = f
	bv = x
	pE = l7 & -2
	pF = pD
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bv)))
	q5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	eq = pG + q5
	pH = pF + eq
	*(*int32)(unsafe.Add(a, uint32(bt))) = pH
	er = 4
	pI = *(*int32)(unsafe.Add(a, uint32(bv+er)))
	q6 = *(*int32)(unsafe.Add(a, uint32(bu+er)))
	es = pI + q6
	pJ = es + (base.B2i32(uint32(eq) < uint32(pG)) | base.B2i32(uint32(pH) < uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bt+er))) = pJ
	pK = base.B2i32(uint32(es) < uint32(pI)) | base.B2i32(uint32(pJ) < uint32(es))
	et = 8
	pL = bt + et
	pM = bv + et
	pN = bu + et
	pO = pE - 2
	if pO != 0 {
		bt = pL
		bu = pN
		bv = pM
		pE = pO
		pF = pK
		goto b9
	}
	if l7&1 == 0 {
		goto c
	}
	pP = pL
	pQ = pN
	pR = pM
	pS = pK
	goto bj
}
func Fn21998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bW, c, bX, s, aU, bY, aV, Z, aW, bZ, aX, aY, G, H, aa int32
	var I, i, aZ, J, ab, b0, b1, b2, ac, K, b3, a0, d, b4, ad, b5 int32
	var b6, b7, L, b8, b9, ca, cb, cc, cd, ce, cf, N, cg, ch, ci, cj int32
	var ck, cl, cm, cn, O, co, cp, cq, cr, cs, ct, cu, cv, cw, B, cx int32
	var cy, a1, a2, cz, a3, a4, f, cA, cB, cC, a5, cD, cE, cF, cG, cH int32
	var cI, t, a6, a7, cJ, ae, a8, g, a9, ba, cK, e, cL, cM, af, P int32
	var cN, bb, bc, cO, C, cP, Q, j, ag, R, bd, be, bf, bg, bh, cQ int32
	var D, cR, cS, bi, bj, S, E, ah, ai, aj, cT, bk, bl, ak, bm, bn int32
	var bo, bp, bq, br, bs, u, k, l, n, v, al, bt, am, an, ao, T int32
	var bu, ap, aq, cU, w, bv, cV, bw, ar, as, x, bx, by, bz, cW, bA int32
	var y, F, z, o, p, at, q, bB, cX, bC, h, U, bD, au, bE, bF int32
	var av, aw, ax, V, bG, ay, az, bH, aA, bI, bJ, aB, aC, aD, W, bK int32
	var aE, aF, bL, aG, bM, bN, aH, aI, aJ, X, bO, aK, aL, bP, aM, bQ int32
	var bR, aN, aO, aP, Y, bS, aQ, aR, bT, aS, cY, cZ, c0, c1, aT, c2 int32
	var c3, bU, bV, r int32
	_, _, _, _, _ = cb, cj, cr, cE, cT
	A = 0
	bW = m.G0
	c = bW - 80
	m.G0 = c
	bX = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A < bX {
		r = A
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto u
	}
	aU = l2
v:
	if aU != 0 {
		r = A
		goto c
	}
	if l3 == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aW = 0
	if base.B2i32(Z == aW)|base.B2i32(Z <= aW) != 0 {
		r = A
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto x
	}
	aX = 8761002
y:
	aY = Z
	G = aX
z:
	H = l0 + 16
	aa = 0
	I = l2 & base.B2i32(s != aa)
	i = aa
	aZ = aa
	J = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 != 0 {
		goto B
	}
	K = aZ
C:
	if K != 0 {
		goto D
	}
	d = 0
E:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(ad)
	b6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ad < b6 {
		goto F
	}
	L = c + 72
	*(*int32)(unsafe.Add(a, uint32(L))) = G
	if G == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	b8 = Fn26286(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b8
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	cb = Fn21878(m, c, b9, ca, l5)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if I == 0 {
		goto f
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cd == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ce = Fn21877(m, c, 95, l5)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	N = c - -64
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if s == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	cg = Fn26286(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cg
J:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	cj = Fn21878(m, ce, ch, ci, l5)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
f:
	if d == 0 {
		goto g
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cl == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cm = Fn21877(m, c, 95, l5)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	O = c + 56
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	if d == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	co = Fn26286(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = co
L:
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	cr = Fn21878(m, cm, cp, cq, l5)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
g:
	ct = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ct {
		aT = J
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	B = Fn22786(m, cv, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cy {
		goto i
	}
	a1 = 95
	m.StepsLeft = b - 1
	a2 = Fn26278(m, B, a1)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cz == a1 {
		goto M
	}
	a3 = 0
N:
	if a3 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	f = Fn21882(m, 56)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if f != 0 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cG {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
j:
	m.StepsLeft = b - 1
	Fn23378(m, l4, f, l5)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cI {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = 95
	m.StepsLeft = b - 1
	a7 = Fn26278(m, t, a6)
	a = m.M
	b = m.StepsLeft
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cJ == a6 {
		goto Q
	}
	ae = 0
R:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a8)
	g = ae + 1
	a9 = 95
	m.StepsLeft = b - 1
	ba = Fn26278(m, g, a9)
	a = m.M
	b = m.StepsLeft
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cK == a9 {
		goto S
	}
	e = a8
T:
	if e == 0 {
		goto U
	}
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cM)
	af = e - g
V:
	P = 0
	if af != 4 {
		goto W
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(uint32((cN&223-65)&255) < 26) == 0 {
		goto X
	}
	if e == 0 {
		goto Y
	}
	bb = 95
	m.StepsLeft = b - 1
	bc = Fn26278(m, e, bb)
	a = m.M
	b = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cO == bb {
		goto Z
	}
	C = 0
aa:
	if C == 0 {
		goto ab
	}
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cP)
	Q = e
	j = C
	ag = C - e
	R = g
ac:
	if ag&-2 == 2 {
		goto ad
	}
	S = Q
	E = ag
	ah = R
	ai = P
	aj = j
k:
	cT = base.B2i32(3 < uint32(E))
	if 3 < uint32(E) {
		goto ae
	}
	bk = S
af:
	if 3 < uint32(E) {
		goto ag
	}
	bl = 0
ah:
	u = bl
	k = t
	l = ah
	n = ai
	v = bk
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if base.B2i32(al == 0)|base.B2i32(al != bt) != 0 {
		ap = al
		aq = bt
		goto l
	}
	am = k + 1
	an = 8761003
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if T == 0 {
		ap = T
		aq = ao
		goto l
	}
	bu = 1
	if T == ao {
		am = am + bu
		an = an + bu
		goto ai
	}
	ap = T
	aq = ao
l:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto aj
	}
	ar = w
ak:
	if ap-aq != 0 {
		goto al
	}
	as = cU
am:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto an
	}
	bx = x
ao:
	if n == 0 {
		y = w
		F = u
		z = x
		o = ar
		p = as
		at = v
		q = bx
		goto m
	}
	if x != 0 {
		goto ap
	}
	by = n
aq:
	if I != 0 {
		goto ar
	}
	bz = x
as:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cW != 0 {
		goto at
	}
	bA = bz
au:
	y = w
	F = u
	z = x
	o = ar
	p = as
	at = v
	q = bA
m:
	if F != 0 {
		goto av
	}
	h = 0
aw:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p|U != 0 {
		goto ax
	}
ay:
	if y|o != 0 {
		goto az
	}
aA:
	if z|q != 0 {
		goto aB
	}
aC:
	if d|h != 0 {
		goto aD
	}
	bT = 1
aE:
	if at != 0 {
		goto b
	}
	if bT != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	aS = 1
	if d == 0 {
		aT = aS
		goto e
	}
	if h == 0 {
		goto n
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cY == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn23380(m, H, h, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21834(m, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	r = aS
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return r
u:
	aU = 0
	goto v
w:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto aF
	}
	aV = 8761002
aG:
	aY = 1
	G = aV
	goto z
aF:
	aV = bY
	goto aG
x:
	aX = bZ
	goto y
aH:
	r = bU
	goto c
B:
	ab = 0
	if i < ab {
		ac = ab
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if b0 <= i {
		ac = ab
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+i<<2)))
	ac = b2
o:
	K = ac
	goto C
D:
	m.StepsLeft = b - 1
	b3 = Fn26286(m, K)
	a = m.M
	b = m.StepsLeft
	if 4 <= uint32(b3) {
		goto aI
	}
	a0 = 0
aJ:
	d = a0
	goto E
aI:
	a0 = K
	goto aJ
F:
	m.StepsLeft = b - 1
	Fn21834(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 == 0 {
		r = J
		goto c
	}
a:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	goto L
h:
	m.StepsLeft = b - 1
	Fn21834(m, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bU = 0
	bV = i + 1
	if aY != bV {
		i = bV
		aZ = d
		J = bU
		goto A
	}
	goto aH
e:
	m.StepsLeft = b - 1
	Fn21834(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	r = aT
	goto c
p:
	bs = 0
	u = bs
	k = bp
	l = bq
	n = br
	v = bs
	goto d
i:
	ak = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto aK
	}
	bo = bn
aL:
	y = bm
	F = J
	z = bn
	o = bm
	p = ak
	at = ak
	q = bo
	goto m
M:
	a3 = a2
	goto N
O:
	a4 = 0
	bp = B
	bq = a4
	br = a4
	goto p
P:
	m.StepsLeft = b - 1
	cB = Fn26286(m, B)
	a = m.M
	b = m.StepsLeft
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 9
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a5
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(a5)
	m.StepsLeft = b - 1
	cE = Fn21878(m, f, B, cB, l5)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto j
Q:
	ae = a7
	goto R
S:
	e = ba
	goto T
U:
	m.StepsLeft = b - 1
	cL = Fn26286(m, g)
	a = m.M
	b = m.StepsLeft
	af = cL
	goto V
ad:
	if j == 0 {
		goto aM
	}
	bg = 95
	m.StepsLeft = b - 1
	bh = Fn26278(m, j, bg)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cQ == bg {
		goto aN
	}
	D = 0
aO:
	if D == 0 {
		goto aP
	}
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cS)
	bi = D
	bj = D - j
aQ:
	S = j
	E = bj
	ah = R
	ai = Q
	aj = bi
	goto k
ab:
	bd = 0
	m.StepsLeft = b - 1
	be = Fn26286(m, e)
	a = m.M
	b = m.StepsLeft
	if be&-2 != 2 {
		S = e
		E = be
		ah = g
		ai = P
		aj = bd
		goto k
	}
	u = 0
	k = t
	l = g
	n = e
	v = bd
	goto d
W:
	Q = g
	j = e
	ag = af
	R = 0
	goto ac
X:
	u = g
	k = t
	l = 0
	n = P
	v = e
	goto d
Y:
	bp = t
	bq = g
	br = P
	goto p
Z:
	C = bc
	goto aa
aM:
	bf = 0
	u = bf
	k = t
	l = R
	n = Q
	v = bf
	goto d
aN:
	D = bh
	goto aO
aP:
	m.StepsLeft = b - 1
	cR = Fn26286(m, j)
	a = m.M
	b = m.StepsLeft
	bi = 0
	bj = cR
	goto aQ
ae:
	bk = aj
	goto af
ag:
	bl = S
	goto ah
aK:
	bo = ak
	goto aL
aj:
	if w != 0 {
		goto aR
	}
	bv = l
aS:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cV != 0 {
		goto aT
	}
	bw = w
aU:
	ar = bw
	goto ak
aR:
	bv = w
	goto aS
aT:
	bw = bv
	goto aU
al:
	as = k
	goto am
an:
	bx = 0
	goto ao
ap:
	by = x
	goto aq
ar:
	bz = 0
	goto as
at:
	bA = by
	goto au
av:
	if d != 0 {
		goto aV
	}
	bB = F
aW:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cX != 0 {
		goto aX
	}
	bC = 0
aY:
	h = bC
	goto aw
aV:
	bB = d
	goto aW
aX:
	bC = bB
	goto aY
ax:
	bD = 0
	if base.B2i32(p == bD)^base.B2i32(U == bD) != 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(au == 0)|base.B2i32(au != bE) != 0 {
		ay = au
		az = bE
		goto q
	}
	bF = 1
	av = U + bF
	aw = p + bF
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if V == 0 {
		ay = V
		az = ax
		goto q
	}
	bG = 1
	if V == ax {
		av = av + bG
		aw = aw + bG
		goto aZ
	}
	ay = V
	az = ax
q:
	if ay-az != 0 {
		goto b
	}
	goto ay
az:
	bH = 0
	if base.B2i32(o == bH)^base.B2i32(y == bH) != 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(aA == 0)|base.B2i32(aA != bI) != 0 {
		aE = aA
		aF = bI
		goto r
	}
	bJ = 1
	aB = y + bJ
	aC = o + bJ
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if W == 0 {
		aE = W
		aF = aD
		goto r
	}
	bK = 1
	if W == aD {
		aB = aB + bK
		aC = aC + bK
		goto a0
	}
	aE = W
	aF = aD
r:
	if aE-aF != 0 {
		goto b
	}
	goto aA
aB:
	bL = 0
	if base.B2i32(z == bL)^base.B2i32(q == bL) != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(aG == 0)|base.B2i32(aG != bM) != 0 {
		aK = aG
		aL = bM
		goto s
	}
	bN = 1
	aH = z + bN
	aI = q + bN
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if X == 0 {
		aK = X
		aL = aJ
		goto s
	}
	bO = 1
	if X == aJ {
		aH = aH + bO
		aI = aI + bO
		goto a1
	}
	aK = X
	aL = aJ
s:
	if aK-aL != 0 {
		goto b
	}
	goto aC
aD:
	bP = 0
	if base.B2i32(d == bP)^base.B2i32(h == bP) != 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(aM == 0)|base.B2i32(aM != bQ) != 0 {
		aQ = aM
		aR = bQ
		goto t
	}
	bR = 1
	aN = d + bR
	aO = h + bR
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if Y == 0 {
		aQ = Y
		aR = aP
		goto t
	}
	bS = 1
	if Y == aP {
		aN = aN + bS
		aO = aO + bS
		goto a2
	}
	aQ = Y
	aR = aP
t:
	bT = base.B2i32(aQ-aR == 0)
	goto aE
n:
	m.StepsLeft = b - 1
	Fn23383(m, H, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aT = aS
	goto e
}
func Fn22141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, R, S, an, ao, C, ap, aq, ar, as, T, at, au, U, av, g int32
	var j, bq, br, bs, bt, bu, bv, bw, D, aw, k, bx, by, bz, bA, ax int32
	var E, ay, F, h, G, H, d, s, l, az, aA, bB, bC, aB, aC, t int32
	var aD, u, bD, bE, I, bF, aE, bG, aF, aG, V, aH, aI, bH, W, aJ int32
	var aK, bI, aL, bJ, aM, bK, aN, aO, aP, aQ, n, c, aR, X, bL, bM int32
	var bN, J, v, aS, bO, bP, aT, bQ, o, aU, aV, w, bR, bS, K, bT int32
	var aW, bU, aX, aY, Y, aZ, a0, bV, Z, a1, a2, bW, a3, bX, a4, bY int32
	var a5, a6, aa, bZ, ab, ac, x, b0, a7, i, ad, b1, b2, b3, b4, ae int32
	var p, y, a8, b5, b6, b7, b8, z, a9, b9, ca, cb, ba, L, af, ag int32
	var e, N, A, bb, cc, cd, bc, ce, q, bd, be, B, cf, cg, O, ch int32
	var bf, ci, bg, bh, ah, bi, bj, cj, ai, bk, bl, ck, bm, cl, bn, cm int32
	var aj, cn, P, Q, r, co, f, bo, cp, cq, cr, cs, ak, bp, ct, al int32
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if l2 != 0 {
		F = l1
		h = l2
		goto j
	}
	R = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = R + 2
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1+R))))
	if an == 0 {
		goto t
	}
	if uint32(an) < uint32(am) {
		R = S
		goto s
	}
t:
	ao = l1 + S
	C = ao - 2
	ap = 0
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aq == ap {
		au = C
		goto u
	}
	ar = C
	as = aq
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		goto w
	}
	T = ar + 2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if at != ap {
		ar = T
		as = at
		goto v
	}
	au = T
u:
	U = au
x:
	if S == 2 {
		F = l1
		h = U
		goto j
	}
	av = ao - 4
	g = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if g&-1024 == 55296 {
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(g) <= 65535 {
		goto z
	}
	if uint32(g) <= 1114111 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = bw - 1
c:
	aw = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(bq+D<<(uint(aw)%32)))))
	if k&aw == 0 {
		goto B
	}
	if base.B2i32(l3 == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(k) < uint32(bx) {
		goto k
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(by) <= uint32(k) {
		goto k
	}
	E = base.B2i32(uint32(k&6) < 3)
d:
	if E != 0 {
		goto D
	}
	ay = av
E:
	F = ay
	h = U
j:
	G = F
	H = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == H {
		al = H
		goto l
	}
	d = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(am) <= uint32(s) {
		goto H
	}
I:
	n = d + 2
e:
	if h != n {
		d = n
		goto G
	}
	al = n
l:
	m.StepsLeft = b
	return al
w:
	U = 0
	goto x
y:
	E = 1
	goto d
z:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+int32(uint32(g)>>5)&134217726))))
	D = bs + g&63
	goto c
A:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if !(bt <= g) {
		m.StepsLeft = b - 1
		bv = Fn22740(m, j, g)
		a = m.M
		b = m.StepsLeft
		D = bv
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = bu - 2
	goto c
B:
	E = 0
	goto d
C:
	ax = 1
J:
	E = ax
	goto d
k:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+k&65534))))
	ax = base.B2i32(uint32(bA) < 512)
	goto J
D:
	ay = C
	goto E
f:
	al = y
	goto l
K:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto f
L:
	X = 1
	if G == d {
		goto M
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(c) < uint32(bL) {
		ae = X
		goto g
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(bM) <= uint32(c) {
		goto N
	}
O:
	J = d - 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if v&63488 != 55296 {
		goto P
	}
	if G != J {
		goto Q
	}
	aT = 0
R:
	if aT == 0 {
		goto S
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aU = d - 4
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if aV&64512 != 55296 {
		aa = o
		goto m
	}
	w = v + aV<<10 - 56613888
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bR <= w {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if bT != 0 {
		goto U
	}
	aW = 2040
V:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(K+w>>14<<1+aW))))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(K+int32(uint32(w)>>8)&62+bU<<1))))
	aY = aX & 65535
	Y = int32(uint32(w) >> 4)
	aZ = Y & 31
	if 0 <= aX {
		goto W
	}
	Z = 1
	a1 = 2
	a2 = K + aY&32767<<(uint(Z)%32) + Y&24<<(uint(Z)%32) + int32(uint32(aZ)>>(uint(a1)%32))&6
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	a3 = Y & 7 << (uint(Z) % 32)
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(a2+a3)+2)))
	a4 = bW<<(uint(a3+a1)%32)&196608 | bX
X:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a5 = bY
	a6 = a4 + w&15
Y:
	ab = a5
	ac = a6
	x = aU
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a7 = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b0+ac<<(uint(a7)%32)))))
	if i&a7 == 0 {
		p = i
		y = x
		goto a
	}
	if l3 == 0 {
		goto b
	}
	ad = i & 65535
	if ad == 1 {
		goto b
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(b1) <= uint32(ad) {
		goto Z
	}
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3+i&65534))))
	if uint32(b4) < 512 {
		goto b
	}
	p = i
	y = x
a:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(c) < uint32(a8) {
		goto o
	}
	if 64512 <= uint32(c) {
		goto ab
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(b5) <= uint32(c) {
		L = 0
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+(b7+(c-a8))&-2+1))))
	z = b8
ac:
	if l3 == 0 {
		L = z
		goto h
	}
	a9 = int32(uint32(z) >> 8)
	if a9 == 0 {
		L = z
		goto h
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(b9) < uint32(p&65535) {
		goto ad
	}
	ba = 0
ae:
	if uint32(a9) < uint32(ba&255) {
		goto o
	}
	L = z
h:
	af = L
	ag = c
	e = aR
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= 65025 {
		goto af
	}
ag:
	if e == h {
		goto ah
	}
	N = e + 2
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if A&63488 != 55296 {
		goto ai
	}
	bc = 0
	if base.B2i32(A&1024 == bc)&base.B2i32(h != N) == bc {
		goto aj
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if bd&64512 != 56320 {
		aj = q
		goto q
	}
	be = e + 4
	B = A<<10 + bd - 56613888
	cf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cf <= B {
		goto ak
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(q)+22)))
	if ch != 0 {
		goto al
	}
	bf = 2040
am:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(O+B>>14<<1+bf))))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(O+int32(uint32(B)>>8)&62+ci<<1))))
	bh = bg & 65535
	ah = int32(uint32(B) >> 4)
	bi = ah & 31
	if 0 <= bg {
		goto an
	}
	ai = 1
	bk = 2
	bl = O + bh&32767<<(uint(ai)%32) + ah&24<<(uint(ai)%32) + int32(uint32(bi)>>(uint(bk)%32))&6
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	bm = ah & 7 << (uint(ai) % 32)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(bl+bm)+2)))
	bn = ck<<(uint(bm+bk)%32)&196608 | cl
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = cm
	Q = bn + B&15
	r = be
i:
	co = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(co+Q<<1))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(bo) <= uint32(f) {
		goto ap
	}
aq:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(f) < uint32(ct) {
		G = e
		H = r
		goto F
	}
o:
	goto K
r:
	goto L
ar:
	t = d + 2
	if s&64512 != 55296 {
		c = aB
		aR = t
		goto r
	}
	if h == t {
		n = t
		goto e
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aD&64512 != 56320 {
		n = t
		goto e
	}
	u = s<<10 + aD - 56613888
	bD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bD <= u {
		goto as
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	if bF != 0 {
		goto at
	}
	aE = 2040
au:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(I+u>>14<<1+aE))))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(I+int32(uint32(u)>>8)&62+bG<<1))))
	aG = aF & 65535
	V = int32(uint32(u) >> 4)
	aH = V & 31
	if 0 <= aF {
		goto av
	}
	W = 1
	aJ = 2
	aK = I + aG&32767<<(uint(W)%32) + V&24<<(uint(W)%32) + int32(uint32(aH)>>(uint(aJ)%32))&6
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = V & 7 << (uint(W) % 32)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aK+aL)+2)))
	aM = bI<<(uint(aL+aJ)%32)&196608 | bJ
aw:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	aN = aM + u&15
	aO = bK
ax:
	aP = d + 4
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(az+aN<<1))))
	if uint32(aO&65535) <= uint32(aQ) {
		c = aQ
		aR = aP
		goto r
	}
	n = aP
	goto e
H:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB+int32(uint32(s)>>5)&2046))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az+s&63<<(uint(aA)%32)+bC<<(uint(aA)%32)))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(aC) <= uint32(aB) {
		goto ar
	}
	goto I
as:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = bE - 2
	aO = aC
	goto ax
at:
	aE = 128
	goto au
av:
	aI = 1
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(I+aH<<(uint(aI)%32)+aG<<(uint(aI)%32)))))
	aM = bH
	goto aw
M:
	p = X
	y = G
	goto a
g:
	p = ae
	y = d
	goto a
N:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(c) < uint32(bN) {
		ae = X
		goto g
	}
	goto O
P:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO+int32(uint32(v)>>5)&2046))))
	ab = aS
	ac = bP + v&63
	x = J
	goto n
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = aa
	ac = bZ - 1
	x = J
	goto n
Q:
	aT = v & 1024
	goto R
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = bQ
	goto m
T:
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = o
	a6 = bS - 2
	goto Y
U:
	aW = 128
	goto V
W:
	a0 = 1
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(K+aZ<<(uint(a0)%32)+aY<<(uint(a0)%32)))))
	a4 = bV
	goto X
b:
	ae = 1
	goto g
ay:
	if 2 < uint32(i&6) {
		p = i
		y = x
		goto a
	}
	goto b
Z:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(ad) < uint32(b2) {
		goto ay
	}
	goto aa
ab:
	z = int32(uint32(c)>>1) & 255 * 257
	goto ac
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+p&65534)+1)))
	ba = cb
	goto ae
af:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto ag
ah:
	m.StepsLeft = b
	return e
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(bb)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc+int32(uint32(A)>>5)&2046))))
	P = bb
	Q = cd + A&63
	r = N
	goto i
q:
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	P = aj
	Q = cn - 1
	r = N
	goto i
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = ce
	goto q
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	P = q
	Q = cg - 2
	r = be
	goto i
al:
	bf = 128
	goto am
an:
	bj = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(O+bi<<(uint(bj)%32)+bh<<(uint(bj)%32)))))
	bn = cj
	goto ao
ap:
	if 64512 <= uint32(f) {
		goto az
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(cp) <= uint32(f) {
		af = 0
		ag = f
		e = r
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cq+(cr+(f-bo))&-2+1))))
	ak = cs
aA:
	bp = int32(uint32(ak) >> 8)
	if base.B2i32(uint32(af&255) <= uint32(bp))|base.B2i32(bp == 0) != 0 {
		af = ak
		ag = f
		e = r
		goto p
	}
	goto aq
az:
	ak = int32(uint32(f)>>1) & 255 * 257
	goto aA
}
func Fn22334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aG, f, aH, aI, aJ, aK, aL, aM, aN, aO, aP, W, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, g, aY, X, aZ, E, a0, a1, a2, Y, a3, a4 int32
	var a5, a6, a7, Z, d, aa, ab, ac, a8, a9, ba, bb, bc, bd, ad, be int32
	var l, ae, F, bf, bg, bh, s, bi, bj, n, bk, bl, o, bm, af, ag int32
	var bn, G, bo, bp, bq, br, bs, t, bt, h, ah, bu, bv, u, bw, v int32
	var bx, by, bz, bA, bB, bC, bD, bE, ai, H, bF, bG, bH, bI, aj, bJ int32
	var bK, c, ak, bL, bM, bN, al, I, w, J, bO, bP, bQ, K, bR, bS int32
	var L, bT, bU, bV, bW, am, bX, bY, bZ, an, ao, k, ap, N, b0, aq int32
	var x, b1, ar, O, b2, as, y, P, at, b3, Q, au, av, aw, R, z int32
	var ax, b4, ay, az, A, aA, aB, aC, b5, aD, aE, b6, b7, b8, b9, ca int32
	var S, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aF, cm, cn, co int32
	var i, j, T, p, B, C, cp, cq, cr, q, r, cs, ct, U, V, cu int32
	var cv, cw, cx, D int32
	_, _, _, _, _, _, _, _ = aV, ba, bJ, bU, b6, b8, ce, cs
	e = 0
	aG = m.G0
	f = aG + -64
	m.G0 = f
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < aH {
		D = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto q
	}
	W = 75676640
	aQ = *(*int32)(unsafe.Add(a, _consts[97]))
	if aQ != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, _consts[97]))
	if aR != 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if aS == 0 {
		goto r
	}
s:
	aU = *(*int32)(unsafe.Add(a, _consts[97]))
	if aU != 0 {
		goto e
	}
	aV = 75677140
	aW = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = W
	*(*int32)(unsafe.Add(a, _consts[100])) = aW
	*(*int32)(unsafe.Add(a, _consts[97])) = W
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aX == 0 {
		goto t
	}
u:
	a6 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d = 0
	aa = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ab&1 != 0 {
		goto w
	}
	ac = ab & 30
x:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ac)
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	ad = Fn22786(m, bd, f)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ad != 0 {
		c = ad
		ak = aa
		goto h
	}
	if 0 < Z {
		goto y
	}
z:
	if d != 0 {
		h = d
		goto i
	}
	m.StepsLeft = b - 1
	ag = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ag == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	G = Fn23369(m, ag, 14264, 0, 5, l3)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp <= 0 {
		h = G
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	t = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t < bt {
		q = t
		r = t
		goto c
	}
	h = t
i:
	m.StepsLeft = b - 1
	ah = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if ah != 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bv {
		i = h
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	i = h
	j = e
b:
	T = 0
	if i == T {
		q = T
		r = j
		goto c
	}
	p = i
	B = T
	C = j
f:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	q = B
	r = C
c:
	m.StepsLeft = b - 1
	cs = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	U = r
	V = q
j:
	if V == 0 {
		D = U
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+68))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	D = cw
d:
	m.G0 = f - -64
	m.StepsLeft = b
	return D
a:
	m.StepsLeft = b
	return 0
q:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	D = aO
	goto d
r:
	m.StepsLeft = b - 1
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	aT = 1
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(aT)
	goto s
C:
	q = u
	r = 0
	goto c
k:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	i = d
	j = e
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aF
	U = aF
	V = e
	goto j
t:
	m.StepsLeft = b - 1
	g = Fn21882(m, 56)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aZ <= X {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
G:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn23074(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	U = 0
	V = e
	goto j
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = 14540
	goto u
K:
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 14264
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a2 <= 0 {
		goto J
	}
	goto G
E:
	E = g + 4
	m.StepsLeft = b - 1
	Fn22779(m, E, 14426, 14265, 0, l3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a1 <= 0 {
		goto K
	}
	goto F
H:
	m.StepsLeft = b - 1
	Fn22781(m, Y)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto I
h:
	if ak == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn22329(m, bL, c+4, c, l3)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bN {
		i = d
		j = e
		goto b
	}
	if d == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al <= 0 {
		goto g
	}
	I = al + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = I - 2
	J = 0
	if w < J {
		K = J
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO <= w {
		K = J
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+w<<2)))
	K = bQ
l:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	L = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if L != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn22788(m, bS, L, c, l3)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	am = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if am < bX {
		goto O
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
	m.StepsLeft = b - 1
	Fn23383(m, d, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	an = 1
	ao = I - an
	if uint32(an) < uint32(ao) {
		I = ao
		goto L
	}
g:
	if l2 == 0 {
		goto m
	}
	k = c + 4
	ap = 47
	N = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if aq < N {
		goto P
	}
	x = aq >> 5
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if ar&2 != 0 {
		goto R
	}
	O = b1
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = base.I32_extend16_s(ar)
	if as < 0 {
		goto T
	}
	y = as >> 5
U:
	if N < y {
		goto V
	}
	P = y
W:
	at = 0
	b3 = m.G0
	Q = b3 - 16
	m.G0 = Q
	*(*uint16)(unsafe.Add(a, uint32(Q)+14)) = uint16(ap)
	au = y - P
	if x < au {
		goto X
	}
	av = au
Y:
	aw = 0
	if aw <= x {
		goto Z
	}
	R = aw
aa:
	if R <= 0 {
		A = at
		goto n
	}
	z = O + P<<1
	ax = R << 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ap == b4 {
		goto ac
	}
	ay = 2
	az = ax - ay
	if az != 0 {
		z = z + ay
		ax = az
		goto ab
	}
	A = at
n:
	m.G0 = Q + 16
	if A != 0 {
		goto ad
	}
	aA = -1
ae:
	if aA == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	b8 = Fn23027(m, l2, k)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ca&1 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	S = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if S != 0 {
		goto ah
	}
o:
	m.StepsLeft = b - 1
	ce = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	i = d
	j = 0
	goto b
ai:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	m.StepsLeft = b - 1
	bJ = Fn23015(m, o+4, f)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = n
	c = o
	ak = aj
	goto h
w:
	ac = 2
	goto x
y:
	l = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = 0
	if l < F {
		s = F
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bf <= l {
		s = F
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+l<<2)))
	s = bh
p:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	m.StepsLeft = b - 1
	n = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l0, l3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bl <= 0 {
		goto ak
	}
	if n != 0 {
		goto k
	}
	i = d
	j = e
	goto b
al:
	af = l + 1
	if Z != af {
		l = af
		goto aj
	}
	goto z
ak:
	if n == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	o = Fn21882(m, 72)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if o != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto k
B:
	m.StepsLeft = b - 1
	v = Fn23015(m, ah, f)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if by <= 0 {
		goto am
	}
an:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	i = h
	j = e
	goto b
A:
	u = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u < bw {
		q = u
		r = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto C
ao:
	m.StepsLeft = b - 1
	Fn23378(m, h, v, l3)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 0
	H = base.B2i32(bE <= ai)
	if H == ai {
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		d = h
		aa = 1
		goto v
	}
	p = h
	B = H
	C = e
	goto f
am:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bz&1 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto an
ap:
	p = h
	B = H
	C = e
	goto f
M:
	m.StepsLeft = b - 1
	bU = Fn23015(m, L, K)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto N
O:
	p = d
	B = 0
	C = am
	goto f
m:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+56))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, l0, ch)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	i = d
	j = ck
	goto b
P:
	x = b0
	goto Q
R:
	O = c + 10
	goto S
T:
	y = b2
	goto U
V:
	P = N
	goto W
X:
	av = x
	goto Y
Z:
	R = av
	goto aa
ac:
	A = z
	goto n
ad:
	aA = (A - O) >> 1
	goto ae
af:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aB&1 != 0 {
		goto aq
	}
	aC = aB & 30
ar:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aC)
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if aD < 0 {
		goto as
	}
	aE = aD >> 5
at:
	m.StepsLeft = b - 1
	b6 = Fn23059(m, l2, k, 1, aE-1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ag
aq:
	aC = 2
	goto ar
as:
	aE = b5
	goto at
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn23799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aN, c, aO, p, aP, af, aQ, aR, O, aS, h, P, C, ag, ah int32
	var D, ai, E, aj, F, ak, G, e, al, am, an, ao, ap, j, aq, d int32
	var i, v, w, H, x, aT, aU, ar, Q, aV, as, at, au, av, R, S int32
	var aw, ax, T, I, f, ay, az, aW, aA, U, aB, y, aC, aD, J, V int32
	var K, q, r, W, s, X, Y, Z, aX, aE, aF, k, n, t, aG, aH int32
	var aY, L, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, g, aI, aa, aJ, aK, z, l, bf, aL, A, ab, ac, N, u int32
	var aM, bg, ad, bh, bi, bj, ae, bk, B int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce int64
	o = 0
	aN = m.G0
	c = aN - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = o
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o < aO {
		B = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn21882(m, 140)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	if p != 0 {
		goto p
	}
	ae = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ae < bk {
		B = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	B = ae
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 57563740
	*(*int32)(unsafe.Add(a, uint32(p))) = 57563704
	af = 0
	base.MemoryFill(m, p+72, af, int32(65))
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af < aQ {
		goto q
	}
	h = p
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if P == 0 {
		ad = o
		goto i
	}
	C = 8
	ag = P + C
	ah = 120
	D = h + ah
	ai = 104
	E = h + ai
	aj = 88
	F = h + aj
	ak = 72
	G = h + ak
	e = h + C
	al = 4
	am = P + al
	an = c + ah
	ao = c + ai
	ap = c + aj
	j = c + C
	aq = c + ak
	d = c + al
	i = o
	v = o
	w = 2147483647
	H = -1
	x = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(am+i<<2)))
	if aU != 0 {
		goto f
	}
u:
	if i == 51 {
		u = x
		goto g
	}
	ar = i - 51
	Q = ag + i<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aV != 0 {
		goto f
	}
	as = ar + 1
	if as != 0 {
		ar = as
		Q = Q + 4
		goto v
	}
	u = x
g:
	aM = 0
	if base.B2i32(l5 == aM)|base.B2i32(u == aM) != 0 {
		ad = u
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bg
	ad = u
i:
	if h != 0 {
		goto w
	}
j:
	B = ad
	goto b
q:
	m.StepsLeft = b - 1
	Fn23074(m, p)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
	O = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O < aS {
		B = O
		goto b
	}
	h = O
	goto r
f:
	if v != 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(am+i<<2)))
	if au != 0 {
		T = i
		I = au
		goto k
	}
y:
	av = i + 1
	if av == 52 {
		goto l
	}
	R = av
	S = ag + i<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if aw == 0 {
		goto A
	}
	T = R
	I = aw
k:
	f = *(*int32)(unsafe.Add(a, uint32(I)+68))
	bl = *(*int64)(unsafe.Add(a, uint32(f)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(f)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(f)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(f)+76))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(f)+68))
	*(*int64)(unsafe.Add(a, uint32(G))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(f)+92))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+84))
	*(*int64)(unsafe.Add(a, uint32(F))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(f)+100))
	*(*int64)(unsafe.Add(a, uint32(E))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(f)+108))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(f)+116))
	*(*int64)(unsafe.Add(a, uint32(D))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(f)+124))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bA
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+132)))
	*(*uint8)(unsafe.Add(a, uint32(h)+136)) = uint8(ay)
	aA = ay
	U = T
	aB = I
B:
	bB = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 57563740
	*(*int32)(unsafe.Add(a, uint32(c))) = 57563704
	bJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(an))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = bQ
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(aA)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	if y == 0 {
		goto m
	}
	bR = *(*int64)(unsafe.Add(a, uint32(c)+72))
	bS = *(*int64)(unsafe.Add(a, uint32(y)+72))
	aC = 80
	bT = *(*int64)(unsafe.Add(a, uint32(c+aC)))
	bU = *(*int64)(unsafe.Add(a, uint32(y+aC)))
	if bR^bS|(bT^bU) != 0 {
		goto m
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	bW = *(*int64)(unsafe.Add(a, uint32(y)+88))
	aD = 96
	bX = *(*int64)(unsafe.Add(a, uint32(c+aD)))
	bY = *(*int64)(unsafe.Add(a, uint32(y+aD)))
	if bV^bW|(bX^bY) == 0 {
		ab = w
		ac = H
		N = x
		goto n
	}
m:
	J = 0
	V = J
	K = j
	q = J
	r = J
	W = l1 + C
	s = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(1) << (uint(V) % 32)
	if X&l2 != 0 {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if aX == 0 {
		k = q
		n = r
		t = s
		goto c
	}
E:
	k = q + 65536
	n = r
	t = int32(int64(s) | int64(X))
c:
	aG = 4
	aH = V + 1
	if aH != 16 {
		V = aH
		K = K + aG
		q = k
		r = n
		W = W + aG
		s = t
		goto C
	}
	if (base.B2i32(k != w)|base.B2i32(n <= H))&base.B2i32(w <= k) != 0 {
		ab = w
		ac = H
		N = x
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	L = c + 140
	if L != 0 {
		goto F
	}
G:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	if aZ != 0 {
		g = 0
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+117)))
	if a0 != 0 {
		g = 1
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+118)))
	if a1 != 0 {
		g = 2
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+119)))
	if a2 != 0 {
		g = 3
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if a3 != 0 {
		g = 4
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+121)))
	if a4 != 0 {
		g = 5
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+122)))
	if a5 != 0 {
		g = 6
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+123)))
	if a6 != 0 {
		g = 7
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if a7 != 0 {
		g = 8
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+125)))
	if a8 != 0 {
		g = 9
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+126)))
	if a9 != 0 {
		g = 10
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+127)))
	if ba != 0 {
		g = 11
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if bb != 0 {
		g = 12
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if bc != 0 {
		g = 13
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+130)))
	if bd != 0 {
		g = 14
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+131)))
	if be == 0 {
		goto H
	}
	g = 15
a:
	aI = c + 104
	aa = int32(*(*int8)(unsafe.Add(a, uint32(g+aI))))
	if uint32(aa-65) < 26 {
		goto I
	}
	if 25 < uint32(aa-97) {
		goto J
	}
	aJ = -280
K:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+aY+aa&65535<<2)))
	if aK != 0 {
		goto L
	}
M:
	A = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = n
	if k == 0 {
		u = A
		goto g
	}
	ab = k
	ac = n
	N = A
n:
	if U < 52 {
		i = U
		v = aB
		w = ab
		H = ac
		x = N
		goto s
	}
	u = N
	goto g
t:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if aT == 0 {
		goto u
	}
	goto f
l:
	az = 0
	base.MemoryFill(m, e, az, int32(128))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+136)))
	aA = aW
	U = 52
	aB = az
	goto B
x:
	at = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if at == 0 {
		goto y
	}
	T = i
	I = at
	goto k
A:
	ax = R + 1
	if ax != 52 {
		R = ax
		S = S + 4
		goto z
	}
	goto l
N:
	aE = Y - Z
	aF = aE >> 31
	k = q + (aE ^ aF - aF)
	n = r
	t = s
	goto c
D:
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if Y == Z {
		k = q
		n = r
		t = s
		goto c
	}
	if Y == 0 {
		goto E
	}
	if Z != 0 {
		goto N
	}
	k = q + 4096
	n = int32(int64(r) | int64(X))
	t = s
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto G
H:
	A = 0
	goto h
I:
	aJ = -256
	goto K
J:
	A = 0
	goto h
L:
	z = aK
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if L != 0 {
		goto P
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l)+100))
	b8 = *(*int64)(unsafe.Add(a, uint32(aI)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l+108)))
	ca = *(*int64)(unsafe.Add(a, uint32(c+112)))
	if b7^b8|(b9^ca) != 0 {
		goto d
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l)+116))
	cc = *(*int64)(unsafe.Add(a, uint32(d)+116))
	cd = *(*int64)(unsafe.Add(a, uint32(l+124)))
	ce = *(*int64)(unsafe.Add(a, uint32(c+128)))
	if base.B2i32(cb^cc|(cd^ce) == 0) == 0 {
		goto d
	}
o:
	A = z + 72
	goto h
d:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+140))
	if aL != 0 {
		z = aL
		goto O
	}
	goto M
P:
	bZ = *(*int64)(unsafe.Add(a, uint32(l)+68))
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+68))
	b1 = *(*int64)(unsafe.Add(a, uint32(l+76)))
	b2 = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if bZ^b0|(b1^b2) != 0 {
		goto d
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l)+84))
	b4 = *(*int64)(unsafe.Add(a, uint32(d)+84))
	b5 = *(*int64)(unsafe.Add(a, uint32(l+92)))
	b6 = *(*int64)(unsafe.Add(a, uint32(c+96)))
	if base.B2i32(b3^b4|(b5^b6) == 0) == 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+136)))
	if bf == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	goto o
w:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	m.StepsLeft = b - 1
	m.T0[bi].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto e
	}
	goto j
	goto j
}
func Fn24234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, s, U, V, W, C, X, Y, D, E, Z, aa, F, ab, ac int32
	var G, ad, ae, H, af, ag, ah, I, ai, aj, ak, o, J, al, am, an int32
	var h, y, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var k, aC, aD, f, aE, t, aF, K, g, d, e, i, c, L, aG, u int32
	var r, l, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, aS, v int32
	var p, q, aT, aU, aV, aW, aX, aY, aZ, a0, a1, N, a2, O, a3, a4 int32
	var P, a5, n, a6, a7, Q, a8, a9, ba, bb, bc, bd, A, be, bf, bg int32
	var bh, w, j, B, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, R int32
	var bw, bx, by, bz, S int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = V, X, Z, ab, ad, af, ai, ar, at, av, ax, az, aI, aK, aM, aO
	_, _, _, _, _, _, _, _, _ = aT, aV, aX, aZ, bl, bn, bp, br, bt
	T = m.G0
	x = 16
	s = T - x
	m.G0 = s
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bw
	m.StepsLeft = b - 1
	V = Fn24080(m, l0+x, l1+x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 28
	m.StepsLeft = b - 1
	X = Fn24080(m, l0+C, l1+C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = 40
	base.MemoryCopy(m, l0+D, l1+D, int32(69))
	E = 112
	m.StepsLeft = b - 1
	Z = Fn24507(m, l0+E, l1+E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = by
	F = 136
	m.StepsLeft = b - 1
	ab = Fn24399(m, l0+F, l1+F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 148
	m.StepsLeft = b - 1
	ad = Fn24514(m, l0+G, l1+G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = 160
	m.StepsLeft = b - 1
	af = Fn24514(m, l0+H, l1+H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ah
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = bz
	I = 184
	m.StepsLeft = b - 1
	ai = Fn21989(m, l0+I, l1+I)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ak = m.G0
	o = ak - 16
	m.G0 = o
	J = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if J != 0 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if h != 0 {
		goto i
	}
j:
	k = s + 12
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aC|aD != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = 0
l:
	R = 16
	m.G0 = o + R
	m.G0 = s + R
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	al = Fn24235(m, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(h)+2388))
	if y != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ar = Fn23700(m, h+268)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 57579888
	m.StepsLeft = b - 1
	at = Fn23021(m, h+200)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn23021(m, h+136)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn23021(m, h+72)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn23021(m, h+8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
m:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
k:
	m.StepsLeft = b - 1
	f = Fn21882(m, 2392)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	K = 0
	base.MemoryFill(m, f, K, int32(2392))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+266)) = uint8(g)
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+204)) = uint16(d)
	e = 25677816
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = e
	*(*uint16)(unsafe.Add(a, uint32(f)+140)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = e
	*(*uint16)(unsafe.Add(a, uint32(f)+76)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = e
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	i = 57579888
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	c = f + 268
	*(*uint8)(unsafe.Add(a, uint32(c)+2116)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+2114)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+2052)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1988)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1924)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1860)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1850)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+1788)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1724)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1660)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1596)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1586)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1322)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+1260)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1196)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1132)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1068)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1058)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+996)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+932)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+868)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+794)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+732)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+668)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+404)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1984)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1856)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1852)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1784)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1720)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1656)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1588)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1324)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1060)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 57580032
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2388)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if L < aG {
		w = K
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if u != 0 {
		goto p
	}
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if a5 != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	w = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = w
	j = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if j != 0 {
		goto t
	}
u:
	goto l
o:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if t < aF {
		w = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	w = t
	goto b
p:
	r = f + 4
	if u == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn26044(m, u, 57581408, 57579936, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if l != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	z = Fn26044(m, u, 57581408, 57580080, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	v = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = r + v
	q = v + z
	m.StepsLeft = b - 1
	aT = Fn23027(m, p+272, q+8)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn23027(m, p+336, q+72)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn23027(m, p+400, q+136)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn23027(m, p+464, q+200)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+266))))
	*(*uint8)(unsafe.Add(a, uint32(p+530))) = uint8(a1)
	N = 264
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(q+N))))
	*(*uint16)(unsafe.Add(a, uint32(p+528))) = uint16(a2)
	O = v + N
	if O != 2112 {
		v = O
		goto w
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2116)))
	*(*uint8)(unsafe.Add(a, uint32(r)+2380)) = uint8(a3)
e:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2384)))
	if a4 != 0 {
		goto x
	}
	P = 264
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = r + P
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	goto e
v:
	m.StepsLeft = b - 1
	aI = Fn23027(m, f+8, l+4)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn23027(m, f+72, l+68)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn23027(m, f+136, l+132)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn23027(m, f+200, l+196)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+262)))
	*(*uint8)(unsafe.Add(a, uint32(r)+262)) = uint8(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l)+260)))
	*(*uint16)(unsafe.Add(a, uint32(r)+260)) = uint16(aR)
	goto e
x:
	P = 0
	goto y
r:
	m.StepsLeft = b - 1
	n = Fn21882(m, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < bd {
		goto c
	}
A:
	A = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if A != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+2388)) = n
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
c:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = bh
	goto s
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 57596924
	m.StepsLeft = b - 1
	Q = Fn24891(m, n, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a9 <= 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
B:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
t:
	B = *(*int32)(unsafe.Add(a, uint32(j)+2388))
	if B != 0 {
		goto D
	}
f:
	m.StepsLeft = b - 1
	bl = Fn23700(m, j+268)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 57579888
	m.StepsLeft = b - 1
	bn = Fn23021(m, j+200)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn23021(m, j+136)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	br = Fn23021(m, j+72)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn23021(m, j+8)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, j)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto u
D:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn24936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, aa, o, u, x, N, i, c, p, O, ab, aQ, ac, ad, aR, ae int32
	var y, aS, af, P, ag, ah, ai, aj, z, ak, aT, al, j, g, am, A int32
	var B, aU, aV, an, ao, k, e, ap, Q, C, R, l, d, q, S, aq int32
	var aW, ar, as, aX, at, D, aY, au, av, aw, ax, ay, E, az, aZ, aA int32
	var T, n, h, aB, F, G, a0, H, a1, U, V, v, I, W, f, r int32
	var X, aC, aD, a2, aE, Y, aF, a3, aG, J, a4, aH, aI, aJ, aK, aL int32
	var K, aM, a5, aN, aO, L, w, s, aP, Z int32
	t = 0
	switch l1 {
	case 0, 3:
		H = t
		goto e
	case 1:
		goto o
	case 2, 4:
		goto p
	default:
	}
	H = -1
e:
	m.StepsLeft = b
	return H
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U < v {
		goto q
	}
	Z = V
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	m.StepsLeft = b
	return Z
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = k
	V = ap + base.B2i32(a1 != 0)
	goto g
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 <= ao {
		H = ao
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= ap {
		goto s
	}
	Q = 0
	if k <= Q {
		F = Q
		G = t
		goto h
	}
	C = Q
	R = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	d = C + l
	q = int32(*(*int8)(unsafe.Add(a, uint32(C+e))))
	if 0 <= q {
		n = l
		h = d
		goto a
	}
	if d == k {
		n = l
		h = d
		goto a
	}
	S = q & 255
	if 4294967264 <= uint32(q) {
		goto u
	}
	if uint32(q) < 4294967234 {
		n = l
		h = d
		goto a
	}
	E = d
	az = S & 31
v:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(E+e))))
	if aZ <= -65 {
		goto w
	}
	n = l
	h = E
a:
	aB = R + n
	if h < k {
		C = h
		R = aB
		goto t
	}
	F = h
	G = aB
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G - base.B2i32(a0 != 0)
	U = F
	V = G
	goto g
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aa {
		H = aa
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
	N = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	c = x + i
	p = int32(*(*int8)(unsafe.Add(a, uint32(x+u))))
	if 0 <= p {
		j = i
		g = c
		goto b
	}
	if c == o {
		j = i
		g = c
		goto b
	}
	O = p & 255
	if 4294967264 <= uint32(p) {
		goto z
	}
	if uint32(p) < 4294967234 {
		j = i
		g = c
		goto b
	}
	z = c
	ak = O & 31
A:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(z+u))))
	if aT <= -65 {
		goto B
	}
	j = i
	g = z
b:
	am = j + N
	if g < o {
		x = g
		N = am
		goto y
	}
	A = g
	B = am
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == A {
		goto C
	}
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = B - base.B2i32(aV != 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	m.StepsLeft = b
	return an
x:
	A = 0
	B = t
	goto i
B:
	if uint32(ak) < 1024 {
		goto E
	}
	al = 2
F:
	j = al
	g = z + 1
	goto b
j:
	A = o
	B = N + 1
	goto i
z:
	if uint32(p) <= 4294967279 {
		goto G
	}
	if 4294967284 < uint32(p) {
		j = i
		g = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ad)>>4))+uint32(_consts[102]))))
	ae = O - 240
	if int32(uint32(aR)>>(uint(ae)%32))&1 == 0 {
		P = c
		goto k
	}
	y = x + 2
	if y == o {
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y+u))))
	af = aS ^ -128
	if uint32(af&255) <= 63 {
		goto H
	}
	P = y
k:
	j = i
	g = P
	goto b
l:
	aj = ag + 1
	if aj == o {
		goto j
	}
	z = aj
	ak = ai&255 | ah<<6
	goto A
H:
	ag = y
	ah = ad&63 | ae<<6
	ai = af
	goto l
G:
	ab = O & 15
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[103]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
	if int32(uint32(aQ)>>(uint(int32(uint32(ac)>>5))%32))&1 == 0 {
		P = c
		goto k
	}
	ag = c
	ah = ab
	ai = ac & 63
	goto l
E:
	al = 1
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto D
f:
	n = l
	h = T
	goto a
w:
	if uint32(az) < 1024 {
		goto I
	}
	aA = 2
J:
	n = aA
	h = E + 1
	goto a
m:
	F = k
	G = R + 1
	goto h
u:
	if uint32(q) <= 4294967279 {
		goto K
	}
	if 4294967284 < uint32(q) {
		n = l
		h = d
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(as)>>4))+uint32(_consts[102]))))
	at = S - 240
	if int32(uint32(aX)>>(uint(at)%32))&1 == 0 {
		T = d
		goto f
	}
	D = C + 2
	if D == k {
		goto m
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	au = aY ^ -128
	if 63 < uint32(au&255) {
		T = D
		goto f
	}
	av = D
	aw = as&63 | at<<6
	ax = au
L:
	ay = av + 1
	if ay == k {
		goto m
	}
	E = ay
	az = ax&255 | aw<<6
	goto v
K:
	aq = S & 15
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[103]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	if int32(uint32(aW)>>(uint(int32(uint32(ar)>>5))%32))&1 == 0 {
		T = d
		goto f
	}
	av = d
	aw = aq
	ax = ar & 63
	goto L
I:
	aA = 1
	goto J
q:
	I = U
	W = V
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = I + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(I+e))))
	if base.B2i32(v == f)|base.B2i32(0 <= r) != 0 {
		L = f
		goto c
	}
	X = r & 255
	if 4294967264 <= uint32(r) {
		goto N
	}
	if uint32(r) < 4294967234 {
		L = f
		goto c
	}
	K = f
	aM = X & 31
O:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(K+e))))
	if -65 < a5 {
		L = K
		goto c
	}
	if uint32(aM) < 1024 {
		goto P
	}
	aN = 2
Q:
	w = aN
	s = K + 1
d:
	aP = W + w
	if s < v {
		I = s
		W = aP
		goto M
	}
	Z = aP
	goto r
c:
	w = 1
	s = L
	goto d
n:
	aO = W + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	m.StepsLeft = b
	return aO
N:
	if uint32(r) <= 4294967279 {
		goto R
	}
	if 4294967284 < uint32(r) {
		L = f
		goto c
	}
	Y = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aF)>>4))+uint32(_consts[102]))))
	aG = X - 240
	if int32(uint32(a3)>>(uint(aG)%32))&Y == 0 {
		w = Y
		s = f
		goto d
	}
	J = I + 2
	if J == v {
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J+e))))
	aH = a4 ^ -128
	if 63 < uint32(aH&255) {
		w = Y
		s = J
		goto d
	}
	aI = J
	aJ = aF&63 | aG<<6
	aK = aH
S:
	aL = aI + 1
	if aL == v {
		goto n
	}
	K = aL
	aM = aK&255 | aJ<<6
	goto O
R:
	aC = 1
	aD = X & 15
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[103]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	if int32(uint32(a2)>>(uint(int32(uint32(aE)>>5))%32))&aC == 0 {
		w = aC
		s = f
		goto d
	}
	aI = f
	aJ = aD
	aK = aE & 63
	goto S
P:
	aN = 1
	goto Q
}
func Fn25659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, X, a4, h, a5, Y, a6, Z, a7, l, a8, aa, a9, ab, ac, ba int32
	var bb, bc, ad, bd, be, bf, K, bg, c, bh, ae, bi, bj, bk, bl, af int32
	var bm, d, bn, ag, e, bo, bp, ah, ai, p, bq, br, bs, bt, bu, bv int32
	var bw, C, x, bx, L, by, q, bz, bA, aj, r, bB, bC, s, bD, bE int32
	var bF, bG, bH, bI, D, bJ, j, ak, bK, bL, bM, bN, al, am, an, ao int32
	var ap, bO, y, n, aq, N, bP, bQ, bR, bS, bT, bU, bV, bW, ar, as int32
	var bX, f, bY, g, bZ, b0, at, au, t, b1, b2, b3, b4, b5, b6, b7 int32
	var E, z, b8, O, b9, u, ca, cb, av, v, cc, cd, w, ce, cf, cg int32
	var ch, ci, cj, F, ck, k, aw, cl, cm, cn, co, ax, ay, az, aA, aB int32
	var cp, A, G, cq, cr, cs, ct, cu, aC, cv, aD, aE, cw, cx, cy, cz int32
	var aF, cA, aG, aH, cB, aI, aJ, aK, aL, cC, cD, aM, P, aN, aO, cE int32
	var cF, cG, Q, cH, cI, aP, aQ, cJ, cK, cL, H, aR, aS, cM, cN, cO int32
	var cP, cQ, cR, aT, cS, aU, cT, B, aV, R, I, cU, S, T, cV, U int32
	var aW, i, aX, aY, aZ, o, V, a0, cW, a1, cX, W, cY, cZ, a2, a3 int32
	var c0, c1, c2, c3, c4, c5 int32
	_, _, _, _, _, _, _, _, _, _, _ = bb, be, bQ, bT, bV, cr, ct, cF, cH, cN, c3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch J - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if J < 3 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aV == 0 {
		goto o
	}
	R = l0 + 400
	I = aV - 1
	cU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if S < 0 {
		goto B
	}
	T = S >> 5
C:
	if uint32(T) <= uint32(I) {
		o = 65535
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if S&2 != 0 {
		goto D
	}
	U = cV
E:
	aW = U + I<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if i&63488 != 55296 {
		o = i
		goto b
	}
	if i&1024 == 0 {
		goto F
	}
	if I <= 0 {
		o = i
		goto b
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aW-2))))
	if aZ&64512 != 55296 {
		o = i
		goto b
	}
	o = i + aZ<<10 - 56613888
b:
	V = o
G:
	if uint32(V) < 65536 {
		goto H
	}
	a0 = -2
I:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a0 + cW
	m.StepsLeft = b
	return V
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 1
	goto h
c:
	m.StepsLeft = b
	return B
A:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if cP == cQ {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	aT = Fn24934(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if uint32(aT) < 65536 {
		goto J
	}
	aU = -2
K:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aU + cT
	B = aT
	goto c
z:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	m.StepsLeft = b - 1
	h = m.T0[a4].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if h < 0 {
		goto L
	}
	if uint32(h) < 768 {
		B = h
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>5))+uint32(_consts[104]))))
	if Y == 0 {
		B = h
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[105])))
	if int32(uint32(a6)>>(uint(h)%32))&1 == 0 {
		B = h
		goto c
	}
	if h&2096897 != 3841 {
		goto M
	}
	ab = -1
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 <= ab {
		goto O
	}
P:
	K = 0
	bg = m.G0
	c = bg + -64
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh <= K {
		goto Q
	}
	aP = K
R:
	m.G0 = c - -64
	if aP != 0 {
		goto h
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = 2
	m.StepsLeft = b
	return -1
i:
	if h&2147482624 != 56320 {
		aR = l
		goto q
	}
	if l < 0 {
		goto S
	}
	H = l
T:
	if H&-1024 != 55296 {
		aR = H
		goto q
	}
	m.StepsLeft = b
	return h + H<<10 - 56613888
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	m.StepsLeft = b - 1
	l = m.T0[a7].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if l < 192 {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>5))+uint32(_consts[106]))))
	if aa == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[107])))
	if int32(uint32(a9)>>(uint(l)%32))&1 == 0 {
		goto i
	}
	ab = l
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto P
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ae, 1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bj
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	af = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	d = Fn24934(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if d < 0 {
		goto r
	}
	ag = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uint32(d) < uint32(bo) {
		N = ag
		goto s
	}
	if uint32(d) <= 65535 {
		goto V
	}
W:
	if d&-1024 != 55296 {
		goto X
	}
	L = 1
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(L) < uint32(by) {
		j = L
		goto f
	}
	q = L
Y:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if uint32(bz) <= uint32(q) {
		y = 0
		goto d
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(bA) <= uint32(q) {
		j = q
		goto f
	}
	aj = q & 6
	if 3 <= uint32(aj) {
		goto Z
	}
	n = int32(uint32(aj) >> 1)
t:
	aq = n & 255
	if aq != 0 {
		goto aa
	}
	N = n
s:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(bP) <= 31 {
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	bT = Fn24933(m, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
r:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aM < 0 {
		goto ac
	}
	P = aM >> 5
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = cC - P
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, aO, P, aN)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 2
	Q = aN
u:
	m.StepsLeft = b - 1
	cH = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aP = Q
	goto R
v:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		af = aL
		goto U
	}
	goto r
aa:
	m.StepsLeft = b - 1
	bV = Fn23032(m, c, d)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ar = af & 255
	if uint32(ar) < uint32(aq) {
		goto ae
	}
	as = 0
af:
	if as == 0 {
		goto ag
	}
	if uint32(n) < 256 {
		goto j
	}
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	f = Fn24934(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if f < 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if uint32(f) < uint32(bZ) {
		goto x
	}
	if uint32(f) <= 65535 {
		goto ah
	}
ai:
	if f&-1024 != 55296 {
		goto aj
	}
	O = 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(O) < uint32(b9) {
		k = O
		goto g
	}
	u = O
ak:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	if uint32(ca) <= uint32(u) {
		A = 0
		goto e
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(cb) <= uint32(u) {
		k = u
		goto g
	}
	av = u & 6
	if 3 <= uint32(av) {
		goto al
	}
	G = int32(uint32(av) >> 1)
y:
	if G != 0 {
		goto am
	}
x:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	cr = Fn24933(m, cq)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
j:
	aC = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aD < aC {
		goto an
	}
	aE = aD >> 5
ao:
	m.StepsLeft = b - 1
	Fn23063(m, c, aE)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	m.StepsLeft = b - 1
	Fn22129(m, cx, c, l0+400, l1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cz {
		Q = aC
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 4
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aF
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aG < 0 {
		goto ap
	}
	aH = aG >> 5
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = aF - aH
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if aI < 0 {
		goto ar
	}
	aJ = aI >> 5
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aJ
	Q = 1
	goto u
V:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(d)>>8)))))
	ai = 0
	if base.B2i32(ah == ai)|base.B2i32(int32(1)<<(uint(int32(uint32(d)>>5)&7)%32)&ah == ai) != 0 {
		N = ag
		goto s
	}
	goto W
d:
	n = y
	goto t
f:
	ak = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if uint32(j) <= uint32(bK) {
		y = ak
		goto d
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if j == bL|1 {
		y = ak
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(j) < uint32(al) {
		goto at
	}
	am = bN + (j - al)
au:
	an = bM + am&65534
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ap = int32(uint32(ao) >> 8)
	if ao&128 == 0 {
		y = ap
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(an-1))))
	y = bO<<8 | ap
	goto d
X:
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(d) <= 65535 {
		goto av
	}
	if uint32(d) <= 1114111 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bw - 1
k:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(bq+C<<1))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(x) < uint32(bx) {
		j = x
		goto f
	}
	if uint32(x) < 64512 {
		q = x
		goto Y
	}
	n = int32(uint32(x)>>1) & 255 * 257
	goto t
av:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+int32(uint32(d)>>5)&134217726))))
	C = bs + d&63
	goto k
aw:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if !(bt <= d) {
		m.StepsLeft = b - 1
		bv = Fn22740(m, p, d)
		a = m.M
		b = m.StepsLeft
		C = bv
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bu - 2
	goto k
Z:
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	s = d + int32(uint32(q)>>3) - bC
	if uint32(s) <= 65535 {
		goto ax
	}
	if uint32(s) <= 1114111 {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bI - 1
l:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bB+D<<1))))
	j = bJ
	goto f
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD+int32(uint32(s)>>5)&134217726))))
	D = bE + s&63
	goto l
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(bF <= s) {
		m.StepsLeft = b - 1
		bH = Fn22740(m, r, s)
		a = m.M
		b = m.StepsLeft
		D = bH
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bG - 2
	goto l
at:
	am = j
	goto au
ab:
	m.StepsLeft = b - 1
	bQ = Fn23032(m, c, d)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = N
	goto v
ae:
	as = ar
	goto af
ag:
	switch n - 33154 {
	case 0, 2:
		goto w
	default:
		aK = n
		goto v
	}
az:
	goto j
am:
	m.StepsLeft = b - 1
	ct = Fn23032(m, c, f)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if 255 < uint32(G) {
		goto w
	}
	goto az
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(f)>>8)))))
	au = 0
	if base.B2i32(at == au)|base.B2i32(int32(1)<<(uint(int32(uint32(f)>>5)&7)%32)&at == au) != 0 {
		goto x
	}
	goto ai
e:
	G = A
	goto y
g:
	aw = 0
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if uint32(k) <= uint32(cl) {
		A = aw
		goto e
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if k == cm|1 {
		A = aw
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(k) < uint32(ax) {
		goto aA
	}
	ay = co + (k - ax)
aB:
	az = cn + ay&65534
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	aB = int32(uint32(aA) >> 8)
	if aA&128 == 0 {
		A = aB
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	A = cp<<8 | aB
	goto e
aj:
	t = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(f) <= 65535 {
		goto aC
	}
	if uint32(f) <= 1114111 {
		goto aD
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = b7 - 1
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b1+E<<1))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(z) < uint32(b8) {
		k = z
		goto g
	}
	if uint32(z) < 64512 {
		u = z
		goto ak
	}
	G = int32(uint32(z)>>1) & 255 * 257
	goto y
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+int32(uint32(f)>>5)&134217726))))
	E = b3 + f&63
	goto m
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if !(b4 <= f) {
		m.StepsLeft = b - 1
		b6 = Fn22740(m, t, f)
		a = m.M
		b = m.StepsLeft
		E = b6
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = b5 - 2
	goto m
al:
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	w = f + int32(uint32(u)>>3) - cd
	if uint32(w) <= 65535 {
		goto aE
	}
	if uint32(w) <= 1114111 {
		goto aF
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = cj - 1
n:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cc+F<<1))))
	k = ck
	goto g
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce+int32(uint32(w)>>5)&134217726))))
	F = cf + w&63
	goto n
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(cg <= w) {
		m.StepsLeft = b - 1
		ci = Fn22740(m, v, w)
		a = m.M
		b = m.StepsLeft
		F = ci
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = ch - 2
	goto n
aA:
	ay = k
	goto aB
an:
	aE = cv
	goto ao
ap:
	aH = cA
	goto aq
ar:
	aJ = cB
	goto as
ac:
	P = cD
	goto ad
q:
	if aR < 0 {
		B = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cM = *(*int32)(unsafe.Add(a, uint32(aS)+44))
	m.StepsLeft = b - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cJ = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	H = cK
	goto T
J:
	aU = -1
	goto K
o:
	switch J {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = c5
	goto p
B:
	T = cU
	goto C
D:
	U = l0 + 406
	goto E
F:
	aX = I + 1
	if aX == T {
		o = i
		goto b
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(U+aX<<1))))
	if aY&64512 != 56320 {
		o = i
		goto b
	}
	V = i<<10 + aY - 56613888
	goto G
H:
	a0 = -1
	goto I
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = b - 1
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, a3, c0-c1, 1)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aI
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cX = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	m.StepsLeft = b - 1
	W = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, a1, 1)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = W
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if W == cZ {
		goto aJ
	}
	a2 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = a2
	goto h
aJ:
	a2 = 1
	goto aK
}
func Fn26305(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if base.B2i32(l3|h == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if h == i {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	s = aW
	av = n
	K = l
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = bb
	j = bc | base.I64_extend_i32_u(base.B2i32(bd|be != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	s = 16 - aY
	av = a7
	K = a8
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
