package p44

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p38"
	"math"
	"unsafe"
)

func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, cB, c, aq, cC, ar, l, n, r, j, S, cD, a9, T, as, U int32
	var cE, ba, V, at, W, cF, au, X, av, Y, cG, bb, bc, w, x, J int32
	var cH, Z, aw, cI, bd, be, bf, bg, ax, bh, ay, C, D, aa, bi, cJ int32
	var bj, bk, E, cK, cL, cM, az, bl, bm, bn, bo, cN, aA, aB, bp, K int32
	var cO, cP, cQ, p, s, y, F, t, ab, bq, cR, aC, aD, aE, aF, br int32
	var bs, bt, bu, bv, bw, bx, by, cS, aG, L, bz, aH, bA, bB, cT, bC int32
	var bD, cU, bE, cV, bF, cW, cX, cY, aI, bG, cZ, c0, u, G, ac, c1 int32
	var bH, bI, bJ, bK, bL, c2, N, aJ, bM, aK, bN, bO, c3, bP, bQ, c4 int32
	var bR, c5, bS, bT, c6, c7, aL, aM, aN, aO, aP, aQ, aR, aS, ad, z int32
	var O, f, k, aT, v, o, q, aU, c8, bU, bV, c9, e, da, g, P int32
	var bW, bX, ae, A, bY, db, d, dc, dd, de, df, bZ, dg, H, aV, dh int32
	var b0, di, dj, dk, b1, dl, dm, dn, do, dp, Q, dq, b2, af, ag, b3 int32
	var b4, dr, ah, b5, aW, b6, b7, ds, dt, du, dv, dw, b8, b9, ai, aj int32
	var ca, cb, dx, aX, cc, cd, ak, dy, dz, dA, dB, al, ce, cf, dC, R int32
	var cg, aY, dD, aZ, ch, a0, ci, dE, I, a1, dF, cj, dG, dH, ck, dI int32
	var dJ, dK, dL, cl, dM, cm, dN, cn, co, dO, dP, cp, cq, cr, dQ, dR int32
	var cs, dS, dT, am, dU, a2, a3, an, a4, a5, a6, ct, dV, dW, dX, dY int32
	var dZ, cu, d0, d1, d2, d3, d4, cv, d5, d6, d7, d8, d9, cw, ea, eb int32
	var ec, ed, ee, cx, ef, eg, eh, ei, ej, cy, ek, a7, el, em, h, i int32
	var cz, en, ao, ap, eo, ep, eq, cA int32
	var er, es, B float64
	_ = dF
	a8 = 0
	cB = m.G0
	c = cB - 656
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a8
	m.StepsLeft = b - 1
	aq = Fn5021(m)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 1030792151040
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aq
	ar = c + 144 | 1
	l = l1
	n = -1
	r = a8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto v
	}
w:
	if n < 0 {
		goto x
	}
	if l4 != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	m.StepsLeft = b - 1
	Fn4527(m, 8603152, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
c:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn4984(m, ep)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cA = 0
z:
	m.G0 = c + 656
	m.StepsLeft = b
	return cA
a:
	m.StepsLeft = b
	return 0
e:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	l = eo
	n = ao
	r = ap
	goto u
b:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h + cz
	en = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = en - cz
	ao = n
	ap = i
	goto e
g:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+132))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if c8 == 108 {
		goto A
	}
	e = aU
B:
	da = base.B2i32(O == -1)
	g = ad + da
	if O == -1 {
		goto C
	}
	P = O
D:
	if l3 <= P {
		goto E
	}
	bX = 0
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	A = ae & 255
	bY = 2
	if base.B2i32(v == bX)|base.B2i32(z != -1)|base.B2i32(uint32(A-71) < uint32(bY))|base.B2i32(uint32(A-103) < uint32(bY)) == bX {
		goto F
	}
	d = l2 + P<<4
	switch A - 98 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3, 4, 5, 6:
		goto l
	case 7, 8, 9, 10, 11, 12, 14, 15, 16, 18, 20, 21:
		a7 = ae
		goto h
	case 13:
		goto J
	case 17:
		goto K
	case 19:
		goto L
	case 22:
		goto M
	default:
	}
	if uint32(A-69) < 4 {
		goto l
	}
	if A == 37 {
		goto N
	}
	if A == 88 {
		goto O
	}
	if A != 0 {
		a7 = ae
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dc != 0 {
		a7 = 0
		goto h
	}
	m.StepsLeft = b - 1
	Fn4527(m, 8650693, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
i:
	ad = aL
	z = aM
	O = aN
	f = aO
	k = aP
	aT = aQ
	v = 0
	o = aR
	q = aS
	goto g
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c1 != 46 {
		goto P
	}
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac + bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI - bH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if bJ == 42 {
		goto Q
	}
	bS = 0
	if 9 < uint32((bJ-48)&255) {
		goto R
	}
	m.StepsLeft = b - 1
	bT = Fn2889(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if 0 <= bT {
		ad = u
		z = bT
		O = K
		f = y
		k = F
		aT = bS
		v = 1
		o = G
		q = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2147483647
	m.StepsLeft = b - 1
	Fn4527(m, 8800326, c+96)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
S:
	m.StepsLeft = b - 1
	Fn4527(m, 8545336, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
x:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bG
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+bG)+16)) = uint8(cZ)
	cA = aI
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3 + l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4 + n + 1
	m.StepsLeft = b - 1
	Fn4526(m, 8603296, c+16)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto c
T:
	if E == j {
		goto U
	}
	m.StepsLeft = b - 1
	Fn2892(m, c+120, c+124, j, E-j)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	az = E
	bl = l + j - E
V:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bl - bm
	bn = az + bm
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if bo == 37 {
		goto W
	}
	aA = 32
	if uint32((bo|aA-97)&255) < 26 {
		goto X
	}
	m.StepsLeft = b - 1
	K = Fn2888(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if K == -2 {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	p = cQ
	s = cP
	y = aA
	F = 1
	t = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch ab - 39 {
	case 0:
		goto Z
	case 1, 2, 5, 7, 8:
		goto m
	case 3:
		goto aa
	case 4:
		goto ab
	case 6:
		br = p
		bs = 0
		bt = s
		bu = y
		bv = t
		goto ac
	case 9:
		goto ad
	default:
	}
	if ab != 32 {
		goto m
	}
ad:
	aC = p
	aD = s
	aE = ab
	aF = t
n:
	br = aC
	bs = F
	bt = aD
	bu = aE
	bv = aF
ac:
	bw = 1
	p = br + bw
	s = bt - bw
	y = bu
	F = bs
	t = bv
	goto Y
v:
	j = *(*int32)(unsafe.Add(a, uint32(c)+132))
	S = 0
	if base.B2i32(j&3 == S)|base.B2i32(l == S) == S {
		goto ae
	}
	w = j
	x = l
	J = base.B2i32(l != S)
f:
	if J == 0 {
		goto o
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(37 == cH)|base.B2i32(uint32(x) < 4) == 0 {
		goto af
	}
	bh = w
	ay = x
ag:
	if ay == 0 {
		goto o
	}
	C = bh
	D = ay
d:
	aa = C
	bi = D
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 37 == cJ {
		goto ai
	}
	bj = 1
	bk = bi - bj
	if bk != 0 {
		aa = aa + bj
		bi = bk
		goto ah
	}
o:
	E = 0
aj:
	if E != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn2892(m, c+120, c+124, j, l)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto w
ae:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cD == 37 {
		goto ak
	}
	a9 = 1
	T = l - a9
	as = 0
	U = j + a9
	if base.B2i32(U&3 == as)|base.B2i32(T == as) != 0 {
		w = U
		x = T
		J = base.B2i32(T != as)
		goto f
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cE == 37 {
		C = U
		D = T
		goto d
	}
	ba = 2
	V = l - ba
	at = 0
	W = j + ba
	if base.B2i32(W&3 == at)|base.B2i32(V == at) != 0 {
		w = W
		x = V
		J = base.B2i32(V != at)
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cF == 37 {
		C = W
		D = V
		goto d
	}
	au = 3
	X = l - au
	av = 0
	Y = j + au
	if base.B2i32(Y&au == av)|base.B2i32(X == av) != 0 {
		w = Y
		x = X
		J = base.B2i32(X != av)
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cG == 37 {
		C = Y
		D = X
		goto d
	}
	bb = 4
	bc = l - bb
	w = j + bb
	x = bc
	J = base.B2i32(bc != 0)
	goto f
ak:
	C = j
	D = l
	goto d
af:
	Z = w
	aw = x
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	bd = cI ^ 623191333
	be = -2139062144
	if (16843008-bd|bd)&be != be {
		C = Z
		D = aw
		goto d
	}
	bf = 4
	bg = Z + bf
	ax = aw - bf
	if 3 < uint32(ax) {
		Z = bg
		aw = ax
		goto al
	}
	bh = bg
	ay = ax
	goto ag
ai:
	E = aa
	goto aj
U:
	az = j
	bl = l
	goto V
W:
	m.StepsLeft = b - 1
	Fn2893(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h = bn
	i = r
	goto b
X:
	aB = 0
	bp = 1
	aL = r
	aM = aB
	aN = -1
	aO = aA
	aP = bp
	aQ = bp
	aR = aB
	aS = aB
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = p
	if 9 < uint32((ab-48)&255) {
		goto am
	}
	m.StepsLeft = b - 1
	bF = Fn2889(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if 0 <= bF {
		u = r
		G = bF
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 2147483647
	m.StepsLeft = b - 1
	Fn4527(m, 8800361, c - -64)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
aa:
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s - bx
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = p + bx
	m.StepsLeft = b - 1
	by = Fn2888(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	switch by + 2 {
	case 0:
		goto c
	case 1:
		goto an
	default:
		aG = r
		L = by
	}
ao:
	if l3 <= L {
		goto ap
	}
	aH = l2 + L<<4
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if bA == 10 {
		goto aq
	}
	bC = aH
	bD = bA
ar:
	if bD&255 != 4 {
		goto as
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 0 <= bE {
		u = aG
		G = bE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2147483647
	m.StepsLeft = b - 1
	Fn4527(m, 8800361, c+112)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
ab:
	aC = p
	aD = s
	aE = y
	aF = 1
	goto n
Z:
	if uint32(s) < 2 {
		goto S
	}
	bq = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aC = p + bq
	aD = s - bq
	aE = cR
	aF = t
	goto n
an:
	aG = r + 1
	L = r
	goto ao
ap:
	if L < n {
		goto at
	}
	bz = L
au:
	ao = bz
	ap = aG
	goto e
at:
	bz = n
	goto au
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	bC = bB + 8
	bD = cT
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4527(m, 8550651, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto c
am:
	u = r
	G = 0
	goto j
P:
	aL = u
	aM = 0
	aN = K
	aO = y
	aP = F
	aQ = 1
	aR = G
	aS = t
	goto i
Q:
	bK = 2
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI - bK
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac + bK
	m.StepsLeft = b - 1
	bL = Fn2888(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	switch bL + 2 {
	case 0:
		goto c
	case 1:
		goto av
	default:
		N = bL
		aJ = u
	}
aw:
	if l3 <= N {
		goto ax
	}
	aK = l2 + N<<4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if bN == 10 {
		goto ay
	}
	bP = aK
	bQ = bN
az:
	if bQ&255 != 4 {
		goto aA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if -2 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2147483647
	m.StepsLeft = b - 1
	Fn4527(m, 8800209, c+80)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto c
av:
	N = u
	aJ = u + 1
	goto aw
ax:
	if N < n {
		goto aC
	}
	bM = N
aD:
	ao = bM
	ap = aJ
	goto e
aC:
	bM = n
	goto aD
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	bP = bO + 8
	bQ = c3
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4527(m, 8550622, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
aB:
	ad = aJ
	z = bR
	O = K
	f = y
	k = F
	aT = 0
	v = 1
	o = G
	q = t
	goto g
R:
	aL = u
	aM = 0
	aN = K
	aO = y
	aP = F
	aQ = bS
	aR = G
	aS = t
	goto i
A:
	bU = 1
	bV = aU + bU
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bV
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c9 - bU
	e = bV
	goto B
C:
	P = ad
	goto D
E:
	if P < n {
		goto aE
	}
	bW = P
aF:
	ao = bW
	ap = g
	goto e
aE:
	bW = n
	goto aF
F:
	m.StepsLeft = b - 1
	Fn4527(m, 8879453, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
N:
	m.StepsLeft = b - 1
	Fn2893(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	h = e
	i = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	m.StepsLeft = b - 1
	Fn4527(m, 9022453, c+32)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto c
G:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eg == 4 {
		goto aG
	}
	m.StepsLeft = b - 1
	ei = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cy = ei
aH:
	m.StepsLeft = b - 1
	Fn2895(m, c+120, c+124, cy, o, base.I32_extend8_s(f), k, 1, 10656192, v)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	h = e
	i = g
	goto b
O:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eb == 4 {
		goto aI
	}
	m.StepsLeft = b - 1
	ed = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cx = ed
aJ:
	m.StepsLeft = b - 1
	Fn2895(m, c+120, c+124, cx, o, base.I32_extend8_s(f), k, 4, 10656224, v)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	h = e
	i = g
	goto b
M:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d6 == 4 {
		goto aK
	}
	m.StepsLeft = b - 1
	d8 = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cw = d8
aL:
	m.StepsLeft = b - 1
	Fn2895(m, c+120, c+124, cw, o, base.I32_extend8_s(f), k, 4, 10656192, v)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h = e
	i = g
	goto b
J:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d1 == 4 {
		goto aM
	}
	m.StepsLeft = b - 1
	d3 = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cv = d3
aN:
	m.StepsLeft = b - 1
	Fn2895(m, c+120, c+124, cv, o, base.I32_extend8_s(f), k, 3, 10656192, v)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
H:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dW == 4 {
		goto aO
	}
	m.StepsLeft = b - 1
	dY = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cu = dY
aP:
	m.StepsLeft = b - 1
	Fn2893(m, c+120, c+124, base.I32_extend8_s(cu))
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
l:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dz == 5 {
		goto aQ
	}
	m.StepsLeft = b - 1
	es = Fn4724(m, d)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = dB
	B = es
aR:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ce
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(ce)
	if aT != 0 {
		R = 6
		goto p
	}
	if z < 54 {
		goto aS
	}
	cf = 53
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	m.StepsLeft = b - 1
	Fn24279(m, 0, 8, 8475461, c+48)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	R = cf
p:
	if base.F64_ne(B, B) != 0 {
		goto aT
	}
	if base.F64_eq(base.F64_abs(B), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aU
	}
	I = al & 255
	switch I - 69 {
	case 0, 1:
		goto q
	case 2, 3:
		goto r
	default:
	}
	a1 = 0
	switch I - 101 {
	case 0, 1:
		goto q
	case 2, 3:
		goto r
	default:
		a4 = a1
		a5 = a1
		a6 = a1
	}
s:
	ct = 0
	m.StepsLeft = b - 1
	Fn2894(m, c+120, c+124, a4, o, ct, base.I32_extend8_s(f), k, a5, a6, ct, q)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	h = e
	i = g
	goto b
L:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dt == 4 {
		goto aV
	}
	m.StepsLeft = b - 1
	dv = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b8 = dv
aW:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(b9)
	ai = b8
	aj = b9
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 10
	cb = base.I32_div_u_s(ai, ca)
	dx = cb*246 + ai + 48
	*(*uint8)(unsafe.Add(a, uint32(c+aj+642))) = uint8(dx)
	aX = aj - 1
	if uint32(ai) < uint32(ca) {
		goto aY
	}
	if aj != -498 {
		ai = cb
		aj = aX
		goto aX
	}
aY:
	if k != 0 {
		goto aZ
	}
	cc = 32
a0:
	if f&255 == 48 {
		goto a1
	}
	cd = f
a2:
	ak = 0
	m.StepsLeft = b - 1
	Fn2894(m, c+120, c+124, c+aX+643, o, 0, base.I32_extend8_s(cd), k, ak-aX, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	h = e
	i = g
	goto b
I:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dm == 4 {
		goto a3
	}
	m.StepsLeft = b - 1
	do = Fn4713(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Q = do
a4:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(dq)
	b2 = Q >> 31
	af = Q ^ b2 - b2
	ag = 498
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 10
	b4 = base.I32_div_u_s(af, b3)
	dr = b4*246 + af + 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+ag))) = uint8(dr)
	ah = ag - 1
	if uint32(af) < uint32(b3) {
		goto a6
	}
	if 2 < uint32(ag+1) {
		af = b4
		ag = ah
		goto a5
	}
a6:
	if Q < 0 {
		goto a7
	}
	if q == 0 {
		goto a8
	}
	b5 = 43
a9:
	*(*uint8)(unsafe.Add(a, uint32(c+144+ah))) = uint8(b5)
	aW = ah
ba:
	if k != 0 {
		goto bb
	}
	b6 = 32
bc:
	if f&255 == 48 {
		goto bd
	}
	b7 = f
be:
	m.StepsLeft = b - 1
	Fn2894(m, c+120, c+124, c+144+aW, o, 0, base.I32_extend8_s(b7), k, 499-aW, int32(uint32(Q)>>31), 0, q)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	h = e
	i = g
	goto b
K:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if de == 6 {
		goto bf
	}
	m.StepsLeft = b - 1
	bZ = Fn4725(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	H = bZ
	aV = bZ
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b0 = 0
	m.StepsLeft = b - 1
	Fn2894(m, c+120, c+124, aV+16, o, z, base.I32_extend8_s(f), k, dh, b0, v, b0)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if H == 0 {
		h = e
		i = g
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if dj&64 != 0 {
		h = e
		i = g
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = dk - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = b1
	if b1 != 0 {
		h = e
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, H)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bf:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	H = 0
	aV = df
	goto bg
a3:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = dn
	goto a4
a7:
	b5 = 45
	goto a9
a8:
	aW = ah + 1
	goto ba
bb:
	b6 = f
	goto bc
bd:
	b7 = b6
	goto be
aV:
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = du
	goto aW
aZ:
	cc = f
	goto a0
a1:
	cd = cc
	goto a2
aQ:
	er = *(*float64)(unsafe.Add(a, uint32(d)))
	al = ae
	B = er
	goto aR
aS:
	R = z
	goto p
aT:
	cg = 3
	aY = 0
	m.StepsLeft = b - 1
	Fn2894(m, c+120, c+124, 8862322, cg, aY, base.I32_extend8_s(f), k, cg, aY, aY, q)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = e
	i = g
	goto b
aU:
	aZ = base.F64_lt(B, float64(0))
	if aZ != 0 {
		goto bh
	}
	ch = 8883176
bi:
	if aZ != 0 {
		goto bj
	}
	a0 = 3
bk:
	ci = 0
	m.StepsLeft = b - 1
	Fn2894(m, c+120, c+124, ch, a0, ci, base.I32_extend8_s(f), k, a0, aZ, ci, q)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bh:
	ch = 8883175
	goto bi
bj:
	a0 = 4
	goto bk
k:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = an
	a4 = a2
	a5 = an
	a6 = a3
	goto s
r:
	cn = 1
	if uint32(R) <= uint32(cn) {
		goto bl
	}
	co = R
bm:
	if al&223 == 71 {
		goto bn
	}
	cp = 46
bo:
	if uint32(I) < 73 {
		goto bp
	}
	cq = 101
bq:
	m.StepsLeft = b - 1
	cr = Fn327(m, B, co, base.I32_extend8_s(cp), cq, ar)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dR)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs == 45 {
		goto br
	}
	if q == 0 {
		am = cr
		goto t
	}
	dT = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dT)
	am = c + 144
t:
	m.StepsLeft = b - 1
	dU = Fn24553(m, am)
	a = m.M
	b = m.StepsLeft
	a2 = am
	a3 = base.B2i32(cs == 45)
	an = dU
	goto k
q:
	dF = base.B2i32(I == 102)
	if I == 102 {
		goto bs
	}
	cj = al
bt:
	if I == 102 {
		goto bu
	}
	ck = 46
bv:
	m.StepsLeft = b - 1
	dI = Fn898(m, base.I32_extend8_s(cj), B, 0, R, base.I32_extend8_s(ck), c+139, ar, c+140)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+139)))
	if dK == 1 {
		goto bw
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if q == 0 {
		goto bx
	}
	dN = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dN)
	a2 = c + 144
	a3 = 0
	an = cm + 1
	goto k
bs:
	cj = 70
	goto bt
bu:
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	ck = dH
	goto bv
bw:
	dL = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dL)
	cl = 1
	dM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a2 = c + 144
	a3 = cl
	an = dM + cl
	goto k
bx:
	a4 = dI
	a5 = cm
	a6 = 0
	goto s
bl:
	co = cn
	goto bm
bn:
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	cp = dP
	goto bo
bp:
	cq = 69
	goto bq
br:
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dS)
	am = ar
	goto t
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = dX
	goto aP
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = d2
	goto aN
aK:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = d7
	goto aL
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = ec
	goto aJ
aG:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = eh
	goto aH
}
func Fn5032(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, v, w, x, j, d, f, k, g, l, n, y, h, o, p int32
	var q, e, i, z, r, A, s, t, B, C, D, E, F, G, H int32
	c = *(*int32)(unsafe.Add(b, _consts[1]))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u != 0 {
		goto b
	}
	j = 8
	if uint32(l0) <= uint32(j) {
		goto c
	}
	d = l0
d:
	if uint32(l0) <= 3072 {
		goto e
	}
	if uint32(l0) <= 2093056 {
		goto f
	}
	m.StepsLeft = a - 1
	F = Fn4996(m, c, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return F
b:
	v = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return w
	}
a:
	m.StepsLeft = a
	return 0
c:
	d = j
	goto d
g:
	m.StepsLeft = a - 1
	Fn4981(m, 8762133)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = d - 1
	if uint32(l0) <= 64 {
		goto h
	}
	k = base.I32_clz(f)
	g = int32(uint32(f)>>(uint(29-k)%32)) - k<<2 + 104
i:
	l = g << 2
	n = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = n + y
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(h) < uint32(o) {
		goto j
	}
	p = h
k:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	q = c + l + 20
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	if e != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	B = Fn4994(m, c, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
h:
	g = int32(uint32(f) >> 3)
	goto i
j:
	p = o
	goto k
l:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(q))) = i
	m.StepsLeft = a
	return e
m:
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	r = e + n - 4
	A = *(*int32)(unsafe.Add(b, uint32(r)))
	s = z ^ (A ^ r)
	t = 16711935
	if i != base.I32_rotr(s&t, int32(8))|base.I32_rotr(s, int32(24))&t {
		goto g
	}
	goto n
f:
	m.StepsLeft = a - 1
	D = Fn4995(m, c, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
}
func Fn7687(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ek, el, em, en, eo, p, bN, bO, aJ, O, ep, h, aK, bP, eq int32
	var q, bQ, bR, bS, bT, aa, aL, er, es, et, aw, eu, ev, ew, ex, bU int32
	var bV, P, Q, bW, bX, ab, aM, ey, ez, eA, ax, bY, eB, bZ, eC, eD int32
	var b0, aN, b1, aO, aP, b2, b3, aQ, aR, b4, ac, aS, s, eE, ay, eF int32
	var eG, eH, eI, aT, eJ, eK, eL, x, K, aU, aV, aW, eM, eN, eO, L int32
	var aX, eP, aY, eQ, b5, eR, eS, aZ, b6, eT, b7, a0, a1, b8, b9, a2 int32
	var eU, ca, a3, a4, cb, cc, cd, N, a5, ce, eV, cf, cg, E, f, g int32
	var ch, eW, F, ci, G, eX, t, eY, R, eZ, cj, e0, ck, ad, a6, a7 int32
	var e1, e2, e3, ae, cl, e4, cm, cn, af, co, a8, a9, e5, e6, e7, az int32
	var aA, ag, e8, e9, cp, fa, cq, cr, ba, fb, cs, fc, fd, fe, ct, cu int32
	var ah, bb, bc, ff, fg, fh, aB, bd, fi, cv, fj, fk, fl, cw, cx, cy int32
	var cz, fm, cA, aC, fn, fo, be, cB, cC, fp, cD, cE, fq, fr, cF, cG int32
	var fs, cH, ft, cI, fu, cJ, ai, bf, bg, fv, fw, fx, u, fy, cK, fz int32
	var fA, cL, fB, fC, S, fD, fE, fF, fG, fH, fI, fJ, y, fK, cM, fL int32
	var cN, aj, bh, fM, fN, fO, T, cO, cP, fP, cQ, ak, bi, bj, fQ, fR int32
	var fS, al, fT, fU, cR, bk, fV, cS, fW, fX, fY, cT, cU, cV, cW, fZ int32
	var cX, cY, cZ, f0, c0, f1, U, f2, f3, f4, f5, f6, f7, c1, f8, c2 int32
	var c3, c4, f9, c5, c6, ga, gb, gc, gd, v, ge, bl, bm, z, bn, gf int32
	var gg, gh, am, gi, gj, c7, gk, gl, c8, bo, gm, c9, da, gn, db, dc int32
	var dd, an, w, gp, bp, bq, A, br, gq, gr, gs, ao, gt, de, gu, gv int32
	var df, bs, gw, dg, dh, gx, di, dj, dk, aD, dl, aE, gy, bt, gz, gA int32
	var gB, gC, dm, dn, do, dp, H, dq, d, dr, e, o, ds, I, dt, ap int32
	var bu, du, bv, gD, dv, dw, gE, gF, gG, gH, gI, J, gJ, gK, V, dx int32
	var dy, dz, gL, dA, aq, bw, bx, gM, gN, gO, ar, gP, dB, by, gQ, dC int32
	var gR, gS, gT, gU, gV, gW, gX, dD, dE, gY, dF, dG, gZ, dH, dI, W int32
	var g0, bz, g1, dJ, g2, g3, aF, g4, dK, as, bA, g5, g6, g7, bB, g8 int32
	var g9, dL, ha, dM, hb, dN, at, bC, hc, hd, he, aG, hf, X, bD, hg int32
	var bE, hh, hi, hj, aH, dO, hk, hl, au, hm, hn, ho, hp, dP, hq, hr int32
	var Y, dQ, bF, hs, bG, dR, ht, hu, dS, hv, hw, bH, dT, hx, hy, dU int32
	var hz, dV, hA, hB, r, hC, hD, dW, hE, bI, hF, dX, dY, dZ, d0, d1 int32
	var hG, i, j, k, l, hH, d2, d3, d4, d5, hI, c, B, C, D, hJ int32
	var bJ, d6, d7, hK, d8, Z, d9, bK, bL, hL, hM, hN, aI, hO, ea, eb int32
	var hP, hQ, hR, bM, ec, ed, hS, ee, hT, hU, hV, hW, hX, ef, hY, hZ int32
	var h0, av, eg, eh, h1, h2, ei, h3, h4, h5, ej, h6 int32
	_ = eu
	n = 0
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ek != 0 {
		av = 1
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if el == 0 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	en = Fn6275(m, em, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 0 {
		goto i
	}
	eg = l0
	eh = 524303
U:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8407374)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	ei = 0
	m.StepsLeft = b - 1
	Fn11755(m, 11, eh, ei, ei)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+96)) = 17
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8407374)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	ej = 0
	m.StepsLeft = b - 1
	Fn11755(m, 11, 786691, ej, ej)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return av
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	O = 0
	ep = m.G0
	h = ep - 16
	m.G0 = h
	aK = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	bP = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(bP))) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	if p == O {
		goto V
	}
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	q = eq
W:
	if q <= 0 {
		c = l0
		B = O
		C = h
		D = n
		goto d
	}
	if q != 1 {
		goto X
	}
	ce = n
Y:
	m.StepsLeft = b - 1
	Fn7655(m, ce)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	dY = l0
	dZ = h
	d0 = n
Z:
	c = dY
	B = 1
	C = dZ
	D = d0
d:
	m.G0 = C + 16
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if hJ != 0 {
		goto aa
	}
ab:
	switch B + 2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		eg = c
		eh = 524299
		goto U
	case 3:
		goto ae
	default:
		goto j
	}
a:
	m.StepsLeft = b
	return 0
V:
	q = -1
	goto W
k:
	m.StepsLeft = b - 1
	Fn7655(m, d3)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	c = d2
	B = -2
	C = d4
	D = d5
	goto d
b:
	m.StepsLeft = b - 1
	Fn7655(m, j)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	c = i
	B = 0
	C = k
	D = l
	goto d
l:
	m.StepsLeft = b - 1
	Fn7645(m, d1)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	i = E
	j = g
	k = F
	l = G
	goto b
c:
	if o+12 == J {
		goto af
	}
ag:
	if r != 0 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	if ds != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(dt))) = d
	dY = H
	dZ = o
	d0 = I
	goto Z
m:
	r = 0
	goto c
aj:
	hB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hB | 2
	goto m
ak:
	m.StepsLeft = b - 1
	Fn7645(m, aT)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	i = l0
	j = s
	k = h
	l = n
	goto b
n:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cg < 2 {
		goto al
	}
	E = l0
	f = cf
	g = N
	ch = 1
	eW = bO
	F = h
	ci = a5
	G = n
	eX = aK
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = f + 16
	eY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	R = Fn7653(m, eY)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if cj == 0 {
		goto an
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = e0
ao:
	if 0 < ck {
		goto ap
	}
aq:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if ft&2 != 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cI == 0 {
		goto ar
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = fu
as:
	if 0 < cJ {
		goto at
	}
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c6 == 0 {
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	gb = Fn7644(m, t, ga, c6, g, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
o:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if gd&4 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if v == 0 {
		goto av
	}
	ge = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = ge
aw:
	if bl <= 0 {
		goto p
	}
	bm = bl + 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = bm - 2
	bn = 0
	if base.B2i32(v == bn)|base.B2i32(z < bn) != 0 {
		am = bn
		goto q
	}
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	if gf <= z {
		am = 0
		goto q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+z<<2)))
	am = gh
q:
	gi = *(*int32)(unsafe.Add(a, uint32(am)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if gj&3 != 0 {
		goto ay
	}
az:
	dc = 1
	dd = bm - dc
	if uint32(dc) < uint32(dd) {
		bm = dd
		goto ax
	}
p:
	an = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(an-12)))
	if w == 0 {
		goto aA
	}
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = gp
aB:
	if 0 < bp {
		goto aC
	}
aD:
	aD = an - 16
	dl = an - 8
	aE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if aE != 0 {
		goto aE
	}
aF:
	gB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aD != gB {
		an = aD
		goto r
	}
	m.StepsLeft = b - 1
	Fn7655(m, g)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if ci != 0 {
		goto aG
	}
	dm = 1
aH:
	c = E
	B = dm
	C = F
	D = G
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(bP))) = 1
	if ac&2 != 0 {
		d2 = l0
		d3 = N
		d4 = h
		d5 = n
		goto k
	}
	goto n
X:
	if aJ&1024 != 0 {
		goto aJ
	}
	bQ = q
aK:
	if aJ&512 != 0 {
		goto aL
	}
	bR = q
aM:
	if aJ&256 != 0 {
		goto aN
	}
	bS = q
aO:
	bT = q - 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bT - 1
	aL = 0
	if base.B2i32(p == aL)|base.B2i32(aa < aL) != 0 {
		aw = aL
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if er <= aa {
		aw = 0
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(p)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es+aa<<2)))
	aw = et
s:
	m.StepsLeft = b - 1
	eu = Fn7935(m, aw, -1, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ew = Fn7653(m, aw)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		c = l0
		B = O
		C = h
		D = n
		goto d
	}
	if 0 < aa {
		bT = aa
		goto aP
	}
	bU = 1
	bV = q - bU
	P = bU
	Q = bS
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 0
	if P&2 != 0 {
		goto aR
	}
	bX = bW
aS:
	if bX == 0 {
		goto aT
	}
	aR = P
	b4 = Q
aU:
	if b4 != 0 {
		goto aV
	}
	ac = aR | 4
aW:
	if ac&1 != 0 {
		goto aX
	}
	N = 0
aY:
	a5 = ac & 4
	if a5 != 0 {
		goto aI
	}
	if ac&2 == 0 {
		goto n
	}
	ce = N
	goto Y
aJ:
	bQ = 0
	goto aK
aL:
	bR = 0
	goto aM
aN:
	bS = 0
	goto aO
aR:
	bX = base.B2i32(Q <= bW)
	goto aS
aT:
	ab = bV - 1
	aM = 0
	if base.B2i32(p == aM)|base.B2i32(ab < aM) != 0 {
		ax = aM
		goto t
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	if ey <= ab {
		ax = 0
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+ab<<2)))
	ax = eA
t:
	m.StepsLeft = b - 1
	bY = Fn7942(m, ax)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if bY&2048 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bZ = Fn7653(m, ax)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if P&1 != 0 {
		goto a0
	}
	aN = P
a1:
	if 0 < Q {
		goto a2
	}
	aQ = Q
a3:
	if 0 < ab {
		bV = ab
		P = aN
		Q = aQ
		goto aQ
	}
	aR = aN
	b4 = aQ
	goto aU
aZ:
	c = l0
	B = -1
	C = h
	D = n
	goto d
a0:
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if eD != 0 {
		goto a4
	}
	b0 = 2
a5:
	aN = b0
	goto a1
a4:
	b0 = P
	goto a5
a2:
	b1 = 1
	aO = Q + int32(uint32(bY)>>5)&b1 - b1
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if aP < aO {
		goto a6
	}
	b2 = aO
a7:
	if aP < 0 {
		goto a8
	}
	b3 = b2
a9:
	aQ = b3
	goto a3
a6:
	b2 = aP
	goto a7
a8:
	b3 = aO
	goto a9
aV:
	ac = aR
	goto aW
aX:
	aS = 0
	m.StepsLeft = b - 1
	s = Fn11758(m, 32, 9076928, aS)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if s == 0 {
		c = l0
		B = aS
		C = h
		D = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1000
	m.StepsLeft = b - 1
	ay = Fn11758(m, q<<4, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ay
	if ay == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	m.StepsLeft = b - 1
	eH = Fn6573(m, 746)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn7646(m, 0, eH, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if aT == 0 {
		i = l0
		j = s
		k = h
		l = n
		goto b
	}
	m.StepsLeft = b - 1
	eK = Fn7644(m, ay, aT, 0, s, 1)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		goto ak
	}
	x = ay + 28
	K = q - 2
	aU = bQ
	aV = bR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 0
	if base.B2i32(p == aW)|base.B2i32(K < aW) != 0 {
		L = aW
		goto u
	}
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if eM <= K {
		L = 0
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+K<<2)))
	L = eO
u:
	m.StepsLeft = b - 1
	aX = Fn7942(m, L)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn7653(m, L)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+112))
	*(*int32)(unsafe.Add(a, uint32(L)+112)) = b5 + 1
	if base.B2i32(0 < b5) == 0 {
		i = l0
		j = s
		k = h
		l = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x-12))) = L
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eR == 0 {
		goto bc
	}
bd:
	if aV == 0 {
		goto be
	}
	b7 = 1
	a0 = aV + int32(uint32(aX)>>5)&b7 - b7
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if a1 < a0 {
		goto bf
	}
	b8 = a0
bg:
	if a1 < 0 {
		goto bh
	}
	b9 = b8
bi:
	a2 = b9
v:
	if aU == 0 {
		goto bj
	}
	ca = 1
	a3 = aU + int32(uint32(aX)>>5)&ca - ca
	a4 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if a4 < a3 {
		goto bk
	}
	cb = a3
bl:
	if a4 < 0 {
		goto bm
	}
	cc = cb
bn:
	cd = cc
bo:
	if 0 < K {
		x = x + 16
		K = K - 1
		aU = cd
		aV = a2
		goto bb
	}
	N = s
	goto aY
ba:
	m.StepsLeft = b - 1
	Fn11761(m, s, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	c = l0
	B = aS
	C = h
	D = n
	goto d
bc:
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eS | 512
	goto bd
be:
	aZ = 0
	if aX&32 != 0 {
		goto bp
	}
	b6 = aZ
bq:
	if b6 != 0 {
		a2 = aZ
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eT | 512
	a2 = aZ
	goto v
bp:
	b6 = K
	goto bq
bf:
	b8 = a1
	goto bg
bh:
	b9 = a0
	goto bi
bj:
	eU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eU | 1024
	cd = 0
	goto bo
bk:
	cb = a4
	goto bl
bm:
	cc = a3
	goto bn
w:
	ap = d + 20
	bu = *(*int32)(unsafe.Add(a, uint32(dq+dr<<4-8)))
	if bu == 0 {
		J = ap
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if du == 0 {
		goto br
	}
	dv = du
bs:
	dw = o + 12
	m.StepsLeft = b - 1
	gE = Fn6272(m, dv, bu)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if 0 <= gE {
		J = dw
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	gH = Fn6275(m, gG, bu)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == 0 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	J = dw
x:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gJ < 2 {
		goto y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = gK
	dx = 1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dy == 0 {
		goto y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if dz == 0 {
		goto bu
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = gL
bv:
	if 0 < dA {
		goto bw
	}
bx:
	dG = dx + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dG < gZ {
		V = V + 16
		dx = dG
		goto bt
	}
y:
	dH = o + 12
	if dH == J {
		goto by
	}
	dI = ap
bz:
	W = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.StepsLeft = b - 1
	Fn6282(m, W)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	bz = 0
	if e == bz {
		goto bA
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = g1
bB:
	if dJ <= 0 {
		r = bz
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g2+g3<<4-8)))
	if e == 0 {
		goto bC
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = g4
bD:
	if 0 < dK {
		goto bE
	}
bF:
	if e == 0 {
		goto bG
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	dN = hb
bH:
	if dN <= 0 {
		r = bz
		goto c
	}
	at = 0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 0
	if base.B2i32(e == bC)|base.B2i32(at < bC) != 0 {
		aG = bC
		goto z
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if hc <= at {
		aG = 0
		goto z
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	he = *(*int32)(unsafe.Add(a, uint32(hd+at<<2)))
	aG = he
z:
	hf = m.G0
	X = hf - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = X + 16
	m.StepsLeft = b - 1
	bD = Fn6272(m, W, X+4)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	bE = 0
	if base.B2i32(W == bE)|base.B2i32(bD < bE) != 0 {
		aH = bE
		goto A
	}
	hh = *(*int32)(unsafe.Add(a, uint32(W)))
	if hh <= bD {
		aH = 0
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+bD<<2)))
	aH = hj
A:
	m.G0 = X + 32
	if aH != 0 {
		Y = aH
		goto B
	}
	if aF == 0 {
		goto C
	}
	dO = 1
	hk = *(*int32)(unsafe.Add(a, uint32(aF)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.StepsLeft = b - 1
	au = Fn7646(m, 0, aG, hl&16)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if au == 0 {
		r = dO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 12
	hn = *(*int32)(unsafe.Add(a, uint32(aF)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	dP = Fn7644(m, 0, au, hp, d, 1)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if dP != 0 {
		Y = dP
		goto B
	}
	m.StepsLeft = b - 1
	Fn7645(m, au)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	r = dO
	goto c
al:
	H = l0
	dq = cf
	d = N
	dr = cg
	e = bO
	o = h
	ds = a5
	I = n
	dt = aK
	goto w
bJ:
	H = E
	dq = dn
	d = g
	dr = dp
	e = eW
	o = F
	ds = ci
	I = G
	dt = eX
	goto w
an:
	ck = -1
	goto ao
ap:
	ad = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a7 = 0
	if base.B2i32(a6 == a7)|base.B2i32(ad < a7) != 0 {
		ae = a7
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e1 <= ad {
		ae = 0
		goto D
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+ad<<2)))
	ae = e3
D:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cl == 0 {
		goto bL
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = e4
bM:
	if 0 < cm {
		goto bN
	}
bO:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cE == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	fq = Fn7644(m, t, ae, cE, g, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
E:
	cF = ad + 1
	cG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if cG == 0 {
		goto bP
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = fs
bQ:
	if cF < cH {
		ad = cF
		goto bK
	}
	goto aq
bL:
	cm = -1
	goto bM
bN:
	cn = 0
	af = cn
	co = cn
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = 0
	if base.B2i32(a8 == a9)|base.B2i32(af < a9) != 0 {
		az = a9
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e5 <= af {
		az = 0
		goto F
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+af<<2)))
	az = e7
F:
	aA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(az)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if e8&4 != 0 {
		goto G
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if e9&3 == 0 {
		goto G
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cp == 0 {
		goto bS
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fa
bT:
	if 0 < cq {
		goto bU
	}
	aC = 0
g:
	if aC != 0 {
		goto bV
	}
	be = co
bW:
	cB = af + 1
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cC == 0 {
		goto bX
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = fp
bY:
	if cB < cD {
		af = cB
		co = be
		goto bR
	}
	if be != 0 {
		goto E
	}
	goto bO
bU:
	ah = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bc = 0
	if base.B2i32(bb == bc)|base.B2i32(ah < bc) != 0 {
		aB = bc
		goto H
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ff <= ah {
		aB = 0
		goto H
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+ah<<2)))
	aB = fh
H:
	bd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cv = bd - fi
	if cv != 0 {
		goto b0
	}
	if bd == 0 {
		goto b1
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	fl = Fn24540(m, fj, fk, bd)
	a = m.M
	b = m.StepsLeft
	cw = fl
b2:
	cx = cw
b3:
	if cx == 0 {
		goto b4
	}
	cy = ah + 1
	cz = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cz == 0 {
		goto b5
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = fm
b6:
	if cy < cA {
		ah = cy
		goto bZ
	}
	aC = 0
	goto g
G:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cs = ba - fb
	if cs != 0 {
		goto b7
	}
	if ba == 0 {
		goto b8
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	fe = Fn24540(m, fc, fd, ba)
	a = m.M
	b = m.StepsLeft
	ct = fe
b9:
	cu = ct
ca:
	aC = base.B2i32(cu == 0)
	goto g
bS:
	cq = -1
	goto bT
b7:
	ct = cs
	goto b9
b8:
	cu = 0
	goto ca
b4:
	aC = 1
	goto g
b0:
	cw = cv
	goto b2
b1:
	cx = 0
	goto b3
b5:
	cA = -1
	goto b6
bV:
	m.StepsLeft = b - 1
	fn = Fn7644(m, t, ae, az, g, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
	be = 1
	goto bW
bX:
	cD = -1
	goto bY
bP:
	cH = -1
	goto bQ
ar:
	cJ = -1
	goto as
at:
	ai = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = 0
	if base.B2i32(bf == bg)|base.B2i32(ai < bg) != 0 {
		u = bg
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fv <= ai {
		u = 0
		goto I
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+ai<<2)))
	u = fx
I:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if fy&4 == 0 {
		goto cc
	}
cd:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fA != 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	fB = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.StepsLeft = b - 1
	S = Fn7646(m, 0, fB, fC&16)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if S == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = fG | 4
	m.StepsLeft = b - 1
	fH = Fn7644(m, t, S, u, g, 1)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH == 0 {
		d1 = S
		goto l
	}
f:
	c3 = ai + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c4 == 0 {
		goto ce
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = f9
cf:
	if c3 < c5 {
		ai = c3
		goto cb
	}
	goto au
cg:
	fJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	y = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if y == 0 {
		goto ch
	}
	fK = *(*int32)(unsafe.Add(a, uint32(y)))
	cM = fK
ci:
	if fJ == cM {
		goto f
	}
	if y == 0 {
		goto cj
	}
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	cN = fL
ck:
	if cN <= 0 {
		goto f
	}
	aj = 0
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 0
	if base.B2i32(y == bh)|base.B2i32(aj < bh) != 0 {
		T = bh
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if fM <= aj {
		T = 0
		goto J
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+aj<<2)))
	T = fO
J:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cP == cO {
		goto cm
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fP
cn:
	if 0 < cQ {
		goto co
	}
cp:
	cY = 0
cq:
	if cY == 0 {
		goto cr
	}
cs:
	c1 = aj + 1
	if y == 0 {
		goto ct
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = f8
cu:
	if c1 < c2 {
		aj = c1
		goto cl
	}
	goto f
cc:
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fz&1 != 0 {
		goto cg
	}
	goto cd
ch:
	cM = -1
	goto ci
cj:
	cN = -1
	goto ck
cm:
	cQ = -1
	goto cn
co:
	ak = cO
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = 0
	if base.B2i32(bi == bj)|base.B2i32(ak < bj) != 0 {
		al = bj
		goto K
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fQ <= ak {
		al = 0
		goto K
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+ak<<2)))
	al = fS
K:
	fT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if u == fT {
		goto cw
	}
cx:
	cV = ak + 1
	cW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cW == 0 {
		goto cy
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = fZ
cz:
	if cV < cX {
		ak = cV
		goto cv
	}
	goto cp
cw:
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	cR = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cS = bk - fV
	if cS != 0 {
		goto cA
	}
	if bk == 0 {
		goto cB
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	fY = Fn24540(m, fW, fX, bk)
	a = m.M
	b = m.StepsLeft
	cT = fY
cC:
	cU = cT
cD:
	if cU == 0 {
		cY = al
		goto cq
	}
	goto cx
cA:
	cT = cS
	goto cC
cB:
	cU = 0
	goto cD
cy:
	cX = -1
	goto cz
cr:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if T != 0 {
		goto cE
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = f0
cF:
	f1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.StepsLeft = b - 1
	U = Fn7646(m, 0, c0, f1&16)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if U == 0 {
		i = E
		j = g
		k = F
		l = G
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(R)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f5 | 4
	m.StepsLeft = b - 1
	f6 = Fn7644(m, t, U, u, g, 1)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		d1 = U
		goto l
	}
	goto cs
cE:
	c0 = T
	goto cF
ct:
	c2 = -1
	goto cu
ce:
	c5 = -1
	goto cf
av:
	bl = -1
	goto aw
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = gk - 1
	m.StepsLeft = b - 1
	Fn11761(m, am, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	c8 = 0
	if base.B2i32(v == c8)|base.B2i32(z < c8) != 0 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if bo <= z {
		goto L
	}
	gm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c9 = gm + z<<2
	if bo-1 != z {
		goto cG
	}
	db = z
cH:
	*(*int32)(unsafe.Add(a, uint32(v))) = db
L:
	goto az
cG:
	da = (bo + (z ^ -1)) << 2
	if da != 0 {
		goto cI
	}
cJ:
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	db = gn - 1
	goto cH
cI:
	base.MemoryCopy(m, c9, c9+4, da)
	goto cJ
cK:
	do = ch + 1
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if do < dp {
		f = t
		ch = do
		goto am
	}
	goto bJ
aA:
	bp = -1
	goto aB
aC:
	bq = bp + 1
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = bq - 2
	br = 0
	if base.B2i32(w == br)|base.B2i32(A < br) != 0 {
		ao = br
		goto M
	}
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if gq <= A {
		ao = 0
		goto M
	}
	gr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+A<<2)))
	ao = gs
M:
	gt = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if gt == 0 {
		goto cM
	}
cN:
	dj = 1
	dk = bq - dj
	if uint32(dj) < uint32(dk) {
		bq = dk
		goto cL
	}
	goto aD
cM:
	de = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(de)+8))
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = gu - 1
	m.StepsLeft = b - 1
	Fn11761(m, ao, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	df = 0
	if base.B2i32(w == df)|base.B2i32(A < df) != 0 {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if bs <= A {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dg = gw + A<<2
	if bs-1 != A {
		goto cO
	}
	di = A
cP:
	*(*int32)(unsafe.Add(a, uint32(w))) = di
N:
	goto cN
cO:
	dh = (bs + (A ^ -1)) << 2
	if dh != 0 {
		goto cQ
	}
cR:
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	di = gx - 1
	goto cP
cQ:
	base.MemoryCopy(m, dg, dg+4, dh)
	goto cR
cS:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dn != aD {
		an = aD
		goto r
	}
	goto cK
aE:
	gy = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if gy != 0 {
		goto cS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bt != 0 {
		goto cT
	}
cU:
	m.StepsLeft = b - 1
	Fn11761(m, aE, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	goto aF
cT:
	gz = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = gz - 1
	goto cU
aG:
	dm = -2
	goto aH
br:
	m.StepsLeft = b - 1
	bv = Fn6267(m, 3558)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bv
	if bv == 0 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	dv = bv
	goto bs
bu:
	dA = -1
	goto bv
bw:
	aq = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bx = 0
	if base.B2i32(bw == bx)|base.B2i32(aq < bx) != 0 {
		ar = bx
		goto O
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if gM <= aq {
		ar = 0
		goto O
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN+aq<<2)))
	ar = gO
O:
	gP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if gP != dy {
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if dB == 0 {
		goto cW
	}
	dC = dB
cX:
	m.StepsLeft = b - 1
	gR = Fn6272(m, dC, ar)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if 0 <= gR {
		goto h
	}
	gT = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	gU = Fn6275(m, gT, ar)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU != 0 {
		goto h
	}
cY:
	if J != o+12 {
		i = H
		j = d
		k = o
		l = I
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn6263(m, gW)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	i = H
	j = d
	k = o
	l = I
	goto b
h:
	dD = aq + 1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if dE == 0 {
		goto cZ
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = gY
c0:
	if dD < dF {
		aq = dD
		goto cV
	}
	goto bx
cW:
	m.StepsLeft = b - 1
	by = Fn6267(m, 3558)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by == 0 {
		goto cY
	}
	dC = by
	goto cX
cZ:
	dF = -1
	goto c0
by:
	dI = dH
	goto bz
bA:
	dJ = -1
	goto bB
bC:
	dK = -1
	goto bD
bE:
	as = 0
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 0
	if base.B2i32(e == bA)|base.B2i32(as < bA) != 0 {
		bB = bA
		goto P
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g5 <= as {
		bB = 0
		goto P
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+as<<2)))
	bB = g7
P:
	m.StepsLeft = b - 1
	g8 = Fn6583(m, bB)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 746 {
		goto aj
	}
	dL = as + 1
	if e == 0 {
		goto c2
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = ha
c3:
	if dL < dM {
		as = dL
		goto c1
	}
	goto bF
c2:
	dM = -1
	goto c3
bG:
	dN = -1
	goto bH
C:
	dU = at + 1
	if e == 0 {
		goto c4
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = hz
c5:
	if dU < dV {
		at = dU
		goto bI
	}
	goto m
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dQ != 0 {
		dS = dQ
		goto Q
	}
	m.StepsLeft = b - 1
	bF = Fn6267(m, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bF
	if bF != 0 {
		dS = bF
		goto Q
	}
	bG = 1
	dR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dR == 0 {
		r = bG
		goto c
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if ht&8 == 0 {
		r = bG
		goto c
	}
	m.StepsLeft = b - 1
	Fn11761(m, Y, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	r = bG
	goto c
Q:
	m.StepsLeft = b - 1
	hv = Fn6275(m, dS, Y)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv != 0 {
		goto C
	}
	bH = 1
	dT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dT == 0 {
		r = bH
		goto c
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if hx&8 == 0 {
		r = bH
		goto c
	}
	m.StepsLeft = b - 1
	Fn11761(m, Y, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	r = bH
	goto c
c4:
	dV = -1
	goto c5
af:
	m.StepsLeft = b - 1
	Fn6263(m, W)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto ag
ah:
	if d != 0 {
		goto c6
	}
	bI = 0
c7:
	if bI == 0 {
		goto c8
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bI)))
	dX = hF
c9:
	if dX <= 0 {
		d2 = H
		d3 = d
		d4 = o
		d5 = I
		goto k
	}
	goto ai
c6:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if hD&2 != 0 {
		goto da
	}
	dW = 24
db:
	hE = *(*int32)(unsafe.Add(a, uint32(d+dW)))
	bI = hE
	goto c7
da:
	dW = 20
	goto db
c8:
	dX = -1
	goto c9
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bJ == 0 {
		goto R
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if d6 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6 - 1
R:
	goto ab
ae:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+21)))
	if hX&8 != 0 {
		goto dc
	}
S:
	av = 1
	goto e
ac:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 43
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	hU = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, 0, c)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	m.StepsLeft = b
	return hU
ad:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d7 == 0 {
		goto dd
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = hK
de:
	if 0 < d8 {
		goto df
	}
dg:
	goto j
dd:
	d8 = -1
	goto de
df:
	Z = 0
	d9 = D
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bL = 0
	if base.B2i32(bK == bL)|base.B2i32(Z < bL) != 0 {
		aI = bL
		goto T
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if hL <= Z {
		aI = 0
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+Z<<2)))
	aI = hN
T:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+133)))
	ea = hO & 8
	if ea != 0 {
		goto di
	}
dj:
	if ea != 0 {
		goto dk
	}
	bM = d9
dl:
	ec = Z + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ed == 0 {
		goto dm
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = hS
dn:
	if ec < ee {
		Z = ec
		d9 = bM
		goto dh
	}
	if bM != 0 {
		av = 1
		goto e
	}
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 42
	eb = 0
	hP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	hQ = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, eb, c)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	if hQ == 0 {
		av = eb
		goto e
	}
	goto dj
dk:
	bM = 1
	goto dl
dm:
	ee = -1
	goto dn
dc:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ef
	hY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	hZ = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, 2, c)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ == 0 {
		av = ef
		goto e
	}
	goto S
	goto S
}
func Fn9218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, by, bz, L, aA, N, aB, an, bA, I, x, O, r, bB, Q, R int32
	var s, bC, S, bD, T, bE, U, bF, aC, bG, aD, aE, ao, bH, y, bI int32
	var V, bJ, bK, bL, bM, aF, aG, bN, aH, aI, ap, bO, z, bP, W, bQ int32
	var bR, bS, bT, aJ, aK, aq, bU, aL, aM, ar, bV, A, bW, X, bX, bY int32
	var bZ, b0, aN, as, aO, aP, aQ, aR, aS, aT, at, au, av, b1, aU, aV int32
	var Y, aW, aX, aY, aZ, a0, a1, Z, a2, a3, a4, aw, d, e, ax, f int32
	var c, g, h, i, j, k, l, b2, aa, B, b, b3, C, b4, D, b5 int32
	var E, F, b6, a5, b7, ab, b8, b9, ca, cb, a6, a7, cc, ac, cd, ce int32
	var cf, cg, a8, a9, J, K, ba, ch, ad, ci, cj, ck, cl, bb, bc, bd int32
	var be, bf, bg, bh, n, bi, bj, bk, bl, o, p, q, cm, ae, cn, co int32
	var cp, cq, bm, cr, af, cs, ct, cu, cv, bn, cw, ag, cx, cy, cz, cA int32
	var bo, bp, bq, br, cB, ah, cC, cD, cE, cF, bs, bt, ay, bu, bv, t int32
	var bw, u, ai, bx, v, w, G, H, aj, ak, al, am, P int32
	_ = b1
	az = 0
	by = base.I32_div_s(l1+256, int32(32))
	if base.B2i32(l0 == az)|base.B2i32(l2 == az) != 0 {
		P = -1
		goto a
	}
	if base.B2i32(l1 == 128)|base.B2i32(l1 == 256) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+272)) = by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	L = 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	N = 24
	aB = bz<<(uint(L)%32) | aA<<(uint(N)%32)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	I = 8
	x = aB | (an | bA<<(uint(I)%32))
	O = 2
	r = int32(uint32(l1-128) >> (uint(O) % 32))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	Q = x ^ bB
	R = 14
	s = 1020
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&s)+uint32(_consts[4])))
	S = 22
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(S)%32))&s)+uint32(_consts[5])))
	T = 6
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(T)%32))&s)+uint32(_consts[6])))
	U = 255
	bF = *(*int32)(unsafe.Add(a, uint32(Q&U<<(uint(O)%32))+uint32(_consts[7])))
	aC = bC ^ bD ^ bE ^ bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aE = bG<<(uint(L)%32) | aD<<(uint(N)%32)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	y = aE | (ao | bH<<(uint(I)%32))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	V = y ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(R)%32))&s)+uint32(_consts[4])))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&s)+uint32(_consts[5])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(T)%32))&s)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(V&U<<(uint(O)%32))+uint32(_consts[7])))
	aF = bJ ^ bK ^ bL ^ bM
	aG = aC ^ aF
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aI = bN<<(uint(L)%32) | aH<<(uint(N)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	z = aI | (ap | bO<<(uint(I)%32))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	W = z ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&s)+uint32(_consts[4])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&s)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&s)+uint32(_consts[6])))
	bT = *(*int32)(unsafe.Add(a, uint32(W&U<<(uint(O)%32))+uint32(_consts[7])))
	aJ = bQ ^ bR ^ bS ^ bT
	aK = aG ^ aJ
	aq = 16711935
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aM = bU<<(uint(L)%32) | aL<<(uint(N)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	A = aM | (ar | bV<<(uint(I)%32))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	X = A ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(R)%32))&s)+uint32(_consts[4])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&s)+uint32(_consts[5])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&s)+uint32(_consts[6])))
	b0 = *(*int32)(unsafe.Add(a, uint32(X&U<<(uint(O)%32))+uint32(_consts[7])))
	aN = bX ^ bY ^ bZ ^ b0 ^ aF
	as = aN ^ aJ
	aO = base.I32_rotl(aG^as, L)
	aP = aK<<(uint(I)%32)&-16711936 | int32(uint32(aK)>>(uint(I)%32))&aq ^ aO
	aQ = aP ^ as
	aR = aC ^ aN
	aS = base.I32_rotr(aR&aq, I) | base.I32_rotr(aR, N)&aq
	aT = aO ^ aS
	at = aQ ^ aT
	au = aS ^ aP
	av = 0
	b1 = base.B2i32(uint32(l1) < 129)
	if uint32(l1) < 129 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 16711935
	aW = 8
	aX = 24
	aY = base.I32_rotr(aV&Y, aW) | base.I32_rotr(aV, aX)&Y
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = base.I32_rotr(aZ&Y, aW) | base.I32_rotr(aZ, aX)&Y
	if uint32(l1) < 193 {
		aw = a0
		d = au
		e = at
		ax = aY
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = 16711935
	a2 = 8
	a3 = 24
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = a0
	d = au ^ (base.I32_rotr(a1&Z, a2) | base.I32_rotr(a1, a3)&Z)
	e = base.I32_rotr(a4&Z, a2) | base.I32_rotr(a4, a3)&Z ^ at
	ax = aY
b:
	f = 31
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = e<<(uint(f)%32) | int32(uint32(d)>>(uint(c)%32)) ^ y
	g = 29
	h = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = e<<(uint(g)%32) | int32(uint32(d)>>(uint(h)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = e<<(uint(c)%32) | int32(uint32(d)>>(uint(f)%32)) ^ x
	i = 13
	j = 19
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = e<<(uint(i)%32) | int32(uint32(d)>>(uint(j)%32)) ^ x
	k = aw ^ aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+204)) = d<<(uint(f)%32) | int32(uint32(k)>>(uint(c)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+136)) = d<<(uint(g)%32) | int32(uint32(k)>>(uint(h)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = d<<(uint(c)%32) | int32(uint32(k)>>(uint(f)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2))) = d<<(uint(i)%32) | int32(uint32(k)>>(uint(j)%32)) ^ z
	l = ax ^ as ^ aT
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = l<<(uint(f)%32) | int32(uint32(e)>>(uint(c)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+192)) = k<<(uint(f)%32) | int32(uint32(l)>>(uint(c)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = k<<(uint(g)%32) | int32(uint32(l)>>(uint(h)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l<<(uint(g)%32) | int32(uint32(e)>>(uint(h)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(l2)+72)) = l<<(uint(c)%32) | int32(uint32(e)>>(uint(f)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = k<<(uint(c)%32) | int32(uint32(l)>>(uint(f)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l<<(uint(i)%32) | int32(uint32(e)>>(uint(j)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k<<(uint(i)%32) | int32(uint32(l)>>(uint(j)%32)) ^ A
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	aa = b2 ^ d
	B = 14
	b = 1020
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(B)%32))&b)+uint32(_consts[7])))
	C = 22
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(C)%32))&b)+uint32(_consts[6])))
	D = 6
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(D)%32))&b)+uint32(_consts[5])))
	E = 255
	F = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(aa&E<<(uint(F)%32))+uint32(_consts[4])))
	a5 = b3 ^ b4 ^ b5 ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	ab = b7 ^ e
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(B)%32))&b)+uint32(_consts[7])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(C)%32))&b)+uint32(_consts[6])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(D)%32))&b)+uint32(_consts[5])))
	cb = *(*int32)(unsafe.Add(a, uint32(ab&E<<(uint(F)%32))+uint32(_consts[4])))
	a6 = b8 ^ b9 ^ ca ^ cb
	a7 = a5 ^ a6
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	ac = cc ^ k
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(B)%32))&b)+uint32(_consts[7])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(C)%32))&b)+uint32(_consts[6])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(D)%32))&b)+uint32(_consts[5])))
	cg = *(*int32)(unsafe.Add(a, uint32(ac&E<<(uint(F)%32))+uint32(_consts[4])))
	a8 = cd ^ ce ^ cf ^ cg
	a9 = a7 ^ a8
	J = 16711935
	K = 8
	ba = 24
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	ad = ch ^ l
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(B)%32))&b)+uint32(_consts[7])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(C)%32))&b)+uint32(_consts[6])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(D)%32))&b)+uint32(_consts[5])))
	cl = *(*int32)(unsafe.Add(a, uint32(ad&E<<(uint(F)%32))+uint32(_consts[4])))
	bb = ci ^ cj ^ ck ^ cl ^ a6
	bc = a8 ^ bb
	bd = a7 ^ bc
	be = base.I32_rotr(a9&J, K) | base.I32_rotr(a9, ba)&J ^ bd
	bf = 16
	bg = base.I32_rotl(bc, bf)
	bh = be ^ bg
	n = bh ^ z
	bi = a5 ^ bb
	bj = -16711936
	bk = bi<<(uint(K)%32)&bj | int32(uint32(bi)>>(uint(K)%32))&J
	bl = bk ^ bd
	o = bl ^ (bg ^ A)
	*(*int32)(unsafe.Add(a, uint32(l2)+156)) = n<<(uint(g)%32) | int32(uint32(o)>>(uint(h)%32)) ^ d
	p = be ^ x ^ bk
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = p<<(uint(g)%32) | int32(uint32(n)>>(uint(h)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = n<<(uint(c)%32) | int32(uint32(o)>>(uint(f)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = p<<(uint(c)%32) | int32(uint32(n)>>(uint(f)%32)) ^ k
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = n<<(uint(i)%32) | int32(uint32(o)>>(uint(j)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p<<(uint(i)%32) | int32(uint32(n)>>(uint(j)%32)) ^ k
	q = y ^ bh ^ bl
	*(*int32)(unsafe.Add(a, uint32(l2)+148)) = q<<(uint(g)%32) | int32(uint32(p)>>(uint(h)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+144)) = o<<(uint(g)%32) | int32(uint32(q)>>(uint(h)%32)) ^ k
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = q<<(uint(c)%32) | int32(uint32(p)>>(uint(f)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = o<<(uint(c)%32) | int32(uint32(q)>>(uint(f)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = q<<(uint(i)%32) | int32(uint32(p)>>(uint(j)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o<<(uint(i)%32) | int32(uint32(q)>>(uint(j)%32)) ^ e
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	ae = p ^ cm
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(B)%32))&b)+uint32(_consts[4])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(C)%32))&b)+uint32(_consts[5])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(D)%32))&b)+uint32(_consts[6])))
	cq = *(*int32)(unsafe.Add(a, uint32(ae&E<<(uint(F)%32))+uint32(_consts[7])))
	bm = cn ^ co ^ cp ^ cq
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	af = q ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(B)%32))&b)+uint32(_consts[4])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(C)%32))&b)+uint32(_consts[5])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(D)%32))&b)+uint32(_consts[6])))
	cv = *(*int32)(unsafe.Add(a, uint32(af&E<<(uint(F)%32))+uint32(_consts[7])))
	bn = cs ^ ct ^ cu ^ cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	ag = o ^ cw
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(B)%32))&b)+uint32(_consts[4])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(C)%32))&b)+uint32(_consts[5])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(D)%32))&b)+uint32(_consts[6])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag&E<<(uint(F)%32))+uint32(_consts[7])))
	bo = bn ^ (cx ^ cy ^ cz ^ cA)
	bp = bm ^ bo
	bq = base.I32_rotr(bp&J, K) | base.I32_rotr(bp, ba)&J
	br = bm ^ bn
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	ah = n ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(B)%32))&b)+uint32(_consts[4])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(C)%32))&b)+uint32(_consts[5])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(D)%32))&b)+uint32(_consts[6])))
	cF = *(*int32)(unsafe.Add(a, uint32(ah&E<<(uint(F)%32))+uint32(_consts[7])))
	bs = cC ^ cD ^ cE ^ cF
	bt = br ^ bs
	ay = bo ^ bs
	bu = base.I32_rotl(br^ay, bf)
	bv = bt<<(uint(K)%32)&bj | int32(uint32(bt)>>(uint(K)%32))&J ^ bu
	t = bq ^ d ^ bv
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = t ^ (ap<<(uint(g)%32) | int32(uint32(A)>>(uint(h)%32)))
	bw = bu ^ bq
	u = bw ^ (l ^ ay)
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = u ^ (ao<<(uint(g)%32) | int32(uint32(x)>>(uint(h)%32)))
	ai = 7
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = t ^ (y<<(uint(c)%32) | int32(uint32(aA)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = u ^ (z<<(uint(c)%32) | int32(uint32(aL)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = t ^ (y<<(uint(i)%32) | int32(uint32(aB)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = u ^ (z<<(uint(i)%32) | int32(uint32(aM)>>(uint(j)%32)))
	bx = ay ^ bv
	v = bx ^ (e ^ bw)
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = v ^ (an<<(uint(g)%32) | int32(uint32(z)>>(uint(h)%32)))
	w = k ^ bx
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = w ^ (ar<<(uint(g)%32) | int32(uint32(y)>>(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = v ^ (A<<(uint(c)%32) | int32(uint32(aD)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = w ^ (x<<(uint(c)%32) | int32(uint32(aH)>>(uint(ai)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = v ^ (A<<(uint(i)%32) | int32(uint32(aE)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = w ^ (x<<(uint(i)%32) | int32(uint32(aI)>>(uint(j)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+172)) = w<<(uint(g)%32) | int32(uint32(u)>>(uint(h)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+168)) = t<<(uint(g)%32) | int32(uint32(w)>>(uint(h)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = v<<(uint(g)%32) | int32(uint32(t)>>(uint(h)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = u<<(uint(g)%32) | int32(uint32(v)>>(uint(h)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = v<<(uint(c)%32) | int32(uint32(t)>>(uint(f)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = u<<(uint(c)%32) | int32(uint32(v)>>(uint(f)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = w<<(uint(c)%32) | int32(uint32(u)>>(uint(f)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = t<<(uint(c)%32) | int32(uint32(w)>>(uint(f)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = v<<(uint(i)%32) | int32(uint32(t)>>(uint(j)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = u<<(uint(i)%32) | int32(uint32(v)>>(uint(j)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = w<<(uint(i)%32) | int32(uint32(u)>>(uint(j)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = t<<(uint(i)%32) | int32(uint32(w)>>(uint(j)%32)) ^ n
	if uint32(l1) < 129 {
		P = av
		goto a
	}
	G = 31
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+236)) = t<<(uint(G)%32) | int32(uint32(w)>>(uint(H)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(l2)+232)) = v<<(uint(G)%32) | int32(uint32(t)>>(uint(H)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(l2)+228)) = u<<(uint(G)%32) | int32(uint32(v)>>(uint(H)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(l2)+224)) = w<<(uint(G)%32) | int32(uint32(u)>>(uint(H)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(l2)+220)) = p<<(uint(G)%32) | int32(uint32(n)>>(uint(H)%32)) ^ d
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = q<<(uint(G)%32) | int32(uint32(p)>>(uint(H)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = o<<(uint(G)%32) | int32(uint32(q)>>(uint(H)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(l2)+208)) = n<<(uint(G)%32) | int32(uint32(o)>>(uint(H)%32)) ^ k
	if uint32(l1) < 193 {
		P = av
		goto a
	}
	aj = 19
	ak = 13
	*(*int32)(unsafe.Add(a, uint32(l2)+268)) = d<<(uint(aj)%32) | int32(uint32(k)>>(uint(ak)%32)) ^ x
	*(*int32)(unsafe.Add(a, uint32(l2)+264)) = e<<(uint(aj)%32) | int32(uint32(d)>>(uint(ak)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(l2)+260)) = l<<(uint(aj)%32) | int32(uint32(e)>>(uint(ak)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(l2)+256)) = k<<(uint(aj)%32) | int32(uint32(l)>>(uint(ak)%32)) ^ z
	al = 31
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+252)) = t ^ (an<<(uint(al)%32) | int32(uint32(z)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+248)) = v ^ (ao<<(uint(al)%32) | int32(uint32(x)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+244)) = u ^ (ar<<(uint(al)%32) | int32(uint32(y)>>(uint(am)%32)))
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = w ^ (ap<<(uint(al)%32) | int32(uint32(A)>>(uint(am)%32)))
	P = av
a:
	return P
c:
	if l1 != 192 {
		P = -2
		goto a
	}
	goto d
e:
	aU = 0
	aw = aU
	d = au
	e = at
	ax = aU
	goto b
}
func Fn11314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	g := m.StepsLeft
	a := m.M
	var J, bO, c, ao, K, ap, l, L, E, bP, aq, bQ, bR, bS, N, O int32
	var P, Q, ar, bT, as, at, au, av, aw, F, ax, G, ay, H, az, aA int32
	var aB, aC, bU, bV, bW, bX, bY, bZ, b0, b1, R, b2, b3, b4, aD, f int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, d, b5, b6, b7, b8 int32
	var o, h, b, S, b9, i, T, ca, e, U, cb, j, aP, aQ, p, aR int32
	var aS, aT, aU, aV, aW, cc, V, cd, q, aX, ce, aY, aZ, a0, a1, cf int32
	var a2, cg, ch, ci, cj, ck, r, cl, cm, a3, cn, W, a4, co, cp, cq int32
	var cr, cs, ct, cu, cv, s, a5, cw, a6, cx, X, cy, a7, t, a8, cz int32
	var a9, cA, cB, ba, cC, bb, cD, cE, cF, u, Y, cG, Z, cH, cI, bc int32
	var aa, bd, ab, cJ, cK, cL, cM, cN, cO, cP, v, be, cQ, cR, cS, bf int32
	var cT, ac, cU, ad, bg, cV, cW, cX, cY, cZ, c0, c1, c2, w, ae, c3 int32
	var bh, c4, af, c5, ag, bi, x, bj, c6, ah, c7, bk, c8, bl, c9, bm int32
	var y, bn, da, ai, db, dc, bo, bp, bq, dd, de, br, df, bs, dg, dh int32
	var di, dj, dk, dl, z, dm, dn, bt, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, A, bu, dx, bv, dy, aj, dz, bw, B, ak, dA, bx, dB, by, bz int32
	var C, bA, bB, dC, bC, bD, bE, bF, dD, dE, al, dF, dG, dH, dI, dJ int32
	var D, bG, dK, dL, bH, bI, dM, bJ, bK, dN, dO, dP, bL, dQ, n, am int32
	var I, dR, dS, dT, bM, an, dU, bN int32
	var k int64
	J = 0
	bO = m.G0
	c = bO - 192
	m.G0 = c
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = k
	if J < l1 {
		goto a
	}
	au = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	F = 16
	ax = *(*int32)(unsafe.Add(a, uint32(c)+176))
	G = 24
	ay = *(*int32)(unsafe.Add(a, uint32(c)+184))
	H = 8
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+164))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	R = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(az<<(uint(R)%32))+uint32(_consts[19])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(R)%32))+uint32(_consts[20])))
	b4 = *(*int32)(unsafe.Add(a, uint32(av<<(uint(R)%32))+uint32(_consts[19])))
	aD = az | (aA<<(uint(F)%32) | aB<<(uint(G)%32) | aC<<(uint(H)%32))
	f = c
	aE = av | (aw<<(uint(F)%32) | ax<<(uint(G)%32) | ay<<(uint(H)%32))
	aF = bU | (bV<<(uint(F)%32) | bW<<(uint(G)%32) | bX<<(uint(H)%32))
	aG = bY | (bZ<<(uint(F)%32) | b0<<(uint(G)%32) | b1<<(uint(H)%32))
	aH = ax
	aI = aw
	aJ = b3
	aK = b2
	aL = b4
	aM = aA
	aN = aC
	aO = ay
c:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	d = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(aN<<(uint(d)%32))+uint32(_consts[21])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO<<(uint(d)%32))+uint32(_consts[21])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(d)%32))+uint32(_consts[20])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(d)%32))+uint32(_consts[22])))
	o = b6 ^ (b7 ^ (b8 ^ aG ^ aL)) ^ aJ
	h = 22
	b = 1020
	S = int32(uint32(o)>>(uint(h)%32)) & b
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	i = 6
	T = int32(uint32(o)>>(uint(i)%32)) & b
	ca = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	e = 255
	U = o & e << (uint(d) % 32)
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	j = 14
	aP = int32(uint32(o)>>(uint(j)%32)) & b
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	p = b5 ^ (aD ^ b9 ^ ca ^ cb) ^ aQ
	aR = int32(uint32(p)>>(uint(i)%32)) & b
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[19])))
	aT = int32(uint32(p)>>(uint(h)%32)) & b
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[21])))
	aV = int32(uint32(p)>>(uint(j)%32)) & b
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[20])))
	cc = *(*int32)(unsafe.Add(a, uint32(aM<<(uint(d)%32))+uint32(_consts[22])))
	V = p & e << (uint(d) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	q = aU ^ (aW ^ (aS ^ (cc ^ (aE ^ cd))))
	aX = q & e << (uint(d) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[19])))
	aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(i)%32))&b)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aS ^ ce ^ aW ^ aU ^ aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	a0 = int32(uint32(q)>>(uint(j)%32)) & b
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	a2 = int32(uint32(q)>>(uint(h)%32)) & b
	cg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[22])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ ^ (a1 ^ (cf ^ (cg ^ ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[21])))
	ck = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[20])))
	r = a1 ^ (aY ^ (cj ^ (aF ^ ck) ^ aK))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(i)%32))&b)+uint32(_consts[22])))
	cm = *(*int32)(unsafe.Add(a, uint32(r&e<<(uint(d)%32))+uint32(_consts[19])))
	a3 = int32(uint32(r)>>(uint(h)%32)) & b
	cn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aQ ^ (ci ^ (cl ^ cm) ^ cn)
	W = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[21])))
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[20])))
	cp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(j)%32))&b)+uint32(_consts[19])))
	cr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f+W))) = a4 ^ (co ^ (cp ^ (cq ^ cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[20])))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	cv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	s = aZ ^ (cs ^ (ct ^ (cu ^ cv)) ^ q)
	a5 = int32(uint32(s)>>(uint(h)%32)) & b
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	a6 = int32(uint32(s)>>(uint(j)%32)) & b
	cx = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
	X = s & e << (uint(d) % 32)
	cy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(i)%32))&b)+uint32(_consts[19])))
	t = a4 ^ (o ^ (cw ^ cx ^ cy)) ^ a7
	a8 = int32(uint32(t)>>(uint(h)%32)) & b
	cz = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[19])))
	a9 = int32(uint32(t)>>(uint(j)%32)) & b
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(i)%32))&b)+uint32(_consts[19])))
	ba = t & e << (uint(d) % 32)
	cC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[22])))
	bb = cB ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[22])))
	cE = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20])))
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[21])))
	u = bb ^ (cD ^ (cE ^ cF) ^ p)
	Y = int32(uint32(u)>>(uint(i)%32)) & b
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	Z = u & e << (uint(d) % 32)
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = cz ^ cA ^ cG ^ cH ^ cI
	bc = 24
	aa = int32(uint32(u)>>(uint(h)%32)) & b
	bd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	ab = int32(uint32(u)>>(uint(j)%32)) & b
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	cK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f+bc))) = bd ^ (cJ ^ cK ^ bb)
	cL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20])))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	v = cL ^ (cM ^ (cN ^ (cO ^ cP))) ^ r
	be = int32(uint32(v)>>(uint(i)%32)) & b
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[22])))
	bf = v & e << (uint(d) % 32)
	cT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[21])))
	ac = int32(uint32(v)>>(uint(j)%32)) & b
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = cQ ^ (cR ^ cS) ^ cT ^ cU
	ad = 16
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[20])))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	cW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f+ad))) = bg ^ (a7 ^ (cV ^ (cW ^ cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	c0 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	w = bd ^ (bg ^ (c0 ^ (c1 ^ c2) ^ s))
	ae = int32(uint32(w)>>(uint(h)%32)) & b
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	bh = int32(uint32(w)>>(uint(j)%32)) & b
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[20])))
	af = w & e << (uint(d) % 32)
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	ag = int32(uint32(w)>>(uint(i)%32)) & b
	bi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	x = u ^ (cZ ^ (c3 ^ c4 ^ c5)) ^ bi
	bj = int32(uint32(x)>>(uint(j)%32)) & b
	c6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[20])))
	ah = int32(uint32(x)>>(uint(h)%32)) & b
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	bk = int32(uint32(x)>>(uint(i)%32)) & b
	c8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[19])))
	bl = x & e << (uint(d) % 32)
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[22])))
	bm = c8 ^ c9
	y = v ^ (cY ^ (c6 ^ c7)) ^ bm
	bn = int32(uint32(y)>>(uint(h)%32)) & b
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[20])))
	ai = int32(uint32(y)>>(uint(j)%32)) & b
	db = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f+40))) = da ^ db ^ dc ^ bm
	bo = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[21])))
	bp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	bq = y & e << (uint(d) % 32)
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[21])))
	de = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	br = int32(uint32(y)>>(uint(i)%32)) & b
	df = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f+44))) = bo ^ (bp ^ (dd ^ (de ^ df)))
	bs = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[22])))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	dh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19])))
	di = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[21])))
	dj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	dk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[22])))
	dl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	z = dh ^ (di ^ (dj ^ (dk ^ dl))) ^ t
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&b)+uint32(_consts[20])))
	dn = *(*int32)(unsafe.Add(a, uint32(z&e<<(uint(d)%32))+uint32(_consts[21])))
	bt = int32(uint32(z)>>(uint(h)%32)) & b
	do = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = bs ^ (dg ^ dm ^ dn ^ do)
	dp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(j)%32))&b)+uint32(_consts[21])))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	ds = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bi ^ (dp ^ (dq ^ (dr ^ ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[19])))
	dw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	A = bo ^ (bp ^ (du ^ (dv ^ dw))) ^ y
	bu = int32(uint32(A)>>(uint(h)%32)) & b
	dx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[22])))
	bv = int32(uint32(A)>>(uint(i)%32)) & b
	dy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[19])))
	aj = A & e << (uint(d) % 32)
	dz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(j)%32))&b)+uint32(_consts[20])))
	B = dt ^ (dx ^ dy ^ dz) ^ w ^ bw
	ak = B & e << (uint(d) % 32)
	dA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	bx = int32(uint32(B)>>(uint(i)%32)) & b
	dB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(j)%32))&b)+uint32(_consts[20])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[21])))
	C = bs ^ (x ^ (dA ^ dB ^ by ^ bz))
	bA = C & e << (uint(d) % 32)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[19])))
	dC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[19])))
	bC = int32(uint32(C)>>(uint(W)%32)) & e
	bD = *(*int32)(unsafe.Add(a, uint32(bC<<(uint(d)%32))+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = bB ^ dC ^ by ^ bz ^ bD
	bE = int32(uint32(C)>>(uint(ad)%32)) & e
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<(uint(d)%32))+uint32(_consts[19])))
	dD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	dE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	al = int32(uint32(C)>>(uint(h)%32)) & b
	dF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
	dG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = bF ^ (dD ^ (dE ^ (dF ^ dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20])))
	dJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[21])))
	D = bF ^ (bD ^ (dH ^ (dI ^ dJ) ^ z))
	bG = int32(uint32(D)>>(uint(W)%32)) & e
	dK = *(*int32)(unsafe.Add(a, uint32(bG<<(uint(d)%32))+uint32(_consts[22])))
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[21])))
	bH = int32(uint32(D)>>(uint(ad)%32)) & e
	bI = bH << (uint(d) % 32)
	dM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[21])))
	bJ = *(*int32)(unsafe.Add(a, uint32(D&e<<(uint(d)%32))+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(f+60))) = bw ^ (dK ^ dL ^ dM ^ bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20])))
	dN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[21])))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	dP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[19])))
	bL = int32(uint32(D) >> (uint(bc) % 32))
	dQ = *(*int32)(unsafe.Add(a, uint32(bL<<(uint(d)%32))+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f+56))) = bK ^ (dN ^ (dO ^ (dP ^ dQ)))
	if f == c {
		aD = C
		f = f - -64
		aE = D
		aF = B
		aG = A
		aH = bL
		aI = bH
		aJ = bK
		aK = bB
		aL = bJ
		aM = bE
		aN = bC
		aO = bG
		goto c
	}
	n = c
	am = -128
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	I = l0 + am
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(I+128))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(I+136))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	bM = 31
	an = 16
	*(*int32)(unsafe.Add(a, uint32(I+132))) = dT&bM ^ an
	dU = *(*int32)(unsafe.Add(a, uint32(n+68)))
	*(*int32)(unsafe.Add(a, uint32(I+140))) = dU&bM ^ an
	bN = am + an
	if bN != 0 {
		n = n + 8
		am = bN
		goto d
	}
	m.G0 = c + 192
	m.StepsLeft = g
	return
a:
	ao = 16
	if ao <= l1 {
		goto e
	}
	K = l1
f:
	ap = K & 3
	if 4 <= l1 {
		goto g
	}
	O = J
h:
	P = c + 128 + O<<2
	Q = l2 + O
	ar = ap
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	as = 1
	at = ar - as
	if at != 0 {
		P = P + 4
		Q = Q + as
		ar = at
		goto i
	}
j:
	au = base.B2i32(uint32(l1) < 11)
	goto b
e:
	K = ao
	goto f
g:
	l = c + 128
	L = J
k:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	E = l2 + L
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	aq = 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	*(*int32)(unsafe.Add(a, uint32(l+aq))) = bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bS
	N = L + aq
	if K&28 != N {
		l = l + 16
		L = N
		goto k
	}
	if ap == 0 {
		goto j
	}
	O = N
	goto h
}
func Fn12085(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, bR, c, ax, N, bS, O, bT, ay, az, bU, aA, bV, P, aB, aC int32
	var bW, aD, aE, Q, bX, aF, aG, bY, Y, Z, aa, aH, bZ, R, aI, b0 int32
	var aJ, aK, aL, ab, aM, ac, ad, b1, b2, aN, b3, b4, ae, b5, b6, aO int32
	var b7, b8, S, b9, ca, aP, cb, cc, cd, s, ce, g, cf, e, cg, aQ int32
	var ch, af, ci, cj, ck, T, ag, cl, ah, cm, cn, aR, co, aS, cp, cq int32
	var cr, aT, ai, cs, ct, aU, cu, aV, cv, cw, aW, cx, cy, cz, cA, cB int32
	var t, aj, cC, C, cD, aX, aY, j, cE, cF, ak, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, aZ, cS, cT, cU, a0, a1, cV, cW, a2 int32
	var cX, cY, cZ, a3, c0, a4, c1, a5, a6, k, c2, c3, al, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, a7, dg, dh, di, a8, a9, dj int32
	var dk, ba, dl, dm, dn, bb, do, bc, dp, bd, l, be, dq, bf, J, am int32
	var dr, ds, dt, h, v, du, bg, dv, dw, bh, dx, bi, dy, dz, bj, d int32
	var dA, dB, bk, dC, bl, dD, n, dE, dF, dG, bm, dH, dI, dJ, o, dK int32
	var bn, an, bo, dL, dM, dN, dO, dP, dQ, bp, dR, U, bq, br, dS, dT int32
	var bs, dU, dV, bt, ao, dW, dX, dY, dZ, d0, d1, w, x, d2, y, d3 int32
	var d4, d5, d6, d7, ap, d8, d9, ea, eb, bu, ec, ed, bv, ee, ef, D int32
	var V, eg, aq, eh, ar, E, ei, ej, ek, el, em, en, eo, W, ep, eq int32
	var er, K, es, et, eu, ev, ew, bw, p, ex, ey, ez, eA, bx, eB, eC int32
	var eD, by, eE, f, eF, bz, bA, eG, bB, eH, eI, eJ, as, eK, eL, bC int32
	var eM, eN, q, eO, eP, at, eQ, eR, z, au, bD, eS, eT, X, bE, bF int32
	var bG, eU, L, eV, eW, r, av, eX, eY, eZ, e0, bH, bI, e1, bJ, e2 int32
	var bK, bL, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var bM, fh, fi, fj, fk, bN, fl, fm, fn, aw, fo, bO, u, A, B, fp int32
	var fq, fr, fs, ft, fu, bP, bQ, F, G, H, I, fv int32
	_, _, _ = e3, fp, fr
	i = 0
	bR = m.G0
	c = bR - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = i
	ax = 1
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = ax
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 5
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = i
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N&-4 != 4 {
		goto H
	}
	O = l0 + 48
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bT != 6 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(b, uint32(O)))
	if aA != 0 {
		P = aA
		goto r
	}
	bV = *(*int32)(unsafe.Add(b, 12))
	aD = 0
	aE = bV
J:
	Q = l0 - -64
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bX == 6 {
		goto K
	}
	aF = 2
	m.StepsLeft = a - 1
	aG = Fn708(m, Q, aF)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aG != 0 {
		R = aG
		goto s
	}
	Y = aF
	Z = Q
	aa = 16
t:
	F = Y
	G = Z
	H = 9
	I = aa
g:
	m.StepsLeft = a - 1
	Fn691(m, H, F, 0, I, G)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
L:
	m.G0 = c + 48
	m.StepsLeft = a
	return
H:
	m.StepsLeft = a - 1
	Fn690(m, 4, 7)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS == 0 {
		F = i
		G = i
		H = ax
		I = i
		goto g
	}
a:
	m.StepsLeft = a
	return
u:
	aL = l0 + 96
	ab = 9
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if aM == 7 {
		goto M
	}
	if aM != 1 {
		goto N
	}
	ac = 0
O:
	if N == 4 {
		goto f
	}
	ad = l0 + 112
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if b1 == 4 {
		goto P
	}
	aN = 5
	m.StepsLeft = a - 1
	b3 = Fn715(m, ad, c+44, aN)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		bP = aN
		bQ = ad
		goto v
	}
Q:
	if uint32(N) < 6 {
		goto f
	}
	ae = l0 + 128
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if b5 == 4 {
		goto R
	}
	aO = 6
	m.StepsLeft = a - 1
	b7 = Fn715(m, ae, c+40, aO)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		bP = aO
		bQ = ae
		goto v
	}
S:
	if N != 7 {
		goto f
	}
	S = l0 + 144
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+152)))
	switch b9 - 4 {
	case 0:
		goto T
	default:
	case 2:
		goto U
	}
	aP = 7
	m.StepsLeft = a - 1
	cb = Fn722(m, S, c+32, c+36, aP)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto f
	}
	F = aP
	G = S
	H = ab
	I = 28
	goto g
s:
	aI = *(*int32)(unsafe.Add(b, uint32(R)+12))
	m.StepsLeft = a - 1
	b0 = Fn24553(m, R+16)
	b = m.M
	a = m.StepsLeft
	if aI == b0 {
		aJ = aI
		aK = R
		goto u
	}
	F = 2
	G = Q
	H = 9
	I = 16
	goto g
K:
	aH = *(*int32)(unsafe.Add(b, uint32(Q)))
	if aH != 0 {
		R = aH
		goto s
	}
	bZ = *(*int32)(unsafe.Add(b, 12))
	aJ = bZ
	aK = 0
	goto u
r:
	aB = 16
	aC = *(*int32)(unsafe.Add(b, uint32(P)+12))
	m.StepsLeft = a - 1
	bW = Fn24553(m, P+aB)
	b = m.M
	a = m.StepsLeft
	if aC == bW {
		aD = P
		aE = aC
		goto J
	}
	Y = 1
	Z = O
	aa = aB
	goto t
I:
	ay = 1
	m.StepsLeft = a - 1
	az = Fn708(m, O, ay)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if az != 0 {
		P = az
		goto r
	}
	Y = ay
	Z = O
	aa = 16
	goto t
M:
	ac = aL
	goto O
N:
	F = 4
	G = aL
	H = ab
	I = 7
	goto g
v:
	F = bP
	G = bQ
	H = ab
	I = 0
	goto g
f:
	m.StepsLeft = a - 1
	s = Fn11842(m, aD+16, aE, 1, 8558640)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if s == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	g = Fn11842(m, aK+16, aJ, 2, 8416932)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	e = Fn6267(m, 0)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if e == 0 {
		goto V
	}
	aQ = l0 + 80
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ch == 7 {
		goto W
	}
	aT = 0
	m.StepsLeft = a - 1
	ai = Fn11829(m, aQ, c+31, 3, aT, aT)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ai == 0 {
		u = e
		A = g
		B = i
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	if ct == 0 {
		goto X
	}
	aV = ai
Y:
	m.StepsLeft = a - 1
	cv = Fn6275(m, e, aV)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv <= 0 {
		aw = i
		goto k
	}
Z:
	aW = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if aW != 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	cA = Fn11993(m, cz)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
ab:
	if t == 0 {
		goto ac
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if t == 0 {
		goto ad
	}
	cD = *(*int32)(unsafe.Add(b, uint32(t)+16))
	aX = cD
ae:
	if aX&2097152 != 0 {
		goto af
	}
	a6 = 0
	m.StepsLeft = a - 1
	k = Fn11967(m, a6, a6)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if c3 == 0 {
		goto ag
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	c6 = Fn6583(m, c5)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 23 {
		goto x
	}
	a8 = 8774559
	a9 = 107
ah:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, a8)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ba = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, a9, ba, ba)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	Fn11963(m, k)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bb = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, bb, 8413297)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 524334, bc, bc)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bd = bb
ai:
	l = bd
aj:
	be = 524334
	if l == 0 {
		as = be
		goto y
	}
	if e == 0 {
		goto ak
	}
	dq = *(*int32)(unsafe.Add(b, uint32(e)))
	bf = dq
al:
	if bf <= 0 {
		goto z
	}
	J = 0
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 0
	if base.B2i32(e == am)|base.B2i32(J < am) != 0 {
		h = am
		goto A
	}
	dr = *(*int32)(unsafe.Add(b, uint32(e)))
	if dr <= J {
		h = 0
		goto A
	}
	ds = *(*int32)(unsafe.Add(b, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(b, uint32(ds+J<<2)))
	h = dt
A:
	if l != 0 {
		goto an
	}
	v = 0
ao:
	du = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	bg = Fn6583(m, du)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if base.B2i32(bg == 23)|base.B2i32(bg == 1059) == 0 {
		goto ap
	}
	dz = *(*int32)(unsafe.Add(b, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(b, uint32(dz)+8))
	if bj == 0 {
		goto aq
	}
	m.StepsLeft = a - 1
	d = Fn6602(m, 57381392)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if d == 0 {
		goto ar
	}
	m.StepsLeft = a - 1
	n = Fn8484(m, h)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if n == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dI = Fn11951(m, n)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	switch dI {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8447226)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 125, by, by)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	f = d
b:
	m.StepsLeft = a - 1
	Fn6654(m, f, 57381392)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bz = 0
av:
	if bz != 0 {
		goto aw
	}
	as = 137
y:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412444)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bC = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, as, bC, bC)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11963(m, l)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	q = 0
ax:
	if q == 0 {
		aw = t
		goto k
	}
	eO = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if ac == 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if eP != 1 {
		goto m
	}
	at = *(*int32)(unsafe.Add(b, uint32(ac)))
	eQ = *(*int32)(unsafe.Add(b, uint32(at)+20))
	eR = *(*int32)(unsafe.Add(b, uint32(at)+16))
	z = eR
	au = eQ
	bD = 0
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au == 0 {
		goto m
	}
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(at)+8)))
	if eS&4 != 0 {
		goto az
	}
	eT = *(*int32)(unsafe.Add(b, uint32(z)+20))
	X = eT
	bE = z + 24
aA:
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	if bF != 6 {
		goto aB
	}
	L = *(*int32)(unsafe.Add(b, uint32(z)))
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(L)+4)))
	if eV&64 != 0 {
		r = L
		goto B
	}
	eW = *(*int32)(unsafe.Add(b, uint32(L)))
	*(*int32)(unsafe.Add(b, uint32(L))) = eW + 1
	r = L
B:
	if X != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = r + 16
	m.StepsLeft = a - 1
	eZ = Fn6356(m, g, 9048604, c)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bH = eZ
aD:
	bI = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if bI&64 != 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(r)))
	bJ = e1 - 1
	*(*int32)(unsafe.Add(b, uint32(r))) = bJ
	if bJ != 0 {
		goto n
	}
	if bI&128 != 0 {
		goto aE
	}
	m.StepsLeft = a - 1
	Fn4984(m, r)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
n:
	if bH < 0 {
		goto e
	}
aF:
	z = bE
	au = au - 1
	bD = X
	goto ay
P:
	b2 = *(*int32)(unsafe.Add(b, uint32(ad)))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = b2
	goto Q
R:
	b6 = *(*int32)(unsafe.Add(b, uint32(ae)))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = b6
	goto S
U:
	cd = *(*int32)(unsafe.Add(b, uint32(S)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = cd
	goto f
T:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	ca = *(*int32)(unsafe.Add(b, uint32(S)))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = ca
	goto f
d:
	m.StepsLeft = a - 1
	fp = Fn6329(m, s)
	b = m.M
	a = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fr = Fn6329(m, A)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if u != 0 {
		goto aG
	}
C:
	m.StepsLeft = a - 1
	Fn11994(m, B)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto L
w:
	bO = 0
	u = bO
	A = bO
	B = i
	goto d
V:
	u = 0
	A = g
	B = i
	goto d
k:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	u = e
	A = g
	B = aw
	goto d
W:
	af = *(*int32)(unsafe.Add(b, uint32(aQ)))
	ci = *(*int32)(unsafe.Add(b, uint32(af)+8))
	cj = *(*int32)(unsafe.Add(b, uint32(af)+16))
	ck = *(*int32)(unsafe.Add(b, uint32(af)+20))
	T = cj
	ag = ck
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag == 0 {
		goto Z
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(T+8))))
	if cl != 0 {
		goto aI
	}
aJ:
	T = T + (ci<<1&8 ^ 24)
	ag = ag - 1
	goto aH
D:
	u = e
	A = g
	B = 0
	goto d
aK:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto D
E:
	goto aK
aI:
	m.StepsLeft = a - 1
	ah = Fn11829(m, T, c+31, 3, 1, 0)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if ah == 0 {
		goto D
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	if cn == 0 {
		goto aL
	}
	aS = ah
aM:
	m.StepsLeft = a - 1
	cp = Fn6275(m, e, aS)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp <= 0 {
		goto E
	}
	goto aJ
aL:
	m.StepsLeft = a - 1
	aR = Fn7822(m, ah)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aR == 0 {
		goto E
	}
	aS = aR
	goto aM
X:
	m.StepsLeft = a - 1
	aU = Fn7822(m, ai)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aU == 0 {
		aw = i
		goto k
	}
	aV = aU
	goto Y
aa:
	m.StepsLeft = a - 1
	cx = Fn11992(m, aW+16)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	t = cx
	goto ab
ac:
	aj = 0
	m.StepsLeft = a - 1
	Fn24279(m, aj, 2, 8549932, aj)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	u = e
	A = g
	B = aj
	goto d
ad:
	aX = 0
	goto ae
af:
	aY = 0
	m.StepsLeft = a - 1
	j = Fn11967(m, aY, aY)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if cF == 0 {
		goto aN
	}
	cH = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	cI = Fn6583(m, cH)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 1059 {
		goto F
	}
	a0 = 8774507
	a1 = 107
aO:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, a0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, a1, a2, a2)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
o:
	m.StepsLeft = a - 1
	Fn11963(m, j)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a3 = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, a3, 8413265)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 524334, a4, a4)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a5 = a3
aP:
	l = a5
	goto aj
F:
	aZ = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if aZ == 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(b, uint32(aZ)+12))
	m.StepsLeft = a - 1
	cT = Fn11944(m, cS, t)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		a5 = j
		goto aP
	}
	goto o
aQ:
	*(*int32)(unsafe.Add(b, uint32(ak))) = 0
	m.StepsLeft = a - 1
	cK = Fn6573(m, 21)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(b, uint32(j)+4))
	cN = *(*int32)(unsafe.Add(b, uint32(cM)+12))
	*(*int32)(unsafe.Add(b, uint32(cN))) = cK
	cO = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn6563(m, cO)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cQ = Fn6573(m, 1059)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = cQ
	goto F
aN:
	m.StepsLeft = a - 1
	ak = Fn6602(m, 57381884)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = ak
	if ak != 0 {
		goto aQ
	}
	a0 = 8451270
	a1 = 524301
	goto aO
x:
	a7 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if a7 == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(b, uint32(a7)+12))
	m.StepsLeft = a - 1
	dh = Fn11944(m, dg, t)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 0 {
		bd = k
		goto ai
	}
	goto l
aR:
	*(*int32)(unsafe.Add(b, uint32(al))) = 0
	m.StepsLeft = a - 1
	c8 = Fn6573(m, 21)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(b, uint32(k)+4))
	db = *(*int32)(unsafe.Add(b, uint32(da)+12))
	*(*int32)(unsafe.Add(b, uint32(db))) = c8
	dc = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn6563(m, dc)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	de = Fn6573(m, 23)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = de
	goto x
ag:
	m.StepsLeft = a - 1
	al = Fn6602(m, 57381552)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = al
	if al != 0 {
		goto aR
	}
	a8 = 8451246
	a9 = 524301
	goto ah
z:
	if C&64 == 0 {
		goto aS
	}
aT:
	if C&20480 == 0 {
		goto aU
	}
aV:
	q = l
	goto ax
ak:
	bf = -1
	goto al
an:
	v = l + 8
	goto ao
ap:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bh = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, bh, 8688620)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 107, bi, bi)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f = bh
	goto b
aq:
	f = 0
	goto b
ar:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bk = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, bk, 8447226)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bl = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 524301, bl, bl)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f = bk
	goto b
as:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8447226)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bm = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 113, bm, bm)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	f = d
	goto b
p:
	m.StepsLeft = a - 1
	ex = Fn6275(m, bj, d)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex != 0 {
		bz = d
		goto av
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8447226)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 524303, bx, bx)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	f = d
	goto b
au:
	d1 = m.G0
	w = d1 - 16
	m.G0 = w
	m.StepsLeft = a - 1
	x = Fn6602(m, 57381000)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = x
	if x == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(b, uint32(x)+28)) = v
	*(*int32)(unsafe.Add(b, uint32(x))) = 3
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	m.StepsLeft = a - 1
	y = Fn6602(m, 57380828)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if y == 0 {
		goto aX
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(x)+16))
	m.StepsLeft = a - 1
	d5 = Fn6275(m, d4, y)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto aY
	}
	ap = *(*int32)(unsafe.Add(b, uint32(y)))
	if C&65536 != 0 {
		goto aZ
	}
	bv = 0
	*(*int32)(unsafe.Add(b, uint32(ap))) = bv
	m.StepsLeft = a - 1
	ee = Fn11981(m, ap+4, h)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		p = bv
		goto c
	}
a0:
	D = 0
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = D
	V = *(*int32)(unsafe.Add(b, uint32(x)+28))
	if V == D {
		goto a1
	}
	eg = *(*int32)(unsafe.Add(b, uint32(V)))
	aq = eg
a2:
	if V == 0 {
		goto a3
	}
	eh = *(*int32)(unsafe.Add(b, uint32(V)+4))
	ar = eh
a4:
	m.StepsLeft = a - 1
	E = Fn8426(m, aq, n, ar)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if E == 0 {
		K = D
		goto h
	}
	m.StepsLeft = a - 1
	ej = Fn6903(m, E)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej <= 0 {
		goto a5
	}
	m.StepsLeft = a - 1
	el = Fn6907(m, E, w+12)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el <= 0 {
		goto a6
	}
	m.StepsLeft = a - 1
	Fn8425(m, E)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(b, uint32(w)+12))
	m.StepsLeft = a - 1
	W = Fn8426(m, aq, eo, ar)
	b = m.M
	a = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if W == 0 {
		K = D
		goto h
	}
	m.StepsLeft = a - 1
	eq = Fn8290(m, W)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if 0 < eq {
		goto a7
	}
	K = W
h:
	m.StepsLeft = a - 1
	Fn8425(m, K)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(b, uint32(w)+12))
	m.StepsLeft = a - 1
	Fn8246(m, et)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	p = D
c:
	m.G0 = w + 16
	if p == 0 {
		f = d
		goto b
	}
	goto p
at:
	m.StepsLeft = a - 1
	o = Fn6602(m, 57380536)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = o
	if o == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(o)+28)) = v
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	bn = C & 65536
	*(*int32)(unsafe.Add(b, uint32(o))) = int32(uint32(bn) >> 15)
	an = *(*int32)(unsafe.Add(b, uint32(o)+4))
	bo = int32(uint32(bn) >> 16)
	switch bo {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8548670)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 150, bp, bp)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	U = 0
q:
	if U == 0 {
		f = d
		goto b
	}
	bq = *(*int32)(unsafe.Add(b, uint32(h)+112))
	*(*int32)(unsafe.Add(b, uint32(h)+112)) = bq + 1
	if base.B2i32(0 < bq) == 0 {
		f = d
		goto b
	}
	br = *(*int32)(unsafe.Add(b, uint32(n)+28))
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = br + 1
	if base.B2i32(0 < br) == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = h
	*(*int32)(unsafe.Add(b, uint32(o)+20)) = n
	if C&262144 != 0 {
		goto bb
	}
	m.StepsLeft = a - 1
	dZ = Fn11948(m, d, 0)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto p
	}
	f = d
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(an))) = bo
	U = 1
	goto q
a9:
	m.StepsLeft = a - 1
	dN = Fn11982(m, an+4, h)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto G
	}
	U = 0
	goto q
a8:
	m.StepsLeft = a - 1
	dL = Fn11981(m, an+4, h)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		goto G
	}
	U = 0
	goto q
ba:
	m.StepsLeft = a - 1
	Fn7821(m, h)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	f = d
	goto b
bb:
	if v == 0 {
		goto bc
	}
	dT = *(*int32)(unsafe.Add(b, uint32(v)))
	bs = dT
bd:
	dU = *(*int32)(unsafe.Add(b, uint32(o)+20))
	if v == 0 {
		goto be
	}
	dV = *(*int32)(unsafe.Add(b, uint32(v)+4))
	bt = dV
bf:
	m.StepsLeft = a - 1
	ao = Fn8426(m, bs, dU, bt)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = ao
	if ao == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	dX = Fn7964(m, ao)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if 0 < dX {
		goto p
	}
	f = d
	goto b
bc:
	bs = 0
	goto bd
be:
	bt = 0
	goto bf
aW:
	p = 0
	goto c
aX:
	p = 0
	goto c
aY:
	m.StepsLeft = a - 1
	Fn6654(m, y, 57380828)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	p = 0
	goto c
aZ:
	*(*int32)(unsafe.Add(b, uint32(ap))) = 1
	m.StepsLeft = a - 1
	d8 = Fn6602(m, 57380728)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(ea)+4)) = d8
	eb = *(*int32)(unsafe.Add(b, uint32(y)))
	bu = *(*int32)(unsafe.Add(b, uint32(eb)+4))
	if bu == 0 {
		goto bg
	}
	m.StepsLeft = a - 1
	ec = Fn11982(m, bu, h)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		goto a0
	}
	p = 0
	goto c
bg:
	p = 0
	goto c
a7:
	*(*int32)(unsafe.Add(b, uint32(x)+20)) = W
	ev = *(*int32)(unsafe.Add(b, uint32(w)+12))
	m.StepsLeft = a - 1
	Fn8246(m, ev)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(b, uint32(n)+28))
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = bw + 1
	if base.B2i32(0 < bw) == 0 {
		p = D
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = n
	p = 1
	goto c
a1:
	aq = 0
	goto a2
a3:
	ar = 0
	goto a4
a5:
	K = E
	goto h
a6:
	K = E
	goto h
aw:
	bA = J + 1
	if e == 0 {
		goto bh
	}
	eG = *(*int32)(unsafe.Add(b, uint32(e)))
	bB = eG
bi:
	if bA < bB {
		J = bA
		goto am
	}
	goto z
bh:
	bB = -1
	goto bi
aS:
	m.StepsLeft = a - 1
	Fn11969(m, l)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto aT
aU:
	m.StepsLeft = a - 1
	eI = Fn11947(m, l, s, C)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		as = be
		goto y
	}
	goto aV
i:
	m.StepsLeft = a - 1
	Fn11963(m, q)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	u = e
	A = g
	B = t
	goto d
e:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto i
m:
	bK = eO & 20480
	bL = 0
	m.StepsLeft = a - 1
	e3 = Fn6343(m, s, 1, bL, bL)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(c)+40))
	switch e5 {
	case 0:
		goto bj
	case 1:
		goto bk
	case 2:
		goto bl
	default:
	}
	bN = 0
	m.StepsLeft = a - 1
	Fn24279(m, bN, 2, 8655913, bN)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto i
az:
	X = bD
	bE = z + 16
	goto aA
aB:
	if bF == 0 {
		goto aF
	}
	m.StepsLeft = a - 1
	bG = Fn4722(m, z)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if bG != 0 {
		r = bG
		goto B
	}
	goto i
aC:
	av = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = r + av
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = X + av
	m.StepsLeft = a - 1
	eX = Fn6356(m, g, 9047519, c+av)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bH = eX
	goto aD
aE:
	m.StepsLeft = a - 1
	Fn24566(m, r)
	b = m.M
	a = m.StepsLeft
	goto n
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto i
bl:
	if bK == 16384 {
		goto bm
	}
bn:
	bM = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if bM&4096 != 0 {
		goto bo
	}
	m.StepsLeft = a - 1
	fj = Fn11880(m, g, q)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto e
	}
	goto j
bj:
	if bK == 16384 {
		goto bp
	}
bq:
	m.StepsLeft = a - 1
	fc = Fn11879(m, g, q)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 1 {
		goto e
	}
	goto j
bk:
	e6 = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	e7 = Fn11882(m, g, q, s, e6)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		goto e
	}
	goto j
bp:
	e9 = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	fa = Fn11947(m, q, s, e9)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa != 1 {
		goto e
	}
	goto bq
bm:
	fe = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	ff = Fn11947(m, q, s, fe)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff != 1 {
		goto e
	}
	goto bn
bo:
	m.StepsLeft = a - 1
	fh = Fn11881(m, g, q, s, bM)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto e
	}
	goto j
aG:
	m.StepsLeft = a - 1
	Fn6278(m, u, 3584)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto C
	goto C
}
func Fn12171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cW, e, an, aR, cX, cY, cZ, c0, d, c1, aS, c2, c3, ao, ap, c4 int32
	var aT, aq, aU, aa, ab, c5, aV, c6, c7, aW, ar, aX, as, at, c8, c9 int32
	var aY, da, db, dc, ac, au, y, T, aZ, a0, C, dd, de, a1, df, av int32
	var dg, a2, dh, di, a3, dj, aw, dk, ax, dl, dm, dn, do, dp, dq, a4 int32
	var a5, a6, dr, ad, ay, ds, a7, a8, a9, ba, az, bb, aA, U, V, ae int32
	var bc, dt, bd, be, aB, aC, aD, bf, D, W, bg, aE, bh, bi, bj, bk int32
	var aF, E, bl, bm, bn, bo, K, af, ag, du, dv, bp, dw, bq, dx, br int32
	var L, dy, j, ah, k, A, dz, o, p, bs, dA, dB, ai, dC, dD, bt int32
	var dE, bu, dF, N, dG, dH, aG, dI, dJ, dK, dL, dM, O, aj, P, q int32
	var r, bv, bw, aH, bx, by, bz, l, B, bA, aI, bB, dN, dO, bC, X int32
	var bD, dP, dQ, bE, bF, dR, dS, aJ, s, bG, bH, aK, aL, aM, bI, bJ int32
	var bK, bL, dT, dU, bM, dV, dW, aN, bN, bO, dX, dY, bP, bQ, bR, dZ int32
	var d0, bS, ak, d1, bT, bU, d2, d3, bV, d4, d5, bW, bX, bY, d6, d7 int32
	var d8, bZ, d9, ea, eb, b0, ec, ed, ee, aO, ef, eg, eh, ei, c, ej int32
	var b1, f, ek, t, el, em, en, eo, ep, b2, eq, b3, er, b4, es, b5 int32
	var et, b6, b7, eu, ev, ew, ex, ey, ez, b8, Q, eA, b9, g, eB, u int32
	var eC, eD, eE, eF, eG, ca, eH, cb, eI, cc, eJ, cd, eK, ce, cf, eL int32
	var eM, eN, eO, eP, eQ, cg, R, eR, eS, eT, eU, ch, eV, aP, eW, eX int32
	var eY, eZ, ci, e0, F, aQ, al, e1, cj, ck, cl, cm, am, cn, co, e2 int32
	var cp, e3, S, cq, cr, e4, cs, e5, ct, e6, e7, e8, e9, fa, cu, h int32
	var fb, v, fc, fd, fe, ff, fg, cv, fh, cw, fi, cx, fj, cy, fk, cz int32
	var cA, fl, fm, fn, fo, fp, fq, cB, G, i, fr, w, fs, ft, fu, fv int32
	var fw, cC, fx, cD, fy, cE, fz, cF, fA, cG, cH, fB, fC, fD, fE, fF int32
	var fG, cI, H, cJ, fH, fI, cK, fJ, fK, fL, cL, fM, fN, Y, x, fO int32
	var cM, cN, cO, cP, fP, fQ, fR, fS, fT, fU, I, fV, Z, cQ, fW, cR int32
	var fX, cS, cT, fY, fZ, f0, f1, f2, f3, J, f4, z, f5, f6, cU, cV int32
	var f7, n int32
	var f8, f9, ga, gb, gc, gd int64
	_, _, _, _, _, _ = c1, c2, dE, d7, ef, e1
	cW = m.G0
	e = cW - 224
	m.G0 = e
	if l1 == 0 {
		d = l0
		goto C
	}
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	if an == 0 {
		d = l0
		goto C
	}
	aR = 16
	cX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cZ = Fn4551(m, an+aR, cX, l0+aR, cY)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = cZ
C:
	c1 = 57636496
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == 0 {
		goto N
	}
	ao = aS
O:
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	c4 = *(*int32)(unsafe.Add(a, _consts[25]))
	aT = *(*int32)(unsafe.Add(a, uint32(ap+(c4|ao)<<2)))
	if aT == -1 {
		goto D
	}
	aq = aT + ap
	aU = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if aU == d {
		as = aq
		goto E
	}
	aa = aq
	ab = aU
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if base.B2i32(ab == 0)|base.B2i32(c5 != ao) != 0 {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV != c6 {
		goto F
	}
	m.StepsLeft = b - 1
	c7 = Fn24540(m, ab+16, d+16, aV)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		as = aa
		goto E
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aW == -1 {
		goto D
	}
	ar = aW + ap
	aX = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if aX != d {
		aa = ar
		ab = aX
		goto P
	}
	as = ar
E:
	at = as
Q:
	if at != 0 {
		goto R
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = l0 + ac
	y = int32(*(*int8)(unsafe.Add(a, uint32(au+16))))
	T = y & 255
	aZ = T - 9
	a0 = 0
	if base.B2i32(23 < uint32(aZ))|base.B2i32(int32(1)<<(uint(aZ)%32)&8388639 == a0) == a0 {
		goto T
	}
	C = dc + (l0 + 16)
	if uint32(C) <= uint32(au+16) {
		goto U
	}
	if T != 0 {
		goto V
	}
	a2 = 1
W:
	if a2 != 0 {
		goto X
	}
	ax = au + 17
	dl = 8909293
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if dm == y&255 {
		goto Y
	}
	dn = 8909294
	do = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if do == y&255 {
		U = dn
		V = 14
		goto n
	}
	dp = 8909295
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dq == y&255 {
		U = dp
		V = 13
		goto n
	}
	a4 = 12
	a5 = 8909296
	a6 = y & 255
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if base.B2i32(a6 == dr)|0 == 0 {
		goto Z
	}
	bb = a5
	aA = a4
aa:
	if aA == 0 {
		goto ab
	}
	U = bb
	V = aA
n:
	ae = U
	bc = V
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if y&255 == dt {
		goto ad
	}
	bd = 1
	be = bc - bd
	if be != 0 {
		ae = ae + bd
		bc = be
		goto ac
	}
ab:
	aB = 0
ae:
	if aB == 0 {
		aF = y
		goto G
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+5)))
	aD = base.I32_extend8_s(aC)
	bf = y & 255
	if bf == aC {
		aF = aD
		goto G
	}
	D = ax
	W = 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 8746384
	if uint32(C) <= uint32(D) {
		K = D
		af = aD
		ag = bg
		goto o
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aE != 92 {
		goto H
	}
	bh = D + 1
	if uint32(C) <= uint32(bh) {
		goto H
	}
	bj = bh
	bk = W
ag:
	D = bj + 1
	W = bk
	goto af
a:
	m.StepsLeft = b
	return 0
f:
	m.G0 = e + 224
	m.StepsLeft = b
	return n
N:
	m.StepsLeft = b - 1
	c2 = Fn4538(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = c3
	goto O
D:
	at = 0
	goto Q
R:
	if l0 == d {
		goto q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if c8&64 != 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
q:
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	n = db
	goto f
T:
	ac = ac + 1
	goto S
U:
	if l0 == d {
		goto r
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dd&64 != 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = de - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
r:
	av = 0
	m.StepsLeft = b - 1
	Fn24279(m, av, 2, 8591707, av)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	n = av
	goto f
V:
	a2 = base.B2i32(uint32(T-48) < 10) | base.B2i32(uint32(T|32-97) < 26) | base.B2i32(T == 92)
	goto W
X:
	if l0 == d {
		goto s
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dh&64 != 0 {
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = di - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
s:
	aw = 0
	m.StepsLeft = b - 1
	Fn24279(m, aw, 2, 8671624, aw)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	n = aw
	goto f
o:
	if uint32(C) <= uint32(K) {
		goto ah
	}
	br = K - l0 - ac - 17
	m.StepsLeft = b - 1
	L = Fn5042(m, ax, br)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	j = 0
	ah = K + 1
	k = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) <= uint32(ah) {
		goto aj
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	switch A - 105 {
	case 0:
		goto ak
	case 1, 2, 3, 6, 7, 8, 11, 13, 14:
		goto p
	case 4:
		goto al
	case 5:
		goto am
	case 9:
		goto an
	case 10:
		goto ao
	case 12:
		goto ap
	case 15:
		goto aq
	default:
	}
	switch A - 83 {
	case 0, 5:
		o = j
		p = k
		goto g
	case 1, 3, 4:
		goto p
	case 2:
		goto ar
	default:
	}
	switch A - 10 {
	case 0, 3:
		o = j
		p = k
		goto g
	case 1, 2:
		goto p
	default:
	}
	switch A - 65 {
	case 0:
		goto as
	case 1, 2:
		goto p
	case 3:
		goto at
	default:
	}
	if A == 32 {
		o = j
		p = k
		goto g
	}
	if A == 74 {
		goto au
	}
	if A == 0 {
		goto av
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_extend8_s(A)
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 9012480, e)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ai = 0
	if l0 == d {
		n = ai
		goto f
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dC&64 != 0 {
		n = ai
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = dD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt == 0 {
		cV = ai
		goto I
	}
	n = ai
	goto f
G:
	E = ax
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 8746424
	if uint32(C) <= uint32(E) {
		K = E
		af = aF
		ag = bl
		goto o
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bm == 92 {
		goto ay
	}
az:
	if bm == y&255 {
		K = E
		af = aF
		ag = bl
		goto o
	}
	bo = E
aA:
	E = bo + 1
	goto ax
Y:
	U = dl
	V = 15
	goto n
Z:
	ad = a5
	ay = a4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = ds ^ a6*16843009
	a8 = -2139062144
	if (16843008-a7|a7)&a8 != a8 {
		U = ad
		V = ay
		goto n
	}
	a9 = 4
	ba = ad + a9
	az = ay - a9
	if 3 < uint32(az) {
		ad = ba
		ay = az
		goto aB
	}
	bb = ba
	aA = az
	goto aa
ad:
	aB = ae
	goto ae
H:
	if aC == aE {
		goto aC
	}
	bi = W
aD:
	bj = D
	bk = bi + base.B2i32(aE == bf)
	goto ag
aC:
	if W < 2 {
		K = D
		af = aD
		ag = bg
		goto o
	}
	bi = W - 1
	goto aD
ay:
	bn = E + 1
	if uint32(bn) < uint32(C) {
		bo = bn
		goto aA
	}
	goto az
ah:
	if l0 == d {
		goto t
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if du&64 != 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = dv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = af
	bq = 0
	m.StepsLeft = b - 1
	Fn24279(m, bq, 2, ag, e+48)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	n = bq
	goto f
I:
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	n = cV
	goto f
aj:
	dE = base.B2i32(l0 == d)
	if l0 == d {
		aO = 0
		goto J
	}
	bu = *(*int32)(unsafe.Add(a, _consts[23]))
	dF = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	m.StepsLeft = b - 1
	N = Fn4600(m, 57636592, bu+16, dF)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if dH == 1 {
		goto aE
	}
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	aO = ee
J:
	ef = 57636640
	eg = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(eg)+20)) = aO
	eh = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(eh)+40)) = k
	ei = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	c = Fn12139(m, L, br, j, e+56, e+60, ei)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b1 = 0
	if base.B2i32(c == b1)|j&1048576 == b1 {
		goto aF
	}
	if c != 0 {
		goto h
	}
	if l0 == d {
		goto u
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eY&64 != 0 {
		goto u
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if F != 183 {
		goto aG
	}
	cs = 8549489
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cs
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e5
	ct = 0
	m.StepsLeft = b - 1
	Fn24279(m, ct, 2, 8418311, e+32)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	n = ct
	goto f
av:
	bs = 0
	m.StepsLeft = b - 1
	Fn24279(m, bs, 2, 8549456, bs)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto aw
g:
	j = o
	ah = ah + 1
	k = p
	goto ai
au:
	o = j | 64
	p = k
	goto g
ap:
	o = j | 1703936
	p = k
	goto g
ar:
	o = j | 262144
	p = k
	goto g
an:
	o = j
	p = k | 128
	goto g
at:
	o = j | 16
	p = k
	goto g
as:
	o = j | -2147483648
	p = k
	goto g
aq:
	o = j | 128
	p = k
	goto g
ao:
	o = j | 32
	p = k
	goto g
am:
	o = j | 8192
	p = k
	goto g
al:
	o = j | 1024
	p = k
	goto g
ak:
	o = j | 8
	p = k
	goto g
aE:
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	if aG != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	dM = Fn24565(m, 1088)
	a = m.M
	b = m.StepsLeft
	O = dM
aJ:
	if O == 0 {
		goto K
	}
	aj = O
	P = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 256 {
		goto aL
	}
	if uint32(P-65) < 26 {
		goto aM
	}
	bW = P
aN:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bW)
	bX = 1
	aj = aj + bX
	P = P + bX
	goto aK
K:
	if O == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	aO = O
	goto J
aI:
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	dK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, 1088, dI)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	O = dK
	goto aJ
aL:
	q = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = aj + q
	if q == 256 {
		goto aQ
	}
	if uint32(q-97) <= 25 {
		goto aR
	}
	if uint32(q-65) < 26 {
		goto aS
	}
	bw = q
aT:
	aH = bw
aU:
	if aH < 256 {
		goto aV
	}
	bx = q
aW:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bx)
	q = q + 1
	goto aP
aQ:
	by = 0
	base.MemoryFill(m, r, by, int32(320))
	bz = r + 171
	l = by
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 256 {
		goto aY
	}
	aJ = 320
	s = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 576 {
		goto K
	}
	bG = 32
	bH = base.B2i32(s == bG) | base.B2i32(uint32(s-9) < 5)
	if uint32(s|bG-97) < 26 {
		goto a0
	}
	aK = bH
a1:
	if uint32(s-97) < 26 {
		goto a2
	}
	aL = aK
a3:
	if uint32(s-48) < 10 {
		goto a4
	}
	aM = aL
a5:
	bI = aM + 16
	if base.B2i32(uint32(s-48) < 10)|base.B2i32(uint32(s|32-97) < 26) != 0 {
		goto a6
	}
	bJ = aM
a7:
	if s == 95 {
		goto a8
	}
	bK = bJ
a9:
	*(*uint8)(unsafe.Add(a, uint32(s+r+320))) = uint8(bK)
	bL = 1
	aJ = aJ + bL
	s = s + bL
	goto aZ
aR:
	if uint32(q-97) < 26 {
		goto ba
	}
	bv = q
bb:
	aH = bv
	goto aU
ba:
	bv = q & 95
	goto bb
aS:
	bw = q | 32
	goto aT
aV:
	bx = aH
	goto aW
v:
	if base.B2i32(uint32(X-48) < 10)|base.B2i32(uint32(X|32-97) < 6) != 0 {
		goto bc
	}
bd:
	aN = X - 33
	if uint32(aN) <= 93 {
		goto be
	}
	if 94 < uint32(l-32) {
		goto bf
	}
	bP = 1
	bQ = 4
bg:
	bR = bQ + r + 224
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	d0 = dZ | bP
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(d0)
bf:
	bS = 33
	ak = aN + bS
	if uint32(ak-bS) <= 93 {
		goto bh
	}
	bT = 1
bi:
	if bT == 0 {
		goto bj
	}
bk:
	if base.B2i32(ak == 127)|base.B2i32(uint32(ak) < 32) != 0 {
		goto bl
	}
bm:
	l = aN + 34
	goto aX
bn:
	if l != 95 {
		goto v
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	dU = dT | 128
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dU)
	goto v
aY:
	B = int32(uint32(l) >> 3)
	bA = l - 48
	if uint32(bA) < 10 {
		aI = 64
		goto L
	}
	if uint32(l-65) < 26 {
		aI = 96
		goto L
	}
	if 25 < uint32(l-97) {
		goto bo
	}
	aI = 128
L:
	bB = r + (aI + B)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	dO = int32(int64(dN) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(dO)
bo:
	bC = 48
	X = bA + bC
	if base.B2i32(uint32(X-bC) < 10)|base.B2i32(uint32(X|32-97) < 26) != 0 {
		goto bp
	}
bq:
	bE = l - 9
	if base.B2i32(23 < uint32(bE))|base.B2i32(int32(1)<<(uint(bE)%32)&8388639 == 0) != 0 {
		goto bn
	}
	bF = B + r
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dS = int32(int64(dR) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dS)
	goto v
bp:
	bD = B + r + 160
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dQ = int32(int64(dP) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(dQ)
	goto bq
a0:
	aK = bH | 2
	goto a1
a2:
	aL = aK | 4
	goto a3
a4:
	aM = aL | 8
	goto a5
a6:
	bJ = bI
	goto a7
a8:
	bK = bI
	goto a9
bc:
	bM = B + r + 32
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dW = int32(int64(dV) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dW)
	goto bd
be:
	bN = B + r + 192
	bO = int32(1) << (uint(l&7) % 32)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	dY = int32(int64(bO) | int64(dX))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(dY)
	bP = bO
	bQ = B
	goto bg
bh:
	m.StepsLeft = b - 1
	d1 = Fn24429(m, ak)
	a = m.M
	b = m.StepsLeft
	bT = d1
	goto bi
bj:
	bU = B + r + 256
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	d3 = int32(int64(d2) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(d3)
	goto bk
bl:
	bV = B + r + 288
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	d5 = int32(int64(d4) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(d5)
	goto bm
aM:
	bW = P | 32
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	bY = *(*int32)(unsafe.Add(a, _consts[23]))
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	m.StepsLeft = b - 1
	d7 = Fn4614(m, 57636592, bY+16, d6)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bZ = 0
	m.StepsLeft = b - 1
	Fn24279(m, bZ, 2, 8507233, bZ)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ea&64 != 0 {
		goto M
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = eb - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
M:
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	n = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[33]))
	if e9 == 4096 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = 0
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = cu
	h = e + 80
	if 0|h == cu {
		goto bt
	}
	if c == 0 {
		goto bu
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fb != 1346589253 {
		goto bv
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if v&1 == 0 {
		goto bw
	}
	switch int32(4) {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	case 3:
		goto bA
	case 4:
		goto bB
	case 5:
		goto bC
	case 6:
		goto bD
	case 7:
		goto bE
	case 8:
		goto bF
	case 9:
		goto bG
	case 10:
		goto bH
	case 11:
		goto bI
	case 12:
		goto bJ
	case 13:
		goto bK
	case 14:
		goto bL
	case 15:
		goto bM
	case 16:
		goto bN
	case 17:
		goto bO
	case 18:
		goto bP
	case 19:
		goto bQ
	case 20:
		goto bR
	case 21:
		goto bS
	case 22:
		goto bT
	case 23:
		goto bU
	case 24:
		goto bV
	case 25:
		goto bW
	case 26:
		goto bX
	default:
		cB = -34
	}
bY:
	G = cB
i:
	if 0 <= G {
		goto bZ
	}
	cJ = G
b0:
	if l0 == d {
		goto w
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fH&64 != 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = fI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
w:
	fK = *(*int32)(unsafe.Add(a, uint32(e)+64))
	m.StepsLeft = b - 1
	Fn12135(m, fK)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cJ
	cL = 0
	m.StepsLeft = b - 1
	Fn24279(m, cL, 2, 8798759, e+16)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	n = cL
	goto f
aF:
	f = e + 200
	if 0|f == 0 {
		goto b1
	}
	if c == 0 {
		goto b2
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ek != 1346589253 {
		goto b3
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if t&1 == 0 {
		goto b4
	}
	switch int32(23) {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	case 5:
		goto ca
	case 6:
		goto cb
	case 7:
		goto cc
	case 8:
		goto cd
	case 9:
		goto ce
	case 10:
		goto cf
	case 11:
		goto cg
	case 12:
		goto ch
	case 13:
		goto ci
	case 14:
		goto cj
	case 15:
		goto ck
	case 16:
		goto cl
	case 17:
		goto cm
	case 18:
		goto cn
	case 19:
		goto co
	case 20:
		goto cp
	case 21:
		goto cq
	case 22:
		goto cr
	case 23:
		goto cs
	case 24:
		goto ct
	case 25:
		goto cu
	case 26:
		goto cv
	default:
		b8 = -34
	}
cw:
	Q = b8
j:
	if Q < 0 {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if eA == 0 {
		goto h
	}
	b9 = 0
	g = e + 204
	if 0|g == b9 {
		goto cx
	}
	if c == 0 {
		goto cy
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if eB != 1346589253 {
		goto cz
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if u&1 == 0 {
		goto cA
	}
	switch b9 {
	case 0:
		goto cB
	case 1:
		goto cC
	case 2:
		goto cD
	case 3:
		goto cE
	case 4:
		goto cF
	case 5:
		goto cG
	case 6:
		goto cH
	case 7:
		goto cI
	case 8:
		goto cJ
	case 9:
		goto cK
	case 10:
		goto cL
	case 11:
		goto cM
	case 12:
		goto cN
	case 13:
		goto cO
	case 14:
		goto cP
	case 15:
		goto cQ
	case 16:
		goto cR
	case 17:
		goto cS
	case 18:
		goto cT
	case 19:
		goto cU
	case 20:
		goto cV
	case 21:
		goto cW
	case 22:
		goto cX
	case 23:
		goto cY
	case 24:
		goto cZ
	case 25:
		goto c0
	case 26:
		goto c1
	default:
		cg = -34
	}
c2:
	R = cg
k:
	if R < 0 {
		goto h
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+206)))
	if eR&8 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12135(m, c)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if l0 == d {
		goto x
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if eT&64 != 0 {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = eU - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
x:
	aP = 0
	m.StepsLeft = b - 1
	Fn24279(m, aP, 2, 8721750, aP)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	n = aP
	goto f
b1:
	Q = 4
	goto j
b2:
	Q = -51
	goto j
b3:
	Q = -31
	goto j
b4:
	Q = -32
	goto j
y:
	Q = -55
	goto j
b:
	b8 = 0
	goto cw
cr:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f))) = ez
	goto b
cp:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	goto b
co:
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 112
	goto b
cm:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	goto b
cn:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ew
	goto b
cl:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	goto b
ck:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	goto b
cj:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == -1 {
		goto y
	}
	goto b
ci:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>13) & 1
	goto b
cg:
	if t&128 != 0 {
		goto c3
	}
	b6 = 0
c4:
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	goto b
ch:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>7) & 1
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>10) & 1
	goto b
cu:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 == -1 {
		goto y
	}
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>11) & 1
	goto b
cs:
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(t)>>22) & 1
	goto b
ct:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = es<<3 + 88
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(f))) = (c + 20) & (t << 25 >> 31)
	goto b
ca:
	if t&16 != 0 {
		goto c5
	}
	b4 = 0
c6:
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	goto b
cb:
	if t&16 != 0 {
		goto c7
	}
	b3 = int32(uint32(t)>>8) & 2
c8:
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	goto b
cv:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	goto b
cq:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != -1 {
		goto b
	}
	goto y
b9:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	goto b
b8:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	goto b
b7:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	goto b
b6:
	em = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	goto b
b5:
	el = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	goto b
c7:
	b3 = 1
	goto c8
c5:
	er = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b4 = er
	goto c6
c3:
	et = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b6 = et
	goto c4
cx:
	R = 4
	goto k
cy:
	R = -51
	goto k
cz:
	R = -31
	goto k
cA:
	R = -32
	goto k
z:
	R = -55
	goto k
c:
	cg = 0
	goto c2
cX:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(g))) = eQ
	goto c
cV:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eP
	goto c
cU:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 112
	goto c
cS:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eO
	goto c
cT:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	goto c
cR:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eM
	goto c
cQ:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eL
	goto c
cP:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf == -1 {
		goto z
	}
	goto c
cO:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>13) & 1
	goto c
cM:
	if u&128 != 0 {
		goto c9
	}
	ce = 0
da:
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	goto c
cN:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>7) & 1
	goto c
cL:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto c
cK:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>10) & 1
	goto c
c0:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd == -1 {
		goto z
	}
	goto c
cJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>11) & 1
	goto c
cY:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(u)>>22) & 1
	goto c
cZ:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ<<3 + 88
	goto c
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = (c + 20) & (u << 25 >> 31)
	goto c
cG:
	if u&16 != 0 {
		goto db
	}
	cc = 0
dc:
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	goto c
cH:
	if u&16 != 0 {
		goto dd
	}
	cb = int32(uint32(u)>>8) & 2
de:
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	goto c
c1:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(g))) = eH
	goto c
cW:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != -1 {
		goto c
	}
	goto z
cF:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eG
	goto c
cE:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	goto c
cD:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eE
	goto c
cC:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	goto c
cB:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	goto c
dd:
	cb = 1
	goto de
db:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cc = eI
	goto dc
c9:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ce = eK
	goto da
aG:
	aQ = e - -64
	if 100 <= F {
		goto df
	}
	al = 0
	e1 = base.B2i32(F < al)
	if F < al {
		goto dg
	}
	cj = 1
dh:
	if F < al {
		goto di
	}
	ck = 11110853
dj:
	cl = cj
	cm = ck
dk:
	am = cm
	cn = cl + 1
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = cn - 1
	if co <= 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	e2 = Fn24553(m, am)
	a = m.M
	b = m.StepsLeft
	cp = e2 + am + 1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if e3 != 0 {
		am = cp
		cn = co
		goto dl
	}
dn:
	cs = aQ
	goto aH
df:
	cl = F - 100
	cm = 11103792
	goto dk
dg:
	cj = al - F
	goto dh
di:
	ck = 11108336
	goto dj
dm:
	S = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(am+S))))
	if cq == 0 {
		goto dp
	}
	if S != 127 {
		goto dq
	}
	cr = 127
dr:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+cr))) = uint8(e4)
	goto dn
dq:
	*(*uint8)(unsafe.Add(a, uint32(aQ+S))) = uint8(cq)
	S = S + 1
	goto do
dp:
	cr = S
	goto dr
br:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 512
	m.StepsLeft = b - 1
	Fn4622(m, 57636496, 7780, e - -64)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto bs
ds:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if fN&1 == 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 13
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = cS
	m.StepsLeft = b - 1
	cT = Fn4592(m, 57636496, d, e+208)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if cT == 0 {
		z = cS
		goto l
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if fZ&128 != 0 {
		goto du
	}
	m.StepsLeft = b - 1
	f2 = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	J = f2
dv:
	*(*int32)(unsafe.Add(a, uint32(cT))) = J
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = f4
	gb = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(J))) = gd
	z = J
l:
	if l0 == d {
		n = z
		goto f
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if f5&64 != 0 {
		n = z
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = f6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		n = z
		goto f
	}
	cV = z
	goto I
bt:
	G = 4
	goto i
bu:
	G = -51
	goto i
bv:
	G = -31
	goto i
bw:
	G = -32
	goto i
A:
	G = -55
	goto i
d:
	cB = 0
	goto bY
bT:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(h))) = fq
	goto d
bR:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fp
	goto d
bQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 112
	goto d
bO:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fo
	goto d
bP:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fn
	goto d
bN:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	goto d
bM:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	goto d
bL:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA == -1 {
		goto A
	}
	goto d
bK:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>13) & 1
	goto d
bI:
	if v&128 != 0 {
		goto dw
	}
	cz = 0
dx:
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	goto d
bJ:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>7) & 1
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto d
bG:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>10) & 1
	goto d
bW:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy == -1 {
		goto A
	}
	goto d
bF:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>11) & 1
	goto d
bU:
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v)>>22) & 1
	goto d
bV:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fj<<3 + 88
	goto d
bE:
	*(*int32)(unsafe.Add(a, uint32(h))) = (c + 20) & (v << 25 >> 31)
	goto d
bC:
	if v&16 != 0 {
		goto dy
	}
	cx = 0
dz:
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	goto d
bD:
	if v&16 != 0 {
		goto dA
	}
	cw = int32(uint32(v)>>8) & 2
dB:
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	goto d
bX:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	goto d
bS:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != -1 {
		goto d
	}
	goto A
bB:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fg
	goto d
bA:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	goto d
bz:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	goto d
by:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(h))) = fd
	goto d
bx:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	goto d
dA:
	cw = 1
	goto dB
dy:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cx = fi
	goto dz
dw:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cz = fk
	goto dx
bZ:
	i = e + 76
	if 0|i == 0 {
		goto dC
	}
	if c == 0 {
		goto dD
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fr != 1346589253 {
		goto dE
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if w&1 == 0 {
		goto dF
	}
	switch int32(17) {
	case 0:
		goto dG
	case 1:
		goto dH
	case 2:
		goto dI
	case 3:
		goto dJ
	case 4:
		goto dK
	case 5:
		goto dL
	case 6:
		goto dM
	case 7:
		goto dN
	case 8:
		goto dO
	case 9:
		goto dP
	case 10:
		goto dQ
	case 11:
		goto dR
	case 12:
		goto dS
	case 13:
		goto dT
	case 14:
		goto dU
	case 15:
		goto dV
	case 16:
		goto dW
	case 17:
		goto dX
	case 18:
		goto dY
	case 19:
		goto dZ
	case 20:
		goto d0
	case 21:
		goto d1
	case 22:
		goto d2
	case 23:
		goto d3
	case 24:
		goto d4
	case 25:
		goto d5
	case 26:
		goto d6
	default:
		cI = -34
	}
d7:
	H = cI
m:
	if 0 <= H {
		goto ds
	}
	cJ = H
	goto b0
dC:
	H = 4
	goto m
dD:
	H = -51
	goto m
dE:
	H = -31
	goto m
dF:
	H = -32
	goto m
B:
	H = -55
	goto m
e:
	cI = 0
	goto d7
d2:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(i))) = fG
	goto e
d0:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fF
	goto e
dZ:
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 112
	goto e
dX:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+110)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fE
	goto e
dY:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+108)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	goto e
dW:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+102)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fC
	goto e
dV:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	goto e
dU:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH == -1 {
		goto B
	}
	goto e
dT:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>13) & 1
	goto e
dR:
	if w&128 != 0 {
		goto d8
	}
	cG = 0
d9:
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	goto e
dS:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>7) & 1
	goto e
dQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto e
dP:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>10) & 1
	goto e
d5:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF == -1 {
		goto B
	}
	goto e
dO:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>11) & 1
	goto e
d3:
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32(w)>>22) & 1
	goto e
d4:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fz<<3 + 88
	goto e
dN:
	*(*int32)(unsafe.Add(a, uint32(i))) = (c + 20) & (w << 25 >> 31)
	goto e
dL:
	if w&16 != 0 {
		goto ea
	}
	cE = 0
eb:
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	goto e
dM:
	if w&16 != 0 {
		goto ec
	}
	cD = int32(uint32(w)>>8) & 2
ed:
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	goto e
d6:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	goto e
d1:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != -1 {
		goto e
	}
	goto B
dK:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fw
	goto e
dJ:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	goto e
dI:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fu
	goto e
dH:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	goto e
dG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(i))) = fs
	goto e
ec:
	cD = 1
	goto ed
ea:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cE = fy
	goto eb
d8:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cG = fA
	goto d9
dt:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	x = Fn4982(m, Y&-8+24)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	cN = x + 16
	if Y != 0 {
		goto ee
	}
ef:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(cN+Y))) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = cO
	m.StepsLeft = b - 1
	cP = Fn4592(m, 57636496, x, e+208)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if cP != 0 {
		goto eg
	}
	Z = cM
eh:
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cQ&64 != 0 {
		z = Z
		goto l
	}
	fW = *(*int32)(unsafe.Add(a, uint32(x)))
	cR = fW - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		z = Z
		goto l
	}
	if cQ&128 != 0 {
		goto ei
	}
	m.StepsLeft = b - 1
	Fn4984(m, x)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	z = Z
	goto l
ee:
	base.MemoryCopy(m, cN, d+16, Y)
	goto ef
eg:
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if fQ&128 != 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	fT = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	I = fT
ek:
	*(*int32)(unsafe.Add(a, uint32(cP))) = I
	fV = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = fV
	f8 = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(I))) = ga
	Z = I
	goto eh
ej:
	m.StepsLeft = b - 1
	fR = Fn4982(m, 28)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	I = fR
	goto ek
ei:
	m.StepsLeft = b - 1
	Fn24566(m, x)
	a = m.M
	b = m.StepsLeft
	z = Z
	goto l
du:
	m.StepsLeft = b - 1
	f0 = Fn4982(m, 28)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	J = f0
	goto dv
}
func Fn12409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cf, c, cg, ch, ci, cj, aK, ck, cl, aL, cm, ab, cn, co, cp int32
	var cq, cr, ac, cs, ct, cu, ad, cv, cw, cx, cy, ae, aM, s, f, z int32
	var af, ag, ah, aN, cz, aO, cA, cB, j, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aP, cT, ai, A, aQ, aR int32
	var aj, B, aS, C, cU, cV, cW, aT, ak, D, cX, cY, cZ, aU, E, al int32
	var am, aV, F, c0, c1, c2, aW, G, g, c3, aX, aY, an, ao, aZ, ap int32
	var a0, aq, c4, c5, c6, c7, a1, ar, o, as, a2, c8, H, a3, at, a4 int32
	var a5, c9, a6, a7, I, da, a8, a9, ba, bb, db, dc, au, av, aw, bc int32
	var dd, de, bd, be, bf, bg, J, bh, df, dg, ax, ay, az, bi, dh, di int32
	var bj, bk, h, dj, dk, K, dl, bl, L, v, N, bm, bn, t, bo, bp int32
	var O, dm, bq, dn, br, do, bs, dp, P, aA, bt, bu, aB, bv, bw, dq int32
	var aC, bx, Q, by, R, bz, S, w, T, bA, bB, bC, u, bD, bE, x int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, U, aD, bN, bO, aE, bP, bQ, bR int32
	var bS, bT, aF, bU, V, bV, dr, ds, dt, bW, aG, bX, aH, du, dv, e int32
	var dw, bY, bZ, b0, aI, dx, dy, dz, dA, y, W, dB, dC, dD, dE, dF int32
	var dG, b1, dH, d, k, dI, dJ, b2, dK, dL, dM, dN, dO, l, b3, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, b4, eb, ec, X, b5, ed, Y, ee, b6, b7, n int32
	var Z, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, p, i, b8, b9, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var ca int32
	var cb, cc, cd, ce, aa, aJ, q int64
	_, _, _, _, _, _, _, _, _, _ = ct, cN, cP, dr, dy, eg, eu, ew, eM, eO
	r = 0
	cf = m.G0
	c = cf - 400
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = r
	*(*int32)(unsafe.Add(a, uint32(l6))) = r
	if l0 != 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
	if ci != 0 {
		goto G
	}
	cw = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ae = cx
H:
	if ae != 0 {
		s = ae
		goto k
	}
	aM = 0
I:
	f = aM
	z = 1
l:
	af = base.B2i32(l5 != 0)
	ag = r
	ah = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 0
	base.MemoryFill(m, c+88|4, aN, int32(128))
	base.MemoryFill(m, c+292, aN, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cz
	aO = c + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = aO
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if cA != 0 {
		goto K
	}
L:
	if z != 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if j == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(cC) <= uint32(j) {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(cD) <= uint32(j) {
		goto M
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(j) < uint32(cF) {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = j
d:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = aP
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	if cT == aP {
		goto N
	}
O:
	m.StepsLeft = b - 1
	g = Fn12410(m, c+88, 0, l2, l1)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	if aX == 1 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if aY&128 != 0 {
		goto Q
	}
	if aY&96 != 0 {
		goto R
	}
	if aX == 2 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if aZ == ao {
		goto T
	}
	ap = an + 12
	a0 = -1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = a0 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aZ != c4 {
		ap = ap + 16
		a0 = aq
		goto U
	}
	if aq != 1 {
		ar = an
		o = aq
		as = ao
		goto o
	}
	m.StepsLeft = b - 1
	c5 = Fn12306(m, c+88)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = 1
	ar = c7
	o = a1
	as = a1
o:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	a2 = o << 4
	c8 = *(*int32)(unsafe.Add(a, uint32(ar+a2)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = c8
	H = 0
	if l3 == H {
		I = H
		goto p
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a3 == 0 {
		I = H
		goto p
	}
	at = l3 + 1
	a4 = a3
	a5 = H
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a4&255)+uint32(_consts[37]))))
	a6 = c9 + a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if a7 != 0 {
		at = at + 1
		a4 = a7
		a5 = a6
		goto V
	}
	I = a6
p:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(g)+34)))
	a8 = I & 255
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g+I&15)+64)))
	bb = a9 + ba*12
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+7)))
	if a8 != db {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)))
	au = l3
	av = dc
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if aw == bc {
		goto X
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[37]))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[37]))))
	if dd != de {
		goto q
	}
Y:
	bd = 1
	au = au + bd
	av = av + bd
	goto W
k:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(s))) = aa
	f = s
	z = 0
	goto l
F:
	m.StepsLeft = b - 1
	cg = Fn12249(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch == 0 {
		ae = cg
		goto H
	}
a:
	m.StepsLeft = b
	return 0
G:
	cj = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	aK = m.T0[cj].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(cl) <= 31 {
		goto Z
	}
aa:
	cb = *(*int64)(unsafe.Add(a, _consts[40]))
	if cb <= 0 {
		goto r
	}
	cc = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	cd = base.I64_extend_i32_s(aK)
	if cb-cd <= cc {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
r:
	cm = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	ab = m.T0[cm].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if ab == 0 {
		aM = r
		goto I
	}
	co = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = cp + cr
	*(*int32)(unsafe.Add(a, _consts[41])) = ac
	cs = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(cs) < uint32(ac) {
		goto ac
	}
ad:
	ct = 57636696
	cu = *(*int32)(unsafe.Add(a, _consts[45]))
	ad = cu + 1
	*(*int32)(unsafe.Add(a, _consts[45])) = ad
	cv = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(cv) < uint32(ad) {
		goto ae
	}
af:
	s = ab
	goto k
Z:
	*(*int32)(unsafe.Add(a, _consts[39])) = 32
	goto aa
ab:
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[42])) = aL
	ce = *(*int64)(unsafe.Add(a, _consts[47]))
	if base.B2i32(ce == 0)|base.B2i32(cc < ce-cd) != 0 {
		goto r
	}
	f = r
	z = aL
	goto l
ac:
	*(*int32)(unsafe.Add(a, _consts[44])) = ac
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[46])) = ad
	goto af
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	b8 = 0
	if i != 0 {
		goto ag
	}
	b9 = b8
ah:
	m.StepsLeft = b - 1
	Fn12301(m, l0, p, b9, c)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	if l0 == 0 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(eB) <= uint32(i) {
		goto t
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(eC) <= uint32(i) {
		goto ai
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(i) < uint32(eE) {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(i))) = eF
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = i
e:
	m.StepsLeft = b - 1
	Fn12307(m, c+88)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if p == 0 {
		goto aj
	}
u:
	m.StepsLeft = b - 1
	eU = Fn12287(m, l0, p)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ca = eU
ak:
	m.G0 = c + 400
	m.StepsLeft = b
	return ca
c:
	if z != 0 {
		p = n
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z != 0 {
		goto al
	}
am:
	if l0 == 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(ej) <= uint32(f) {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ek) <= uint32(f) {
		goto an
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(f) < uint32(em) {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	p = n
	goto b
g:
	b6 = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b7 == 0 {
		n = b6
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = b7
	n = b6
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	Fn12288(m, c+88, Y, c+16)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto g
m:
	b5 = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if ed != 0 {
		n = b5
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	p = b5
	goto b
h:
	if X != 0 {
		n = X
		goto c
	}
	goto m
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(h)
	X = ag
	goto h
K:
	m.StepsLeft = b - 1
	Fn12288(m, aO, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto L
n:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if cH != 0 {
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if cJ != 0 {
		goto aq
	}
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto d
M:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = j
	goto d
ap:
	m.StepsLeft = b - 1
	Fn12229(m, l0, j)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto d
aq:
	cK = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	cL = m.T0[cK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = 57636660
	cO = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cO - cL
	cP = 57636696
	cQ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = cQ - 1
	goto ar
N:
	ai = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A <= 0 {
		G = ai
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = 0
	if A != 1 {
		goto as
	}
	am = ai
	aV = aR
at:
	F = *(*int32)(unsafe.Add(a, uint32(aQ+aV<<4)+4))
	if F == 0 {
		G = am
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if c2 != 0 {
		goto au
	}
	aW = am
av:
	G = aW
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(G)
	goto O
as:
	aj = ai
	B = aQ + 20
	aS = aR
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if C != 0 {
		goto ax
	}
	ak = aj
ay:
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	if D != 0 {
		goto az
	}
	E = ak
aA:
	al = aS + 2
	if A&2147483646 != al {
		aj = E
		B = B + 32
		aS = al
		goto aw
	}
	if A&1 == 0 {
		G = E
		goto i
	}
	am = E
	aV = al
	goto at
ax:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cV
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if cW != 0 {
		goto aB
	}
	aT = aj
aC:
	ak = aT
	goto ay
aB:
	aT = 0
	goto aC
az:
	cX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cY
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if cZ != 0 {
		goto aD
	}
	aU = ak
aE:
	E = aU
	goto aA
aD:
	aU = 0
	goto aE
au:
	aW = 0
	goto av
P:
	Y = 8524471
	goto f
Q:
	Y = 8524694
	goto f
R:
	Y = 8522830
	goto f
S:
	Y = 8522451
	goto f
T:
	ar = an
	o = -32768
	as = ao
	goto o
x:
	m.StepsLeft = b - 1
	e = Fn12415(m, c+88)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	if e != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(h)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if ea != 0 {
		X = ag
		goto h
	}
	m.StepsLeft = b - 1
	b4 = Fn12420(m, f, l4, c+396)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if base.B2i32(b4 != 17)|base.B2i32(48 < uint32(ah)) != 0 {
		X = b4
		goto h
	}
	m.StepsLeft = b - 1
	Fn12307(m, c+88)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ag = 17
	ah = ah + 1
	goto J
y:
	n = 1
	goto c
aH:
	if h < 0 {
		goto aI
	}
	if l5 == 0 {
		goto x
	}
	K = 0
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if dl&64 == K {
		R = K
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if bl == 0 {
		R = K
		goto z
	}
	L = K
	v = bl
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N <= 0 {
		Q = L
		goto A
	}
	bm = N & 3
	bn = 0
	if 4 <= uint32(N) {
		goto aK
	}
	bt = L
	bu = bn
aL:
	aB = v + bu<<3 + 36
	bv = bt
	bw = bm
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dq == h {
		goto aN
	}
	aC = bv
aO:
	bx = bw - 1
	if bx != 0 {
		aB = aB + 8
		bv = aC
		bw = bx
		goto aM
	}
	Q = aC
A:
	by = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if by != 0 {
		L = Q
		v = by
		goto aJ
	}
	R = Q
z:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bz != 0 {
		goto aP
	}
	aH = R
aQ:
	if aH == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH
	m.StepsLeft = b - 1
	du = Fn12412(m, l0, 8647501, c+48)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = du
	goto y
j:
	goto aH
q:
	be = 1
	bf = base.I32_extend16_s(da)
	if bf <= be {
		goto aR
	}
	bg = bf
aS:
	J = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = a9 + J*12
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+7)))
	if df != a8 {
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bh)))
	ax = l3
	ay = dg
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if az == bi {
		goto aV
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[37]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[37]))))
	if dh != di {
		goto B
	}
aW:
	bj = 1
	ax = ax + bj
	ay = ay + bj
	goto aU
X:
	if aw != 0 {
		goto Y
	}
	h = ba
	goto j
aR:
	bg = be
	goto aS
aX:
	h = -1
	goto j
B:
	bk = J + 1
	if bk != bg {
		J = bk
		goto aT
	}
	goto aX
aV:
	if az != 0 {
		goto aW
	}
	h = J
	goto j
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	m.StepsLeft = b - 1
	dj = Fn12412(m, l0, 9021753, c+32)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = dj
	goto y
aK:
	t = v + 60
	bo = L
	bp = bn
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 8404014
	dm = *(*int32)(unsafe.Add(a, uint32(t-24)))
	if dm == h {
		goto aZ
	}
	bq = bo
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if dn == h {
		goto a1
	}
	br = bq
a2:
	do = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if do == h {
		goto a3
	}
	bs = br
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if dp == h {
		goto a5
	}
	P = bs
a6:
	aA = bp + 4
	if N&2147483644 != aA {
		t = t + 32
		bo = P
		bp = aA
		goto aY
	}
	if bm == 0 {
		Q = P
		goto A
	}
	bt = P
	bu = aA
	goto aL
aZ:
	bq = O
	goto a0
a1:
	br = O
	goto a2
a3:
	bs = O
	goto a4
a5:
	P = O
	goto a6
aN:
	aC = 8404014
	goto aO
aP:
	S = R
	w = bz
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if T == 0 {
		V = S
		goto C
	}
	bA = T & 3
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bC = 0
	if 4 <= uint32(T) {
		goto a8
	}
	bN = S
	bO = bC
a9:
	aE = bB + bO<<1
	bP = bN
	bQ = bA
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 8755761
	bS = int32(*(*int16)(unsafe.Add(a, uint32(aE))))
	if h == bS {
		goto bb
	}
	bT = bP
bc:
	if bS == -2 {
		goto bd
	}
	aF = bT
be:
	bU = bQ - 1
	if bU != 0 {
		aE = aE + 2
		bP = aF
		bQ = bU
		goto ba
	}
	V = aF
C:
	bV = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if bV != 0 {
		goto bf
	}
	aG = V
bg:
	bX = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bX != 0 {
		S = aG
		w = bX
		goto a7
	}
	aH = aG
	goto aQ
a8:
	u = bB
	bD = S
	bE = bC
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 8755761
	bF = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	if base.B2i32(bF == -2)|base.B2i32(bF == h) != 0 {
		goto bi
	}
	bG = bD
bj:
	bH = int32(*(*int16)(unsafe.Add(a, uint32(u+2))))
	if base.B2i32(bH == -2)|base.B2i32(bH == h) != 0 {
		goto bk
	}
	bI = bG
bl:
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(u+4))))
	if base.B2i32(bJ == -2)|base.B2i32(bJ == h) != 0 {
		goto bm
	}
	bK = bI
bn:
	bL = int32(*(*int16)(unsafe.Add(a, uint32(u+6))))
	if h == bL {
		goto bo
	}
	bM = bK
bp:
	if bL == -2 {
		goto bq
	}
	U = bM
br:
	aD = bE + 4
	if T&65532 != aD {
		u = u + 8
		bD = U
		bE = aD
		goto bh
	}
	if bA == 0 {
		V = U
		goto C
	}
	bN = U
	bO = aD
	goto a9
bi:
	bG = x
	goto bj
bk:
	bI = x
	goto bl
bm:
	bK = x
	goto bn
bo:
	bM = x
	goto bp
bq:
	U = x
	goto br
bb:
	bT = bR
	goto bc
bd:
	aF = bR
	goto be
bf:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 7819
	m.StepsLeft = b - 1
	dr = Fn12414(m, c+56, bV)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	if dt != 0 {
		goto bs
	}
	bW = V
bt:
	aG = bW
	goto bg
bs:
	bW = 8755761
	goto bt
D:
	goto ao
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+60))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if dx <= aI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aI + 1
	dA = *(*int32)(unsafe.Add(a, uint32(e)+104))
	y = dA + aI*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(y))) = 64770
bv:
	W = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if 0 < W {
		goto bw
	}
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if dD < W+6 {
		goto by
	}
	b1 = W
bz:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+104))
	d = dH + b1*20
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+9)) = q
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+21)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+29)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	dI = 173
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dI)
	dJ = 113
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dJ)
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = b2
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = q
	dK = 95
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 30
	dL = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dL + 5
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = k
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = k
	dM = 85
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(dM)
	*(*uint16)(unsafe.Add(a, uint32(d)+62)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = k
	*(*uint8)(unsafe.Add(a, uint32(d)+81)) = uint8(k)
	dN = 71
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(dN)
	*(*uint16)(unsafe.Add(a, uint32(d)+82)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+109)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+101)) = q
	dO = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = dO + 6
	l = d
bA:
	b3 = int32(1) << (uint(o) % 32)
	dP = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = int32(int64(b3) | int64(dP))
	if as != 0 {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+a2)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+9)))
	if dT == 0 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = int32(int64(dU) | int64(b3))
E:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if dV != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	dW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+83)))
	if dY == 0 {
		goto bB
	}
bC:
	if l5 != 0 {
		goto bD
	}
bE:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = o
	d6 = 253
	*(*uint8)(unsafe.Add(a, uint32(l)+21)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = d4
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = d7
	d8 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = 4294967297
	m.StepsLeft = b - 1
	Fn12419(m, e, c+88)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto aG
bu:
	m.StepsLeft = b - 1
	dy = Fn12416(m, e, 2, o, af, b0, bZ)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto bv
bw:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(dB+W*20-18))) = uint16(dC)
	goto bx
by:
	m.StepsLeft = b - 1
	dE = Fn12417(m, e)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 0 {
		l = 0
		goto bA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+108))
	b1 = dG
	goto bz
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12418(m, e, dZ+40, d0, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if d2 != 0 {
		goto D
	}
	goto bC
bD:
	d3 = 114
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(d3)
	goto bE
al:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+151)))
	if ef != 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn12227(m, Z)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto am
bF:
	m.StepsLeft = b - 1
	eg = Fn12286(m, Z)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto bG
v:
	eq = *(*int32)(unsafe.Add(a, _consts[35]))
	if eq != 0 {
		goto bH
	}
bI:
	ey = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[ey].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	p = n
	goto b
w:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if eo == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn12229(m, l0, f)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	p = n
	goto b
an:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = f
	p = n
	goto b
bH:
	er = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	es = m.T0[er].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = 57636660
	ev = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = ev - es
	ew = 57636696
	ex = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = ex - 1
	goto bI
ag:
	b9 = 8527702
	goto ah
s:
	eI = *(*int32)(unsafe.Add(a, _consts[35]))
	if eI != 0 {
		goto bJ
	}
bK:
	eQ = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[eQ].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto e
t:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if eG == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn12229(m, l0, i)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto e
ai:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(i))) = eD
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = i
	goto e
bJ:
	eJ = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = 57636660
	eN = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = eN - eK
	eO = 57636696
	eP = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = eP - 1
	goto bK
aj:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if eT == 0 {
		ca = b8
		goto ak
	}
	goto u
	goto u
}
func Fn12729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fo, c, n, aL, fp, fq, fr, fs, ft, fu, fv, cN, aM, fw, fx, cO int32
	var aN, ah, cP, cQ, aO, cR, aP, J, cS, cT, fy, cU, cV, aQ, fz, fA int32
	var fB, cW, cX, p, fC, fD, fE, fF, fG, fH, fI, aR, aS, K, fJ, aT int32
	var fK, aU, aV, cY, cZ, aW, fL, fM, aX, aY, fN, L, N, c0, fO, aZ int32
	var c1, c2, fP, c3, fQ, fR, fS, fT, fU, fV, fW, q, E, k, a0, c4 int32
	var F, c5, a1, fX, O, r, a2, c6, l, ai, fY, aj, a3, ak, fZ, al int32
	var a4, am, f0, c7, an, a5, ao, f1, c8, s, t, P, f2, ap, a6, f3 int32
	var c9, da, db, dc, a7, dd, a8, G, H, aq, de, f4, df, dg, dh, di int32
	var f5, dj, dk, j, ar, as, at, i, a9, ba, dl, dm, bb, Q, dn, do int32
	var f6, dp, dq, bc, f7, f8, f9, dr, ds, u, ga, gb, gc, gd, ge, gf int32
	var gg, bd, be, R, gh, bf, gi, bg, bh, dt, du, bi, gj, gk, bj, bk int32
	var gl, dv, S, T, au, U, g, f, bl, bm, bn, dw, gm, bo, bp, gn int32
	var dx, bq, V, dy, dz, gp, dA, dB, br, gq, gr, gs, dC, dD, v, gt int32
	var gu, gv, gw, gx, gy, gz, bs, bt, W, gA, bu, gB, bv, bw, dE, dF int32
	var av, gC, dG, aw, dH, e, dI, bx, dJ, by, bz, bA, dK, dL, dM, bB int32
	var dN, bC, gD, bD, bE, dO, gE, bF, bG, gF, dP, bH, X, dQ, dR, gG int32
	var dS, dT, bI, gH, gI, gJ, dU, dV, w, gK, gL, gM, gN, gO, gP, gQ int32
	var bJ, bK, Y, gR, bL, gS, bM, bN, dW, dX, ax, gT, dY, dZ, bO, Z int32
	var d0, gU, gV, d1, gW, gX, gY, gZ, d2, g0, ay, d3, g1, g2, g3, d4 int32
	var g4, g5, g6, g7, g8, d5, g9, d6, ha, hb, hc, hd, he, hf, az, bP int32
	var x, bQ, d7, hg, bR, bS, hh, bT, aa, d8, d9, hi, ea, eb, bU, hj int32
	var hk, hl, ec, ed, y, hm, hn, ho, hp, hq, hr, hs, bV, bW, ab, ht int32
	var bX, hu, bY, bZ, ee, ef, b0, eg, b1, b2, eh, b3, ei, b4, b5, ac int32
	var hv, z, A, ej, ek, b6, el, hw, b7, aA, em, hx, hy, hz, aB, b8 int32
	var b9, en, eo, I, aC, ep, ca, eq, hA, cb, cc, hB, er, hC, hD, es int32
	var cd, et, eu, o, ev, ew, ex, ce, ey, ez, cf, eA, eB, cg, aD, hE int32
	var ch, h, hF, eC, eD, hG, hH, hI, hJ, eE, ci, eF, hK, cj, ck, hL int32
	var eG, cl, ad, eH, eI, hM, eJ, eK, cm, hN, hO, hP, eL, eM, B, hQ int32
	var hR, hS, hT, hU, hV, hW, cn, co, ae, hX, cp, hY, cq, cr, eN, eO int32
	var aE, hZ, eP, eQ, cs, ct, h0, cu, h1, h2, h3, h4, h5, h6, h7, h8 int32
	var h9, cv, cw, eR, ia, cx, aF, eS, ib, cy, af, eT, eU, ic, eV, eW int32
	var cz, id, ie, ig, eX, eY, C, ih, ii, ij, ik, il, im, in, cA, cB int32
	var ag, io, cC, ip, cD, cE, eZ, e0, aG, iq, cF, cG, ir, e1, e2, is int32
	var it, iu, iv, cH, iw, d, e3 int32
	var e4, cI, e5, e6, e7, e8, cJ, e9, fa, fb, fc, D, fd, fe, aH, cK int64
	var ff, fg, cL, aI, aJ, fh, aK, cM, fi, fj, fk, fl, fm, fn int64
	fo = m.G0
	c = fo - 128
	m.G0 = c
	n = -5
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aL != 91 {
		goto ai
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(az+l1))))
	if bP&15 != 11 {
		goto aj
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) <= uint32(l1) {
		goto q
	}
	bQ = int32(uint32(bP) >> 4)
	if 192 <= uint32(bP) {
		goto ak
	}
	bR = bQ
	bS = 1
al:
	fd = base.I64_extend_i32_u(bS) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(bR)&255)
	if uint64(base.I64_extend_i32_u(x)) < uint64(fd) {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bR & 255
	b1 = bS
B:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 246 <= uint32((b2-58)&255) {
		goto ao
	}
	if b2&255 != 35 {
		d = n
		goto a
	}
	ac = 0
	hv = m.G0
	z = hv - 16
	m.G0 = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) <= uint32(l1) {
		o = ac
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+l1))))
	b6 = int32(uint32(ek) >> 4)
	if 192 <= uint32(ek) {
		goto ap
	}
	b7 = b6
	aA = 1
aq:
	em = b7 & 255
	ff = base.I64_extend_i32_u(aA) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(b7)&255)
	if uint64(ff) <= uint64(base.I64_extend_i32_u(A)) {
		aB = aA
		b8 = em
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(ff) <= uint64(base.I64_extend_i32_u(A-hx)) {
		aB = aA
		b8 = em
		goto r
	}
	o = ac
c:
	m.G0 = z + 16
	cL = base.I64_extend_i32_u(o)
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if ev == 45 {
		goto ar
	}
	eA = ev
	eB = 2
	fh = cL
as:
	if eA&255 != 93 {
		d = n
		goto a
	}
	cg = eB
	aK = fh
at:
	aD = l1 + b1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ch = aD + hE
	if uint32(ch) <= uint32(aD) {
		goto au
	}
	h = aD
	cM = aK
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 0 {
		goto aw
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(h+az))))
	ci = int32(uint32(eE) >> 4)
	if 192 <= uint32(eE) {
		goto ax
	}
	cj = ci
	ck = 1
ay:
	fi = base.I64_extend_i32_u(ck) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(cj)&255)
	if uint64(fi) <= uint64(base.I64_extend_i32_u(x)) {
		goto C
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(fi) <= uint64(base.I64_extend_i32_u(x-hL)) {
		goto C
	}
	d = -1
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
s:
	m.StepsLeft = b - 1
	Fn12746(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto b
	}
	d = cH
	goto a
D:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	if base.B2i32(12 < uint32(cv&15))|base.B2i32(uint32(i) <= uint32(e)) != 0 {
		d = f
		goto a
	}
	cw = int32(uint32(cv) >> 4)
	if 192 <= uint32(cv) {
		goto az
	}
	cx = cw
	aF = 1
aA:
	eS = cx & 255
	fm = base.I64_extend_i32_u(aF) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(cx)&255)
	if uint64(fm) <= uint64(cJ) {
		cF = eS
		cG = aF
		goto t
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(fm) <= uint64(base.I64_extend_i32_u(i-ib)) {
		cF = eS
		cG = aF
		goto t
	}
	d = f
	goto a
ai:
	if aL != 46 {
		goto aB
	}
	E = l2 + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+l1))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if c4 != 34 {
		goto aC
	}
	O = l2 + 2
	r = 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+E))))
	if a2 != 92 {
		goto aE
	}
	di = r + 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(di+E))))
	if f5 != 0 {
		goto aF
	}
	dj = r
aG:
	dk = dj
aH:
	r = dk + 1
	goto aD
aB:
	if aL != 0 {
		d = n
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if fp == 0 {
		q = l1
		goto d
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if fq != 0 {
		q = l1
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fr != 0 {
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e4 = 100
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = fs + fv
	if uint32(cN) <= 100 {
		goto aI
	}
	cI = base.I64_extend_i32_u(cN) + e4
aJ:
	m.StepsLeft = b - 1
	aM = Fn12249(m, fu, cI)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
	if aM == 0 {
		goto aK
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(cI)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cO == 0 {
		goto E
	}
	base.MemoryCopy(m, aM, ft, cO)
E:
	aN = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) <= uint32(l1) {
		goto aL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+l1))))
	aO = int32(uint32(cQ) >> 4)
	if 192 <= uint32(cQ) {
		goto aM
	}
	aX = 1
	aY = aO
aN:
	e6 = base.I64_extend_i32_u(aX) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(aY)&255)
	if uint64(base.I64_extend_i32_u(ah)) < uint64(e6) {
		goto aO
	}
aP:
	L = aY
	N = aX
f:
	c0 = L + N
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	switch fO - 1 {
	case 0:
		goto aQ
	default:
	case 2:
		q = l1
		goto d
	case 4:
		goto aR
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12741(m, l0, l1, c0, fU, fV)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto b
	}
	q = l1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	d = q
	goto a
aI:
	cI = e4
	goto aJ
b:
	m.StepsLeft = b
	return 0
aK:
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(fx)
	q = l1
	goto d
aL:
	L = aN
	N = 0
	goto f
aM:
	if aO == 12 {
		goto aS
	}
	aP = c + 124
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aO - 13 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	cW = l1 + 8
	if uint32(J) <= uint32(cW) {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = cX + l1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if fC != 0 {
		goto g
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if fD != 0 {
		goto g
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if fE != 0 {
		goto g
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if fF != 0 {
		aU = 0
		aV = 0
		goto F
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	aR = fG<<16 | fH<<24 | fI<<8
	aS = cW + cX
	K = 9
G:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = aR | fJ
	e5 = base.I64_extend_i32_u(K) + (base.I64_extend_i32_u(aT) + base.I64_extend_i32_u(l1))
	if uint64(e5) <= uint64(base.I64_extend_i32_u(J)) {
		aU = K
		aV = aT
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(J-fK)) < uint64(e5) {
		goto u
	}
	aU = K
	aV = aT
F:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aV
	aW = aU
H:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	L = fL
	N = aW
	goto f
aV:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cP+cR))))
	aX = 2
	aY = fM
	goto aN
aS:
	cR = l1 + 1
	if uint32(cR) < uint32(ah) {
		goto aV
	}
	L = aN
	N = 0
	goto f
g:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ
	aW = cZ
	goto H
u:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = cY
	aW = cY
	goto H
aU:
	cU = l1 + 4
	if uint32(J) <= uint32(cU) {
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = cV + l1
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+2))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	aR = fz<<16 | fA<<24 | fB<<8
	aS = cU + cV
	K = 5
	goto G
aT:
	cS = l1 + 2
	if uint32(J) <= uint32(cS) {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cT+1))))
	aR = fy << 8
	aS = cS + cT
	K = 3
	goto G
aO:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(ah-fN)) < uint64(e6) {
		L = aN
		N = 0
		goto f
	}
	goto aP
aR:
	c3 = -3
	if l3 != 0 {
		d = c3
		goto a
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2-1))))
	if fQ != 93 {
		d = c3
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12741(m, l0, l1, 0, fR, fS)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto b
	}
	q = l1
	goto d
aQ:
	if l3 != 0 {
		goto aW
	}
	aZ = l1
aX:
	if l3 != 0 {
		goto aY
	}
	c1 = 0
aZ:
	c2 = 0
	m.StepsLeft = b - 1
	Fn12741(m, l0, aZ, c0+c1, c2, c2)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto b
	}
	q = aZ
	goto d
aW:
	aZ = l3
	goto aX
aY:
	c1 = l1 - l3
	goto aZ
I:
	if a0&15 != 12 {
		d = -2
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) <= uint32(l1) {
		goto a0
	}
	ba = int32(uint32(a0) >> 4)
	if 192 <= uint32(a0) {
		goto a1
	}
	bj = 1
	bk = ba
a2:
	e8 = base.I64_extend_i32_u(bj) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(bk)&255)
	if uint64(e8) <= uint64(base.I64_extend_i32_u(i)) {
		goto J
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(e8) <= uint64(base.I64_extend_i32_u(i-gl)) {
		goto J
	}
	dv = 0
	S = dv
	T = dv
h:
	au = l1 + S
	U = au + T
	if uint32(au) < uint32(U) {
		goto a3
	}
	Z = au
a4:
	if uint32(U) < uint32(Z) {
		goto a5
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if uint32(d0) < 3 {
		d = -2
		goto a
	}
	if d0 == 5 {
		goto a6
	}
a7:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gV
	if at != 0 {
		goto a8
	}
	d1 = 9
a9:
	m.StepsLeft = b - 1
	Fn12743(m, c, d1, base.I64_extend_i32_u(j), 0)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto b
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	gZ = gX | gY
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(gZ)
	m.StepsLeft = b - 1
	d2 = Fn12744(m, l0, c - -64, ar+E)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto b
	}
	if 4294967290 < uint32(d2) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = ay + j
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	g2 = Fn12745(m, l0, d3+g1)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto b
	}
	if g2 == 0 {
		goto i
	}
	d4 = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn12741(m, l0, Z, d4, d4, g4+d3)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto b
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if g6 != 0 {
		goto i
	}
	if ay != 0 {
		goto ba
	}
bb:
	d5 = ay + Z
	if j != 0 {
		goto bc
	}
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d6 != 0 {
		goto be
	}
bf:
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hc == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn12746(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto b
	}
i:
	m.StepsLeft = b - 1
	Fn12728(m, c - -64)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12728(m, c)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto b
	}
	d = d2
	goto a
bg:
	if F == 0 {
		d = n
		goto a
	}
	j = F
	ar = F
	as = E
	at = 1
	goto I
aC:
	F = 0
	c5 = c4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = c5 & 255
	if base.B2i32(a1 == 0)|base.B2i32(a1 == 46)|base.B2i32(a1 == 91) != 0 {
		goto bg
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(F+(l2+2)))))
	F = F + 1
	c5 = fX
	goto bh
aE:
	if a2 == 0 {
		d = n
		goto a
	}
	if a2 != 34 {
		dk = r
		goto aH
	}
	c6 = 1
	l = r - c6
	ai = 0
	if base.B2i32(O&3 == ai)|base.B2i32(l == ai) == ai {
		goto bi
	}
	s = O
	t = l
	P = base.B2i32(l != ai)
j:
	if P == 0 {
		goto K
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(92 == f2)|base.B2i32(uint32(t) < 4) == 0 {
		goto bj
	}
	dd = s
	a8 = t
bk:
	if a8 == 0 {
		goto K
	}
	G = dd
	H = a8
e:
	aq = G
	de = H
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 92 == f4 {
		goto bm
	}
	df = 1
	dg = de - df
	if dg != 0 {
		aq = aq + df
		de = dg
		goto bl
	}
K:
	dh = 0
bn:
	j = l
	ar = r + c6
	as = O
	at = base.B2i32(dh == 0)
	goto I
bi:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if fY == 92 {
		goto bo
	}
	aj = l - 1
	a3 = 0
	e3 = 3
	ak = l2 + e3
	if base.B2i32(ak&e3 == a3)|base.B2i32(aj == a3) != 0 {
		s = ak
		t = aj
		P = base.B2i32(aj != a3)
		goto j
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fZ == 92 {
		G = ak
		H = aj
		goto e
	}
	al = l - 2
	a4 = 0
	am = l2 + 4
	if base.B2i32(am&3 == a4)|base.B2i32(al == a4) != 0 {
		s = am
		t = al
		P = base.B2i32(al != a4)
		goto j
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if f0 == 92 {
		G = am
		H = al
		goto e
	}
	c7 = 3
	an = l - c7
	a5 = 0
	ao = l2 + 5
	if base.B2i32(ao&c7 == a5)|base.B2i32(an == a5) != 0 {
		s = ao
		t = an
		P = base.B2i32(an != a5)
		goto j
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if f1 == 92 {
		G = ao
		H = an
		goto e
	}
	c8 = l - 4
	s = l2 + 6
	t = c8
	P = base.B2i32(c8 != 0)
	goto j
bo:
	G = O
	H = l
	goto e
bj:
	ap = s
	a6 = t
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c9 = f3 ^ 1549556828
	da = -2139062144
	if (16843008-c9|c9)&da != da {
		G = ap
		H = a6
		goto e
	}
	db = 4
	dc = ap + db
	a7 = a6 - db
	if 3 < uint32(a7) {
		ap = dc
		a6 = a7
		goto bp
	}
	dd = dc
	a8 = a7
	goto bk
bm:
	dh = aq
	goto bn
aF:
	dj = di
	goto aG
a0:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a9
	S = a9
	T = a9
	goto h
a1:
	if ba == 12 {
		goto bq
	}
	bb = c + 124
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ba - 13 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
	dr = l1 + 8
	if uint32(Q) <= uint32(dr) {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = ds + l1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if ga != 0 {
		goto k
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if gb != 0 {
		goto k
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	if gc != 0 {
		goto k
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if gd != 0 {
		bg = 0
		bh = 0
		goto L
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(u+6))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	bd = ge<<16 | gf<<24 | gg<<8
	be = dr + ds
	R = 9
M:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bf = bd | gh
	e7 = base.I64_extend_i32_u(R) + (base.I64_extend_i32_u(bf) + base.I64_extend_i32_u(l1))
	if uint64(e7) <= uint64(base.I64_extend_i32_u(Q)) {
		bg = R
		bh = bf
		goto L
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-gi)) < uint64(e7) {
		goto v
	}
	bg = R
	bh = bf
L:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bh
	bi = bg
N:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+124))
	S = bi
	T = gj
	goto h
bt:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dl+k))))
	bj = 2
	bk = gk
	goto a2
bq:
	dl = l1 + 1
	if uint32(dl) < uint32(i) {
		goto bt
	}
	dm = 0
	S = dm
	T = dm
	goto h
k:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = du
	bi = du
	goto N
v:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = dt
	bi = dt
	goto N
bs:
	dp = l1 + 4
	if uint32(Q) <= uint32(dp) {
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = dq + l1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+2))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+1))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+3))))
	bd = f7<<16 | f8<<24 | f9<<8
	be = dp + dq
	R = 5
	goto M
br:
	dn = l1 + 2
	if uint32(Q) <= uint32(dn) {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+do+1))))
	bd = f6 << 8
	be = dn + do
	R = 3
	goto M
J:
	S = bj
	T = bk & 255
	goto h
a3:
	cJ = base.I64_extend_i32_u(i)
	g = au
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = -1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	bm = bl & 15
	if uint32(bm-11) < 4294967292 {
		d = f
		goto a
	}
	bn = int32(uint32(bl) >> 4)
	if 192 <= uint32(bl) {
		goto bv
	}
	bo = 1
	bp = bn
bw:
	e9 = base.I64_extend_i32_u(bo) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(bp)&255)
	if uint64(cJ) < uint64(e9) {
		goto bx
	}
by:
	dx = bp & 255
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dx
	dG = bo
	aw = dx
bz:
	dH = g + dG
	e = dH + aw
	if uint32(U) <= uint32(e) {
		d = f
		goto a
	}
	dI = dH + k
	bx = 0
	dJ = base.B2i32(bm == 7) | base.B2i32(bm == 10)
	if base.B2i32(at == bx)|base.B2i32(dJ == bx) == bx {
		goto bA
	}
	m.StepsLeft = b - 1
	gD = Fn12742(m, as, j, at, dI, aw, dJ)
	a = m.M
	b = m.StepsLeft
	if gD != 0 {
		goto D
	}
O:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	if 12 < uint32(bD&15) {
		d = f
		goto a
	}
	bE = int32(uint32(bD) >> 4)
	if 192 <= uint32(bD) {
		goto bB
	}
	bF = bE
	bG = 1
bC:
	fb = base.I64_extend_i32_u(bG) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(bF)&255)
	if uint64(cJ) < uint64(fb) {
		goto bD
	}
bE:
	dP = bF & 255
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dP
	dY = dP
	dZ = bG
bF:
	bO = dZ + e + dY
	if uint32(bO) < uint32(U) {
		g = bO
		goto bu
	}
	Z = bO
	goto a4
bG:
	bq = c + 124
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch bn - 13 {
	case 0:
		goto bH
	case 1:
		goto bI
	default:
	}
	dC = g + 8
	if uint32(V) <= uint32(dC) {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = dD + g
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if gt != 0 {
		goto l
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if gu != 0 {
		goto l
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if gv != 0 {
		goto l
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	if gw != 0 {
		bv = 0
		bw = 0
		goto P
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(v+7))))
	bs = gx<<16 | gy<<24 | gz<<8
	bt = dC + dD
	W = 9
Q:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = bs | gA
	fa = base.I64_extend_i32_u(W) + (base.I64_extend_i32_u(bu) + base.I64_extend_i32_u(g))
	if uint64(fa) <= uint64(base.I64_extend_i32_u(V)) {
		bv = W
		bw = bu
		goto P
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(V-gB)) < uint64(fa) {
		goto w
	}
	bv = W
	bw = bu
P:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bw
	av = bv
R:
	if av == 0 {
		d = f
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dG = av
	aw = gC
	goto bz
bv:
	if bn != 12 {
		goto bG
	}
	dw = g + 1
	if uint32(i) <= uint32(dw) {
		d = f
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(dw+k))))
	bo = 2
	bp = gm
	goto bw
bx:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(i-gn)) < uint64(e9) {
		d = f
		goto a
	}
	goto by
l:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = dF
	av = dF
	goto R
w:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = dE
	av = dE
	goto R
bI:
	dA = g + 4
	if uint32(V) <= uint32(dA) {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = dB + g
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(br+2))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(br+1))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(br+3))))
	bs = gq<<16 | gr<<24 | gs<<8
	bt = dA + dB
	W = 5
	goto Q
bH:
	dy = g + 2
	if uint32(V) <= uint32(dy) {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(g+dz+1))))
	bs = gp << 8
	bt = dy + dz
	W = 3
	goto Q
bA:
	if j != aw {
		goto O
	}
	by = 0
	if j == by {
		bC = by
		goto S
	}
	bz = as
	bA = dI
	dK = j
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dL == dM {
		goto bK
	}
	bC = dL - dM
S:
	if bC != 0 {
		goto O
	}
	goto D
bK:
	bB = 1
	dN = dK - bB
	if dN != 0 {
		bz = bz + bB
		bA = bA + bB
		dK = dN
		goto bJ
	}
	bC = by
	goto S
bL:
	bH = c + 124
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch bE - 13 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
	}
	dU = e + 8
	if uint32(X) <= uint32(dU) {
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = dV + e
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if gK != 0 {
		goto m
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if gL != 0 {
		goto m
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	if gM != 0 {
		goto m
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if gN != 0 {
		bM = 0
		bN = 0
		goto T
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	bJ = gO<<16 | gP<<24 | gQ<<8
	bK = dU + dV
	Y = 9
U:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = bJ | gR
	fc = base.I64_extend_i32_u(Y) + (base.I64_extend_i32_u(bL) + base.I64_extend_i32_u(e))
	if uint64(fc) <= uint64(base.I64_extend_i32_u(X)) {
		bM = Y
		bN = bL
		goto T
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(X-gS)) < uint64(fc) {
		goto x
	}
	bM = Y
	bN = bL
T:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bN
	ax = bM
V:
	if ax == 0 {
		d = f
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dY = gT
	dZ = ax
	goto bF
bB:
	if bE != 12 {
		goto bL
	}
	dO = e + 1
	if uint32(i) <= uint32(dO) {
		d = f
		goto a
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dO+k))))
	bF = gE
	bG = 2
	goto bC
bD:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(i-gF)) < uint64(fb) {
		d = f
		goto a
	}
	goto bE
m:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = dX
	ax = dX
	goto V
x:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW
	ax = dW
	goto V
bN:
	dS = e + 4
	if uint32(X) <= uint32(dS) {
		goto x
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = dT + e
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bI+2))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bI+1))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+3))))
	bJ = gH<<16 | gI<<24 | gJ<<8
	bK = dS + dT
	Y = 5
	goto U
bM:
	dQ = e + 2
	if uint32(X) <= uint32(dQ) {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e+dR+1))))
	bJ = gG << 8
	bK = dQ + dR
	Y = 3
	goto U
a5:
	d = -1
	goto a
a6:
	m.StepsLeft = b - 1
	gU = Fn12443(m, 8820818, ar+E, 11112800, 91)
	a = m.M
	b = m.StepsLeft
	if gU != 0 {
		d = -3
		goto a
	}
	goto a7
a8:
	d1 = 10
	goto a9
ba:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, g7+Z, g8, ay)
	goto bb
bc:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, g9+d5, as, j)
	goto bd
be:
	ha = *(*int32)(unsafe.Add(a, uint32(l0)))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	base.MemoryCopy(m, ha+d5+j, hb, d6)
	goto bf
aj:
	d = -2
	goto a
q:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eg
	b1 = eg
	goto B
bO:
	bT = c + 124
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch bQ - 13 {
	case 0:
		goto bP
	case 1:
		goto bQ
	default:
	}
	ec = l1 + 8
	if uint32(aa) <= uint32(ec) {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = ed + l1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if hm != 0 {
		goto n
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	if hn != 0 {
		goto n
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	if ho != 0 {
		goto n
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	if hp != 0 {
		bY = 0
		bZ = 0
		goto W
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	bV = hq<<16 | hr<<24 | hs<<8
	bW = ec + ed
	ab = 9
X:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = bV | ht
	fe = base.I64_extend_i32_u(ab) + (base.I64_extend_i32_u(bX) + base.I64_extend_i32_u(l1))
	if uint64(fe) <= uint64(base.I64_extend_i32_u(aa)) {
		bY = ab
		bZ = bX
		goto W
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(aa-hu)) < uint64(fe) {
		goto y
	}
	bY = ab
	bZ = bX
W:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bZ
	b0 = bY
Y:
	b1 = b0
	goto B
ak:
	if bQ != 12 {
		goto bO
	}
	d7 = l1 + 1
	if uint32(x) <= uint32(d7) {
		goto q
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(d7+az))))
	bR = hg
	bS = 2
	goto al
am:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(x-hh)) < uint64(fd) {
		goto q
	}
	goto an
n:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = ef
	b0 = ef
	goto Y
y:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = ee
	b0 = ee
	goto Y
bQ:
	ea = l1 + 4
	if uint32(aa) <= uint32(ea) {
		goto y
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = eb + l1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bU+2))))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bU+1))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bU+3))))
	bV = hj<<16 | hk<<24 | hl<<8
	bW = ea + eb
	ab = 5
	goto X
bP:
	d8 = l1 + 2
	if uint32(aa) <= uint32(d8) {
		goto y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d9+1))))
	bV = hi << 8
	bW = d8 + d9
	ab = 3
	goto X
ao:
	eh = b2
	b3 = 1
	aH = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aH) < 4294967295 {
		goto bS
	}
	cK = aH
bT:
	ei = 1
	b4 = b3 + ei
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+b3+ei))))
	if 245 < uint32((b5-58)&255) {
		eh = b5
		b3 = b4
		aH = cK
		goto bR
	}
	if uint32(b4) < 2 {
		d = n
		goto a
	}
	if b5&255 == 93 {
		cg = b4
		aK = cK
		goto at
	}
	d = n
	goto a
bS:
	cK = aH*10 + base.I64_extend_i32_u(eh)&255 - 48
	goto bT
r:
	if aB == 0 {
		o = ac
		goto c
	}
	b9 = l1 + aB
	en = b9 + b8
	if uint32(en) <= uint32(b9) {
		o = ac
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = b9
	aC = 1
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(I+eo))))
	ca = int32(uint32(ep) >> 4)
	if uint32(ep) < 192 {
		goto bV
	}
	if ca != 12 {
		goto bW
	}
	eq = I + 1
	if uint32(A) <= uint32(eq) {
		o = aC
		goto c
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(eq+eo))))
	cb = hA
	cc = 2
bX:
	fg = base.I64_extend_i32_u(cc) + (base.I64_extend_i32_u(I) + base.I64_extend_i32_u(cb)&255)
	if uint64(base.I64_extend_i32_u(A)) < uint64(fg) {
		goto bY
	}
bZ:
	er = cb & 255
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = er
	es = er
	cd = cc
b0:
	et = aC + 1
	if cd != 0 {
		goto b1
	}
b2:
	o = et - 1
	goto c
b3:
	m.StepsLeft = b - 1
	hy = Fn12731(m, l0, l1, z+12, b6)
	a = m.M
	b = m.StepsLeft
	hz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aB = hy
	b8 = hz
	goto r
ap:
	if b6 != 12 {
		goto b3
	}
	el = l1 + 1
	if uint32(A) <= uint32(el) {
		o = ac
		goto c
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(el+ej))))
	b7 = hw
	aA = 2
	goto aq
bW:
	m.StepsLeft = b - 1
	hC = Fn12731(m, l0, I, z+12, ca)
	a = m.M
	b = m.StepsLeft
	hD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	es = hD
	cd = hC
	goto b0
bV:
	cb = ca
	cc = 1
	goto bX
bY:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(A-hB)) < uint64(fg) {
		o = aC
		goto c
	}
	goto bZ
b1:
	eu = I + cd + es
	if uint32(eu) < uint32(en) {
		I = eu
		aC = et
		goto bU
	}
	goto b2
ar:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if uint32((ew-58)&255) < 246 {
		d = n
		goto a
	}
	ex = ew
	ce = 3
	aI = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aI) < 4294967295 {
		goto b5
	}
	aJ = aI
b6:
	ey = 1
	ez = ce + ey
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ce+ey))))
	if 245 < uint32((cf-58)&255) {
		ex = cf
		ce = ez
		aI = aJ
		goto b4
	}
	if uint64(cL) < uint64(aJ) {
		goto b7
	}
	eA = cf
	eB = ez
	fh = cL - aJ
	goto as
b5:
	aJ = aI*10 + base.I64_extend_i32_u(ex)&255 - 48
	goto b6
b7:
	d = -2
	goto a
Z:
	if uint32(ch) < uint32(ct) {
		goto b8
	}
	if base.B2i32(fl == 0) == 0 {
		goto b9
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if uint32(h0) < 3 {
		d = -2
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn12744(m, l0, c - -64, l2+cg+1)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto b
	}
	if 4294967290 < uint32(cu) {
		goto aa
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	h3 = Fn12745(m, l0, h2)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto b
	}
	if h3 == 0 {
		goto aa
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn12741(m, l0, ct, 0, h5, h6)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto b
	}
aa:
	m.StepsLeft = b - 1
	Fn12728(m, c - -64)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h9 == 0 {
		d = cu
		goto a
	}
	cH = cu
	goto s
au:
	ct = aD
	fl = aK
	goto Z
ca:
	ct = cs
	fl = fk
	goto Z
aw:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eC = hF + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(eC)
	if 999 < uint32(eC&65535) {
		goto cb
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(aK)
	m.StepsLeft = b - 1
	eD = Fn12729(m, l0, h, l2+cg+1, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto b
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	hI = hH - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(hI)
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hJ != 0 {
		cH = eD
		goto s
	}
	d = eD
	goto a
cb:
	d = -4
	goto a
ab:
	fk = cM - 1
	cs = h + eQ + eP
	if uint32(cs) < uint32(ch) {
		h = cs
		cM = fk
		goto av
	}
	goto ca
cc:
	cl = c + 124
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ci - 13 {
	case 0:
		goto cd
	case 1:
		goto ce
	default:
	}
	eL = h + 8
	if uint32(ad) <= uint32(eL) {
		goto o
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = eM + h
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if hQ != 0 {
		goto o
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if hR != 0 {
		goto o
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	if hS != 0 {
		goto o
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(B+4))))
	if hT != 0 {
		cq = 0
		cr = 0
		goto ac
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(B+7))))
	cn = hU<<16 | hV<<24 | hW<<8
	co = eL + eM
	ae = 9
ad:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cp = cn | hX
	fj = base.I64_extend_i32_u(ae) + (base.I64_extend_i32_u(cp) + base.I64_extend_i32_u(h))
	if uint64(fj) <= uint64(base.I64_extend_i32_u(ad)) {
		cq = ae
		cr = cp
		goto ac
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(ad-hY)) < uint64(fj) {
		goto z
	}
	cq = ae
	cr = cp
ac:
	*(*int32)(unsafe.Add(a, uint32(cl))) = cr
	aE = cq
ae:
	if aE == 0 {
		goto cf
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	eP = hZ
	eQ = aE
	goto ab
ax:
	if ci != 12 {
		goto cc
	}
	eF = h + 1
	if !(uint32(x) <= uint32(eF)) {
		hK = int32(*(*uint8)(unsafe.Add(a, uint32(eF+az))))
		cj = hK
		ck = 2
		goto ay
	}
	d = -1
	goto a
C:
	eG = cj & 255
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eG
	eP = eG
	eQ = ck
	goto ab
o:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(cl))) = eO
	aE = eO
	goto ae
z:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(cl))) = eN
	aE = eN
	goto ae
ce:
	eJ = h + 4
	if uint32(ad) <= uint32(eJ) {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = eK + h
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(cm+2))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cm+1))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cm+3))))
	cn = hN<<16 | hO<<24 | hP<<8
	co = eJ + eK
	ae = 5
	goto ad
cd:
	eH = h + 2
	if uint32(ad) <= uint32(eH) {
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(h+eI+1))))
	cn = hM << 8
	co = eH + eI
	ae = 3
	goto ad
cf:
	d = -1
	goto a
b8:
	d = -1
	goto a
b9:
	d = -2
	goto a
t:
	if uint32(U) < uint32(cG+e+cF) {
		d = f
		goto a
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	e1 = ir + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(e1)
	if 999 < uint32(e1&65535) {
		goto cg
	}
	m.StepsLeft = b - 1
	e2 = Fn12729(m, l0, e, ar+E, g)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto b
	}
	it = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	iu = it - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(iu)
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if iv == 0 {
		d = e2
		goto a
	}
	cH = e2
	goto s
ch:
	cy = c + 124
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch cw - 13 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	}
	eX = e + 8
	if uint32(af) <= uint32(eX) {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = eY + e
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	if ih != 0 {
		goto p
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	if ii != 0 {
		goto p
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	if ij != 0 {
		goto p
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(C+4))))
	if ik != 0 {
		cD = 0
		cE = 0
		goto af
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(C+6))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(C+5))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(C+7))))
	cA = il<<16 | im<<24 | in<<8
	cB = eX + eY
	ag = 9
ag:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	cC = cA | io
	fn = base.I64_extend_i32_u(ag) + (base.I64_extend_i32_u(cC) + base.I64_extend_i32_u(e))
	if uint64(fn) <= uint64(base.I64_extend_i32_u(af)) {
		cD = ag
		cE = cC
		goto af
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(af-ip)) < uint64(fn) {
		goto A
	}
	cD = ag
	cE = cC
af:
	*(*int32)(unsafe.Add(a, uint32(cy))) = cE
	aG = cD
ah:
	if aG == 0 {
		d = f
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cF = iq
	cG = aG
	goto t
az:
	if cw != 12 {
		goto ch
	}
	eR = e + 1
	if uint32(i) <= uint32(eR) {
		d = f
		goto a
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(eR+k))))
	cx = ia
	aF = 2
	goto aA
p:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(cy))) = e0
	aG = e0
	goto ah
A:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(cy))) = eZ
	aG = eZ
	goto ah
cj:
	eV = e + 4
	if uint32(af) <= uint32(eV) {
		goto A
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = eW + e
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cz+2))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(cz+1))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(cz+3))))
	cA = id<<16 | ie<<24 | ig<<8
	cB = eV + eW
	ag = 5
	goto ag
ci:
	eT = e + 2
	if uint32(af) <= uint32(eT) {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(e+eU+1))))
	cA = ic << 8
	cB = eT + eU
	ag = 3
	goto ag
cg:
	d = -4
	goto a
}
func Fn12744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, k, l, e, n, o, p, q, r, f, g, s, t, u int32
	var v, w, x, y, h int32
	var c int64
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if j == d {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+39)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = q
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	f = r + e
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(n == 46) + 11119448
	if uint32(f&65535) <= 999 {
		goto b
	}
	h = -4
c:
	m.StepsLeft = b
	return h
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	m.StepsLeft = b
	return 0
b:
	g = 0
	m.StepsLeft = b - 1
	s = Fn12729(m, l1, g, l2, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
		v = u - 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(v)
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
		y = w | x
		*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(y)
		h = s
		goto c
	}
	m.StepsLeft = b
	return 0
}
func Fn13098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, eh, A, ei, bO, ej, W, bP, k, h, X, Y, Z, u, c, bQ int32
	var l, v, H, aa, I, J, au, ab, ac, ad, ae, av, ek, bR, d, bS int32
	var bT, el, em, en, eo, K, bU, bV, n, bW, ep, bX, bY, bZ, eq, b0 int32
	var er, b1, b2, es, b3, et, af, aw, b4, b5, L, b6, eu, b7, b8, ev int32
	var a3, b9, ew, ca, cb, cc, ex, a4, ey, cd, ez, eA, eB, ce, a5, cf int32
	var eC, eD, eE, a6, a7, a8, cg, eF, ch, eG, eH, eI, eJ, ci, eK, ax int32
	var a9, eL, ba, eM, w, B, cj, ag, C, ay, ck, eN, cl, az, eO, eP int32
	var eQ, eR, cm, eS, eT, eU, cn, co, eV, eW, eX, cp, cq, eY, eZ, cr int32
	var cs, e0, bb, e1, ah, aA, ct, cu, aB, e2, e3, e4, e5, cv, e6, e7 int32
	var e8, cw, cx, e9, fa, fb, cy, cz, cA, bc, cB, cC, cD, fc, i, aC int32
	var cE, bd, N, fd, aD, fe, cF, cG, ff, be, bf, j, bg, aE, aF, aG int32
	var f, aH, bh, aI, ai, bi, bj, fg, cH, cI, bk, cJ, fh, bl, cK, cL int32
	var fi, fj, aj, ak, fk, cM, cN, fl, cO, D, fm, fn, aJ, cP, fo, fp int32
	var o, E, O, al, aK, cQ, cR, p, cS, fq, fr, cT, cU, P, fs, ft int32
	var fu, fv, cV, aL, fw, cW, cX, bm, aM, fx, cY, bn, fy, fz, fA, cZ int32
	var fB, c0, fC, fD, fE, c1, fF, fG, fH, bo, bp, bq, c2, fI, fJ, c3 int32
	var fK, fL, c4, c5, br, bs, c6, c7, aN, aO, aP, fM, fN, fO, fP, fQ int32
	var c8, x, c9, bt, bu, da, db, dc, aQ, aR, aS, dd, de, df, dg, dh int32
	var q, bv, bw, di, bx, dj, dk, dl, by, dm, dn, do, dp, bz, Q, dq int32
	var fR, dr, fS, ds, bA, dt, fT, du, fU, fV, fW, fX, dv, dw, dx, dy int32
	var dz, dA, am, dB, aT, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, R, r, S, dO, dP, y, z int32
	var aU, bB, dQ, bC, bD, an, s, t, bE, F, ao, bF, fY, ap, e, aV int64
	var dR, dS, g, dT, bG, fZ, dU, dV, aW, dW, f0, f1, f2, aX, f3, f4 int64
	var dX, f5, aY, aq, f6, dY, dZ, d0, d1, bH, bI, d2, d3, d4, d5, f7 int64
	var d6, ar, aZ, d7, d8, bJ, d9, as, ea, eb, a0, ec, ed, a1, bK, ee int64
	var at, bL, ef, a2, G, T, U, bM, eg, bN int64
	_, _ = fA, fV
	V = 0
	aU = 0
	eh = m.G0
	A = eh - 112
	m.G0 = A
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aU
	if l4 == V {
		goto q
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+120)))
	if ej&64 == 0 {
		goto q
	}
	y = V
	z = A
d:
	m.G0 = z + 112
	m.StepsLeft = b
	return base.I32_extend8_s(y)
q:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 63 < uint32(W) {
		y = V
		z = A
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(A)+8))
	dQ = -1
	bC = base.I64_extend_i32_u(W)
	bD = dQ<<(uint(bC)%64) ^ dQ
	if uint64(bD) <= uint64(bB) {
		R = V
		r = A
		S = W
		G = bB
		T = bC
		U = bD
		goto g
	}
	if l3&2051 != 0 {
		goto E
	}
	bP = 386
F:
	k = l0
	h = l1
	X = l2
	Y = l3
	Z = l5
	u = l6
	c = A
	bQ = V
	l = W
	v = base.B2i32(W == 0)
	H = l1 + 8
	aa = bO
	I = bP
	J = l0 + 80
	au = l0 + 496
	ab = l3 & 64
	ac = l3 & 128
	ad = l3 & 192
	ae = l3 & 2048
	av = l0 + 508
	an = bB
	s = bC
	t = aU
	bE = aU
	F = bD
	ao = base.I64_extend_i32_u(l4)
	bF = aU
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(t == 0) == 0 {
		goto H
	}
	ap = bE
I:
	if uint64(t) < uint64(ao) {
		goto J
	}
	d = Z
K:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bS&1024 != 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	K = *(*int32)(unsafe.Add(a, uint32(en+eo*48)+24))
	if l != 0 {
		goto M
	}
	ax = bS
	bG = an
N:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bG
	if ax&4096 != 0 {
		aS = k
		dd = h
		de = X
		df = Y
		dg = Z
		dh = u
		q = c
		bv = d
		bw = l
		di = v
		bx = H
		dj = aa
		dk = I
		dl = J
		by = au
		dm = ab
		dn = ac
		do = ad
		dp = ae
		bz = av
		bH = bG
		bI = s
		d2 = t
		d3 = ap
		d4 = F
		d5 = ao
		goto r
	}
	if ax&256 != 0 {
		goto O
	}
	bd = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if N == bd {
		y = bd
		z = c
		goto d
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(N)+55)))
	if fd&4 != 0 {
		y = bd
		z = c
		goto d
	}
	aD = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(N)+54)))
	cF = base.B2i32(ax&32768 == aD) & base.B2i32(fe != aD)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(N)+52)))
	if cG == aD {
		aQ = cF
		aR = aD
		goto m
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(N)+50)))
	bf = cF
	j = N
	bg = cG
	aE = ff
s:
	aF = 0
	f5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aG = bf
	f = aF
	aH = aF
	bh = 4
	aI = aF
	ai = aF
	aY = f5
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if uint32(bj) <= uint32(f) {
		goto Q
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+46)))
	if uint32(f) < uint32(fg) {
		aj = v
		ak = bi
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+f<<2)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+12)))
	if I&bk != 0 {
		goto R
	}
	if bk&1 == 0 {
		goto S
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cI)))
	bl = cH + bh
	cK = bj
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = cK - 1
	if cL == f {
		goto U
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bl)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if fj != fh {
		bl = bl + 4
		cK = cL
		goto T
	}
	aj = 1
	ak = 0
i:
	if j != 0 {
		goto V
	}
	cP = 0
	o = -1
	E = cP
	O = base.B2i32(aG&255 != cP)
j:
	if aj != 0 {
		goto h
	}
	al = ak
	aq = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&1 != 0 {
		x = al
		goto e
	}
	aK = base.I32_wrap_i64(aq) << 4
	cQ = H + aK
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR == 0 {
		x = al
		goto e
	}
	p = cR
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cS&532480 == 0 {
		goto t
	}
	if cS&524288 != 0 {
		goto Y
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if fr != 114 {
		goto t
	}
	cT = p + 12
Z:
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU != 0 {
		p = cU
		goto X
	}
	x = al
e:
	if x&255 == 0 {
		goto h
	}
	dZ = aq + 1
	if uint64(dZ) < uint64(s) {
		al = 1
		aq = dZ
		goto W
	}
h:
	if uint32(aE) <= uint32(f) {
		goto aa
	}
	c9 = 0
ab:
	aQ = c9
	aR = aH
m:
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if (aQ|aR)&255 != 0 {
		aS = k
		dd = h
		de = X
		df = Y
		dg = Z
		dh = u
		q = c
		bv = d
		bw = l
		di = v
		bx = H
		dj = aa
		dk = I
		dl = J
		by = au
		dm = ab
		dn = ac
		do = ad
		dp = ae
		bz = av
		bH = d1
		bI = s
		d2 = t
		d3 = ap
		d4 = F
		d5 = ao
		goto r
	}
	R = 1
	r = c
	S = l
	G = d1
	T = s
	U = F
g:
	if G != U {
		goto ac
	}
	dO = r
	dP = S
ad:
	y = dP
	z = dO
	goto d
ac:
	if R == 0 {
		goto ae
	}
	bM = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM < 2 {
		goto ag
	}
	eg = -1
	bN = bM - 1
	if eg<<(uint(bN)%64)|G != eg {
		bM = bN
		goto af
	}
	y = base.I32_wrap_i64(bN)
	z = r
	goto d
E:
	bP = 387
	goto F
ah:
	R = dN
	r = am
	S = aT
	G = a2
	T = a1
	U = at
	goto g
H:
	fY = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	ap = fY | bE
	goto I
u:
	dN = 0
	a2 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if uint64(at) <= uint64(a2) {
		R = dN
		r = am
		S = aT
		G = a2
		T = a1
		U = at
		goto g
	}
	if uint64(bK) < uint64(bL) {
		k = dv
		h = dw
		X = dx
		Y = dy
		Z = dz
		u = dA
		c = am
		bQ = dB
		l = aT
		v = dC
		H = dD
		aa = dE
		I = dF
		J = dG
		au = dH
		ab = dI
		ac = dJ
		ad = dK
		ae = dL
		av = dM
		an = a2
		s = a1
		t = bK + 1
		bE = ee
		F = at
		ao = bL
		bF = ef
		goto G
	}
	goto ah
J:
	ek = *(*int32)(unsafe.Add(a, uint32(X)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(ek+base.I32_wrap_i64(t)<<2)))
	if ae != 0 {
		dv = k
		dw = h
		dx = X
		dy = Y
		dz = Z
		dA = u
		am = c
		dB = bR
		aT = l
		dC = v
		dD = H
		dE = aa
		dF = I
		dG = J
		dH = au
		dI = ab
		dJ = ac
		dK = ad
		dL = ae
		dM = av
		a1 = s
		bK = t
		ee = ap
		at = F
		bL = ao
		ef = bF
		goto u
	}
	d = bR
	goto K
L:
	bT = 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if el == 0 {
		R = bT
		r = c
		S = l
		G = an
		T = s
		U = F
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if em != h {
		R = bT
		r = c
		S = l
		G = an
		T = s
		U = F
		goto g
	}
	dO = c
	dP = l
	goto ad
M:
	e = an
	aV = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int64(1) << (uint(aV) % 64)
	if e&dR != 0 {
		g = e
		goto a
	}
	bU = H + base.I32_wrap_i64(aV)<<4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 0 {
		g = e
		goto a
	}
	n = bV
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bW&532480 != 0 {
		goto ak
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	b0 = eq
al:
	switch b0&255 - 168 {
	case 0, 2:
		goto am
	default:
		g = e
	}
a:
	dT = aV + 1
	if dT != s {
		e = g
		aV = dT
		goto ai
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ax = eK
	bG = g
	goto N
ak:
	if bW&524288 != 0 {
		goto an
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bX != 114 {
		b0 = bX
		goto al
	}
	bY = n + 12
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 0 {
		n = bZ
		goto aj
	}
	g = e
	goto a
an:
	ep = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bY = ep + 8
	goto ao
am:
	er = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if er != K {
		g = e
		goto a
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+32)))
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b2
	es = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(es)
	if b1 == 65534 {
		g = e
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(b1)
	m.StepsLeft = b - 1
	b3 = Fn13069(m, c+16)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	if b3 == 0 {
		g = e
		goto a
	}
	af = b3
	aw = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int64)(unsafe.Add(a, uint32(af)+32))
	if dS&(ap^-1) == 0 {
		goto aq
	}
	L = aw
ar:
	m.StepsLeft = b - 1
	b6 = Fn13069(m, c+16)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto b
	}
	if b6 != 0 {
		af = b6
		aw = L
		goto ap
	}
	if L == 0 {
		g = e
		goto a
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+12)))
	if b7 != 1 {
		goto v
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	if b8 == 0 {
		g = e
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a3 = ev
	b9 = b8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	if L == ew {
		goto v
	}
	ca = b9 - 1
	if ca != 0 {
		a3 = a3 + 4
		b9 = ca
		goto as
	}
	g = e
	goto a
b:
	m.StepsLeft = b
	return 0
w:
	if cc&130 == 0 {
		goto k
	}
	ex = int32(*(*int16)(unsafe.Add(a, uint32(n)+32)))
	if ex < 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	ey = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.StepsLeft = b - 1
	cd = Fn12452(m, a4, ey)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto b
	}
	if cd == 0 {
		goto at
	}
	ce = cd
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.StepsLeft = b - 1
	cf = Fn12451(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	if cf == 0 {
		g = e
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cf)))
	eE = *(*int32)(unsafe.Add(a, uint32(ce)))
	a6 = eD
	a7 = eE
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a8 == cg {
		goto aw
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[37]))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[37]))))
	if eI != eJ {
		g = e
		goto a
	}
ax:
	ci = 1
	a6 = a6 + ci
	a7 = a7 + ci
	goto av
aq:
	if dS == 0 {
		goto ay
	}
az:
	if aw != 0 {
		goto aA
	}
	b5 = af
aB:
	L = b5
	goto ar
ay:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(af)+12)))
	if b4&130 != 0 {
		cb = af
		cc = b4
		goto w
	}
	goto az
aA:
	b5 = aw
	goto aB
v:
	cb = L
	cc = b7
	goto w
k:
	g = e | dR
	goto a
at:
	eA = *(*int32)(unsafe.Add(a, uint32(a4)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	ce = eB
	goto au
aw:
	if a8 != 0 {
		goto ax
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	m.StepsLeft = b - 1
	ch = Fn12935(m, eF)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m.StepsLeft = b - 1
	eH = Fn12935(m, eG)
	a = m.M
	b = m.StepsLeft
	if eH != ch {
		g = e
		goto a
	}
	goto k
r:
	f7 = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	d6 = f7 | bF
	if bw != 0 {
		goto aC
	}
	ed = bH
aD:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ed
	dv = aS
	dw = dd
	dx = de
	dy = df
	dz = dg
	dA = dh
	am = q
	dB = bv
	aT = bw
	dC = di
	dD = bx
	dE = dj
	dF = dk
	dG = dl
	dH = by
	dI = dm
	dJ = dn
	dK = do
	dL = dp
	dM = bz
	a1 = bI
	bK = d2
	ee = d3
	at = d4
	bL = d5
	ef = d6
	goto u
x:
	be = 1
	bf = be
	j = a9
	bg = be
	aE = be
	goto s
O:
	a9 = 0
	eL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if eL == a9 {
		goto x
	}
	ba = 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+123)))
	if eM&16 != 0 {
		bf = ba
		j = a9
		bg = ba
		aE = ba
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	B = 0
	cj = 8
	ag = c + cj
	fZ = *(*int64)(unsafe.Add(a, uint32(ag)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ay = h - cj
	dU = -1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = ay + 16
	dV = 1
	aW = dU + dV
	dW = dV << (uint(aW) % 64)
	if dW&fZ != 0 {
		ay = ck
		dU = aW
		goto aE
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)))
	if eN <= 0 {
		i = B
		goto c
	}
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	if f0 <= aW {
		i = B
		goto c
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(C)+20)))
	if cl == 0 {
		i = B
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(ck)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	switch eO - 168 {
	case 0, 2:
		goto aF
	default:
		i = B
	}
c:
	aC = i
n:
	if aC == 0 {
		goto x
	}
	cE = 0
	aQ = cE
	aR = cE
	goto m
f:
	aC = 1
	goto n
aF:
	eP = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if eP != K {
		i = B
		goto c
	}
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(az)+32)))
	if eQ != cl-1 {
		i = B
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	cm = Fn12452(m, w, az)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if cm == 0 {
		goto aG
	}
	cn = cm
aH:
	m.StepsLeft = b - 1
	co = Fn12452(m, w, eR)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto b
	}
	if co != 0 {
		goto aI
	}
	eW = *(*int32)(unsafe.Add(a, uint32(w)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	cp = eX
aJ:
	if cp != cn {
		i = B
		goto c
	}
	cq = Y & 64
	if cq != 0 {
		bb = 0
		goto y
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay+24))))
	cr = eY ^ eZ
	if cr&2 != 0 {
		aC = 0
		goto n
	}
	cs = 0
	if cr&1 == cs {
		bb = cs
		goto y
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if e0&2 != 0 {
		aC = 0
		goto n
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(u))) = f1 | int64(1)<<(uint(base.I64_extend_i32_u(base.I32_wrap_i64(t)))%64)
	bb = 1
y:
	f2 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = f2 | dW
	e1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if e1 < 2 {
		goto f
	}
	ah = C + 24
	aA = ay + 40
	ct = 1
	aX = aW + 1
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	if f3 <= aX {
		goto f
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ah+12))))
	if cu == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA-8)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	switch e2 - 168 {
	case 0, 2:
		goto aL
	default:
		i = 1
		goto c
	}
aG:
	eT = *(*int32)(unsafe.Add(a, uint32(w)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	cn = eU
	goto aH
aI:
	cp = co
	goto aJ
aM:
	i = cC
	goto c
aL:
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if K != e3 {
		goto f
	}
	e4 = int32(*(*int16)(unsafe.Add(a, uint32(aB)+32)))
	if e4 != cu-1 {
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	cv = Fn12452(m, w, aB)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto b
	}
	if cv == 0 {
		goto aN
	}
	cw = cv
aO:
	m.StepsLeft = b - 1
	cx = Fn12452(m, w, e5)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
	if cx != 0 {
		goto aP
	}
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	cy = fb
aQ:
	if cy != cw {
		goto f
	}
	if cq == 0 {
		goto aR
	}
aS:
	f4 = *(*int64)(unsafe.Add(a, uint32(ag)))
	dX = 1
	*(*int64)(unsafe.Add(a, uint32(ag))) = f4 | dX<<(uint(aX)%64)
	cB = 16
	cC = 1
	cD = ct + cC
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if cD < fc {
		ah = ah + cB
		aA = aA + cB
		ct = cD
		aX = aX + dX
		goto aK
	}
	goto aM
aN:
	e7 = *(*int32)(unsafe.Add(a, uint32(w)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	cw = e8
	goto aO
aP:
	cy = cx
	goto aQ
aR:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+8))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if (cz^cA)&2 != 0 {
		goto f
	}
	bc = 1
	if cA&bc != cz&bc^bb {
		i = bc
		goto c
	}
	goto aS
aT:
	aQ = bt
	aR = bu
	goto m
z:
	dc = f + 1
	if dc != bg {
		aG = bt
		f = dc
		aH = bu
		bh = bh + 4
		aI = da
		ai = db
		aY = d0
		goto P
	}
	goto aT
Q:
	aj = v
	ak = bi
	goto i
R:
	if bk&384 != 0 {
		goto aU
	}
	cJ = aG
aV:
	bt = cJ
	bu = aH
	da = aI
	db = ai
	d0 = aY
	goto z
aU:
	cJ = 0
	goto aV
S:
	aj = v
	ak = bi
	goto i
U:
	aj = v
	ak = 1
	goto i
aW:
	if 0 <= D {
		goto aX
	}
	o = D
	E = aJ
	O = base.B2i32(D != -2)
	goto j
V:
	fk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(fk+f<<1))))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+32)))
	if cM == fl {
		goto aY
	}
	cO = cM
aZ:
	D = base.I32_extend16_s(cO)
	fm = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm+f))))
	aJ = fn & 1
	if aG&255 != 0 {
		goto aW
	}
	o = D
	E = aJ
	O = 0
	goto j
aY:
	cO = -1
	goto aZ
aX:
	if uint32(f) < uint32(bj) {
		o = D
		E = aJ
		O = 1
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo+D*12)+4)))
	o = D
	E = aJ
	O = base.B2i32(fp&15 != 0)
	goto j
a0:
	if ad != 0 {
		goto a1
	}
	P = 0
a2:
	if -1 <= o {
		goto a3
	}
	fv = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(fv+f<<4)+8))
	aL = p
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+5)))
	if fw&32 == 0 {
		cX = aL
		goto a5
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if cW != 0 {
		aL = cW
		goto a4
	}
	cX = 0
a5:
	bm = 0
	if cV == bm {
		bn = bm
		goto A
	}
	aM = cV
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+5)))
	if fx&32 == 0 {
		goto a7
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if cY != 0 {
		aM = cY
		goto a6
	}
	bn = bm
A:
	m.StepsLeft = b - 1
	fy = Fn13015(m, 0, cX, bn, K)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
	if fy != 0 {
		x = P
		goto e
	}
a8:
	fA = base.B2i32(o == -1)
	if o == -1 {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	fB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.StepsLeft = b - 1
	c0 = Fn12452(m, cZ, fB)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto b
	}
	if c0 == 0 {
		goto a9
	}
	c1 = c0
ba:
	fF = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+f<<2)))
	fH = *(*int32)(unsafe.Add(a, uint32(c1)))
	bo = fG
	bp = fH
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if bq == c2 {
		goto bc
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[37]))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[37]))))
	if fI != fJ {
		x = P
		goto e
	}
bd:
	c3 = 1
	bo = bo + c3
	bp = bp + c3
	goto bb
t:
	goto a0
Y:
	fq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cT = fq + 8
	goto Z
a1:
	P = al
	goto a2
a3:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch fs - 168 {
	case 0, 2:
	default:
		x = P
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ft != K {
		x = P
		goto e
	}
	fu = int32(*(*int16)(unsafe.Add(a, uint32(p)+32)))
	if o != fu {
		x = P
		goto e
	}
	goto a8
a7:
	bn = aM
	goto A
B:
	if ac != 0 {
		goto be
	}
bf:
	if ab != 0 {
		goto bg
	}
	if aI != 0 {
		goto bh
	}
	br = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+aK)+16)))
	c6 = bs & br
	c7 = c6 ^ E
	if c6 == E {
		aN = bs
		aO = br
		aP = c7
		goto o
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(u))) = f6 | int64(1)<<(uint(t)%64)
	aN = bs
	aO = br
	aP = c7
o:
	if aN&2 != 0 {
		goto bi
	}
bj:
	dY = aY | int64(1)<<(uint(aq)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dY
	if o == -1 {
		goto bk
	}
	c8 = aH
bl:
	bt = O
	bu = c8
	da = aO
	db = aP
	d0 = dY
	goto z
a9:
	fD = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	c1 = fE
	goto ba
bc:
	if bq != 0 {
		goto bd
	}
	goto B
be:
	fK = f + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(fK)
	goto bf
bg:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(h+aK)+16)))
	aN = fL
	aO = aI
	aP = ai
	goto o
bh:
	c4 = 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aK)+16)))
	if (E^ai)&255 == c5&c4 {
		aN = c5
		aO = c4
		aP = ai
		goto o
	}
	goto h
bi:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if f != fM {
		goto h
	}
	if uint32(f) < uint32(aE) {
		goto C
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+28)))
	if fO&128 == 0 {
		goto C
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+55)))
	if fP&3 == 2 {
		goto h
	}
C:
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = fQ | 524288
	goto bj
bk:
	c8 = 1
	goto bl
aa:
	c9 = O
	goto ab
aC:
	ar = bH
	aZ = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int64(1) << (uint(aZ) % 64)
	if ar&d7 != 0 {
		a0 = ar
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(aZ)<<4)))
	if Q == 0 {
		as = 0
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dq&32|base.B2i32(fR != 168) == 0 {
		goto bn
	}
	if dq&8454144 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	d9 = Fn13099(m, by, Q)
	a = m.M
	b = m.StepsLeft
	if d9 != 0 {
		as = d9
		goto l
	}
p:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 7825
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 7826
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	fU = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+36)) = uint16(fU)
	m.StepsLeft = b - 1
	fV = Fn12414(m, q+16, Q)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto b
	}
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(q)+36)))
	if fX == 0 {
		a0 = ar
		goto D
	}
	as = 0
l:
	ea = 0
	if as&(d6^-1) == ea {
		goto bo
	}
	eb = ea
bp:
	a0 = ar | eb
D:
	ec = aZ + 1
	if ec != bI {
		ar = a0
		aZ = ec
		goto bm
	}
	ed = a0
	goto aD
bn:
	d8 = 1
	dr = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)+504))
	if dr == fS {
		as = d8
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aS)+500))
	if ds < 2 {
		goto p
	}
	bA = bz
	dt = ds - 1
	bJ = d8
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dr == fT {
		as = int64(1) << (uint(bJ) % 64)
		goto l
	}
	du = dt - 1
	if du != 0 {
		bA = bA + 4
		dt = du
		bJ = bJ + 1
		goto bq
	}
	goto p
bo:
	eb = d7
	goto bp
ae:
	y = 255
	z = r
	goto d
ag:
	y = 0
	z = r
	goto d
}
func Fn13099(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, y, D, a0, q, d, ab, E, a1, F, a2, ac, ad, G, a3 int64
	var h, ae, c, H, af, ag, I, a4, i, ah, J, ai, aj, K, a5, j int64
	var ak, L, N, a6, k, O int64
	var a7, al, a8, am, P, an, a9, ao, r, ap, ba, aq, bb, ar, Q, as int32
	var bc, at, s, au, bd, av, be, aw, R, ax, bf, ay, az, bg, z, aA int32
	var S, l, t, aB, bh, aC, bi, aD, T, aE, bj, aF, bk, e, aG, bl int32
	var bm, U, A, aH, V, n, u, aI, bn, aJ, bo, aK, W, aL, bp, aM int32
	var bq, f, aN, br, v, B, aO, X, o, w, aP, bs, aQ, bt, aR, Y int32
	var aS, bu, aT, bv, g, aU, bw, Z, x, aV, bx, aW, by, aX, aa, aY int32
	var bz, aZ int32
	p = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a7 != 179 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al == a8 {
		y = 1
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am < 2 {
		goto g
	}
	P = l0 + 12
	an = am - 1
	C = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if al == a9 {
		y = int64(1) << (uint(C) % 64)
		goto h
	}
	ao = an - 1
	if ao != 0 {
		P = P + 4
		an = ao
		C = C + 1
		goto m
	}
g:
	y = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto n
	}
	d = y
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az&4096 != 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		c = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if aA <= 0 {
		c = d
		goto a
	}
	S = 0
	l = aA
	ac = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(z+8+S<<4)))
	if t == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aB&32|base.B2i32(bh != 168) == 0 {
		goto t
	}
	if aB&8454144 != 0 {
		e = l
		h = 0
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn13099(m, l0, t)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	e = bk
	h = a3
b:
	ae = h | ac
	aG = S + 1
	if aG < e {
		S = aG
		l = e
		ac = ae
		goto r
	}
	c = d | ae
a:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bl - 169 {
	case 0, 3:
		goto u
	default:
		O = c
	}
i:
	m.StepsLeft = b
	return O
n:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap&32|base.B2i32(ba != 168) == 0 {
		goto v
	}
	if ap&8454144 != 0 {
		q = p
		goto f
	}
	m.StepsLeft = b - 1
	a0 = Fn13099(m, l0, r)
	a = m.M
	b = m.StepsLeft
	q = a0
f:
	d = y | q
	goto o
v:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == bb {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar < 2 {
		q = p
		goto f
	}
	Q = l0 + 12
	as = ar - 1
	D = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq == bc {
		goto y
	}
	at = as - 1
	if at != 0 {
		Q = Q + 4
		as = at
		D = D + 1
		goto x
	}
	q = p
	goto f
w:
	q = 1
	goto f
y:
	q = int64(1) << (uint(D) % 64)
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au&32|base.B2i32(bd != 168) == 0 {
		goto z
	}
	if au&8454144 != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn13099(m, l0, s)
	a = m.M
	b = m.StepsLeft
	F = a1
j:
	c = d | F
	goto a
z:
	av = *(*int32)(unsafe.Add(a, uint32(s)+28))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == be {
		goto A
	}
	ab = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw < 2 {
		F = ab
		goto j
	}
	R = l0 + 12
	ax = aw - 1
	E = 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if av == bf {
		goto C
	}
	ay = ax - 1
	if ay != 0 {
		R = R + 4
		ax = ay
		E = E + 1
		goto B
	}
	F = ab
	goto j
A:
	c = d | 1
	goto a
C:
	c = int64(1)<<(uint(E)%64) | d
	goto a
q:
	if az&64 != 0 {
		goto D
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	a2 = Fn13113(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	c = a2 | d
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto E
s:
	e = l
	h = 0
	goto b
t:
	ad = 1
	aC = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == bi {
		e = l
		h = ad
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD < 2 {
		goto F
	}
	T = l0 + 12
	aE = aD - 1
	G = ad
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if aC == bj {
		goto H
	}
	aF = aE - 1
	if aF != 0 {
		T = T + 4
		aE = aF
		G = G + 1
		goto G
	}
	e = l
	h = 0
	goto b
F:
	e = l
	h = 0
	goto b
H:
	e = l
	h = int64(1) << (uint(G) % 64)
	goto b
u:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bm&1 == 0 {
		O = c
		goto i
	}
	H = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if A == 0 {
		v = U
		J = p
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if aH <= 0 {
		v = U
		J = p
		goto k
	}
	V = 0
	n = aH
	af = p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(A+8+V<<4)))
	if u == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aI&32|base.B2i32(bn != 168) == 0 {
		goto K
	}
	if aI&8454144 != 0 {
		f = n
		i = 0
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn13099(m, l0, u)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	f = bq
	i = a4
c:
	ah = i | af
	aN = V + 1
	if aN < f {
		V = aN
		n = f
		af = ah
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	v = br
	J = ah
k:
	B = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if B == 0 {
		Z = v
		L = H
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if aO <= 0 {
		Z = v
		L = H
		goto l
	}
	X = 0
	o = aO
	ai = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(B+8+X<<4)))
	if w == 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP&32|base.B2i32(bs != 168) == 0 {
		goto N
	}
	if aP&8454144 != 0 {
		g = o
		j = 0
		goto d
	}
	m.StepsLeft = b - 1
	a5 = Fn13099(m, l0, w)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	g = bv
	j = a5
d:
	ak = j | ai
	aU = X + 1
	if aU < g {
		X = aU
		o = g
		ai = ak
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Z = bw
	L = ak
l:
	x = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if x == 0 {
		k = 0
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aV&32|base.B2i32(bx != 168) == 0 {
		goto O
	}
	if aV&8454144 != 0 {
		k = 0
		goto e
	}
	m.StepsLeft = b - 1
	a6 = Fn13099(m, l0, x)
	a = m.M
	b = m.StepsLeft
	k = a6
e:
	O = k | (L | J) | c
	goto i
J:
	f = n
	i = 0
	goto c
K:
	ag = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ == bo {
		f = n
		i = ag
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK < 2 {
		goto P
	}
	W = l0 + 12
	aL = aK - 1
	I = ag
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == bp {
		goto R
	}
	aM = aL - 1
	if aM != 0 {
		W = W + 4
		aL = aM
		I = I + 1
		goto Q
	}
	f = n
	i = 0
	goto c
P:
	f = n
	i = 0
	goto c
R:
	f = n
	i = int64(1) << (uint(I) % 64)
	goto c
M:
	g = o
	j = 0
	goto d
N:
	aj = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bt {
		g = o
		j = aj
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		goto S
	}
	Y = l0 + 12
	aS = aR - 1
	K = aj
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aQ == bu {
		goto U
	}
	aT = aS - 1
	if aT != 0 {
		Y = Y + 4
		aS = aT
		K = K + 1
		goto T
	}
	g = o
	j = 0
	goto d
S:
	g = o
	j = 0
	goto d
U:
	g = o
	j = int64(1) << (uint(K) % 64)
	goto d
O:
	aW = *(*int32)(unsafe.Add(a, uint32(x)+28))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == by {
		k = 1
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		k = 0
		goto e
	}
	aa = l0 + 12
	aY = aX - 1
	N = 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aW == bz {
		k = int64(1) << (uint(N) % 64)
		goto e
	}
	aZ = aY - 1
	if aZ != 0 {
		aa = aa + 4
		aY = aZ
		N = N + 1
		goto V
	}
	k = 0
	goto e
}
func Fn13104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bf, cO, cP, cQ, cR, K, cS, au, bg, cT, cU, cV, ab, bh, cW int32
	var r, d, cX, bi, cY, cZ, L, g, c, c0, av, bj, bk, c1, bl, bm int32
	var c2, c3, c4, bn, c5, c6, N, c7, bo, bp, aw, O, bq, c8, c9, br int32
	var da, bs, db, dc, P, dd, bt, bu, bv, ax, bw, bx, by, z, bz, bA int32
	var bB, de, df, ay, dg, dh, di, dj, dk, dl, az, bC, bD, bE, bF, aA int32
	var bG, bH, dm, dn, bI, bJ, ac, do, dp, dq, dr, bK, ds, dt, s, bL int32
	var h, du, dv, bM, t, dw, dx, dy, Q, aB, A, bN, bO, aC, bP, j int32
	var aD, l, R, dz, bQ, dA, bR, bS, dB, bT, aE, ad, dC, dD, dE, aF int32
	var dF, dG, dH, dI, aG, aH, aI, bU, ae, dJ, bV, bW, bX, aJ, dK, dL int32
	var dM, aK, dN, dO, dP, dQ, aL, aM, bY, dR, af, ag, ah, ai, bZ, B int32
	var i, b0, dS, dT, dU, dV, dW, dX, b1, dY, dZ, b2, d0, aN, b3, aO int32
	var aP, b4, b5, aQ, aj, d1, b6, d2, d3, d4, b7, aR, b8, aS, aT, b9 int32
	var ca, aU, ak, d5, cb, d6, d7, d8, cc, al, cd, ce, n, cf, u, aV int32
	var cg, aW, ch, d9, ci, cj, ea, eb, ec, ed, ee, aX, am, ef, aY, eg int32
	var eh, aZ, a0, ei, v, e, C, q, f, w, ej, a1, x, a2, ek, ck int32
	var el, em, en, D, a3, a4, eo, ep, cl, cm, cn, co, a5, eq, a6, er int32
	var es, S, et, eu, a7, cp, ev, an, cq, cr, cs, a8, ao, k, ct, y int32
	var ew, ex, ey, E, ap, ez, eA, eB, eC, T, cu, eD, a9, ba, aq, eE int32
	var eF, eG, eH, U, ar, as, bb, eI, eJ, eK, eL, V, cv, eM, eN, cw int32
	var bc, cx, cy, eO, cz, bd, eP, eQ, eR, eS, W, cA, o, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, F, G int32
	var H, I, p, J, at, fa, fb, fc, cB, cC, fd, fe, ff, cD, fg, fh int32
	var X, fi, cE, cF, be, Y, cG, fj, fk, cH, fl, cI, fm, fn, Z, fo int32
	var cJ, cK int32
	var cL, fp, fq, cM, cN, fr, fs int64
	_, _, _, _, _, _, _ = cT, ej, el, eJ, eQ, e4, e6
	aa = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	switch cO - 45 {
	case 0, 9:
		goto A
	default:
	case 6:
		goto B
	}
	cW = m.G0
	r = cW - 16
	m.G0 = r
	d = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if cX&4 != 0 {
		L = l4
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bi == 0 {
		L = l4
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+l3))))
	L = l4 ^ base.B2i32(cZ != 0)
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < l3 {
		goto C
	}
D:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	if ax <= l3 {
		ac = aa
		goto j
	}
	bw = ax - l3
	bx = bw & 3
	by = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(l3-ax) <= 4294967292 {
		goto E
	}
	bE = l3
	bF = aa
F:
	aA = by + bE<<2
	bG = bx
	bH = bF
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aA)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bI = bH + base.B2i32(dn == g)
	bJ = bG - 1
	if bJ != 0 {
		aA = aA + 4
		bG = bJ
		bH = bI
		goto G
	}
	ac = bI
j:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if do&16 != 0 {
		goto H
	}
I:
	bK = 0
	m.StepsLeft = b - 1
	ds = Fn13021(m, l0, g, 4, bK, bK, r+12)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	v = l1
	e = l2
	C = ds
	q = l5
	f = aa
	w = r
k:
	ej = base.B2i32(L == base.B2i32(C == 4))
	if L == base.B2i32(C == 4) {
		goto J
	}
	a1 = 31
K:
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ek <= a2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a2 + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = en + a2*20
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = x
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(a3)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(a3)
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a4 | 2048
	eo = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if eo == 0 {
		goto N
	}
O:
	cm = 0
	if a4&1048576|base.B2i32(l3 <= cm) == cm {
		goto P
	}
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+80))
	co = cn + ac
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = co
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(a6)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	cM = base.I64_extend_i32_u(co * 24)
	m.StepsLeft = b - 1
	S = Fn12249(m, es, cM+16)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if S != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 0
e:
	if f == 0 {
		F = v
		G = e
		H = q
		I = w
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(o)+364))
	if uint32(eT) <= uint32(f) {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(eU) <= uint32(f) {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(o)+360))
	if uint32(f) < uint32(eW) {
		goto m
	}
	eX = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = f
	F = v
	G = e
	H = q
	I = w
d:
	m.G0 = I + 16
	p = F
	J = G
	at = H
f:
	fa = *(*int32)(unsafe.Add(a, uint32(J)+88))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+42)))
	if fb&32 != 0 {
		goto T
	}
U:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(p)+10)))
	if cB&4 != 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if cC != 0 {
		goto V
	}
W:
	cN = *(*int64)(unsafe.Add(a, uint32(J)+96))
	fr = *(*int64)(unsafe.Add(a, uint32(p)+40))
	if cN&fr != 0 {
		goto b
	}
	ff = cB | 4
	*(*uint16)(unsafe.Add(a, uint32(p)+10)) = uint16(ff)
	cD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cD < 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+24))
	X = fh + cD*48
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(X)+14)))
	cE = fi - 1
	*(*uint8)(unsafe.Add(a, uint32(X)+14)) = uint8(cE)
	if cE&255 != 0 {
		goto b
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(X)+10)))
	if cF&4 != 0 {
		goto b
	}
	be = cF
	Y = X
	cG = X + 10
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cC != 0 {
		goto Y
	}
Z:
	fs = *(*int64)(unsafe.Add(a, uint32(Y)+40))
	if fs&cN != 0 {
		goto b
	}
	if be&1024 != 0 {
		goto aa
	}
	cH = 4
ab:
	fl = cH | be
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(fl)
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if cI < 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+24))
	Z = fn + cI*48
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+14)))
	cJ = fo - 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+14)) = uint8(cJ)
	if cJ&255 != 0 {
		goto b
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+10)))
	if cK&4 == 0 {
		be = cK
		Y = Z
		cG = Z + 10
		goto X
	}
b:
	m.StepsLeft = b
	return at
B:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+112))
	au = *(*int32)(unsafe.Add(a, uint32(K)+108))
	if cS <= au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K)+108)) = au + 1
	cV = *(*int32)(unsafe.Add(a, uint32(K)+104))
	ab = cV + au*20
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l5
	*(*int64)(unsafe.Add(a, uint32(ab))) = 76
	p = l1
	J = l2
	at = l5
	goto f
A:
	cP = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	m.StepsLeft = b - 1
	cQ = Fn12965(m, l0, cP, l5)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR == 0 {
		p = l1
		J = l2
		at = cQ
		goto f
	}
a:
	m.StepsLeft = b
	return 0
ac:
	bg = 0
	m.StepsLeft = b - 1
	cT = Fn12428(m, K, 76, bg, l5, bg)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	p = l1
	J = l2
	at = l5
	goto f
C:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	av = c0
	bj = l3
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if bk == 0 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c1 != g {
		goto n
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if bl&4 != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bm != 0 {
		goto ae
	}
af:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+96))
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if cL&fp != 0 {
		goto c
	}
	c4 = bl | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(c4)
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bn < 0 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+24))
	N = c6 + bn*48
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+14)))
	bo = c7 - 1
	*(*uint8)(unsafe.Add(a, uint32(N)+14)) = uint8(bo)
	if bo&255 != 0 {
		goto c
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(N)+10)))
	if bp&4 != 0 {
		goto c
	}
	aw = bp
	O = N
	bq = N + 10
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm != 0 {
		goto ah
	}
ai:
	fq = *(*int64)(unsafe.Add(a, uint32(O)+40))
	if fq&cL != 0 {
		goto c
	}
	if aw&1024 != 0 {
		goto aj
	}
	br = 4
ak:
	da = br | aw
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(da)
	bs = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if bs < 0 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	P = dc + bs*48
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(P)+14)))
	bt = dd - 1
	*(*uint8)(unsafe.Add(a, uint32(P)+14)) = uint8(bt)
	if bt&255 != 0 {
		goto c
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(P)+10)))
	if bu&4 == 0 {
		aw = bu
		O = P
		bq = P + 10
		goto ag
	}
c:
	F = l1
	G = l2
	H = l5
	I = r
	goto d
n:
	bv = bj - 1
	if bv != 0 {
		av = av + 4
		bj = bv
		goto ad
	}
	goto D
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+4)))
	if c3&1 == 0 {
		goto c
	}
	goto af
ah:
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+4)))
	if c9&1 == 0 {
		goto c
	}
	goto ai
aj:
	br = 512
	goto ak
E:
	z = by + l3<<2
	bz = l3
	bA = bw & -4
	bB = aa
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ay = 4
	dg = *(*int32)(unsafe.Add(a, uint32(z+ay)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(z+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(z+12)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	az = bB + base.B2i32(df == g) + base.B2i32(dh == g) + base.B2i32(dj == g) + base.B2i32(dl == g)
	bC = bz + ay
	bD = bA - ay
	if bD != 0 {
		z = z + 16
		bz = bC
		bA = bD
		bB = az
		goto al
	}
	if bx == 0 {
		ac = az
		goto j
	}
	bE = bC
	bF = az
	goto F
am:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = 0
	m.StepsLeft = b - 1
	h = Fn12854(m, s, g, bL, bL)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+83)))
	if dv != 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bM == 0 {
		goto o
	}
	t = bM
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if dw == t {
		goto ao
	}
	Q = 0
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	A = 0
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	if l3 < bN {
		goto aq
	}
	B = A
	i = A
	b0 = A
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if b0 < dS {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn12434(m, s, aB)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if Q != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b1 = dX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b1
	if B == 0 {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if dY != 1 {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b2 != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dZ
p:
	if i == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if aN == 0 {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b3 <= 0 {
		goto q
	}
	aO = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aN + aO<<4
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+20)))
	if b4 == 0 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b5 <= 0 {
		goto s
	}
	aQ = i + 20
	aj = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if b4 != d1 {
		goto aA
	}
	d2 = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(aP)+20)) = uint16(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj < d3 {
		goto r
	}
s:
	d4 = 0
	*(*uint16)(unsafe.Add(a, uint32(aP)+20)) = uint16(d4)
r:
	b7 = aO + 1
	if b7 != b3 {
		aO = b7
		goto ay
	}
q:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if aR == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b8 <= 0 {
		goto t
	}
	aS = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aR + aS<<4
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+20)))
	if b9 == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if ca <= 0 {
		goto v
	}
	aU = i + 20
	ak = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if b9 != d5 {
		goto aD
	}
	d6 = ak + 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+20)) = uint16(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak < d7 {
		goto u
	}
v:
	d8 = 0
	*(*uint16)(unsafe.Add(a, uint32(aT)+20)) = uint16(d8)
u:
	cc = aS + 1
	if cc != b8 {
		aS = cc
		goto aB
	}
t:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al <= 0 {
		goto g
	}
	cd = al & 7
	ce = 0
	if 8 <= uint32(al) {
		goto aE
	}
	cg = ce
aF:
	aW = i + cg<<4 + 20
	ch = cd
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = 0
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(d9)
	ci = ch - 1
	if ci != 0 {
		aW = aW + 16
		ch = ci
		goto aG
	}
g:
	cj = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if cj != 0 {
		t = cj
		goto an
	}
o:
	if 2 <= uint32(ac) {
		goto aH
	}
aI:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+83)))
	if eb != 0 {
		goto aJ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aX = ee << 2
	m.StepsLeft = b - 1
	am = Fn12249(m, s, base.I64_extend_i32_u(aX))
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aY = 0
	if base.B2i32(am == aY)|base.B2i32(aX == aY) == aY {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	eg = Fn13021(m, l0, h, 4, 0, am, r+12)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aZ = am
	a0 = eg
aM:
	if h == 0 {
		v = l1
		e = l2
		C = a0
		q = l5
		f = aZ
		w = r
		goto k
	}
	m.StepsLeft = b - 1
	Fn12230(m, s, h)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	v = l1
	e = l2
	C = a0
	q = l5
	f = aZ
	w = r
	goto k
H:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr != 1 {
		goto am
	}
	goto I
ao:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	Q = dy
	goto ap
aq:
	bO = 8
	aC = l3 << 2
	bP = l3
	j = A
	aD = bN
	l = A
	R = A
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(dz+aC)))
	dA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dA != g {
		af = j
		ag = aD
		ah = l
		ai = R
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	bS = bR - 1
	if R != bS {
		goto aO
	}
aP:
	bT = bS << 4
	aE = aB + bO + bT
	ad = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ad == 0 {
		af = j
		ag = aD
		ah = l
		ai = R
		goto w
	}
	if l == 0 {
		goto aQ
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aF < dF {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	dH = Fn12865(m, dG, l, ad)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aG = dH
aS:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = aH
	if aG == aH {
		bW = aH
		goto aT
	}
	ae = aG
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	bV = 4
	*(*uint16)(unsafe.Add(a, uint32(ae+dJ<<(uint(bV)%32)+bV))) = uint16(bR)
	bW = ae
aT:
	if Q != 0 {
		goto aV
	}
	bY = j
aW:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	af = bY
	ag = dR
	ah = bW
	ai = R + 1
w:
	bZ = bP + 1
	if bZ < ag&65535 {
		aC = aC + 4
		bP = bZ
		j = af
		aD = ag
		l = ah
		R = ai
		goto aN
	}
	B = af
	i = ah
	b0 = ai
	goto ar
aO:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dB & -33554433
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	aI = l + aF<<4
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(aI+20))) = bU
	*(*int64)(unsafe.Add(a, uint32(aI+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU
	ae = l
	goto aU
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	dD = Fn12796(m, dC, ad)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aG = dD
	goto aS
aV:
	bX = Q + bO + bT
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if j == 0 {
		goto aX
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dN <= aK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	aL = j + aK<<4
	*(*int32)(unsafe.Add(a, uint32(aL+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aL+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = aJ
	aM = j
x:
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = aM
	goto aW
aX:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	dL = Fn12796(m, dK, aJ)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aM = dL
	goto x
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	dP = Fn12865(m, dO, j, aJ)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aM = dP
	goto x
as:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dT & -33554433
	goto at
au:
	m.StepsLeft = b - 1
	Fn12434(m, s, Q)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(dW)+20)) = B
	goto av
aw:
	m.StepsLeft = b - 1
	Fn12230(m, s, b2)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto ax
aA:
	b6 = aj + 1
	if b5 != b6 {
		aQ = aQ + 16
		aj = b6
		goto az
	}
	goto s
aD:
	cb = ak + 1
	if ca != cb {
		aU = aU + 16
		ak = cb
		goto aC
	}
	goto v
aE:
	n = i
	cf = ce
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(n+132))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(n+116))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(n+100))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(n+84))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(n+68))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(n+52))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(n+36))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(n+20))) = uint16(u)
	aV = cf + 8
	if al&2147483640 != aV {
		n = n + 128
		cf = aV
		goto aZ
	}
	if cd == 0 {
		goto g
	}
	cg = aV
	goto aF
aH:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ea & -1048577
	goto aI
aJ:
	aZ = 0
	a0 = 5
	goto aM
aK:
	base.MemoryFill(m, am, int32(0), aX)
	goto aL
J:
	a1 = 35
	goto K
L:
	ck = 0
	m.StepsLeft = b - 1
	el = Fn12428(m, c, a1, x, ck, ck)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto M
N:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cl = ep - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cl
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a4 | 264192
	goto Q
R:
	eu = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	*(*int32)(unsafe.Add(a, uint32(S))) = eu
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = S
	a7 = S + 16
	if a5 == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a5-8)))
	if cp == 0 {
		goto y
	}
	base.MemoryCopy(m, a7, a5, cp)
y:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = a7
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = ev - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = an
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	if l3 < cq {
		goto a0
	}
a1:
	if l3 <= 0 {
		goto e
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+41)))
	if eO&4100 != 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eP <= bd {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd + 1
	eS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	W = eS + bd*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(W))) = 126
	goto e
a0:
	if L == base.B2i32(C == 4) {
		goto a3
	}
	cr = 38
a4:
	cs = 0
	a8 = l3 << 2
	ao = cs
	k = a7 + cn*24
	ct = cq
	y = cs
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+a8)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if g == ey {
		goto a6
	}
	cw = k
	bc = ct
	cx = y
a7:
	cy = ao + 1
	if l3+cy < bc&65535 {
		a8 = a8 + 4
		ao = cy
		k = cw
		ct = bc
		y = cx
		goto a5
	}
	goto a1
a3:
	cr = 39
	goto a4
a6:
	E = ao + q
	if base.B2i32(C != 1) == 0 {
		goto a8
	}
	if f == 0 {
		goto a9
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f+y<<2)))
	a9 = eD
	ba = y + 1
ba:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eE <= aq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aq + 1
	eH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	U = eH + aq*20
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(U))) = 95
	ar = aq
	as = ba
h:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if eI <= bb {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bb + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	V = eL + bb*20
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V))) = 51
bd:
	if ao == 0 {
		goto be
	}
	eM = 191
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(eM)
z:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	cw = k + 24
	bc = eN
	cx = as
	goto a7
a8:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(ez <= ap) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = ap + 1
		eC = *(*int32)(unsafe.Add(a, uint32(c)+104))
		T = eC + ap*20
		cu = 0
		*(*int32)(unsafe.Add(a, uint32(T)+16)) = cu
		*(*int32)(unsafe.Add(a, uint32(T)+12)) = cu
		*(*int32)(unsafe.Add(a, uint32(T)+8)) = E
		*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
		*(*int32)(unsafe.Add(a, uint32(T))) = 136
		ar = ap
		as = y
		goto h
	}
	m.StepsLeft = b - 1
	eA = Fn12428(m, c, 136, x, E, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ar = eA
	as = y
	goto h
a9:
	a9 = 0
	ba = y
	goto ba
bb:
	m.StepsLeft = b - 1
	eF = Fn12428(m, c, 95, x, a9, E)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ar = eF
	as = ba
	goto h
bc:
	m.StepsLeft = b - 1
	eJ = Fn12428(m, c, 51, E, an, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bd
be:
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if !(0 < l3) {
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q - l3
	goto z
a2:
	m.StepsLeft = b - 1
	eQ = Fn12428(m, c, 126, cz, 0, l3)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto e
l:
	e0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e0 != 0 {
		goto bf
	}
bg:
	e8 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[e8].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	F = v
	G = e
	H = q
	I = w
	goto d
m:
	eY = *(*int32)(unsafe.Add(a, uint32(o)+536))
	if eY == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn12229(m, o, f)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	F = v
	G = e
	H = q
	I = w
	goto d
S:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = eV
	*(*int32)(unsafe.Add(a, uint32(o)+352)) = f
	F = v
	G = e
	H = q
	I = w
	goto d
bf:
	e1 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = 57636660
	e5 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = e5 - e2
	e6 = 57636696
	e7 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = e7 - 1
	goto bg
T:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+13)))
	if fc&8 != 0 {
		goto b
	}
	goto U
V:
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+4)))
	if fe&1 == 0 {
		goto b
	}
	goto W
Y:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+4)))
	if fk&1 == 0 {
		goto b
	}
	goto Z
aa:
	cH = 512
	goto ab
}
func Fn13113(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, H, I, ap, Q, j, y, aq, bm, ar, bn, as, R, at, bo int32
	var au, bp, e, av, J, aw, S, k, z, ax, bq, ay, br, az, T, aA int32
	var bs, aB, bt, f, aC, K, aD, U, l, A, aE, bu, aF, bv, aG, V int32
	var aH, bw, aI, bx, g, aJ, B, aK, by, aL, bz, aM, W, aN, bA, aO int32
	var C, aP, bB, aQ, bC, aR, X, aS, bD, aT, bE, Y, w, aU, bF, bG int32
	var bH, c, D, aV, bI, aW, bJ, aX, Z, aY, bK, aZ, bL, n, a0, L int32
	var a1, aa, o, E, a2, bM, a3, bN, a4, ab, a5, bO, a6, bP, h, a7 int32
	var a8, bQ, a9 int32
	var N, ba, bb, ac, bR, p, bc, ad, x, bd, be, ae, bS, q, bf, af int64
	var bg, bh, ag, bT, r, bi, ah, ai, bU, s, aj, bV, t, ak, al, bW int64
	var am, O, an, bX, u, F, bj, bk, ao, bY, v, bl, G, P int64
	if l1 == 0 {
		goto m
	}
	i = l0 + 12
	d = l1
	N = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		ad = N
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap <= 0 {
		ad = N
		goto i
	}
	Q = 0
	j = ap
	ba = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(I+8+Q<<4)))
	if y == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aq&32|base.B2i32(bm != 168) == 0 {
		goto q
	}
	if aq&8454144 != 0 {
		e = j
		p = 0
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn13099(m, l0, y)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	e = bp
	p = bR
a:
	bc = p | ba
	av = Q + 1
	if av < e {
		Q = av
		j = e
		ba = bc
		goto o
	}
	ad = bc | N
i:
	x = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if J == 0 {
		af = x
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw <= 0 {
		af = x
		goto j
	}
	S = 0
	k = aw
	bd = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(J+8+S<<4)))
	if z == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax&32|base.B2i32(bq != 168) == 0 {
		goto t
	}
	if ax&8454144 != 0 {
		f = k
		q = 0
		goto b
	}
	m.StepsLeft = b - 1
	bS = Fn13099(m, l0, z)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	f = bt
	q = bS
b:
	bf = q | bd
	aC = S + 1
	if aC < f {
		S = aC
		k = f
		bd = bf
		goto r
	}
	af = bf
j:
	K = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if K == 0 {
		ah = x
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if aD <= 0 {
		ah = x
		goto k
	}
	U = 0
	l = aD
	bg = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(K+8+U<<4)))
	if A == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aE&32|base.B2i32(bu != 168) == 0 {
		goto w
	}
	if aE&8454144 != 0 {
		g = l
		r = 0
		goto c
	}
	m.StepsLeft = b - 1
	bT = Fn13099(m, l0, A)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	g = bx
	r = bT
c:
	bi = r | bg
	aJ = U + 1
	if aJ < g {
		U = aJ
		l = g
		bg = bi
		goto u
	}
	ah = bi
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		s = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aK&32|base.B2i32(by != 168) == 0 {
		goto x
	}
	if aK&8454144 != 0 {
		s = 0
		goto d
	}
	m.StepsLeft = b - 1
	bU = Fn13099(m, l0, B)
	a = m.M
	b = m.StepsLeft
	s = bU
d:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if C == 0 {
		t = 0
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aP&32|base.B2i32(bB != 168) == 0 {
		goto y
	}
	if aP&8454144 != 0 {
		t = 0
		goto e
	}
	m.StepsLeft = b - 1
	bV = Fn13099(m, l0, C)
	a = m.M
	b = m.StepsLeft
	t = bV
e:
	ak = t | (af | ad | ah | s)
	if H == 0 {
		P = ak
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if bE <= 0 {
		P = ak
		goto l
	}
	Y = 0
	al = ak
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = H + 8 + Y*48
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	if aU&4 != 0 {
		goto A
	}
	c = aU
	am = al
B:
	if c&2048 == 0 {
		goto C
	}
	a0 = c
	F = am
D:
	if a0&8 == 0 {
		G = F
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if L == 0 {
		G = F
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1 <= 0 {
		G = F
		goto h
	}
	aa = 0
	o = a1
	bj = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(L+8+aa<<4)))
	if E == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a2&32|base.B2i32(bM != 168) == 0 {
		goto G
	}
	if a2&8454144 != 0 {
		h = o
		v = 0
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn13099(m, l0, E)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	h = bP
	v = bY
f:
	bl = v | bj
	a7 = aa + 1
	if a7 < h {
		aa = a7
		o = h
		bj = bl
		goto E
	}
	G = bl | F
h:
	a8 = Y + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < bQ {
		Y = a8
		al = G
		goto z
	}
	P = G
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a9 != 0 {
		d = a9
		N = P
		goto n
	}
	m.StepsLeft = b
	return P
m:
	m.StepsLeft = b
	return 0
p:
	e = j
	p = 0
	goto a
q:
	bb = 1
	ar = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == bn {
		e = j
		p = bb
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 2 {
		goto H
	}
	R = i
	at = as - 1
	ac = bb
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar == bo {
		goto J
	}
	au = at - 1
	if au != 0 {
		R = R + 4
		at = au
		ac = ac + 1
		goto I
	}
	e = j
	p = 0
	goto a
H:
	e = j
	p = 0
	goto a
J:
	e = j
	p = int64(1) << (uint(ac) % 64)
	goto a
s:
	f = k
	q = 0
	goto b
t:
	be = 1
	ay = *(*int32)(unsafe.Add(a, uint32(z)+28))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay == br {
		f = k
		q = be
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az < 2 {
		goto K
	}
	T = i
	aA = az - 1
	ae = be
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay == bs {
		goto M
	}
	aB = aA - 1
	if aB != 0 {
		T = T + 4
		aA = aB
		ae = ae + 1
		goto L
	}
	f = k
	q = 0
	goto b
K:
	f = k
	q = 0
	goto b
M:
	f = k
	q = int64(1) << (uint(ae) % 64)
	goto b
v:
	g = l
	r = 0
	goto c
w:
	bh = 1
	aF = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == bv {
		g = l
		r = bh
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG < 2 {
		goto N
	}
	V = i
	aH = aG - 1
	ag = bh
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if aF == bw {
		goto P
	}
	aI = aH - 1
	if aI != 0 {
		V = V + 4
		aH = aI
		ag = ag + 1
		goto O
	}
	g = l
	r = 0
	goto c
N:
	g = l
	r = 0
	goto c
P:
	g = l
	r = int64(1) << (uint(ag) % 64)
	goto c
x:
	aL = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL == bz {
		s = 1
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM < 2 {
		s = 0
		goto d
	}
	W = i
	aN = aM - 1
	ai = 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if aL == bA {
		s = int64(1) << (uint(ai) % 64)
		goto d
	}
	aO = aN - 1
	if aO != 0 {
		W = W + 4
		aN = aO
		ai = ai + 1
		goto Q
	}
	s = 0
	goto d
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bC {
		t = 1
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		t = 0
		goto e
	}
	X = i
	aS = aR - 1
	aj = 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == bD {
		t = int64(1) << (uint(aj) % 64)
		goto e
	}
	aT = aS - 1
	if aT != 0 {
		X = X + 4
		aS = aT
		aj = aj + 1
		goto R
	}
	t = 0
	goto e
A:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = b - 1
	bW = Fn13113(m, l0, bG)
	a = m.M
	b = m.StepsLeft
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	c = bH
	am = bW | al
	goto B
C:
	O = 0
	D = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if D == 0 {
		n = c
		u = O
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aV&32|base.B2i32(bI != 168) == 0 {
		goto S
	}
	if aV&8454144 != 0 {
		n = c
		u = O
		goto g
	}
	m.StepsLeft = b - 1
	bX = Fn13099(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	n = bL
	u = bX
g:
	a0 = n
	F = u | am
	goto D
S:
	aW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == bJ {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		n = c
		u = O
		goto g
	}
	Z = i
	aY = aX - 1
	an = 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aW == bK {
		goto V
	}
	aZ = aY - 1
	if aZ != 0 {
		Z = Z + 4
		aY = aZ
		an = an + 1
		goto U
	}
	n = c
	u = O
	goto g
T:
	n = c
	u = 1
	goto g
V:
	n = c
	u = int64(1) << (uint(an) % 64)
	goto g
F:
	h = o
	v = 0
	goto f
G:
	bk = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == bN {
		h = o
		v = bk
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a4 < 2 {
		goto W
	}
	ab = i
	a5 = a4 - 1
	ao = bk
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a3 == bO {
		goto Y
	}
	a6 = a5 - 1
	if a6 != 0 {
		ab = ab + 4
		a5 = a6
		ao = ao + 1
		goto X
	}
	h = o
	v = 0
	goto f
W:
	h = o
	v = 0
	goto f
Y:
	h = o
	v = int64(1) << (uint(ao) % 64)
	goto f
}
func Fn13117(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cb, aJ, j, k, c, cc, aK, cd, X, C, d, ce, s, aL, Y int32
	var cf, D, E, aM, cg, aN, t, ch, ci, cj, ck, aO, aP, Z, aa, ab int32
	var cl, aQ, aR, ac, cm, cn, u, co, cp, l, cq, e, cr, cs, ct, cu int32
	var cv, aS, cw, aT, cx, aU, aV, v, cy, aW, aX, ad, cz, n, cA, cB int32
	var cC, cD, f, aY, w, ae, aZ, af, cE, cF, a0, F, a1, x, G, a2 int32
	var a3, H, a4, a5, I, a6, a7, a8, ag, a9, ba, cG, bb, h, ah, bc int32
	var ai, cH, bd, be, cI, cJ, cK, bf, bg, bh, o, bi, bj, y, J, bk int32
	var aj, bl, K, ak, bm, L, bn, al, bo, bp, am, bq, br, an, bs, ao int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, ap, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, bt, c6, c7, c8, N, i, O, bu, z, bv int32
	var bw, A, P, Q, bx, by, bz, c9, bA, da, db, dc, dd, de, bB, df int32
	var aq, dg, dh, di, dj, dk, dl, dm, dn, do, dp, B, dq, dr, ds, dt int32
	var du, dv, dw, bC, dx, dy, dz, R, dA, dB, ar, bD, dC, bE, dD, as int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, p, bF, bG, dO, at, bH int32
	var dP, bI, dQ, dR, dS, bJ, dT, au, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, av, d8, d9, ea, bK, eb, ec, ed, ee, bL int32
	var bM, bN, aw, bO, bP, bQ, bR, ax, ef, S, bS, bT, bU, ay, bV, bW int32
	var bX, bY, az, eg, bZ, eh, ei, b0, ej, b1, aA, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, b2, ev, g int32
	var b3, b4, ew, ex, q, aB, b5, T, aC, b6, aD, b7, aE, r, aF, b8 int64
	var U, aG, b9, aH, ca, aI int64
	var V float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cI, cP, cR, c0, c2, dk, dm, dI, dK, dY, d0, eo, eq
	W = 0
	cb = m.G0
	aJ = 48
	j = cb - aJ
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = W
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = l1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	if W < k {
		goto s
	}
t:
	aP = k << 3
	if aP != 0 {
		goto u
	}
v:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(l4)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(l4)+48)) = 25
	*(*int64)(unsafe.Add(a, uint32(l4)+40)) = 6083591989465947950
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = cc*aJ + cd
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aQ = cl + 52
	aR = aQ
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aR)))
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cm != aa {
		aR = ac + 24
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = cn + 1
	u = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	m.StepsLeft = b - 1
	l = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, u, l4)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cr - 1
	switch l {
	case 0, 19:
		goto c
	default:
	case 7:
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aX != 0 {
		n = aX
		goto d
	}
	switch l - 100 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if l == 516 {
		n = 8874595
		goto d
	}
	ad = l & 255
	if base.B2i32(28 < uint32(ad))|int32(1)<<(uint(ad)%32)&21037060 != 0 {
		n = 8536100
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[49])))
	n = cz
d:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = n
	m.StepsLeft = b - 1
	Fn12288(m, d, 8527702, j+32)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
c:
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+17)))
	if cC == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	if f <= 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aY != 0 {
		goto A
	}
	w = d
B:
	ae = *(*int32)(unsafe.Add(a, uint32(w)+92))
	if ae&1 == 0 {
		goto C
	}
	af = ae
D:
	if f == 1 {
		goto g
	}
	if af&2 == 0 {
		goto E
	}
F:
	if f == 2 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if a0 != 0 {
		goto G
	}
	F = d
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if f != 3 {
		goto I
	}
	ag = a1
	a9 = 2
J:
	ba = int32(1) << (uint(a9) % 32)
	if ba&ag != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F)+92)) = int32(int64(ba) | int64(ag))
g:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cG == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bb != 0 {
		goto K
	}
	h = d
L:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ah&1 == 0 {
		goto M
	}
	ai = ah
N:
	cH = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bd = 1
	be = cH | bd
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = be
	if f == bd {
		goto e
	}
	if ai&2 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = ai | 2
	m.StepsLeft = b - 1
	cI = Fn12306(m, h)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bf = cK
P:
	bg = 2
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = bf | bg
	if f == bg {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bh != 0 {
		goto Q
	}
	o = d
R:
	bi = *(*int32)(unsafe.Add(a, uint32(o)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	if f != 3 {
		goto S
	}
	am = bj
	bq = 2
	br = bi
T:
	an = int32(1) << (uint(bq) % 32)
	if an&am == 0 {
		goto U
	}
V:
	bs = int32(int64(an) | int64(br))
W:
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = bs
e:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ao != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	if l != 0 {
		goto Z
	}
	bt = k << 2
	if bt != 0 {
		goto aa
	}
ab:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b4
	if k <= 0 {
		goto ac
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	N = -1
	i = 0
	O = c8
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = X + i<<3
	z = *(*int32)(unsafe.Add(a, uint32(bu)))
	if z <= 0 {
		p = N
		goto h
	}
	if k < z {
		goto f
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if base.B2i32(C == bv)|base.B2i32(bw < bv) != 0 {
		goto f
	}
	A = z - 1
	P = C
	Q = bw
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bx <= Q {
		goto af
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if bz == 0 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bA = c9 + A<<2
	da = *(*int32)(unsafe.Add(a, uint32(bA)))
	if da != 0 {
		goto f
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	if db != 0 {
		goto ag
	}
f:
	dc = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	m.StepsLeft = b - 1
	Fn12288(m, d, 8580305, j)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bB = 1
	df = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if df == 0 {
		g = bB
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if aq != 0 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	g = bB
b:
	m.G0 = j + 48
	m.StepsLeft = b
	return g
s:
	ce = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	s = ce
	aL = W
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 0
	if C == Y {
		t = Y
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	D = cf
	E = C
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if D < aM {
		goto al
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aN != 0 {
		D = D - aM
		E = aN
		goto ak
	}
	t = Y
l:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(ch)
	b3 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	if b3&l2 != b3 {
		goto i
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(t)+12)))
	if ci&l3 != 0 {
		goto i
	}
	if l7 == 0 {
		goto am
	}
an:
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(ck)
i:
	aO = aL + 1
	if aO != k {
		s = s + 12
		aL = aO
		goto aj
	}
	goto t
al:
	cg = *(*int32)(unsafe.Add(a, uint32(E)+24))
	t = cg + D*48
	goto l
am:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	if 253 < uint32((cj-75)&255) {
		goto i
	}
	goto an
u:
	base.MemoryFill(m, X, int32(0), aP)
	goto v
a:
	m.StepsLeft = b
	return 0
x:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if cs != 0 {
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if ct != 0 {
		goto c
	}
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < cv {
		goto ao
	}
ap:
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+316)) = uint16(aS)
	cw = *(*int32)(unsafe.Add(a, uint32(e)+312))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = cw + 1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if aT == aS {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12288(m, aT, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 7
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+164))
	if aV == 0 {
		goto c
	}
	v = aV
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 7
	cy = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = cy + 1
	aW = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if aW != 0 {
		v = aW
		goto aq
	}
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = 1
	goto ap
z:
	n = 8711591
	goto d
y:
	n = 8711335
	goto d
A:
	w = aY
	goto B
C:
	aZ = ae | 1
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = aZ
	af = aZ
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = af | 2
	m.StepsLeft = b - 1
	cE = Fn12306(m, w)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto F
G:
	F = a0
	goto H
I:
	x = 2
	G = a1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(1) << (uint(x) % 32)
	a3 = a2 & G
	if a3 != 0 {
		goto as
	}
	H = int32(int64(a2) | int64(G))
at:
	a4 = int32(2) << (uint(x) % 32)
	a5 = a4 & H
	if a5 != 0 {
		goto au
	}
	I = int32(int64(H) | int64(a4))
av:
	if a5 != 0 {
		goto aw
	}
	a6 = 0
ax:
	if a6 == 0 {
		goto ay
	}
az:
	a7 = 2
	a8 = x + a7
	if x-a7 != f&2147483646-4 {
		x = a8
		G = I
		goto ar
	}
	if f&1 == 0 {
		goto g
	}
	ag = I
	a9 = a8
	goto J
as:
	H = G
	goto at
au:
	I = H
	goto av
aw:
	a6 = a3
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(F)+92)) = I
	goto az
K:
	h = bb
	goto L
M:
	bc = ah | 1
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = bc
	ai = bc
	goto N
O:
	bf = be
	goto P
Q:
	o = bh
	goto R
S:
	y = 2
	J = bj
	bk = bi
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(1) << (uint(y) % 32)
	bl = J & aj
	if bl != 0 {
		goto aB
	}
	K = int32(int64(aj) | int64(J))
aC:
	ak = int32(2) << (uint(y) % 32)
	bm = K & ak
	if bm != 0 {
		goto aD
	}
	L = int32(int64(K) | int64(ak))
aE:
	if bm != 0 {
		goto aF
	}
	bn = 0
aG:
	if bn == 0 {
		goto aH
	}
aI:
	al = int32(int64(int32(int64(aj)|int64(bk))) | int64(ak))
	bo = 2
	bp = y + bo
	if y-bo != f&2147483646-4 {
		y = bp
		J = L
		bk = al
		goto aA
	}
	if f&1 == 0 {
		bs = al
		goto W
	}
	am = L
	bq = bp
	br = al
	goto T
aB:
	K = J
	goto aC
aD:
	L = K
	goto aE
aF:
	bn = bl
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(o)+92)) = L
	goto aI
U:
	*(*int32)(unsafe.Add(a, uint32(o)+92)) = int32(int64(an) | int64(am))
	goto V
X:
	cL = *(*int32)(unsafe.Add(a, _consts[35]))
	if cL != 0 {
		goto aJ
	}
aK:
	cT = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[cT].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto Y
aJ:
	cM = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 57636660
	cQ = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cQ - cN
	cR = 57636696
	cS = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = cS - 1
	goto aK
Z:
	if l != 19 {
		g = l
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if cV == 0 {
		goto aL
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if ap != 0 {
		goto aM
	}
aN:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	g = 0
	goto b
aL:
	g = 0
	goto b
aM:
	cW = *(*int32)(unsafe.Add(a, _consts[35]))
	if cW != 0 {
		goto aO
	}
aP:
	c4 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[c4].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aN
aO:
	cX = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = 57636660
	c1 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = c1 - cY
	c2 = 57636696
	c3 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = c3 - 1
	goto aP
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryFill(m, c6, int32(0), bt)
	goto ab
j:
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+28)))
	d7 = d5&254 | d6&1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(d7)
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = av
	d8 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if d9 != 0 {
		goto aQ
	}
	bK = 0
aR:
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(bK)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+56)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ed = eb<<1&4 | ec&251
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ed)
	ee = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ee)
	V = *(*float64)(unsafe.Add(a, uint32(l4)+40))
	if base.F64_le(V, float64(1)) != 0 {
		S = av
		goto k
	}
	if base.F64_le(V, float64(2e+09)) != 0 {
		goto aS
	}
	S = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(V))>>52))*10 - 10220
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(S)
	r = *(*int64)(unsafe.Add(a, uint32(l4)+48))
	if 8 <= uint64(r) {
		goto aT
	}
	if uint64(r) < 2 {
		bZ = 0
		goto aU
	}
	aH = r
	bX = 40
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = aH << 1
	bY = bX - 10
	if uint64(aH) < 4 {
		aH = ca
		bX = bY
		goto aV
	}
	aI = ca
	az = bY
m:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aI)&7<<1)+uint32(_consts[50]))))
	bZ = az + eg - 10
aU:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(bZ)
	eh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eh&-4097 | ei<<12&4096
	m.StepsLeft = b - 1
	b0 = Fn13118(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if b1&1 == 0 {
		g = b0
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aA != 0 {
		goto aW
	}
	b2 = b1
aX:
	ev = b2 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ev)
	g = b0
	goto b
ac:
	c7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(c7)
	goto j
aY:
	bG = p + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(bG)
	if p < 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	at = dO
	bH = bG
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	if dP != 0 {
		goto a0
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dR
	m.StepsLeft = b - 1
	Fn12288(m, d, 8580305, j+16)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bJ = 1
	dT = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if dT == 0 {
		g = bJ
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if au != 0 {
		goto a1
	}
a2:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	g = bJ
	goto b
h:
	bF = i + 1
	if bF != k {
		N = p
		i = bF
		O = O + 12
		goto ad
	}
	goto aY
ag:
	B = bz + Q*48
	*(*int32)(unsafe.Add(a, uint32(bA))) = B
	ew = *(*int64)(unsafe.Add(a, uint32(c)))
	ex = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ew | ex
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	if dq == 0 {
		goto n
	}
	if int32(uint32(l5)>>(uint(i)%32))&1|(base.B2i32(16 < z)|base.B2i32(15 < uint32(i))) == 0 {
		goto a3
	}
a4:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+15)))
	if dt != 74 {
		goto n
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	dv = du | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(dv)
n:
	if 32 < z {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l4)+88))
	if uint32(i) < 32 {
		goto a5
	}
	bC = 0
a6:
	if dw&bC == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = int32(int64(dx) | int64(int32(1)<<(uint(A)%32)))
p:
	if N < A {
		goto a7
	}
	R = N
a8:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+15)))
	if uint32((dA-75)&255) < 254 {
		p = R
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if dB != 0 {
		goto q
	}
	if i == 0 {
		p = R
		goto h
	}
	ar = X
	bD = i
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dC <= 0 {
		goto q
	}
	bE = bD - 1
	if bE != 0 {
		ar = ar + 8
		bD = bE
		goto a9
	}
	p = R
	goto h
af:
	by = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if by != 0 {
		P = by
		Q = Q - bx
		goto ae
	}
	goto f
ah:
	dg = *(*int32)(unsafe.Add(a, _consts[35]))
	if dg != 0 {
		goto ba
	}
bb:
	do = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[do].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ai
ba:
	dh = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = 57636660
	dl = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = dl - di
	dm = 57636696
	dn = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = dn - 1
	goto bb
a3:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	ds = int32(int64(dr) | int64(int32(1)<<(uint(A)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(ds)
	goto a4
o:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if dy&1 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	*(*int32)(unsafe.Add(a, uint32(l4)+56)) = dz & -2
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto p
a5:
	bC = int32(1) << (uint(i) % 32)
	goto a6
a7:
	R = A
	goto a8
q:
	dD = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if dD != 0 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	g = 0
	goto b
bc:
	as = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if as != 0 {
		goto be
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = 0
	goto bd
be:
	dE = *(*int32)(unsafe.Add(a, _consts[35]))
	if dE != 0 {
		goto bg
	}
bh:
	dM = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32))(m, as)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto bf
bg:
	dF = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = 57636660
	dJ = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = dJ - dG
	dK = 57636696
	dL = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = dL - 1
	goto bh
a0:
	bI = bH - 1
	if bI != 0 {
		at = at + 4
		bH = bI
		goto aZ
	}
	goto j
a1:
	dU = *(*int32)(unsafe.Add(a, _consts[35]))
	if dU != 0 {
		goto bi
	}
bj:
	d2 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto a2
bi:
	dV = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 57636660
	dZ = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = dZ - dW
	d0 = 57636696
	d1 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = d1 - 1
	goto bj
aQ:
	ea = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bK = ea
	goto aR
aS:
	q = base.I64_trunc_sat_f64_u(V)
	if 8 <= uint64(q) {
		goto bk
	}
	if uint64(q) < 2 {
		S = av
		goto k
	}
	aD = q
	bQ = 40
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = aD << 1
	bR = bQ - 10
	if uint64(aD) < 4 {
		aD = b7
		bQ = bR
		goto bl
	}
	aE = b7
	ax = bR
r:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aE)&7<<1)+uint32(_consts[50]))))
	S = ax + ef - 10
	goto k
bk:
	bL = 40
	if 256 <= uint64(q) {
		goto bm
	}
	T = q
	aw = bL
bn:
	if uint64(T) < 16 {
		aE = T
		ax = aw
		goto r
	}
	aC = T
	bO = aw
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int64(uint64(aC) >> 1)
	bP = bO + 10
	if 31 < uint64(aC) {
		aC = b6
		bO = bP
		goto bo
	}
	aE = b6
	ax = bP
	goto r
bm:
	aB = q
	bM = bL
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int64(uint64(aB) >> 4)
	bN = bM + 40
	if 4095 < uint64(aB) {
		aB = b5
		bM = bN
		goto bp
	}
	T = b5
	aw = bN
	goto bn
aT:
	bS = 40
	if 256 <= uint64(r) {
		goto bq
	}
	U = r
	ay = bS
br:
	if uint64(U) < 16 {
		aI = U
		az = ay
		goto m
	}
	aG = U
	bV = ay
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int64(uint64(aG) >> 1)
	bW = bV + 10
	if 31 < uint64(aG) {
		aG = b9
		bV = bW
		goto bs
	}
	aI = b9
	az = bW
	goto m
bq:
	aF = r
	bT = bS
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int64(uint64(aF) >> 4)
	bU = bT + 40
	if 4095 < uint64(aF) {
		aF = b8
		bT = bU
		goto bt
	}
	U = b8
	ay = bU
	goto br
aW:
	ek = *(*int32)(unsafe.Add(a, _consts[35]))
	if ek != 0 {
		goto bu
	}
bv:
	es = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[es].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	b2 = eu
	goto aX
bu:
	el = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = 57636660
	ep = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = ep - em
	eq = 57636696
	er = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = er - 1
	goto bv
}
func Fn14907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, bO, b, u, al, am, bP, an, bQ, bR, ao, bS, O, ap, P, o int32
	var aq, bT, ar, as, at, au, bU, bV, av, bW, aw, ax, j, bX, Q, ay int32
	var bY, bZ, v, w, x, d, R, az, b0, aA, b1, aB, b2, b3, b4, b5 int32
	var b6, b7, aC, b8, b9, ca, aD, cb, cc, cd, y, aE, ce, aF, aG, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, S, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aH, cH, cI, z int32
	var T, U, aI, cJ, aJ, aK, V, A, aL, cK, k, aM, aN, aO, aP, cL int32
	var W, cM, cN, cO, l, cP, aQ, aR, aS, aT, aU, cQ, cR, cS, aV, aW int32
	var cT, i, cU, cV, aX, aY, cW, aZ, cX, cY, a0, a1, cZ, c0, a2, a3 int32
	var e, X, c1, c2, a4, Y, c3, a5, c4, Z, a6, aa, a7, c5, a8, ab int32
	var a9, ac, ba, p, bb, bc, c6, bd, B, q, r, be, bf, f, bg, c7 int32
	var bh, bi, c8, bj, c9, bk, da, bl, db, bm, dc, bn, dd, bo, de, bp int32
	var bq, br, s, bs, df, bt, dg, bu, ad, dh, di, dj, dk, n, t, dl int32
	var ae, bv, bw, af, bx, dm, dn, do, dp, dq, dr, g int32
	var h, ag, ah, C, by, ai, D, bz, aj, E, bA, ak, F, bB, ds, dt int64
	var du, dv, bC, bD, G, H, I, bE, bF, bG, bH, bI, dw, bJ, J, K int64
	var L, bK, dx, bL, dy, bM, dz, bN int64
	_ = dq
	N = 35
	if l0 == 0 {
		g = N
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bO == 0 {
		g = N
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if b == 0 {
		g = N
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if u == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if al&1 == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am != 0 {
		goto q
	}
	O = u
	ap = al
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ap & -2
	P = O
s:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+10)))
	if bT&1 == o {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ar&2 == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+152))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto u
	}
	aw = ar
	ax = P
v:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw & -3
l:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bX)+160))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+12)))
	if bY != 0 {
		goto w
	}
x:
	v = l2 | 1
y:
	if v&1024 != 0 {
		goto z
	}
	w = v
A:
	if w&1 != 0 {
		goto B
	}
	x = w
C:
	if x&4194304 != 0 {
		goto D
	}
	d = x
E:
	if base.B2i32(Q == 0)|d&32770 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R&8193 != 1 {
		goto c
	}
	if d&2048 == 0 {
		goto F
	}
G:
	if d&32 != 0 {
		y = R
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if b2&4 == 0 {
		y = R
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	m.StepsLeft = c - 1
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, j, 8464876)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	b6 = Fn24561(m, b4, 8968537)
	a = m.M
	c = m.StepsLeft
	if b6 != 0 {
		goto H
	}
	aC = 0
I:
	if d&983040 != 65536 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	if (int32(uint32(b9)>>3)|aC)&1 != 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = ca
f:
	if y&8 == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ce = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+32))
	if aF == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aE, 8802088)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aG == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.StepsLeft = c - 1
	ch = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto c
	}
g:
	if d&16777216 != 0 {
		goto h
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cj&1 == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	m.StepsLeft = c - 1
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, ck, l1, d|8388608)
	a = m.M
	c = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cp == 1398163232 {
		goto d
	}
h:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(cq&2 == 0)|d&8 != 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	m.StepsLeft = c - 1
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, cr, l1, d|16384)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cw == 1651078259 {
		goto d
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cx = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	m.StepsLeft = c - 1
	cC = m.T0[cB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, Q, b, cy, l1, d)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = cx
	i = cC
J:
	if d&16 != 0 {
		goto K
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX = 0
	aY = cV
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if d&8192 != 0 {
		goto o
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cW&1 == 0 {
		goto o
	}
	ah = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+16)))
	cX = base.B2i32(C < ah)
	if C < ah {
		goto M
	}
	by = C
N:
	ai = 0
	D = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	cY = base.B2i32(D < ai)
	if D < ai {
		goto O
	}
	bz = D
P:
	a0 = base.I32_wrap_i64(int64(uint64(by*bz+32) >> 6))
	if cX^cY != 0 {
		goto Q
	}
	a1 = a0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	aj = 0
	E = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+20)))
	cZ = base.B2i32(E < aj)
	if E < aj {
		goto S
	}
	bA = E
T:
	ak = 0
	F = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	c0 = base.B2i32(F < ak)
	if F < ak {
		goto U
	}
	bB = F
V:
	a2 = base.I32_wrap_i64(int64(uint64(bA*bB+32) >> 6))
	if cZ^c0 != 0 {
		goto W
	}
	a3 = a2
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
o:
	if d&2048 != 0 {
		t = i
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if X == 0 {
		t = i
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+96))
	a4 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+156))
	if Y == 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if a5 == c4 {
		ad = Y
		goto p
	}
	Z = a5
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)+148))
	if a6 != 0 {
		goto aa
	}
ab:
	if Z != 1869968492 {
		goto ac
	}
	if X&1 != 0 {
		goto ad
	}
	bd = X
ae:
	if bd&2 == 0 {
		n = i
		goto e
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+110)))
	if B == 0 {
		n = i
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = B & 3
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 4 <= uint32(B) {
		goto af
	}
	br = bf
ag:
	s = br
	bs = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = df + r
	bt = s + 4
	dg = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dg + q
	bu = bs + 1
	if bu&65535 != be {
		s = s + 8
		bs = bu
		goto ah
	}
	n = i
e:
	bI = int64(*(*int32)(unsafe.Add(a, uint32(b)+68)))
	dw = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	bJ = bI * dw
	J = 63
	K = 32768
	L = 16
	bK = int64(*(*int32)(unsafe.Add(a, uint32(b)+64)))
	dx = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	bL = bK * dx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = base.I32_wrap_i64(int64(uint64(bJ+bJ>>(uint(J)%64)+K)>>(uint(L)%64))) + base.I32_wrap_i64(int64(uint64(bL+bL>>(uint(J)%64)+K)>>(uint(L)%64)))
	dy = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	bM = bI * dy
	dz = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	bN = bK * dz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = base.I32_wrap_i64(int64(uint64(bM+bM>>(uint(J)%64)+K)>>(uint(L)%64))) + base.I32_wrap_i64(int64(uint64(bN+bN>>(uint(J)%64)+K)>>(uint(L)%64)))
	t = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	dl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(dl)+40)) = d
	if t != 0 {
		g = t
		goto b
	}
	ae = 0
	if d&1 != 0 {
		g = ae
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if base.B2i32(bv == 1651078259)|base.B2i32(bv == 1668246896) != 0 {
		g = ae
		goto b
	}
	bw = int32(uint32(d)>>16) & 15
	if bw != 0 {
		goto ai
	}
	af = int32(uint32(d)>>11) & 2
aj:
	if d&4 != 0 {
		goto ak
	}
	m.StepsLeft = c - 1
	dq = Fn14931(m, b, af, 0)
	a = m.M
	c = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	g = ae
b:
	m.StepsLeft = c
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	P = u
	goto s
q:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	m.StepsLeft = c - 1
	m.T0[bQ].(func(*base.Module, int32, int32))(m, an, am)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR == 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
		bS = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		O = ao
		ap = bS
		goto r
	}
a:
	m.StepsLeft = c
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto l
u:
	au = *(*int32)(unsafe.Add(a, uint32(aq)+100))
	bU = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = c - 1
	m.T0[bU].(func(*base.Module, int32, int32))(m, au, at)
	a = m.M
	c = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bW
	ax = av
	goto v
w:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+14)))
	if bZ != 0 {
		v = l2
		goto y
	}
	goto x
d:
	i = 0
	goto J
c:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	m.StepsLeft = c - 1
	aH = m.T0[cG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, cE, l1, d)
	a = m.M
	c = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aH != 0 {
		g = aH
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cI != 1869968492 {
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+110)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+108)))
	if z|T != 0 {
		goto al
	}
am:
	if d&2 != 0 {
		goto d
	}
	if int32(uint32(d)>>4)&1 != 0 {
		goto an
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = -64
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO & l
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP & l
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = aQ & l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = 63
	aU = (aS + aT) & l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU - (aS-cQ)&l
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (aQ+cR+aT)&l - aR
ao:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aV = 32
	aW = -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = (cS + aV) & aW
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = (cT + aV) & aW
	goto d
z:
	w = v | 2049
	goto A
B:
	x = w&-15 | 10
	goto C
D:
	d = x & -5
	goto E
F:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if base.B2i32(b0 == aA) == base.B2i32(b1 == aA) {
		goto c
	}
	goto G
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aC = base.B2i32(b7 == 1)
	goto I
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD&8 == 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if cb == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if cc != 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if 7 < uint32(cd) {
		goto c
	}
	y = aD
	goto f
al:
	U = 20
	aI = 0
	if base.B2i32(z == aI)|base.B2i32(T == aI) != 0 {
		g = U
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aJ = T
	aK = -1
	V = cJ
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if base.B2i32(uint32(z) <= uint32(A))|base.B2i32(A <= aK) != 0 {
		g = U
		goto b
	}
	aL = aJ - 1
	if aL != 0 {
		aJ = aL
		aK = A
		V = V + 2
		goto ap
	}
	if z-1 != A {
		g = U
		goto b
	}
	goto am
an:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = -64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK & k
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aN = aM & k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = aO & k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	cL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = 63
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = (cL + W) & k
	cM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (aM+cM+W)&k - aN
	cN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = (aO+cN+W)&k - aP
	goto ao
K:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aX = cU
	aY = 0
	goto L
M:
	by = ah - C
	goto N
O:
	bz = ai - D
	goto P
Q:
	a1 = 0 - a0
	goto R
S:
	bA = aj - E
	goto T
U:
	bB = ak - F
	goto V
W:
	a3 = 0 - a2
	goto X
ac:
	if e == 0 {
		t = i
		goto i
	}
	n = i
	goto e
p:
	dh = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	m.StepsLeft = c - 1
	dj = m.T0[di].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, b, e, e+16)
	a = m.M
	c = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	n = dj
	goto e
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = c3
	goto Z
aa:
	aa = a6
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if c5 == Z {
		ad = a7
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a8 != 0 {
		aa = a8
		goto aq
	}
	goto ab
ad:
	ab = b + 108
	a9 = 0
	if base.B2i32(ab == a9)|base.B2i32(e == a9) != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		goto j
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	if ba == 0 {
		goto j
	}
	ds = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	dt = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	du = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	dv = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	p = ac
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bb = p + 4
	bC = int64(*(*int32)(unsafe.Add(a, uint32(bb))))
	bD = ds * bC
	G = 63
	H = 32768
	I = 16
	bE = int64(*(*int32)(unsafe.Add(a, uint32(p))))
	bF = dt * bE
	*(*int32)(unsafe.Add(a, uint32(bb))) = base.I32_wrap_i64(int64(uint64(bD+bD>>(uint(G)%64)+H)>>(uint(I)%64))) + base.I32_wrap_i64(int64(uint64(bF+bF>>(uint(G)%64)+H)>>(uint(I)%64)))
	bG = bC * du
	bH = bE * dv
	*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_wrap_i64(int64(uint64(bG+bG>>(uint(G)%64)+H)>>(uint(I)%64))) + base.I32_wrap_i64(int64(uint64(bH+bH>>(uint(G)%64)+H)>>(uint(I)%64)))
	bc = p + 8
	if uint32(bc) < uint32(ac+ba<<3) {
		p = bc
		goto ar
	}
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = c6
	goto ae
af:
	f = bf
	bg = 0
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c7 + r
	bh = 4
	bi = f + bh
	c8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = c8 + q
	bj = f + 8
	c9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = c9 + r
	bk = f + 12
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = da + q
	bl = f + 16
	db = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = db + r
	bm = f + 20
	dc = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dc + q
	bn = f + 24
	dd = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dd + r
	bo = f + 28
	de = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = de + q
	bp = f + 32
	bq = bg + bh
	if bq&65535 != B&65532 {
		f = bp
		bg = bq
		goto as
	}
	if be == 0 {
		n = i
		goto e
	}
	br = bp
	goto ag
ai:
	af = bw
	goto aj
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bx == 0 {
		goto at
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bx)+96))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	m.StepsLeft = c - 1
	do = Fn14941(m, dn, b, af)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = c
	return do
at:
	m.StepsLeft = c
	return 6
}
func Fn14941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, W, X, Y, c, z, j, Z, aa, ab, A, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, B, au int32
	var av, e, r, k, aw, C, ax, s, l, f, t, n, ay, D, az, u int32
	var o, aA, E, aB, aC, aD, aE, F, v, G, p, H, aF, I, J, aG int32
	var K, w, L, aH, N, aI, x, h, O, P, aJ, q, y, aK, Q, R int32
	var aL, S, aM, i, aN, T, aO, U, aP, aQ, aR, aS, g int32
	V = m.G0
	d = V - 32
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+42)))
	if X&16 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if Y != 1869968492 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	if c == z {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(Z) <= uint32(j) {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa&8 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+580))
	A = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ac = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, j, d+16, d+12, d+20)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn14936(m, c, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+580))
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	m.StepsLeft = b - 1
	ak = Fn14907(m, c, ah, aj&-1048589|12)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(ag)+164))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, am, l1, an)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ar) <= uint32(j) {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as&8 == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+580))
	B = *(*int32)(unsafe.Add(a, uint32(at)+140))
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	au = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, j, d+16, d+12, d+20)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto k
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 1651078259
	e = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if e == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if k == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+96))
	C = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if e == k {
		goto l
	}
	s = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if l == 0 {
		goto g
	}
	if e != l {
		s = l
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aO
n:
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if U != 0 {
		goto o
	}
i:
	m.StepsLeft = b - 1
	Fn14937(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32, int32))(m, C, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = 0
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if F != 1869968492 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if J == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	K = aG
	w = J
r:
	L = 0
	aH = *(*int32)(unsafe.Add(a, uint32(w)+60))
	m.StepsLeft = b - 1
	N = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, l1, l2, L)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if N == 0 {
		g = L
		goto d
	}
	x = K
	h = N
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(l0 == 0)|base.B2i32(h&255 != 19) != 0 {
		goto j
	}
	if x != 0 {
		goto t
	}
	O = l0 + 148
u:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	q = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aK == aJ {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Q != 0 {
		q = Q
		goto v
	}
j:
	if h&255 != 19 {
		g = h
		goto d
	}
	i = h
e:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if aN != 1651078259 {
		goto x
	}
	T = 0
y:
	g = T
	goto d
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 1869968492
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if n == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)+96))
	D = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if n == f {
		goto z
	}
	u = n
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if o == 0 {
		goto c
	}
	if o != f {
		u = o
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aA
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if E != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn14937(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, D, f)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
g:
	g = 0
	goto d
l:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = ax
	goto n
z:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = az
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto D
q:
	i = 19
	goto e
p:
	v = 19
	if l0 == 0 {
		i = v
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if G == 0 {
		i = v
		goto e
	}
	p = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if aF == F {
		K = p
		w = H
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if I != 0 {
		p = I
		goto E
	}
	i = v
	goto e
F:
	g = R
	goto d
w:
	R = 0
	aL = *(*int32)(unsafe.Add(a, uint32(y)+60))
	m.StepsLeft = b - 1
	S = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, l1, l2, R)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if S != 0 {
		x = q
		h = S
		goto s
	}
	goto F
t:
	O = x + 4
	goto u
x:
	T = i
	goto y
o:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn15075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dE, ar, bf, bg, as, dF, bh, dG, dH, bi, dI, x, bj, dJ, dK int32
	var bk, dL, g, bl, y, dM, bm, dN, bn, dO, bo, dP, f, l, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, e, k, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, bp, at, bq, au int32
	var br, av, ei, aw, bs, bt, bu, P, Q, ej, bv, ek, bw, el, bx, R int32
	var em, en, eo, ep, ax, eq, z, er, es, ay, by, bz, bA, bB, S, bC int32
	var bD, bE, T, U, bF, bG, az, aA, aB, bH, bI, aC, bJ, bK, bL, bM int32
	var H, V, A, bN, bO, bP, B, C, bQ, et, eu, ev, ew, aD, bR, bS int32
	var bT, bU, bV, bW, bX, bY, aE, aF, bZ, ex, b0, b1, b2, aG, ey, D int32
	var b3, b4, ez, b5, b6, b7, b8, eA, aH, aI, b9, I, W, X, aJ, Y int32
	var J, K, ca, cb, cc, cd, ce, cf, cg, ch, h, c, i, j, d, eB int32
	var aK, eC, o, eD, eE, eF, eG, ci, aL, cj, eH, s, ck, aM, cl, eI int32
	var eJ, cm, aN, eK, cn, co, aO, eL, eM, aP, aQ, eN, eO, aR, aS, Z int32
	var cp, aT, eP, eQ, eR, cq, cr, eS, aa, eT, eU, eV, eW, t, eX, cs int32
	var ct, eY, aU, eZ, cu, e0, e1, e2, aV, e3, cv, e4, e5, e6, e7, ab int32
	var aW, e8, aX, ac, cw, e9, cx, aY, cy, cz, cA, aZ, cB, a0, fa, a1 int32
	var cC, a2, a3, cD, fb, cE, fc, cF, fd, a4, fe, ff, E, cG, cH, cI int32
	var a5, fg, cJ, fh, ad, fi, fj, fk, cK, fl, fm, ae, cL, fn, af, fo int32
	var fp, fq, cM, fr, fs, q, cN, ft, fu, fv, fw, cO, fx, r, ag, p int32
	var cP, ah, cQ, fy, cR, cS, cT, cU, cV, cW, a6, cX, cY, cZ, c0, ai int32
	var fz, fA, c1, fB, fC, c2, c3, aj, L, ak, a7, c4, c5, c6, c7, c8 int32
	var c9, F, da, al, db, fD, dc, dd, de, df, dg, dh, a8, di, dj, dk int32
	var dl, am, fE, fF, dm, fG, fH, dn, do, an, N, ao, a9, dp, dq, dr int32
	var ds, fI, dt, du, ap, ba, O, bb, fJ, fK, fL, dv, dw, dx, fM, dy int32
	var fN, fO, fP, aq, dz, dA, bc, dB, fQ, fR, G, bd, fS, u, fT, v int32
	var dC, fU, dD, fV, be, n int32
	var fW int64
	w = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ar = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if base.B2i32(ar == w)|0 != 0 {
		x = w
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if bf == 0 {
		x = w
		goto j
	}
	bg = ar + 20
	as = bg
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(as)))
	bh = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	m.StepsLeft = b - 1
	dH = Fn24546(m, dG, 8439788)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	x = dI
j:
	if x == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bj = Fn14983(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	if bj != 0 {
		n = bj
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	bk = m.T0[dK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	if bk != 0 {
		n = bk
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bl = 2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if y <= 65535 {
		goto C
	}
	if base.B2i32(y == 65536)|base.B2i32(y == 1953658213) != 0 {
		goto k
	}
	if y != 131072 {
		n = bl
		goto c
	}
k:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dM | 2048
	bm = 0
	if l2 < bm {
		n = bm
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	bn = m.T0[dN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	if bn != 0 {
		n = bn
		goto c
	}
	bo = 0
	dP = m.G0
	f = dP - 128
	m.G0 = f
	if l1 == bo {
		h = f
		c = l1
		i = l2
		j = w
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		goto D
	}
E:
	base.MemoryFill(m, f, int32(0), int32(124))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+152)))
	if bp != 0 {
		goto F
	}
	I = f
	W = l1
	X = l2
	aJ = 1
	Y = g
G:
	J = -15
	K = I
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(uint32(J-1) < 12)&aJ != 0 {
		goto I
	}
	cc = ca
J:
	cd = 1
	if cc == 3 {
		h = I
		c = W
		i = X
		j = cd
		d = Y
		goto a
	}
	if J == 15 {
		goto K
	}
	ce = K + 4
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if base.B2i32(uint32(J) < 12)&aJ != 0 {
		goto L
	}
	ch = cf
M:
	if ch == 3 {
		h = I
		c = W
		i = X
		j = cd
		d = Y
		goto a
	}
	J = J + 2
	K = K + 8
	goto H
A:
	bi = as + 4
	if uint32(bi) < uint32(bg+bf<<2) {
		as = bi
		goto z
	}
	x = w
	goto j
B:
	m.StepsLeft = b
	return 11
c:
	m.StepsLeft = b
	return n
b:
	m.StepsLeft = b
	return 0
C:
	if base.B2i32(y == -1519689116)|base.B2i32(y == -1519619212) != 0 {
		goto k
	}
	n = bl
	goto c
a:
	m.G0 = h + 128
	if j != 0 {
		goto N
	}
O:
	aK = 0
	eC = m.G0
	o = eC - 16
	m.G0 = o
	eD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+556))
	m.StepsLeft = b - 1
	eF = m.T0[eE].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 1751412088, d, o+8)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto b
	}
	if eF != 0 {
		aa = aK
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ci) < 8 {
		aa = aK
		goto l
	}
	aL = c + 824
	m.StepsLeft = b - 1
	cj = Fn14990(m, d, ci, aL)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cj
	if cj == 0 {
		goto P
	}
Q:
	eS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = eS
l:
	m.G0 = o + 16
	if aa != 0 {
		n = aa
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eT&131073 == 0 {
		goto R
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+52))
	if eV == 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	a5 = Fn15076(m, c, d)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	if a5&255 != 142 {
		goto U
	}
	cJ = 0
V:
	if cJ != 0 {
		n = a5
		goto c
	}
	fh = m.G0
	ad = fh - 16
	m.G0 = ad
	fi = *(*int32)(unsafe.Add(a, uint32(c)+556))
	m.StepsLeft = b - 1
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 1718642541, d, ad+12)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto b
	}
	if fj != 0 {
		goto W
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = cK
	m.StepsLeft = b - 1
	fl = Fn14990(m, d, cK, c+740)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto b
	}
	ae = fl
X:
	m.G0 = ad + 16
	if ae&255 != 142 {
		goto Y
	}
	cL = 0
Z:
	if cL != 0 {
		n = ae
		goto c
	}
	fn = m.G0
	af = fn - 16
	m.G0 = af
	fo = *(*int32)(unsafe.Add(a, uint32(c)+556))
	m.StepsLeft = b - 1
	fp = m.T0[fo].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 1886545264, d, af+12)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
	if fp != 0 {
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = cM
	m.StepsLeft = b - 1
	fr = Fn14990(m, d, cM, c+748)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	q = fr
ab:
	m.G0 = af + 16
	if q&255 != 142 {
		goto ac
	}
	cN = 0
ad:
	if cN != 0 {
		n = q
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+128))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+52))
	if fu != 0 {
		v = q
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fv == 0 {
		v = q
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+820))
	if fw == 0 {
		v = q
		goto f
	}
	cO = 0
	fx = m.G0
	r = fx - 16
	m.G0 = r
	ag = *(*int32)(unsafe.Add(a, uint32(c)+816))
	if ag == cO {
		goto ae
	}
	p = cO
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = r + 12
	ah = *(*int32)(unsafe.Add(a, uint32(c)+816))
	if uint32(p) < uint32(ah) {
		goto ag
	}
	c5 = 0
	c6 = 0
ah:
	c7 = c6 - c5
ai:
	*(*int32)(unsafe.Add(a, uint32(cP))) = c7
aj:
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c8 != 0 {
		goto ak
	}
	c9 = p + 1
	if ag != c9 {
		p = c9
		goto af
	}
	du = 0
al:
	if c8 != 0 {
		ap = du
		goto m
	}
	u = 0
e:
	m.G0 = r + 16
	if u == 0 {
		v = q
		goto f
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fT & -2
	v = q
f:
	dC = int32(uint32(i) >> 16)
	if dC == 0 {
		be = v
		goto n
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if fU&1 == 0 {
		be = v
		goto n
	}
	m.StepsLeft = b - 1
	dD = Fn15072(m, c, dC)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	if dD != 0 {
		n = dD
		goto c
	}
	be = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 9248
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = 9249
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 9250
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 9251
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = 9252
	n = be
	goto c
D:
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 25 < uint32(dQ-65) {
		e = l
		goto d
	}
	dR = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 25 < uint32(dR-65) {
		e = l
		goto d
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if 25 < uint32(dS-65) {
		e = l
		goto d
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	if 25 < uint32(dT-65) {
		e = l
		goto d
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if 25 < uint32(dU-65) {
		e = l
		goto d
	}
	dV = int32(*(*int8)(unsafe.Add(a, uint32(l)+5)))
	if 25 < uint32(dV-65) {
		e = l
		goto d
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if dW != 43 {
		e = l
		goto d
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	if dX == 0 {
		e = l
		goto d
	}
	e = l + 7
d:
	k = 1
	m.StepsLeft = b - 1
	dY = Fn24561(m, e, 22171136)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	dZ = Fn24561(m, e, 22171156)
	a = m.M
	b = m.StepsLeft
	if dZ != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d0 = Fn24561(m, e, 22171176)
	a = m.M
	b = m.StepsLeft
	if d0 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d1 = Fn24561(m, e, 22171196)
	a = m.M
	b = m.StepsLeft
	if d1 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d2 = Fn24561(m, e, 22171216)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d3 = Fn24561(m, e, 22171236)
	a = m.M
	b = m.StepsLeft
	if d3 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d4 = Fn24561(m, e, 22171256)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d5 = Fn24561(m, e, 22171276)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d6 = Fn24561(m, e, 22171296)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d7 = Fn24561(m, e, 22171316)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d8 = Fn24561(m, e, 22171336)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	d9 = Fn24561(m, e, 22171356)
	a = m.M
	b = m.StepsLeft
	if d9 != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	ea = Fn24561(m, e, 22171376)
	a = m.M
	b = m.StepsLeft
	if ea != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	eb = Fn24561(m, e, 22171396)
	a = m.M
	b = m.StepsLeft
	if eb != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	ec = Fn24561(m, e, 22171416)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	ed = Fn24561(m, e, 22171436)
	a = m.M
	b = m.StepsLeft
	if ed != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	ee = Fn24561(m, e, 22171456)
	a = m.M
	b = m.StepsLeft
	if ee != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	ef = Fn24561(m, e, 22171476)
	a = m.M
	b = m.StepsLeft
	if ef != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	eg = Fn24561(m, e, 22171496)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	eh = Fn24561(m, e, 22171516)
	a = m.M
	b = m.StepsLeft
	if eh != 0 {
		h = f
		c = l1
		i = l2
		j = k
		d = g
		goto a
	}
	goto E
F:
	at = bo
	bq = bp
	au = w
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 0
	av = au << 4
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	aw = *(*int32)(unsafe.Add(a, uint32(av+ei)))
	if aw != 1668707360 {
		goto an
	}
	bt = 1
	bu = br
ao:
	P = 0
	Q = br
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	bv = ej + av
	ek = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bu<<3 + 22171536 + Q*24
	el = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ek != el {
		b7 = P
		goto o
	}
	if P != 0 {
		D = P
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	if bx == 0 {
		goto aq
	}
	R = 0
	em = *(*int32)(unsafe.Add(a, uint32(bv)))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	m.StepsLeft = b - 1
	eo = m.T0[bx].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, em, en, R)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto b
	}
	if eo != 0 {
		D = R
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	z = *(*int32)(unsafe.Add(a, uint32(eq+av)+12))
	m.StepsLeft = b - 1
	er = Fn14991(m, ax, z)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto b
	}
	if er != 0 {
		D = R
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if uint32(z) < 4 {
		H = R
		V = ay
		A = z
		goto p
	}
	by = int32(uint32(z-4) >> 2)
	if by == 0 {
		goto ar
	}
	bz = 1
	bA = by + bz
	bB = 0
	S = ay
	bC = bA & 2147483646
	bD = z
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 16711935
	U = 8
	bF = 24
	bG = *(*int32)(unsafe.Add(a, uint32(S+4)))
	az = bB + (base.I32_rotr(bE&T, U) | base.I32_rotr(bE, bF)&T) + (base.I32_rotr(bG&T, U) | base.I32_rotr(bG, bF)&T)
	aA = S + U
	aB = bD - U
	bH = bC - 2
	if bH != 0 {
		bB = az
		S = aA
		bC = bH
		bD = aB
		goto as
	}
	if bA&bz == 0 {
		H = az
		V = aA
		A = aB
		goto p
	}
	bI = az
	aC = aA
	bJ = aB
at:
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	bL = 16711935
	bM = 4
	H = bI + (base.I32_rotr(bK&bL, int32(8)) | base.I32_rotr(bK, int32(24))&bL)
	V = aC + bM
	A = bJ - bM
p:
	if A == 0 {
		aG = H
		goto q
	}
	bN = A & 3
	bO = 24
	if 4 <= uint32(A) {
		goto au
	}
	bV = H
	bW = V
	bX = bO
av:
	bY = bV
	aE = bW
	aF = bX
	bZ = bN
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	b0 = int32(int64(ex<<(uint(aF)%32)) + int64(bY))
	b1 = 1
	b2 = bZ - b1
	if b2 != 0 {
		bY = b0
		aE = aE + b1
		aF = aF - 8
		bZ = b2
		goto aw
	}
	aG = b0
q:
	m.StepsLeft = b - 1
	Fn14993(m, ax)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto b
	}
	D = aG
h:
	b3 = f + Q<<2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ez = *(*int32)(unsafe.Add(a, uint32(bw)))
	if D == ez {
		goto ax
	}
	b6 = b4
ay:
	if b6 != 3 {
		b7 = D
		goto o
	}
	h = f
	c = l1
	i = l2
	j = 1
	d = g
	goto a
az:
	I = f
	W = l1
	X = l2
	aJ = base.B2i32(aH&255 == 0)
	Y = g
	goto G
r:
	b9 = au + 1
	if uint32(b9) < uint32(aI&65535) {
		at = aH
		bq = aI
		au = b9
		goto am
	}
	goto az
an:
	if aw != 1886545264 {
		goto aA
	}
	bs = 2
aB:
	bt = at
	bu = bs
	goto ao
aA:
	if aw != 1718642541 {
		aH = at
		aI = bq
		goto r
	}
	bs = 1
	goto aB
aC:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+152)))
	aH = bt
	aI = eA
	goto r
o:
	b8 = Q + 1
	if b8 != 31 {
		P = b7
		Q = b8
		goto ap
	}
	goto aC
aq:
	D = 0
	goto h
ar:
	bI = 0
	aC = ay
	bJ = z
	goto at
au:
	bP = H
	B = V
	C = bO
	bQ = A & -4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	aD = int32(int64(int32(int64(int32(int64(int32(int64(et<<(uint(C)%32))+int64(bP)))+int64(eu<<(uint(C-8)%32))))+int64(ev<<(uint(C-16)%32)))) + int64(ew<<(uint(C-24)%32)))
	bR = C - 32
	bS = 4
	bT = B + bS
	bU = bQ - bS
	if bU != 0 {
		bP = aD
		B = bT
		C = bR
		bQ = bU
		goto aD
	}
	if bN == 0 {
		aG = aD
		goto q
	}
	bV = aD
	bW = bT
	bX = bR
	goto av
ax:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5
	b6 = b5
	goto ay
I:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	cc = cb
	goto J
K:
	h = I
	c = W
	i = X
	j = 0
	d = Y
	goto a
L:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg
	ch = cg
	goto M
N:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eB | 8192
	goto O
P:
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if ck != 0 {
		goto i
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	cl = aM | ck<<8
	if cl == 0 {
		goto i
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	cm = eI<<16 | eJ<<24
	if cm != -65536 {
		goto aE
	}
	aN = 0
aF:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	cn = eK << 8
	co = int32(*(*uint8)(unsafe.Add(a, uint32(s)+7)))
	aO = aN | (cn | co)
	eL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aO != (eL+5)&-4 {
		goto i
	}
	eM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = 0
	m.StepsLeft = b - 1
	aQ = Fn14966(m, eD, 4, aP, cl, aP, o+12)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = aQ
	eO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if eO != 0 {
		goto i
	}
	aR = aQ
	aS = aP
	Z = s + 8
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s+eM) < uint32(Z+(aN+cn+co)) {
		aT = aS
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = Z
	cp = aS + 1
	if aM != cp {
		aR = aR + 4
		aS = cp
		Z = aO + Z
		goto aG
	}
	aT = aM
aH:
	m.StepsLeft = b - 1
	Fn24533(m, aQ, aT, 4, 9253)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = aT
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+828)) = eQ
	cq = aO
	cr = 836
aI:
	*(*int32)(unsafe.Add(a, uint32(cr+c))) = cq
	goto Q
i:
	m.StepsLeft = b - 1
	Fn14992(m, d, aL)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	cq = aK
	cr = 828
	goto aI
aE:
	aN = cm
	goto aF
R:
	v = 0
	goto f
S:
	eW = m.G0
	t = eW - 16
	m.G0 = t
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if eX != 0 {
		goto aJ
	}
	cs = 1735162214
aK:
	ct = c + 772
	eY = *(*int32)(unsafe.Add(a, uint32(c)+556))
	m.StepsLeft = b - 1
	aU = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, cs, d, ct)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto b
	}
	if aU&255 == 142 {
		goto aL
	}
	if aU != 0 {
		E = aU
		goto s
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+52))
	if e1 != 0 {
		aV = 0
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = e2
t:
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = aV
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if e3 != 0 {
		goto aM
	}
	cv = 1819239265
aN:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+556))
	m.StepsLeft = b - 1
	e5 = m.T0[e4].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, cv, d, t+12)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto b
	}
	if e5 != 0 {
		E = 144
		goto s
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+210)))
	if e7 != 0 {
		goto aO
	}
	ab = 1
aP:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	if e8 != 0 {
		ac = aW
		goto u
	}
	aX = int32(65536) << (uint(ab) % 32)
	if uint32(aW) <= uint32(aX) {
		ac = aW
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aX
	ac = aX
u:
	cw = int32(uint32(ac) >> (uint(ab) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = cw
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = e9 + 1
	if uint32(cx) <= uint32(cw) {
		a4 = ac
		goto v
	}
	aY = cx << (uint(ab) % 32)
	cy = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	if cA != 0 {
		goto aQ
	}
aR:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = fb - cz
aS:
	if uint32(aY) <= uint32(cE) {
		goto aT
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+816))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cF - base.B2i32(cF != 0)
	fd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = fd
v:
	m.StepsLeft = b - 1
	fe = Fn14990(m, d, a4, c+820)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto b
	}
	E = fe
s:
	m.G0 = t + 16
	cG = *(*int32)(unsafe.Add(a, uint32(c)+772))
	cH = 0
	cI = E & 255
	if base.B2i32(cG == cH)|base.B2i32(cI != 142) == cH {
		goto aU
	}
	if cG == 0 {
		goto aV
	}
aW:
	if E != 0 {
		n = E
		goto c
	}
	goto T
aJ:
	cs = 1196185926
	goto aK
aL:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	aV = cu
	goto t
aM:
	cv = 1280262977
	goto aN
aO:
	ab = 2
	goto aP
aQ:
	aZ = 2147483647
	cB = 0
	a0 = cy
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = fa - cz
	cC = base.B2i32(0 < a1) & base.B2i32(a1 < aZ)
	if cC != 0 {
		goto aY
	}
	a2 = cB
aZ:
	if cC != 0 {
		goto a0
	}
	a3 = aZ
a1:
	cD = a0 + 16
	if uint32(cD) < uint32(cy+cA<<4) {
		aZ = a3
		cB = a2
		a0 = cD
		goto aX
	}
	if a2&255 != 0 {
		cE = a3
		goto aS
	}
	goto aR
aY:
	a2 = 1
	goto aZ
a0:
	a3 = a1
	goto a1
aT:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = fc + 1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aY
	a4 = aY
	goto v
aU:
	m.StepsLeft = b
	return E
aV:
	if cI == 144 {
		n = 2
		goto c
	}
	goto aW
U:
	cJ = a5
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = 0
	ae = 0
	goto X
Y:
	cL = ae
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = 0
	q = 0
	goto ab
ac:
	cN = q
	goto ad
ae:
	u = 0
	goto e
m:
	if ap == 0 {
		goto a2
	}
	ba = 0
	if c == ba {
		bd = 35
		goto w
	}
	O = 6
	bb = r + 4
	if bb == 0 {
		G = O
		goto g
	}
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(fJ)
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fK <= ap {
		bd = 16
		goto w
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if fL&2 == 0 {
		G = O
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+40))
	switch dw + 2 {
	case 0:
		G = O
		goto g
	default:
		bc = dw
	case 2:
		goto a3
	}
a4:
	if bc == 0 {
		G = O
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dB == 0 {
		G = O
		goto g
	}
	m.StepsLeft = b - 1
	fQ = m.T0[dB].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, ap, bb, 8)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto b
	}
	G = fQ
g:
	bd = G
w:
	if bd != 0 {
		u = ba
		goto e
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if fS != 46 {
		u = ba
		goto e
	}
	fW = *(*int64)(unsafe.Add(a, uint32(r)+4))
	u = base.B2i32(fW == 28821929749081646)
	goto e
ak:
	if ag-1 == p {
		ap = p
		goto m
	}
	F = p + 1
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = r + 12
	al = *(*int32)(unsafe.Add(a, uint32(c)+816))
	if uint32(F) < uint32(al) {
		goto a6
	}
	dq = 0
	dr = 0
a7:
	ds = dr - dq
a8:
	*(*int32)(unsafe.Add(a, uint32(da))) = ds
a9:
	fI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if fI != 0 {
		goto ba
	}
	dt = F + 1
	if ag != dt {
		F = dt
		goto a5
	}
	du = p
	goto al
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+820))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+210)))
	if fy != 0 {
		goto bb
	}
	cZ = 1
	c0 = p << (uint(cZ) % 32)
	ai = cQ + c0
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	c1 = fz<<8 | fA
	if uint32(c0+4) <= uint32(ah<<(uint(cZ)%32)) {
		goto bc
	}
	c2 = c1
bd:
	c3 = 1
	aj = c2 << (uint(c3) % 32)
	L = c1 << (uint(c3) % 32)
x:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(ak) < uint32(L) {
		goto be
	}
	if uint32(ak) < uint32(aj) {
		goto bf
	}
	a7 = aj
bg:
	if uint32(a7) < uint32(L) {
		goto bh
	}
	c4 = a7
bi:
	c5 = L
	c6 = c4
	goto ah
bb:
	cR = 2
	cS = p << (uint(cR) % 32)
	cT = cQ + cS
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = 16711935
	cW = 8
	a6 = base.I32_rotr(cU&cV, cW) | base.I32_rotr(cU, int32(24))&cV
	if !(uint32(ah<<(uint(cR)%32)) < uint32(cS+cW)) {
		cX = *(*int32)(unsafe.Add(a, uint32(cT)+4))
		cY = 16711935
		aj = base.I32_rotr(cX&cY, int32(8)) | base.I32_rotr(cX, int32(24))&cY
		L = a6
		goto x
	}
	aj = a6
	L = a6
	goto x
bc:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	c2 = fB | fC<<8
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	goto aj
bf:
	if p != ah-2 {
		c7 = 0
		goto ai
	}
	a7 = ak
	goto bg
bh:
	c4 = ak
	goto bi
a6:
	db = *(*int32)(unsafe.Add(a, uint32(c)+820))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+210)))
	if fD != 0 {
		goto bj
	}
	dk = 1
	dl = F << (uint(dk) % 32)
	am = db + dl
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	dm = fE<<8 | fF
	if uint32(dl+4) <= uint32(al<<(uint(dk)%32)) {
		goto bk
	}
	dn = dm
bl:
	do = 1
	an = dn << (uint(do) % 32)
	N = dm << (uint(do) % 32)
y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+772))
	if uint32(ao) < uint32(N) {
		goto bm
	}
	if uint32(ao) < uint32(an) {
		goto bn
	}
	a9 = an
bo:
	if uint32(a9) < uint32(N) {
		goto bp
	}
	dp = a9
bq:
	dq = N
	dr = dp
	goto a7
bj:
	dc = 2
	dd = F << (uint(dc) % 32)
	de = db + dd
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = 16711935
	dh = 8
	a8 = base.I32_rotr(df&dg, dh) | base.I32_rotr(df, int32(24))&dg
	if !(uint32(al<<(uint(dc)%32)) < uint32(dd+dh)) {
		di = *(*int32)(unsafe.Add(a, uint32(de)+4))
		dj = 16711935
		an = base.I32_rotr(di&dj, int32(8)) | base.I32_rotr(di, int32(24))&dj
		N = a8
		goto y
	}
	an = a8
	N = a8
	goto y
bk:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	dn = fG | fH<<8
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	goto a9
bn:
	if F != al-2 {
		ds = 0
		goto a8
	}
	a9 = ao
	goto bo
bp:
	dp = ao
	goto bq
ba:
	u = 0
	goto e
a2:
	u = 1
	goto e
a3:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fM = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(fM)+32))
	if dy == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	fN = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, dx, 8460130)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aq = fN
	dz = fP
bs:
	if aq != 0 {
		goto bt
	}
	dA = -2
bu:
	*(*int32)(unsafe.Add(a, uint32(dz)+40)) = dA
	bc = aq
	goto a4
br:
	aq = 0
	dz = dv
	goto bs
bt:
	dA = aq
	goto bu
}
func Fn15465(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eE, c, k, bT, d, eF, eG, az, bU, bV, aA, aB, eH, y, eI, eJ int32
	var eK, I, bW, bX, bY, aC, eL, bZ, b0, eM, J, b1, b2, eN, K, v int32
	var b3, eO, b4, eP, b5, b6, aD, L, aE, aF, b7, b8, aG, b9, ca, cb int32
	var cc, cd, ce, eQ, n, e, eR, eS, aH, cf, cg, aI, aJ, eT, z, eU int32
	var eV, eW, N, ch, ci, cj, aK, eX, ck, cl, eY, O, cm, cn, eZ, P int32
	var p, e0, e1, co, aL, Q, R, e2, e3, e4, e5, cp, aM, aN, aO, aP int32
	var e6, cq, cr, aQ, S, aR, aS, cs, ct, aT, cu, cv, cw, cx, cy, cz int32
	var e7, cA, cB, e8, e9, fa, fb, fc, fd, T, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, cC, aU, j, fs, ft, aV, cD, cE int32
	var aW, aX, fu, A, fv, fw, fx, U, cF, cG, cH, aY, fy, cI, cJ, fz int32
	var V, cK, cL, fA, W, aZ, fB, cM, cN, cO, f, fC, fD, a0, cP, cQ int32
	var a1, a2, fE, B, fF, fG, fH, X, cR, cS, cT, a3, fI, cU, cV, fJ int32
	var Y, cW, cX, fK, Z, q, fL, fM, cY, a4, aa, ab, fN, fO, fP, fQ int32
	var cZ, a5, a6, a7, a8, fR, c0, c1, a9, ac, ba, bb, c2, c3, bc, c4 int32
	var c5, c6, c7, c8, c9, fS, da, db, dc, w, dd, fT, fU, C, fV, fW int32
	var fX, fY, de, fZ, f0, df, bd, g, f1, f2, be, dg, dh, bf, bg, f3 int32
	var D, f4, f5, f6, ad, di, dj, dk, bh, f7, dl, dm, f8, ae, dn, do int32
	var f9, af, r, ga, gb, dp, bi, ag, ah, gc, gd, ge, gf, dq, bj, bk int32
	var ai, bl, gg, dr, ds, bm, aj, bn, bo, dt, du, bp, dv, dw, dx, dy int32
	var dz, dA, gh, dB, dC, bq, gi, ak, gj, gk, gl, E, gm, gn, gp, gq int32
	var gr, dD, gs, dE, s, dF, gt, gu, F, gv, gw, gx, gy, dG, gz, gA int32
	var dH, br, h, gB, gC, bs, dI, dJ, bt, bu, gD, G, gE, gF, gG, al int32
	var dK, dL, dM, bv, gH, dN, dO, gI, am, dP, dQ, gJ, an, t, gK, gL int32
	var dR, bw, ao, ap, gM, gN, gO, gP, dS, bx, by, x, bz, gQ, dT, dU int32
	var bA, aq, bB, bC, dV, dW, bD, dX, dY, dZ, d0, d1, d2, gR, d3, d4 int32
	var d5, d6, bE, gS, d7, d8, gT, d9, gU, ar, gV, gW, ea, gX, eb, ec int32
	var ed, ee, bF, gY, gZ, g0, i, g1, g2, bG, ef, eg, bH, bI, g3, H int32
	var g4, g5, g6, as, eh, ei, ej, bJ, g7, ek, el, g8, at, em, en, g9 int32
	var au, u, ha, hb, eo, bK, av, aw, hc, hd, he, hf, ep, eq, bL, bM int32
	var bN, er, bO, hg, es, et, bP, ax, bQ, bR, eu, ev, bS, ew, ex, ey int32
	var ez, eA, eB, hh, eC, eD, ay, l, hi, hj, hk, hl, hm, o int32
	eE = m.G0
	c = eE - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto aa
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1 < eF {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < eG {
		goto M
	}
	az = 3
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bV) <= uint32(bU) {
		y = az
		goto g
	}
	aA = bU
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	switch eH - 9 {
	case 0, 23:
		goto ac
	case 1, 4:
		goto ad
	default:
	case 17:
		y = az
		goto g
	case 50:
		goto ae
	}
M:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1 < eI {
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	I = eK
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eJ) <= uint32(I) {
		goto p
	}
	bW = 1
	bX = I + bW
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(bW<<(uint(bY)%32)&67118080 == 0)|base.B2i32(26 < uint32(bY)) != 0 {
		I = bX
		goto af
	}
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	m.StepsLeft = b - 1
	Fn15466(m, d)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC < eL {
		v = aC
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = bZ - 1
	eM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = bZ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 3
	if uint32(eM) <= uint32(J) {
		K = b1
		goto q
	}
	b2 = J + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch eN - 9 {
	case 0, 23:
		v = b0
		goto D
	case 1, 4:
		goto ah
	default:
		J = b2
		goto ag
	case 17:
		K = b1
		goto q
	case 50:
		goto ai
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return o
aa:
	o = 6
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	goto M
ae:
	y = 1
	goto g
ad:
	y = 2
	goto g
ac:
	if aB != bV {
		aA = aB
		goto ab
	}
	y = az
	goto g
aj:
	b4 = 2
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if v-eP != -17 {
		o = b4
		goto e
	}
	b5 = 8512218
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b6 == 0 {
		goto ak
	}
	aD = v + 1
	L = b5
	aE = 15
	aF = b6
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 0
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(aE == b7)|(base.B2i32(aF != b8)|base.B2i32(b8 == b7)) != 0 {
		cb = L
		cc = aF
		goto am
	}
	aG = 1
	b9 = L + aG
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ca != 0 {
		aD = aD + aG
		L = b9
		aE = aE - aG
		aF = ca
		goto al
	}
	cb = b9
	cc = 0
am:
	cd = cb
	ce = cc
an:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ce-eQ != 0 {
		o = b4
		goto e
	}
	n = 160
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1 < eR {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < eS {
		goto N
	}
	aH = 3
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(cg) <= uint32(cf) {
		z = aH
		goto h
	}
	aI = cf
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	switch eT - 9 {
	case 0, 23:
		goto ap
	case 1, 4:
		goto aq
	default:
	case 17:
		z = aH
		goto h
	case 50:
		goto ar
	}
N:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1 < eU {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	N = eW
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eV) <= uint32(N) {
		goto r
	}
	ch = 1
	ci = N + ch
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(ch<<(uint(cj)%32)&67118080 == 0)|base.B2i32(26 < uint32(cj)) != 0 {
		N = ci
		goto as
	}
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aK
	m.StepsLeft = b - 1
	Fn15466(m, e)
	a = m.M
	b = m.StepsLeft
	eX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aK < eX {
		p = aK
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = ck - 1
	eY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = ck
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = 3
	if uint32(eY) <= uint32(O) {
		P = cm
		goto s
	}
	cn = O + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch eZ - 9 {
	case 0, 23:
		p = cl
		goto E
	case 1, 4:
		goto au
	default:
		O = cn
		goto at
	case 17:
		P = cm
		goto s
	case 50:
		goto av
	}
aw:
	goto aj
ax:
	if v != 0 {
		goto aw
	}
	b3 = 2
	eO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eO == b3 {
		goto p
	}
	o = b3
	goto e
D:
	goto ax
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	v = b0
	goto D
ai:
	K = 1
	goto q
ah:
	K = 2
	goto q
ak:
	cd = b5
	ce = 0
	goto an
ay:
	hi = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	Fn14910(m, bT, hi)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(k)+36))
	m.StepsLeft = b - 1
	Fn14910(m, bT, hk)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto b
	}
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(hm)
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = 0
	o = l
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	goto N
ar:
	z = 1
	goto h
aq:
	z = 2
	goto h
ap:
	if aJ != cg {
		aI = aJ
		goto ao
	}
	z = aH
	goto h
c:
	goto ay
az:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	co = e1 + (p ^ -1)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Q = 22186304
	R = 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if aL == e3 {
		goto aB
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if e5 == aL {
		aM = R
		goto O
	}
	cp = R + 2
	if cp != 75 {
		Q = Q + 8
		R = cp
		goto aA
	}
	goto d
aC:
	if p != 0 {
		goto az
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if e0 == 2 {
		goto r
	}
	l = n
	goto c
E:
	goto aC
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	p = cl
	goto E
av:
	P = 1
	goto s
au:
	P = 2
	goto s
aD:
	aN = aM<<2 + 22186304
	aO = aM
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if e6 != aL {
		goto d
	}
	if co == 0 {
		goto aF
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cq == 0 {
		goto aG
	}
	cr = 1
	aQ = aP + cr
	S = p
	aR = co - cr
	aS = cq
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(aR == cs)|(base.B2i32(aS != ct)|base.B2i32(ct == cs)) != 0 {
		cw = S
		cx = aS
		goto aI
	}
	aT = 1
	cu = S + aT
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cv != 0 {
		aQ = aQ + aT
		S = cu
		aR = aR - aT
		aS = cv
		goto aH
	}
	cw = cu
	cx = 0
aI:
	cy = cw
	cz = cx
aJ:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	cA = cz - e7
aK:
	if cA != 0 {
		goto aL
	}
	switch aO {
	case 0:
		goto aM
	default:
		goto d
	case 14:
		goto aN
	case 20:
		goto P
	case 26:
		goto aO
	case 30:
		goto aP
	case 40:
		goto aQ
	case 45:
		goto aR
	case 49:
		goto aS
	}
O:
	goto aD
aB:
	aM = R - 1
	goto O
aF:
	cA = 0
	goto aK
aG:
	cy = p
	cz = 0
	goto aJ
aL:
	cB = aO + 1
	if cB == 74 {
		goto d
	}
	aN = aN + 4
	aO = cB
	goto aE
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < g1 {
		goto t
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 0 < g2 {
		goto Q
	}
	bG = 3
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	eg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(eg) <= uint32(ef) {
		H = bG
		goto i
	}
	bH = ef
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	switch g3 - 9 {
	case 0, 23:
		goto aU
	case 1, 4:
		goto aV
	default:
	case 17:
		H = bG
		goto i
	case 50:
		goto aW
	}
Q:
	g4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < g4 {
		goto t
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	as = g6
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g5) <= uint32(as) {
		goto t
	}
	eh = 1
	ei = as + eh
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if base.B2i32(eh<<(uint(ej)%32)&67118080 == 0)|base.B2i32(26 < uint32(ej)) != 0 {
		as = ei
		goto aX
	}
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bJ
	m.StepsLeft = b - 1
	Fn15466(m, i)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bJ < g7 {
		u = bJ
		goto G
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	el = ek - 1
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = ek
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 3
	if uint32(g8) <= uint32(at) {
		au = em
		goto u
	}
	en = at + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	switch g9 - 9 {
	case 0, 23:
		u = el
		goto G
	case 1, 4:
		goto aZ
	default:
		at = en
		goto aY
	case 17:
		au = em
		goto u
	case 50:
		goto a0
	}
a:
	l = 160
	goto c
P:
	o = 0
	goto e
aS:
	cM = 0
	cN = cM
	cO = cM
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 1 < fC {
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < fD {
		goto R
	}
	a0 = 3
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(cQ) <= uint32(cP) {
		B = a0
		goto j
	}
	a1 = cP
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	switch fE - 9 {
	case 0, 23:
		goto a2
	case 1, 4:
		goto a3
	default:
	case 17:
		B = a0
		goto j
	case 50:
		goto a4
	}
R:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 1 < fF {
		goto v
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(f)))
	X = fH
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fG) <= uint32(X) {
		goto v
	}
	cR = 1
	cS = X + cR
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(cR<<(uint(cT)%32)&67118080 == 0)|base.B2i32(26 < uint32(cT)) != 0 {
		X = cS
		goto a5
	}
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	m.StepsLeft = b - 1
	Fn15466(m, f)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a3 < fI {
		q = a3
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	cV = cU - 1
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = cU
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 3
	if uint32(fJ) <= uint32(Y) {
		Z = cW
		goto w
	}
	cX = Y + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	switch fK - 9 {
	case 0, 23:
		q = cV
		goto H
	case 1, 4:
		goto a7
	default:
		Y = cX
		goto a6
	case 17:
		Z = cW
		goto w
	case 50:
		goto a8
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	m.StepsLeft = b - 1
	fq = Fn15468(m, l0, c+32, 1)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	if fq != 1 {
		l = n
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cC <= 0 {
		goto F
	}
	aU = cC
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < fs {
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 0 < ft {
		goto S
	}
	aV = 3
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(cE) <= uint32(cD) {
		A = aV
		goto k
	}
	aW = cD
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	switch fu - 9 {
	case 0, 23:
		goto bb
	case 1, 4:
		goto bc
	default:
	case 17:
		A = aV
		goto k
	case 50:
		goto bd
	}
S:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < fv {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	U = fx
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fw) <= uint32(U) {
		goto x
	}
	cF = 1
	cG = U + cF
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(cF<<(uint(cH)%32)&67118080 == 0)|base.B2i32(26 < uint32(cH)) != 0 {
		U = cG
		goto be
	}
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	m.StepsLeft = b - 1
	Fn15466(m, j)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aY < fy {
		aZ = aY
		goto I
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	cJ = cI - 1
	fz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = cI
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 3
	if uint32(fz) <= uint32(V) {
		W = cK
		goto y
	}
	cL = V + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch fA - 9 {
	case 0, 23:
		aZ = cJ
		goto I
	case 1, 4:
		goto bg
	default:
		V = cL
		goto bf
	case 17:
		W = cK
		goto y
	case 50:
		goto bh
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b - 1
	fn = Fn15468(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto b
	}
	if fn != 1 {
		l = n
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = fp
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b - 1
	fk = Fn15468(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
	if fk != 1 {
		l = n
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = fm
	goto d
aO:
	T = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	fe = Fn15468(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto b
	}
	if fe != 4 {
		l = n
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = fj
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	m.StepsLeft = b - 1
	fb = Fn15468(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto b
	}
	if fb != 1 {
		l = n
		goto c
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(fd)
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	m.StepsLeft = b - 1
	e8 = Fn15468(m, l0, c+32, 1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
	if e8 != 1 {
		l = n
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fa&-3 == 0 {
		goto d
	}
	l = 7
	goto c
b:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	goto S
bd:
	A = 1
	goto k
bc:
	A = 2
	goto k
bb:
	if aX != cE {
		aW = aX
		goto ba
	}
	A = aV
	goto k
bi:
	if base.B2i32(aU < 2) == 0 {
		aU = aU - 1
		goto a9
	}
	goto F
bj:
	o = 160
	goto e
bk:
	if aZ != 0 {
		goto bi
	}
	fB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fB == 2 {
		goto x
	}
	goto bj
I:
	goto bk
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	aZ = cJ
	goto I
bh:
	W = 1
	goto y
bg:
	W = 2
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	goto R
a4:
	B = 1
	goto j
a3:
	B = 2
	goto j
a2:
	if a2 != cQ {
		a1 = a2
		goto a1
	}
	B = a0
	goto j
bl:
	fM = *(*int32)(unsafe.Add(a, uint32(f)))
	cY = fM + (q ^ -1)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aa = 22186304
	ab = 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if a4 == fO {
		goto bn
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if fQ == a4 {
		a5 = ab
		goto T
	}
	cZ = ab + 2
	if cZ != 75 {
		aa = aa + 8
		ab = cZ
		goto bm
	}
	goto f
bo:
	if q != 0 {
		goto bl
	}
	fL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fL == 2 {
		goto v
	}
	goto a
H:
	goto bo
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	q = cV
	goto H
a8:
	Z = 1
	goto w
a7:
	Z = 2
	goto w
bp:
	a6 = a5<<2 + 22186304
	a7 = a5
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if fR != a4 {
		goto f
	}
	if cY == 0 {
		goto br
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if c0 == 0 {
		goto bs
	}
	c1 = 1
	a9 = a8 + c1
	ac = q
	ba = cY - c1
	bb = c0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = 0
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(ba == c2)|(base.B2i32(bb != c3)|base.B2i32(c3 == c2)) != 0 {
		c6 = ac
		c7 = bb
		goto bu
	}
	bc = 1
	c4 = ac + bc
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if c5 != 0 {
		a9 = a9 + bc
		ac = c4
		ba = ba - bc
		bb = c5
		goto bt
	}
	c6 = c4
	c7 = 0
bu:
	c8 = c6
	c9 = c7
bv:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	da = c9 - fS
bw:
	if da != 0 {
		goto bx
	}
	switch a7 - 20 {
	case 0, 1:
		goto P
	default:
		l = 160
		goto c
	case 30, 31:
		goto by
	case 33:
		goto bz
	case 55:
		goto f
	}
T:
	goto bp
bn:
	a5 = ab - 1
	goto T
br:
	da = 0
	goto bw
bs:
	c8 = q
	c9 = 0
	goto bv
bx:
	db = a7 + 1
	if db == 74 {
		goto f
	}
	a6 = a6 + 4
	a7 = db
	goto bq
by:
	if cO != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	dF = c + 32
	m.StepsLeft = b - 1
	gt = Fn15468(m, l0, dF, 1)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	if gt != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = F
	gv = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(dE)))
	gx = base.I32_div_u_s(gv-gw, int32(10))
	if uint32(gx) < uint32(F) {
		goto a
	}
	if F != 0 {
		goto bA
	}
bB:
	br = -1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < gB {
		goto z
	}
	gC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 0 < gC {
		goto U
	}
	bs = 3
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(dJ) <= uint32(dI) {
		G = bs
		goto m
	}
	bt = dI
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	switch gD - 9 {
	case 0, 23:
		goto bD
	case 1, 4:
		goto bE
	default:
	case 17:
		G = bs
		goto m
	case 50:
		goto bF
	}
U:
	gE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < gE {
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(h)))
	al = gG
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gF) <= uint32(al) {
		goto z
	}
	dK = 1
	dL = al + dK
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if base.B2i32(dK<<(uint(dM)%32)&67118080 == 0)|base.B2i32(26 < uint32(dM)) != 0 {
		al = dL
		goto bG
	}
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bv
	m.StepsLeft = b - 1
	Fn15466(m, h)
	a = m.M
	b = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bv < gH {
		t = bv
		goto J
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	dO = dN - 1
	gI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = dN
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = 3
	if uint32(gI) <= uint32(am) {
		an = dP
		goto A
	}
	dQ = am + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	switch gJ - 9 {
	case 0, 23:
		t = dO
		goto J
	case 1, 4:
		goto bI
	default:
		am = dQ
		goto bH
	case 17:
		an = dP
		goto A
	case 50:
		goto bJ
	}
bz:
	if cN != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	dd = c + 32
	m.StepsLeft = b - 1
	fT = Fn15468(m, l0, dd, 1)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto b
	}
	if fT != 1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = C
	fV = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(dc)))
	fX = base.I32_div_u_s(fV-fW, int32(20))
	if uint32(fX) < uint32(C) {
		goto a
	}
	if C != 0 {
		goto bK
	}
bL:
	bd = -1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 1 < f1 {
		goto B
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < f2 {
		goto V
	}
	be = 3
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dh) <= uint32(dg) {
		D = be
		goto o
	}
	bf = dg
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	switch f3 - 9 {
	case 0, 23:
		goto bN
	case 1, 4:
		goto bO
	default:
	case 17:
		D = be
		goto o
	case 50:
		goto bP
	}
V:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 1 < f4 {
		goto B
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = f6
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f5) <= uint32(ad) {
		goto B
	}
	di = 1
	dj = ad + di
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(di<<(uint(dk)%32)&67118080 == 0)|base.B2i32(26 < uint32(dk)) != 0 {
		ad = dj
		goto bQ
	}
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bh
	m.StepsLeft = b - 1
	Fn15466(m, g)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bh < f7 {
		r = bh
		goto K
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	dm = dl - 1
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = dl
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 3
	if uint32(f8) <= uint32(ae) {
		af = dn
		goto C
	}
	do = ae + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	switch f9 - 9 {
	case 0, 23:
		r = dm
		goto K
	case 1, 4:
		goto bS
	default:
		ae = do
		goto bR
	case 17:
		af = dn
		goto C
	case 50:
		goto bT
	}
bK:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = 0
	m.StepsLeft = b - 1
	fZ = Fn14966(m, fY, 20, de, C, de, dd)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = fZ
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if df != 0 {
		l = df
		goto c
	}
	goto bL
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	goto V
bP:
	D = 1
	goto o
bO:
	D = 2
	goto o
bN:
	if bg != dh {
		bf = bg
		goto bM
	}
	D = be
	goto o
bU:
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	dp = gb + (r ^ -1)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ag = 22186304
	ah = 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ag)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if gd == bi {
		goto bW
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if gf == bi {
		bj = ah
		goto W
	}
	dq = ah + 2
	if dq != 75 {
		ag = ag + 8
		ah = dq
		goto bV
	}
	goto n
bX:
	if r != 0 {
		goto bU
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ga == 2 {
		goto B
	}
	goto a
K:
	goto bX
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	r = dm
	goto K
bT:
	af = 1
	goto C
bS:
	af = 2
	goto C
bY:
	bk = bj<<2 + 22186304
	ai = bj
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if gg != bi {
		goto n
	}
	if dp == 0 {
		goto b0
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dr == 0 {
		goto b1
	}
	ds = 1
	bm = bl + ds
	aj = r
	bn = dp - ds
	bo = dr
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 0
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if base.B2i32(bn == dt)|(base.B2i32(bo != du)|base.B2i32(du == dt)) != 0 {
		dx = aj
		dy = bo
		goto b3
	}
	bp = 1
	dv = aj + bp
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if dw != 0 {
		bm = bm + bp
		aj = dv
		bn = bn - bp
		bo = dw
		goto b2
	}
	dx = dv
	dy = 0
b3:
	dz = dx
	dA = dy
b4:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dB = dA - gh
b5:
	if dB != 0 {
		goto b6
	}
	switch ai - 20 {
	case 0, 1, 3:
		goto b7
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		goto a
	case 36:
		goto b8
	default:
	}
	if ai == 75 {
		goto n
	}
	goto a
W:
	goto bY
bW:
	bj = ah - 1
	goto W
b0:
	dB = 0
	goto b5
b1:
	dz = r
	dA = 0
	goto b4
b6:
	dC = ai + 1
	if dC == 74 {
		goto n
	}
	bk = bk + 4
	ai = dC
	goto bZ
b7:
	dD = bd + 1
	gs = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if dD != gs {
		goto b9
	}
ca:
	cN = 1
	goto f
b8:
	bq = bd + 1
	gi = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if gi <= bq {
		goto a
	}
	ak = 2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	gj = *(*int32)(unsafe.Add(a, uint32(w)+28))
	m.StepsLeft = b - 1
	gk = Fn15468(m, l0, c+32, 5)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto b
	}
	if gk != 5 {
		goto a
	}
	E = gj + bq*20
	gm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(E))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = gr
	bd = bq
	goto n
b9:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = dD
	goto ca
bA:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = 0
	m.StepsLeft = b - 1
	gz = Fn14966(m, gy, 16, dG, F, dG, dF)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = gz
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dH != 0 {
		l = dH
		goto c
	}
	goto bB
cb:
	bF = br + 1
	gY = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if bF != gY {
		goto cc
	}
cd:
	gZ = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	Fn24533(m, gZ, bF, 16, 9562)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto b
	}
	cO = 1
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	goto U
bF:
	G = 1
	goto m
bE:
	G = 2
	goto m
bD:
	if bu != dJ {
		bt = bu
		goto bC
	}
	G = bs
	goto m
ce:
	gL = *(*int32)(unsafe.Add(a, uint32(h)))
	dR = gL + (t ^ -1)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ao = 22186304
	ap = 1
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ao)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if gN == bw {
		goto cg
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if gP == bw {
		bx = ap
		goto X
	}
	dS = ap + 2
	if dS != 75 {
		ao = ao + 8
		ap = dS
		goto cf
	}
	goto l
ch:
	if t != 0 {
		goto ce
	}
	gK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gK == 2 {
		goto z
	}
	goto a
J:
	goto ch
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	t = dO
	goto J
bJ:
	an = 1
	goto A
bI:
	an = 2
	goto A
ci:
	by = bx<<2 + 22186304
	x = bx
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if gQ != bw {
		goto l
	}
	if dR == 0 {
		goto ck
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dT == 0 {
		goto cl
	}
	dU = 1
	bA = bz + dU
	aq = t
	bB = dR - dU
	bC = dT
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = 0
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(bB == dV)|(base.B2i32(bC != dW)|base.B2i32(dW == dV)) != 0 {
		dZ = aq
		d0 = bC
		goto cn
	}
	bD = 1
	dX = aq + bD
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dY != 0 {
		bA = bA + bD
		aq = dX
		bB = bB - bD
		bC = dY
		goto cm
	}
	dZ = dX
	d0 = 0
cn:
	d1 = dZ
	d2 = d0
co:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	d3 = d2 - gR
cp:
	if d3 != 0 {
		goto cq
	}
	if x == 75 {
		goto l
	}
	d5 = x - 20
	if 17 < uint32(d5) {
		goto a
	}
	d6 = int32(1) << (uint(d5) % 32)
	if d6&7 == 0 {
		goto cr
	}
	goto cb
X:
	goto ci
cg:
	bx = ap - 1
	goto X
ck:
	d3 = 0
	goto cp
cl:
	d1 = t
	d2 = 0
	goto co
cq:
	d4 = x + 1
	if d4 == 74 {
		goto l
	}
	by = by + 4
	x = d4
	goto cj
cr:
	if d6&212992 == 0 {
		goto a
	}
	bE = br + 1
	gS = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if gS <= bE {
		goto a
	}
	d7 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d7
	d8 = 5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d8
	gT = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	d9 = Fn15468(m, l0, c+32, 4)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto b
	}
	if d9 < 3 {
		goto a
	}
	ar = gT + bE<<4
	gV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ar))) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = gW
	ea = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if x == 37 {
		goto cs
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d9 == 4 {
		goto ct
	}
	eb = 0
cu:
	if x == 34 {
		goto cv
	}
	ec = 0
cw:
	ed = ea
	ee = ec
cx:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ed
	br = bE
	goto l
cs:
	ed = 0
	ee = ea
	goto cx
ct:
	eb = gX
	goto cu
cv:
	ec = eb
	goto cw
cc:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bF
	goto cd
Y:
	n = 0
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	goto Q
aW:
	H = 1
	goto i
aV:
	H = 2
	goto i
aU:
	if bI != eg {
		bH = bI
		goto aT
	}
	H = bG
	goto i
cy:
	hb = *(*int32)(unsafe.Add(a, uint32(i)))
	eo = hb + (u ^ -1)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	av = 22186304
	aw = 1
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(av)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	if hd == bK {
		goto cA
	}
	he = *(*int32)(unsafe.Add(a, uint32(av+4)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if hf == bK {
		bL = aw
		goto Z
	}
	ep = 75
	eq = aw + 2
	if eq != ep {
		av = av + 8
		aw = eq
		goto cz
	}
	ay = ep
L:
	switch ay - 17 {
	case 0, 3:
		goto Y
	default:
		goto F
	}
cB:
	o = 160
	goto e
cC:
	if u != 0 {
		goto cy
	}
	ha = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ha == 2 {
		goto t
	}
	goto cB
G:
	goto cC
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = au
	u = el
	goto G
a0:
	au = 1
	goto u
aZ:
	au = 2
	goto u
cD:
	bM = bL<<2 + 22186304
	bN = bL
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 75
	bO = *(*int32)(unsafe.Add(a, uint32(bM)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if hg != bK {
		ay = er
		goto L
	}
	if eo == 0 {
		goto cF
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if es == 0 {
		goto cG
	}
	et = 1
	bP = bO + et
	ax = u
	bQ = eo - et
	bR = es
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = 0
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if base.B2i32(bQ == eu)|(base.B2i32(bR != ev)|base.B2i32(ev == eu)) != 0 {
		ey = ax
		ez = bR
		goto cI
	}
	bS = 1
	ew = ax + bS
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if ex != 0 {
		bP = bP + bS
		ax = ew
		bQ = bQ - bS
		bR = ex
		goto cH
	}
	ey = ew
	ez = 0
cI:
	eA = ey
	eB = ez
cJ:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	eC = eB - hh
cK:
	if eC == 0 {
		goto cL
	}
	eD = bN + 1
	if eD != 74 {
		bM = bM + 4
		bN = eD
		goto cE
	}
	ay = er
	goto L
Z:
	goto cD
cA:
	bL = aw - 1
	goto Z
cF:
	eC = 0
	goto cK
cG:
	eA = u
	eB = 0
	goto cJ
cL:
	ay = bN
	goto L
	goto Y
}
func Fn15505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cJ, b, d, a6, cK, cL, cM, cN, cO, cP, p, ag, cQ, cR, a7, cS int32
	var cT, u, a8, cU, cV, cW, v, cX, cY, a9, ba, q, e, w, cZ, ah int32
	var ai, c0, x, aj, c1, y, bb, bc, z, ak, bd, al, be, bf, bg, A int32
	var am, c2, bh, bi, an, bj, bk, B, C, l, ao, D, ap, c3, E, F int32
	var bl, aq, ar, bm, bn, bo, G, c4, as, c5, bp, bq, at, br, bs, H int32
	var I, r, bt, J, g, bu, bv, c6, c7, bw, c8, c9, au, da, db, bx int32
	var by, bz, dc, dd, de, av, df, dg, bA, bB, aw, ax, bC, K, ay, dh int32
	var di, L, dj, bD, bE, f, az, aA, dk, aB, aC, dl, N, aD, dm, O int32
	var bF, bG, P, aE, bH, aF, bI, bJ, aG, bK, dn, do, bL, aH, Q, aI int32
	var dp, R, S, bM, aJ, aK, bN, bO, aL, dq, bP, dr, ds, bQ, T, dt int32
	var bR, bS, bT, du, dv, bU, dw, dx, bV, bW, dy, bX, bY, bZ, aM, aN int32
	var j, b0, b1, h, b2, aO, U, i, b3, V, b4, W, b5, aP, X, b6 int32
	var b7, b8, k, n, aQ, dz, dA, b9, dB, aR, dC, dD, dE, s, ca, cb int32
	var dF, dG, aS, aT, aU, dH, aV, cc, cd, ce, dI, dJ, aW, aX, aY, dK int32
	var aZ, cf, cg, ch, Y, a0, a1, ci, dL, Z, cj, dM, t, dN, ck, dO int32
	var cl, dP, cm, dQ, cn, o, co, cp, aa, cq, dR, ab, a2, dS, dT, ac int32
	var ad, dU, dV, cr, cs, dW, dX, dY, a3, ct, dZ, d0 int32
	var a4, d1, d2, d3, cu, cv, cw, cx, cy, cz, cA, d4, cB, cC, d5, a5 int64
	var cD, ae, cE, cF, d6, cG, af, cH, cI, d7 int64
	_, _ = c0, dl
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l5 != 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+12)))
	if cK != 0 {
		goto l
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = a4
	cL = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	m.StepsLeft = c - 1
	Fn15505(m, a6, l1, l2, b+48, l4, 1)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto m
	}
l:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if cN != 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = cO + cP
	if 97 <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p
	cT = 257
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(cT)
	u = int32(uint32(p+7) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = u
	if p == 0 {
		goto n
	}
	if u != 0 {
		goto D
	}
E:
	a8 = u + l3 + 15
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cV = cU & (int32(-1) << (uint((0-p)&7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cV)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d3
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(cX) < uint32(v) {
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+249)))
	if cY != 0 {
		goto F
	}
G:
	if v != 0 {
		goto H
	}
	if l5 == 0 {
		goto I
	}
J:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bT == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < du {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+bT*20+16)))
	if 0 <= dv {
		goto p
	}
o:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a5
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	m.StepsLeft = c - 1
	Fn15513(m, l0, b+24, b)
	a = m.M
	c = m.StepsLeft
p:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(dx)+16)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bW == bV {
		goto c
	}
	bZ = bW
	aM = l0 + 8
K:
	aN = l0 + 28
	j = 0
	b0 = bZ
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = j + 1
	h = aN + j*20
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = b2 & 12
	if aO != 0 {
		goto M
	}
	U = j
N:
	i = aN + U*20
	if b2&16 != 0 {
		goto q
	}
	b3 = 65536
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = 65535
	W = V & b4
	b5 = b3 - W
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = aP & b4
	b6 = b3 - X
	if uint32(b5) < uint32(b6) {
		goto O
	}
	b7 = b6
P:
	if X != 0 {
		goto Q
	}
	b8 = 0
R:
	if W != 0 {
		goto S
	}
	k = 0
T:
	if uint32(W) < uint32(X) {
		goto U
	}
	n = X
V:
	aQ = 0 - n
	if uint32(U) < uint32(b0-1) {
		goto W
	}
X:
	if j == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if dA <= V-n-32768 {
		goto r
	}
	s = k
d:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s + V
	if aO == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s + aP
q:
	if j == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if ca == cb {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(h-8)))
	aS = dF - dG
	aT = ca - cb
	aU = 0
	cD = base.I64_extend_i32_s(aT)
	dH = base.B2i32(aT < aU)
	if aT < aU {
		goto Y
	}
	ae = cD
Z:
	if ae == 0 {
		goto aa
	}
	cE = base.I64_extend_i32_s(aS)
	if aS < 0 {
		goto ab
	}
	cF = cE
ac:
	d6 = base.I64_div_u_s(cF<<16+int64(uint64(ae)>>1), ae)
	aV = base.I32_wrap_i64(d6)
ad:
	if base.B2i32(aS < 0)^dH != 0 {
		goto ae
	}
	cc = aV
af:
	*(*int32)(unsafe.Add(a, uint32(h-4))) = cc
s:
	if aO != 0 {
		goto ag
	}
	cg = j
ah:
	ch = cg + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ch) < uint32(Y) {
		j = ch
		b0 = Y
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if a1 != 0 {
		goto ai
	}
aj:
	if l5|base.B2i32(Y == 0) != 0 {
		goto c
	}
	o = l0 + 28
	co = Y
	cp = 0
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa&32 == 0 {
		goto al
	}
	a3 = co
am:
	ct = cp + 1
	if uint32(ct) < uint32(a3) {
		o = o + 20
		co = a3
		cp = ct
		goto ak
	}
c:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(dZ)
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(d0)
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
m:
	m.StepsLeft = c
	return
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag == 0 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cQ != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 18
t:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cR == 0 {
		goto b
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(a7)
	cS = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a7
	goto b
D:
	base.MemoryFill(m, l3+16, int32(255), u)
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	a9 = b + 24
	m.StepsLeft = c - 1
	Fn15513(m, l0, d+288, a9)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn15513(m, l0, a9, d+268)
	a = m.M
	c = m.StepsLeft
	goto G
I:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bY == bX {
		goto c
	}
	bZ = bY
	aM = l0 + 8
	goto K
H:
	ba = b - -64
	q = ba
	e = 0
	w = 128
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w&cZ == 0 {
		goto e
	}
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c0 = base.B2i32(uint32(e) < uint32(ai))
	if uint32(e) < uint32(ai) {
		y = e
		goto f
	}
	x = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj == x {
		y = x
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c1 != 0 {
		y = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 130
	y = x
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = bb + bc*y
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	al = ak - bd
	if al == -1376256 {
		goto ao
	}
	if al == -1310720 {
		goto ap
	}
	if al < 0 {
		goto aq
	}
	bf = bd
ar:
	bg = bf
	A = 4
as:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	am = l4 + bg
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if c2 == 0 {
		an = am
		bj = A
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	bi = A | 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	B = am
	C = bh
	l = bi
at:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(ai) {
		E = e
		goto g
	}
	D = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ap == D {
		E = D
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c3 != 0 {
		E = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 130
	E = D
g:
	F = bb + E*bc
	bl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ar = bl - aq
	if ar == -1310720 {
		goto au
	}
	if ar == -1376256 {
		goto av
	}
	if ar < 0 {
		goto aw
	}
	bn = bl
ax:
	bo = bn
	G = 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+232))
	as = l4 + bo + c4<<1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c5 == 0 {
		at = as
		br = G
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	bq = G | 16
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	H = as
	I = bp
	r = bq
az:
	if (l|r)&16 != 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if bt == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+260))
	g = d + 324
	bu = bt
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = g - 16
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c6 != 0 {
		goto aB
	}
	if r&10 == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if H < bz-J {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if dc+J < H {
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+248)))
	if dd != 0 {
		goto aC
	}
	av = (I + 32768) & -65536
	df = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if H-bz < df {
		aw = av
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g-4)))
	bA = dg + 65536
	if bA < av {
		goto aD
	}
	bB = bA
aE:
	aw = bB
x:
	ax = aw - I
	if l == 0 {
		ay = ax
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l | 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + C
	ay = ax
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = r | 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + I
w:
	m.StepsLeft = c - 1
	Fn15513(m, l0, b+24, b)
	a = m.M
	c = m.StepsLeft
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	di = dh & (w ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(di)
e:
	L = 7
	dj = base.B2i32(e&L == L)
	if e&L == L {
		goto aF
	}
	bD = int32(uint32(w)>>1) & 127
aG:
	bE = e + 1
	if bE != v {
		q = dj + q
		e = bE
		w = bD
		goto an
	}
	if l5 != 0 {
		goto J
	}
	f = 0
	az = 128
	aA = ba
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if az&dk != 0 {
		goto aI
	}
aJ:
	T = 7
	dt = base.B2i32(f&T == T)
	if f&T == T {
		goto aK
	}
	bR = int32(uint32(az)>>1) & 127
aL:
	bS = f + 1
	if v != bS {
		f = bS
		az = bR
		aA = dt + aA
		goto aH
	}
	goto p
u:
	cw = base.I64_extend_i32_s(an) * base.I64_extend_i32_s(ah)
	bk = base.I32_wrap_i64(int64(uint64(cw+cw>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	B = an
	C = bk
	l = bj
	goto at
ao:
	bg = ak
	A = 1
	goto as
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	an = l4
	bj = be
	goto u
aq:
	bf = ak
	goto ar
v:
	cy = base.I64_extend_i32_s(at) * base.I64_extend_i32_s(ao)
	bs = base.I32_wrap_i64(int64(uint64(cy+cy>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	H = at
	I = bs
	r = br
	goto az
au:
	bo = aq
	G = 2
	goto ay
av:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	at = l4
	br = bm
	goto v
aw:
	bn = aq
	goto ax
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l | 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if r == 0 {
		goto w
	}
	ay = K - C
	goto y
h:
	goto aM
a:
	bC = bu - 1
	if bC != 0 {
		g = g + 20
		bu = bC
		goto aA
	}
	goto e
aB:
	if l&5 == 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if B < c7-J {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if bw+J < B {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+248)))
	if c8 != 0 {
		goto aN
	}
	au = (C + 32768) & -65536
	da = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if bw-B < da {
		K = au
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(g-4)))
	bx = db - 65536
	if au < bx {
		goto aO
	}
	by = bx
aP:
	K = by
	goto h
aN:
	c9 = *(*int32)(unsafe.Add(a, uint32(g-4)))
	K = c9
	goto h
aO:
	by = au
	goto aP
aC:
	de = *(*int32)(unsafe.Add(a, uint32(g-4)))
	aw = de
	goto x
aD:
	bB = av
	goto aE
aF:
	bD = 128
	goto aG
aI:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dl = base.B2i32(uint32(f) < uint32(aC))
	if uint32(f) < uint32(aC) {
		O = f
		goto i
	}
	N = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aD == N {
		O = N
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dm != 0 {
		O = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 130
	O = N
i:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = bF + bG*O
	aE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = aE - bH
	if aF == -1376256 {
		goto aQ
	}
	if aF == -1310720 {
		goto aR
	}
	if aF < 0 {
		goto aS
	}
	bI = bH
aT:
	bJ = bI
	aG = 4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	bK = l4 + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dn == 0 {
		bL = bK
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG | 16
aV:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < uint32(aC) {
		R = f
		goto j
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aI == Q {
		R = Q
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dp != 0 {
		R = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 130
	R = Q
j:
	S = bF + R*bG
	bM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aK = bM - aJ
	if aK == -1310720 {
		goto aW
	}
	if aK == -1376256 {
		goto aX
	}
	if aK < 0 {
		goto aY
	}
	bN = bM
aZ:
	bO = bN
	aL = 8
a0:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	dq = *(*int32)(unsafe.Add(a, uint32(d)+232))
	bP = l4 + bO + dq<<1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dr == 0 {
		bQ = bP
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(b))) = aL | 16
a1:
	m.StepsLeft = c - 1
	Fn15513(m, l0, b+24, b)
	a = m.M
	c = m.StepsLeft
	goto aJ
z:
	cA = base.I64_extend_i32_s(bL) * base.I64_extend_i32_s(aB)
	d4 = int64(uint64(cA+cA>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(d4)
	goto aV
aQ:
	bJ = aE
	aG = 1
	goto aU
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	bL = l4
	goto z
aS:
	bI = aE
	goto aT
A:
	cC = base.I64_extend_i32_s(bQ) * base.I64_extend_i32_s(aH)
	d5 = int64(uint64(cC+cC>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(d5)
	goto a1
aW:
	bO = aJ
	aL = 2
	goto a0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bQ = l4
	goto A
aY:
	bN = aJ
	goto aZ
aK:
	bR = 128
	goto aL
M:
	U = b1
	goto N
O:
	b7 = b5
	goto P
Q:
	b8 = b7
	goto R
S:
	k = b8
	goto T
U:
	n = W
	goto V
a2:
	if j != 0 {
		goto a3
	}
a4:
	if uint32(n) <= uint32(k) {
		s = aQ
		goto d
	}
	aR = aQ
a5:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(i+20))))
	if dC&16 == 0 {
		goto a6
	}
a7:
	s = aR
	goto d
W:
	dz = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if dz < k+aP+32768 {
		goto a2
	}
	goto X
r:
	if uint32(n) < uint32(k) {
		goto a8
	}
	b9 = k
a9:
	s = b9
	goto d
a8:
	b9 = aQ
	goto a9
a3:
	dB = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if V-n-32768 < dB {
		aR = 0
		goto a5
	}
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k - aR
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.StepsLeft = c - 1
	Fn15510(m, dD, b+24)
	a = m.M
	c = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto m
	}
	goto a7
Y:
	ae = 0 - cD
	goto Z
aa:
	aV = 2147483647
	goto ad
ab:
	cF = 0 - cE
	goto ac
ae:
	cc = aU - aV
	goto af
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if cd != ce {
		goto ba
	}
bb:
	cg = b1
	goto ah
ba:
	dI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aW = dI - dJ
	aX = cd - ce
	aY = 0
	cG = base.I64_extend_i32_s(aX)
	dK = base.B2i32(aX < aY)
	if aX < aY {
		goto bc
	}
	af = cG
bd:
	if af == 0 {
		goto be
	}
	cH = base.I64_extend_i32_s(aW)
	if aW < 0 {
		goto bf
	}
	cI = cH
bg:
	d7 = base.I64_div_u_s(cI<<16+int64(uint64(af)>>1), af)
	aZ = base.I32_wrap_i64(d7)
bh:
	if base.B2i32(aW < 0)^dK != 0 {
		goto bi
	}
	cf = aZ
bj:
	*(*int32)(unsafe.Add(a, uint32(i-4))) = cf
	goto bb
bc:
	af = 0 - cG
	goto bd
be:
	aZ = 2147483647
	goto bh
bf:
	cI = 0 - cH
	goto bg
bi:
	cf = aY - aZ
	goto bj
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	Z = dL + ci*(a1-1)
	cj = a1
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = aN + dM*20
	dN = *(*int32)(unsafe.Add(a, uint32(t+32)))
	ck = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cl = ck + dO
	if dN < cl+32768 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cl
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dP&12 == 0 {
		goto B
	}
	cm = t - 8
	dQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dQ + ck
B:
	cn = cj - 1
	if cn != 0 {
		Z = Z + (0 - ci)
		cj = cn
		goto bk
	}
	goto aj
al:
	cq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cq) < uint32(dR) {
		ac = aa
		ad = cq
		goto k
	}
	ab = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == ab {
		ac = aa
		ad = ab
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dS != 0 {
		ac = aa
		ad = ab
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 130
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = dT
	ad = ab
k:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cr = dU + dV*ad
	if ac&10 != 0 {
		goto bl
	}
	cs = 12
bm:
	dW = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(cr+cs))) = dW
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a3 = dY
	goto am
bl:
	cs = 16
	goto bm
}
func Fn18979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, au, n, bu, dr, o, ds, X, av, dt, H, du, bv, dv, dw, dx int32
	var dy, dz, I, dA, dB, dC, dD, dE, dF, Y, dG, bw, dH, dI, dJ, dK int32
	var dL, dM, dN, bx, dO, J, dP, D, dQ, aw, ax, dR, dS, dT, dU, dV int32
	var by, dW, bz, dX, E, dY, c, dZ, bA, d0, Z, d1, d2, d3, aa, d4 int32
	var ab, ay, bB, bC, az, bD, bE, aA, bF, bG, aB, bH, bI, aC, bJ, aD int32
	var aE, bK, bL, aF, bM, bN, v, y, w, K, d5, aG, ac, ad, aH, bO int32
	var aI, bP, bQ, aJ, ae, aK, af, bR, bS, bT, aL, aM, ag, bU, aN, bV int32
	var bW, aO, x, z, d6, d7, d8, d9, A, aP, bX, aQ, aR, aS, ah, bY int32
	var aT, aU, ea, bZ, b0, aV, b1, b2, aW, b3, b4, b5, aX, b6, B, F int32
	var ai, b7, b8, b9, aY, ca, cb, aZ, aj, cc, a0, ak, al, a1, cd, ce int32
	var cf, cg, eb, ec, ed, e, ch, ci, f, ee, ef, eg, eh, ei, ej, s int32
	var ek, a2, el, a3, em, en, d, C, eo, ep, eq, g, er, a4, es, am int32
	var cj, ck, et, cl, eu, cm, ev, cn, a5, ew, a6, co, ex, cp, ey, ez int32
	var cq, eA, L, cr, eB, cs, eC, ct, a7, eD, a8, cu, eE, cv, eF, eG int32
	var cw, eH, N, p, eI, a9, eJ, an, cx, cy, eK, i, eL, ba, eM, bb int32
	var eN, eO, cz, cA, eP, eQ, cB, cC, eR, eS, eT, eU, eV, j, eW, bc int32
	var eX, ao, cD, cE, eY, cF, eZ, cG, cH, e0, cI, bd, e1, be, cJ, e2 int32
	var cK, e3, e4, cL, e5, O, ap, e6, cM, cN, e7, cO, bf, e8, P, cP int32
	var e9, cQ, fa, fb, cR, fc, aq, Q, cS, q, fd, bg, fe, ar, cT, cU int32
	var ff, k, fg, bh, fh, bi, fi, fj, cV, cW, fk, fl, cX, cY, fm, fn int32
	var fo, cZ, fp, fq, fr, fs, ft, fu, fv, fw, h, fx, bj, fy, as, c0 int32
	var c1, fz, c2, fA, c3, fB, c4, bk, fC, bl, c5, fD, c6, fE, fF, c7 int32
	var fG, R, c8, fH, c9, fI, da, bm, fJ, bn, db, fK, dc, fL, fM, dd int32
	var fN, S, fO, fP, r, fQ, bo, fR, at, de, df, fS, l, fT, bp, fU int32
	var bq, fV, fW, dg, dh, fX, fY, di, dj, fZ, f0, f1, f2, f3, t, f4 int32
	var br, f5, bs, f6, G, f7, f8, f9, ga, gb, T, gc, gd, ge, gf, gg int32
	var gh, gi, gj, U, dk, gk, dl, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var dm, gv, gw, gx, gy, gz, gA, dn, gB, do, V, gC, gD, gE, dp, gF int32
	var W, gG int32
	var dq, bt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dw, dD, dM, eS, eU, fn, fp, fr, fO, f0, f2, gc, ge, gg, gi, gr
	_ = gC
	u = 0
	switch l1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
v:
	m.StepsLeft = b
	return 0
l:
	n = *(*int32)(unsafe.Add(a, uint32(au+l2<<2)))
	bu = 0
	dr = m.G0
	o = dr - 144
	m.G0 = o
	ds = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ds <= bu {
		goto G
	}
	dp = bu
H:
	m.G0 = o + 144
	gF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < gF {
		goto v
	}
	m.StepsLeft = b - 1
	W = Fn17078(m, 12)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if W != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto v
F:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 55399680
	goto l
E:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 55399668
	goto l
D:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 55399656
	goto l
G:
	X = o + 80
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	if av == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	dt = Fn24553(m, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dt
K:
	dq = *(*int64)(unsafe.Add(a, uint32(X)))
	H = o + 88
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(H))) = o + 97
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(o)+140)) = bv
	dv = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(bv)
	m.StepsLeft = b - 1
	dw = Fn17147(m, H, base.I32_wrap_i64(dq), base.I32_wrap_i64(int64(uint64(dq)>>32)), l3)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dy = Fn17146(m, H, 58, l3)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	I = o + 72
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	if n == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	dA = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dA
M:
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	dD = Fn17147(m, dy, dB, dC, l3)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Y = Fn17184(m, o+8, dF, -1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bw = 57647600
	dH = *(*int32)(unsafe.Add(a, _consts[51]))
	if dH != 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, _consts[51]))
	if dI != 0 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if dJ == 0 {
		goto N
	}
O:
	dL = *(*int32)(unsafe.Add(a, _consts[51]))
	if dL != 0 {
		goto m
	}
	dM = 57644176
	dN = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bw
	*(*int32)(unsafe.Add(a, _consts[54])) = dN
	*(*int32)(unsafe.Add(a, _consts[51])) = bw
m:
	bx = *(*int32)(unsafe.Add(a, _consts[55]))
	if bx != 0 {
		goto P
	}
	dO = m.G0
	J = dO - 16
	m.G0 = J
	dP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dP {
		goto w
	}
	m.StepsLeft = b - 1
	D = Fn17078(m, 56)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if D != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
w:
	m.G0 = J + 16
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dU {
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, _consts[55]))
	by = dV
S:
	dW = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = b - 1
	bz = Fn17308(m, dW, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bz != 0 {
		V = bz
		goto e
	}
	E = 0
	dY = m.G0
	c = dY - 320
	m.G0 = c
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	bA = Fn17420(m, E, dZ, l3)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn17422(m, bA, 8573179, bA, l3)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d2 {
		goto T
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = bt
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 55399080
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = bt
	*(*int64)(unsafe.Add(a, uint32(c)+308)) = bt
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+316)) = uint8(d4)
	ab = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	ay = 24
	if (c^n)&3 != 0 {
		goto U
	}
	if n&3 == 0 {
		goto V
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bB)
	if bB == 0 {
		goto W
	}
	bC = 1
	az = c + bC
	bD = 23
	bE = 0
	aA = n + bC
	if base.B2i32(aA&3 == bE)|0 == bE {
		goto X
	}
	v = bD
	y = aA
	w = az
	K = 1
f:
	if K == 0 {
		aO = w
		goto x
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if d5 == 0 {
		goto Y
	}
	if uint32(v) < 4 {
		ae = v
		aK = y
		af = w
		goto y
	}
	aG = v
	ac = y
	ad = w
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	bO = -2139062144
	if (16843008-aH|aH)&bO != bO {
		bR = aG
		bS = ac
		bT = ad
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH
	aI = 4
	bP = ad + aI
	bQ = ac + aI
	aJ = aG - aI
	if 3 < uint32(aJ) {
		aG = aJ
		ac = bQ
		ad = bP
		goto Z
	}
	ae = aJ
	aK = bQ
	af = bP
y:
	if ae == 0 {
		aO = af
		goto x
	}
	bR = ae
	bS = aK
	bT = af
aa:
	aL = bR
	aM = bS
	ag = bT
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bU)
	if bU == 0 {
		goto ac
	}
	aN = 1
	bV = ag + aN
	bW = aL - aN
	if bW != 0 {
		aL = bW
		aM = aM + aN
		ag = bV
		goto ab
	}
	aO = bV
x:
	x = 0
	z = aO
c:
	if x != 0 {
		goto ad
	}
ae:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d6)
	m.StepsLeft = b - 1
	Fn17426(m, Z, c, c+32, l3)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d8 {
		goto g
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+292)))
	if d9 == 0 {
		goto g
	}
	A = c + 292
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aP == 0)|base.B2i32(aP != bX) != 0 {
		aT = aP
		aU = bX
		goto z
	}
	aQ = c + 1
	aR = c + 293
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ah == 0 {
		aT = ah
		aU = aS
		goto z
	}
	bY = 1
	if ah == aS {
		aQ = aQ + bY
		aR = aR + bY
		goto ag
	}
	aT = ah
	aU = aS
z:
	if aT-aU == 0 {
		goto g
	}
	if (A^c)&3 != 0 {
		goto ah
	}
	if A&3 == 0 {
		B = A
		F = c
		goto h
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bZ)
	if bZ == 0 {
		goto d
	}
	b0 = c + 1
	aV = c + 293
	if aV&3 == 0 {
		goto ai
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(b1)
	if b1 == 0 {
		goto d
	}
	b2 = c + 2
	aW = c + 294
	if aW&3 == 0 {
		goto aj
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b3)
	if b3 == 0 {
		goto d
	}
	b4 = 3
	b5 = c + b4
	aX = c + 295
	if aX&b4 == 0 {
		goto ak
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(b6)
	if b6 == 0 {
		goto d
	}
	B = c + 296
	F = c + 4
h:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	b7 = -2139062144
	if (16843008-ai|ai)&b7 != b7 {
		a0 = B
		ak = ai
		al = F
		goto A
	}
	b8 = B
	b9 = ai
	aY = F
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b9
	ca = 4
	cb = aY + ca
	aZ = b8 + ca
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cc = -2139062144
	if (16843008-aj|aj)&cc == cc {
		b8 = aZ
		b9 = aj
		aY = cb
		goto al
	}
	a0 = aZ
	ak = aj
	al = cb
A:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ak)
	if ak&255 == 0 {
		goto d
	}
	a1 = a0 + 1
	cd = al
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 1
	cf = cd + ce
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(cg)
	if cg != 0 {
		a1 = a1 + ce
		cd = cf
		goto am
	}
d:
	m.StepsLeft = b - 1
	Fn17426(m, Z, c, c+32, l3)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ec {
		goto g
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+292)))
	if ed != 0 {
		goto af
	}
g:
	e = c + 228
	ch = c + 164
	ci = c + 100
	f = c + 36
	m.StepsLeft = b - 1
	Fn17403(m, Z)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ef {
		T = E
		goto i
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if uint32(eg) < 32 {
		goto n
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+104)))
	if uint32(eh) < 32 {
		goto n
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c)+168)))
	if uint32(ei) < 32 {
		goto n
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c)+232)))
	if 31 < uint32(ej) {
		goto an
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	T = E
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 55399080
	m.StepsLeft = b - 1
	gc = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ge = Fn17192(m, ch)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gg = Fn17192(m, ci)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gi = Fn17192(m, f)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	U = T
ao:
	m.G0 = c + 320
	dk = 0
	gk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dk < gk {
		V = dk
		goto e
	}
	dl = 57647600
	gl = *(*int32)(unsafe.Add(a, _consts[51]))
	if gl != 0 {
		goto o
	}
	gm = *(*int32)(unsafe.Add(a, _consts[51]))
	if gm != 0 {
		goto o
	}
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if gn == 0 {
		goto ap
	}
aq:
	gq = *(*int32)(unsafe.Add(a, _consts[51]))
	if gq != 0 {
		goto o
	}
	gr = 57644176
	gs = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dl
	*(*int32)(unsafe.Add(a, _consts[54])) = gs
	*(*int32)(unsafe.Add(a, _consts[51])) = dl
o:
	gt = *(*int32)(unsafe.Add(a, _consts[55]))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	m.StepsLeft = b - 1
	dm = Fn17308(m, gu, Y)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if dm != 0 {
		goto ar
	}
	gz = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn17793(m, gz, Y, U, l3)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dn = 0
	gB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gB <= dn {
		goto as
	}
	do = dn
at:
	V = do
e:
	m.StepsLeft = b - 1
	gC = Fn17192(m, Y)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17560(m, o+88)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dp = V
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 0
	goto K
a:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	goto M
N:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	dK = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(dK)
	goto O
R:
	V = 0
	goto e
P:
	by = bx
	goto S
Q:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aw
	ax = D + 4
	m.StepsLeft = b - 1
	Fn17301(m, ax, 10863, 10742, aw, J+12)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if dS <= 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, _consts[55])) = D
	dT = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(dT)+20)) = 11568
	m.StepsLeft = b - 1
	Fn17096(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[56])) = 10915
	*(*int32)(unsafe.Add(a, _consts[57])) = 11569
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 10741
	goto av
T:
	m.StepsLeft = b - 1
	Fn17403(m, Z)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	U = E
	goto ao
U:
	ae = ay
	aK = n
	af = c
	goto y
V:
	v = ay
	y = n
	w = c
	K = 1
	goto f
W:
	x = ay
	z = c
	goto c
X:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bF)
	if bF == 0 {
		x = bD
		z = az
		goto c
	}
	bG = 2
	aB = c + bG
	bH = 22
	bI = 0
	aC = n + bG
	if base.B2i32(aC&3 == bI)|0 != bI {
		v = bH
		y = aC
		w = aB
		K = 1
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bJ)
	if bJ == 0 {
		x = bH
		z = aB
		goto c
	}
	aD = 3
	aE = c + aD
	bK = 21
	bL = 0
	aF = n + aD
	if base.B2i32(aF&aD == bL)|0 != bL {
		v = bK
		y = aF
		w = aE
		K = 1
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bM)
	if bM == 0 {
		x = bK
		z = aE
		goto c
	}
	bN = 4
	v = 20
	y = n + bN
	w = c + bN
	K = 1
	goto f
Y:
	x = v
	z = w
	goto c
ac:
	x = aL
	z = ag
	goto c
ad:
	base.MemoryFill(m, z, int32(0), x)
	goto ae
ah:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a0 = A
	ak = ea
	al = c
	goto A
ai:
	B = aV
	F = b0
	goto h
aj:
	B = aW
	F = b2
	goto h
ak:
	B = aX
	F = b5
	goto h
an:
	m.StepsLeft = b - 1
	s = Fn17078(m, 144)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if s == 0 {
		goto aw
	}
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, s+4, ci, a2, a2, l3)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+80)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, s+72, ch, a3, a3, l3)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = m.G0
	d = en - 240
	m.G0 = d
	C = l0 + 4
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch eo - 101 {
	case 0:
		goto ax
	default:
	case 3:
		goto ay
	case 4:
		goto az
	}
b:
	m.StepsLeft = b - 1
	t = Fn17078(m, 140)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if t == 0 {
		goto aA
	}
	br = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(t))) = 55399516
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, t+4, f, br, br, l3)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+80)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, t+72, e, bs, bs, l3)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	G = t
j:
	m.G0 = d + 240
	*(*int32)(unsafe.Add(a, uint32(s)+140)) = G
	if G != 0 {
		goto B
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f7 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
B:
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f8 <= 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	f9 = Fn18974(m, s)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, f9)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	T = E
	goto i
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	T = E
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 55399580
	h = d + 176
	fx = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(h))) = 23198628
	bj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bj == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	as = Fn17119(m, bj)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if as <= 1023 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as
	c1 = c0 | -32
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bj
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = as + 1
aF:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fz
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if c2&1 != 0 {
		goto aG
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if c3&1 != 0 {
		R = u
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c4 = base.I32_extend16_s(c2)
	if c4 < 0 {
		goto aH
	}
	bk = c4 >> 5
aI:
	fC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = base.I32_extend16_s(c3)
	if bl < 0 {
		goto aJ
	}
	c5 = bl >> 5
aK:
	if bk != c5 {
		R = u
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bl&2 != 0 {
		goto aL
	}
	c6 = fD
aM:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fF&2 != 0 {
		goto aN
	}
	c7 = fE
aO:
	m.StepsLeft = b - 1
	fG = Fn24540(m, c7, c6, bk<<1)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(base.B2i32(fG == 0) != 0)
p:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if c8&1 != 0 {
		goto aP
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if c9&1 != 0 {
		S = u
		goto q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = base.I32_extend16_s(c8)
	if da < 0 {
		goto aQ
	}
	bm = da >> 5
aR:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = base.I32_extend16_s(c9)
	if bn < 0 {
		goto aS
	}
	db = bn >> 5
aT:
	if bm != db {
		S = u
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bn&2 != 0 {
		goto aU
	}
	dc = fK
aV:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if fM&2 != 0 {
		goto aW
	}
	dd = fL
aX:
	m.StepsLeft = b - 1
	fN = Fn24540(m, dd, dc, bm<<1)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(base.B2i32(fN == 0) != 0)
q:
	if R|S == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 55399598
	r = d + 108
	fQ = 8
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(r))) = 23198628
	bo = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bo == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	at = Fn17119(m, bo)
	a = m.M
	b = m.StepsLeft
	de = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if at <= 1023 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	df = de | -32
a1:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bo
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = at + 1
a2:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fS
	m.StepsLeft = b - 1
	l = Fn17078(m, 280)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if l != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	f0 = Fn17192(m, r)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f2 = Fn17192(m, h)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	G = l
	goto j
az:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if fv != 119 {
		goto b
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if fw != 0 {
		goto b
	}
	goto C
ay:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ft != 101 {
		goto b
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if fu == 0 {
		goto C
	}
	goto b
ax:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ep != 115 {
		goto b
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if eq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 55399328
	g = d + 176
	er = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23198628
	a4 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if a4 == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	am = Fn17119(m, a4)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if am <= 1023 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	ck = cj | -32
a7:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a4
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am + 1
a8:
	et = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = et
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cl&1 != 0 {
		goto a9
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cm&1 != 0 {
		L = u
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = base.I32_extend16_s(cl)
	if cn < 0 {
		goto ba
	}
	a5 = cn >> 5
bb:
	ew = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = base.I32_extend16_s(cm)
	if a6 < 0 {
		goto bc
	}
	co = a6 >> 5
bd:
	if a5 != co {
		L = u
		goto r
	}
	ex = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a6&2 != 0 {
		goto be
	}
	cp = ex
bf:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ez&2 != 0 {
		goto bg
	}
	cq = ey
bh:
	m.StepsLeft = b - 1
	eA = Fn24540(m, cq, cp, a5<<1)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(base.B2i32(eA == 0) != 0)
r:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cr&1 != 0 {
		goto bi
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if cs&1 != 0 {
		N = u
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = base.I32_extend16_s(cr)
	if ct < 0 {
		goto bj
	}
	a7 = ct >> 5
bk:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = base.I32_extend16_s(cs)
	if a8 < 0 {
		goto bl
	}
	cu = a8 >> 5
bm:
	if a7 != cu {
		N = u
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a8&2 != 0 {
		goto bn
	}
	cv = eE
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if eG&2 != 0 {
		goto bp
	}
	cw = eF
bq:
	m.StepsLeft = b - 1
	eH = Fn24540(m, cw, cv, a7<<1)
	a = m.M
	b = m.StepsLeft
	N = base.B2i32(base.B2i32(eH == 0) != 0)
s:
	if L|N != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 55399540
	j = d + 108
	eW = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(j))) = 23198628
	bc = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if bc == 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	ao = Fn17119(m, bc)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if ao <= 1023 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	cE = cD | -32
bu:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bc
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ao + 1
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eY
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cF&1 != 0 {
		goto bw
	}
	cG = 0
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cH&1 != 0 {
		O = cG
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = base.I32_extend16_s(cF)
	if cI < 0 {
		goto bx
	}
	bd = cI >> 5
by:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	be = base.I32_extend16_s(cH)
	if be < 0 {
		goto bz
	}
	cJ = be >> 5
bA:
	if bd != cJ {
		O = cG
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if be&2 != 0 {
		goto bB
	}
	cK = e2
bC:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if e4&2 != 0 {
		goto bD
	}
	cL = e3
bE:
	m.StepsLeft = b - 1
	e5 = Fn24540(m, cL, cK, bd<<1)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(base.B2i32(e5 == 0) != 0)
t:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ap&1 != 0 {
		goto bF
	}
	cM = 0
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cN&1 != 0 {
		aq = ap
		Q = cM
		goto u
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = base.I32_extend16_s(ap)
	if cO < 0 {
		goto bG
	}
	bf = cO >> 5
bH:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = base.I32_extend16_s(cN)
	if P < 0 {
		goto bI
	}
	cP = P >> 5
bJ:
	if bf != cP {
		aq = P
		Q = cM
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if P&2 != 0 {
		goto bK
	}
	cQ = e9
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if fb&2 != 0 {
		goto bM
	}
	cR = fa
bN:
	m.StepsLeft = b - 1
	fc = Fn24540(m, cR, cQ, bf<<1)
	a = m.M
	b = m.StepsLeft
	aq = P
	Q = base.B2i32(base.B2i32(fc == 0) != 0)
u:
	cS = Q | O
	if cS != 0 {
		goto bO
	}
	cZ = aq
bP:
	m.StepsLeft = b - 1
	fp = Fn17192(m, j)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fr = Fn17192(m, g)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if cS == 0 {
		goto b
	}
	G = cZ
	goto j
a5:
	es = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(es)
	goto a8
a6:
	ck = cj&31 | am<<5
	goto a7
a9:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	L = eu & 1
	goto r
ba:
	a5 = ev
	goto bb
bc:
	co = ew
	goto bd
be:
	cp = d + 182
	goto bf
bg:
	cq = c + 42
	goto bh
bi:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	N = eB & 1
	goto s
bj:
	a7 = eC
	goto bk
bl:
	cu = eD
	goto bm
bn:
	cv = d + 182
	goto bo
bp:
	cw = c + 234
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 55399348
	p = d + 108
	eI = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23198628
	a9 = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if a9 == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	an = Fn17119(m, a9)
	a = m.M
	b = m.StepsLeft
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if an <= 1023 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = an
	cy = cx | -32
bS:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a9
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = an + 1
bT:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	m.StepsLeft = b - 1
	i = Fn17078(m, 280)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if i != 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	eS = Fn17192(m, p)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eU = Fn17192(m, g)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	G = i
	goto j
bQ:
	eJ = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eJ)
	goto bT
bR:
	cy = cx&31 | an<<5
	goto bS
bU:
	ba = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(i))) = 55399516
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, i+4, f, ba, ba, l3)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+80)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, i+72, e, bb, bb, l3)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+152)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = 11570
	*(*int32)(unsafe.Add(a, uint32(i))) = 55399376
	if L != 0 {
		goto bW
	}
	cz = f
bX:
	cA = 2
	m.StepsLeft = b - 1
	Fn18962(m, i+144, cz, cA, cA, l3)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+220)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(i)+216)) = 23198628
	if N != 0 {
		goto bY
	}
	cB = e
bZ:
	cC = 2
	m.StepsLeft = b - 1
	Fn18962(m, i+212, cB, cC, cC, l3)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto bV
bW:
	cz = p
	goto bX
bY:
	cB = p
	goto bZ
bs:
	eX = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(eX)
	goto bv
bt:
	cE = cD&31 | ao<<5
	goto bu
bw:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	O = eZ & 1
	goto t
bx:
	bd = e0
	goto by
bz:
	cJ = e1
	goto bA
bB:
	cK = d + 114
	goto bC
bD:
	cL = c + 42
	goto bE
bF:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	aq = ap
	Q = e6 & 1
	goto u
bG:
	bf = e7
	goto bH
bI:
	cP = e8
	goto bJ
bK:
	cQ = d + 114
	goto bL
bM:
	cR = c + 234
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 55399560
	q = d + 36
	fd = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(q))) = 23198628
	bg = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bg == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	ar = Fn17119(m, bg)
	a = m.M
	b = m.StepsLeft
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if ar <= 1023 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	cU = cT | -32
b2:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bg
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar + 1
b3:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ff
	m.StepsLeft = b - 1
	k = Fn17078(m, 280)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if k != 0 {
		goto b4
	}
b5:
	m.StepsLeft = b - 1
	fn = Fn17192(m, q)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cZ = k
	goto bP
b0:
	fe = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fe)
	goto b3
b1:
	cU = cT&31 | ar<<5
	goto b2
b4:
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(k))) = 55399516
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, k+4, f, bh, bh, l3)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+80)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, k+72, e, bi, bi, l3)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+152)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(k)+148)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 11571
	*(*int32)(unsafe.Add(a, uint32(k))) = 55399376
	if O != 0 {
		goto b6
	}
	cV = f
b7:
	cW = 2
	m.StepsLeft = b - 1
	Fn18962(m, k+144, cV, cW, cW, l3)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+220)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(k)+216)) = 23198628
	if Q != 0 {
		goto b8
	}
	cX = e
b9:
	cY = 2
	m.StepsLeft = b - 1
	Fn18962(m, k+212, cX, cY, cY, l3)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto b5
b6:
	cV = q
	goto b7
b8:
	cX = q
	goto b9
aC:
	fy = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fy)
	goto aF
aD:
	c1 = c0&31 | as<<5
	goto aE
aG:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	R = fA & 1
	goto p
aH:
	bk = fB
	goto aI
aJ:
	c5 = fC
	goto aK
aL:
	c6 = d + 182
	goto aM
aN:
	c7 = c + 42
	goto aO
aP:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	S = fH & 1
	goto q
aQ:
	bm = fI
	goto aR
aS:
	db = fJ
	goto aT
aU:
	dc = d + 182
	goto aV
aW:
	dd = c + 234
	goto aX
aY:
	m.StepsLeft = b - 1
	fO = Fn17192(m, h)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto b
aZ:
	fR = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(fR)
	goto a2
a0:
	df = de&31 | at<<5
	goto a1
a3:
	bp = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(l))) = 55399516
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, l+4, f, bp, bp, l3)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+80)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = 23198628
	m.StepsLeft = b - 1
	Fn18962(m, l+72, e, bq, bq, l3)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+152)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(l)+148)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = 11572
	*(*int32)(unsafe.Add(a, uint32(l))) = 55399376
	if R != 0 {
		goto ca
	}
	dg = f
cb:
	dh = 2
	m.StepsLeft = b - 1
	Fn18962(m, l+144, dg, dh, dh, l3)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+220)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(l)+216)) = 23198628
	if S != 0 {
		goto cc
	}
	di = e
cd:
	dj = 2
	m.StepsLeft = b - 1
	Fn18962(m, l+212, di, dj, dj, l3)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto a4
ca:
	dg = r
	goto cb
cc:
	di = r
	goto cd
aA:
	G = 0
	goto j
aB:
	T = s
	goto i
ap:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	gp = 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(gp)
	goto aq
ar:
	if U != 0 {
		goto ce
	}
cf:
	V = dm
	goto e
ce:
	m.StepsLeft = b - 1
	gw = Fn18974(m, U)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, gw)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto cf
as:
	do = U
	goto at
I:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 55399060
	m.StepsLeft = b
	return W
}
func Fn20002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dF, K, dG, e, bo, bp, g, bq, h, br, af, bs, bt, c, w int32
	var n, L, ag, ah, ai, N, bu, bv, bw, aj, ak, O, bx, P, x, al int32
	var am, o, Q, by, an, bz, bA, bB, ao, f, ap, aq, ar, as, at, au int32
	var bC, p, bD, y, bE, z, av, bF, bG, bH, dH, bI, bJ, bK, dI, R int32
	var S, aw, ax, bL, bM, dJ, bN, bO, bP, dK, ay, az, bQ, aA, bR, bS int32
	var bT, bU, bV, dL, bW, aB, bX, bY, aC, aD, bZ, b0, b1, aE, b2, q int32
	var r, b3, i, b4, b5, b6, b7, b8, b9, ca, cb, cc, aF, cd, ce, aG int32
	var s, T, cf, cg, ch, A, B, aH, ci, dM, cj, dN, ck, aI, dO, cl int32
	var dP, cm, aJ, cn, co, cp, cq, cr, dQ, C, d, U, D, V, cs, ct int32
	var cu, aK, dR, cv, E, aL, aM, aN, W, dS, dT, cw, cx, j, F, aO int32
	var cy, aP, cz, aQ, dU, cA, aR, dV, aS, cB, aT, aU, cC, cD, t, aV int32
	var aW, aX, cE, cF, aY, X, cG, cH, aZ, Y, cI, a0, a1, cJ, cK, cL int32
	var cM, cN, cO, k, u, G, a2, cP, cQ, a3, Z, dW, a4, a5, a6, cR int32
	var cS, cT, dX, cU, dY, dZ, d0, H, v, a7, cV, cW, cX, aa, a8, cY int32
	var a9, cZ, ab, c0, c1, ba, c2, c3, c4, c5, c6, c7, c8, bb, bc, bd int32
	var be, c9, da, db, dc, dd, ac, de, d1, bf, ad, bg, ae, df, dg, d2 int32
	var dh, di, dj, d3, bh, bi, dk, dl, bj, dm, dn, do, dp, dq, dr, d4 int32
	var bk, ds, d5, d6, d7, dt, du, I, bl, dv, dw, dx, bm, dy, dz, l int32
	var dA, d8, dB, d9, ea, dC, eb, ec, ed, ee, ef, dD, dE, bn int32
	var eg, eh, ei, ej int64
	J = 0
	dF = m.G0
	K = dF - 16
	m.G0 = K
	dG = m.G0
	e = dG - 160
	m.G0 = e
	bo = 1
	if l1&16777215 == J {
		g = bo
		goto f
	}
	if l1&65535 == 0 {
		g = 2
		goto f
	}
	if l1&255 != 0 {
		goto l
	}
	bp = 3
m:
	g = bp
f:
	if l2&16777215 == 0 {
		h = bo
		goto g
	}
	if l2&65535 == 0 {
		goto n
	}
	if l2&255 != 0 {
		goto o
	}
	bq = 3
p:
	h = bq
g:
	br = g << 3
	if base.B2i32(l1 == int32(-1)<<(uint(32-br)%32)&l2)&base.B2i32(uint32(g) < uint32(h))|base.B2i32(uint32(l2) <= uint32(l1)) == 0 {
		goto q
	}
	cq = J
r:
	m.G0 = e + 160
	if cq == 0 {
		bn = J
		goto c
	}
	cr = l0 + 56
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	C = dQ
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C <= 0 {
		goto h
	}
	U = l3
	D = cr
	V = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if d+1 < cs {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if U <= ct {
		goto t
	}
	cv = V + 1
	if C != cv {
		U = U - ct
		D = D + 16
		V = cv
		goto s
	}
h:
	if d == 4 {
		bn = J
		goto c
	}
	E = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aL <= E {
		j = E
		F = E
		goto i
	}
	aM = E
	aN = E
	W = l0 + 56
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(W-4)))
	if dS != d {
		j = aM
		F = aN
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(W)))
	cw = dT + aM
	cx = aN + 1
	if aL != cx {
		aM = cw
		aN = cx
		W = W + 16
		goto u
	}
	j = cw
	F = aL
i:
	aO = l0 + 24
	cy = 1
	aP = d + cy
	cz = aP << 2
	aQ = aO + cz
	dU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cA = l0 + 4
	aR = cA + cz
	dV = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = dU - dV + cy
	if l3 <= aS*j {
		goto v
	}
	du = 0
w:
	if du != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if I <= 0 {
		C = I
		goto d
	}
	bl = d + 1
	dv = bl << 2
	dw = l0 + 24 + dv
	dx = dv + (l0 + 4)
	bm = 32 - bl<<3
	dy = int32(-256) << (uint(bm) % 32)
	dz = I
	l = cr
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = l - 4
	d8 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if d8 != d {
		C = I
		goto d
	}
	dB = l - 12
	d9 = *(*int32)(unsafe.Add(a, uint32(dB)))
	ea = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = int32(int64(d9&dy) | int64(ea<<(uint(bm)%32)))
	dC = l - 8
	eb = *(*int32)(unsafe.Add(a, uint32(dC)))
	ec = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = int32(int64(eb&dy) | int64(ec<<(uint(bm)%32)))
	ed = *(*int32)(unsafe.Add(a, uint32(dx)))
	ee = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bl
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef * (ee - ed + dD)
	dE = dz - dD
	if dE != 0 {
		dz = dE
		l = l + 16
		goto x
	}
	C = I
	goto d
l:
	bp = 4
	goto m
n:
	h = 2
	goto g
o:
	bq = 4
	goto p
q:
	af = 80
	bs = e + af
	bt = 0
	base.MemoryFill(m, bs, bt, af)
	base.MemoryFill(m, e, bt, af)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < g {
		goto y
	}
	aj = l1
z:
	ak = 32 - c<<3
	if 4278190080 <= uint32(aj) {
		goto A
	}
	O = int32(int64(int32(1)<<(uint(ak)%32)) + int64(aj))
B:
	if c < h {
		goto C
	}
	bB = l2
D:
	ao = int32(int64(bB) + int64(int32(-1)<<(uint(ak)%32)))
	if uint32(ao) < uint32(O) {
		goto E
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aF
	cd = l0 + 160
	ce = int32(uint32(ao-O) >> (uint(ak) % 32))
	if ce < aF {
		s = cd
		T = aF
		goto j
	}
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ce + aG
	s = cd
	T = aG
j:
	if c <= 3 {
		goto F
	}
	cp = T
G:
	cq = base.B2i32(0 < cp)
	goto r
y:
	w = l1
	n = g<<4 + bs
	L = 40 - br
	ag = g
	ah = g<<2 + l0 + 24
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	N = L - 8
	bu = int32(uint32(w)>>(uint(N)%32)) & 255
	if uint32(bu) < uint32(ai) {
		goto I
	}
J:
	bv = int32(-1) << (uint(L) % 32) & w
	bw = ag - 1
	if c < bw {
		w = bv
		n = n - 16
		L = L + 8
		ag = bw
		ah = ah - 4
		goto H
	}
	aj = bv
	goto z
I:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ai - bu
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(int32(1)<<(uint(N)%32)) + int64(w))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = int32(int64(int32(-256)<<(uint(N)%32)&w) | int64(ai<<(uint(N)%32)))
	goto J
A:
	O = -1
	goto B
C:
	bx = 4
	P = 40 - h<<3
	x = l2
	al = h
	am = h<<2 + l0 + bx
	o = e + h<<(uint(bx)%32)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P - 8
	by = int32(uint32(x)>>(uint(Q)%32)) & 255
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(an) < uint32(by) {
		goto L
	}
M:
	bz = int32(-1) << (uint(P) % 32) & x
	bA = al - 1
	if c < bA {
		P = P + 8
		x = bz
		al = bA
		am = am - 4
		o = o - 16
		goto K
	}
	bB = bz
	goto D
L:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = by - an
	*(*int32)(unsafe.Add(a, uint32(o+8))) = al
	*(*int32)(unsafe.Add(a, uint32(o+4))) = int32(int64(int32(-1)<<(uint(Q)%32)) + int64(x))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(int32(-256)<<(uint(Q)%32)&x) | int64(an<<(uint(Q)%32)))
	goto M
E:
	if 3 < c {
		goto a
	}
	f = 4
	ap = l0 + 36
	aq = 32
	ar = 0
	as = e + 60
	at = e + 140
	au = c ^ 3
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = f << 4
	p = bC + (e + 80)
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bD <= 0 {
		goto b
	}
	y = bC + e
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bE <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(av) < uint32(z) {
		goto O
	}
	if z == av {
		goto b
	}
	bI = f << 3
	bJ = 32 - bI
	bK = int32(uint32(z)>>(uint(bJ)%32)) & 255
	dI = *(*int32)(unsafe.Add(a, uint32(l0+24+f<<2)))
	if uint32(bK) < uint32(dI) {
		goto P
	}
	R = ar
	S = ap
	aw = f
	ax = aq
	bL = z
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 4
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	bN = ax - 8
	bO = aw - 1
	if aw < bM {
		goto R
	}
	bP = 0
S:
	dK = *(*int32)(unsafe.Add(a, uint32(S-16)))
	ay = int32(int64(int32(int64(int32(-256)<<(uint(R)%32))|int64(bP))&bL) | int64(dK<<(uint(R)%32)))
	az = R + 8
	bQ = int32(uint32(ay)>>(uint(az)%32)) & 255
	if uint32(dJ) <= uint32(bQ) {
		R = az
		S = S - bM
		aw = bO
		ax = bN
		bL = ay
		goto Q
	}
	aA = az
	bR = bO
	bS = bN
	bT = ay
	bU = bQ
T:
	if bR < 4 {
		goto U
	}
	bV = 0
V:
	if int32(int64(int32(int64(int32(-256)<<(uint(aA)%32))|int64(bV))&bT)|int64((bU+1)<<(uint(aA)%32))) != av {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dL
	bW = bD + bE
W:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bW
	aB = f - 1
	if aB <= c {
		goto a
	}
	bX = (f + (c ^ -1)) & 3
	if bX != 0 {
		goto X
	}
	aE = aB
Y:
	if uint32(f-c-2) < 3 {
		goto a
	}
	b2 = aE<<4 | 12
	q = e + b2
	r = e + 80 + b2
	b3 = aE
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	b4 = 16
	*(*int32)(unsafe.Add(a, uint32(q-b4))) = i
	*(*int32)(unsafe.Add(a, uint32(r-b4))) = i
	b5 = 32
	*(*int32)(unsafe.Add(a, uint32(q-b5))) = i
	*(*int32)(unsafe.Add(a, uint32(r-b5))) = i
	b6 = 48
	*(*int32)(unsafe.Add(a, uint32(q-b6))) = i
	*(*int32)(unsafe.Add(a, uint32(r-b6))) = i
	b7 = -64
	b8 = b3 - 4
	if c < b8 {
		q = q + b7
		r = r + b7
		b3 = b8
		goto Z
	}
a:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cc
	s = l0 + 160
	T = cc
	goto j
b:
	b9 = 8
	ca = 16
	cb = f - 1
	if c < cb {
		f = cb
		ap = ap - 4
		aq = aq - b9
		ar = ar + b9
		as = as - ca
		at = at - ca
		au = au + 3
		goto N
	}
	goto a
O:
	bF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bF
	bG = 32 - f<<3
	bH = 255
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = int32(uint32(bF)>>(uint(bG)%32))&bH - int32(uint32(dH)>>(uint(bG)%32))&bH + 1
	goto W
P:
	aA = bJ
	bR = f
	bS = bI
	bT = z
	bU = bK
	goto T
R:
	bP = int32(base.Ui32(int32(-1)) >> (uint(ax) % 32))
	goto S
U:
	bV = int32(base.Ui32(int32(-1)) >> (uint(bS) % 32))
	goto V
X:
	bY = au & 3
	aC = as
	aD = at
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aC))) = bZ
	b0 = 16
	b1 = bY - 1
	if b1 != 0 {
		bY = b1
		aC = aC - b0
		aD = aD - b0
		goto aa
	}
	aE = aB - bX
	goto Y
F:
	cf = 4
	cg = l0 + 44
	ch = c<<(uint(cf)%32) + 16
	A = e + ch
	B = e + 80 + ch
	aH = T
	ci = c - cf
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if 0 < dM {
		goto ac
	}
	aI = aH
ad:
	dO = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if 0 < dO {
		goto ae
	}
	aJ = aI
af:
	cn = 16
	co = ci + 1
	if co != 0 {
		A = A + cn
		B = B + cn
		aH = aJ
		ci = co
		goto ab
	}
	cp = aJ
	goto G
ac:
	cj = cg + aH<<4
	eg = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = eh
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	ck = dN + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	aI = ck
	goto ad
ae:
	cl = cg + aI<<4
	ei = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = ej
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	cm = dP + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	aJ = cm
	goto af
c:
	m.G0 = K + 16
	m.StepsLeft = b
	return bn
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	bn = 1
	goto c
e:
	goto ag
t:
	if d < cs {
		goto ah
	}
ai:
	cu = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cu
	if V == 0 {
		goto e
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aK
	m.StepsLeft = b - 1
	Fn17274(m, l0+44, cu, 16, 12419, aK, aK, K+12)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto aj
	}
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(D))) = U
	goto ai
aj:
	m.StepsLeft = b
	return 0
v:
	cB = l0 + 44
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(F) < 2 {
		k = aU
		u = aT
		goto k
	}
	if F != 2 {
		goto ak
	}
	a0 = aU
	a1 = aT
	cJ = 1
al:
	cK = cB + cJ<<4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if uint32(a1) < uint32(cL) {
		goto am
	}
	cM = a1
an:
	cN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(cN) < uint32(a0) {
		goto ao
	}
	cO = a0
ap:
	k = cO
	u = cM
k:
	G = base.I32_div_s(l3-j, aS-1)
	a2 = j - G
	*(*int32)(unsafe.Add(a, uint32(cB))) = k
	if l3 <= a2+G*aS {
		goto aq
	}
	cP = 0
ar:
	if cP == 0 {
		goto as
	}
	a3 = G
	Z = a2
at:
	if Z == 0 {
		goto au
	}
	H = d << 3
	v = 32 - H
	a7 = int32(uint32(k)>>(uint(v)%32))&255 + Z - 1
	cV = d << 2
	cW = aO + cV
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if uint32(a7) <= uint32(cX) {
		goto av
	}
	aa = v
	a8 = d
	cY = k
	a9 = H
	cZ = cX
	ab = l0 + cV + 20
	c0 = a7
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 4
	ba = *(*int32)(unsafe.Add(a, uint32(ab-16)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	c3 = a9 - 8
	c4 = a8 - 1
	if a8 < c1 {
		goto ax
	}
	c5 = 0
ay:
	c6 = c0 - ba
	c7 = cZ - ba + 1
	c8 = base.I32_div_s(c6, c7)
	bb = int32(int64(int32(int64(int32(-256)<<(uint(aa)%32))|int64(c5))&cY) | int64((c6-c8*c7+ba)<<(uint(aa)%32)))
	bc = aa + 8
	bd = int32(uint32(bb)>>(uint(bc)%32))&255 + c8
	if uint32(c2) < uint32(bd) {
		aa = bc
		a8 = c4
		cY = bb
		a9 = c3
		cZ = c2
		ab = ab - c1
		c0 = bd
		goto aw
	}
	be = bc
	c9 = c4
	da = bb
	db = c3
	dc = bd
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Z
	if c9 < 4 {
		goto aA
	}
	dd = 0
aB:
	ac = int32(int64(int32(int64(int32(-256)<<(uint(be)%32))|int64(dd))&da) | int64(dc<<(uint(be)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	de = int32(uint32(ac)>>(uint(v)%32)) & 255
	d1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if uint32(de) < uint32(d1) {
		goto aC
	}
	bf = d
	ad = v
	bg = H
	ae = d<<2 + l0 + 20
	df = ac
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	dh = bg - 8
	di = bf - 1
	if bf < dg {
		goto aE
	}
	dj = 0
aF:
	d3 = *(*int32)(unsafe.Add(a, uint32(ae-16)))
	bh = int32(int64(int32(int64(int32(-256)<<(uint(ad)%32))|int64(dj))&df) | int64(d3<<(uint(ad)%32)))
	bi = ad + 8
	dk = int32(uint32(bh)>>(uint(bi)%32)) & 255
	if uint32(d2) <= uint32(dk) {
		bf = di
		ad = bi
		bg = dh
		ae = ae - dg
		df = bh
		goto aD
	}
	dl = di
	bj = bi
	dm = dk
	dn = dh
	do = bh
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if dl < 4 {
		goto aH
	}
	dp = 0
aI:
	dq = 1
	dr = int32(int64(int32(int64(int32(-256)<<(uint(bj)%32))|int64(dp))&do) | int64((dm+dq)<<(uint(bj)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dr
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bk = 32 - aP<<3
	ds = int32(-256) << (uint(bk) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = int32(int64(d4<<(uint(bk)%32)) | int64(dr&ds))
	d5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = int32(int64(ds&u) | int64(d5<<(uint(bk)%32)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a3 * (d7 - d6 + dq)
	dt = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dt
	du = 1
	goto w
ak:
	cC = 1
	cD = F - cC
	t = l0 + 80
	aV = aU
	aW = aT
	aX = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	cF = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if uint32(aW) < uint32(cF) {
		goto aL
	}
	aY = aW
aM:
	if uint32(aY) < uint32(cE) {
		goto aN
	}
	X = aY
aO:
	cG = *(*int32)(unsafe.Add(a, uint32(t-4)))
	cH = *(*int32)(unsafe.Add(a, uint32(t-20)))
	if uint32(cH) < uint32(aV) {
		goto aP
	}
	aZ = aV
aQ:
	if uint32(cG) < uint32(aZ) {
		goto aR
	}
	Y = aZ
aS:
	cI = aX + 2
	if cD&-2 != cI {
		t = t + 32
		aV = Y
		aW = X
		aX = cI
		goto aK
	}
	if cD&cC == 0 {
		k = Y
		u = X
		goto k
	}
	a0 = Y
	a1 = X
	cJ = aX + 3
	goto al
aL:
	aY = cF
	goto aM
aN:
	X = cE
	goto aO
aP:
	aZ = cH
	goto aQ
aR:
	Y = cG
	goto aS
am:
	cM = cL
	goto an
ao:
	cO = cN
	goto ap
aq:
	cP = G
	goto ar
as:
	cQ = 1
	a3 = G + cQ
	Z = a2 - cQ
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = u
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = 1
	a5 = dW + a4
	a6 = 32 - a5<<3
	cR = int32(-256) << (uint(a6) % 32)
	cS = a5 << 2
	cT = cA + cS
	dX = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = int32(int64(cR&k) | int64(dX<<(uint(a6)%32)))
	cU = cS + aO
	dY = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = int32(int64(cR&u) | int64(dY<<(uint(a6)%32)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j * (d0 - dZ + a4)
	dt = a4
	goto aJ
av:
	be = v
	c9 = d
	da = k
	db = H
	dc = a7
	goto az
ax:
	c5 = int32(base.Ui32(int32(-1)) >> (uint(a9) % 32))
	goto ay
aA:
	dd = int32(base.Ui32(int32(-1)) >> (uint(db) % 32))
	goto aB
aC:
	dl = d
	bj = v
	dm = de
	dn = H
	do = ac
	goto aG
aE:
	dj = int32(base.Ui32(int32(-1)) >> (uint(bg) % 32))
	goto aF
aH:
	dp = int32(base.Ui32(int32(-1)) >> (uint(dn) % 32))
	goto aI
}
func Fn21806(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dp, d, dq, Y, dr, ds, dt, aY, du, dv, aZ, Z, dw, a0, dx, dy int32
	var a1, dz, a2, a3, dA, dB, dC, dD, dE, dF, dG, aa, dH, dI, dJ, a4 int32
	var dK, dL, a5, a6, dM, a7, dN, a8, a9, dO, dP, ab, dQ, dR, dS, ba int32
	var dT, dU, bb, dV, dW, dX, dY, dZ, d0, i, bc, bd, be, w, d1, g int32
	var d2, d3, d4, d5, d6, d7, d8, c, d9, ac, ea, eb, bf, bg, x, ad int32
	var ec, ed, ee, ef, eg, bh, ae, eh, bi, ei, bj, af, bk, bl, bm, bn int32
	var ej, ek, bo, el, em, en, ag, eo, ep, eq, er, y, ah, bp, bq, ai int32
	var es, et, eu, ev, br, ew, bs, ex, bt, bu, bv, ey, ez, eA, bw, bx int32
	var eB, by, q, f, L, bz, bA, aj, bB, bC, eC, eD, bD, eE, bE, eF int32
	var bF, bG, ak, al, N, am, an, O, P, j, eG, Q, bH, bI, eH, R int32
	var ao, eI, bJ, eJ, eK, bK, bL, eL, bM, ap, eM, S, bN, bO, bP, bQ int32
	var bR, bS, aq, ar, bT, bU, bV, bW, T, z, A, eN, as, bX, bY, at int32
	var au, bZ, b0, av, eO, eP, eQ, b1, b2, eR, eS, b3, aw, h, ax, eT int32
	var b4, b5, b6, B, ay, eU, eV, eW, eX, eY, b7, az, eZ, b8, e0, b9 int32
	var aA, ca, cb, cc, cd, e1, e2, ce, e3, e4, e5, aB, e6, e7, cf, cg int32
	var e8, e9, aC, r, ch, ci, cj, ck, aD, fa, fb, fc, cl, fd, cm, fe int32
	var ff, cn, s, e, co, cp, aE, C, D, fg, fh, fi, fj, cq, cr, cs int32
	var E, ct, cu, F, fk, fl, fm, fn, cv, fo, cw, fp, cx, U, cy, aF int32
	var cz, fq, fr, fs, ft, k, fu, cA, cB, cC, G, aG, fv, fw, fx, fy int32
	var fz, cD, aH, fA, cE, fB, cF, aI, cG, cH, cI, cJ, fC, fD, cK, fE int32
	var fF, fG, aJ, fH, fI, t, cL, cM, fJ, cN, l, V, fK, cO, cP, cQ int32
	var H, aK, fL, fM, fN, fO, fP, cR, aL, fQ, cS, fR, cT, aM, cU, cV int32
	var cW, cX, fS, fT, cY, fU, fV, fW, aN, fX, fY, aO, fZ, cZ, c0, c1 int32
	var I, aP, f0, f1, f2, f3, f4, c2, aQ, f5, c3, f6, c4, aR, c5, c6 int32
	var c7, c8, f7, f8, c9, f9, ga, gb, aS, gc, gd, W, da, db, aT, u int32
	var ge, gf, aU, aV, n, o, p, dc, gg, dd, de, df, J, dg, dh, v int32
	var di, gh, X, dj, dk, gi, aW, gj, gk, gl, dl, gm, gn, dm int32
	var gp, gq, gr, aX, gs, dn, K, do, gt, gu, gv, gw int64
	dp = m.G0
	d = dp - 16
	m.G0 = d
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dq {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if dw != 0 {
		goto O
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	dZ = Fn18115(m, dY)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	i = dZ
u:
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bc
	bd = d + 8
	be = d + 4
	w = 0
	d1 = m.G0
	g = d1 - 1568
	m.G0 = g
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w < d2 {
		X = w
		goto i
	}
	if i < 0 {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d3 == 0 {
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 < i {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d6 != 0 {
		goto P
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	X = w
i:
	m.G0 = g + 1568
	if X != 0 {
		goto Q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aW)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+28)))
	if gk != 0 {
		goto R
	}
	dl = 0
S:
	m.StepsLeft = b - 1
	Fn21799(m, gj, dl, d+12)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gn {
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dm <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dm
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
N:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(Y)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	if ds != 0 {
		goto T
	}
	aY = 0
U:
	m.StepsLeft = b - 1
	Fn21799(m, dr, aY, d+12)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dv {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aZ <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	goto b
T:
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aY = dt
	goto U
a:
	m.StepsLeft = b
	return
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if a0 != -1 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn21807(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	a1 = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dz <= a1 {
		goto W
	}
X:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+28)))
	if dI != 0 {
		goto Y
	}
	a4 = 0
Z:
	m.StepsLeft = b - 1
	Fn21799(m, dH, a4, d+12)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dL {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	goto b
V:
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	i = a0 + dx - 1
	goto u
k:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dP {
		goto aa
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	dW = Fn18115(m, dV)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	i = dW
	goto u
ab:
	a6 = a1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	a7 = 0
	m.StepsLeft = b - 1
	gp = Fn21796(m, dM, a7, a7, l1)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if gp == 9223372036854775807 {
		goto k
	}
	a8 = 1
	a9 = a6 + a8
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if a9 < dO-a8 {
		a6 = a9
		goto ac
	}
	goto k
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	if a2 == 0 {
		goto ad
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	Fn21791(m, a2, dE)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if dG < 2 {
		goto k
	}
	goto ab
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+3124)) = 0
	goto X
ad:
	m.StepsLeft = b - 1
	a3 = Fn17078(m, 288)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if a3 == 0 {
		goto af
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	dC = Fn21790(m, a3, dB)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3124)) = dC
	goto ae
Y:
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a4 = dJ
	goto Z
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ab)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	if dR != 0 {
		goto ag
	}
	ba = 0
ah:
	m.StepsLeft = b - 1
	Fn21799(m, dQ, ba, d+12)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dU {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bb <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	goto b
ag:
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ba = dS
	goto ah
P:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	if d7 == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	c = Fn21808(m, g, l0, l1)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if i < ea {
		goto ak
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	Fn21799(m, ez, i, l1)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bw = 0
al:
	bx = 0
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx < eB {
		v = bx
		goto e
	}
	by = -1
	q = by
	f = bw
	L = by
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	bA = base.I32_rem_s(f, bz)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if base.B2i32(aj <= f)&base.B2i32(f < bB) == 0 {
		goto an
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	if ak == 0 {
		goto v
	}
	al = ak
	N = ak + bA<<4
ao:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if am < an {
		goto ap
	}
	as = al
	bX = am
	bY = an
aq:
	at = bY + f + bX
	au = at - 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	b0 = base.I32_rem_s(au, bZ)
	av = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if au < av {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if eO <= au {
		goto w
	}
	aw = as + b0<<4
ar:
	h = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = 1
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eT {
		n = ax
		o = q
		p = h
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if b5 != 0 {
		aB = b5
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if b6 != 0 {
		aB = b6
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	ay = 0
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eU <= ay {
		goto as
	}
	cb = 0
at:
	cc = cb
au:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	m.StepsLeft = b - 1
	ce = Fn21598(m, cc, e1, e2, l1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = ce
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e5 <= 0 {
		aB = ce
		goto l
	}
	n = ax
	o = q
	p = h
c:
	dc = 0
	gg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gg <= dc {
		goto av
	}
	dd = dc
aw:
	de = o
	df = p
	J = dd
ax:
	if bd != 0 {
		goto ay
	}
az:
	if be == 0 {
		v = J
		goto e
	}
	if J != 0 {
		goto aA
	}
	dh = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(be))) = dh
	v = J
e:
	di = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	if di == c {
		X = v
		goto i
	}
	m.StepsLeft = b - 1
	Fn17080(m, di)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	X = v
	goto i
ai:
	m.StepsLeft = b - 1
	Fn21807(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aj
ak:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eb {
		v = w
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if bf != 0 {
		ag = bf
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bg != 0 {
		ag = bg
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	ad = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ec <= ad {
		goto aC
	}
	bl = 0
aD:
	bm = bl
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int32)(unsafe.Add(a, uint32(bn)))
	ek = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.StepsLeft = b - 1
	bo = Fn21598(m, bm, ej, ek, l1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(em)+12)) = bo
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < en {
		v = w
		goto e
	}
	ag = bo
x:
	m.StepsLeft = b - 1
	eo = Fn21605(m, ag, i)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = b - 1
	Fn21799(m, eq, eo, l1)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	y = 1
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = y - 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	bq = base.I32_rem_s(ah, bp)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if ah < ai {
		goto y
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if es <= ah {
		goto y
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bu = et
aG:
	bv = y + 1
	ey = *(*int32)(unsafe.Add(a, uint32(bu+bq<<4)+8))
	if i <= ey {
		y = bv
		goto aF
	}
	bw = bv - 2
	goto al
aC:
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if ed != 55173476 {
		goto aH
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ee {
		af = ad
		goto m
	}
	switch int32(1) {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bk = 0
aK:
	bl = bk
	goto aD
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	bm = 0
	goto aE
m:
	bk = af
	goto aK
z:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+200)))
	if eh != 0 {
		af = ad
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ei != 0 {
		goto aL
	}
	bj = 8435968
aM:
	af = bj
	goto m
aI:
	ef = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+228)))
	if eg != 0 {
		goto aN
	}
	bh = ef + 88
aO:
	ae = bh
	goto z
aJ:
	ae = x + 20
	goto z
aN:
	bh = x + 20
	goto aO
aL:
	bj = bi
	goto aM
y:
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = y
	if bp <= y-ai {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+3124))
	br = bq << 4
	ew = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bs = br + ew
	m.StepsLeft = b - 1
	gq = Fn21797(m, ev, bs+8, bs+12, g+1564)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	*(*int64)(unsafe.Add(a, uint32(bt+br))) = gq
	bu = bt
	goto aG
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = ai + 1
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	de = q
	df = L
	J = 0
	goto ax
v:
	goto aR
an:
	if bB != f {
		goto v
	}
	bC = f + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = bC
	if bz <= bC-aj {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+3124))
	bD = bA << 4
	eE = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bE = bD + eE
	m.StepsLeft = b - 1
	gr = Fn21797(m, eD, bE+8, bE+12, g+1564)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	bG = bF + bD
	*(*int64)(unsafe.Add(a, uint32(bG))) = gr
	al = bF
	N = bG
	goto ao
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = aj + 1
	goto aT
n:
	q = aU
	f = f + 1
	L = aV
	goto am
ap:
	O = al
	P = an
	j = am
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	Q = eG + (f + j - P)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	bI = base.I32_rem_s(Q, bH)
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	R = P - 1
	aX = *(*int64)(unsafe.Add(a, uint32(eH+R<<3)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if Q < ao {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	if eI <= Q {
		goto A
	}
	gs = *(*int64)(unsafe.Add(a, uint32(O+bI<<4)))
	ap = O
	K = gs
aV:
	if K == aX {
		T = j
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+10)))
	if S == 0 {
		goto g
	}
	do = 32
	bN = base.I32_wrap_i64(int64(uint64(K) >> (uint(do) % 64)))
	bO = -65536
	bP = bN & bO
	bQ = base.I32_wrap_i64(int64(uint64(aX) >> (uint(do) % 64)))
	bR = bQ & bO
	if bP != bR {
		goto aW
	}
	bS = 65535
	aq = bN & bS
	ar = bQ & bS
	if aq != ar {
		goto aX
	}
	bU = -65536
	bV = base.I32_wrap_i64(K) & bU
	bW = base.I32_wrap_i64(aX) & bU
	if base.B2i32(bV == bW)|base.B2i32(bW == 327680) != 0 {
		T = j
		goto f
	}
	if base.B2i32(S == 4)&base.B2i32(bV == 327680) == 0 {
		goto g
	}
	z = R
	A = j
o:
	if 0 < z {
		O = ap
		P = z
		j = A
		goto aU
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	as = ap
	bX = A
	bY = eN
	goto aq
A:
	bJ = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = bJ
	if bH <= bJ-ao {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+3124))
	bK = bI << 4
	bL = O + bK
	m.StepsLeft = b - 1
	dn = Fn21797(m, eK, bL+8, bL+12, g+1564)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	*(*int64)(unsafe.Add(a, uint32(bM+bK))) = dn
	ap = bM
	K = dn
	goto aV
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = ao + 1
	goto aZ
f:
	z = R
	A = T
	goto o
B:
	T = j - 1
	goto f
g:
	if K != 9223372036854775807 {
		aU = q
		aV = L
		goto n
	}
	n = 0
	o = q
	p = L
	goto c
C:
	z = P
	A = j + 1
	goto o
aW:
	if bP == 0 {
		goto C
	}
	if bR|base.B2i32(S != 4) != 0 {
		goto g
	}
	goto B
aX:
	if aq == 0 {
		goto C
	}
	bT = base.B2i32(S == 4)
	if bT&base.B2i32(ar == 0) != 0 {
		goto B
	}
	if ar == 5 {
		T = j
		goto f
	}
	if base.B2i32(aq == 5)&bT != 0 {
		z = R
		A = j
		goto o
	}
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = at
	if bZ <= at-av {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+3124))
	b1 = b0 << 4
	b2 = as + b1
	m.StepsLeft = b - 1
	gt = Fn21797(m, eQ, b2+8, b2+12, g+1564)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	b3 = eS + b1
	*(*int64)(unsafe.Add(a, uint32(b3))) = gt
	aw = b3
	goto ar
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = av + 1
	goto a1
l:
	m.StepsLeft = b - 1
	e6 = Fn21606(m, aB, h)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cf = 0
	cg = base.B2i32(e6&255 != cf)
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cf < e8 {
		goto a2
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	aC = cg & base.B2i32(h != e9)
	r = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if f != 0 {
		goto a3
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if c0 != 0 {
		aS = c0
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if c1 != 0 {
		aS = c1
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aP = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f0 <= aP {
		goto a4
	}
	c6 = 0
a5:
	c7 = c6
a6:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	m.StepsLeft = b - 1
	c9 = Fn21598(m, c7, f7, f8, l1)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = c9
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gb {
		W = r
		goto a7
	}
	aS = c9
D:
	m.StepsLeft = b - 1
	gc = Fn21605(m, aS, r)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	W = gc
a7:
	if i < W {
		goto a8
	}
	da = W
a9:
	if 0 < W {
		goto ba
	}
	db = i
bb:
	aT = aC
	u = db
E:
	m.StepsLeft = b - 1
	ge = Fn21811(m, l0, h, u)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		aU = u
		aV = h
		goto n
	}
	if aT != 0 {
		n = ax
		o = u
		p = h
		goto c
	}
	aU = u
	aV = h
	goto n
as:
	eV = *(*int32)(unsafe.Add(a, uint32(B)))
	if eV != 55173476 {
		goto bc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eW {
		aA = ay
		goto p
	}
	switch int32(1) {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ca = 0
bf:
	cb = ca
	goto at
bc:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cc = 0
	goto au
p:
	ca = aA
	goto bf
F:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+200)))
	if eZ != 0 {
		aA = ay
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+32))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if e0 != 0 {
		goto bg
	}
	b9 = 8435968
bh:
	aA = b9
	goto p
bd:
	eX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+228)))
	if eY != 0 {
		goto bi
	}
	b7 = eX + 88
bj:
	az = b7
	goto F
be:
	az = B + 20
	goto F
bi:
	b7 = B + 20
	goto bj
bg:
	b9 = b8
	goto bh
a2:
	n = cg
	o = q
	p = h
	goto c
a3:
	ch = f - 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+1540))
	cj = base.I32_rem_s(ch, ci)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+1548))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+1544))
	if base.B2i32(ck < f)|base.B2i32(f <= aD) == 0 {
		goto bk
	}
	if ch != ck {
		s = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1548)) = f
	if ci <= f-aD {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(g)+1564)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(c)+1556))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+3124))
	cl = cj << 4
	fd = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	cm = cl + fd
	m.StepsLeft = b - 1
	gu = Fn21797(m, fc, cm+8, cm+12, g+1564)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	cn = ff + cl
	*(*int64)(unsafe.Add(a, uint32(cn))) = gu
	s = cn
G:
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	co = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if e == co {
		goto bn
	}
	aE = aC
bo:
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	fg = *(*int32)(unsafe.Add(a, uint32(D)))
	if fg == 0 {
		k = C
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fh <= e {
		k = C
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if fi != 0 {
		k = C
		goto d
	}
	gw = *(*int64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(co <= e)|base.B2i32(uint64(gw) < 281474976710656) != 0 {
		k = C
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if e < fj {
		k = C
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cr <= e {
		F = -1
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(cs+e<<1))))
	if E&64512 != 55296 {
		F = E
		goto h
	}
	ct = e + 1
	if ct == cr {
		F = E
		goto h
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(cs+ct<<1))))
	if cu&64512 != 56320 {
		F = E
		goto h
	}
	F = E<<10 + cu - 56613888
h:
	fk = *(*int32)(unsafe.Add(a, uint32(cq)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+60))
	m.StepsLeft = b - 1
	fm = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, cq, F)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		k = 0
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	fo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e <= 0 {
		goto bp
	}
	cw = 1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cx = fp + e<<(uint(cw)%32)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(cx-2))))
	if base.B2i32(e == cw)|base.B2i32(U&64512 != 56320) != 0 {
		aF = U
		goto H
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx-4))))
	if cy&64512 != 55296 {
		aF = U
		goto H
	}
	aF = U + cy<<10 - 56613888
H:
	cz = aF
bq:
	fq = *(*int32)(unsafe.Add(a, uint32(cv)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+64))
	m.StepsLeft = b - 1
	fs = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, cv, cz)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	k = base.B2i32(fs == 0)
d:
	if r < e {
		goto br
	}
	l = e
bs:
	if k == 0 {
		aT = aE
		u = l
		goto E
	}
	if l <= e {
		goto bt
	}
	V = 0
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fK {
		goto bv
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	if cP != 0 {
		aN = cP
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if cQ != 0 {
		aN = cQ
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aK = 0
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fL <= aK {
		goto bw
	}
	cV = 0
bx:
	cW = cV
by:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	fS = *(*int32)(unsafe.Add(a, uint32(cX)))
	fT = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	m.StepsLeft = b - 1
	cY = Fn21598(m, cW, fS, fT, l1)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = cY
	fW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fW <= 0 {
		aN = cY
		goto q
	}
	n = V
	o = l
	p = h
	goto c
bk:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+1536))
	s = fa + cj<<4
	goto G
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = aD + 1
	goto bm
bn:
	gv = *(*int64)(unsafe.Add(a, uint32(s)))
	if gv == 9223372036854775807 {
		goto bz
	}
	cp = 0
bA:
	aE = cp
	goto bo
bz:
	cp = aC
	goto bA
bp:
	cz = -1
	goto bq
br:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fu {
		t = r
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if cB != 0 {
		aJ = cB
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if cC != 0 {
		aJ = cC
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aG = 0
	fv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fv <= aG {
		goto bB
	}
	cH = 0
bC:
	cI = cH
bD:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fD = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	m.StepsLeft = b - 1
	cK = Fn21598(m, cI, fC, fD, l1)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = cK
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fG {
		t = r
		goto I
	}
	aJ = cK
J:
	m.StepsLeft = b - 1
	fH = Fn21605(m, aJ, r)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	t = fH
I:
	if t < e {
		goto bE
	}
	cL = e
bF:
	if k != 0 {
		goto bG
	}
	cM = cL
bH:
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if fJ <= t {
		goto bI
	}
	cN = e
bJ:
	l = cN
	goto bs
bB:
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	if fw != 55173476 {
		goto bK
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fx {
		aI = aG
		goto r
	}
	switch int32(1) {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cG = 0
bN:
	cH = cG
	goto bC
bK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cI = 0
	goto bD
r:
	cG = aI
	goto bN
K:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+200)))
	if fA != 0 {
		aI = aG
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fB != 0 {
		goto bO
	}
	cF = 8435968
bP:
	aI = cF
	goto r
bL:
	fy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(G)+228)))
	if fz != 0 {
		goto bQ
	}
	cD = fy + 88
bR:
	aH = cD
	goto K
bM:
	aH = G + 20
	goto K
bQ:
	cD = G + 20
	goto bR
bO:
	cF = cE
	goto bP
bE:
	cL = t
	goto bF
bG:
	cM = t
	goto bH
bI:
	cN = cM
	goto bJ
bt:
	V = aE
	goto bu
bv:
	n = V
	o = l
	p = h
	goto c
q:
	m.StepsLeft = b - 1
	fX = Fn21606(m, aN, l)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX&255 != 0 {
		goto bS
	}
	aO = 0
bT:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fZ <= 0 {
		aT = aO
		u = l
		goto E
	}
	n = aO
	o = l
	p = h
	goto c
bw:
	fM = *(*int32)(unsafe.Add(a, uint32(H)))
	if fM != 55173476 {
		goto bU
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fN {
		aM = aK
		goto s
	}
	switch int32(1) {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cU = 0
bX:
	cV = cU
	goto bx
bU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cW = 0
	goto by
s:
	cU = aM
	goto bX
L:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+200)))
	if fQ != 0 {
		aM = aK
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if fR != 0 {
		goto bY
	}
	cT = 8435968
bZ:
	aM = cT
	goto s
bV:
	fO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+228)))
	if fP != 0 {
		goto b0
	}
	cR = fO + 88
b1:
	aL = cR
	goto L
bW:
	aL = H + 20
	goto L
b0:
	cR = H + 20
	goto b1
bY:
	cT = cS
	goto bZ
bS:
	aO = V
	goto bT
a4:
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f1 != 55173476 {
		goto b2
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f2 {
		aR = aP
		goto t
	}
	switch int32(1) {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c5 = 0
b5:
	c6 = c5
	goto a5
b2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	c7 = 0
	goto a6
t:
	c5 = aR
	goto b5
M:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+200)))
	if f5 != 0 {
		aR = aP
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if f6 != 0 {
		goto b6
	}
	c4 = 8435968
b7:
	aR = c4
	goto t
b3:
	f3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+228)))
	if f4 != 0 {
		goto b8
	}
	c2 = f3 + 88
b9:
	aQ = c2
	goto M
b4:
	aQ = I + 20
	goto M
b8:
	c2 = I + 20
	goto b9
b6:
	c4 = c3
	goto b7
a8:
	da = i
	goto a9
ba:
	db = da
	goto bb
av:
	dd = n
	goto aw
ay:
	if J != 0 {
		goto ca
	}
	dg = -1
cb:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dg
	goto az
ca:
	dg = df
	goto cb
aA:
	dh = de
	goto aB
Q:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = dk
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dj)+24)) = gi - dk
	goto b
R:
	gl = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dl = gl
	goto S
}
func Fn22977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, A int32
	var a2, a3, a4, d, a5, a6, f, a7, a8, a9, ba, bb, B, C, bc, g int32
	var bd, be, bf, bg, bh, D, bi, h, bj, bk, bl, bm, bn, E, F, bo int32
	var i, bp, bq, br, bs, bt, G, bu, j, bv, bw, bx, by, bz, H, bA int32
	var k, bB, bC, bD, bE, bF, I, bG, l, bH, bI, bJ, bK, bL, J, bM int32
	var n, bN, bO, bP, bQ, bR, K, bS, o, bT, bU, bV, bW, bX, L, bY int32
	var p, bZ, b0, b1, b2, b3, N, b4, q, b5, b6, b7, b8, b9, O, P int32
	var ca, r, cb, cc, cd, ce, cf, Q, cg, s, ch, ci, cj, ck, cl, R int32
	var cm, t, cn, co, cp, cq, cr, S, T, cs, u, ct, cu, cv, cw, cx int32
	var U, cy, v, cz, cA, cB, cC, cD, V, cE, w, cF, cG, cH, cI, cJ int32
	var W, X, Y, cK, x, cL, cM, cN, cO, cP, Z, cQ, y, cR, cS, cT int32
	var cU, cV, aa, cW, e, ab, cX, cY, cZ, c0, c1, c2, ac, c3, c4, c5 int32
	var c6, c7, z, c8, c9, da, db, dc, dd, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, be, bk, bq, bw, bC, bI, bO, bU, b0, b6, cc, ci, co, cu, cA
	_, _, _ = cG, cM, cS
	ay = m.G0
	c = ay - 944
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, _consts[58]))
	aA = *(*int32)(unsafe.Add(a, _consts[59]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+376))
	m.StepsLeft = b - 1
	Fn22978(m, az, 8900146, 2048, aB, 8792524)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[58]))
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+376))
	m.StepsLeft = b - 1
	Fn22978(m, aD, 8848705, 1000, aF, 8792358)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[58]))
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+376))
	m.StepsLeft = b - 1
	Fn22978(m, aH, 8822484, 1, aJ, 8792230)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[58]))
	aM = *(*int32)(unsafe.Add(a, _consts[59]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+376))
	m.StepsLeft = b - 1
	Fn22978(m, aL, 8886186, 2, aN, 8792449)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[58]))
	aQ = *(*int32)(unsafe.Add(a, _consts[59]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+376))
	m.StepsLeft = b - 1
	Fn22978(m, aP, 8886760, 4, aR, 8792488)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[58]))
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+376))
	m.StepsLeft = b - 1
	Fn22978(m, aT, 8831423, 1001, aV, 8792268)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[58]))
	aY = *(*int32)(unsafe.Add(a, _consts[59]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+376))
	m.StepsLeft = b - 1
	Fn22978(m, aX, 8849896, 1002, aZ, 8792398)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	A = c + 612
	base.MemoryFill(m, A, int32(0), int32(332))
	a2 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, 8673898, 10, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = 56319904
	*(*int32)(unsafe.Add(a, uint32(c)+852)) = 10705764
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = a3
	m.StepsLeft = b - 1
	d = Fn781(m, A, a1, 536879104)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 2048
	a6 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	f = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, 8900175, 13, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = af
	m.StepsLeft = b - 1
	a8 = Fn805(m, d, f, c+592, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ba&64 != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bb - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn24566(m, f)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 4
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = C
	bc = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	g = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, 8822539, 13, C)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = ag
	m.StepsLeft = b - 1
	be = Fn805(m, d, g, c+568, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bg&64 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	D = bh - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 2
	bi = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	h = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, 8886216, 14, 1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ah = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = ah
	m.StepsLeft = b - 1
	bk = Fn805(m, d, h, c+544, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bm&64 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	E = bn - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn24566(m, h)
	a = m.M
	b = m.StepsLeft
d:
	F = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = F
	bo = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	i = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, 8886812, 11, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ai = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ai
	m.StepsLeft = b - 1
	bq = Fn805(m, d, i, c+520, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bs&64 != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	G = bt - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn24566(m, i)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 1000
	bu = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	j = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, 8848712, 15, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = aj
	m.StepsLeft = b - 1
	bw = Fn805(m, d, j, c+496, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if by&64 != 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	H = bz - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn24566(m, j)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 1001
	bA = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	k = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, 8831430, 23, 1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ak = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = ak
	m.StepsLeft = b - 1
	bC = Fn805(m, d, k, c+472, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bE&64 != 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	I = bF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn24566(m, k)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 1002
	bG = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	l = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, 8849903, 26, 1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	al = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = al
	m.StepsLeft = b - 1
	bI = Fn805(m, d, l, c+448, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bK&64 != 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	J = bL - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn24566(m, l)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = 1003
	bM = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	n = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, 8831403, 19, 1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	am = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = am
	m.StepsLeft = b - 1
	bO = Fn805(m, d, n, c+424, 1, 0, c+88)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bQ&64 != 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	K = bR - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn24566(m, n)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 1004
	bS = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	o = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, 8831454, 22, 1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	an = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = an
	m.StepsLeft = b - 1
	bU = Fn805(m, d, o, c+400, 1, 0, c+80)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bW&64 != 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	L = bX - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn24566(m, o)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 1005
	bY = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	p = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, 8892770, 21, 1)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ao = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = ao
	m.StepsLeft = b - 1
	b0 = Fn805(m, d, p, c+376, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if b2&64 != 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	N = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn24566(m, p)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	q = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, 8897778, 25, 1)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ap = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = ap
	m.StepsLeft = b - 1
	b6 = Fn805(m, d, q, c+352, 1, 0, c - -64)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if b8&64 != 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	O = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn24566(m, q)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 4
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = P
	ca = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	r = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, 8886678, 26, P)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = aq
	m.StepsLeft = b - 1
	cc = Fn805(m, d, r, c+328, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ce&64 != 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = cf - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn24566(m, r)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 2
	cg = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	s = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, 8885234, 26, 1)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ar = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = ar
	m.StepsLeft = b - 1
	ci = Fn805(m, d, s, c+304, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ck&64 != 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	R = cl - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if R != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn24566(m, s)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 0
	cm = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	t = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, 8898004, 21, 1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	as = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = as
	m.StepsLeft = b - 1
	co = Fn805(m, d, t, c+280, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cq&64 != 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	S = cr - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn24566(m, t)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 4
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = T
	cs = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	u = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, 8865509, 20, T)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	at = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = at
	m.StepsLeft = b - 1
	cu = Fn805(m, d, u, c+256, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cw&64 != 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	U = cx - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn24566(m, u)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 2
	cy = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	v = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, 8866710, 31, 1)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	au = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = au
	m.StepsLeft = b - 1
	cA = Fn805(m, d, v, c+232, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cC&64 != 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	V = cD - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn24566(m, v)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	cE = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	w = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, 8873947, 2, 1)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	av = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = av
	m.StepsLeft = b - 1
	cG = Fn805(m, d, w, c+208, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cI&64 != 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	W = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	if W != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn24566(m, w)
	a = m.M
	b = m.StepsLeft
r:
	X = 4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = X
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Y
	cK = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	x = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, 8822158, X, Y)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = aw
	m.StepsLeft = b - 1
	cM = Fn805(m, d, x, c+184, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cO&64 != 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = cP - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn24566(m, x)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 2
	cQ = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	y = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, 8888008, 6, 1)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ax = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = ax
	m.StepsLeft = b - 1
	cS = Fn805(m, d, y, c+160, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cU&64 != 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = cV - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	if aa != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn24566(m, y)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 14798
	*(*int32)(unsafe.Add(a, _consts[61])) = d
	cW = m.G0
	e = cW - 32
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, _consts[62]))
	if ab == 20240423 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 20240423
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8799419, e)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
v:
	if ac != -1 {
		goto w
	}
	ae = -1
x:
	m.G0 = c + 944
	m.StepsLeft = b
	return ae
y:
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8482479, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	cX = Fn4554(m, 57530296, 8571230, 3)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, _consts[64]))
	cZ = 56319404
	c0 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cZ
	m.StepsLeft = b - 1
	c1 = Fn4596(m, 57652804, c0, cY, e+16)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.G0 = e + 32
	if c1 != 0 {
		goto z
	}
	ac = -1
A:
	goto v
z:
	ac = 0
	goto A
w:
	c6 = *(*int32)(unsafe.Add(a, _consts[61]))
	c7 = m.G0
	z = c7 - 16
	m.G0 = z
	m.StepsLeft = b - 1
	c8 = Fn4554(m, 57530296, 8571230, 3)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto B
	}
	da = *(*int32)(unsafe.Add(a, _consts[64]))
	db = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(z))) = c6
	m.StepsLeft = b - 1
	dc = Fn4596(m, 57652848, db, da, z)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.G0 = z + 16
	if dc != 0 {
		goto C
	}
	ad = -1
D:
	ae = ad
	goto x
B:
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8482479, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ad = 0
	goto D
}
func Fn24063(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, eb, ec, A, aM, B, ed, U, b2, V, aN, C, ee, b3, ef, W int64
	var aO, t, eg, b4, eh, b5, b6, aP, b7, aQ, D, b8, b9, s, ca, cb int64
	var X, ei, cc, cd, Y, ej, ek, ce, aR, aS, el, em, Z, cf, en, eo int64
	var ep, eq, er, cg, aT, aU, es, et, aa, ch, ci, cj, aV, aW, eu, ev int64
	var ab, ck, cl, aX, aY, ew, ex, ac, cm, ey, ez, eA, cn, eB, co, cp int64
	var u, cq, eC, eD, aZ, cr, a0, v, eE, cs, a1, ad, ct, cu, a2, ae int64
	var eF, cv, a3, cw, a4, eG, E, cx, cy, a5, a6, eH, eI, af, cz, cA int64
	var a7, a8, eJ, eK, ag, cB, a9, F, ah, cC, cD, ai, cE, cF, cG, ba int64
	var cH, cI, G, H, aj, cJ, bb, ak, I, eL, cK, eM, bc, al, J, bd int64
	var K, am, cL, cM, an, cN, cO, cP, be, cQ, cR, L, N, ao, cS, bf int64
	var ap, O, eN, cT, eO, bg, aq, P, cU, ar, eP, cV, bh, cW, cX, cY int64
	var cZ, c0, bi, bj, as, Q, c1, at, c2, R, c3, au, eQ, c4, c5, av int64
	var eR, eS, eT, bk, bl, bm, c6, c7, c8, c9, bn, eU, aw, w, ax, da int64
	var eV, db, dc, bo, x, dd, de, df, bp, eW, ay, dg, dh, bq, eX, d int64
	var di, eY, g, dj, h, br, i, bs, j, eZ, dk, dl, e0, bt, dm, dn int32
	var c, do, bu, az, e1, dp, dq, dr, ds, dt, e2, du, dv, dw, aA, e3 int32
	var bv, e4, bw, e5, bx, e6, e7, by, dx, e8, e9, bz, aB, aC, fa, bA int32
	var fb, bB, dy, fc, fd, S, n, aD, fe, bC, ff, bD, fg, bE, fh, fi int32
	var bF, dz, fj, fk, fl, fm, fn, fo, o, aE, fp, bG, fq, bH, fr, bI int32
	var fs, ft, bJ, dA, fu, fv, p, aF, fw, bK, fx, bL, fy, bM, fz, fA int32
	var bN, dB, fB, fC, dC, k, dD, dE, fD, dF, fE, dG, fF, dH, dI, dJ int32
	var dK, dL, fG, dM, l, dN, bO, q, aG, fH, bP, fI, bQ, fJ, bR, fK int32
	var fL, bS, dO, fM, fN, r, aH, fO, bT, fP, bU, fQ, bV, fR, fS, bW int32
	var dP, fT, fU, y, fV, dQ, dR, dS, z, fW, dT, dU, dV, fX, dW, fY int32
	var dX, bX, dY, fZ, f0, e, f1, dZ, aI, f2, d0, d1, d2, d3, f3, d4 int32
	var d5, d6, f4, bY, d7, f5, f6, f7, f8, d8, bZ, T, b0, f9, aJ, ga int32
	var gb, b1, aK, gc, aL, d9, ea, gd int32
	f = 0
	di = 0
	eY = m.G0
	g = eY - 96
	m.G0 = g
	switch l3 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		d = f
		goto a
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 12:
		goto P
	case 13:
		goto Q
	case 14:
		goto R
	case 15:
		goto S
	default:
	case 17:
		goto T
	case 19:
		goto U
	case 22:
		goto V
	}
	if l0 != 0 {
		goto W
	}
b:
	d = -1
a:
	m.G0 = g + 96
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto b
X:
	if l0 != 0 {
		goto Y
	}
Z:
	goto b
O:
	if l2 < 0 {
		goto aa
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if uint64(-65536-cZ) < uint64(l2) {
		goto ab
	}
	c0 = l2 + cZ
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(f1+base.I32_wrap_i64(bi)<<3)))
	if uint64(c0) <= uint64(bj) {
		goto l
	}
	as = int64(uint64(c0-bj+65535)>>16) + bi
	Q = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if uint64(Q) < uint64(as) {
		goto ac
	}
	bk = bi
ad:
	if uint64(as) <= uint64(bk) {
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = bk
	bm = bj + 65536
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = f4 + base.I32_wrap_i64(bl)*24
	m.StepsLeft = b - 1
	d7 = Fn24565(m, 65536)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bY))) = d7
	if d7 == 0 {
		goto af
	}
	c6 = 65536
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = c6
	c7 = bl + 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c7
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(f5+base.I32_wrap_i64(c7)<<3))) = bm
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+16)) = uint8(f6)
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(c8) < uint64(as) {
		bl = c8
		bm = bm + c6
		goto ae
	}
l:
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bn = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if l2 == 0 {
		goto ag
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eU = *(*int64)(unsafe.Add(a, uint32(f7+base.I32_wrap_i64(bn)<<3)))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = 0
	w = c9 - eU
	ax = bn
	d8 = f8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = base.I32_wrap_i64(ax) * 24
	T = d8 + bZ
	da = *(*int64)(unsafe.Add(a, uint32(T)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b0 == 0 {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	eV = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	if uint64(eV) <= uint64(ax) {
		goto aj
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b0)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+bZ)))
	if gb != aJ {
		goto ak
	}
	b1 = base.I32_wrap_i64(da)
	m.StepsLeft = b - 1
	aK = Fn24565(m, b1)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto X
	}
	if b1 != 0 {
		goto al
	}
am:
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(gc)
	*(*int32)(unsafe.Add(a, uint32(T))) = aK
	aL = aK
g:
	db = l2 - aw
	dc = da - w
	if uint64(db) < uint64(dc) {
		goto an
	}
	bo = dc
ao:
	if 4294967295 <= uint64(bo) {
		goto ap
	}
	x = bo
aq:
	d9 = base.I32_wrap_i64(x)
	if d9 != 0 {
		goto ar
	}
as:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	dd = *(*int64)(unsafe.Add(a, uint32(ea+bZ)+8))
	gd = base.B2i32(x == dd-w)
	if x == dd-w {
		goto at
	}
	de = w + x
au:
	df = ax + base.I64_extend_i32_u(gd)
	bp = aw + x
	if uint64(bp) < uint64(l2) {
		aw = bp
		w = de
		ax = df
		d8 = ea
		goto ah
	}
	eW = *(*int64)(unsafe.Add(a, uint32(e)+40))
	ay = bp
	dg = eW
	dh = df
av:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = dh
	bq = ay + dg
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bq
	eX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if uint64(bq) <= uint64(eX) {
		d = ay
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bq
	d = ay
	goto a
Q:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cY = *(*int64)(unsafe.Add(a, uint32(f0)+40))
	if 0 <= cY {
		d = cY
		goto a
	}
	if l0 != 0 {
		goto aw
	}
ax:
	goto b
K:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cX = *(*int64)(unsafe.Add(a, uint32(fZ)+40))
	if 0 <= cX {
		d = cX
		goto a
	}
	if l0 != 0 {
		goto ay
	}
az:
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(g+72))) = -1
	*(*int64)(unsafe.Add(a, uint32(g - -64))) = 85899345931
	*(*int64)(unsafe.Add(a, uint32(g+56))) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(g+48))) = 42949672975
	*(*int64)(unsafe.Add(a, uint32(g+40))) = 38654705681
	*(*int64)(unsafe.Add(a, uint32(g+32))) = 34359738375
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 25769803781
	dW = 16
	*(*int64)(unsafe.Add(a, uint32(g+dW))) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(g))) = 19
	fY = m.G0
	dX = fY - dW
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = g
	bX = g
	bh = int64(1) << (uint(base.I64_extend_i32_u(int32(22))) % 64)
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = bX + 4
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = dY
	cW = int64(*(*int32)(unsafe.Add(a, uint32(bX))))
	if 0 <= cW {
		bX = dY
		bh = bh | int64(1)<<(uint(cW)%64)
		goto aA
	}
	d = bh
	goto a
G:
	if uint64(l2) <= 63 {
		goto aB
	}
	cU = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = cU
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 220
	eP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = eP
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cV = *(*int64)(unsafe.Add(a, uint32(fX)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = cV
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = cV
	d = 64
	goto a
P:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = *(*int64)(unsafe.Add(a, uint32(z)+40))
	K = *(*int64)(unsafe.Add(a, uint32(z)+32))
	if uint64(l2) < 16 {
		goto h
	}
	if l1 == 0 {
		goto aC
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch fW {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
h:
	m.StepsLeft = b - 1
	Fn23968(m, l0, 18, 0)
	a = m.M
	b = m.StepsLeft
aC:
	N = -1
aG:
	if N < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = N
	ao = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if ao == 0 {
		P = f
		goto d
	}
	cS = ao - 1
	if cS == 0 {
		P = f
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bf = cS
	ap = f
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int64(uint64(bf-ap)>>1) + ap
	eN = *(*int64)(unsafe.Add(a, uint32(dV+base.I32_wrap_i64(O)<<3)))
	if uint64(N) < uint64(eN) {
		goto aI
	}
	if O == ao {
		goto aJ
	}
	cT = O + 1
	eO = *(*int64)(unsafe.Add(a, uint32(dV+base.I32_wrap_i64(cT)<<3)))
	if uint64(N) < uint64(eO) {
		P = O
		goto d
	}
	bg = bf
	aq = cT
aK:
	if uint64(aq) < uint64(bg) {
		bf = bg
		ap = aq
		goto aH
	}
	P = aq
d:
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = P
	d = 0
	goto a
J:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a9 = *(*int64)(unsafe.Add(a, uint32(y)+40))
	F = *(*int64)(unsafe.Add(a, uint32(y)+32))
	if uint64(l2) < 16 {
		goto i
	}
	if l1 == 0 {
		goto aL
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch fV {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	default:
	}
i:
	m.StepsLeft = b - 1
	Fn23968(m, l0, 18, 0)
	a = m.M
	b = m.StepsLeft
aL:
	H = -1
aP:
	if H < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = H
	aj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aj == 0 {
		J = f
		goto e
	}
	cJ = aj - 1
	if cJ == 0 {
		J = f
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bb = cJ
	ak = f
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int64(uint64(bb-ak)>>1) + ak
	eL = *(*int64)(unsafe.Add(a, uint32(dS+base.I32_wrap_i64(I)<<3)))
	if uint64(H) < uint64(eL) {
		goto aR
	}
	if I == aj {
		goto aS
	}
	cK = I + 1
	eM = *(*int64)(unsafe.Add(a, uint32(dS+base.I32_wrap_i64(cK)<<3)))
	if uint64(H) < uint64(eM) {
		J = I
		goto e
	}
	bc = bb
	al = cK
aT:
	if uint64(al) < uint64(bc) {
		bb = bc
		ak = al
		goto aQ
	}
	J = al
e:
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = J
	d = 0
	goto a
N:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	d = f
	goto a
S:
	m.StepsLeft = b - 1
	l = Fn24565(m, 56)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto aW
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = dN
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l))) = E
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = E
	m.StepsLeft = b - 1
	bO = Fn24565(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bO
	if bO == dN {
		goto aX
	}
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(bO))) = cx
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	d = f
	goto a
F:
	if l2 < 0 {
		goto a0
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eB = *(*int64)(unsafe.Add(a, uint32(k)+32))
	co = *(*int64)(unsafe.Add(a, uint32(k)+40))
	cp = eB - co
	if uint64(l2) < uint64(cp) {
		goto a1
	}
	u = cp
a2:
	if u == 0 {
		d = f
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(k)+48))
	dD = base.I32_wrap_i64(cq)
	dE = dD * 24
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	dF = dE + fD
	eC = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eD = *(*int64)(unsafe.Add(a, uint32(fE+dD<<3)))
	aZ = co - eD
	cr = eC - aZ
	if uint64(u) < uint64(cr) {
		goto a3
	}
	a0 = cr
a4:
	if 4294967295 <= uint64(a0) {
		goto a5
	}
	v = a0
a6:
	dG = base.I32_wrap_i64(v)
	if dG != 0 {
		goto a7
	}
a8:
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	eE = *(*int64)(unsafe.Add(a, uint32(dH+dE)+8))
	cs = cq + base.I64_extend_i32_u(base.B2i32(v == eE-aZ))
	if uint64(v) < uint64(u) {
		goto a9
	}
	cw = cs
	a4 = v
ba:
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = cw
	eG = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = eG + a4
	d = a4
	goto a
E:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(dC)+48)) = cn
	*(*int64)(unsafe.Add(a, uint32(dC)+40)) = cn
	d = f
	goto a
U:
	if uint64(l2) <= 23 {
		goto bb
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1))) = eA
	d = 24
	goto a
I:
	if l0 == 0 {
		d = f
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn24566(m, fo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto bc
	}
bd:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto be
	}
bf:
	m.StepsLeft = b - 1
	Fn24566(m, l0)
	a = m.M
	b = m.StepsLeft
	d = f
	goto a
H:
	if 8 <= uint64(l2) {
		goto bg
	}
	ci = -1
bh:
	d = ci
	goto a
M:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n != 0 {
		goto bi
	}
bj:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fl
	d = f
	goto a
T:
	if l2 == 0 {
		goto bk
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ed = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint64(ed) < uint64(l2) {
		goto bl
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if eZ != 0 {
		goto bm
	}
	U = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if U == 0 {
		t = f
		goto f
	}
	b2 = U - 1
	if b2 == 0 {
		t = f
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = f
	aN = b2
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int64(uint64(aN-V)>>1) + V
	ee = *(*int64)(unsafe.Add(a, uint32(dk+base.I32_wrap_i64(C)<<3)))
	if uint64(l2) < uint64(ee) {
		goto bo
	}
	if C == U {
		goto bp
	}
	b3 = C + 1
	ef = *(*int64)(unsafe.Add(a, uint32(dk+base.I32_wrap_i64(b3)<<3)))
	if uint64(l2) < uint64(ef) {
		t = C
		goto f
	}
	W = b3
	aO = aN
bq:
	if uint64(W) < uint64(aO) {
		V = W
		aN = aO
		goto bn
	}
	t = W
f:
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = base.I32_wrap_i64(t)
	eg = *(*int64)(unsafe.Add(a, uint32(e0+bt<<3)))
	b4 = l2 - eg
	if base.B2i32(b4 == 0) == 0 {
		goto br
	}
	b5 = t - 1
	dm = base.I32_wrap_i64(b5)
	b6 = *(*int64)(unsafe.Add(a, uint32(dl+dm*24)+8))
	aP = b5
	b7 = b6
	aQ = b6
	dn = dm
bs:
	if uint64(l2) < uint64(b7-aQ) {
		goto bt
	}
	m.StepsLeft = b - 1
	c = Fn24565(m, 56)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto bu
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = do
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	m.StepsLeft = b - 1
	bu = Fn24565(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	if bu == do {
		goto bv
	}
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = b8
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = b9
	s = aP + b9
	if s == b8 {
		goto m
	}
	az = c + 16
	ca = 24
	if base.B2i32(s == 0) == 0 {
		goto bw
	}
bx:
	dr = 1
by:
	if dr != 0 {
		goto bz
	}
bA:
	if c != 0 {
		goto bB
	}
bC:
	goto c
L:
	m.StepsLeft = b - 1
	h = Fn24565(m, 56)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto bD
	}
bE:
	if l0 != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto b
V:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eb = *(*int64)(unsafe.Add(a, uint32(dj+40)))
	ec = *(*int64)(unsafe.Add(a, uint32(dj+32)))
	d = base.I64_extend_i32_u(base.B2i32(eb == ec))
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = aM
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = aM
	d = f
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = A
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = A
	m.StepsLeft = b - 1
	br = Fn24565(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = br
	if br != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn24566(m, h)
	a = m.M
	b = m.StepsLeft
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bG
n:
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = S
	er = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = er
	d = 0
	goto a
bI:
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	S = i
	goto n
bk:
	m.StepsLeft = b - 1
	i = Fn24565(m, 56)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = B
	m.StepsLeft = b - 1
	bs = Fn24565(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bs
	if bs != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn24566(m, i)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto bK
	}
bL:
	goto c
bJ:
	if l0 != 0 {
		goto bM
	}
bN:
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bN
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bL
bl:
	if l0 != 0 {
		goto bO
	}
bP:
	goto c
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto bP
bm:
	if l0 != 0 {
		goto bQ
	}
bR:
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 29
	goto bR
bo:
	W = V
	aO = C - 1
	goto bq
bp:
	t = U
	goto f
br:
	eh = *(*int64)(unsafe.Add(a, uint32(dl+bt*24)+8))
	aP = t
	b7 = eh
	aQ = b4
	dn = bt
	goto bs
bt:
	if l0 != 0 {
		goto bS
	}
bT:
	goto c
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto bT
bu:
	if l0 != 0 {
		goto bU
	}
bV:
	goto c
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bV
bv:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto bW
	}
bX:
	goto c
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bX
m:
	bz = 1
	aB = di
	aC = di
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = fa + aB
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = fb + aB
	en = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = ep
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = *(*int64)(unsafe.Add(a, uint32(fc+aC)))
	*(*int64)(unsafe.Add(a, uint32(dy+aC))) = eq
	if uint64(base.I64_extend_i32_u(bz)) <= uint64(aP) {
		bz = bz + 1
		aB = aB + 24
		aC = aC + 8
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(fd+dn*24)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(dy+base.I32_wrap_i64(s)<<3))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l2
	S = c
	goto n
o:
	dq = 0
	m.StepsLeft = b - 1
	Fn23968(m, l0, 14, dq)
	a = m.M
	b = m.StepsLeft
	dr = dq
	goto by
bw:
	cb = *(*int64)(unsafe.Add(a, uint32(az)))
	X = cb + s
	if uint64(cb) <= uint64(X) {
		goto bZ
	}
b0:
	goto o
b1:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	dp = Fn24568(m, e1, base.I32_wrap_i64(ca*X))
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = X
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	goto bx
bZ:
	ei = base.I64_div_u_s(int64(4294967295), ca)
	if uint64(X) <= uint64(ei) {
		goto b1
	}
	goto b0
bz:
	ds = c + 4
	dt = g + 88
	cc = 8
	if base.B2i32(s == 0) == 0 {
		goto b2
	}
b3:
	dw = 1
b4:
	if dw != 0 {
		goto m
	}
	ek = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(az))) = ek - s
	goto bA
p:
	dv = 0
	m.StepsLeft = b - 1
	Fn23968(m, l0, 14, dv)
	a = m.M
	b = m.StepsLeft
	dw = dv
	goto b4
b2:
	cd = *(*int64)(unsafe.Add(a, uint32(dt)))
	Y = cd + s
	if uint64(cd) <= uint64(Y) {
		goto b5
	}
b6:
	goto p
b7:
	e2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.StepsLeft = b - 1
	du = Fn24568(m, e2, base.I32_wrap_i64(cc*Y))
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(dt))) = Y
	*(*int32)(unsafe.Add(a, uint32(ds))) = du
	goto b3
b5:
	ej = base.I64_div_u_s(int64(4294967295), cc)
	if uint64(Y) <= uint64(ej) {
		goto b7
	}
	goto b6
bB:
	ce = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(ce == 0) == 0 {
		goto b8
	}
b9:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dx != 0 {
		goto ca
	}
cb:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn24566(m, e8)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24566(m, e9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto bC
b8:
	aA = 0
	aR = ce
	aS = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = e3 + aA
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bv+16))))
	if e4 != 1 {
		Z = aR
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bw == 0 {
		goto cd
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	el = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	if uint64(el) <= uint64(aS) {
		by = bx
		goto r
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+aA)))
	if bx == e7 {
		Z = aR
		goto q
	}
	by = bx
r:
	m.StepsLeft = b - 1
	Fn24566(m, by)
	a = m.M
	b = m.StepsLeft
	em = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Z = em
q:
	cf = aS + 1
	if uint64(cf) < uint64(Z) {
		aA = aA + 24
		aR = Z
		aS = cf
		goto cc
	}
	goto b9
cd:
	e5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	by = e5
	goto r
ca:
	*(*int32)(unsafe.Add(a, uint32(dx)+24)) = 0
	goto cb
bi:
	cg = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(cg == 0) == 0 {
		goto ce
	}
cf:
	dz = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if dz != 0 {
		goto cg
	}
ch:
	fj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn24566(m, fj)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	Fn24566(m, fk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, n)
	a = m.M
	b = m.StepsLeft
	goto bj
ce:
	aD = 0
	aT = cg
	aU = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	bC = fe + aD
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bC+16))))
	if ff != 1 {
		aa = aT
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bD == 0 {
		goto cj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bC)))
	es = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	if uint64(es) <= uint64(aU) {
		bF = bE
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bD)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+aD)))
	if bE == fi {
		aa = aT
		goto s
	}
	bF = bE
t:
	m.StepsLeft = b - 1
	Fn24566(m, bF)
	a = m.M
	b = m.StepsLeft
	et = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aa = et
s:
	ch = aU + 1
	if uint64(ch) < uint64(aa) {
		aD = aD + 24
		aT = aa
		aU = ch
		goto ci
	}
	goto cf
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(bC)))
	bF = fg
	goto t
cg:
	*(*int32)(unsafe.Add(a, uint32(dz)+24)) = 0
	goto ch
bg:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fn
	ci = 8
	goto bh
bc:
	cj = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(cj == 0) == 0 {
		goto ck
	}
cl:
	dA = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if dA != 0 {
		goto cm
	}
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn24566(m, fu)
	a = m.M
	b = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	Fn24566(m, fv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, o)
	a = m.M
	b = m.StepsLeft
	goto bd
ck:
	aE = 0
	aV = cj
	aW = 0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = fp + aE
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bG+16))))
	if fq != 1 {
		ab = aV
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bH == 0 {
		goto cp
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bG)))
	eu = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if uint64(eu) <= uint64(aW) {
		bJ = bI
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bH)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+aE)))
	if bI == ft {
		ab = aV
		goto u
	}
	bJ = bI
v:
	m.StepsLeft = b - 1
	Fn24566(m, bJ)
	a = m.M
	b = m.StepsLeft
	ev = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ab = ev
u:
	ck = aW + 1
	if uint64(ck) < uint64(ab) {
		aE = aE + 24
		aV = ab
		aW = ck
		goto co
	}
	goto cl
cp:
	fr = *(*int32)(unsafe.Add(a, uint32(bG)))
	bJ = fr
	goto v
cm:
	*(*int32)(unsafe.Add(a, uint32(dA)+24)) = 0
	goto cn
be:
	cl = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(cl == 0) == 0 {
		goto cq
	}
cr:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if dB != 0 {
		goto cs
	}
ct:
	fB = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn24566(m, fB)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn24566(m, fC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, p)
	a = m.M
	b = m.StepsLeft
	goto bf
cq:
	aF = 0
	aX = cl
	aY = 0
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(p)))
	bK = fw + aF
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bK+16))))
	if fx != 1 {
		ac = aX
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if bL == 0 {
		goto cv
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bK)))
	ew = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	if uint64(ew) <= uint64(aY) {
		bN = bM
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bL)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+aF)))
	if bM == fA {
		ac = aX
		goto w
	}
	bN = bM
x:
	m.StepsLeft = b - 1
	Fn24566(m, bN)
	a = m.M
	b = m.StepsLeft
	ex = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ac = ex
w:
	cm = aY + 1
	if uint64(cm) < uint64(ac) {
		aF = aF + 24
		aX = ac
		aY = cm
		goto cu
	}
	goto cr
cv:
	fy = *(*int32)(unsafe.Add(a, uint32(bK)))
	bN = fy
	goto x
cs:
	*(*int32)(unsafe.Add(a, uint32(dB)+24)) = 0
	goto ct
bb:
	if l0 != 0 {
		goto cw
	}
cx:
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto cx
a0:
	if l0 != 0 {
		goto cy
	}
cz:
	goto b
cy:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto cz
a1:
	u = l2
	goto a2
a3:
	a0 = u
	goto a4
a5:
	v = 4294967295
	goto a6
a7:
	fF = *(*int32)(unsafe.Add(a, uint32(dF)))
	base.MemoryCopy(m, l1, fF+base.I32_wrap_i64(aZ), dG)
	goto a8
a9:
	dI = dH
	a1 = cs
	ad = v
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = u - ad
	dJ = base.I32_wrap_i64(a1) * 24
	dK = dI + dJ
	cu = *(*int64)(unsafe.Add(a, uint32(dK)+8))
	if uint64(ct) < uint64(cu) {
		goto cB
	}
	a2 = cu
cC:
	if 4294967295 <= uint64(a2) {
		goto cD
	}
	ae = a2
cE:
	dL = base.I32_wrap_i64(ae)
	if dL != 0 {
		goto cF
	}
cG:
	dM = *(*int32)(unsafe.Add(a, uint32(k)))
	eF = *(*int64)(unsafe.Add(a, uint32(dM+dJ)+8))
	cv = a1 + base.I64_extend_i32_u(base.B2i32(ae == eF))
	a3 = ad + ae
	if uint64(a3) < uint64(u) {
		dI = dM
		a1 = cv
		ad = a3
		goto cA
	}
	cw = cv
	a4 = a3
	goto ba
cB:
	a2 = ct
	goto cC
cD:
	ae = 4294967295
	goto cE
cF:
	fG = *(*int32)(unsafe.Add(a, uint32(dK)))
	base.MemoryCopy(m, l1+base.I32_wrap_i64(ad), fG, dL)
	goto cG
aW:
	if l0 != 0 {
		goto cH
	}
cI:
	goto b
cH:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto cI
aX:
	m.StepsLeft = b - 1
	Fn24566(m, l)
	a = m.M
	b = m.StepsLeft
	if l0 != 0 {
		goto cJ
	}
cK:
	goto b
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto cK
aY:
	cy = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(cy == 0) == 0 {
		goto cL
	}
cM:
	dO = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if dO != 0 {
		goto cN
	}
cO:
	fM = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn24566(m, fM)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn24566(m, fN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, q)
	a = m.M
	b = m.StepsLeft
	goto aZ
cL:
	aG = 0
	a5 = cy
	a6 = cx
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = fH + aG
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bP+16))))
	if fI != 1 {
		af = a5
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if bQ == 0 {
		goto cQ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bP)))
	eH = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	if uint64(eH) <= uint64(a6) {
		bS = bR
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+aG)))
	if bR == fL {
		af = a5
		goto y
	}
	bS = bR
z:
	m.StepsLeft = b - 1
	Fn24566(m, bS)
	a = m.M
	b = m.StepsLeft
	eI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	af = eI
y:
	cz = a6 + 1
	if uint64(cz) < uint64(af) {
		aG = aG + 24
		a5 = af
		a6 = cz
		goto cP
	}
	goto cM
cQ:
	fJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bS = fJ
	goto z
cN:
	*(*int32)(unsafe.Add(a, uint32(dO)+24)) = 0
	goto cO
aU:
	cA = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(cA == 0) == 0 {
		goto cR
	}
cS:
	dP = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if dP != 0 {
		goto cT
	}
cU:
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn24566(m, fT)
	a = m.M
	b = m.StepsLeft
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	Fn24566(m, fU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, r)
	a = m.M
	b = m.StepsLeft
	goto aV
cR:
	aH = 0
	a7 = cA
	a8 = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = fO + aH
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bT+16))))
	if fP != 1 {
		ag = a7
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if bU == 0 {
		goto cW
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	eJ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	if uint64(eJ) <= uint64(a8) {
		bW = bV
		goto B
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bU)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+aH)))
	if bV == fS {
		ag = a7
		goto A
	}
	bW = bV
B:
	m.StepsLeft = b - 1
	Fn24566(m, bW)
	a = m.M
	b = m.StepsLeft
	eK = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ag = eK
A:
	cB = a8 + 1
	if uint64(cB) < uint64(ag) {
		aH = aH + 24
		a7 = ag
		a8 = cB
		goto cV
	}
	goto cS
cW:
	fQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	bW = fQ
	goto B
cT:
	*(*int32)(unsafe.Add(a, uint32(dP)+24)) = 0
	goto cU
j:
	if G == -1 {
		goto i
	}
	if uint64(G) <= uint64(F) {
		H = G
		goto aP
	}
	goto i
aM:
	cG = -1
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(F) < uint64(ba) {
		goto cX
	}
	cH = ba
cY:
	if ba < 0 {
		goto cZ
	}
	cI = cH
c0:
	G = cI
	goto j
aO:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	cE = 0
	if ai < cE {
		goto c1
	}
	dR = base.B2i32(uint64(ai^9223372036854775807) < uint64(F))
c2:
	if dR != 0 {
		goto c3
	}
	cF = ai + F
c4:
	G = cF
	goto j
aN:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	cC = 0
	if ah < cC {
		goto c5
	}
	dQ = base.B2i32(uint64(ah^9223372036854775807) < uint64(a9))
c6:
	if dQ != 0 {
		goto c7
	}
	cD = ah + a9
c8:
	G = cD
	goto j
c5:
	dQ = base.B2i32(uint64(a9) < uint64(cC-ah))
	goto c6
c7:
	cD = -1
	goto c8
c1:
	dR = base.B2i32(uint64(F) < uint64(cE-ai))
	goto c2
c3:
	cF = -1
	goto c4
cX:
	cH = cG
	goto cY
cZ:
	cI = cG
	goto c0
aR:
	bc = I - 1
	al = ak
	goto aT
aS:
	J = aj
	goto e
k:
	if L == -1 {
		goto h
	}
	if uint64(L) <= uint64(K) {
		N = L
		goto aG
	}
	goto h
aD:
	cP = -1
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(K) < uint64(be) {
		goto c9
	}
	cQ = be
da:
	if be < 0 {
		goto db
	}
	cR = cQ
dc:
	L = cR
	goto k
aF:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	cN = 0
	if an < cN {
		goto dd
	}
	dU = base.B2i32(uint64(an^9223372036854775807) < uint64(K))
de:
	if dU != 0 {
		goto df
	}
	cO = an + K
dg:
	L = cO
	goto k
aE:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	cL = 0
	if am < cL {
		goto dh
	}
	dT = base.B2i32(uint64(am^9223372036854775807) < uint64(bd))
di:
	if dT != 0 {
		goto dj
	}
	cM = am + bd
dk:
	L = cM
	goto k
dh:
	dT = base.B2i32(uint64(bd) < uint64(cL-am))
	goto di
dj:
	cM = -1
	goto dk
dd:
	dU = base.B2i32(uint64(K) < uint64(cN-an))
	goto de
df:
	cO = -1
	goto dg
c9:
	cQ = cP
	goto da
db:
	cR = cP
	goto dc
aI:
	bg = O - 1
	aq = ap
	goto aK
aJ:
	P = ao
	goto d
aB:
	if l0 != 0 {
		goto dl
	}
dm:
	goto b
dl:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto dm
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto az
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto ax
aa:
	if l0 != 0 {
		goto dn
	}
do:
	d = -1
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto do
ab:
	if l0 != 0 {
		goto dp
	}
dq:
	goto b
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto dq
ac:
	dZ = e + 4
	aI = e + 16
	if Q == 0 {
		goto dr
	}
	c1 = Q
ds:
	at = c1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(at) < uint64(as) {
		at = at << 1
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = Q + 1
	c2 = 24
	R = at - Q
	if base.B2i32(R == 0) == 0 {
		goto du
	}
dv:
	d2 = 1
dw:
	if d2 != 0 {
		goto dx
	}
dy:
	if l0 != 0 {
		goto dz
	}
dA:
	goto b
dr:
	c1 = 16
	goto ds
dB:
	eT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bk = eT
	goto ad
C:
	d1 = 0
	m.StepsLeft = b - 1
	Fn23968(m, l0, 14, d1)
	a = m.M
	b = m.StepsLeft
	d2 = d1
	goto dw
du:
	c3 = *(*int64)(unsafe.Add(a, uint32(aI)))
	au = c3 + R
	if uint64(c3) <= uint64(au) {
		goto dC
	}
dD:
	goto C
dE:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	d0 = Fn24568(m, f2, base.I32_wrap_i64(c2*au))
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(aI))) = au
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	goto dv
dC:
	eQ = base.I64_div_u_s(int64(4294967295), c2)
	if uint64(au) <= uint64(eQ) {
		goto dE
	}
	goto dD
dx:
	d3 = g + 88
	c4 = 8
	if base.B2i32(R == 0) == 0 {
		goto dF
	}
dG:
	d6 = 1
dH:
	if d6 != 0 {
		goto dB
	}
	eS = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = eS - R
	goto dy
D:
	d5 = 0
	m.StepsLeft = b - 1
	Fn23968(m, l0, 14, d5)
	a = m.M
	b = m.StepsLeft
	d6 = d5
	goto dH
dF:
	c5 = *(*int64)(unsafe.Add(a, uint32(d3)))
	av = c5 + R
	if uint64(c5) <= uint64(av) {
		goto dI
	}
dJ:
	goto D
dK:
	f3 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.StepsLeft = b - 1
	d4 = Fn24568(m, f3, base.I32_wrap_i64(c4*av))
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(d3))) = av
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d4
	goto dG
dI:
	eR = base.I64_div_u_s(int64(4294967295), c4)
	if uint64(av) <= uint64(eR) {
		goto dK
	}
	goto dJ
dz:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto dA
af:
	if l0 != 0 {
		goto dL
	}
dM:
	goto b
dL:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto dM
ag:
	ay = 0
	dg = c9
	dh = bn
	goto av
ai:
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	aL = f9
	goto g
aj:
	aL = aJ
	goto g
ak:
	aL = aJ
	goto g
al:
	base.MemoryCopy(m, aK, aJ, b1)
	goto am
an:
	bo = db
	goto ao
ap:
	x = 4294967295
	goto aq
ar:
	base.MemoryCopy(m, aL+base.I32_wrap_i64(w), l1+base.I32_wrap_i64(aw), d9)
	goto as
at:
	de = 0
	goto au
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto Z
}
