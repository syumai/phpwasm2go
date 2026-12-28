package p36

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p30"
	"math"
	"unsafe"
)

func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, c, ag, bG, ah, N, aQ, aR, aS, O, aT, aU, ai, aV, aj, bH int32
	var aW, bI, ak, F, bJ, al, aX, bK, bL, bM, bN, bO, bP, P, aY, aZ int32
	var bQ, bR, bS, bT, bU, bV, Q, a0, a1, bW, bX, bY, bZ, b0, b1, am int32
	var b2, d, r, a2, g, a3, a4, b3, an, b4, f, ao, b5, R, b6, a5 int32
	var a6, b7, b8, b9, ca, cb, S, ap, cc, T, i, U, j, V, k, a7 int32
	var cd, ce, cf, aq, cg, ar, a8, y, l, a9, ba, ch, ci, cj, as, ck int32
	var cl, cm, at, cn, co, cp, cq, cr, cs, ct, cu, bb, cv, z, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var W, cO, cP, cQ, cR, au, cS, cT, cU, cV, s, n, av, bc, aw, G int32
	var t, bd, be, o, A, ax, bf, ay, H, X, bg, p, u, az, aA, bh int32
	var aB, aC, q, bi, cW, h, I, cX, bj, bk, bl, J, aD, aE, aF, v int32
	var Y, K, cY, L, aG, Z, bm, aa, ab, cZ, ac, aH, bn, aI, c0, c1 int32
	var bo, c2, bp, c3, c4, bq, c5, c6, br, c7, c8, c9, da, db, ad, dc int32
	var dd, de, df, aJ, dg, dh, di, dj, dk, dl, bs, ae, dm, dn, do, dp int32
	var dq, bt, bu, bv, B, bw, dr, C, ds, dt, du, dv, dw, dx, dy, e int32
	var af, dz, dA, aK, bx, aL, dB, aM, by, dC, dD, aN, aO, dE, bz, bA int32
	var dF, dG, dH, bB, bC, dI, dJ, bD, dK, aP, dL int32
	var bE, D, E, w, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, x, dZ, d0 int64
	bF = m.G0
	c = bF - 80
	m.G0 = c
	base.MemoryFill(m, c, int32(0), int32(76))
	m.StepsLeft = b - 1
	ag = Fn5004(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = bE
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	ah = l0 + l1 - 1
	if l1 != 0 {
		goto C
	}
	ai = l0
	aV = ah
D:
	aj = aV - ai
	if aj < 0 {
		goto E
	}
	ak = aj + 21
	m.StepsLeft = b - 1
	F = Fn5030(m, ak)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	if ak != 0 {
		goto F
	}
G:
	al = aj + 1
	if al != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al + F + 20
	m.StepsLeft = b - 1
	aX = Fn995(m)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aX
	D = -9999999
	*(*int64)(unsafe.Add(a, uint32(aX))) = D
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = D
	bM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = D
	bN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bN)+24)) = D
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bO)+32)) = D
	bP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bP)+40)) = D
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+212)) = 4294967296
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = 0
	m.StepsLeft = b - 1
	aZ = Fn995(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	E = -9999999
	*(*int64)(unsafe.Add(a, uint32(aZ))) = E
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = E
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = E
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bT)+24)) = E
	bU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bU)+32)) = E
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bV)+40)) = E
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(Q)+212)) = 4294967296
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = 0
	m.StepsLeft = b - 1
	a1 = Fn999(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(a1))) = w
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bX)+16)) = w
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = w
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bZ)+24)) = w
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b0)+32)) = w
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b1)+40)) = w
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(am)+72)) = -9999999
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	d = b2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = r - d
	if a2 < 20 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(g) <= 44 {
		goto J
	}
	if uint32(g) <= 79 {
		goto K
	}
	switch g - 80 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
h:
	aP = d + 1
q:
	m.StepsLeft = b - 1
	Fn1012(m, c, 8541738)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL == 0 {
		d = aP
		goto o
	}
c:
	m.StepsLeft = b
	return
l:
	m.G0 = c + 80
	m.StepsLeft = b
	return
C:
	N = l0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = N + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(aR != 32)&base.B2i32(4 < uint32((aR-9)&255)) != 0 {
		goto O
	}
	if uint32(N) < uint32(ah) {
		N = aQ
		goto N
	}
O:
	aS = aQ - 1
	O = ah
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = O - 1
	if uint32(O) <= uint32(aS) {
		goto Q
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(aU == 32)|base.B2i32(uint32((aU-9)&255) < 5) != 0 {
		O = aT
		goto P
	}
Q:
	ai = aS
	aV = aT + 1
	goto D
E:
	m.StepsLeft = b - 1
	Fn1012(m, c, 8643414)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1005(m, aW)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aW
	goto l
F:
	base.MemoryFill(m, F, int32(0), ak)
	goto G
H:
	base.MemoryCopy(m, F, ai, al)
	goto I
m:
	d = d + 1
	goto o
b:
	aP = an
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	af = Fn1013(m, c)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	aK = dA
	bx = 0
	aL = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK&255 == 84 {
		goto T
	}
	aM = bx
	by = aK
U:
	if by&255 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	x = Fn1014(m, c+76, 12)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch aO - 83 {
	case 0:
		goto W
	case 1, 2, 3, 5:
		goto r
	case 4:
		goto X
	case 6:
		goto Y
	default:
	}
	switch aO - 68 {
	case 0:
		goto Z
	case 1, 2, 3:
		goto r
	case 4:
		goto aa
	default:
	}
	if aO == 77 {
		goto ab
	}
r:
	m.StepsLeft = b - 1
	Fn1012(m, c, 8545620)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto c
	}
e:
	bC = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bC
	dI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if dJ != 0 {
		goto s
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD != 0 {
		aK = bD
		bx = aM
		aL = aN
		goto S
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn4982(m, af)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto c
	}
	goto k
t:
	ae = d + bs
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if 6 <= uint32((dm-48)&255) {
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if 10 <= uint32((dn-48)&255) {
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	if do != 90 {
		aP = an
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = dp | dq
	if bt != 0 {
		goto ac
	}
	bu = 68
ad:
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae + 4
	if bt != 0 {
		goto ae
	}
	bv = c + 40
af:
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	bw = Fn1013(m, c)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bw
	C = c + 76
	m.StepsLeft = b - 1
	dT = Fn1015(m, C, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = dT
	m.StepsLeft = b - 1
	dU = Fn1015(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dU
	m.StepsLeft = b - 1
	dV = Fn1015(m, C, 2)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dV
	m.StepsLeft = b - 1
	dW = Fn1015(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dW
	m.StepsLeft = b - 1
	dX = Fn1015(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dX
	m.StepsLeft = b - 1
	dY = Fn1015(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	m.StepsLeft = b - 1
	Fn4982(m, bw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto c
	}
	goto k
u:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if db != 45 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(ad) < 48 {
		goto b
	}
	if ad != 48 {
		goto ag
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 9 <= uint32((dd-49)&255) {
		goto b
	}
v:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if df != 84 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if uint32(aJ) < 48 {
		goto b
	}
	if 50 <= uint32(aJ) {
		goto ah
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((dh-48)&255) {
		goto b
	}
ai:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if di != 58 {
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if 6 <= uint32((dj-48)&255) {
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 10 <= uint32((dk-48)&255) {
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dl != 58 {
		goto b
	}
	bs = 16
	goto t
w:
	e = I
	goto a
x:
	e = K
	goto a
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4982(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1005(m, bo)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if c3 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn996(m, bp)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
am:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if c5 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn996(m, bq)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
ao:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if c7 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1000(m, br)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if c9 == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = da
	goto l
J:
	if uint32(g) <= 10 {
		goto ar
	}
	if g == 32 {
		goto m
	}
	if g != 44 {
		goto h
	}
	goto m
ar:
	if g != 0 {
		goto as
	}
at:
	a3 = 1
	a4 = d + a3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b3 + a3
	d = a4
	goto o
as:
	if uint32(g) < 9 {
		goto h
	}
	if g != 10 {
		goto m
	}
	goto at
i:
	I = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 9 < uint32((cX-48)&255) {
		goto w
	}
	bj = 4
	bk = 2
	bl = r - h
	J = h + bk
	aD = bl - bk
	aE = h + bj
	aF = bl - bj
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD < 2 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 72 < uint32(v) {
		goto av
	}
	if uint32(v) < 48 {
		goto w
	}
	Y = 1
	K = J + Y
	if uint32(v) < 58 {
		J = K
		aD = aD - Y
		aE = aE + Y
		aF = aF - Y
		goto au
	}
	if v != 72 {
		e = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((cY-48)&255) <= 9 {
		goto aw
	}
	goto x
ax:
	if az != 84 {
		e = u
		goto a
	}
	h = u
	goto i
f:
	bi = q + 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cW != 84 {
		e = bi
		goto a
	}
	h = bi
	goto i
g:
	u = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(az) < 48 {
		e = u
		goto a
	}
	if 57 < uint32(az) {
		goto ax
	}
	aA = r - p - 2
	bh = u
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA < 3 {
		goto d
	}
	aB = bh + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32(aC) < 48 {
		e = u
		goto a
	}
	if uint32(aC) < 58 {
		aA = aA - 1
		bh = aB
		goto ay
	}
	if aC != 68 {
		e = u
		goto a
	}
	q = aB
	goto f
j:
	A = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(ax) < 48 {
		e = A
		goto a
	}
	if uint32(ax) <= 57 {
		goto az
	}
	if ax != 84 {
		e = A
		goto a
	}
	h = A
	goto i
n:
	n = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if uint32(av) < 48 {
		e = n
		goto a
	}
	if uint32(av) <= 57 {
		goto aA
	}
	if av != 84 {
		e = n
		goto a
	}
	h = n
	goto i
y:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(W) < 48 {
		goto b
	}
	if W != 48 {
		goto aB
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 9 <= uint32((cP-49)&255) {
		goto b
	}
z:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cR != 84 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(au) < 48 {
		goto b
	}
	if 50 <= uint32(au) {
		goto aC
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((cT-48)&255) {
		goto b
	}
aD:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if 6 <= uint32((cU-48)&255) {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((cV-48)&255) {
		goto b
	}
	bs = 12
	goto t
A:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cj != 45 {
		e = f
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(as) < 48 {
		e = f
		goto a
	}
	if 51 <= uint32(as) {
		goto aE
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((cl-48)&255) {
		e = f
		goto a
	}
aF:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if cm != 84 {
		e = f
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if uint32(at) < 48 {
		e = f
		goto a
	}
	if 50 <= uint32(at) {
		goto aG
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 10 <= uint32((co-48)&255) {
		e = f
		goto a
	}
aH:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if cp != 58 {
		e = f
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 6 <= uint32((cq-48)&255) {
		e = f
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uint32((cr-58)&255) < 246 {
		e = f
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if cs != 58 {
		e = f
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if uint32((ct-54)&255) < 250 {
		e = f
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32((cu-58)&255) < 246 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 20
	m.StepsLeft = b - 1
	bb = Fn1013(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	z = c + 76
	m.StepsLeft = b - 1
	dN = Fn1014(m, z, 4)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cx))) = dN
	cy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cy + 1
	m.StepsLeft = b - 1
	dO = Fn1014(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = dO
	cB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cB + 1
	m.StepsLeft = b - 1
	dP = Fn1014(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cD)+16)) = dP
	cE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cE + 1
	m.StepsLeft = b - 1
	dQ = Fn1014(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cG)+24)) = dQ
	cH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cH + 1
	m.StepsLeft = b - 1
	dR = Fn1014(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cJ)+32)) = dR
	cK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cK + 1
	m.StepsLeft = b - 1
	dS = Fn1014(m, z, 2)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cM)+40)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn4982(m, bb)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	goto k
aI:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((ci-48)&255) {
		e = f
		goto a
	}
	goto A
aJ:
	ar = a2 - 6
	a8 = a7
	y = d + 5
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = a8 & 255
	if 76 < uint32(l) {
		goto aL
	}
	if uint32(l) <= 57 {
		goto aM
	}
	if l != 68 {
		e = f
		goto a
	}
	q = y
	goto f
aN:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(aq) < 48 {
		e = f
		goto a
	}
	if aq == 48 {
		goto aI
	}
	if 50 <= uint32(aq) {
		e = f
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 3 <= uint32((cg-48)&255) {
		e = f
		goto a
	}
	goto A
aO:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 9 <= uint32((cf-49)&255) {
		goto b
	}
	goto u
aP:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 9 <= uint32((ce-49)&255) {
		goto b
	}
	goto y
aQ:
	if uint32(k) <= 87 {
		goto aR
	}
	if k != 89 {
		e = f
		goto a
	}
	s = V
	goto n
aS:
	if k != 68 {
		e = f
		goto a
	}
	q = V
	goto f
aT:
	if S == 48 {
		goto aP
	}
	if 50 <= uint32(S) {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 3 <= uint32((cd-48)&255) {
		goto b
	}
	goto y
aU:
	T = d + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(i) <= 76 {
		goto aV
	}
	if 87 < uint32(i) {
		goto aW
	}
	if i == 77 {
		o = T
		goto j
	}
	if i != 87 {
		e = f
		goto a
	}
	p = T
	goto g
aX:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 10 <= uint32((ca-48)&255) {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 10 <= uint32((cb-48)&255) {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 47 < uint32(S) {
		goto aT
	}
	if S != 45 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if uint32(ap) < 48 {
		goto b
	}
	if ap == 48 {
		goto aO
	}
	if 50 <= uint32(ap) {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 3 <= uint32((cc-48)&255) {
		goto b
	}
	goto u
M:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((b5-58)&255) < 246 {
		goto h
	}
	R = d + 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(R) {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a5 = R + 1
	if 245 < uint32((b6-58)&255) {
		R = a5
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5 - 1
	m.StepsLeft = b - 1
	a6 = Fn1013(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6 + 1
	m.StepsLeft = b - 1
	dM = Fn1014(m, c+76, 9)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(dM)
	m.StepsLeft = b - 1
	Fn4982(m, a6)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	goto k
L:
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(ao) < 48 {
		e = f
		goto a
	}
	if uint32(ao) < 58 {
		goto aU
	}
	if ao == 84 {
		h = f
		goto i
	}
	e = f
	goto a
aZ:
	an = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((b4-48)&255) < 10 {
		goto aX
	}
	goto b
K:
	if g == 45 {
		goto h
	}
	if uint32(g) < 48 {
		goto m
	}
	if uint32(g) < 58 {
		goto aZ
	}
	goto h
aW:
	if i != 89 {
		e = f
		goto a
	}
	s = T
	goto n
a0:
	if i != 68 {
		e = f
		goto a
	}
	q = T
	goto f
a1:
	if uint32(j) <= 87 {
		goto a2
	}
	if j != 89 {
		e = f
		goto a
	}
	s = U
	goto n
a3:
	if j != 68 {
		e = f
		goto a
	}
	q = U
	goto f
aV:
	if 57 < uint32(i) {
		goto a0
	}
	if uint32(i) < 48 {
		e = f
		goto a
	}
	U = d + 3
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 76 < uint32(j) {
		goto a1
	}
	if 57 < uint32(j) {
		goto a3
	}
	if uint32(j) < 48 {
		e = f
		goto a
	}
	V = d + 4
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 76 < uint32(k) {
		goto aQ
	}
	if 57 < uint32(k) {
		goto aS
	}
	if uint32(k) < 48 {
		e = f
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if a7 == 45 {
		goto aN
	}
	goto aJ
a2:
	if j == 77 {
		o = U
		goto j
	}
	if j != 87 {
		e = f
		goto a
	}
	p = U
	goto g
aR:
	if k == 77 {
		o = V
		goto j
	}
	if k != 87 {
		e = f
		goto a
	}
	p = V
	goto g
aL:
	if uint32(l) <= 87 {
		goto a4
	}
	if l != 89 {
		e = f
		goto a
	}
	s = y
	goto n
aM:
	if uint32(l) < 48 {
		e = f
		goto a
	}
	if ar < 3 {
		goto d
	}
	a9 = 1
	ba = y + a9
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ar = ar - a9
	a8 = ch
	y = ba
	goto aK
a4:
	if l == 87 {
		p = y
		goto g
	}
	if l != 77 {
		e = f
		goto a
	}
	o = y
	goto j
aE:
	if as != 51 {
		e = f
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ck&254 != 48 {
		e = f
		goto a
	}
	goto aF
aG:
	if at != 50 {
		e = f
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 5 <= uint32((cn-48)&255) {
		e = f
		goto a
	}
	goto aH
a5:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((cQ-48)&255) {
		goto b
	}
	goto z
aB:
	if uint32(W) < 51 {
		goto a5
	}
	if W != 51 {
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if cO&254 != 48 {
		goto b
	}
	goto z
aC:
	if au != 50 {
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 5 <= uint32((cS-48)&255) {
		goto b
	}
	goto aD
a6:
	if uint32(t) <= 77 {
		goto a7
	}
	if t != 87 {
		e = n
		goto a
	}
	p = G
	goto g
aA:
	bc = 2
	aw = r - s - bc
	G = s + bc
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw < 3 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 68 < uint32(t) {
		goto a6
	}
	if uint32(t) < 48 {
		e = n
		goto a
	}
	bd = 1
	be = G + bd
	if uint32(t) < 58 {
		aw = aw - bd
		G = be
		goto a8
	}
	if t != 68 {
		e = n
		goto a
	}
	q = be - 1
	goto f
a7:
	if t != 77 {
		e = n
		goto a
	}
	o = G
	goto j
az:
	bf = 2
	ay = r - o - bf
	H = o + bf
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay < 3 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(X) <= 67 {
		goto ba
	}
	if X == 87 {
		p = H
		goto g
	}
	if X != 68 {
		e = A
		goto a
	}
	q = H
	goto f
ba:
	bg = 1
	if 10 <= uint32((X-48)&255) {
		e = A
		goto a
	}
	ay = ay - bg
	H = H + bg
	goto a9
p:
	e = aI + 1
	goto a
B:
	ab = aa + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if 9 < uint32((cZ-48)&255) {
		e = ab
		goto a
	}
	ac = aa + 3
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ac) {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(aH) < 48 {
		e = ab
		goto a
	}
	bn = ac + 1
	if uint32(aH) < 58 {
		ac = bn
		goto bb
	}
	if aH != 83 {
		e = ab
		goto a
	}
	aI = bn - 1
	goto p
aw:
	L = aE
	aG = aF
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG < 2 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(Z) <= 76 {
		goto bd
	}
	if Z == 77 {
		goto be
	}
	if Z != 83 {
		e = K
		goto a
	}
	aI = L
	goto p
av:
	if uint32(v) <= 77 {
		goto bf
	}
	if v != 83 {
		e = I
		goto a
	}
	aI = J
	goto p
bf:
	if v != 77 {
		e = I
		goto a
	}
	aa = J - 1
	goto B
bd:
	bm = 1
	if 10 <= uint32((Z-48)&255) {
		goto x
	}
	L = L + bm
	aG = aG - bm
	goto bc
be:
	aa = L - 1
	goto B
aj:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bo
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bq
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = br
	goto aq
bg:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 10 <= uint32((de-48)&255) {
		goto b
	}
	goto v
ag:
	if uint32(ad) < 51 {
		goto bg
	}
	if ad != 51 {
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dc&254 != 48 {
		goto b
	}
	goto v
ah:
	if aJ != 50 {
		goto b
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 5 <= uint32((dg-48)&255) {
		goto b
	}
	goto ai
ac:
	bu = 72
	goto ad
ae:
	bv = c + 44
	goto af
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aL + 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	aM = 1
	by = dB
	goto U
V:
	m.StepsLeft = b - 1
	Fn1012(m, c, 8432625)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto c
	}
	goto s
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aM != 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = x
	goto e
W:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dG)+40)) = x
	goto e
aa:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dF)+24)) = x
	goto e
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d0 = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = d0 + x
	goto e
X:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dZ = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = dZ + x*7
	goto e
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dE))) = x
	goto e
bh:
	*(*int64)(unsafe.Add(a, uint32(bB)+32)) = x
	goto e
}
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bZ, e1, e2, i, ax, b0, ay, b1, e3, az, b2, e4, e5, b3, e6 int32
	var b4, b5, b6, o, e, e7, b7, aA, e8, d, j, e9, F, aB, G, aC int32
	var k, aD, b8, aE, b9, fa, aF, fb, fc, ca, fd, cb, cc, cd, ce, fe int32
	var aG, cf, aH, cg, ff, aI, fg, fh, ch, fi, ci, cj, ck, fj, cl, fk int32
	var fl, fm, fn, fo, H, fp, fq, cm, fr, cn, I, fs, ft, co, fu, cp int32
	var fv, fw, t, u, p, c, f, n, fx, ab, fy, cq, cr, fz, cs, fA int32
	var fB, fC, aJ, ct, v, fD, fE, cu, cv, cw, aK, cx, aL, cy, fF, ac int32
	var fG, fH, cz, fI, cA, cB, cC, fJ, ad, aM, cD, cE, aN, cF, cG, fK int32
	var cH, cI, cJ, cK, fL, aO, fM, cL, cM, aP, J, aQ, K, aR, cN, fN int32
	var fO, aS, cO, cP, cQ, aT, aU, fP, fQ, fR, cR, cS, cT, fS, fT, cU int32
	var ae, aV, cV, g, w, fU, af, fV, cW, fW, cX, fX, aW, cY, fY, aX int32
	var cZ, x, fZ, f0, c0, f1, c1, B, c2, c3, aY, c4, aZ, c5, f2, ag int32
	var f3, f4, c6, f5, c7, c8, c9, f6, da, f7, a0, db, dc, dd, a1, L int32
	var a2, N, a3, de, f8, f9, a4, df, dg, dh, a5, a6, ga, gb, gc, di int32
	var dj, dk, dl, dm, dn, gd, a7, ge, do, dp, gf, gg, gh, a8, gi, dq int32
	var dr, a9, O, ba, P, bb, ds, gj, gk, bc, dt, du, dv, bd, be, gl int32
	var gm, gn, dw, bf, dx, dy, dz, q, gp, bg, ah, dA, dB, dC, bh, bi int32
	var bj, bk, gq, gr, dD, dE, bl, dF, gs, dG, dH, dI, dJ, bm, bn, bo int32
	var bp, gt, gu, dK, dL, bq, gv, dM, dN, gw, gx, gy, y, dO, gz, gA int32
	var br, bs, gB, dP, bt, dQ, ai, aj, gC, dR, gD, gE, dS, bu, dT, bv int32
	var ak, gF, gG, bw, gH, dU, dV, Q, r, gI, R, dW, dX, dY, gJ, al int32
	var gK, bx, dZ, by, S, T, bz, gL, gM, d0, d1, d2, am, an, gN, gO int32
	var gP, gQ, z, d3, gR, gS, bA, bB, gT, d4, bC, d5, ao, ap, gU, d6 int32
	var gV, gW, d7, bD, d8, bE, d9, gX, gY, bF, U, bG, ea, bH, eb, gZ int32
	var bI, g0, g1, ec, g2, ed, ee, ef, g3, aq, eg, eh, bJ, ar, g4, ei int32
	var ej, g5, as, g6, at, g7, ek, g8, el, g9, em, en, eo, ep, bK, C int32
	var eq, ha, hb, bL, D, er, hc, E, hd, he, s, es, hf, au, et, eu int32
	var ev, bM, h, ew, V, hg, ex, bN, l, bO, ey, bP, hh, hi, hj, ez int32
	var bQ, hk, W, eA, eB, eC, av, eD, bR, aw, eE, bS, eF, hl, eG, hm int32
	var eH, eI, bT, eJ, eK, eL, bU, hn, ho, eM, hp, eN, eO, bV, eP, eQ int32
	var eR, hq, X, hr, hs, ht, eS, hu, eT, bW, Y, hv, hw, eU, hx, eV int32
	var bX, Z, hy, hz, eW, hA, eX, hB, eY, bY, hC, hD, hE, aa, hF, hG int32
	var eZ, hH, e0 int32
	_, _, _, _, _, _, _, _, _, _, _ = e4, fb, fg, fG, f3, gx, gz, gR, g0, hh, hn
	A = 0
	if l5 != 0 {
		goto S
	}
	bZ = 46097760
T:
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	if e2 != 0 {
		goto U
	}
	if l5 != 0 {
		goto V
	}
	F = 936
W:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if aB == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if G == 0 {
		goto p
	}
	if l5 != 0 {
		goto X
	}
	aC = 46097744
Y:
	if l5 != 0 {
		goto Z
	}
	k = 944
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	if aD != 0 {
		goto ab
	}
	aF = G
ac:
	m.StepsLeft = b - 1
	fb = Fn5063(m, aC, aF, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = fd
	cc = ca
	cd = aF
ad:
	if G != 0 {
		goto ae
	}
af:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = cd
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	if aG != 0 {
		goto ag
	}
	aI = l1
ah:
	m.StepsLeft = b - 1
	fg = Fn5063(m, aC, aI, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	fi = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ch
	cj = aI
	ck = fi
ai:
	if l1 != 0 {
		goto aj
	}
ak:
	fj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = cj
	cl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	fk = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	m.StepsLeft = b - 1
	fl = Fn5040(m, cl+16, fk)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fl
	fn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fo + l1
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if H != 0 {
		goto al
	}
am:
	if l5 != 0 {
		goto an
	}
	cn = 46097740
ao:
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	if I != 0 {
		goto ap
	}
aq:
	if l5 != 0 {
		goto ar
	}
	cp = 46097748
as:
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	m.StepsLeft = b
	return
d:
	p = u
	c = aA
	f = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch p {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	default:
	}
	if d-f < 2 {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[1]))))
	if g6&32 != 0 {
		goto az
	}
	if 33 <= uint32(as) {
		goto aA
	}
aB:
	E = f + 1
i:
	m.StepsLeft = b - 1
	Fn1312(m, e, f, E)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	s = E
f:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = 2
	ev = s
aC:
	p = 3
	c = ev
	goto e
aD:
	t = aA
	u = 6
	goto d
aE:
	t = A
	u = 5
	goto d
aF:
	t = A
	u = 4
	goto d
aG:
	t = A
	u = 3
	goto d
aH:
	t = A
	u = 2
	goto d
aI:
	t = A
	u = 1
	goto d
aJ:
	t = A
	u = 0
	goto d
S:
	bZ = 46097624
	goto T
U:
	if l5 != 0 {
		goto aK
	}
	i = 936
aL:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if ax != 0 {
		goto aM
	}
	az = l1
aN:
	if l5 != 0 {
		goto aO
	}
	b2 = 46097736
aP:
	m.StepsLeft = b - 1
	e4 = Fn5063(m, b2, az, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = b3
	b5 = az
	b6 = e6
aQ:
	if l1 != 0 {
		goto aR
	}
aS:
	if l5 != 0 {
		goto aT
	}
	o = 912
aU:
	if l5 != 0 {
		goto aV
	}
	e = 46097712
aW:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = b5
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	aA = b7 + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	d = aA + e8
	if l5 != 0 {
		goto aX
	}
	j = 976
aY:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	switch e9 {
	case 0:
		goto aI
	case 1:
		goto aH
	case 2:
		goto aG
	case 3:
		goto aF
	case 4:
		goto aE
	case 5:
		goto aD
	default:
		goto aJ
	}
aK:
	i = 800
	goto aL
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = b0 + l1
	if l5 != 0 {
		goto aZ
	}
	b1 = 940
a0:
	e3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[0])))
	if uint32(ay) < uint32(e3) {
		b4 = ax
		b5 = ay
		b6 = b0
		goto aQ
	}
	az = ay
	goto aN
aZ:
	b1 = 804
	goto a0
aO:
	b2 = 46097600
	goto aP
a:
	m.StepsLeft = b
	return
aR:
	base.MemoryCopy(m, b4+b6+16, l0, l1)
	goto aS
aT:
	o = 776
	goto aU
aV:
	e = 46097576
	goto aW
aX:
	j = 840
	goto aY
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	m.StepsLeft = b - 1
	fv = Fn5040(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fv
	m.StepsLeft = b
	return
V:
	F = 800
	goto W
X:
	aC = 46097608
	goto Y
Z:
	k = 808
	goto aa
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = b8 + G
	if l5 != 0 {
		goto a1
	}
	b9 = 948
a2:
	fa = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[0])))
	if uint32(aE) < uint32(fa) {
		cb = b8
		cc = aD
		cd = aE
		goto ad
	}
	aF = aE
	goto ac
a1:
	b9 = 812
	goto a2
ae:
	ce = 16
	base.MemoryCopy(m, cb+cc+ce, aB+ce, G)
	goto af
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = cf + l1
	if l5 != 0 {
		goto a3
	}
	cg = 948
a4:
	ff = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[0])))
	if uint32(aH) < uint32(ff) {
		ci = aG
		cj = aH
		ck = cf
		goto ai
	}
	aI = aH
	goto ah
a3:
	cg = 812
	goto a4
aj:
	base.MemoryCopy(m, ci+ck+16, l0, l1)
	goto ak
al:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if fp&64 != 0 {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	cm = fq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4982(m, H)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0]))) = 0
	goto am
an:
	cn = 46097604
	goto ao
ap:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if fs&64 != 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(I)))
	co = ft - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4982(m, I)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = 0
	goto aq
ar:
	cp = 46097612
	goto as
b:
	ew = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if uint32(h) <= uint32(d) {
		goto a5
	}
	V = 0
a6:
	if V != 0 {
		goto a7
	}
	ex = ew
a8:
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = V
	if l5 != 0 {
		goto a9
	}
	bN = 46097744
ba:
	if l5 != 0 {
		goto bb
	}
	l = 944
bc:
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if bO != 0 {
		goto bd
	}
	bP = 0
	m.StepsLeft = b - 1
	hh = Fn5063(m, bN, bP, bP)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(hj)+12)) = ez
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if bQ == ez {
		goto be
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	W = bP
	eA = hk
	eB = bQ
bf:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(eA+eB)+16)) = uint8(eC)
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if l4&12 == eC {
		eY = W
		bY = av
		goto bg
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	bR = eD + 16
	aw = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	if av == 0 {
		eH = W
		eI = bR
		bT = aw
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bS = eE + aw
	if l5 != 0 {
		goto bh
	}
	eF = 948
bi:
	hl = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[0])))
	if uint32(bS) < uint32(hl) {
		eN = W
		eO = bR
		bV = aw
		eP = av
		eQ = eE
		eR = bS
		goto bj
	}
	eJ = W
	eK = bR
	eL = aw
	bU = bS
bk:
	m.StepsLeft = b - 1
	hn = Fn5063(m, bN, bU, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	hp = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = eJ
	eO = eK
	bV = eL
	eP = eM
	eQ = hp
	eR = bU
bj:
	if bV != 0 {
		goto bl
	}
bm:
	hq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = eR
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	hr = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if hs&64 != 0 {
		goto t
	}
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	eS = ht - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	if eS != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4982(m, X)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = 0
	if l5 != 0 {
		goto bn
	}
	eT = 46097740
bo:
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	if l5 != 0 {
		goto bp
	}
	bW = 928
bq:
	Y = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	if Y != 0 {
		goto br
	}
bs:
	if l5 != 0 {
		goto bt
	}
	eV = 46097732
bu:
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	if l5 != 0 {
		goto bv
	}
	bX = 984
bw:
	Z = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[0])))
	if Z != 0 {
		goto bx
	}
by:
	if l5 != 0 {
		goto bz
	}
	eX = 46097788
bA:
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	eY = eN + hr
	bY = hB
bg:
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	m.StepsLeft = b - 1
	hD = Fn5040(m, bY+16, hC)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if aa != 0 {
		goto bB
	}
bC:
	if l5 != 0 {
		goto bD
	}
	e0 = 46097748
bE:
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = hD
	*(*int32)(unsafe.Add(a, uint32(l3))) = eY
	m.StepsLeft = b
	return
bF:
	h = f
	goto b
h:
	goto bF
k:
	p = 0
	c = bM
	goto e
bG:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	p = 1
	c = eu
	goto e
v:
	switch et - 4 {
	case 0, 2, 3, 4:
		goto bG
	case 1:
		ev = au
		goto aC
	case 5:
		bM = au
		goto k
	default:
		eu = au
		goto u
	}
bH:
	es = c + 1
	m.StepsLeft = b - 1
	Fn1312(m, e, c, es)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	au = es
	et = 9
	goto v
l:
	ar = bJ + 1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(ar) {
		h = c
		goto b
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ei = ar + 1
	if g4 == 32 {
		ar = ei
		goto bI
	}
	ej = ei - 1
	m.StepsLeft = b - 1
	Fn1312(m, e, c, ej)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = 5
	p = 6
	f = ej
	goto e
bJ:
	if dm != 32 {
		s = c
		goto f
	}
	aq = c + 2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aq) {
		h = c
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	eh = aq + 1
	if eg == 32 {
		aq = eh
		goto bK
	}
	if eg != 61 {
		s = c
		goto f
	}
	bJ = eh - 1
	goto l
w:
	dp = do + 1
	m.StepsLeft = b - 1
	Fn1312(m, e, g, dp)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if gh == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	gi = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if gi != 4 {
		goto c
	}
	dq = 8605869
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	if dr != 0 {
		goto bL
	}
	dv = dq
bM:
	bd = dv
	be = 0
x:
	m.StepsLeft = b - 1
	gl = Fn23599(m, be)
	a = m.M
	b = m.StepsLeft
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	m.StepsLeft = b - 1
	gn = Fn23599(m, gm)
	a = m.M
	b = m.StepsLeft
	if gl-gn != 0 {
		goto c
	}
	if l5 != 0 {
		goto bN
	}
	dw = 46097784
bO:
	bf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if bf == 0 {
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if dx == 0 {
		goto j
	}
	if l5 != 0 {
		goto bP
	}
	dy = 46097780
bQ:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.StepsLeft = b - 1
	q = Fn860(m, bf+16, dx)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	if dz != 0 {
		goto bR
	}
	bg = 46097804
bS:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if dA == 4 {
		goto bT
	}
	dG = ah
	dH = dA
bU:
	if dH == 5 {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	Fn859(m, q)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
c:
	bM = dp
	goto k
y:
	m.StepsLeft = b - 1
	Fn1312(m, e, g, a7)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bM = a7
	goto k
bX:
	dn = g + 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if gd == 62 {
		do = dn
		goto w
	}
	a7 = dn
	goto y
n:
	a7 = g + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = 3
	p = 4
	c = g
	goto e
bY:
	if 26 <= uint32((w-97)&255) {
		goto n
	}
	goto z
ay:
	if d-c < 2 {
		h = c
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dl == 61 {
		bJ = c
		goto l
	}
	if dl != 32 {
		s = c
		goto f
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dm != 61 {
		goto bJ
	}
	bJ = c + 1
	goto l
ax:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(65 <= uint32(aW))&(base.B2i32(uint32(aW) < 91)|base.B2i32(uint32((aW-97)&255) <= 25)) == 0 {
		goto bZ
	}
	aX = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = aX + c + 1
	if uint32(d) <= uint32(cZ) {
		h = c
		goto b
	}
	x = aX + 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[2]))))
	if f0 < 0 {
		aX = x
		goto b0
	}
	c0 = x + c
	m.StepsLeft = b - 1
	Fn1312(m, e, c, c0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if l5 != 0 {
		goto b1
	}
	c1 = 46097720
b2:
	if l5 != 0 {
		goto b3
	}
	B = 920
b4:
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if c2 == 0 {
		ag = x
		goto A
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = c3
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if aY == c3 {
		ag = x
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = c4 + x
	if l5 != 0 {
		goto b5
	}
	c5 = 924
b6:
	f2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[0])))
	if uint32(aZ) < uint32(f2) {
		c7 = aZ
		c8 = aY
		c9 = c4
		goto b7
	}
	ag = aZ
A:
	m.StepsLeft = b - 1
	f3 = Fn5063(m, c1, ag, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = ag
	c8 = c6
	c9 = f5
b7:
	if x != 0 {
		goto b8
	}
b9:
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = c7
	if l5 != 0 {
		goto ca
	}
	da = 992
cb:
	f7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[0])))
	if f7 == 1 {
		goto cc
	}
cd:
	dj = 0
ce:
	if l5 != 0 {
		goto cf
	}
	dk = 46097796
cg:
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = 4
	p = 5
	c = c0
	goto e
aw:
	if l5 != 0 {
		goto ch
	}
	ae = 944
ci:
	if l5 != 0 {
		goto cj
	}
	aV = 952
ck:
	if l5 != 0 {
		goto cl
	}
	cV = 46097744
cm:
	g = c
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d-g < 2 {
		h = g
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fU = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))))
	if fU < 0 {
		goto co
	}
	if uint32(w) <= 62 {
		goto cp
	}
	if 90 < uint32(w) {
		goto bY
	}
	if uint32(w) <= 64 {
		goto n
	}
	goto z
av:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fC = int32(*(*int8)(unsafe.Add(a, uint32(fB)+uint32(_consts[4]))))
	if 0 <= fC {
		goto bH
	}
	aJ = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = aJ + c + 1
	if uint32(d) <= uint32(ct) {
		h = c
		goto b
	}
	v = aJ + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	fE = int32(*(*int8)(unsafe.Add(a, uint32(fD)+uint32(_consts[4]))))
	if fE < 0 {
		aJ = v
		goto cq
	}
	cu = v + c
	cv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if cv == 0 {
		ac = v
		goto B
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = cw
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if aK == cw {
		ac = v
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cx + v
	if l5 != 0 {
		goto cr
	}
	cy = 916
cs:
	fF = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[0])))
	if uint32(aL) < uint32(fF) {
		cA = aL
		cB = aK
		cC = cx
		goto ct
	}
	ac = aL
B:
	m.StepsLeft = b - 1
	fG = Fn5063(m, e, ac, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	fI = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = ac
	cB = cz
	cC = fI
ct:
	if v != 0 {
		goto cu
	}
cv:
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = cA
	ad = 16
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	cD = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if uint32(ad-16) < uint32(cD) {
		goto cx
	}
	if l5 != 0 {
		goto cy
	}
	cG = 1000
cz:
	fK = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	cH = Fn4552(m, fK, aM+16, cD)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto cA
	}
	if l5 != 0 {
		goto cB
	}
	cK = 46097772
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = fL
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if fM != 4 {
		goto C
	}
	cL = 8605869
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aO+16))))
	if cM != 0 {
		goto cD
	}
	cQ = cL
cE:
	aT = cQ
	aU = 0
D:
	m.StepsLeft = b - 1
	fP = Fn23599(m, aU)
	a = m.M
	b = m.StepsLeft
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	m.StepsLeft = b - 1
	fR = Fn23599(m, fQ)
	a = m.M
	b = m.StepsLeft
	if fP-fR != 0 {
		goto C
	}
	if l5 != 0 {
		goto cF
	}
	cR = 46097792
cG:
	*(*int32)(unsafe.Add(a, uint32(cR))) = 1
cH:
	cT = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = cT
	m.StepsLeft = b - 1
	Fn1312(m, e, c, cu)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if fT != 0 {
		goto cJ
	}
	cU = 3
cK:
	au = cu
	et = cU
	goto v
au:
	n = c
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(n) {
		h = n
		goto b
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if fx != 60 {
		goto cM
	}
	cs = n + 1
	m.StepsLeft = b - 1
	Fn1312(m, e, n, cs)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = 1
	p = 2
	c = cs
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = 0
	eu = c
	goto u
cM:
	ab = n + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(ab) {
		h = n
		goto b
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cq = ab + 1
	if fy != 60 {
		ab = cq
		goto cN
	}
	cr = cq - 1
	m.StepsLeft = b - 1
	Fn1312(m, e, n, cr)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	n = cr
	goto cL
cr:
	cy = 780
	goto cs
cu:
	base.MemoryCopy(m, cB+cC+16, c, v)
	goto cv
cx:
	cE = aM + ad
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if uint32(aN-65) < 26 {
		goto cO
	}
	cF = aN
cP:
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(cF)
	ad = ad + 1
	goto cw
cO:
	cF = aN | 32
	goto cP
cy:
	cG = 864
	goto cz
cA:
	if l5 != 0 {
		goto cQ
	}
	cI = 46097772
cR:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cT = cJ
	goto cI
cQ:
	cI = 46097636
	goto cR
cB:
	cK = 46097636
	goto cC
C:
	if l5 != 0 {
		goto cS
	}
	cS = 46097792
cT:
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	goto cH
cD:
	aP = aO + 17
	J = cL
	aQ = 3
	K = cM
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cN = 0
	if base.B2i32(aR == cN)|base.B2i32(aQ == cN) != 0 {
		aT = J
		aU = K
		goto D
	}
	if K != aR {
		goto cV
	}
cW:
	aS = 1
	cO = J + aS
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cP != 0 {
		aP = aP + aS
		J = cO
		aQ = aQ - aS
		K = cP
		goto cU
	}
	cQ = cO
	goto cE
cV:
	m.StepsLeft = b - 1
	fN = Fn23599(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fO = Fn23599(m, aR)
	a = m.M
	b = m.StepsLeft
	if fN != fO {
		aT = J
		aU = K
		goto D
	}
	goto cW
cF:
	cR = 46097656
	goto cG
cS:
	cS = 46097656
	goto cT
cJ:
	cU = 5
	goto cK
ch:
	ae = 808
	goto ci
cj:
	aV = 816
	goto ck
cl:
	cV = 46097608
	goto cm
co:
	af = g + 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(af) {
		h = g
		goto b
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cW = af + 1
	fW = int32(*(*int8)(unsafe.Add(a, uint32(fV)+uint32(_consts[3]))))
	if fW < 0 {
		af = cW
		goto cX
	}
	cX = cW - 1
	m.StepsLeft = b - 1
	Fn1312(m, e, g, cX)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	g = cX
	goto cn
cp:
	if w == 47 {
		goto bX
	}
	if w != 62 {
		goto n
	}
	do = g
	goto w
bZ:
	cY = c + 1
	m.StepsLeft = b - 1
	Fn1312(m, e, c, cY)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	s = cY
	goto f
b1:
	c1 = 46097584
	goto b2
b3:
	B = 784
	goto b4
b5:
	c5 = 788
	goto b6
b8:
	base.MemoryCopy(m, c8+c9+16, c, x)
	goto b9
ca:
	da = 856
	goto cb
cc:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	db = 8578830
	dc = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dc == 0 {
		goto cY
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a0+16))))
	if dd != 0 {
		goto cZ
	}
	dh = db
c0:
	a5 = dh
	a6 = 0
E:
	m.StepsLeft = b - 1
	ga = Fn23599(m, a6)
	a = m.M
	b = m.StepsLeft
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	m.StepsLeft = b - 1
	gc = Fn23599(m, gb)
	a = m.M
	b = m.StepsLeft
	di = ga - gc
c1:
	if di == 0 {
		dj = 1
		goto ce
	}
	goto cd
cY:
	di = 0
	goto c1
cZ:
	a1 = a0 + 17
	L = db
	a2 = dc - 1
	N = dd
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	de = 0
	if base.B2i32(a3 == de)|base.B2i32(a2 == de) != 0 {
		a5 = L
		a6 = N
		goto E
	}
	if N != a3 {
		goto c3
	}
c4:
	a4 = 1
	df = L + a4
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if dg != 0 {
		a1 = a1 + a4
		L = df
		a2 = a2 - a4
		N = dg
		goto c2
	}
	dh = df
	goto c0
c3:
	m.StepsLeft = b - 1
	f8 = Fn23599(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f9 = Fn23599(m, a3)
	a = m.M
	b = m.StepsLeft
	if f8 != f9 {
		a5 = L
		a6 = N
		goto E
	}
	goto c4
cf:
	dk = 46097660
	goto cg
bL:
	a9 = a8 + 17
	O = dq
	ba = 3
	P = dr
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ds = 0
	if base.B2i32(bb == ds)|base.B2i32(ba == ds) != 0 {
		bd = O
		be = P
		goto x
	}
	if P != bb {
		goto c6
	}
c7:
	bc = 1
	dt = O + bc
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if du != 0 {
		a9 = a9 + bc
		O = dt
		ba = ba - bc
		P = du
		goto c5
	}
	dv = dt
	goto bM
c6:
	m.StepsLeft = b - 1
	gj = Fn23599(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gk = Fn23599(m, bb)
	a = m.M
	b = m.StepsLeft
	if gj != gk {
		bd = O
		be = P
		goto x
	}
	goto c7
j:
	bF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	if bF == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if U == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	if bG != 0 {
		goto c8
	}
	bI = U
c9:
	m.StepsLeft = b - 1
	g0 = Fn5063(m, cV, bI, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ed = bI
	ee = g2
	ef = ec
da:
	if U != 0 {
		goto db
	}
dc:
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = ed
	goto c
bN:
	dw = 46097648
	goto bO
bP:
	dy = 46097644
	goto bQ
bR:
	bg = 46097668
	goto bS
m:
	dM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dM == 0 {
		goto F
	}
	if dz != 0 {
		goto dd
	}
	dN = 1028
de:
	gw = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[0])))
	if gw != 0 {
		goto g
	}
	gx = 46101656
	gy = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, uint32(gy)+292))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dO == 0 {
		goto df
	}
	br = dO
dg:
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	gB = *(*int32)(unsafe.Add(a, _consts[7]))
	dP = *(*int32)(unsafe.Add(a, uint32(bs+(gB|br)<<2)))
	if dP == -1 {
		goto G
	}
	bt = dP + bs
	dQ = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if dQ == y {
		bv = bt
		goto H
	}
	ai = bt
	aj = dQ
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if base.B2i32(aj == 0)|base.B2i32(gC != br) != 0 {
		goto I
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dR != gD {
		goto I
	}
	m.StepsLeft = b - 1
	gE = Fn23700(m, aj+16, y+16, dR)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		bv = ai
		goto H
	}
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if dS == -1 {
		goto G
	}
	bu = dS + bs
	dT = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if dT != y {
		ai = bu
		aj = dT
		goto dh
	}
	bv = bu
H:
	ak = bv
di:
	if ak == 0 {
		goto g
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if gF != 7 {
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	bw = Fn4552(m, gG, 8817276, 9)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto g
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if gH != 6 {
		goto g
	}
	dU = dM + 16
	dV = *(*int32)(unsafe.Add(a, uint32(bw)))
	Q = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	m.StepsLeft = b - 1
	r = Fn5030(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	R = r + 16
	if Q != 0 {
		goto dj
	}
dk:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(R+Q))) = uint8(dW)
	dX = 58
	m.StepsLeft = b - 1
	dY = Fn23705(m, R, dX)
	a = m.M
	b = m.StepsLeft
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if gJ == dX {
		goto dl
	}
	al = dW
dm:
	if al != 0 {
		goto dn
	}
do:
	bx = 0
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dZ == bx {
		am = dU
		an = bx
		goto o
	}
	by = r + 17
	S = dU
	T = dZ
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bz == 0 {
		goto dq
	}
	if T == bz {
		goto J
	}
	m.StepsLeft = b - 1
	gL = Fn23599(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gM = Fn23599(m, bz)
	a = m.M
	b = m.StepsLeft
	if gL == gM {
		goto J
	}
	am = S
	an = T
o:
	m.StepsLeft = b - 1
	gN = Fn23599(m, an)
	a = m.M
	b = m.StepsLeft
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	m.StepsLeft = b - 1
	gP = Fn23599(m, gO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	m.StepsLeft = b - 1
	Fn4982(m, r)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if gN-gP == 0 {
		goto F
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if d3 == 0 {
		goto dr
	}
	bA = d3
ds:
	bB = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bB+(gT|bA)<<2)))
	if d4 == -1 {
		goto K
	}
	bC = d4 + bB
	d5 = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if d5 == z {
		bE = bC
		goto L
	}
	ao = bC
	ap = d5
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if base.B2i32(ap == 0)|base.B2i32(gU != bA) != 0 {
		goto M
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if d6 != gV {
		goto M
	}
	m.StepsLeft = b - 1
	gW = Fn23700(m, ap+16, z+16, d6)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		bE = ao
		goto L
	}
M:
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if d7 == -1 {
		goto K
	}
	bD = d7 + bB
	d8 = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if d8 != z {
		ao = bD
		ap = d8
		goto dt
	}
	bE = bD
L:
	d9 = bE
du:
	m.StepsLeft = b - 1
	Fn859(m, q)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if d9 == 0 {
		goto c
	}
	goto j
bT:
	dB = ah + 16
	dC = 8556461
	if dB == dC {
		goto dv
	}
	bh = dB
	bi = dC
	bj = 4
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		goto dx
	}
	bk = 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+uint32(_consts[8]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[8]))))
	if dD == dE {
		bh = bh + bk
		bi = bi + bk
		bj = bj - bk
		goto dw
	}
	bl = dD - dE
N:
	if bl == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	gs = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = dF
	dH = gs
	goto bU
dv:
	bl = 0
	goto N
dx:
	bl = 0
	goto N
bV:
	dI = dG + 16
	dJ = 8485294
	if dI == dJ {
		goto dy
	}
	bm = dI
	bn = dJ
	bo = 5
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 0 {
		goto dA
	}
	bp = 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+uint32(_consts[8]))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[8]))))
	if dK == dL {
		bm = bm + bp
		bn = bn + bp
		bo = bo - bp
		goto dz
	}
	bq = dK - dL
O:
	if bq == 0 {
		goto m
	}
	goto bW
dy:
	bq = 0
	goto O
dA:
	bq = 0
	goto O
F:
	m.StepsLeft = b - 1
	Fn859(m, q)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto j
dd:
	dN = 892
	goto de
df:
	m.StepsLeft = b - 1
	gz = Fn4536(m, y)
	a = m.M
	b = m.StepsLeft
	gA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = gA
	goto dg
G:
	ak = 0
	goto di
dj:
	base.MemoryCopy(m, R, dV+16, Q)
	goto dk
dl:
	al = dY
	goto dm
dn:
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(gK)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al - R
	goto do
dB:
	am = d1
	an = bx
	goto o
dq:
	am = S
	an = T
	goto o
J:
	d0 = 1
	d1 = S + d0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if d2 != 0 {
		by = by + d0
		S = d1
		T = d2
		goto dp
	}
	goto dB
dr:
	m.StepsLeft = b - 1
	gR = Fn4536(m, z)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bA = gS
	goto ds
K:
	d9 = 0
	goto du
c8:
	ea = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = ea + U
	if l5 != 0 {
		goto dC
	}
	eb = 948
dD:
	gZ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[0])))
	if uint32(bH) < uint32(gZ) {
		ed = bH
		ee = ea
		ef = bG
		goto da
	}
	bI = bH
	goto c9
dC:
	eb = 812
	goto dD
db:
	base.MemoryCopy(m, ee+ef+16, bF+16, U)
	goto dc
az:
	at = f + 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(at) {
		goto h
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ek = at + 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[1]))))
	if g8&32 != 0 {
		at = ek
		goto dE
	}
	el = ek - 1
	m.StepsLeft = b - 1
	Fn1313(m, e, f, el, 0, 32)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	s = el
	goto f
dF:
	m.StepsLeft = b - 1
	Fn1313(m, e, f, D, 1, 39)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	s = D
	goto f
dG:
	bL = ep
	D = f + 2
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = bL & 255
	if base.B2i32(er == 39)|base.B2i32(er == 62) == 0 {
		goto dI
	}
	if uint32(bL&255) <= 39 {
		goto dF
	}
	E = eo
	goto i
dJ:
	bK = en
	C = f + 2
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = bK & 255
	if base.B2i32(eq == 34)|base.B2i32(eq == 62) == 0 {
		goto dL
	}
	if 34 < uint32(bK&255) {
		E = em
		goto i
	}
	m.StepsLeft = b - 1
	Fn1313(m, e, f, C, 1, 34)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	s = C
	goto f
dM:
	eo = f + 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ep == 62 {
		E = eo
		goto i
	}
	goto dG
dN:
	em = f + 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if en == 62 {
		E = em
		goto i
	}
	goto dJ
aA:
	if uint32(as) < 35 {
		goto dN
	}
	if uint32(as) < 40 {
		goto dM
	}
	goto aB
dL:
	if uint32(d) <= uint32(C) {
		goto h
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bK = ha
	C = C + 1
	goto dK
dI:
	if uint32(d) <= uint32(D) {
		goto h
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bL = hc
	D = D + 1
	goto dH
a5:
	V = d - h
	goto a6
a7:
	if V != 0 {
		goto dO
	}
dP:
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	ex = hg
	goto a8
dO:
	base.MemoryCopy(m, ew+16, h, V)
	goto dP
a9:
	bN = 46097608
	goto ba
s:
	eJ = eH
	eK = eI
	eL = bT
	bU = bT
	goto bk
be:
	eG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	hm = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	eH = 0
	eI = eG + 16
	bT = hm
	goto s
bb:
	l = 808
	goto bc
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	W = ey
	eA = ey
	eB = bO
	goto bf
bh:
	eF = 812
	goto bi
bl:
	base.MemoryCopy(m, eP+eQ+16, eO, bV)
	goto bm
bn:
	eT = 46097604
	goto bo
bp:
	bW = 792
	goto bq
br:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if hv&64 != 0 {
		goto P
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Y)))
	eU = hw - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4982(m, Y)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
P:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[0]))) = 0
	goto bs
bt:
	eV = 46097596
	goto bu
bv:
	bX = 848
	goto bw
bx:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hy&64 != 0 {
		goto Q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(Z)))
	eW = hz - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	if eW != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4982(m, Z)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[0]))) = 0
	goto by
bz:
	eX = 46097652
	goto bA
bB:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if hF&64 != 0 {
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aa)))
	eZ = hG - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eZ
	if eZ != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4982(m, aa)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0]))) = 0
	goto bC
bD:
	e0 = 46097612
	goto bE
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, fD, aS, d, k, bl, cM, c, cN, cO, i, h, l, p, fE, ab int32
	var u, aT, au, av, cP, aw, fF, cQ, fG, fH, fI, cR, bm, fJ, bn, fK int32
	var bo, fL, fM, fN, cS, bp, fO, bq, br, cT, bs, bt, ac, bu, ad, ae int32
	var af, ag, ah, bv, aU, aV, aW, aX, cU, cV, cW, cX, cY, fP, cZ, aY int32
	var bw, bx, c0, by, bz, c1, c2, fQ, bA, c3, c4, c5, aZ, bB, bC, bD int32
	var bE, fR, ai, N, c6, c7, c8, c9, da, db, a0, bF, dc, dd, bG, bH int32
	var de, df, fS, dg, dh, di, ax, ay, az, aA, aB, j, e, a1, a2, aC int32
	var bI, v, f, I, n, bJ, aj, bK, fT, dj, dk, dl, aD, fU, fV, dm int32
	var O, ak, fW, g, P, q, aE, bL, fX, fY, dn, fZ, do, bM, bN, dp int32
	var dq, dr, ds, dt, du, bO, J, aF, dv, dw, bP, bQ, f0, f1, dx, bR int32
	var dy, dz, f2, f3, dA, aG, f4, f5, dB, dC, dD, aH, dE, bS, bT, f6 int32
	var f7, dF, bU, dG, dH, f8, f9, dI, a3, bV, ga, dJ, dK, gb, gc, dL int32
	var dM, aI, dN, dO, bW, bX, gd, ge, bY, dP, dQ, dR, gf, gg, dS, a4 int32
	var dT, gh, dU, dV, gi, gj, al, gk, dW, dX, dY, bZ, dZ, am, d0, gl int32
	var b0, aJ, d1, d2, d3, gm, gn, d4, b1, gp, gq, d5, b2, d6, an, d7 int32
	var d8, d9, gr, b3, aK, ea, eb, aL, ec, gs, gt, ed, ee, ef, gu, eg int32
	var b4, gv, ao, b5, eh, ei, a5, ej, ek, gw, el, gx, gy, gz, em, en int32
	var gA, gB, eo, gC, gD, a6, a7, ep, eq, er, es, b6, et, eu, b7, b8 int32
	var ev, ew, ex, b9, ca, gE, ey, ez, eA, gF, gG, gH, gI, gJ, eB, gK int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, eC, co, cp, cq, cr, cs, ct, eD, gL, w int32
	var x, y, z, A, B, C, D, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var E, F, r, ap, s, G, t, H, eN, bh, aM, eO, gM, eP, gN, gO int32
	var gP, eQ, cu, gQ, cv, gR, cw, gS, gT, gU, eR, cx, gV, gW, cy, eS int32
	var eT, cz, K, aq, aN, gX, eU, gY, gZ, g0, g1, cA, eV, eW, g2, eX int32
	var eY, eZ, g3, e0, g4, g5, g6, e1, g7, cB, e2, e3, e4, g8, e5, ar int32
	var e6, e7, e8, g9, e9, ha, hb, hc, fa, cC, aO, fb, fc, cD, fd, cE int32
	var hd, cF, he, hf, fe, hg, ff, fg, fh, hh, o, fi, fj, as, aP, hi int32
	var fk, hj, hk, hl, hm, fl, cG, fm, hn, ho, fn, fo, hp, fp, hq, hr int32
	var hs, fq, ht, fr, cH, fs, ft, hu, hv, hw, hx, fu, hy, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa int32
	var hz, hA, hB, hC, hD, hE, hF, cI, L, fv, fw, fx, bi, fy, hG, hH int64
	var hI, hJ, bj, cJ, fz, hK, hL, hM, hN, aQ, cK, fA, hO, hP, hQ, hR int64
	var fB, cL, fC int64
	var hS, hT, aR, hU, hV, at float64
	_, _, _, _, _, _ = fL, fT, gS, g4, he, hq
	bk = 0
	fD = m.G0
	aS = fD - 1120
	m.G0 = aS
	d = l0
	k = l1
	bl = l2
	cM = l3
	c = aS
	cN = bk
	cO = bk
	i = l0 + 4
	h = bk
	l = aS + 1109
	p = aS + 32 | 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ab = bl
	u = cM
	aT = fE
	au = cN
	av = cO
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = aT & 255
	if cP != 37 {
		goto J
	}
	bq = 1
	br = 0
	cT = 32
	bs = int32(*(*int8)(unsafe.Add(a, uint32(ab)+1)))
	if base.B2i32(bs < br)|base.B2i32(uint32((bs-97)&255) < 26) != 0 {
		goto K
	}
	bt = 0
	ac = ab + 2
	bu = bs
	ad = bt
	ae = bt
	af = bt
	ag = bq
	ah = cT
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu & 255
	switch bv - 43 {
	case 0:
		goto M
	case 1, 3, 4:
		goto N
	case 2:
		cU = 0
		cV = ad
		cW = ae
		cX = af
		cY = ah
		goto t
	case 5:
		goto O
	default:
	}
	switch bv - 32 {
	case 0:
		goto P
	default:
	case 3:
		goto Q
	}
N:
	cZ = (bu - 48) & 255
	if uint32(cZ) <= 9 {
		goto R
	}
	if bv != 42 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	c3 = bA >> 31
	c4 = 0
	if c4 <= bA {
		goto T
	}
	c5 = c4
U:
	aZ = ac
	bB = u + 4
	bC = bA ^ c3 - c3
	bD = c5
	bE = 1
u:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	ai = aZ
	N = bB
	c6 = fR
	c7 = bC
	c8 = bD
	c9 = bE
V:
	if c6&255 != 46 {
		goto W
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	db = da - 48
	if uint32(db&255) <= 9 {
		goto X
	}
	dg = 1
	if da != 42 {
		goto Y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	if dh < 0 {
		goto Z
	}
	di = dh
aa:
	ax = ai + 2
	ay = N + 4
	az = dg
	aA = di
h:
	j = ax
	e = ay
	a1 = ad
	a2 = ae
	aC = af
	bI = c8
	v = az
	f = aA
	I = c7
	n = ah
	bJ = c9
ab:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch aj - 104 {
	case 0:
		goto ac
	case 1, 3, 5, 6, 7:
		g = j
		P = aj
		q = br
		goto v
	case 2:
		goto ad
	case 4:
		goto ae
	case 8:
		goto af
	default:
	}
	if aj == 122 {
		goto ag
	}
	if aj == 116 {
		goto ah
	}
	if aj != 76 {
		g = j
		P = aj
		q = br
		goto v
	}
	O = j + 1
	ak = 6
e:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	g = O
	P = fW
	q = ak
v:
	aE = P & 255
	if aE == 0 {
		ab = g
		u = e
		aT = P
		au = f
		av = I
		goto I
	}
	switch aE - 83 {
	case 0:
		er = g
		goto w
	case 1, 2, 3, 4, 6, 8, 9, 10, 11, 12, 13, 14, 15, 21, 23, 25, 26, 30, 31, 33, 35, 36:
		goto l
	case 5, 37:
		goto ai
	case 7:
		goto aj
	case 16:
		goto ak
	case 17, 22:
		goto al
	case 18, 19:
		goto x
	case 20, 24:
		goto y
	case 27:
		goto am
	case 28:
		goto an
	case 29:
		goto ao
	case 32:
		goto ap
	case 34:
		goto aq
	default:
	}
	switch aE - 69 {
	case 0, 1:
		goto x
	case 2, 3:
		goto y
	default:
	}
	if aE != 37 {
		goto l
	}
	gz = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(gz)
	em = e
	en = c + 30
ar:
	w = g
	x = em
	y = 1
	z = en
	A = 0
	B = f
	C = 32
	D = h
b:
	eE = w
	eF = x
	eG = y
	eH = z
	eI = A
	eJ = 0
	eK = B
	eL = C
	eM = D
as:
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = eG
	E = eE
	F = eF
	r = eH
	ap = eI
	s = eJ
	G = eK
	t = eL
	H = eM
f:
	eN = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(bJ&base.B2i32(bI == 1) == eN)|base.B2i32(uint32(I) <= uint32(bh)) == eN {
		goto at
	}
	if k == 0 {
		aO = bh
		fb = r
		fc = I
		goto z
	}
	ar = bh
	e6 = r
	e7 = I
au:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e8 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn5067(m, d, ar)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = hb
	cC = hc
ax:
	if ar != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + cC
	o = e7
aA:
	fi = 0
	if bJ&base.B2i32(bI == fi) == fi {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if uint32(o) <= uint32(fj) {
		goto m
	}
	as = o - fj
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto aB
	}
	if aP == 0 {
		goto aC
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	fo = fn + as
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fo) < uint32(hp) {
		fr = aP
		cH = as
		fs = fn
		goto aD
	}
	fp = fo
aE:
	m.StepsLeft = b - 1
	hq = Fn5063(m, d, fp, 0)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	ht = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fr = fq
	cH = o - hs
	fs = ht
aD:
	if cH != 0 {
		goto aF
	}
aG:
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	hu = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = hu + (o - hv)
m:
	if s == 0 {
		Q = d
		R = k
		S = E
		T = F
		U = c
		V = G
		W = o
		X = i
		Y = H
		Z = l
		aa = p
		goto c
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if hw&64 != 0 {
		Q = d
		R = k
		S = E
		T = F
		U = c
		V = G
		W = o
		X = i
		Y = H
		Z = l
		aa = p
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(s)))
	fu = hx - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fu
	if fu != 0 {
		Q = d
		R = k
		S = E
		T = F
		U = c
		V = G
		W = o
		X = i
		Y = H
		Z = l
		aa = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, s)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	Q = d
	R = k
	S = E
	T = F
	U = c
	V = G
	W = o
	X = i
	Y = H
	Z = l
	aa = p
c:
	d = Q
	k = R
	bl = S + 1
	cM = T
	c = U
	cN = V
	cO = W
	i = X
	h = Y
	l = Z
	p = aa
	goto H
n:
	ct = 1
	eD = cq - ct
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(cp)
	gL = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	w = g
	x = co
	y = gL + ct
	z = eD
	A = ct
	B = cr
	C = n
	D = cs
	goto b
aH:
	eC = 0
	E = g
	F = cg
	r = cf
	ap = eC
	s = eC
	G = ch
	t = n
	H = ci
	goto f
o:
	co = cl
	cp = cj
	cq = ck
	cr = cm
	cs = cn
	goto n
A:
	if ce == 0 {
		goto aH
	}
	cj = ce
	ck = cf
	cl = cg
	cm = ch
	cn = ci
	goto o
B:
	E = g
	F = aH
	r = a3
	ap = bV
	s = 0
	G = f
	t = n
	H = h
	goto f
p:
	w = g
	x = e + 4
	y = cb
	z = cc
	A = cd
	B = f
	C = 32
	D = h
	goto b
i:
	w = bd
	x = be
	y = bf
	z = bg
	A = 0
	B = f
	C = n
	D = h
	goto b
j:
	ce = a9
	cf = ba
	cg = a8
	ch = bb
	ci = bc
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7
	eB = 16
	m.StepsLeft = b - 1
	Fn4517(m, eB, 9005820, c+eB)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	co = am
	cp = 43
	cq = b1
	cr = f
	cs = aJ
	goto n
l:
	gI = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(gI)
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(gJ)
	w = g
	x = e
	y = 2
	z = c + 30
	A = 0
	B = f
	C = 32
	D = h
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	m.StepsLeft = b - 1
	Fn4515(m, 1, 8616595, c)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto l
aK:
	if eq != 112 {
		goto aL
	}
	b8 = ep
aM:
	ev = 4
	ew = e + ev
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	cL = fB
	ex = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = ex - 1
	ca = b9 + l
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cL)&15)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(gE)
	fC = int64(uint64(cL) >> (uint(base.I64_extend_i32_u(ev)) % 64))
	if fC != 0 {
		cL = fC
		ex = b9
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - b9
	if fB == 0 {
		goto aO
	}
	ez = 2
	eA = ca - ez
	gF = 30768
	*(*uint16)(unsafe.Add(a, uint32(eA))) = uint16(gF)
	gG = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	w = b8
	x = ew
	y = gG + ez
	z = eA
	A = 0
	B = f
	C = 32
	D = h
	goto b
w:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	if uint32(f) < uint32(b6) {
		goto aP
	}
	et = b6
aQ:
	if v != 0 {
		goto aR
	}
	eu = b6
aS:
	bd = er
	be = e + 4
	bf = eu
	bg = es + 16
	goto i
q:
	ep = a6 + 1
	eq = a7 & 255
	if eq != 83 {
		goto aK
	}
	er = ep
	goto w
K:
	aB = 0
	j = ab + bq
	e = u
	a1 = aB
	a2 = aB
	aC = aB
	bI = bq
	v = aB
	f = au
	I = av
	n = cT
	bJ = aB
	goto ab
aT:
	m.G0 = c + 1120
	m.StepsLeft = b
	return
J:
	if cP == 0 {
		goto aT
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto aU
	}
	if aw == 0 {
		goto aV
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bn = fJ + 1
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bn) < uint32(fK) {
		cS = aw
		bp = bn
		goto aW
	}
	bo = bn
aX:
	m.StepsLeft = b - 1
	fL = Fn5063(m, d, bo, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = fN
	bp = bo
aW:
	*(*uint8)(unsafe.Add(a, uint32(cS+bp+15))) = uint8(aT)
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = bp
	Q = d
	R = k
	S = ab
	T = u
	U = c
	V = au
	W = av
	X = i
	Y = h
	Z = l
	aa = p
	goto c
aU:
	if aw != 0 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	Fn5067(m, d, 1)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = fH
	bm = fI
a0:
	*(*int32)(unsafe.Add(a, uint32(i))) = bm + 1
	*(*uint8)(unsafe.Add(a, uint32(cR+bm))) = uint8(aT)
	Q = d
	R = k
	S = ab
	T = u
	U = c
	V = au
	W = av
	X = i
	Y = h
	Z = l
	aa = p
	goto c
aY:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 1 < uint32(fF-cQ) {
		cR = aw
		bm = cQ
		goto a0
	}
	goto aZ
a:
	m.StepsLeft = b
	return
aV:
	bo = 1
	goto aX
t:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ac = ac + 1
	bu = fP
	ad = cV
	ae = cW
	af = cX
	ag = cU
	ah = cY
	goto L
k:
	cU = ag
	cV = aU
	cW = aV
	cX = aW
	cY = aX
	goto t
O:
	aU = ad
	aV = ae
	aW = af
	aX = 48
	goto k
P:
	aU = 1
	aV = ae
	aW = af
	aX = ah
	goto k
Q:
	aU = ad
	aV = ae
	aW = 1
	aX = ah
	goto k
M:
	aU = ad
	aV = 1
	aW = af
	aX = ah
	goto k
R:
	aY = ac
	bw = cZ
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if 9 < uint32((bx-48)&255) {
		goto a2
	}
	c0 = aY + 1
	by = bw*10 + bx - 48
	if by < 214748364 {
		aY = c0
		bw = by
		goto a1
	}
	bz = c0
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 1
	c2 = bz + c1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if uint32((fQ-48)&255) < 10 {
		bz = c2
		goto a3
	}
	aZ = c2
	bB = u
	bC = by
	bD = ag
	bE = c1
	goto u
a2:
	ai = aY
	N = u
	c6 = bx
	c7 = bw
	c8 = ag
	c9 = 1
	goto V
S:
	aZ = ac - 1
	bB = u
	bC = av
	bD = ag
	bE = 0
	goto u
T:
	c5 = ag
	goto U
W:
	ax = ai
	ay = N
	az = 0
	aA = au
	goto h
X:
	a0 = ai + 2
	bF = db
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if 9 < uint32((dc-48)&255) {
		goto a5
	}
	dd = a0 + 1
	bG = bF*10 + dc - 48
	if bG < 214748364 {
		a0 = dd
		bF = bG
		goto a4
	}
	bH = dd
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 1
	df = bH + de
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if uint32((fS-48)&255) < 10 {
		bH = df
		goto a6
	}
	ax = df
	ay = N
	az = de
	aA = bG
	goto h
a5:
	ax = a0
	ay = N
	az = 1
	aA = bF
	goto h
Y:
	ax = ai + 1
	ay = N
	az = dg
	aA = 0
	goto h
Z:
	di = -1
	goto aa
ac:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fV == 104 {
		goto a7
	}
	dm = j + 1
a8:
	O = dm
	ak = 0
	goto e
af:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch aD - 117 {
	case 0, 3:
		goto C
	case 1, 2:
		a6 = j
		a7 = aD
		goto q
	default:
	}
	if aD == 111 {
		goto C
	}
	if aD != 100 {
		a6 = j
		a7 = aD
		goto q
	}
C:
	m.StepsLeft = b - 1
	Fn4517(m, 16, 8821129, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	O = j + 1
	ak = 2
	goto e
ad:
	dl = 1
	O = j + dl
	ak = dl
	goto e
ag:
	O = j + 1
	ak = 4
	goto e
ae:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	fT = base.B2i32(bK == 108)
	if bK == 108 {
		goto a9
	}
	dj = j + 1
ba:
	if bK == 108 {
		goto bb
	}
	dk = 5
bc:
	O = dj
	ak = dk
	goto e
a9:
	dj = j + 2
	goto ba
bb:
	dk = 3
	goto bc
a7:
	dm = j + 2
	goto a8
ao:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	a6 = g
	a7 = gD
	goto q
am:
	gA = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto bd
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = gB + 12
be:
	gC = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC
	Q = d
	R = k
	S = g
	T = e + 4
	U = c
	V = f
	W = I
	X = i
	Y = h
	Z = l
	aa = p
	goto c
ak:
	gy = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(gy)
	em = e + 4
	en = c + 30
	goto ar
y:
	if q != 0 {
		goto bf
	}
	d6 = (e + 7) & -8
	hV = *(*float64)(unsafe.Add(a, uint32(d6)))
	an = d6 + 8
	at = hV
bg:
	if base.F64_ne(at, at) != 0 {
		goto bh
	}
	if base.F64_eq(base.F64_abs(at), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bi
	}
	if h == 0 {
		goto bj
	}
	b3 = P
	aK = h
bk:
	ea = 1
	if uint32(f) <= uint32(ea) {
		goto bl
	}
	eb = f
bm:
	if v != 0 {
		goto bn
	}
	aL = 6
bo:
	ec = b3 & 255
	if base.B2i32(ec == 72)|base.B2i32(ec == 107) != 0 {
		goto bp
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aK)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	ed = gt
bq:
	if uint32((b3-71)&255) < 2 {
		goto br
	}
	ee = 101
bs:
	m.StepsLeft = b - 1
	ef = Fn327(m, at, aL, base.I32_extend8_s(ed), ee, p)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	b4 = 45
	gv = base.B2i32(eg == b4)
	ao = ef + gv
	m.StepsLeft = b - 1
	b5 = Fn23713(m, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = b5
	if a1&1 != 0 {
		goto bt
	}
	eh = 0
bu:
	if a2&1 != 0 {
		goto bv
	}
	ei = eh
bw:
	if eg == b4 {
		goto bx
	}
	a5 = ei
by:
	if aC&1 == 0 {
		a8 = an
		a9 = a5
		ba = ao
		bb = aL
		bc = aK
		goto j
	}
	ej = 46
	m.StepsLeft = b - 1
	ek = Fn23705(m, ao, ej)
	a = m.M
	b = m.StepsLeft
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if gw == ej {
		goto bz
	}
	el = 0
bA:
	if el != 0 {
		a8 = an
		a9 = a5
		ba = ao
		bb = aL
		bc = aK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = b5 + 1
	gx = 46
	*(*uint8)(unsafe.Add(a, uint32(ao+b5))) = uint8(gx)
	a8 = an
	a9 = a5
	ba = ao
	bb = aL
	bc = aK
	goto j
x:
	if q != 0 {
		goto bB
	}
	dZ = (e + 7) & -8
	hT = *(*float64)(unsafe.Add(a, uint32(dZ)))
	am = dZ + 8
	aR = hT
bC:
	d0 = 3
	if base.F64_ne(aR, aR) != 0 {
		goto bD
	}
	if base.F64_eq(base.F64_abs(aR), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bE
	}
	if h == 0 {
		goto bF
	}
	b0 = P
	aJ = h
bG:
	d1 = b0 & 255
	if d1 == 102 {
		goto bH
	}
	d2 = b0
bI:
	if v != 0 {
		goto bJ
	}
	d3 = 6
bK:
	if d1 == 102 {
		goto bL
	}
	d4 = 46
bM:
	m.StepsLeft = b - 1
	b1 = Fn898(m, base.I32_extend8_s(d2), aR, aC&1, d3, base.I32_extend8_s(d4), c+29, p, c+1116)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if gq != 0 {
		goto bN
	}
	if a2&1 != 0 {
		goto aJ
	}
	if a1&1 != 0 {
		goto bO
	}
	d5 = 0
bP:
	a8 = am
	a9 = d5
	ba = b1
	bb = f
	bc = aJ
	goto j
ap:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == 0 {
		goto bQ
	}
	if v == 0 {
		goto bR
	}
	dW = 0
	m.StepsLeft = b - 1
	dX = Fn23699(m, al, dW, f)
	a = m.M
	b = m.StepsLeft
	if dX != 0 {
		goto bS
	}
	dY = f
bT:
	cb = dY
	cc = al
	cd = dW
	goto p
ai:
	switch q - 1 {
	case 0:
		goto bU
	case 1:
		goto bV
	case 2:
		goto bW
	default:
	case 5:
		goto d
	}
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aI = e + 4
	aQ = hK
r:
	if base.I32_extend8_s(P) == 88 {
		goto bX
	}
	dN = 9127584
bY:
	cK = aQ
	dO = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = dO - 1
	bX = bW + l
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dN+base.I32_wrap_i64(cK)&15))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(gd)
	fA = int64(uint64(cK) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if fA != 0 {
		cK = fA
		dO = bW
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bW
	if v == 0 {
		a4 = bX
		goto D
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	bY = bX
	dP = ge
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(dP) {
		a4 = bY
		goto D
	}
	dQ = 1
	dR = bY - dQ
	gf = 48
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dS = gg + dQ
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = dS
	bY = dR
	dP = dS
	goto b0
an:
	switch q - 1 {
	case 0:
		goto b1
	case 1:
		goto b2
	case 2:
		goto b3
	default:
	case 5:
		goto d
	}
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aH = e + 4
	bj = hG
s:
	cJ = bj
	dE = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = dE - 1
	bT = bS + l
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cJ)&7)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(f6)
	fz = int64(uint64(cJ) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if fz != 0 {
		cJ = fz
		dE = bS
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bS
	if v == 0 {
		a3 = bT
		goto E
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dF = f7
	bU = bT
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(dF) {
		a3 = bU
		goto E
	}
	dG = 1
	dH = bU - dG
	f8 = 48
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dI = f9 + dG
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = dI
	dF = dI
	bU = dH
	goto b5
g:
	if aF != 0 {
		goto b6
	}
	fv = 63
	fw = L >> (uint(fv) % 64)
	fx = L ^ fw - fw
	dv = base.I32_wrap_i64(int64(uint64(L) >> (uint(fv) % 64)))
b7:
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(dv)
	bi = fx
	dw = 0
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = dw - 1
	bQ = bP + l
	fy = base.I64_div_u_s(bi, int64(10))
	f0 = base.I32_wrap_i64(fy*246+bi) + 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(f0)
	if 9 < uint64(bi) {
		bi = fy
		dw = bP
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bP
	if v == 0 {
		aG = bQ
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dx = f1
	bR = bQ
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(dx) {
		aG = bR
		goto F
	}
	dy = 1
	dz = bR - dy
	f2 = 48
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dA = f3 + dy
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = dA
	dx = dA
	bR = dz
	goto b9
al:
	switch q - 1 {
	case 0:
		goto ca
	default:
	case 2:
		goto cb
	case 5:
		goto d
	}
	hF = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	bO = e + 4
	cI = hF
G:
	J = bO
	L = cI
	aF = 0
	goto g
aq:
	switch q - 1 {
	case 0:
		goto cc
	case 1:
		goto cd
	case 2:
		goto ce
	default:
	case 5:
		goto d
	}
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	J = e + 4
	L = hz
	aF = 1
	goto g
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if fX == 6 {
		goto cf
	}
	m.StepsLeft = b - 1
	dn = Fn4723(m, bL)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	do = dn
	bM = dn
cg:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if uint32(f) < uint32(bN) {
		goto ch
	}
	dp = bN
ci:
	if v != 0 {
		goto cj
	}
	dq = bN
ck:
	eE = g
	eF = e + 4
	eG = dq
	eH = bM + 16
	eI = 0
	eJ = do
	eK = f
	eL = n
	eM = h
	goto as
cf:
	fY = *(*int32)(unsafe.Add(a, uint32(bL)))
	do = 0
	bM = fY
	goto cg
ch:
	dp = f
	goto ci
cj:
	dq = dp
	goto ck
cd:
	hC = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	J = e + 4
	L = hC
	aF = 1
	goto g
cc:
	ds = (e + 7) & -8
	hB = *(*int64)(unsafe.Add(a, uint32(ds)))
	J = ds + 8
	L = hB
	aF = 1
	goto g
ce:
	dr = (e + 7) & -8
	hA = *(*int64)(unsafe.Add(a, uint32(dr)))
	J = dr + 8
	L = hA
	aF = 1
	goto g
ca:
	du = (e + 7) & -8
	hE = *(*int64)(unsafe.Add(a, uint32(du)))
	bO = du + 8
	cI = hE
	goto G
cb:
	dt = (e + 7) & -8
	hD = *(*int64)(unsafe.Add(a, uint32(dt)))
	bO = dt + 8
	cI = hD
	goto G
b6:
	fx = L
	dv = 0
	goto b7
F:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if f4 == 117 {
		goto cl
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if f5 != 0 {
		goto cm
	}
	if a2&1 == 0 {
		goto cn
	}
	cj = 43
	ck = aG
	cl = J
	cm = f
	cn = h
	goto o
cl:
	E = g
	F = J
	r = aG
	ap = 0
	s = 0
	G = f
	t = n
	H = h
	goto f
cm:
	cj = 45
	ck = aG
	cl = J
	cm = f
	cn = h
	goto o
cn:
	if a1&1 != 0 {
		goto co
	}
	dB = 0
cp:
	ce = dB
	cf = aG
	cg = J
	ch = f
	ci = h
	goto A
co:
	dB = 32
	goto cp
b2:
	hJ = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aH = e + 4
	bj = hJ
	goto s
b1:
	dD = (e + 7) & -8
	hI = *(*int64)(unsafe.Add(a, uint32(dD)))
	aH = dD + 8
	bj = hI
	goto s
b3:
	dC = (e + 7) & -8
	hH = *(*int64)(unsafe.Add(a, uint32(dC)))
	aH = dC + 8
	bj = hH
	goto s
E:
	bV = 0
	if aC&1 == bV {
		goto B
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ga == 48 {
		goto B
	}
	dJ = 1
	dK = a3 - dJ
	gb = 48
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(gb)
	gc = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	w = g
	x = aH
	y = gc + dJ
	z = dK
	A = bV
	B = f
	C = n
	D = h
	goto b
bV:
	hN = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aI = e + 4
	aQ = hN
	goto r
bU:
	dM = (e + 7) & -8
	hM = *(*int64)(unsafe.Add(a, uint32(dM)))
	aI = dM + 8
	aQ = hM
	goto r
bW:
	dL = (e + 7) & -8
	hL = *(*int64)(unsafe.Add(a, uint32(dL)))
	aI = dL + 8
	aQ = hL
	goto r
bX:
	dN = 9127616
	goto bY
D:
	dT = 0
	if (base.B2i32(aQ == 0)|(aC^-1))&1 == 0 {
		gh = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		dU = 2
		dV = a4 - dU
		gi = 48
		*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(gi)
		*(*uint8)(unsafe.Add(a, uint32(a4-1))) = uint8(gh)
		gj = *(*int32)(unsafe.Add(a, uint32(c)+1116))
		w = g
		x = aI
		y = gj + dU
		z = dV
		A = dT
		B = f
		C = n
		D = h
		goto b
	}
	E = g
	F = aI
	r = a4
	ap = dT
	s = 0
	G = f
	t = n
	H = h
	goto f
bQ:
	cb = 6
	cc = 8972994
	cd = 0
	goto p
bR:
	m.StepsLeft = b - 1
	gk = Fn23713(m, al)
	a = m.M
	b = m.StepsLeft
	cb = gk
	cc = al
	cd = 0
	goto p
bS:
	dY = dX - al
	goto bT
bB:
	if q != 6 {
		goto d
	}
	bZ = (e + 15) & -16
	hO = *(*int64)(unsafe.Add(a, uint32(bZ)))
	hP = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	m.StepsLeft = b - 1
	hS = Fn23741(m, hO, hP)
	a = m.M
	b = m.StepsLeft
	am = bZ + 16
	aR = hS
	goto bC
bD:
	bd = g
	be = am
	bf = d0
	bg = 8602006
	goto i
bE:
	bd = g
	be = am
	bf = d0
	bg = 8653104
	goto i
bF:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b0 = gl
	aJ = 44856596
	goto bG
bH:
	d2 = 70
	goto bI
bJ:
	d3 = f
	goto bK
bL:
	gm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	d4 = gn
	goto bM
bN:
	co = am
	cp = 45
	cq = b1
	cr = f
	cs = aJ
	goto n
bO:
	d5 = 32
	goto bP
bf:
	if q != 6 {
		goto d
	}
	b2 = (e + 15) & -16
	hQ = *(*int64)(unsafe.Add(a, uint32(b2)))
	hR = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	m.StepsLeft = b - 1
	hU = Fn23741(m, hQ, hR)
	a = m.M
	b = m.StepsLeft
	an = b2 + 16
	at = hU
	goto bg
bh:
	w = g
	x = an
	y = 3
	z = 8854248
	A = 0
	B = f
	C = n
	D = h
	goto b
bi:
	d7 = base.F64_gt(at, float64(0))
	if d7 != 0 {
		goto cq
	}
	d8 = 8870413
cr:
	if d7 != 0 {
		goto cs
	}
	d9 = 4
ct:
	bd = g
	be = an
	bf = d9
	bg = d8
	goto i
cq:
	d8 = 8870414
	goto cr
cs:
	d9 = 3
	goto ct
bj:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b3 = gr
	aK = 44856596
	goto bk
bl:
	eb = ea
	goto bm
bn:
	aL = eb
	goto bo
bp:
	ed = 46
	goto bq
br:
	ee = 69
	goto bs
bt:
	eh = 32
	goto bu
bv:
	ei = 43
	goto bw
bx:
	a5 = b4
	goto by
bz:
	el = ek
	goto bA
bd:
	eo = i
	goto be
aP:
	et = f
	goto aQ
aR:
	eu = et
	goto aS
aL:
	b7 = base.I32_extend8_s(a7)
	if base.B2i32(uint32(b7-48) < 10)|base.B2i32(uint32(b7|32-97) < 26) != 0 {
		goto aI
	}
	b8 = a6
	goto aM
aO:
	ey = 0
	E = b8
	F = ew
	r = ca
	ap = ey
	s = ey
	G = f
	t = 32
	H = h
	goto f
z:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if cD != 0 {
		goto cu
	}
	cF = aO
cv:
	m.StepsLeft = b - 1
	he = Fn5063(m, d, cF, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	hg = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = fe
	fg = cF
	fh = hg
cw:
	if aO != 0 {
		goto cx
	}
cy:
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = fg
	o = fc
	goto aA
at:
	if ap^1|base.B2i32(t != 48) == 0 {
		goto cz
	}
	eT = bh
	cz = r
	K = I
cA:
	aq = K - eT
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto cB
	}
	if aN == 0 {
		goto cC
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	eZ = eY + aq
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(eZ) < uint32(g3) {
		cB = aq
		e2 = eY
		e3 = aN
		goto cD
	}
	e0 = eZ
cE:
	m.StepsLeft = b - 1
	g4 = Fn5063(m, d, e0, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	g7 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	cB = K - g6
	e2 = g7
	e3 = e1
cD:
	if cB != 0 {
		goto cF
	}
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	g8 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = g8 + (K - e5)
	aO = e5
	fb = cz
	fc = K
	goto z
cz:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if k != 0 {
		goto cH
	}
	if aM == 0 {
		goto cI
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	cv = gQ + 1
	gR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cv) < uint32(gR) {
		eR = aM
		cx = cv
		goto cJ
	}
	cw = cv
cK:
	m.StepsLeft = b - 1
	gS = Fn5063(m, d, cw, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)))
	eR = gU
	cx = cw
cJ:
	*(*uint8)(unsafe.Add(a, uint32(eR+cx+15))) = uint8(eO)
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(gV)+12)) = cx
cL:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	cy = 1
	eS = gW - cy
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = eS
	eT = eS
	cz = r + cy
	K = I - cy
	goto cA
cH:
	if aM != 0 {
		goto cM
	}
cN:
	m.StepsLeft = b - 1
	Fn5067(m, d, 1)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = gO
	cu = gP
cO:
	*(*int32)(unsafe.Add(a, uint32(i))) = cu + 1
	*(*uint8)(unsafe.Add(a, uint32(eQ+cu))) = uint8(eO)
	goto cL
cM:
	gM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 1 < uint32(gM-eP) {
		eQ = aM
		cu = eP
		goto cO
	}
	goto cN
cI:
	cw = 1
	goto cK
cB:
	if aN != 0 {
		goto cP
	}
cQ:
	m.StepsLeft = b - 1
	Fn5067(m, d, aq)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = K - gZ
	eV = g1
	eW = g0
cR:
	if cA != 0 {
		goto cS
	}
cT:
	g2 = *(*int32)(unsafe.Add(a, uint32(i)))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(i))) = g2 + (K - eX)
	ar = eX
	e6 = cz
	e7 = K
	goto au
cP:
	gX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aq) < uint32(gX-eU) {
		cA = aq
		eV = eU
		eW = aN
		goto cR
	}
	goto cQ
cS:
	base.MemoryFill(m, eV+eW, t, cA)
	goto cT
cC:
	e0 = aq
	goto cE
cF:
	base.MemoryFill(m, e2+e3+16, t, cB)
	goto cG
av:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ar) < uint32(g9-e9) {
		fa = e8
		cC = e9
		goto ax
	}
	goto aw
ay:
	base.MemoryCopy(m, fa+cC, e6, ar)
	goto az
cu:
	fd = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = fd + aO
	hd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cE) < uint32(hd) {
		ff = cD
		fg = cE
		fh = fd
		goto cw
	}
	cF = cE
	goto cv
cx:
	base.MemoryCopy(m, ff+fh+16, fb, aO)
	goto cy
aB:
	if aP != 0 {
		goto cU
	}
cV:
	m.StepsLeft = b - 1
	Fn5067(m, d, as)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	hm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fl = hl
	cG = o - hk
	fm = hm
cW:
	if cG != 0 {
		goto cX
	}
cY:
	hn = *(*int32)(unsafe.Add(a, uint32(i)))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(i))) = hn + (o - ho)
	goto m
cU:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(as) < uint32(hi-fk) {
		fl = aP
		cG = as
		fm = fk
		goto cW
	}
	goto cV
cX:
	base.MemoryFill(m, fl+fm, t, cG)
	goto cY
aC:
	fp = as
	goto aE
aF:
	base.MemoryFill(m, fr+fs+16, t, cH)
	goto aG
}
func Fn7330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ej, b, be, A, bf, bg, aG, bh, aH, bi, bj, bk, bl, aI, aJ, f int32
	var g, bm, B, bn, bo, aK, bp, aL, bq, br, bs, bt, aM, aN, bu, c int32
	var bv, bw, bx, by, aO, X, bz, aw, aP, bA, aQ, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, h, bL, bM, bN, aR, bO, aS int32
	var bP, bQ, bR, aT, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN int32
	var C, aU, D, Y, Z, o, K, p, L, ax, q, aV, ay, ag, ah, aW int64
	var cw, N, cx, O, cy, ai, cz, aj, cA, cB, ak, eO, cC, aX, aY, cD int64
	var cE, cF, cG, cH, cI, cJ, eP, cK, cL, al, eQ, cM, cN, eR, cO, cP int64
	var cQ, eS, cR, cS, cT, eT, eU, cU, cV, eV, cW, cX, eW, eX, E, aZ int64
	var F, aa, ab, r, P, s, Q, az, t, a0, aA, am, an, a1, cY, R int64
	var cZ, S, c0, ao, c1, ap, c2, c3, aq, eY, c4, a2, a3, c5, c6, c7 int64
	var c8, c9, da, db, eZ, dc, dd, ar, e0, de, df, e1, dg, dh, di, e2 int64
	var dj, dk, dl, e3, e4, dm, dn, e5, do, dp, e6, e7, G, u, as, H int64
	var v, at, a4, T, w, ac, i, dq, d, dr, e, ad, a5, aB, a6, U int64
	var ds, j, dt, k, aC, du, dv, l, dw, a7, a8, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, n, dG, dH, dI, dJ, dK, aD, dL, dM, dN, dO, dP int64
	var dQ, dR, I, a9, J, ae, af, x, V, y, W, aE, z, ba, aF, au int64
	var av, bb, dS, dT, dU, dV, dW, dX, e8, dY, bc, bd, dZ, d0, d1, d2 int64
	var d3, d4, d5, e9, d6, d7, fa, d8, d9, fb, ea, eb, ec, fc, ed, ee int64
	var fd, fe, ef, eg, ff, eh, ei, fg, fh int64
	ej = m.G0
	b = ej - 48
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 1
	C = base.I64_extend_i32_s(be << (uint(A) % 32))
	aU = base.I64_extend_i32_s(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = base.I64_extend_i32_s(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = base.I64_extend_i32_s(bg << (uint(A) % 32))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = base.I64_extend_i32_s(aG << (uint(A) % 32))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = base.I64_extend_i32_s(bh << (uint(A) % 32))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = base.I64_extend_i32_s(aH)
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = base.I64_extend_i32_s(bi << (uint(A) % 32))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bk = 19
	L = base.I64_extend_i32_s(bj * bk)
	ax = base.I64_extend_i32_s(bj)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = 38
	q = base.I64_extend_i32_s(bl * aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aV = base.I64_extend_i32_s(aJ << (uint(A) % 32))
	ay = base.I64_extend_i32_s(aG)
	ag = base.I64_extend_i32_s(bg)
	ah = base.I64_extend_i32_s(aJ * aI)
	aW = base.I64_extend_i32_s(aJ)
	cw = o*C + ag*ag + p*D + ah*aW + L*base.I64_extend_i32_s(aH<<(uint(A)%32)) + q*Z
	N = 33554432
	cx = cw + N
	O = 26
	cy = o*D + Y*aU + ay*p + L*aV + q*K + cx>>(uint(O)%64)
	ai = 16777216
	cz = cy + ai
	aj = 25
	cA = C*aU + D*Y + Z*o + K*p + L*ax + q*aV + cz>>(uint(aj)%64)
	cB = cA + N
	ak = 4227858432
	eO = cA - cB&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(eO)
	cC = base.I64_extend_i32_s(bh)
	aX = base.I64_extend_i32_s(aH * bk)
	aY = base.I64_extend_i32_s(bf << (uint(A) % 32))
	cD = base.I64_extend_i32_s(bi)
	cE = base.I64_extend_i32_s(aG*aI)*ay + cD*cD + aX*aY + C*ah + L*Y + o*q
	cF = cE + N
	cG = Z*aX + p*cC + D*ah + L*C + q*ag + cF>>(uint(O)%64)
	cH = cG + ai
	cI = p*ag + o*cC + aX*K + Z*ah + L*aY + q*C + cH>>(uint(aj)%64)
	cJ = cI + N
	eP = cI - cJ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(eP)
	cK = Y*ay + D*C + o*K + p*aW + q*ax + cB>>(uint(O)%64)
	cL = cK + ai
	al = 4261412864
	eQ = cK - cL&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(eQ)
	cM = p*aU + o*ag + K*ah + L*Z + q*D + cJ>>(uint(O)%64)
	cN = cM + ai
	eR = cM - cN&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(eR)
	cO = base.I64_extend_i32_s(bl)
	cP = K*Y + D*D + C*Z + o*aV + p*ax + q*cO + cL>>(uint(aj)%64)
	cQ = cP + N
	eS = cP - cQ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(eS)
	cR = -67108864
	cS = cw - cx&cR + cN>>(uint(aj)%64)
	cT = cS + N
	eT = cy - cz&al + int64(uint64(cT)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(eT)
	eU = cS - cT&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(eU)
	cU = C*K + ay*aY + Y*aW + o*ax + p*cO + cQ>>(uint(O)%64)
	cV = cU + ai
	eV = cU - cV&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(eV)
	cW = cE - cF&cR + cV>>(uint(aj)%64)*19
	cX = cW + N
	eW = cG - cH&al + int64(uint64(cX)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(eW)
	eX = cW - cX&ak
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(eX)
	f = l0 + 80
	g = l1 + 40
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = 1
	E = base.I64_extend_i32_s(bm << (uint(B) % 32))
	aZ = base.I64_extend_i32_s(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = base.I64_extend_i32_s(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = base.I64_extend_i32_s(bo << (uint(B) % 32))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = base.I64_extend_i32_s(aK << (uint(B) % 32))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = base.I64_extend_i32_s(bp << (uint(B) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	P = base.I64_extend_i32_s(aL)
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.I64_extend_i32_s(bq << (uint(B) % 32))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = 19
	Q = base.I64_extend_i32_s(br * bs)
	az = base.I64_extend_i32_s(br)
	bt = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aM = 38
	t = base.I64_extend_i32_s(bt * aM)
	aN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a0 = base.I64_extend_i32_s(aN << (uint(B) % 32))
	aA = base.I64_extend_i32_s(aK)
	am = base.I64_extend_i32_s(bo)
	an = base.I64_extend_i32_s(aN * aM)
	a1 = base.I64_extend_i32_s(aN)
	cY = r*E + am*am + s*F + an*a1 + Q*base.I64_extend_i32_s(aL<<(uint(B)%32)) + t*ab
	R = 33554432
	cZ = cY + R
	S = 26
	c0 = r*F + aa*aZ + aA*s + Q*a0 + t*P + cZ>>(uint(S)%64)
	ao = 16777216
	c1 = c0 + ao
	ap = 25
	c2 = E*aZ + F*aa + ab*r + P*s + Q*az + t*a0 + c1>>(uint(ap)%64)
	c3 = c2 + R
	aq = 4227858432
	eY = c2 - c3&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(eY)
	c4 = base.I64_extend_i32_s(bp)
	a2 = base.I64_extend_i32_s(aL * bs)
	a3 = base.I64_extend_i32_s(bn << (uint(B) % 32))
	c5 = base.I64_extend_i32_s(bq)
	c6 = base.I64_extend_i32_s(aK*aM)*aA + c5*c5 + a2*a3 + E*an + Q*aa + r*t
	c7 = c6 + R
	c8 = ab*a2 + s*c4 + F*an + Q*E + t*am + c7>>(uint(S)%64)
	c9 = c8 + ao
	da = s*am + r*c4 + a2*P + ab*an + Q*a3 + t*E + c9>>(uint(ap)%64)
	db = da + R
	eZ = da - db&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(eZ)
	dc = aa*aA + F*E + r*P + s*a1 + t*az + c3>>(uint(S)%64)
	dd = dc + ao
	ar = 4261412864
	e0 = dc - dd&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(e0)
	de = s*aZ + r*am + P*an + Q*ab + t*F + db>>(uint(S)%64)
	df = de + ao
	e1 = de - df&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(e1)
	dg = base.I64_extend_i32_s(bt)
	dh = P*aa + F*F + E*ab + r*a0 + s*az + t*dg + dd>>(uint(ap)%64)
	di = dh + R
	e2 = dh - di&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(e2)
	dj = -67108864
	dk = cY - cZ&dj + df>>(uint(ap)%64)
	dl = dk + R
	e3 = c0 - c1&ar + int64(uint64(dl)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+20)) = uint32(e3)
	e4 = dk - dl&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(e4)
	dm = E*P + aA*a3 + aa*a1 + r*az + s*dg + di>>(uint(S)%64)
	dn = dm + ao
	e5 = dm - dn&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+36)) = uint32(e5)
	do = c6 - c7&dj + dn>>(uint(ap)%64)*19
	dp = do + R
	e6 = c8 - c9&ar + int64(uint64(dp)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(e6)
	e7 = do - dp&aq
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(e7)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c = 1
	G = base.I64_extend_i32_s(bu << (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	u = base.I64_extend_i32_s(bv << (uint(c) % 32))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	as = base.I64_extend_i32_s(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	H = base.I64_extend_i32_s(bx)
	by = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	v = base.I64_extend_i32_s(by << (uint(c) % 32))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	X = 38
	at = base.I64_extend_i32_s(aO * X)
	a4 = base.I64_extend_i32_s(aO)
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aw = 19
	T = base.I64_extend_i32_s(bz * aw)
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	w = base.I64_extend_i32_s(bA * X)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ac = base.I64_extend_i32_s(aQ << (uint(c) % 32))
	i = 1
	dq = (G*u + as*as + H*v + at*a4 + T*base.I64_extend_i32_s(aP<<(uint(c)%32)) + w*ac) << (uint(i) % 64)
	d = 33554432
	dr = dq + d
	e = 26
	ad = base.I64_extend_i32_s(bw << (uint(c) % 32))
	a5 = base.I64_extend_i32_s(bu)
	aB = base.I64_extend_i32_s(aQ)
	a6 = base.I64_extend_i32_s(aO << (uint(c) % 32))
	U = base.I64_extend_i32_s(aP)
	ds = dr>>(uint(e)%64) + (u*H+ad*a5+aB*v+T*a6+w*U)<<(uint(i)%64)
	j = 16777216
	dt = ds + j
	k = 25
	aC = base.I64_extend_i32_s(bz)
	du = dt>>(uint(k)%64) + (G*a5+H*ad+u*ac+v*U+T*aC+w*a6)<<(uint(i)%64)
	dv = du + d
	l = 4227858432
	bB = base.I32_wrap_i64(du - dv&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB
	dw = base.I64_extend_i32_s(by)
	a7 = base.I64_extend_i32_s(aP * aw)
	a8 = base.I64_extend_i32_s(bx << (uint(c) % 32))
	dx = (base.I64_extend_i32_s(aQ*X)*aB + dw*dw + a7*a8 + G*at + T*ad + u*w) << (uint(i) % 64)
	dy = dx + d
	dz = base.I64_extend_i32_s(bv)
	dA = dy>>(uint(e)%64) + (a7*ac+v*dz+H*at+T*G+w*as)<<(uint(i)%64)
	dB = dA + j
	dC = dB>>(uint(k)%64) + (v*as+u*dz+a7*U+ac*at+T*a8+w*G)<<(uint(i)%64)
	dD = dC + d
	bC = base.I32_wrap_i64(dC - dD&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC
	dE = (ad*aB+H*G+u*U+v*a4+w*aC)<<(uint(i)%64) + dv>>(uint(e)%64)
	dF = dE + j
	n = 4261412864
	bD = base.I32_wrap_i64(dE - dF&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD
	dG = (v*a5+u*as+U*at+T*ac+w*H)<<(uint(i)%64) + dD>>(uint(e)%64)
	dH = dG + j
	bE = base.I32_wrap_i64(dG - dH&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE
	dI = base.I64_extend_i32_s(bA)
	dJ = (U*ad+H*H+G*ac+u*a6+v*aC+w*dI)<<(uint(i)%64) + dF>>(uint(k)%64)
	dK = dJ + d
	bF = base.I32_wrap_i64(dJ - dK&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF
	aD = -67108864
	dL = dq - dr&aD + dH>>(uint(k)%64)
	dM = dL + d
	bG = base.I32_wrap_i64(ds - dt&n + int64(uint64(dM)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG
	bH = base.I32_wrap_i64(dL - dM&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH
	dN = (G*U+aB*a8+ad*a4+u*aC+v*dI)<<(uint(i)%64) + dK>>(uint(e)%64)
	dO = dN + j
	bI = base.I32_wrap_i64(dN - dO&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI
	dP = 19
	dQ = dx - dy&aD + dO>>(uint(k)%64)*dP
	dR = dQ + d
	bJ = base.I32_wrap_i64(dA - dB&n + int64(uint64(dR)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ
	bK = base.I32_wrap_i64(dQ - dR&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ek + el
	em = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = em + en
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eo + ep
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eq + er
	es = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	et = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = es + et
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eu + ev
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ew + ex
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ey + ez
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eA + eB
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eC + eD
	h = l0 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = base.I64_extend_i32_s(bL << (uint(c) % 32))
	a9 = base.I64_extend_i32_s(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	J = base.I64_extend_i32_s(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = base.I64_extend_i32_s(bN << (uint(c) % 32))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = base.I64_extend_i32_s(aR << (uint(c) % 32))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = base.I64_extend_i32_s(bO << (uint(c) % 32))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	V = base.I64_extend_i32_s(aS)
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	y = base.I64_extend_i32_s(bP << (uint(c) % 32))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	W = base.I64_extend_i32_s(bQ * aw)
	aE = base.I64_extend_i32_s(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(h)+36))
	z = base.I64_extend_i32_s(bR * X)
	aT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ba = base.I64_extend_i32_s(aT << (uint(c) % 32))
	aF = base.I64_extend_i32_s(aR)
	au = base.I64_extend_i32_s(bN)
	av = base.I64_extend_i32_s(aT * X)
	bb = base.I64_extend_i32_s(aT)
	dS = x*I + au*au + y*J + av*bb + W*base.I64_extend_i32_s(aS<<(uint(c)%32)) + z*af
	dT = dS + d
	dU = x*J + ae*a9 + aF*y + W*ba + z*V + dT>>(uint(e)%64)
	dV = dU + j
	dW = I*a9 + J*ae + af*x + V*y + W*aE + z*ba + dV>>(uint(k)%64)
	dX = dW + d
	e8 = dW - dX&l
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(e8)
	dY = base.I64_extend_i32_s(bO)
	bc = base.I64_extend_i32_s(aS * aw)
	bd = base.I64_extend_i32_s(bM << (uint(c) % 32))
	dZ = base.I64_extend_i32_s(bP)
	d0 = base.I64_extend_i32_s(aR*X)*aF + dZ*dZ + bc*bd + I*av + W*ae + x*z
	d1 = d0 + d
	d2 = af*bc + y*dY + J*av + W*I + z*au + d1>>(uint(e)%64)
	d3 = d2 + j
	d4 = y*au + x*dY + bc*V + af*av + W*bd + z*I + d3>>(uint(k)%64)
	d5 = d4 + d
	e9 = d4 - d5&l
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(e9)
	d6 = ae*aF + J*I + x*V + y*bb + z*aE + dX>>(uint(e)%64)
	d7 = d6 + j
	fa = d6 - d7&n
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(fa)
	d8 = y*a9 + x*au + V*av + W*af + z*J + d5>>(uint(e)%64)
	d9 = d8 + j
	fb = d8 - d9&n
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(fb)
	ea = base.I64_extend_i32_s(bR)
	eb = V*ae + J*J + I*af + x*ba + y*aE + z*ea + d7>>(uint(k)%64)
	ec = eb + d
	fc = eb - ec&l
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(fc)
	ed = dS - dT&aD + d9>>(uint(k)%64)
	ee = ed + d
	fd = dU - dV&n + int64(uint64(ee)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(fd)
	fe = ed - ee&l
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(fe)
	ef = I*V + aF*bd + ae*bb + x*aE + y*ea + ec>>(uint(e)%64)
	eg = ef + j
	ff = ef - eg&n
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ff)
	eh = d0 - d1&aD + eg>>(uint(k)%64)*dP
	ei = eh + d
	fg = d2 - d3&n + int64(uint64(ei)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(fg)
	fh = eh - ei&l
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(fh)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bU = bS + bT
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bX = bV + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = bY + bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b3 = b1 + b2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b6 = b4 + b5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b9 = b7 + b8
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b9
	ca = b8 - b7
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ca
	cb = b5 - b4
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cb
	cc = b2 - b1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cc
	cd = bZ - bY
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cd
	ce = bW - bV
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ce
	cf = bT - bS
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ci = cg + ch
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cl = cj - ck
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cl
	cm = ck + cj
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cp = cn - co
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
	cq = cn + co
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ct = cr - cs
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ct
	cu = ch - cg
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cu
	cv = cr + cs
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cv
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE - bU
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eF - bX
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eG - b0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eH - b3
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI - b6
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eJ - b9
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eK - ci
	eL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL - cm
	eM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eM - cq
	eN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI - ct
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF - cp
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD - cl
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB - cu
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG - ca
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH - cb
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE - cc
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC - cd
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ - ce
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK - cf
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eN - cv
	m.G0 = b + 48
	return
}
func Fn8612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	aq := m.StepsLeft
	e := m.M
	var dO, dP, dQ, dR, dS, j, di, n, o, p, ar, bv, dj, d, k, l int32
	var q, dk, r, dl, as, dm, bw, dn, bx, c, s, do, by, dp, bz, t int32
	var dq, at, dr, au, ds, u, dt, bA, du, dv, v, dw, bB, w, x, y int32
	var z, dx, av, dy, aw, dz, dA, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, ax, bC, al, am, an int32
	var ao, bD, bE, dB, dC, ap, bF, ay, a, f, bG, b, az, aA, bH, aB int32
	var bI, bJ, aC, aD, bK, bL, aE, aF, bM, aG, bN, bO, aH, aI, bP, bQ int32
	var aJ, aK, bR, aL, bS, bT, aM, aN, bU, bV, aO, aP, aQ, bW, bX, bY int32
	var bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, aR, aS, cC, aT, h, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, cD, bu, cE, cF, i, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, dD, da, dE, db, dc, dd, dF, dG, de, df, dH, dI int32
	var dg, dh, dJ, dK, dL, dM, dN int32
	dO = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	dP = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	dQ = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	dR = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	dS = *(*int32)(unsafe.Add(e, uint32(l0)))
	j = l1
	di = l2
	n = dQ
	o = dP
	p = dS
	ar = dR
	bv = dO
	for {
		aq--
		if aq < 0 {
			aq = base.StepsOut(m, aq)
		}
		dj = *(*int32)(unsafe.Add(e, uint32(j+60)))
		d = 16711935
		k = 8
		l = 24
		q = base.I32_rotr(dj&d, k) | base.I32_rotr(dj, l)&d
		dk = *(*int32)(unsafe.Add(e, uint32(j+52)))
		r = base.I32_rotr(dk&d, k) | base.I32_rotr(dk, l)&d
		dl = *(*int32)(unsafe.Add(e, uint32(j+40)))
		as = base.I32_rotr(dl&d, k) | base.I32_rotr(dl, l)&d
		dm = *(*int32)(unsafe.Add(e, uint32(j+16)))
		bw = base.I32_rotr(dm&d, k) | base.I32_rotr(dm, l)&d
		dn = *(*int32)(unsafe.Add(e, uint32(j+k)))
		bx = base.I32_rotr(dn&d, k) | base.I32_rotr(dn, l)&d
		c = 1
		s = base.I32_rotl(as^(bw^bx)^q, c)
		do = *(*int32)(unsafe.Add(e, uint32(j+28)))
		by = base.I32_rotr(do&d, k) | base.I32_rotr(do, l)&d
		dp = *(*int32)(unsafe.Add(e, uint32(j+20)))
		bz = base.I32_rotr(dp&d, k) | base.I32_rotr(dp, l)&d
		t = base.I32_rotl(s^(by^bz^r), c)
		dq = *(*int32)(unsafe.Add(e, uint32(j+48)))
		at = base.I32_rotr(dq&d, k) | base.I32_rotr(dq, l)&d
		dr = *(*int32)(unsafe.Add(e, uint32(j+36)))
		au = base.I32_rotr(dr&d, k) | base.I32_rotr(dr, l)&d
		ds = *(*int32)(unsafe.Add(e, uint32(j+56)))
		u = base.I32_rotr(ds&d, k) | base.I32_rotr(ds, l)&d
		dt = *(*int32)(unsafe.Add(e, uint32(j+12)))
		bA = base.I32_rotr(dt&d, k) | base.I32_rotr(dt, l)&d
		du = *(*int32)(unsafe.Add(e, uint32(j+4)))
		dv = base.I32_rotr(du&d, k) | base.I32_rotr(du, l)&d
		v = base.I32_rotl(u^(bA^dv^au), c)
		dw = *(*int32)(unsafe.Add(e, uint32(j+l)))
		bB = base.I32_rotr(dw&d, k) | base.I32_rotr(dw, l)&d
		w = base.I32_rotl(v^(bB^bw^at), c)
		x = base.I32_rotl(au^by^q^w, c)
		y = base.I32_rotl(at^as^s^x, c)
		z = base.I32_rotl(q^r^t^y, c)
		dx = *(*int32)(unsafe.Add(e, uint32(j+44)))
		av = base.I32_rotr(dx&d, k) | base.I32_rotr(dx, l)&d
		dy = *(*int32)(unsafe.Add(e, uint32(j+32)))
		aw = base.I32_rotr(dy&d, k) | base.I32_rotr(dy, l)&d
		dz = *(*int32)(unsafe.Add(e, uint32(j)))
		dA = base.I32_rotr(dz&d, k) | base.I32_rotr(dz, l)&d
		A = base.I32_rotl(bx^dA^aw^r, c)
		B = base.I32_rotl(A^(bA^bz^av), c)
		C = base.I32_rotl(aw^bB^u^B, c)
		D = base.I32_rotl(av^au^v^C, c)
		E = base.I32_rotl(D^(u^at^w), c)
		F = base.I32_rotl(E^(q^v^x), c)
		G = base.I32_rotl(s^w^y^F, c)
		H = base.I32_rotl(G^(t^x^z), c)
		I = base.I32_rotl(as^aw^A^t, c)
		J = base.I32_rotl(I^(r^av^B), c)
		K = base.I32_rotl(J^(u^A^C), c)
		L = base.I32_rotl(K^(v^B^D), c)
		N = base.I32_rotl(L^(w^C^E), c)
		O = base.I32_rotl(N^(x^D^F), c)
		P = base.I32_rotl(O^(y^E^G), c)
		Q = base.I32_rotl(z^F^H^P, c)
		R = base.I32_rotl(s^A^I^z, c)
		S = base.I32_rotl(R^(t^B^J), c)
		T = base.I32_rotl(y^I^R^H, c)
		U = base.I32_rotl(S^(z^J)^T, c)
		V = base.I32_rotl(G^R^T^Q, c)
		W = base.I32_rotl(V^(H^S^U), c)
		X = base.I32_rotl(C^I^K^S, c)
		Y = base.I32_rotl(X^(D^J^L), c)
		Z = base.I32_rotl(Y^(E^K^N), c)
		aa = base.I32_rotl(Z^(F^L^O), c)
		ab = base.I32_rotl(aa^(G^N^P), c)
		ac = base.I32_rotl(ab^(H^O^Q), c)
		ad = base.I32_rotl(ac^(P^T^V), c)
		ae = base.I32_rotl(Q^U^W^ad, c)
		af = base.I32_rotl(K^R^X^U, c)
		ag = base.I32_rotl(af^(L^S^Y), c)
		ah = base.I32_rotl(ag^(N^X^Z), c)
		ai = base.I32_rotl(ah^(O^Y^aa), c)
		aj = base.I32_rotl(ai^(P^Z^ab), c)
		ak = base.I32_rotl(aj^(Q^aa^ac), c)
		ax = base.I32_rotl(V^ab^ad^ak, c)
		bC = base.I32_rotl(ax^(W^ac^ae), c)
		al = base.I32_rotl(T^X^af^W, c)
		am = base.I32_rotl(al^(U^Y^ag), c)
		an = base.I32_rotl(am^(Z^af^ah), c)
		ao = base.I32_rotl(an^(aa^ag^ai), c)
		bD = base.I32_rotl(ao^(ab^ah^aj), c)
		bE = base.I32_rotl(bD^(ac^ai^ak), c)
		dB = base.I32_rotl(bE^(ad^aj^ax), c)
		dC = base.I32_rotl(ae^ak^bC^dB, c)
		ap = base.I32_rotl(V^af^al^ae, c)
		bF = base.I32_rotl(ap^(ad^al)^bC, c)
		ay = base.I32_rotl(W^ag^am^ap, c)
		a = 5
		f = 1518500249
		bG = bv + base.I32_rotl(p, a) + ((n^o)&ar ^ o) + dA + f
		b = 30
		az = base.I32_rotl(bG, b)
		aA = base.I32_rotl(ar, b)
		bH = o + ((aA^n)&p ^ n) + dv + base.I32_rotl(bG, a) + f
		aB = base.I32_rotl(p, b)
		bI = n + (bG&(aB^aA) ^ aA) + bx + base.I32_rotl(bH, a) + f
		bJ = bA + (aA + (bH&(az^aB) ^ aB)) + base.I32_rotl(bI, a) + f
		aC = base.I32_rotl(bI, b)
		aD = base.I32_rotl(bH, b)
		bK = aB + (bI&(az^aD) ^ az) + bw + base.I32_rotl(bJ, a) + f
		bL = bz + (az + (bJ&(aC^aD) ^ aD)) + base.I32_rotl(bK, a) + f
		aE = base.I32_rotl(bL, b)
		aF = base.I32_rotl(bJ, b)
		bM = aD + (bK&(aF^aC) ^ aC) + bB + base.I32_rotl(bL, a) + f
		aG = base.I32_rotl(bK, b)
		bN = aC + (bL&(aF^aG) ^ aF) + by + base.I32_rotl(bM, a) + f
		bO = aw + (aF + (bM&(aE^aG) ^ aG)) + base.I32_rotl(bN, a) + f
		aH = base.I32_rotl(bN, b)
		aI = base.I32_rotl(bM, b)
		bP = aG + (bN&(aI^aE) ^ aE) + au + base.I32_rotl(bO, a) + f
		bQ = as + (aE + (bO&(aH^aI) ^ aI)) + base.I32_rotl(bP, a) + f
		aJ = base.I32_rotl(bQ, b)
		aK = base.I32_rotl(bO, b)
		bR = aI + (bP&(aK^aH) ^ aH) + av + base.I32_rotl(bQ, a) + f
		aL = base.I32_rotl(bP, b)
		bS = aH + (bQ&(aK^aL) ^ aK) + at + base.I32_rotl(bR, a) + f
		bT = r + (aK + (bR&(aJ^aL) ^ aL)) + base.I32_rotl(bS, a) + f
		aM = base.I32_rotl(bS, b)
		aN = base.I32_rotl(bR, b)
		bU = aL + (bS&(aJ^aN) ^ aJ) + u + base.I32_rotl(bT, a) + f
		bV = q + (aJ + (bT&(aM^aN) ^ aN)) + base.I32_rotl(bU, a) + f
		aO = base.I32_rotl(bV, b)
		aP = base.I32_rotl(bU, b)
		aQ = base.I32_rotl(bT, b)
		bW = A + aN + (bU&(aM^aQ) ^ aM) + base.I32_rotl(bV, a) + f
		bX = aM + v + (bV&(aP^aQ) ^ aQ) + base.I32_rotl(bW, a) + f
		bY = base.I32_rotl(bX, b)
		bZ = base.I32_rotl(bW, b)
		b0 = s + aQ + (bW&(aO^aP) ^ aP) + base.I32_rotl(bX, a) + f
		b1 = aP + B + (bX&(aO^bZ) ^ aO) + base.I32_rotl(b0, a) + f
		g = 1859775393
		b2 = w + aO + (bY ^ bZ ^ b0) + base.I32_rotl(b1, a) + g
		b3 = base.I32_rotl(b2, b)
		b4 = base.I32_rotl(b1, b)
		b5 = base.I32_rotl(b0, b)
		b6 = t + bZ + (b5 ^ bY ^ b1) + base.I32_rotl(b2, a) + g
		b7 = bY + C + (b4 ^ b5 ^ b2) + base.I32_rotl(b6, a) + g
		b8 = base.I32_rotl(b7, b)
		b9 = base.I32_rotl(b6, b)
		ca = b5 + x + (b3 ^ b4 ^ b6) + base.I32_rotl(b7, a) + g
		cb = b4 + I + (b3 ^ b9 ^ b7) + base.I32_rotl(ca, a) + g
		cc = D + b3 + (b8 ^ b9 ^ ca) + base.I32_rotl(cb, a) + g
		cd = base.I32_rotl(cc, b)
		ce = base.I32_rotl(cb, b)
		cf = base.I32_rotl(ca, b)
		cg = b9 + y + (cf ^ b8 ^ cb) + base.I32_rotl(cc, a) + g
		ch = b8 + J + (ce ^ cf ^ cc) + base.I32_rotl(cg, a) + g
		ci = base.I32_rotl(ch, b)
		cj = base.I32_rotl(cg, b)
		ck = cf + E + (cd ^ ce ^ cg) + base.I32_rotl(ch, a) + g
		cl = ce + z + (cd ^ cj ^ ch) + base.I32_rotl(ck, a) + g
		cm = K + cd + (ci ^ cj ^ ck) + base.I32_rotl(cl, a) + g
		cn = base.I32_rotl(cm, b)
		co = base.I32_rotl(cl, b)
		cp = base.I32_rotl(ck, b)
		cq = cj + F + (cp ^ ci ^ cl) + base.I32_rotl(cm, a) + g
		cr = ci + R + (co ^ cp ^ cm) + base.I32_rotl(cq, a) + g
		cs = base.I32_rotl(cr, b)
		ct = base.I32_rotl(cq, b)
		cu = cp + L + (cn ^ co ^ cq) + base.I32_rotl(cr, a) + g
		cv = co + G + (cn ^ ct ^ cr) + base.I32_rotl(cu, a) + g
		cw = S + cn + (cs ^ ct ^ cu) + base.I32_rotl(cv, a) + g
		cx = base.I32_rotl(cw, b)
		cy = base.I32_rotl(cu, b)
		cz = ct + N + (cy ^ cs ^ cv) + base.I32_rotl(cw, a) + g
		cA = base.I32_rotl(cv, b)
		cB = cs + H + (cy ^ cA ^ cw) + base.I32_rotl(cz, a) + g
		aR = X + cy + (cz ^ (cx ^ cA)) + base.I32_rotl(cB, a) + g
		aS = base.I32_rotl(cB, b)
		cC = base.I32_rotl(cz, b)
		aT = cA + O + (cx ^ cC ^ cB) + base.I32_rotl(aR, a) + g
		h = 1894007588
		aU = T + cx + ((aR|aS)&cC | aR&aS) + base.I32_rotl(aT, a) - h
		aV = base.I32_rotl(aU, b)
		aW = base.I32_rotl(aR, b)
		aX = base.I32_rotl(aT, b)
		aY = cC + Y + ((aW|aT)&aS | aW&aT) + base.I32_rotl(aU, a) - h
		aZ = aS + P + ((aX|aU)&aW | aX&aU) + base.I32_rotl(aY, a) - h
		a0 = U + aW + (aX&(aY|aV) | aY&aV) + base.I32_rotl(aZ, a) - h
		a1 = base.I32_rotl(aZ, b)
		a2 = base.I32_rotl(aY, b)
		a3 = aX + Z + ((aZ|a2)&aV | aZ&a2) + base.I32_rotl(a0, a) - h
		a4 = Q + aV + ((a0|a1)&a2 | a0&a1) + base.I32_rotl(a3, a) - h
		a5 = base.I32_rotl(a4, b)
		a6 = base.I32_rotl(a0, b)
		a7 = base.I32_rotl(a3, b)
		a8 = a2 + af + ((a3|a6)&a1 | a3&a6) + base.I32_rotl(a4, a) - h
		a9 = a1 + aa + ((a4|a7)&a6 | a4&a7) + base.I32_rotl(a8, a) - h
		ba = V + a6 + (a7&(a8|a5) | a8&a5) + base.I32_rotl(a9, a) - h
		bb = base.I32_rotl(a9, b)
		bc = base.I32_rotl(a8, b)
		bd = a7 + ag + ((bc|a9)&a5 | bc&a9) + base.I32_rotl(ba, a) - h
		be = ab + a5 + ((ba|bb)&bc | ba&bb) + base.I32_rotl(bd, a) - h
		bf = base.I32_rotl(be, b)
		bg = base.I32_rotl(ba, b)
		bh = base.I32_rotl(bd, b)
		bi = bc + W + ((bd|bg)&bb | bd&bg) + base.I32_rotl(be, a) - h
		bj = bb + ah + ((be|bh)&bg | be&bh) + base.I32_rotl(bi, a) - h
		bk = ac + bg + (bh&(bi|bf) | bi&bf) + base.I32_rotl(bj, a) - h
		bl = base.I32_rotl(bj, b)
		bm = base.I32_rotl(bi, b)
		bn = bh + al + ((bm|bj)&bf | bm&bj) + base.I32_rotl(bk, a) - h
		bo = ai + bf + ((bk|bl)&bm | bk&bl) + base.I32_rotl(bn, a) - h
		bp = base.I32_rotl(bo, b)
		bq = base.I32_rotl(bk, b)
		br = base.I32_rotl(bn, b)
		bs = bm + ad + ((bn|bq)&bl | bn&bq) + base.I32_rotl(bo, a) - h
		bt = bl + am + (bq&(bo|br) | bo&br) + base.I32_rotl(bs, a) - h
		cD = base.I32_rotl(bt, b)
		bu = base.I32_rotl(bs, b)
		cE = bq + aj + ((bs|bp)&br | bs&bp) + base.I32_rotl(bt, a) - h
		cF = br + ae + ((bt|bu)&bp | bt&bu) + base.I32_rotl(cE, a) - h
		i = 899497514
		cG = an + bp + (cD ^ bu ^ cE) + base.I32_rotl(cF, a) - i
		cH = base.I32_rotl(cG, b)
		cI = base.I32_rotl(cF, b)
		cJ = base.I32_rotl(cE, b)
		cK = bu + ak + (cJ ^ cD ^ cF) + base.I32_rotl(cG, a) - i
		cL = cD + ap + (cI ^ cJ ^ cG) + base.I32_rotl(cK, a) - i
		cM = base.I32_rotl(cL, b)
		cN = base.I32_rotl(cK, b)
		cO = cJ + ao + (cH ^ cI ^ cK) + base.I32_rotl(cL, a) - i
		cP = cI + ax + (cN ^ cH ^ cL) + base.I32_rotl(cO, a) - i
		cQ = ay + cH + (cM ^ cN ^ cO) + base.I32_rotl(cP, a) - i
		cR = base.I32_rotl(cQ, b)
		cS = base.I32_rotl(cP, b)
		cT = base.I32_rotl(cO, b)
		cU = cN + bD + (cT ^ cM ^ cP) + base.I32_rotl(cQ, a) - i
		cV = cM + bC + (cS ^ cT ^ cQ) + base.I32_rotl(cU, a) - i
		cW = base.I32_rotl(cV, b)
		cX = base.I32_rotl(cU, b)
		cY = base.I32_rotl(ah^al^an^ay, c)
		cZ = cT + cY + (cR ^ cS ^ cU) + base.I32_rotl(cV, a) - i
		c0 = cS + bE + (cX ^ cR ^ cV) + base.I32_rotl(cZ, a) - i
		c1 = bF + cR + (cW ^ cX ^ cZ) + base.I32_rotl(c0, a) - i
		c2 = base.I32_rotl(c1, b)
		c3 = base.I32_rotl(c0, b)
		c4 = base.I32_rotl(cZ, b)
		c5 = base.I32_rotl(ai^am^ao^cY, c)
		c6 = cX + c5 + (c4 ^ cW ^ c0) + base.I32_rotl(c1, a) - i
		c7 = cW + dB + (c3 ^ c4 ^ c1) + base.I32_rotl(c6, a) - i
		c8 = base.I32_rotl(c7, b)
		c9 = base.I32_rotl(c6, b)
		dD = base.I32_rotl(ae^am^ay^bF, c)
		da = dD + c4 + (c2 ^ c3 ^ c6) + base.I32_rotl(c7, a) - i
		dE = base.I32_rotl(aj^an^bD^c5, c)
		db = c3 + dE + (c9 ^ c2 ^ c7) + base.I32_rotl(da, a) - i
		dc = dC + c2 + (c8 ^ c9 ^ da) + base.I32_rotl(db, a) - i
		dd = base.I32_rotl(dc, b)
		dF = bv + dd
		*(*int32)(unsafe.Add(e, uint32(l0)+16)) = dF
		dG = base.I32_rotl(an^ap^cY^dD, c)
		de = base.I32_rotl(da, b)
		df = c9 + dG + (de ^ c8 ^ db) + base.I32_rotl(dc, a) - i
		dH = base.I32_rotl(df, b)
		dI = dH + o
		*(*int32)(unsafe.Add(e, uint32(l0)+12)) = dI
		dg = base.I32_rotl(db, b)
		dh = base.I32_rotl(ak^ao^bE^dE, c) + c8 + (dg ^ de ^ dc) + base.I32_rotl(df, a) - i
		dJ = base.I32_rotl(dh, b) + n
		*(*int32)(unsafe.Add(e, uint32(l0)+8)) = dJ
		dK = base.I32_rotl(ap^ax^bF^dC, c) + de + (dg ^ dd ^ df) + base.I32_rotl(dh, a) - i
		dL = dK + ar
		*(*int32)(unsafe.Add(e, uint32(l0)+4)) = dL
		dM = p + base.I32_rotl(ao^ay^c5^dG, c) + dg + (dd ^ dH ^ dh) + base.I32_rotl(dK, a) - i
		*(*int32)(unsafe.Add(e, uint32(l0))) = dM
		dN = di - c
		if dN != 0 {
			j = j - -64
			di = dN
			n = dJ
			o = dI
			p = dM
			ar = dL
			bv = dF
			continue
		}
		break
		break
	}
	m.StepsLeft = aq
	return
}
func Fn15105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bE, m0, k, r, i, ea, eb, bF, m1, m2, g, m3, ec, ed, ee, ef int32
	var au, bG, bH, bI, m4, eg, eh, av, J, m5, ei, ej, ek, el, aw, bJ int32
	var bK, m6, bL, em, bM, bN, s, K, m7, en, eo, ep, eq, ax, bO, bP int32
	var bQ, m8, er, es, et, eu, ev, bR, ew, ex, ay, ey, ez, eA, eB, az int32
	var eC, bS, eD, eE, eF, aA, eG, m9, aB, aC, bT, G, na, eH, eI, eJ int32
	var eK, aD, bU, bV, nb, eL, eM, eN, eO, eP, bW, eQ, eR, aE, eS, eT int32
	var eU, eV, bX, eW, eX, eY, nc, bY, eZ, bZ, c, e0, p, nd, e1, L int32
	var e2, d, ad, e3, e4, e5, ne, nf, f, e, e6, l, ng, b0, b1, e7 int32
	var b2, aF, ae, b3, e8, b4, e9, fa, nh, b5, b6, fb, fc, fd, fe, b7 int32
	var b8, ff, fg, aG, fh, aH, fi, fj, fk, fl, fm, fn, fo, fp, b9, ca int32
	var aI, fq, fr, fs, cb, ft, fu, aJ, fv, fw, fx, fy, aK, fz, cc, fA int32
	var aL, fB, fC, aM, af, fD, ag, ni, cd, fE, fF, fG, fH, fI, fJ, ce int32
	var cf, fK, q, fL, ah, fM, nj, fN, aN, aO, aP, fO, cg, fP, fQ, fR int32
	var ch, fS, fT, fU, fV, fW, ci, fX, fY, fZ, f0, f1, f2, f3, f4, nk int32
	var nl, aQ, aR, ai, nm, u, v, cj, aS, f5, f6, ck, f7, f8, f9, ga int32
	var gb, gc, gd, cl, ge, gf, cm, aT, gg, gh, gi, aU, gj, w, gk, x int32
	var nn, cn, no, gl, np, gm, nq, gn, nr, gp, ns, gq, nt, gr, gs, gt int32
	var gu, co, cp, gv, h, gw, gx, aV, aj, gy, cq, gz, cr, gA, ak, aW int32
	var aX, gB, aY, gC, gD, gE, gF, gG, gH, gI, cs, gJ, aZ, al, nu, gK int32
	var N, gL, ct, gM, gN, gO, gP, gQ, gR, gS, gT, cu, gU, gV, cv, gW int32
	var gX, gY, gZ, a0, nv, nw, nx, ny, O, g0, P, cw, g1, nz, nA, g2 int32
	var nB, Q, cx, cy, cz, g3, g4, g5, g6, g7, g8, cA, g9, nC, nD, ha int32
	var hb, nE, hc, nF, a1, cB, hd, nG, he, a2, H, am, nH, cC, a3, hf int32
	var cD, hg, hh, hi, hj, hk, cE, hl, hm, hn, ho, hp, hq, cF, hr, cG int32
	var hs, R, S, ht, hu, hv, hw, cH, hx, hy, hz, hA, hB, hC, hD, hE int32
	var cI, cJ, hF, nI, nJ, hG, nK, nL, nM, T, hH, a4, a5, a6, hI, cK int32
	var hJ, hK, hL, cL, hM, hN, hO, hP, cM, cN, hQ, hR, hS, hT, hU, hV int32
	var hW, cO, hX, hY, hZ, cP, a7, h0, a8, h1, h2, cQ, cR, h3, h4, h5 int32
	var h6, h7, h8, cS, a9, cT, h9, ia, ib, ic, id, ie, ig, ba, ih, ii int32
	var cU, cV, ij, ik, il, im, in, io, ip, iq, ir, is, bb, it, iu, nN int32
	var iv, bc, iw, cW, ix, nO, iy, nP, cX, iz, cY, iA, iB, iC, iD, iE int32
	var an, cZ, iF, c0, iG, iH, nQ, c1, c2, iI, iJ, iK, iL, c3, c4, iM int32
	var iN, bd, iO, be, iP, iQ, iR, iS, iT, iU, iV, iW, c5, c6, iX, iY int32
	var iZ, c7, c8, i0, i1, i2, i3, i4, bf, i5, ao, i6, nR, i7, I, ap int32
	var nS, c9, bg, i8, da, i9, ja, jb, jc, jd, db, je, jf, jg, jh, ji int32
	var jj, dc, jk, dd, jl, U, V, jm, jn, jo, jp, de, jq, jr, js, jt int32
	var ju, jv, jw, jx, df, dg, bh, jy, jz, nT, jA, jB, jC, nU, nV, j int32
	var jD, jE, aq, dh, jF, di, jG, jH, nW, dj, dk, jI, jJ, jK, jL, dl int32
	var dm, jM, jN, bi, jO, bj, jP, jQ, jR, jS, jT, jU, jV, jW, dn, do int32
	var dp, dq, jX, jY, jZ, j0, j1, dr, j2, j3, j4, j5, ds, j6, j7, j8 int32
	var dt, j9, bk, ka, kb, bl, y, kc, z, nX, du, nY, kd, nZ, ke, n0 int32
	var kf, n1, kg, n2, kh, n3, ki, kj, kk, kl, dv, dw, n, km, kn, n4 int32
	var n5, n6, bm, ko, kp, kq, bn, dx, kr, ks, kt, ku, kv, kw, kx, bo int32
	var ky, kz, dy, dz, kA, kB, kC, kD, kE, kF, kG, kH, bp, dA, kI, dB int32
	var kJ, kK, bq, kL, kM, kN, kO, kP, dC, kQ, kR, kS, kT, br, kU, kV int32
	var kW, kX, kY, kZ, bs, k0, k1, k2, bt, ar, n7, dD, bu, k3, dE, k4 int32
	var k5, k6, k7, k8, dF, k9, la, lb, lc, ld, le, dG, lf, dH, lg, W int32
	var X, lh, li, lj, lk, dI, ll, lm, ln, lo, lp, lq, lr, ls, dJ, dK int32
	var o, lt, A, lu, Y, lv, t, as, n8, dL, bv, lw, dM, lx, ly, lz int32
	var lA, lB, dN, lC, lD, lE, lF, lG, lH, dO, lI, dP, lJ, Z, aa, lK int32
	var lL, lM, lN, dQ, lO, lP, lQ, lR, lS, lT, lU, lV, dR, dS, dT, bw int32
	var lW, lX, lY, lZ, dU, l4, l5, l6, l7, l8, dV, l9, ma, mb, dW, bx int32
	var mc, md, me, by, B, mf, C, n9, dX, oa, mg, ob, mh, oc, mi, od int32
	var mj, oe, mk, of, ml, mm, mn, mo, mp, mq, dY, ab, dZ, d0, mr, ms int32
	var d1, mt, mu, mv, mw, mx, my, mz, d2, mA, mB, mC, bz, mD, d3, bA int32
	var mE, mF, D, mG, E, og, d4, oh, mH, oi, mI, oj, mJ, ok, mK, ol int32
	var mL, om, mM, mN, mO, mP, d5, d6, d7, mQ, mR, on, d8, mS, mT, mU int32
	var mV, oo, op, bB, mW, mX, oq, at, F, d9, bC, or, mY, bD, mZ, os int32
	var ac int32
	var ot, ou, ov int64
	_ = nL
	bE = 0
	m0 = m.G0
	k = m0 - 16
	m.G0 = k
	r = l3 - 1
	i = *(*int32)(unsafe.Add(a, uint32(l2+r<<2)))
	if uint32(i) <= 1073741823 {
		goto C
	}
	g = bE
D:
	switch l3 - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	bZ = l3 + 1
	c = base.I32_div_s(bZ, int32(2))
	if l1|base.B2i32(l3 < 9) == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	bh = l3 & 1
	if g|bh != 0 {
		goto H
	}
	if l1 != l2 {
		goto I
	}
	d7 = l1
	mQ = k
J:
	mR = 4
	on = base.I32_div_s(bZ, mR)
	d8 = on<<2 + mR
	if 32512 < uint32(d8) {
		goto K
	}
	mS = d7
	mT = d8
	mU = mQ
L:
	mV = mU - (mT+15)&-16
	m.G0 = mV
	bB = mS
	mW = mV
M:
	m.StepsLeft = b - 1
	mX = Fn15107(m, l0, bB, c, 0, mW)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bB+c<<2))) = mX
	at = bB
	F = mX + c
c:
	if F <= 0 {
		bD = F
		goto i
	}
	d9 = F<<2 + at - 4
	bC = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = *(*int32)(unsafe.Add(a, uint32(d9)))
	if or != 0 {
		bD = bC
		goto i
	}
	mY = 1
	if mY < bC {
		d9 = d9 - 4
		bC = bC - mY
		goto N
	}
	bD = 0
i:
	mZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if mZ == 0 {
		ac = bD
		goto b
	}
	m.StepsLeft = b - 1
	Fn14982(m, mZ)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	ac = bD
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return ac
C:
	if uint32(i) < 256 {
		goto O
	}
	ea = 9
P:
	if uint32(i) < 16777216 {
		goto Q
	}
	eb = 25
R:
	if uint32(i) < 65536 {
		goto S
	}
	bF = eb
T:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(bF)%32)))+uint32(_consts[10]))))
	m2 = base.I32_div_s(33-(bF+m1), int32(2))
	g = base.I32_extend16_s(m2)
	goto D
O:
	ea = 1
	goto P
Q:
	eb = 17
	goto R
S:
	bF = ea
	goto T
F:
	if l1 != 0 {
		goto U
	}
	s = k + 8
V:
	if g == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = 1
	bT = g << (uint(aC) % 32)
	G = int32(int64(int32(uint32(aB)>>(uint(32-bT)%32))) | int64(i<<(uint(bT)%32)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(s))) = aB << (uint(bT) % 32)
	na = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>23))+uint32(_consts[11]))))
	eH = na | 256
	eI = 8
	eJ = eH * int32(uint32(G)>>(uint(eI)%32))
	eK = int32(uint32(eJ) >> 13)
	aD = int32(uint32((G<<6-eK*eK+-1048576)>>(uint(eI)%32)*eH>>7+eJ) >> 16)
	bU = aD << (uint(aC) % 32)
	bV = aD * aD
	nb = base.B2i32(uint32(bU+bV) <= uint32(G-aC))
	if uint32(bU+bV) <= uint32(G-aC) {
		goto X
	}
	eL = 0
Y:
	eM = 15
	eN = *(*int32)(unsafe.Add(a, uint32(s)))
	eO = 17
	eP = (eL+(G-bV))<<(uint(eM)%32) | int32(uint32(eN)>>(uint(eO)%32))
	bW = nb + aD
	eQ = base.I32_div_u_s(eP, bW)
	eR = 16
	aE = eQ - int32(uint32(eQ)>>(uint(eR)%32))
	eS = eP - bW*aE
	eT = eS<<(uint(eO)%32) | eN&131071
	eU = aE * aE
	eV = eT - eU
	bX = bW<<(uint(eR)%32) | aE
	if 0 <= int32(uint32(eS)>>(uint(eM)%32))-base.B2i32(uint32(eT) < uint32(eU)) {
		goto Z
	}
	eW = bX - 1
	eX = eV + bX + eW
	eY = eW
aa:
	*(*int32)(unsafe.Add(a, uint32(s))) = eX
	*(*int32)(unsafe.Add(a, uint32(l0))) = eY
	nc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = int32(uint32(nc) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	eZ = bY * bY
	*(*int32)(unsafe.Add(a, uint32(s))) = aB - eZ
	ac = base.B2i32(eZ != aB)
	goto b
E:
	if g == 0 {
		goto ab
	}
	av = 1
	J = i << (uint(g<<(uint(av)%32)) % 32)
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>23))+uint32(_consts[11]))))
	ei = m5 | 256
	ej = 8
	ek = ei * int32(uint32(J)>>(uint(ej)%32))
	el = int32(uint32(ek) >> 13)
	aw = int32(uint32((J<<6-el*el+-1048576)>>(uint(ej)%32)*ei>>7+ek) >> 16)
	bJ = aw * aw
	bK = aw << (uint(av) % 32)
	m6 = base.B2i32(uint32(bJ+bK) <= uint32(J-av))
	bL = int32(uint32(aw+m6) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL
	if l1 == 0 {
		goto ac
	}
	bM = i - bL*bL
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bM
	bN = bM
j:
	ac = base.B2i32(bN != 0)
	goto b
ab:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>23))+uint32(_consts[11]))))
	ec = m3 | 256
	ed = 8
	ee = ec * int32(uint32(i)>>(uint(ed)%32))
	ef = int32(uint32(ee) >> 13)
	au = int32(uint32((i<<6-ef*ef+-1048576)>>(uint(ed)%32)*ec>>7+ee) >> 16)
	bG = au * au
	bH = 1
	bI = au << (uint(bH) % 32)
	m4 = base.B2i32(uint32(bG+bI) <= uint32(i-bH))
	*(*int32)(unsafe.Add(a, uint32(l0))) = au + m4
	if uint32(bG+bI) <= uint32(i-bH) {
		goto ae
	}
	eg = 0
af:
	eh = i - bG + eg
	if l1 != 0 {
		bM = eh
		goto ad
	}
	bN = eh
	goto j
ae:
	eg = bI ^ -1
	goto af
ac:
	if uint32(bJ+bK) <= uint32(J-av) {
		goto ag
	}
	em = 0
ah:
	bN = J - bJ + em
	goto j
ag:
	em = bK ^ -1
	goto ah
U:
	s = l1
	goto V
W:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>23))+uint32(_consts[11]))))
	en = m7 | 256
	eo = 8
	ep = en * int32(uint32(K)>>(uint(eo)%32))
	eq = int32(uint32(ep) >> 13)
	ax = int32(uint32((K<<6-eq*eq+-1048576)>>(uint(eo)%32)*en>>7+ep) >> 16)
	bO = 1
	bP = ax << (uint(bO) % 32)
	bQ = ax * ax
	m8 = base.B2i32(uint32(bP+bQ) <= uint32(K-bO))
	if uint32(bP+bQ) <= uint32(K-bO) {
		goto ai
	}
	er = 0
aj:
	es = 15
	et = *(*int32)(unsafe.Add(a, uint32(l2)))
	eu = 17
	ev = (er+(K-bQ))<<(uint(es)%32) | int32(uint32(et)>>(uint(eu)%32))
	bR = m8 + ax
	ew = base.I32_div_u_s(ev, bR)
	ex = 16
	ay = ew - int32(uint32(ew)>>(uint(ex)%32))
	ey = ev - bR*ay
	ez = ey<<(uint(eu)%32) | et&131071
	eA = ay * ay
	eB = ez - eA
	az = bR<<(uint(ex)%32) | ay
	eC = int32(uint32(ey)>>(uint(es)%32)) - base.B2i32(uint32(ez) < uint32(eA))
	if 0 <= eC {
		goto ak
	}
	bS = eB + az
	eD = az - 1
	eE = bS + eD
	eF = eE
	aA = base.B2i32(uint32(eE) < uint32(bS)) - base.B2i32(uint32(az) <= uint32(bS))
	eG = eD
al:
	*(*int32)(unsafe.Add(a, uint32(s))) = eF
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	m9 = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = aA + base.B2i32(aA|m9 != 0)
	goto b
ai:
	er = bP ^ -1
	goto aj
ak:
	eF = eB
	aA = eC
	eG = az
	goto al
X:
	eL = bU ^ -1
	goto Y
Z:
	eX = eV
	eY = bX
	goto aa
G:
	e0 = 1
	p = l3 & e0
	nd = m.G0
	e1 = 16
	L = nd - e1
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	e2 = 2
	d = base.I32_div_s(c-e0, e2)
	ad = d << (uint(e2) % 32)
	e3 = ad + c<<3
	e4 = e3 + e1
	if uint32(e4) <= 32512 {
		goto am
	}
	m.StepsLeft = b - 1
	ne = Fn14981(m, L+12, e4)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	f = ne
an:
	e = c - d
	e6 = f + c<<2
	l = e6 + 4
	if g != 0 {
		goto ao
	}
	aI = c + e
	if aI == -1 {
		goto k
	}
	fq = 2
	fr = p << (uint(fq) % 32)
	fs = l2 + d<<(uint(fq)%32) - fr - 4
	cb = *(*int32)(unsafe.Add(a, uint32(fs)))
	if aI == 0 {
		ce = cb
		cf = l
		goto l
	}
	ft = c << 1
	fu = aI & 7
	if fu != 0 {
		goto ap
	}
	fz = aI
	cc = cb
	fA = fs
	aL = l
aq:
	if 4294967288 < uint32(d-ft) {
		ce = cc
		cf = aL
		goto l
	}
	fB = fz
	fC = cc
	aM = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = aL + aM
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	fD = 4
	ag = aM + fA
	ni = *(*int32)(unsafe.Add(a, uint32(ag+fD)))
	*(*int32)(unsafe.Add(a, uint32(af+fD))) = ni
	cd = 8
	ot = *(*int64)(unsafe.Add(a, uint32(ag+cd)))
	*(*int64)(unsafe.Add(a, uint32(af+cd))) = ot
	fE = 16
	ou = *(*int64)(unsafe.Add(a, uint32(ag+fE)))
	*(*int64)(unsafe.Add(a, uint32(af+fE))) = ou
	fF = 24
	ov = *(*int64)(unsafe.Add(a, uint32(ag+fF)))
	*(*int64)(unsafe.Add(a, uint32(af+fF))) = ov
	fG = 32
	fH = aM + fG
	fI = *(*int32)(unsafe.Add(a, uint32(ag+fG)))
	fJ = fB - cd
	if fJ != 0 {
		fB = fJ
		fC = fI
		aM = fH
		goto ar
	}
	ce = fI
	cf = aL + fH
l:
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce
k:
	fK = d << 2
	q = l0 + fK
	fL = l + fK
	ah = fL + 4
	m.StepsLeft = b - 1
	fM = Fn15107(m, q, ah, e, 0, f)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if fM != 0 {
		goto as
	}
at:
	aQ = 1
	aR = l + c<<2
	ai = aR + 4
	nm = m.G0
	u = nm - 16
	m.G0 = u
	v = c + aQ
	if v != 0 {
		goto au
	}
av:
	gv = q + e<<2
	h = *(*int32)(unsafe.Add(a, uint32(gv-4)))
	gw = h ^ -1
	gx = 16
	aV = int32(uint32(h) >> (uint(gx) % 32))
	aj = base.I32_div_u_s(gw, aV)
	gy = 65535
	cq = (gw-aj*aV)<<(uint(gx)%32) | gy
	gz = h & gy
	cr = aj * gz
	if uint32(cr) <= uint32(cq) {
		aW = aj
		aX = cq
		goto e
	}
	gA = aj - 1
	ak = h + cq
	if uint32(ak) < uint32(h) {
		goto aw
	}
	if uint32(cr) <= uint32(ak) {
		goto ax
	}
	aW = aj - 2
	aX = h + ak
e:
	gB = aX - cr
	aY = base.I32_div_u_s(gB, aV)
	gC = (gB-aV*aY)<<16 | 65535
	gD = aY * gz
	if uint32(gC) < uint32(gD) {
		goto ay
	}
	gI = aY
az:
	cs = gI | aW<<16
	gJ = cs * h
	aZ = *(*int32)(unsafe.Add(a, uint32(gv-8)))
	al = gJ + aZ
	if uint32(al) < uint32(gJ) {
		goto aA
	}
	N = cs
	gL = al
aB:
	ct = 16
	gM = int32(uint32(N) >> (uint(ct) % 32))
	gN = int32(uint32(aZ) >> (uint(ct) % 32))
	gO = gM * gN
	gP = 65535
	gQ = N & gP
	gR = gN * gQ
	gS = aZ & gP
	gT = gS * gQ
	cu = gR + gM*gS + int32(uint32(gT)>>(uint(ct)%32))
	if uint32(cu) < uint32(gR) {
		goto aC
	}
	gU = gO
aD:
	gV = gU + int32(uint32(cu)>>16)
	cv = gL + gV
	if uint32(gV) <= uint32(cv) {
		a0 = N
		goto m
	}
	gW = N - 1
	if uint32(cv) < uint32(h) {
		goto aE
	}
	gX = N - 2
	if uint32(gT&65535|cu<<16) < uint32(aZ) {
		goto aF
	}
	gY = gX
aG:
	if uint32(cv) <= uint32(h) {
		goto aH
	}
	gZ = gX
aI:
	a0 = gZ
m:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a0
	if e <= 199 {
		goto aJ
	}
	if uint32(e) <= 1999 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	O = v - e
	g0 = O + 1
	if g0 < e {
		goto aL
	}
	P = e
aM:
	if e < O {
		goto aN
	}
	if O*3 <= P {
		Q = O
		goto n
	}
	g2 = 1
	nB = base.I32_div_s(O-g2, int32(2))
	Q = nB + g2
n:
	cx = 1
	m.StepsLeft = b - 1
	cy = Fn15040(m, P+cx)
	a = m.M
	b = m.StepsLeft
	cz = cy >> (uint(cx) % 32)
	if cz < Q {
		goto aO
	}
	g3 = cz
aP:
	if cz < P {
		goto aQ
	}
	g4 = 0
aR:
	g5 = 4
	g6 = P + cy<<(uint(cx)%32) + g4 + g5
	g7 = Q + Q<<1 + g5
	if g7 < g6 {
		goto aS
	}
	g8 = g7
aT:
	cA = (Q + g8) << 2
	if uint32(cA) <= 32512 {
		goto aU
	}
	m.StepsLeft = b - 1
	nC = Fn14981(m, u+8, cA)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	ha = nC
aV:
	m.StepsLeft = b - 1
	hb = Fn15059(m, ai, l, v, q, e, ha)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hc == 0 {
		a1 = hb
		goto f
	}
	m.StepsLeft = b - 1
	Fn14982(m, hc)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	a1 = hb
f:
	cB = 2
	*(*int32)(unsafe.Add(a, uint32(ai+(v-e)<<(uint(cB)%32)))) = a1
	m.G0 = u + 16
	hd = d + 1
	nG = *(*int32)(unsafe.Add(a, uint32(ai+hd<<(uint(cB)%32))))
	he = fM + nG
	if uint32(cB) <= uint32(he) {
		goto aW
	}
	a2 = aR + 8
	H = 1
	am = 31
	nH = *(*int32)(unsafe.Add(a, uint32(a2)))
	cC = int32(uint32(nH) >> (uint(H) % 32))
	a3 = d - H
	if a3 == 0 {
		cI = l0
		cJ = cC
		goto o
	}
	hf = a3 & 3
	if hf != 0 {
		goto aX
	}
	cF = l0
	hr = a2
	cG = cC
	hs = a3
aY:
	if uint32(d-2) < 3 {
		cI = cF
		cJ = cG
		goto o
	}
	R = cF
	S = hr + 16
	ht = cG
	hu = hs
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = 12
	hw = *(*int32)(unsafe.Add(a, uint32(S-hv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = hw<<(uint(am)%32) + ht
	cH = 4
	hx = 8
	hy = *(*int32)(unsafe.Add(a, uint32(S-hx)))
	*(*int32)(unsafe.Add(a, uint32(R+cH))) = hy<<(uint(am)%32) | int32(uint32(hw)>>(uint(H)%32))
	hz = *(*int32)(unsafe.Add(a, uint32(S-cH)))
	*(*int32)(unsafe.Add(a, uint32(R+hx))) = hz<<(uint(am)%32) | int32(uint32(hy)>>(uint(H)%32))
	hA = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R+hv))) = hA<<(uint(am)%32) | int32(uint32(hz)>>(uint(H)%32))
	hB = 16
	hC = R + hB
	hD = int32(uint32(hA) >> (uint(H) % 32))
	hE = hu - cH
	if hE != 0 {
		R = hC
		S = S + hB
		ht = hD
		hu = hE
		goto aZ
	}
	cI = hC
	cJ = hD
o:
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	hF = q - 4
	nI = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = nI | he<<31
	nJ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hG = -1
	nK = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if nJ&int32(uint32(hG)>>(uint(g^hG+int32(base.Ui32(int32(32))>>(uint(p)%32)))%32))|int32(uint32(nK)>>3) != 0 {
		ao = aQ
		goto d
	}
	m.StepsLeft = b - 1
	nL = Fn15015(m, f, q, e, a2, hd)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	T = e6 + 8
	hH = 0
	if e != 1 {
		goto a0
	}
	hU = T
	hV = T
	hW = f
	cO = hH
a1:
	hX = *(*int32)(unsafe.Add(a, uint32(hV)))
	hY = *(*int32)(unsafe.Add(a, uint32(hW)))
	hZ = hX - hY
	*(*int32)(unsafe.Add(a, uint32(hU))) = hZ - cO
	cP = base.B2i32(uint32(hX) < uint32(hY)) | base.B2i32(uint32(hZ) < uint32(cO))
a2:
	a7 = T + e<<2
	h0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = h0 - cP
	if uint32(h0) < uint32(cP) {
		goto a3
	}
a4:
	h2 = 4
	cQ = c<<3 + f + h2
	cR = c<<2 + f - h2
	h3 = d + 1
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = h3 - 1
	if h4 <= 0 {
		goto p
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	h6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h7 = 4
	if h5 == h6 {
		cQ = cQ - h7
		cR = cR - h7
		h3 = h4
		goto a5
	}
	if uint32(h5) < uint32(h6) {
		goto p
	}
	h8 = 2
	cS = 0
	a9 = T
	cT = q
	h9 = e
	ia = cS
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(a9)))
	ic = *(*int32)(unsafe.Add(a, uint32(cT)))
	id = 65535
	ie = ic & id
	ig = ie * h8
	ba = 16
	ih = int32(uint32(ic) >> (uint(ba) % 32))
	ii = ih * h8
	cU = ii + ie*cS + int32(uint32(ig)>>(uint(ba)%32))
	cV = ib + ig&id + cU<<(uint(ba)%32)
	ij = ia + cV
	*(*int32)(unsafe.Add(a, uint32(a9))) = ij
	ik = cS * ih
	if uint32(cU) < uint32(ii) {
		goto a7
	}
	il = ik
a8:
	im = int32(uint32(cU)>>(uint(ba)%32)) + il + base.B2i32(uint32(cV) < uint32(ib)) + base.B2i32(uint32(ij) < uint32(cV))
	in = 4
	io = h9 - 1
	if io != 0 {
		a9 = a9 + in
		cT = cT + in
		h9 = io
		ia = im
		goto a6
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a7)))
	iq = im + ip
	*(*int32)(unsafe.Add(a, uint32(a7))) = iq
	if uint32(ip) <= uint32(iq) {
		goto q
	}
	ir = 1
	if d <= ir {
		goto a9
	}
	is = d
ba:
	bb = c<<3 - d<<2 + f + 12
	it = is
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = it - 1
	if iu == 0 {
		goto q
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bb)))
	iv = nN + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iv
	if iv == 0 {
		bb = bb + 4
		it = iu
		goto bb
	}
q:
	bc = l0
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = iw - 1
	if iw == 0 {
		bc = bc + 4
		goto bc
	}
p:
	cW = c<<3 - d<<2 + f + 4
	ix = e - d
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(cW)))
	if nO != 0 {
		goto g
	}
	iy = ix - 1
	if iy != 0 {
		cW = cW - 4
		ix = iy
		goto bd
	}
	m.StepsLeft = b - 1
	Fn15042(m, f, l0, d)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	cX = d<<3 + f - 4
	iz = d + 1
	cY = fL
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = iz - 1
	if iA <= 0 {
		goto bf
	}
	iB = *(*int32)(unsafe.Add(a, uint32(cX)))
	iC = *(*int32)(unsafe.Add(a, uint32(cY)))
	iD = 4
	if iB == iC {
		cX = cX - iD
		iz = iA
		cY = cY - iD
		goto be
	}
	if uint32(iC) <= uint32(iB) {
		goto r
	}
g:
	ao = 1
d:
	i6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if i6 != 0 {
		goto bg
	}
bh:
	if g|p != 0 {
		goto bi
	}
bj:
	m.G0 = L + 16
	ac = ao
	goto b
am:
	e5 = L - (e3+31)&-16
	m.G0 = e5
	f = e5
	goto an
a:
	m.StepsLeft = b
	return 0
ao:
	ng = base.B2i32(uint32(p+1) < uint32(d))
	if uint32(p+1) < uint32(d) {
		goto bk
	}
	b0 = 0
bl:
	b1 = 2
	e7 = 4
	b2 = 1
	aF = c + e + ng + b2
	ae = g << (uint(b2) % 32)
	b3 = 32 - ae
	e8 = aF << (uint(b1) % 32)
	b4 = l + b0 + e8
	e9 = l2 + d<<(uint(b1)%32) + b0 - p<<(uint(b1)%32) - e7 + e8
	fa = e9 - e7
	nh = *(*int32)(unsafe.Add(a, uint32(fa)))
	b5 = nh << (uint(ae) % 32)
	b6 = aF - b2
	if b6 == 0 {
		b9 = b5
		ca = b4
		goto s
	}
	if b6&1 != 0 {
		goto bm
	}
	fe = fa
	b7 = b5
	b8 = b4
	ff = b6
bn:
	if aF == 2 {
		b9 = b7
		ca = b8
		goto s
	}
	fg = 8
	aG = fe - fg
	fh = b7
	aH = b8 - fg
	fi = ff
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = 4
	fk = *(*int32)(unsafe.Add(a, uint32(aG+fj)))
	*(*int32)(unsafe.Add(a, uint32(aH+fj))) = fh | int32(uint32(fk)>>(uint(b3)%32))
	fl = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = int32(int64(fk<<(uint(ae)%32)) | int64(int32(uint32(fl)>>(uint(b3)%32))))
	fm = 8
	fn = aH - fm
	fo = fl << (uint(ae) % 32)
	fp = fi - 2
	if fp != 0 {
		aG = aG - fm
		fh = fo
		aH = fn
		fi = fp
		goto bo
	}
	b9 = fo
	ca = fn + 8
s:
	*(*int32)(unsafe.Add(a, uint32(ca-4))) = b9
	goto k
bk:
	b0 = -4
	goto bl
bm:
	fb = b4 - 4
	fc = e9 - 8
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = int32(int64(b5) | int64(int32(uint32(fd)>>(uint(b3)%32))))
	fe = fc
	b7 = fd << (uint(ae) % 32)
	b8 = fb
	ff = aF - 2
	goto bn
ap:
	aJ = 0
	fv = cb
	fw = d - ft
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l+aJ))) = fv
	fx = fw + 1
	fy = *(*int32)(unsafe.Add(a, uint32(aJ+(l2+(ad-fr)))))
	aK = aJ + 4
	if aK != fu<<2 {
		aJ = aK
		fv = fy
		fw = fx
		goto bp
	}
	fz = 0 - fx
	cc = fy
	fA = l2 + (ad - p<<2) + aK - 4
	aL = l + aK
	goto aq
as:
	fN = 0
	if e != 1 {
		goto bq
	}
	f1 = ah
	f2 = ah
	f3 = q
	f4 = fN
br:
	nk = *(*int32)(unsafe.Add(a, uint32(f2)))
	nl = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = nk - nl - f4
bs:
	goto at
bq:
	aN = ah
	aO = ah
	aP = q
	fO = e & -2
	cg = fN
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	fR = fP - fQ
	*(*int32)(unsafe.Add(a, uint32(aN))) = fR - cg
	ch = 4
	fS = *(*int32)(unsafe.Add(a, uint32(aO+ch)))
	fT = *(*int32)(unsafe.Add(a, uint32(aP+ch)))
	fU = fS - fT
	fV = base.B2i32(uint32(fP) < uint32(fQ)) | base.B2i32(uint32(fR) < uint32(cg))
	*(*int32)(unsafe.Add(a, uint32(aN+ch))) = fU - fV
	fW = base.B2i32(uint32(fS) < uint32(fT)) | base.B2i32(uint32(fU) < uint32(fV))
	ci = 8
	fX = aN + ci
	fY = aP + ci
	fZ = aO + ci
	f0 = fO - 2
	if f0 != 0 {
		aN = fX
		aO = fZ
		aP = fY
		fO = f0
		cg = fW
		goto bt
	}
	if e&1 == 0 {
		goto bs
	}
	f1 = fX
	f2 = fZ
	f3 = fY
	f4 = fW
	goto br
au:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = v - 1
	if aS == 0 {
		goto bu
	}
	f5 = aS & 7
	if f5 == 0 {
		goto bv
	}
	f6 = cj
	ck = f
	f7 = f5
	f8 = l
	f9 = aS
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f6
	ga = 1
	gb = f9 - ga
	gc = 4
	gd = ck + gc
	cl = f8 + gc
	ge = *(*int32)(unsafe.Add(a, uint32(cl)))
	gf = f7 - ga
	if gf != 0 {
		f6 = ge
		ck = gd
		f7 = gf
		f8 = cl
		f9 = gb
		goto bw
	}
	cm = ge
	aT = gd
	gg = cl
	gh = gb
bx:
	if uint32(v-2) < 7 {
		co = cm
		cp = aT
		goto t
	}
	gi = cm
	aU = 0
	gj = gh
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aT + aU
	*(*int32)(unsafe.Add(a, uint32(w))) = gi
	gk = 4
	x = gg + aU
	nn = *(*int32)(unsafe.Add(a, uint32(x+gk)))
	*(*int32)(unsafe.Add(a, uint32(w+gk))) = nn
	cn = 8
	no = *(*int32)(unsafe.Add(a, uint32(x+cn)))
	*(*int32)(unsafe.Add(a, uint32(w+cn))) = no
	gl = 12
	np = *(*int32)(unsafe.Add(a, uint32(x+gl)))
	*(*int32)(unsafe.Add(a, uint32(w+gl))) = np
	gm = 16
	nq = *(*int32)(unsafe.Add(a, uint32(x+gm)))
	*(*int32)(unsafe.Add(a, uint32(w+gm))) = nq
	gn = 20
	nr = *(*int32)(unsafe.Add(a, uint32(x+gn)))
	*(*int32)(unsafe.Add(a, uint32(w+gn))) = nr
	gp = 24
	ns = *(*int32)(unsafe.Add(a, uint32(x+gp)))
	*(*int32)(unsafe.Add(a, uint32(w+gp))) = ns
	gq = 28
	nt = *(*int32)(unsafe.Add(a, uint32(x+gq)))
	*(*int32)(unsafe.Add(a, uint32(w+gq))) = nt
	gr = 32
	gs = aU + gr
	gt = *(*int32)(unsafe.Add(a, uint32(x+gr)))
	gu = gj - cn
	if gu != 0 {
		gi = gt
		aU = gs
		gj = gu
		goto by
	}
	co = gt
	cp = aT + gs
t:
	*(*int32)(unsafe.Add(a, uint32(cp))) = co
	goto av
bu:
	co = cj
	cp = f
	goto t
bv:
	cm = cj
	aT = f
	gg = l
	gh = aS
	goto bx
aw:
	aW = gA
	aX = ak
	goto e
ax:
	aW = gA
	aX = ak
	goto e
ay:
	gE = -1
	gF = gC + h
	if uint32(gF) < uint32(gD) {
		goto bz
	}
	gG = gE
bA:
	if uint32(gF) < uint32(h) {
		goto bB
	}
	gH = gG
bC:
	gI = aY + gH
	goto az
bz:
	gG = -2
	goto bA
bB:
	gH = gE
	goto bC
aA:
	nu = base.B2i32(uint32(h) <= uint32(al))
	if uint32(h) <= uint32(al) {
		goto bD
	}
	gK = 0
bE:
	N = nu ^ -1 + cs
	gL = al - (h + gK)
	goto aB
bD:
	gK = h
	goto bE
aC:
	gU = gO + 65536
	goto aD
aE:
	a0 = gW
	goto m
aF:
	gY = gW
	goto aG
aH:
	gZ = gY
	goto aI
aJ:
	m.StepsLeft = b - 1
	nv = Fn15053(m, ai, f, v, q, e, a0)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	a1 = nv
	goto f
aK:
	m.StepsLeft = b - 1
	nx = Fn15054(m, ai, f, v, q, e, u+12)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	a1 = nx
	goto f
aL:
	P = g0
	goto aM
aN:
	cw = 1
	g1 = O - cw
	nz = base.I32_div_s(g1, P)
	nA = base.I32_div_s(g1, nz+cw)
	Q = nA + cw
	goto n
aO:
	g3 = cy
	goto aP
aQ:
	g4 = g3
	goto aR
aS:
	g8 = g6
	goto aT
aU:
	g9 = u - (cA+15)&-16
	m.G0 = g9
	ha = g9
	goto aV
aW:
	if ad == 0 {
		ao = aQ
		goto d
	}
	base.MemoryFill(m, l0, int32(255), ad)
	ao = aQ
	goto d
aX:
	cD = l0
	hg = a2
	hh = hf
	hi = cC
	hj = a3
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = 4
	cE = hg + hk
	hl = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = hi + hl<<(uint(am)%32)
	hm = 1
	hn = hj - hm
	ho = cD + hk
	hp = int32(uint32(hl) >> (uint(H) % 32))
	hq = hh - hm
	if hq != 0 {
		cD = ho
		hg = cE
		hh = hq
		hi = hp
		hj = hn
		goto bF
	}
	cF = ho
	hr = cE
	cG = hp
	hs = hn
	goto aY
a0:
	a4 = T
	a5 = T
	a6 = f
	hI = e & -2
	cK = hH
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	hK = *(*int32)(unsafe.Add(a, uint32(a6)))
	hL = hJ - hK
	*(*int32)(unsafe.Add(a, uint32(a4))) = hL - cK
	cL = 4
	hM = *(*int32)(unsafe.Add(a, uint32(a5+cL)))
	hN = *(*int32)(unsafe.Add(a, uint32(a6+cL)))
	hO = hM - hN
	hP = base.B2i32(uint32(hJ) < uint32(hK)) | base.B2i32(uint32(hL) < uint32(cK))
	*(*int32)(unsafe.Add(a, uint32(a4+cL))) = hO - hP
	cM = base.B2i32(uint32(hM) < uint32(hN)) | base.B2i32(uint32(hO) < uint32(hP))
	cN = 8
	hQ = a4 + cN
	hR = a6 + cN
	hS = a5 + cN
	hT = hI - 2
	if hT != 0 {
		a4 = hQ
		a5 = hS
		a6 = hR
		hI = hT
		cK = cM
		goto bG
	}
	if e&1 == 0 {
		cP = cM
		goto a2
	}
	hU = hQ
	hV = hS
	hW = hR
	cO = cM
	goto a1
a3:
	a8 = c<<3 - d<<2 + f + 12
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = h1 - 1
	if h1 == 0 {
		a8 = a8 + 4
		goto bH
	}
	goto a4
a7:
	il = ik + 65536
	goto a8
a9:
	is = ir
	goto ba
r:
	bf = l0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = i5 - 1
	if i5 == 0 {
		bf = bf + 4
		goto bI
	}
	goto g
bf:
	if g == 0 {
		goto bJ
	}
	iE = 1
	an = g << (uint(iE) % 32)
	cZ = 32 - an
	iF = d << 2
	c0 = l + iF
	iG = l2 + iF
	iH = iG - 4
	nQ = *(*int32)(unsafe.Add(a, uint32(iH)))
	c1 = nQ << (uint(an) % 32)
	c2 = d - iE
	if c2 == 0 {
		c5 = c1
		c6 = c0
		goto u
	}
	if c2&1 != 0 {
		goto bK
	}
	iL = iH
	c3 = c1
	c4 = c0
	iM = c2
bL:
	if d == 2 {
		c5 = c3
		c6 = c4
		goto u
	}
	iN = 8
	bd = iL - iN
	iO = c3
	be = c4 - iN
	iP = iM
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = 4
	iR = *(*int32)(unsafe.Add(a, uint32(bd+iQ)))
	*(*int32)(unsafe.Add(a, uint32(be+iQ))) = iO | int32(uint32(iR)>>(uint(cZ)%32))
	iS = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = int32(int64(iR<<(uint(an)%32)) | int64(int32(uint32(iS)>>(uint(cZ)%32))))
	iT = 8
	iU = be - iT
	iV = iS << (uint(an) % 32)
	iW = iP - 2
	if iW != 0 {
		bd = bd - iT
		iO = iV
		be = iU
		iP = iW
		goto bM
	}
	c5 = iV
	c6 = iU + 8
u:
	*(*int32)(unsafe.Add(a, uint32(c6-4))) = c5
	iX = l
bN:
	iY = 2
	iZ = d<<(uint(iY)%32) - 4
	c7 = iX + (iZ - p<<(uint(iY)%32))
	c8 = iZ + f
	i0 = d - p + 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = i0 - 1
	if i1 <= 0 {
		goto bP
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	i4 = 4
	if i2 == i3 {
		c7 = c7 - i4
		c8 = c8 - i4
		i0 = i1
		goto bO
	}
	if uint32(i2) < uint32(i3) {
		goto g
	}
	goto r
bJ:
	iX = l2
	goto bN
bK:
	iI = c0 - 4
	iJ = iG - 8
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = int32(int64(c1) | int64(int32(uint32(iK)>>(uint(cZ)%32))))
	iL = iJ
	c3 = iK << (uint(an) % 32)
	c4 = iI
	iM = d - 2
	goto bL
bP:
	ao = 0
	goto d
bg:
	m.StepsLeft = b - 1
	Fn14982(m, i6)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto bh
bi:
	if p != 0 {
		goto bQ
	}
	i7 = 0
bR:
	I = i7 + g
	ap = 32 - I
	nS = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = int32(uint32(nS) >> (uint(I) % 32))
	bg = c - 1
	if bg == 0 {
		df = l0
		dg = c9
		goto v
	}
	i8 = bg & 3
	if i8 != 0 {
		goto bS
	}
	dc = l0
	jk = l0
	dd = c9
	jl = bg
bT:
	if uint32(c-2) < 3 {
		df = dc
		dg = dd
		goto v
	}
	U = dc
	V = jk + 16
	jm = dd
	jn = jl
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = 12
	jp = *(*int32)(unsafe.Add(a, uint32(V-jo)))
	*(*int32)(unsafe.Add(a, uint32(U))) = int32(int64(jp<<(uint(ap)%32)) + int64(jm))
	de = 4
	jq = 8
	jr = *(*int32)(unsafe.Add(a, uint32(V-jq)))
	*(*int32)(unsafe.Add(a, uint32(U+de))) = int32(int64(jr<<(uint(ap)%32)) | int64(int32(uint32(jp)>>(uint(I)%32))))
	js = *(*int32)(unsafe.Add(a, uint32(V-de)))
	*(*int32)(unsafe.Add(a, uint32(U+jq))) = int32(int64(js<<(uint(ap)%32)) | int64(int32(uint32(jr)>>(uint(I)%32))))
	jt = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U+jo))) = int32(int64(jt<<(uint(ap)%32)) | int64(int32(uint32(js)>>(uint(I)%32))))
	ju = 16
	jv = U + ju
	jw = int32(uint32(jt) >> (uint(I) % 32))
	jx = jn - de
	if jx != 0 {
		U = jv
		V = V + ju
		jm = jw
		jn = jx
		goto bU
	}
	df = jv
	dg = jw
v:
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	goto bj
bQ:
	i7 = 16
	goto bR
bS:
	da = l0
	i9 = l0
	ja = i8
	jb = c9
	jc = bg
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = 4
	db = i9 + jd
	je = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = int32(int64(jb) + int64(je<<(uint(ap)%32)))
	jf = 1
	jg = jc - jf
	jh = da + jd
	ji = int32(uint32(je) >> (uint(I) % 32))
	jj = ja - jf
	if jj != 0 {
		da = jh
		i9 = db
		ja = jj
		jb = ji
		jc = jg
		goto bV
	}
	dc = jh
	jk = db
	dd = ji
	jl = jg
	goto bT
H:
	jy = c << 1
	jz = 4
	nT = base.I32_div_s(bZ, jz)
	jA = (jy + nT) << 2
	jB = jA + jz
	if uint32(jB) <= 32512 {
		goto bW
	}
	m.StepsLeft = b - 1
	nU = Fn14981(m, k+8, jB)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	j = nU
bX:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if g != 0 {
		goto bY
	}
	if l3 == 0 {
		goto w
	}
	dp = j + bh<<2
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		dv = dq
		dw = dp
		goto x
	}
	jX = r & 7
	if jX != 0 {
		goto bZ
	}
	j8 = l2
	dt = dq
	j9 = r
	bk = dp
b0:
	if uint32(l3-2) < 7 {
		dv = dt
		dw = bk
		goto x
	}
	ka = dt
	kb = j9
	bl = bE
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bl + bk
	*(*int32)(unsafe.Add(a, uint32(y))) = ka
	kc = 4
	z = j8 + bl
	nX = *(*int32)(unsafe.Add(a, uint32(z+kc)))
	*(*int32)(unsafe.Add(a, uint32(y+kc))) = nX
	du = 8
	nY = *(*int32)(unsafe.Add(a, uint32(z+du)))
	*(*int32)(unsafe.Add(a, uint32(y+du))) = nY
	kd = 12
	nZ = *(*int32)(unsafe.Add(a, uint32(z+kd)))
	*(*int32)(unsafe.Add(a, uint32(y+kd))) = nZ
	ke = 16
	n0 = *(*int32)(unsafe.Add(a, uint32(z+ke)))
	*(*int32)(unsafe.Add(a, uint32(y+ke))) = n0
	kf = 20
	n1 = *(*int32)(unsafe.Add(a, uint32(z+kf)))
	*(*int32)(unsafe.Add(a, uint32(y+kf))) = n1
	kg = 24
	n2 = *(*int32)(unsafe.Add(a, uint32(z+kg)))
	*(*int32)(unsafe.Add(a, uint32(y+kg))) = n2
	kh = 28
	n3 = *(*int32)(unsafe.Add(a, uint32(z+kh)))
	*(*int32)(unsafe.Add(a, uint32(y+kh))) = n3
	ki = 32
	kj = bl + ki
	kk = *(*int32)(unsafe.Add(a, uint32(z+ki)))
	kl = kb - du
	if kl != 0 {
		ka = kk
		kb = kl
		bl = kj
		goto b1
	}
	dv = kk
	dw = kj + bk
x:
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv
w:
	n = g + bh<<4
	km = int32(-1) << (uint(n) % 32)
	if l1 != 0 {
		goto b2
	}
	kn = -2 - km
b3:
	m.StepsLeft = b - 1
	n4 = Fn15107(m, l0, j, c, kn, j+jy<<2)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = n6 & int32(int64(km)^int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bm
	ko = bm << 1
	kp = int32(uint32(ko) >> 16)
	kq = ko & 65535
	bn = j
	dx = l0
	kr = c
	ks = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bn)))
	ku = *(*int32)(unsafe.Add(a, uint32(dx)))
	kv = 65535
	kw = ku & kv
	kx = kw * kq
	bo = 16
	ky = int32(uint32(ku) >> (uint(bo) % 32))
	kz = ky * kq
	dy = kz + kw*kp + int32(uint32(kx)>>(uint(bo)%32))
	dz = kt + kx&kv + dy<<(uint(bo)%32)
	kA = ks + dz
	*(*int32)(unsafe.Add(a, uint32(bn))) = kA
	kB = kp * ky
	if uint32(dy) < uint32(kz) {
		goto b5
	}
	kC = kB
b6:
	kD = int32(uint32(dy)>>(uint(bo)%32)) + kC + base.B2i32(uint32(dz) < uint32(kt)) + base.B2i32(uint32(kA) < uint32(dz))
	kE = 4
	kF = kr - 1
	if kF != 0 {
		bn = bn + kE
		dx = dx + kE
		kr = kF
		ks = kD
		goto b4
	}
	kG = int32(uint32(bm) >> 16)
	kH = bm & 65535
	bp = j
	dA = k + 4
	kI = 1
	dB = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	kK = *(*int32)(unsafe.Add(a, uint32(dA)))
	bq = 16
	kL = int32(uint32(kK) >> (uint(bq) % 32))
	kM = kL * kH
	kN = 65535
	kO = kK & kN
	kP = kO * kH
	dC = kM + kO*kG + int32(uint32(kP)>>(uint(bq)%32))
	kQ = dC<<(uint(bq)%32) | kP&kN
	kR = kJ - kQ
	*(*int32)(unsafe.Add(a, uint32(bp))) = kR - dB
	kS = kL * kG
	if uint32(dC) < uint32(kM) {
		goto b8
	}
	kT = kS
b9:
	br = int32(uint32(dC)>>(uint(bq)%32)) + kT + base.B2i32(uint32(kJ) < uint32(kQ)) + base.B2i32(uint32(kR) < uint32(dB))
	kU = 4
	kV = kI - 1
	if kV != 0 {
		bp = bp + kU
		dA = dA + kU
		kI = kV
		dB = br
		goto b7
	}
	if l3 < 3 {
		bt = br
		goto h
	}
	kW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = kW - br
	if uint32(br) <= uint32(kW) {
		bt = 0
		goto h
	}
	kX = 2
	if c <= kX {
		goto ca
	}
	kY = c
cb:
	kZ = kY - 1
	bs = j + 8
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = 1
	k1 = kZ - k0
	if k1 == 0 {
		bt = k0
		goto h
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = k2 - 1
	if k2 == 0 {
		kZ = k1
		bs = bs + 4
		goto cc
	}
	bt = 0
h:
	ar = 32 - n
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = int32(uint32(n7) >> (uint(n) % 32))
	bu = c - 1
	if bu == 0 {
		dJ = l0
		dK = dD
		goto y
	}
	k3 = bu & 3
	if k3 != 0 {
		goto cd
	}
	dG = l0
	lf = l0
	dH = dD
	lg = bu
ce:
	if uint32(c-2) < 3 {
		dJ = dG
		dK = dH
		goto y
	}
	W = dG
	X = lf + 16
	lh = dH
	li = lg
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = 12
	lk = *(*int32)(unsafe.Add(a, uint32(X-lj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(int64(lk<<(uint(ar)%32)) + int64(lh))
	dI = 4
	ll = 8
	lm = *(*int32)(unsafe.Add(a, uint32(X-ll)))
	*(*int32)(unsafe.Add(a, uint32(W+dI))) = int32(int64(lm<<(uint(ar)%32)) | int64(int32(uint32(lk)>>(uint(n)%32))))
	ln = *(*int32)(unsafe.Add(a, uint32(X-dI)))
	*(*int32)(unsafe.Add(a, uint32(W+ll))) = int32(int64(ln<<(uint(ar)%32)) | int64(int32(uint32(lm)>>(uint(n)%32))))
	lo = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W+lj))) = int32(int64(lo<<(uint(ar)%32)) | int64(int32(uint32(ln)>>(uint(n)%32))))
	lp = 16
	lq = W + lp
	lr = int32(uint32(lo) >> (uint(n) % 32))
	ls = li - dI
	if ls != 0 {
		W = lq
		X = X + lp
		lh = lr
		li = ls
		goto cf
	}
	dJ = lq
	dK = lr
y:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	*(*int32)(unsafe.Add(a, uint32(j+c<<2))) = kD + n4 - bt
	if l1 != 0 {
		goto cg
	}
	o = j
ch:
	lt = base.B2i32(n < 16)
	A = c + lt
	if n < 16 {
		goto ci
	}
	lu = 4
cj:
	Y = j + lu
	lv = n << 1
	if n < 16 {
		goto ck
	}
	t = lv - 32
cl:
	if t != 0 {
		goto cm
	}
	if A == 0 {
		at = o
		F = A
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Y)))
	bw = A - 1
	if bw == 0 {
		goto cn
	}
	lW = bw & 7
	if lW == 0 {
		goto co
	}
	lX = bw
	lY = lW
	lZ = dT
	dU = o
	l4 = Y
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = lZ
	l5 = 1
	l6 = lX - l5
	l7 = 4
	l8 = dU + l7
	dV = l4 + l7
	l9 = *(*int32)(unsafe.Add(a, uint32(dV)))
	ma = lY - l5
	if ma != 0 {
		lX = l6
		lY = ma
		lZ = l9
		dU = l8
		l4 = dV
		goto cp
	}
	mb = l6
	dW = l9
	bx = l8
	mc = dV
cq:
	if 7 <= uint32(lt+c-2) {
		goto cr
	}
	mp = dW
	mq = bx
cs:
	*(*int32)(unsafe.Add(a, uint32(mq))) = mp
	at = o
	F = A
	goto c
bW:
	jC = k - (jA+19)&-16
	m.G0 = jC
	j = jC
	goto bX
bY:
	jD = 2
	jE = 1
	aq = g << (uint(jE) % 32)
	dh = 32 - aq
	jF = l3 << (uint(jD) % 32)
	di = j + bh<<(uint(jD)%32) + jF
	jG = l2 + jF
	jH = jG - 4
	nW = *(*int32)(unsafe.Add(a, uint32(jH)))
	dj = nW << (uint(aq) % 32)
	dk = l3 - jE
	if dk == 0 {
		dn = dj
		do = di
		goto z
	}
	if dk&1 != 0 {
		goto ct
	}
	jL = jH
	dl = dj
	dm = di
	jM = dk
cu:
	if l3 == 2 {
		dn = dl
		do = dm
		goto z
	}
	jN = 8
	bi = jL - jN
	jO = dl
	bj = dm - jN
	jP = jM
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = 4
	jR = *(*int32)(unsafe.Add(a, uint32(bi+jQ)))
	*(*int32)(unsafe.Add(a, uint32(bj+jQ))) = jO | int32(uint32(jR)>>(uint(dh)%32))
	jS = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = int32(int64(jR<<(uint(aq)%32)) | int64(int32(uint32(jS)>>(uint(dh)%32))))
	jT = 8
	jU = bj - jT
	jV = jS << (uint(aq) % 32)
	jW = jP - 2
	if jW != 0 {
		bi = bi - jT
		jO = jV
		bj = jU
		jP = jW
		goto cv
	}
	dn = jV
	do = jU + 8
z:
	*(*int32)(unsafe.Add(a, uint32(do-4))) = dn
	goto w
ct:
	jI = di - 4
	jJ = jG - 8
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = int32(int64(dj) | int64(int32(uint32(jK)>>(uint(dh)%32))))
	jL = jJ
	dl = jK << (uint(aq) % 32)
	dm = jI
	jM = l3 - 2
	goto cu
bZ:
	jY = l2
	jZ = jX
	j0 = dq
	j1 = r
	dr = dp
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = j0
	j2 = 1
	j3 = j1 - j2
	j4 = 4
	j5 = dr + j4
	ds = jY + j4
	j6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	j7 = jZ - j2
	if j7 != 0 {
		jY = ds
		jZ = j7
		j0 = j6
		j1 = j3
		dr = j5
		goto cw
	}
	j8 = ds
	dt = j6
	j9 = j3
	bk = j5
	goto b0
b2:
	kn = 0
	goto b3
b5:
	kC = kB + 65536
	goto b6
b8:
	kT = kS + 65536
	goto b9
ca:
	kY = kX
	goto cb
cd:
	dE = l0
	k4 = l0
	k5 = k3
	k6 = dD
	k7 = bu
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = 4
	dF = k4 + k8
	k9 = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = int32(int64(k6) + int64(k9<<(uint(ar)%32)))
	la = 1
	lb = k7 - la
	lc = dE + k8
	ld = int32(uint32(k9) >> (uint(n) % 32))
	le = k5 - la
	if le != 0 {
		dE = lc
		k4 = dF
		k5 = le
		k6 = ld
		k7 = lb
		goto cx
	}
	dG = lc
	lf = dF
	dH = ld
	lg = lb
	goto ce
cg:
	o = l1
	goto ch
ci:
	lu = 0
	goto cj
ck:
	t = lv
	goto cl
cm:
	as = 32 - t
	n8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dL = int32(uint32(n8) >> (uint(t) % 32))
	bv = A - 1
	if bv == 0 {
		dR = o
		dS = dL
		goto A
	}
	lw = bv & 3
	if lw != 0 {
		goto cy
	}
	dO = o
	lI = Y
	dP = dL
	lJ = bv
cz:
	if uint32(A-2) < 3 {
		dR = dO
		dS = dP
		goto A
	}
	Z = dO
	aa = lI + 16
	lK = dP
	lL = lJ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = 12
	lN = *(*int32)(unsafe.Add(a, uint32(aa-lM)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(lN<<(uint(as)%32)) + int64(lK))
	dQ = 4
	lO = 8
	lP = *(*int32)(unsafe.Add(a, uint32(aa-lO)))
	*(*int32)(unsafe.Add(a, uint32(Z+dQ))) = int32(int64(lP<<(uint(as)%32)) | int64(int32(uint32(lN)>>(uint(t)%32))))
	lQ = *(*int32)(unsafe.Add(a, uint32(aa-dQ)))
	*(*int32)(unsafe.Add(a, uint32(Z+lO))) = int32(int64(lQ<<(uint(as)%32)) | int64(int32(uint32(lP)>>(uint(t)%32))))
	lR = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z+lM))) = int32(int64(lR<<(uint(as)%32)) | int64(int32(uint32(lQ)>>(uint(t)%32))))
	lS = 16
	lT = Z + lS
	lU = int32(uint32(lR) >> (uint(t) % 32))
	lV = lL - dQ
	if lV != 0 {
		Z = lT
		aa = aa + lS
		lK = lU
		lL = lV
		goto cA
	}
	dR = lT
	dS = lU
A:
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	at = o
	F = A
	goto c
cy:
	dM = o
	lx = Y
	ly = lw
	lz = dL
	lA = bv
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lB = 4
	dN = lx + lB
	lC = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = int32(int64(lz) + int64(lC<<(uint(as)%32)))
	lD = 1
	lE = lA - lD
	lF = dM + lB
	lG = int32(uint32(lC) >> (uint(t) % 32))
	lH = ly - lD
	if lH != 0 {
		dM = lF
		lx = dN
		ly = lH
		lz = lG
		lA = lE
		goto cB
	}
	dO = lF
	lI = dN
	dP = lG
	lJ = lE
	goto cz
cn:
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	at = o
	F = A
	goto c
co:
	mb = bw
	dW = dT
	bx = o
	mc = Y
	goto cq
cr:
	md = mb
	me = dW
	by = 0
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = bx + by
	*(*int32)(unsafe.Add(a, uint32(B))) = me
	mf = 4
	C = by + mc
	n9 = *(*int32)(unsafe.Add(a, uint32(C+mf)))
	*(*int32)(unsafe.Add(a, uint32(B+mf))) = n9
	dX = 8
	oa = *(*int32)(unsafe.Add(a, uint32(C+dX)))
	*(*int32)(unsafe.Add(a, uint32(B+dX))) = oa
	mg = 12
	ob = *(*int32)(unsafe.Add(a, uint32(C+mg)))
	*(*int32)(unsafe.Add(a, uint32(B+mg))) = ob
	mh = 16
	oc = *(*int32)(unsafe.Add(a, uint32(C+mh)))
	*(*int32)(unsafe.Add(a, uint32(B+mh))) = oc
	mi = 20
	od = *(*int32)(unsafe.Add(a, uint32(C+mi)))
	*(*int32)(unsafe.Add(a, uint32(B+mi))) = od
	mj = 24
	oe = *(*int32)(unsafe.Add(a, uint32(C+mj)))
	*(*int32)(unsafe.Add(a, uint32(B+mj))) = oe
	mk = 28
	of = *(*int32)(unsafe.Add(a, uint32(C+mk)))
	*(*int32)(unsafe.Add(a, uint32(B+mk))) = of
	ml = 32
	mm = by + ml
	mn = *(*int32)(unsafe.Add(a, uint32(C+ml)))
	mo = md - dX
	if mo != 0 {
		md = mo
		me = mn
		by = mm
		goto cC
	}
	mp = mn
	mq = bx + mm
	goto cs
K:
	m.StepsLeft = b - 1
	oo = Fn14981(m, k+8, d8)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	bB = d7
	mW = oo
	goto M
I:
	if l1 == 0 {
		goto cD
	}
	ab = l1
	dZ = k
cE:
	if l3 == 0 {
		goto cF
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto cG
	}
	mr = r & 7
	if mr == 0 {
		goto cH
	}
	ms = l2
	d1 = ab
	mt = mr
	mu = r
	mv = d0
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = mv
	mw = 1
	mx = mu - mw
	my = 4
	mz = d1 + my
	d2 = ms + my
	mA = *(*int32)(unsafe.Add(a, uint32(d2)))
	mB = mt - mw
	if mB != 0 {
		ms = d2
		d1 = mz
		mt = mB
		mu = mx
		mv = mA
		goto cI
	}
	mC = d2
	bz = mz
	mD = mx
	d3 = mA
cJ:
	if uint32(l3-2) < 7 {
		d5 = bz
		d6 = d3
		goto B
	}
	bA = bE
	mE = mD
	mF = d3
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = bz + bA
	*(*int32)(unsafe.Add(a, uint32(D))) = mF
	mG = 4
	E = mC + bA
	og = *(*int32)(unsafe.Add(a, uint32(E+mG)))
	*(*int32)(unsafe.Add(a, uint32(D+mG))) = og
	d4 = 8
	oh = *(*int32)(unsafe.Add(a, uint32(E+d4)))
	*(*int32)(unsafe.Add(a, uint32(D+d4))) = oh
	mH = 12
	oi = *(*int32)(unsafe.Add(a, uint32(E+mH)))
	*(*int32)(unsafe.Add(a, uint32(D+mH))) = oi
	mI = 16
	oj = *(*int32)(unsafe.Add(a, uint32(E+mI)))
	*(*int32)(unsafe.Add(a, uint32(D+mI))) = oj
	mJ = 20
	ok = *(*int32)(unsafe.Add(a, uint32(E+mJ)))
	*(*int32)(unsafe.Add(a, uint32(D+mJ))) = ok
	mK = 24
	ol = *(*int32)(unsafe.Add(a, uint32(E+mK)))
	*(*int32)(unsafe.Add(a, uint32(D+mK))) = ol
	mL = 28
	om = *(*int32)(unsafe.Add(a, uint32(E+mL)))
	*(*int32)(unsafe.Add(a, uint32(D+mL))) = om
	mM = 32
	mN = bA + mM
	mO = *(*int32)(unsafe.Add(a, uint32(E+mM)))
	mP = mE - d4
	if mP != 0 {
		bA = mN
		mE = mP
		mF = mO
		goto cK
	}
	d5 = bz + mN
	d6 = mO
B:
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	d7 = ab
	mQ = dZ
	goto J
cD:
	dY = k - (l3<<2+15)&-16
	m.G0 = dY
	ab = dY
	dZ = dY
	goto cE
cF:
	mS = ab
	mT = 4
	mU = dZ
	goto L
cG:
	d5 = ab
	d6 = d0
	goto B
cH:
	mC = l2
	bz = ab
	mD = r
	d3 = d0
	goto cJ
}
func Fn15359(m *base.Module, l0 int32, l1 int32) {
	ac := m.StepsLeft
	a := m.M
	var bE, dj, o, e, f, g, h, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, u, G, v, H, I, J, K, L, ad int32
	var N, ae, O, af, ag, w, ah, ai, bj, bV, bW, aj, p, q, ak, n int32
	var r, al, d, am, P, an, ao, i, dk, bX, dl, j, b, dm, k, dn int32
	var l, do, bY, x, ap, aq, dp, dq, dr, ds, bZ, ar, as, dt, du, dv int32
	var dw, b0, at, au, dx, dy, dz, dA, b1, av, aw, ax, ay, az, aA, dB int32
	var dC, dD, dE, b2, aB, aC, dF, dG, dH, dI, b3, aD, aE, dJ, dK, dL int32
	var dM, b4, aF, aG, dN, dO, dP, dQ, b5, aH, dR, dS, dT, dU, b6, aI int32
	var dV, dW, dX, dY, b7, aJ, dZ, d0, d1, d2, b8, aK, d3, d4, d5, d6 int32
	var b9, aL, d7, d8, d9, ea, ca, aM, eb, ec, ed, ee, cb, aN, ef, eg int32
	var eh, ei, cc, aO, ej, ek, el, em, cd, aP, en, eo, ep, eq, ce, aQ int32
	var er, es, et, eu, cf, aR, ev, ew, ex, ey, cg, aS, ez, eA, eB, eC int32
	var ch, aT, eD, eE, eF, eG, ci, aU, eH, eI, eJ, eK, cj, aV, eL, eM int32
	var eN, eO, ck, aW, eP, eQ, eR, eS, cl, aX, eT, eU, eV, eW, cm, aY int32
	var eX, eY, eZ, e0, cn, aZ, e1, e2, e3, e4, co, a0, e5, e6, e7, e8 int32
	var cp, a1, e9, fa, fb, fc, cq, a2, fd, fe, ff, fg, cr, a3, fh, fi int32
	var fj, fk, cs, a4, fl, fm, fn, fo, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, s, c, a5, y, Q, cW, z, bk, bl, cX, bm int32
	var bn, bo, bp, A, bq, br, cY, a6, a7, bs, t, cZ, c0, a8, bt, a9 int32
	var c1, bu, c2, ba, c3, R, B, bb, bv, bc, bw, bx, c4, c5, by, bz int32
	var c6, bd, c7, bA, S, bB, c8, be, c9, da, db, dc, T, dd, de, C int32
	var bf, D, df, dg, bC, bg, dh, U, bD, V, W, X, bh, E, F, Y int32
	var Z, aa, ab, bi, di int32
	bE = 0
	dj = m.G0
	o = dj - 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = e + 3072
	g = e + 2048
	h = e + 1024
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = bP
	G = bR
	v = bQ
	H = bU
	I = bJ
	J = bI
	K = bK
	L = bL
	ad = bO
	N = bT
	ae = bF
	O = bS
	af = bG
	ag = bH
	w = bE
	ah = bM
	ai = bN
	bj = bE
	for {
		ac--
		if ac < 0 {
			ac = base.StepsOut(m, ac)
		}
		if uint32(bj) <= 7 {
			bV = l0 + w
			bW = *(*int32)(unsafe.Add(a, uint32(bV)))
			aj = G ^ I
			p = 16
			q = 16711680
			ak = u ^ L
			n = 8
			r = 65280
			al = ae ^ ai
			d = 255
			am = N ^ ag
			P = 24
			an = aj<<(uint(p)%32)&q | (ak<<(uint(n)%32)&r | al&d) | am<<(uint(P)%32)
			ao = bW + an
			i = 2
			dk = *(*int32)(unsafe.Add(a, uint32(e+ao&d<<(uint(i)%32))))
			bX = 4
			dl = *(*int32)(unsafe.Add(a, uint32(bV+bX)))
			j = 6
			b = 1020
			dm = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ao)>>(uint(j)%32))&b)))
			k = 14
			dn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ao)>>(uint(k)%32))&b)))
			l = 22
			do = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ao)>>(uint(l)%32))&b)))
			bY = dk ^ dl ^ dm ^ dn ^ do
			x = -16777216
			ap = am<<(uint(p)%32)&x | (aj<<(uint(n)%32)&q | (ak&r | int32(uint32(al)>>(uint(n)%32))&d))
			aq = bY + ap
			dp = *(*int32)(unsafe.Add(a, uint32(e+aq&d<<(uint(i)%32))))
			dq = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aq)>>(uint(j)%32))&b)))
			dr = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aq)>>(uint(k)%32))&b)))
			ds = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aq)>>(uint(l)%32))&b)))
			bZ = dp ^ dq ^ dr ^ ds ^ bW
			ar = am<<(uint(n)%32)&x | (aj&q | (int32(uint32(ak)>>(uint(n)%32))&r | int32(uint32(al)>>(uint(p)%32))&d))
			as = bZ + ar
			dt = *(*int32)(unsafe.Add(a, uint32(e+as&d<<(uint(i)%32))))
			du = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(as)>>(uint(j)%32))&b)))
			dv = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(as)>>(uint(k)%32))&b)))
			dw = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(as)>>(uint(l)%32))&b)))
			b0 = dt ^ du ^ dv ^ dw ^ bY
			at = am&x | (int32(uint32(aj)>>(uint(n)%32))&q | (int32(uint32(ak)>>(uint(p)%32))&r | int32(uint32(al)>>(uint(P)%32))))
			au = b0 + at
			dx = *(*int32)(unsafe.Add(a, uint32(e+au&d<<(uint(i)%32))))
			dy = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(au)>>(uint(j)%32))&b)))
			dz = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(au)>>(uint(k)%32))&b)))
			dA = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(au)>>(uint(l)%32))&b)))
			b1 = dx ^ dy ^ dz ^ dA ^ bZ
			av = J ^ O
			aw = v ^ K
			ax = ad ^ ah
			ay = H ^ af
			az = av<<(uint(p)%32)&q | (aw<<(uint(n)%32)&r | ax&d) | ay<<(uint(P)%32)
			aA = b1 + az
			dB = *(*int32)(unsafe.Add(a, uint32(e+aA&d<<(uint(i)%32))))
			dC = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aA)>>(uint(j)%32))&b)))
			dD = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aA)>>(uint(k)%32))&b)))
			dE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aA)>>(uint(l)%32))&b)))
			b2 = dB ^ dC ^ dD ^ dE ^ b0
			aB = ay<<(uint(p)%32)&x | (av<<(uint(n)%32)&q | (aw&r | int32(uint32(ax)>>(uint(n)%32))&d))
			aC = b2 + aB
			dF = *(*int32)(unsafe.Add(a, uint32(e+aC&d<<(uint(i)%32))))
			dG = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aC)>>(uint(j)%32))&b)))
			dH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aC)>>(uint(k)%32))&b)))
			dI = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aC)>>(uint(l)%32))&b)))
			b3 = dF ^ dG ^ dH ^ dI ^ b1
			aD = ay<<(uint(n)%32)&x | (av&q | (int32(uint32(aw)>>(uint(n)%32))&r | int32(uint32(ax)>>(uint(p)%32))&d))
			aE = b3 + aD
			dJ = *(*int32)(unsafe.Add(a, uint32(e+aE&d<<(uint(i)%32))))
			dK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aE)>>(uint(j)%32))&b)))
			dL = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aE)>>(uint(k)%32))&b)))
			dM = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aE)>>(uint(l)%32))&b)))
			b4 = dJ ^ dK ^ dL ^ dM ^ b2
			aF = ay&x | (int32(uint32(av)>>(uint(n)%32))&q | (int32(uint32(aw)>>(uint(p)%32))&r | int32(uint32(ax)>>(uint(P)%32))))
			aG = b4 + aF
			dN = *(*int32)(unsafe.Add(a, uint32(e+aG&d<<(uint(i)%32))))
			dO = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aG)>>(uint(j)%32))&b)))
			dP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aG)>>(uint(k)%32))&b)))
			dQ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aG)>>(uint(l)%32))&b)))
			b5 = dN ^ dO ^ dP ^ dQ ^ b3
			aH = b5 + an
			dR = *(*int32)(unsafe.Add(a, uint32(e+aH&d<<(uint(i)%32))))
			dS = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>(uint(j)%32))&b)))
			dT = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aH)>>(uint(k)%32))&b)))
			dU = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aH)>>(uint(l)%32))&b)))
			b6 = dR ^ dS ^ dT ^ dU ^ b4
			aI = b6 + ap
			dV = *(*int32)(unsafe.Add(a, uint32(e+aI&d<<(uint(i)%32))))
			dW = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aI)>>(uint(j)%32))&b)))
			dX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aI)>>(uint(k)%32))&b)))
			dY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aI)>>(uint(l)%32))&b)))
			b7 = dV ^ dW ^ dX ^ dY ^ b5
			aJ = b7 + ar
			dZ = *(*int32)(unsafe.Add(a, uint32(e+aJ&d<<(uint(i)%32))))
			d0 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b)))
			d1 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b)))
			d2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b)))
			b8 = dZ ^ d0 ^ d1 ^ d2 ^ b6
			aK = b8 + at
			d3 = *(*int32)(unsafe.Add(a, uint32(e+aK&d<<(uint(i)%32))))
			d4 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aK)>>(uint(j)%32))&b)))
			d5 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aK)>>(uint(k)%32))&b)))
			d6 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aK)>>(uint(l)%32))&b)))
			b9 = d3 ^ d4 ^ d5 ^ d6 ^ b7
			aL = b9 + az
			d7 = *(*int32)(unsafe.Add(a, uint32(e+aL&d<<(uint(i)%32))))
			d8 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aL)>>(uint(j)%32))&b)))
			d9 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aL)>>(uint(k)%32))&b)))
			ea = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aL)>>(uint(l)%32))&b)))
			ca = d7 ^ d8 ^ d9 ^ ea ^ b8
			aM = ca + aB
			eb = *(*int32)(unsafe.Add(a, uint32(e+aM&d<<(uint(i)%32))))
			ec = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aM)>>(uint(j)%32))&b)))
			ed = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aM)>>(uint(k)%32))&b)))
			ee = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aM)>>(uint(l)%32))&b)))
			cb = eb ^ ec ^ ed ^ ee ^ b9
			aN = cb + aD
			ef = *(*int32)(unsafe.Add(a, uint32(e+aN&d<<(uint(i)%32))))
			eg = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aN)>>(uint(j)%32))&b)))
			eh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aN)>>(uint(k)%32))&b)))
			ei = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aN)>>(uint(l)%32))&b)))
			cc = ef ^ eg ^ eh ^ ei ^ ca
			aO = cc + aF
			ej = *(*int32)(unsafe.Add(a, uint32(e+aO&d<<(uint(i)%32))))
			ek = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aO)>>(uint(j)%32))&b)))
			el = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aO)>>(uint(k)%32))&b)))
			em = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aO)>>(uint(l)%32))&b)))
			cd = ej ^ ek ^ el ^ em ^ cb
			aP = cd + an
			en = *(*int32)(unsafe.Add(a, uint32(e+aP&d<<(uint(i)%32))))
			eo = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aP)>>(uint(j)%32))&b)))
			ep = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aP)>>(uint(k)%32))&b)))
			eq = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aP)>>(uint(l)%32))&b)))
			ce = en ^ eo ^ ep ^ eq ^ cc
			aQ = ce + ap
			er = *(*int32)(unsafe.Add(a, uint32(e+aQ&d<<(uint(i)%32))))
			es = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b)))
			et = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b)))
			eu = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b)))
			cf = er ^ es ^ et ^ eu ^ cd
			aR = cf + ar
			ev = *(*int32)(unsafe.Add(a, uint32(e+aR&d<<(uint(i)%32))))
			ew = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aR)>>(uint(j)%32))&b)))
			ex = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aR)>>(uint(k)%32))&b)))
			ey = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aR)>>(uint(l)%32))&b)))
			cg = ev ^ ew ^ ex ^ ey ^ ce
			aS = cg + at
			ez = *(*int32)(unsafe.Add(a, uint32(e+aS&d<<(uint(i)%32))))
			eA = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aS)>>(uint(j)%32))&b)))
			eB = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aS)>>(uint(k)%32))&b)))
			eC = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aS)>>(uint(l)%32))&b)))
			ch = ez ^ eA ^ eB ^ eC ^ cf
			aT = ch + az
			eD = *(*int32)(unsafe.Add(a, uint32(e+aT&d<<(uint(i)%32))))
			eE = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aT)>>(uint(j)%32))&b)))
			eF = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aT)>>(uint(k)%32))&b)))
			eG = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aT)>>(uint(l)%32))&b)))
			ci = eD ^ eE ^ eF ^ eG ^ cg
			aU = ci + aB
			eH = *(*int32)(unsafe.Add(a, uint32(e+aU&d<<(uint(i)%32))))
			eI = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aU)>>(uint(j)%32))&b)))
			eJ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>(uint(k)%32))&b)))
			eK = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aU)>>(uint(l)%32))&b)))
			cj = eH ^ eI ^ eJ ^ eK ^ ch
			aV = cj + aD
			eL = *(*int32)(unsafe.Add(a, uint32(e+aV&d<<(uint(i)%32))))
			eM = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aV)>>(uint(j)%32))&b)))
			eN = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aV)>>(uint(k)%32))&b)))
			eO = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aV)>>(uint(l)%32))&b)))
			ck = eL ^ eM ^ eN ^ eO ^ ci
			aW = ck + aF
			eP = *(*int32)(unsafe.Add(a, uint32(e+aW&d<<(uint(i)%32))))
			eQ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aW)>>(uint(j)%32))&b)))
			eR = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aW)>>(uint(k)%32))&b)))
			eS = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aW)>>(uint(l)%32))&b)))
			cl = eP ^ eQ ^ eR ^ eS ^ cj
			aX = cl + aF
			eT = *(*int32)(unsafe.Add(a, uint32(e+aX&d<<(uint(i)%32))))
			eU = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aX)>>(uint(j)%32))&b)))
			eV = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aX)>>(uint(k)%32))&b)))
			eW = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aX)>>(uint(l)%32))&b)))
			cm = eT ^ eU ^ eV ^ eW ^ ck
			aY = cm + aD
			eX = *(*int32)(unsafe.Add(a, uint32(e+aY&d<<(uint(i)%32))))
			eY = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aY)>>(uint(j)%32))&b)))
			eZ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aY)>>(uint(k)%32))&b)))
			e0 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aY)>>(uint(l)%32))&b)))
			cn = eX ^ eY ^ eZ ^ e0 ^ cl
			aZ = cn + aB
			e1 = *(*int32)(unsafe.Add(a, uint32(e+aZ&d<<(uint(i)%32))))
			e2 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aZ)>>(uint(j)%32))&b)))
			e3 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aZ)>>(uint(k)%32))&b)))
			e4 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aZ)>>(uint(l)%32))&b)))
			co = e1 ^ e2 ^ e3 ^ e4 ^ cm
			a0 = co + az
			e5 = *(*int32)(unsafe.Add(a, uint32(e+a0&d<<(uint(i)%32))))
			e6 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a0)>>(uint(j)%32))&b)))
			e7 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a0)>>(uint(k)%32))&b)))
			e8 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a0)>>(uint(l)%32))&b)))
			cp = e5 ^ e6 ^ e7 ^ e8 ^ cn
			a1 = cp + at
			e9 = *(*int32)(unsafe.Add(a, uint32(e+a1&d<<(uint(i)%32))))
			fa = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a1)>>(uint(j)%32))&b)))
			fb = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a1)>>(uint(k)%32))&b)))
			fc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a1)>>(uint(l)%32))&b)))
			cq = e9 ^ fa ^ fb ^ fc ^ co
			a2 = cq + ar
			fd = *(*int32)(unsafe.Add(a, uint32(e+a2&d<<(uint(i)%32))))
			fe = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a2)>>(uint(j)%32))&b)))
			ff = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a2)>>(uint(k)%32))&b)))
			fg = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a2)>>(uint(l)%32))&b)))
			cr = fd ^ fe ^ ff ^ fg ^ cp
			a3 = cr + ap
			fh = *(*int32)(unsafe.Add(a, uint32(e+a3&d<<(uint(i)%32))))
			fi = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a3)>>(uint(j)%32))&b)))
			fj = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a3)>>(uint(k)%32))&b)))
			fk = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a3)>>(uint(l)%32))&b)))
			cs = fh ^ fi ^ fj ^ fk ^ cq
			a4 = cs + an
			fl = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a4)>>(uint(l)%32))&b)))
			fm = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a4)>>(uint(k)%32))&b)))
			fn = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a4)>>(uint(j)%32))&b)))
			fo = *(*int32)(unsafe.Add(a, uint32(e+a4&d<<(uint(i)%32))))
			ct = o + w
			*(*int32)(unsafe.Add(a, uint32(ct))) = cs
			*(*int32)(unsafe.Add(a, uint32(ct+bX))) = fl ^ (fm ^ (fo ^ fn)) ^ cr
			if w != P {
				cu = v ^ ad
				cv = u ^ ae
				if w != 8 {
					cy = G
					cz = N
					cA = O
					cB = cu
					cC = v
					cD = u
					cE = H
					cF = cv
				} else {
					cw = -16711936
					cx = 16711935
					cy = G ^ cx
					cz = N ^ 16776960
					cA = O ^ cx
					cB = cu ^ -16711681
					cC = v ^ cw
					cD = u ^ cw
					cE = H ^ -16776961
					cF = cv ^ 255
				}
				cG = cy
				cH = cz
				cI = cA
				cJ = cB
				cK = L ^ ai
				cL = K ^ ah
				cM = af
				cN = ag
				cO = cC
				cP = cF
				cQ = cD
				cR = cE
				cS = J ^ K
				cT = I ^ L
				cU = J
				cV = I
			} else {
				cG = u
				cH = G
				cI = v
				cJ = H
				cK = I
				cL = J
				cM = K
				cN = L
				cO = ad
				cP = N
				cQ = ae
				cR = O
				cS = af
				cT = ag
				cU = ah
				cV = ai
			}
			u = cG
			G = cH
			v = cI
			H = cJ
			I = cK
			J = cL
			K = cM
			L = cN
			ad = cO
			N = cP
			ae = cQ
			O = cR
			af = cS
			ag = cT
			w = w + 8
			ah = cU
			ai = cV
			bj = bj + 2
			continue
		}
		break
		break
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+28))
	c = 16
	a5 = int32(uint32(s) >> (uint(c) % 32))
	y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = int32(uint32(Q) >> (uint(c) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = z << (uint(c) % 32)
	bl = cW | bk
	cX = y ^ (bl ^ bL)
	bm = int32(uint32(z) >> (uint(c) % 32))
	bn = (a5^(cX^bm^z^Q))<<(uint(c)%32) ^ bO
	bo = s ^ bM
	bp = bn ^ int32(uint32(bo)>>(uint(c)%32))
	A = 65535
	bq = y ^ bN
	br = int32(uint32(bq)>>(uint(c)%32)) ^ bF
	cY = bo << (uint(c) % 32)
	a6 = br ^ cY
	a7 = int32(uint32(a6) >> (uint(c) % 32))
	bs = br << (uint(c) % 32)
	t = -65536
	cZ = a6 & t
	c0 = a7 | bs ^ cZ
	a8 = int32(uint32(y) >> (uint(c) % 32))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = bt << (uint(c) % 32)
	c1 = Q << (uint(c) % 32)
	bu = Q & A
	c2 = a9 ^ (c1 ^ (bu ^ (bK ^ z&A ^ bl ^ y)))
	ba = int32(uint32(bt) >> (uint(c) % 32))
	c3 = (a8^(c2^ba)^a5^s)<<(uint(c)%32) ^ bP
	R = y << (uint(c) % 32)
	B = c3 ^ int32(uint32(R^(a9^cX)^s)>>(uint(c)%32))
	bb = int32(uint32(c3) >> (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = bv << (uint(c) % 32)
	bw = z & t
	bx = int32(uint32(bv) >> (uint(c) % 32))
	c4 = bc ^ (bw ^ (s&t ^ bI ^ bk ^ bm) ^ bu ^ bt ^ ba) ^ bx
	c5 = a5 ^ a8
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = int32(uint32(by) >> (uint(c) % 32))
	c6 = (c4^(c5^bz))<<(uint(c)%32) ^ bR
	bd = int32(uint32(c6) >> (uint(c) % 32))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bA = c7 << (uint(c) % 32)
	S = s << (uint(c) % 32)
	bB = by << (uint(c) % 32)
	c8 = int32(uint32(bA^(S^(R^(c4^bB))))>>(uint(c)%32)) ^ bS
	be = c8 << (uint(c) % 32)
	c9 = int32(uint32(c7) >> (uint(c) % 32))
	da = c9 ^ (bG ^ (bw | s&A) ^ a8 ^ bk ^ bu ^ c1 ^ ba ^ bc ^ by ^ bz ^ bA)
	db = (da^a5)<<(uint(c)%32) ^ bT
	dc = y ^ bH ^ z ^ cW ^ a9 ^ bv ^ bx
	T = db ^ int32(uint32(R^(dc^bB^bA)^S)>>(uint(c)%32))
	dd = bl ^ Q&t ^ bJ ^ bw ^ bm ^ a9 ^ ba
	de = (dd^(s^c5^bx))<<(uint(c)%32) ^ bQ
	C = de ^ int32(uint32(R^(bc^c2)^S)>>(uint(c)%32))
	bf = C << (uint(c) % 32)
	D = T << (uint(c) % 32)
	df = (dc ^ bz ^ c9 ^ a8) << (uint(c) % 32)
	dg = S ^ da
	bC = bq&t ^ bq<<(uint(c)%32) | int32(uint32(dg)>>(uint(c)%32)) ^ bU
	bg = df ^ (cY ^ (dg^bo)&t) ^ bC
	dh = bg & t
	U = int32(uint32(bg) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp&A ^ c0 ^ B ^ bb ^ bd ^ be ^ T ^ bf ^ D ^ dh ^ U
	bD = bC & A
	V = B << (uint(c) % 32)
	W = c6 ^ int32(uint32(R^(dd^bc)^S^bB)>>(uint(c)%32))
	X = int32(uint32(bn) >> (uint(c) % 32))
	bh = bn & t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD ^ (V ^ (W ^ (X ^ (bh ^ c0) ^ bb ^ B ^ bd) ^ be) ^ bf ^ D) ^ U
	E = bC << (uint(c) % 32)
	F = int32(uint32(db) >> (uint(c) % 32))
	Y = df ^ c8
	Z = int32(uint32(Y) >> (uint(c) % 32))
	aa = W << (uint(c) % 32)
	ab = int32(uint32(de) >> (uint(c) % 32))
	bi = bp << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E ^ (F ^ (Z ^ (aa ^ (ab ^ (bi ^ (X ^ (br&A | bs) ^ bh) ^ V) ^ C)) ^ T) ^ bD) ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi | a7 ^ bp ^ bb ^ B ^ Y ^ ab ^ C ^ aa ^ Z ^ F ^ bf ^ D ^ E
	di = bs ^ cZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = X ^ (di | a7) ^ bh ^ Y ^ V ^ ab ^ aa ^ Z ^ F ^ E ^ bD ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6 ^ a7 ^ X ^ bi ^ W ^ Y ^ V ^ ab ^ C ^ aa ^ Z ^ F ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B ^ a6 ^ bb ^ W ^ bd ^ be ^ Y ^ C ^ Z ^ F ^ T ^ bf ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi ^ di | X ^ bh ^ B ^ bd ^ W ^ be ^ V ^ ab ^ C ^ aa ^ F ^ T ^ D ^ E ^ U ^ dh
	m.StepsLeft = ac
	return
}
func Fn15911(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bK, hv, dV, c, hw, dW, dX, e, d, bL, bM, cv, hx, dY, K, dZ int32
	var d0, d1, hy, d2, hz, hA, d3, aI, P, cw, cx, hB, aJ, d4, hC, bN int32
	var g, aK, br, bO, d5, d6, aL, d7, hD, d8, hE, hF, d9, bP, Q, ai int32
	var hG, ea, eb, cy, ec, ed, cz, cA, cB, hH, ee, ef, eg, hI, t, aj int32
	var cC, eh, bQ, E, cD, hJ, ei, L, ej, ek, el, hK, em, hL, hM, en int32
	var aM, R, cE, hN, aN, eo, hO, bR, h, aO, bs, bS, ep, eq, aP, er int32
	var hP, es, hQ, hR, et, bT, S, ak, hS, eu, ev, cF, ew, ex, cG, cH int32
	var cI, hT, ey, ez, eA, hU, u, al, cJ, eB, bU, T, cK, eC, eD, eE int32
	var eF, eG, bt, bV, bW, bX, cL, hV, eH, U, hW, eI, hX, hY, eJ, aQ int32
	var cM, eK, am, eL, cN, cO, hZ, aR, eM, h0, bY, i, aS, bu, bZ, eN int32
	var eO, aT, eP, h1, eQ, h2, h3, eR, b0, V, an, h4, eS, eT, cP, eU int32
	var eV, cQ, cR, cS, h5, eW, eX, eY, h6, v, F, cT, eZ, cU, e0, cV int32
	var j, cW, h7, e1, W, h8, e2, h9, ia, e3, aU, cX, e4, ao, e5, cY int32
	var ib, aV, e6, ic, b1, k, aW, bv, b2, e7, e8, aX, e9, id, fa, ie int32
	var ig, fb, b3, X, ap, ih, fc, fd, cZ, fe, ff, c0, c1, c2, ii, fg int32
	var fh, fi, ij, w, G, c3, fj, c4, fk, c5, x, c6, fl, fm, fn, fo int32
	var fp, b4, b5, b6, c7, ik, fq, aq, il, im, fr, bw, aY, c8, c9, in int32
	var aZ, fs, io, b7, l, a0, bx, b8, ft, fu, a1, fv, ip, fw, iq, ir int32
	var fx, b9, Y, ar, is, fy, fz, da, fA, fB, db, dc, dd, it, fC, fD int32
	var fE, iu, y, Z, as, fF, fG, fH, a2, H, de, iv, fI, at, iw, ix int32
	var fJ, by, a3, df, iy, a4, fK, iz, ca, n, a5, bz, cb, fL, fM, a6 int32
	var fN, iA, fO, iB, iC, fP, cc, aa, au, iD, fQ, fR, dg, fS, fT, dh int32
	var di, dj, iE, fU, fV, fW, iF, z, ab, av, fX, fY, fZ, a7, ac, dk int32
	var f0, dl, dm, f1, f2, f3, f4, a8, iG, dn, do, dp, f5, cd, ce, dq int32
	var iH, f6, aw, iI, iJ, f7, bA, a9, dr, ds, iK, ba, f8, iL, cf, o int32
	var bb, bB, cg, f9, ga, bc, gb, iM, gc, iN, iO, gd, ch, ad, ax, iP int32
	var ge, gf, dt, gg, gh, du, dv, dw, iQ, gi, gj, gk, iR, A, ay, N int32
	var gl, gm, gn, gp, gq, dx, s, dy, iS, gr, az, iT, iU, gs, bC, bd int32
	var dz, iV, be, gt, iW, ci, p, bf, bD, cj, gu, gv, bg, gw, iX, gx int32
	var iY, iZ, gy, ck, ae, aA, i0, gz, gA, dA, gB, gC, dB, dC, dD, i1 int32
	var gD, gE, gF, i2, B, aB, O, gG, gH, gI, gJ, gK, dE, I, dF, gL int32
	var bE, bF, gM, gN, gO, gP, gQ, gR, cl, cm, cn, dG, i3, gS, aC, i4 int32
	var i5, gT, bG, bh, dH, dI, i6, bi, gU, i7, co, q, bj, bH, cp, gV int32
	var gW, bk, gX, i8, gY, i9, ja, gZ, cq, af, aD, jb, g0, g1, dJ, g2 int32
	var g3, dK, dL, dM, jc, g4, g5, g6, jd, C, bl, aE, g7, g8, dN, J int32
	var dO, je, g9, aF, jf, jg, ha, bI, bm, dP, jh, bn, hb, ji, cr, r int32
	var bo, bJ, cs, hc, hd, bp, he, jj, hf, jk, jl, hg, ct, ag, aG, jm int32
	var hh, hi, dQ, hj, hk, dR, dS, dT, jn, hl, hm, hn, jo, D, bq, aH int32
	var ho, hp, dU, ah, cu, hq, hr, hs, ht, hu, f int32
	_ = iG
	bK = 0
	hv = m.G0
	dV = 16
	c = hv - dV
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	dW = l2 & 2
	dX = l2 & 65535
	e = int32(uint32(l2) >> (uint(dV) % 32))
	d = l0 + hw<<1
	bL = bK
	bM = bK
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM != 0 {
		E = bM
		goto z
	}
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cv == hx {
		goto a2
	}
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cv + dY
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l3+cv<<(uint(dY)%32)))))
	if uint32(K) <= 383 {
		goto a3
	}
	d2 = base.B2i32(K&65472 != 8192)
	if d2 == 0 {
		goto a4
	}
	if d2 == 0 {
		goto a5
	}
	if K == 65534 {
		P = 3
		goto O
	}
	if K == 65535 {
		goto a6
	}
	d3 = 1
a7:
	aI = d3
H:
	if uint32(aI) < 4096 {
		P = aI
		goto O
	}
	E = aI & 64512
z:
	if bL != 0 {
		T = bL
		goto A
	}
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cD == hJ {
		goto a9
	}
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + ei
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l5+cD<<(uint(ei)%32)))))
	if uint32(L) <= 383 {
		goto ba
	}
	em = base.B2i32(L&65472 != 8192)
	if em == 0 {
		goto bb
	}
	if em == 0 {
		goto bc
	}
	if L == 65534 {
		R = 3
		goto P
	}
	if L == 65535 {
		goto bd
	}
	en = 1
be:
	aM = en
I:
	if uint32(aM) < 4096 {
		R = aM
		goto P
	}
	T = aM & 64512
A:
	if T == E {
		goto bf
	}
	eC = 65535
	eD = E & eC
	eE = T & eC
	if eD != eE {
		goto bg
	}
	if E == 2 {
		goto Q
	}
	eG = 16
	bL = int32(uint32(T) >> (uint(eG) % 32))
	bM = int32(uint32(E) >> (uint(eG) % 32))
	goto N
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
bh:
	bt = l2 & 61440
	if bt == 0 {
		goto J
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	bW = bV
	bX = bV
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW != 0 {
		j = bW
		goto l
	}
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cL == hV {
		goto bi
	}
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cL + eH
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l3+cL<<(uint(eH)%32)))))
	if uint32(U) <= 383 {
		goto bj
	}
	eI = base.B2i32(U&65472 != 8192)
	if eI == 0 {
		goto bk
	}
	if eI == 0 {
		goto bl
	}
	if U == 65534 {
		am = 3
		goto T
	}
	if U == 65535 {
		goto bm
	}
	eJ = 1
bn:
	aQ = eJ
K:
	if uint32(aQ) < 4096 {
		am = aQ
		goto T
	}
	cM = aQ & 992
	if uint32(cM) < 384 {
		goto bo
	}
	eK = cM<<16 + 2097344
bp:
	j = eK
l:
	if bX != 0 {
		x = bX
		goto m
	}
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW == h7 {
		goto bq
	}
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + e1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l5+cW<<(uint(e1)%32)))))
	if uint32(W) <= 383 {
		goto br
	}
	e2 = base.B2i32(W&65472 != 8192)
	if e2 == 0 {
		goto bs
	}
	if e2 == 0 {
		goto bt
	}
	if W == 65534 {
		ao = 3
		goto V
	}
	if W == 65535 {
		goto bu
	}
	e3 = 1
bv:
	aU = e3
L:
	if uint32(aU) < 4096 {
		ao = aU
		goto V
	}
	cX = aU & 992
	if uint32(cX) < 384 {
		goto bw
	}
	e4 = cX<<16 + 2097344
bx:
	x = e4
m:
	if j == x {
		goto by
	}
	fl = 65535
	fm = j & fl
	fn = x & fl
	if fm != fn {
		goto bz
	}
	if j == 2 {
		goto J
	}
	fo = 16
	bW = int32(uint32(j) >> (uint(fo) % 32))
	bX = int32(uint32(x) >> (uint(fo) % 32))
	goto R
bA:
	E = bQ
	goto z
a2:
	E = 2
	goto z
O:
	if uint32(e) < uint32(P) {
		goto bB
	}
	cw = c + 4
	cx = c + 12
	if uint32(P-3072) < 4294965248 {
		t = P
		goto b
	}
	if 2048 <= uint32(P) {
		goto bC
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	d4 = 0
	if K|base.B2i32(d4 <= aJ) == d4 {
		goto bD
	}
	bN = P&1023 + 448
	g = *(*int32)(unsafe.Add(a, uint32(cw)))
	if g == aJ {
		cz = bN
		goto W
	}
	aK = g + 1
	if l3 != 0 {
		goto bE
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(0+g))))
	d5 = base.I32_extend8_s(bO)
	if 0 <= d5 {
		bP = bO
		goto X
	}
	if base.B2i32(aK == aJ)|base.B2i32(uint32((d5+58)&255) < 252) != 0 {
		goto Y
	}
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	if -65 < d6 {
		goto Y
	}
	Q = d6&255 + bO<<6 - 12416
	ai = g + 2
p:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(d+bN<<1))))
	ea = bN
	eb = hG
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(uint32(eb)>>9) + ea
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(d+cy<<1))))
	ed = ec & 511
	if ed < Q {
		ea = cy
		eb = ec
		goto bF
	}
	if Q != ed {
		cz = bN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ai
	cz = cy
W:
	cA = 1
	cB = d + cz<<(uint(cA)%32)
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	ee = int32(uint32(hH) >> 9)
	if ee == cA {
		t = cA
		goto b
	}
	ef = 2
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(cB+ef))))
	if ee == ef {
		t = eg
		goto b
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(cB+4))))
	t = hI<<16 | eg
b:
	aj = t
Z:
	if aj == 1 {
		goto bG
	}
	cC = aj & 65535
	if 4096 <= uint32(cC) {
		bQ = aj & -67044352
		goto aa
	}
	if uint32(e) < uint32(cC) {
		bQ = aj & -458760
		goto aa
	}
	if uint32(cC) <= 3071 {
		goto bH
	}
	eh = 0
bI:
	bQ = eh
aa:
	if bQ == 0 {
		goto a1
	}
	goto bA
a3:
	dZ = K << 1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+dZ))))
	if d0 != 0 {
		E = d0
		goto z
	}
	d1 = 0
	if base.B2i32(dW == d1)|base.B2i32(uint32((K-58)&65535) <= 65525) != d1 {
		hy = int32(*(*uint16)(unsafe.Add(a, uint32(d+dZ))))
		aI = hy
		goto H
	}
	f = -2
	goto a
a4:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(d+K<<1-15616))))
	aI = hz
	goto H
a5:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(d+K<<1-15616))))
	aI = hA
	goto H
a6:
	d3 = 64680
	goto a7
bB:
	E = P & 4088
	goto z
bC:
	hB = *(*int32)(unsafe.Add(a, uint32(d+P&1023<<1+896)))
	aj = hB
	goto Z
bD:
	hC = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = hC - 1
	aj = 2
	goto Z
X:
	if bP != 0 {
		goto bJ
	}
	if 0 <= aJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = g
	Q = -1
	ai = aK
	goto p
bE:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(l3+g<<1))))
	if uint32(br) < 384 {
		bP = br
		goto X
	}
	if br&65472 == 8192 {
		goto bL
	}
	if 65533 < uint32(br) {
		Q = -1
		ai = aK
		goto p
	}
	t = 1
	goto b
bL:
	Q = br - 7808
	ai = aK
	goto p
Y:
	aL = 1
	if base.B2i32(aJ <= g+2)&base.B2i32(0 <= aJ) != 0 {
		t = aL
		goto b
	}
	d7 = bO - 226
	if d7 != 0 {
		goto bM
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if hD != 128 {
		t = aL
		goto b
	}
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -65 < d8 {
		t = aL
		goto b
	}
	d9 = d8&255 | 256
bN:
	Q = d9
	ai = g + 3
	goto p
bO:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if hE != 191 {
		t = aL
		goto b
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if hF&254 != 190 {
		t = aL
		goto b
	}
	d9 = -1
	goto bN
bM:
	if d7 == 13 {
		goto bO
	}
	t = aL
	goto b
bJ:
	Q = bP
	ai = aK
	goto p
bK:
	Q = bP
	ai = aK
	goto p
bG:
	f = -2
	goto a
bH:
	eh = aj
	goto bI
bP:
	T = bU
	goto A
a9:
	T = 2
	goto A
P:
	if uint32(e) < uint32(R) {
		goto bQ
	}
	cE = c + 8
	if uint32(R-3072) < 4294965248 {
		u = R
		goto c
	}
	if 2048 <= uint32(R) {
		goto bR
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cE)))
	eo = 0
	if L|base.B2i32(eo <= aN) == eo {
		goto bS
	}
	bR = R&1023 + 448
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == aN {
		cG = bR
		goto ab
	}
	aO = h + 1
	if l5 != 0 {
		goto bT
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(0+h))))
	ep = base.I32_extend8_s(bS)
	if 0 <= ep {
		bT = bS
		goto ac
	}
	if base.B2i32(aO == aN)|base.B2i32(uint32((ep+58)&255) < 252) != 0 {
		goto ad
	}
	eq = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	if -65 < eq {
		goto ad
	}
	S = eq&255 + bS<<6 - 12416
	ak = h + 2
q:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(d+bR<<1))))
	eu = bR
	ev = hS
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(uint32(ev)>>9) + eu
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(d+cF<<1))))
	ex = ew & 511
	if ex < S {
		eu = cF
		ev = ew
		goto bU
	}
	if S != ex {
		cG = bR
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	cG = cF
ab:
	cH = 1
	cI = d + cG<<(uint(cH)%32)
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	ey = int32(uint32(hT) >> 9)
	if ey == cH {
		u = cH
		goto c
	}
	ez = 2
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(cI+ez))))
	if ey == ez {
		u = eA
		goto c
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(cI+4))))
	u = hU<<16 | eA
c:
	al = u
ae:
	if al == 1 {
		goto bV
	}
	cJ = al & 65535
	if 4096 <= uint32(cJ) {
		bU = al & -67044352
		goto af
	}
	if uint32(e) < uint32(cJ) {
		bU = al & -458760
		goto af
	}
	if uint32(cJ) <= 3071 {
		goto bW
	}
	eB = 0
bX:
	bU = eB
af:
	if bU == 0 {
		goto a8
	}
	goto bP
ba:
	ej = L << 1
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ej))))
	if ek != 0 {
		T = ek
		goto A
	}
	el = 0
	if base.B2i32(dW == el)|base.B2i32(uint32((L-58)&65535) <= 65525) != el {
		hK = int32(*(*uint16)(unsafe.Add(a, uint32(d+ej))))
		aM = hK
		goto I
	}
	f = -2
	goto a
bb:
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(d+L<<1-15616))))
	aM = hL
	goto I
bc:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(d+L<<1-15616))))
	aM = hM
	goto I
bd:
	en = 64680
	goto be
bQ:
	T = R & 4088
	goto A
bR:
	hN = *(*int32)(unsafe.Add(a, uint32(d+R&1023<<1+896)))
	al = hN
	goto ae
bS:
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = hO - 1
	al = 2
	goto ae
ac:
	if bT != 0 {
		goto bY
	}
	if 0 <= aN {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = h
	S = -1
	ak = aO
	goto q
bT:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l5+h<<1))))
	if uint32(bs) < 384 {
		bT = bs
		goto ac
	}
	if bs&65472 == 8192 {
		goto b0
	}
	if 65533 < uint32(bs) {
		S = -1
		ak = aO
		goto q
	}
	u = 1
	goto c
b0:
	S = bs - 7808
	ak = aO
	goto q
ad:
	aP = 1
	if base.B2i32(aN <= h+2)&base.B2i32(0 <= aN) != 0 {
		u = aP
		goto c
	}
	er = bS - 226
	if er != 0 {
		goto b1
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if hP != 128 {
		u = aP
		goto c
	}
	es = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	if -65 < es {
		u = aP
		goto c
	}
	et = es&255 | 256
b2:
	S = et
	ak = h + 3
	goto q
b3:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if hQ != 191 {
		u = aP
		goto c
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if hR&254 != 190 {
		u = aP
		goto c
	}
	et = -1
	goto b2
b1:
	if er == 13 {
		goto b3
	}
	u = aP
	goto c
bY:
	S = bT
	ak = aO
	goto q
bZ:
	S = bT
	ak = aO
	goto q
bV:
	f = -2
	goto a
bW:
	eB = al
	goto bX
Q:
	goto bh
bf:
	cK = 0
	if base.B2i32(E == 2) == cK {
		bL = cK
		bM = cK
		goto N
	}
	goto Q
bg:
	if uint32(eD) < uint32(eE) {
		goto b4
	}
	eF = 1
b5:
	f = eF
	goto a
b4:
	eF = -1
	goto b5
J:
	if l2&1024 == 0 {
		goto M
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	b5 = b4
	b6 = b4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 != 0 {
		H = b5
		goto B
	}
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c7 == ik {
		goto b7
	}
	fq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c7 + fq
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l3+c7<<(uint(fq)%32)))))
	if uint32(aq) <= 383 {
		goto b8
	}
	if aq&65472 == 8192 {
		goto b9
	}
	if aq == 65534 {
		aY = 3
		goto ca
	}
	if aq == 65535 {
		goto cb
	}
	fr = 1
cc:
	bw = fr
ah:
	if 3071 < uint32(bw) {
		as = bw
		goto cd
	}
	aY = bw
ca:
	c8 = c + 4
	c9 = c + 12
	if uint32(aY-3072) < 4294965248 {
		y = aY
		goto d
	}
	if 2048 <= uint32(aY) {
		goto ce
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c9)))
	fs = 0
	if aq|base.B2i32(fs <= aZ) == fs {
		goto cf
	}
	b7 = aY&1023 + 448
	l = *(*int32)(unsafe.Add(a, uint32(c8)))
	if l == aZ {
		db = b7
		goto ai
	}
	a0 = l + 1
	if l3 != 0 {
		goto cg
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(0+l))))
	ft = base.I32_extend8_s(b8)
	if 0 <= ft {
		b9 = b8
		goto aj
	}
	if base.B2i32(a0 == aZ)|base.B2i32(uint32((ft+58)&255) < 252) != 0 {
		goto ak
	}
	fu = int32(*(*int8)(unsafe.Add(a, uint32(l+1))))
	if -65 < fu {
		goto ak
	}
	Y = fu&255 + b8<<6 - 12416
	ar = l + 2
r:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(d+b7<<1))))
	fy = b7
	fz = is
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(uint32(fz)>>9) + fy
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(d+da<<1))))
	fB = fA & 511
	if fB < Y {
		fy = da
		fz = fA
		goto ch
	}
	if Y != fB {
		db = b7
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = ar
	db = da
ai:
	dc = 1
	dd = d + db<<(uint(dc)%32)
	it = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	fC = int32(uint32(it) >> 9)
	if fC == dc {
		y = dc
		goto d
	}
	fD = 2
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(dd+fD))))
	if fC == fD {
		y = fE
		goto d
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(dd+4))))
	y = iu<<16 | fE
d:
	Z = y
al:
	if 65535 < uint32(Z) {
		goto ci
	}
	as = Z
cd:
	if 4096 <= uint32(as) {
		goto cj
	}
	if uint32(as) <= uint32(e) {
		goto ck
	}
	H = 8
B:
	if b6 != 0 {
		ac = b6
		goto C
	}
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if de == iv {
		goto cm
	}
	fI = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = de + fI
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l5+de<<(uint(fI)%32)))))
	if uint32(at) <= 383 {
		goto cn
	}
	if at&65472 == 8192 {
		goto co
	}
	if at == 65534 {
		a3 = 3
		goto cp
	}
	if at == 65535 {
		goto cq
	}
	fJ = 1
cr:
	by = fJ
am:
	if 3071 < uint32(by) {
		av = by
		goto cs
	}
	a3 = by
cp:
	df = c + 8
	if uint32(a3-3072) < 4294965248 {
		z = a3
		goto e
	}
	if 2048 <= uint32(a3) {
		goto ct
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(df)))
	fK = 0
	if at|base.B2i32(fK <= a4) == fK {
		goto cu
	}
	ca = a3&1023 + 448
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == a4 {
		dh = ca
		goto an
	}
	a5 = n + 1
	if l5 != 0 {
		goto cv
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(0+n))))
	fL = base.I32_extend8_s(cb)
	if 0 <= fL {
		cc = cb
		goto ao
	}
	if base.B2i32(a5 == a4)|base.B2i32(uint32((fL+58)&255) < 252) != 0 {
		goto ap
	}
	fM = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	if -65 < fM {
		goto ap
	}
	aa = fM&255 + cb<<6 - 12416
	au = n + 2
s:
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(d+ca<<1))))
	fQ = ca
	fR = iD
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(uint32(fR)>>9) + fQ
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(d+dg<<1))))
	fT = fS & 511
	if fT < aa {
		fQ = dg
		fR = fS
		goto cw
	}
	if aa != fT {
		dh = ca
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	dh = dg
an:
	di = 1
	dj = d + dh<<(uint(di)%32)
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	fU = int32(uint32(iE) >> 9)
	if fU == di {
		z = di
		goto e
	}
	fV = 2
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(dj+fV))))
	if fU == fV {
		z = fW
		goto e
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(dj+4))))
	z = iF<<16 | fW
e:
	ab = z
aq:
	if 65535 < uint32(ab) {
		goto cx
	}
	av = ab
cs:
	if 4096 <= uint32(av) {
		goto cy
	}
	if uint32(av) <= uint32(e) {
		goto cz
	}
	ac = 8
C:
	if H == ac {
		goto cA
	}
	f0 = 65535
	dl = H & f0
	dm = ac & f0
	if dl != dm {
		goto cB
	}
	if H == 2 {
		goto M
	}
	f3 = 16
	b5 = int32(uint32(H) >> (uint(f3) % 32))
	b6 = int32(uint32(ac) >> (uint(f3) % 32))
	goto ag
cC:
	if uint32(fm) < uint32(fn) {
		goto cD
	}
	fp = 1
cE:
	f = fp
	goto a
cF:
	j = F&65012704 + 2097184
	goto l
bi:
	j = 2
	goto l
T:
	eL = 192
	if uint32(e) < uint32(am) {
		j = eL
		goto l
	}
	cN = c + 4
	cO = c + 12
	if uint32(am-3072) < 4294965248 {
		v = am
		goto f
	}
	if 2048 <= uint32(am) {
		goto cG
	}
	aR = *(*int32)(unsafe.Add(a, uint32(cO)))
	eM = 0
	if U|base.B2i32(eM <= aR) == eM {
		goto cH
	}
	bY = am&1023 + 448
	i = *(*int32)(unsafe.Add(a, uint32(cN)))
	if i == aR {
		cQ = bY
		goto ar
	}
	aS = i + 1
	if l3 != 0 {
		goto cI
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(0+i))))
	eN = base.I32_extend8_s(bZ)
	if 0 <= eN {
		b0 = bZ
		goto as
	}
	if base.B2i32(aS == aR)|base.B2i32(uint32((eN+58)&255) < 252) != 0 {
		goto at
	}
	eO = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	if -65 < eO {
		goto at
	}
	V = eO&255 + bZ<<6 - 12416
	an = i + 2
t:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bY<<1))))
	eS = bY
	eT = h4
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(uint32(eT)>>9) + eS
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(d+cP<<1))))
	eV = eU & 511
	if eV < V {
		eS = cP
		eT = eU
		goto cJ
	}
	if V != eV {
		cQ = bY
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = an
	cQ = cP
ar:
	cR = 1
	cS = d + cQ<<(uint(cR)%32)
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	eW = int32(uint32(h5) >> 9)
	if eW == cR {
		v = cR
		goto f
	}
	eX = 2
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(cS+eX))))
	if eW == eX {
		v = eY
		goto f
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(cS+4))))
	v = h6<<16 | eY
f:
	F = v
au:
	if uint32(F) <= 65535 {
		goto cK
	}
	e0 = F & 65535
	if uint32(e0) <= 4095 {
		goto cL
	}
	goto cF
bj:
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(d+U<<1))))
	aQ = hW
	goto K
bk:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(d+U<<1-15616))))
	aQ = hX
	goto K
bl:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(d+U<<1-15616))))
	aQ = hY
	goto K
bm:
	eJ = 64680
	goto bn
bo:
	eK = cM + 32
	goto bp
cG:
	hZ = *(*int32)(unsafe.Add(a, uint32(d+am&1023<<1+896)))
	F = hZ
	goto au
cH:
	h0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = h0 - 1
	F = 2
	goto au
as:
	if b0 != 0 {
		goto cM
	}
	if 0 <= aR {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = i
	V = -1
	an = aS
	goto t
cI:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l3+i<<1))))
	if uint32(bu) < 384 {
		b0 = bu
		goto as
	}
	if bu&65472 == 8192 {
		goto cO
	}
	if 65533 < uint32(bu) {
		V = -1
		an = aS
		goto t
	}
	v = 1
	goto f
cO:
	V = bu - 7808
	an = aS
	goto t
at:
	aT = 1
	if base.B2i32(aR <= i+2)&base.B2i32(0 <= aR) != 0 {
		v = aT
		goto f
	}
	eP = bZ - 226
	if eP != 0 {
		goto cP
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if h1 != 128 {
		v = aT
		goto f
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	if -65 < eQ {
		v = aT
		goto f
	}
	eR = eQ&255 | 256
cQ:
	V = eR
	an = i + 3
	goto t
cR:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if h2 != 191 {
		v = aT
		goto f
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if h3&254 != 190 {
		v = aT
		goto f
	}
	eR = -1
	goto cQ
cP:
	if eP == 13 {
		goto cR
	}
	v = aT
	goto f
cM:
	V = b0
	an = aS
	goto t
cN:
	V = b0
	an = aS
	goto t
cK:
	if 4096 <= uint32(F) {
		goto cS
	}
	if uint32(e) < uint32(F) {
		j = eL
		goto l
	}
	if uint32(F) <= 3071 {
		goto cT
	}
	cU = 0
cU:
	if cU == 0 {
		goto S
	}
	j = cU
	goto l
cS:
	cT = F & 992
	if uint32(cT) < 384 {
		goto cV
	}
	eZ = cT<<16 + 2097344
cW:
	j = eZ
	goto l
cV:
	eZ = cT + 32
	goto cW
cT:
	cU = F
	goto cU
cL:
	if uint32(e) < uint32(e0) {
		goto cX
	}
	cV = 0
cY:
	if cV == 0 {
		goto S
	}
	j = cV
	goto l
cX:
	cV = 12583104
	goto cY
cZ:
	x = G&65012704 + 2097184
	goto m
bq:
	x = 2
	goto m
V:
	e5 = 192
	if uint32(e) < uint32(ao) {
		x = e5
		goto m
	}
	cY = c + 8
	if uint32(ao-3072) < 4294965248 {
		w = ao
		goto g
	}
	if 2048 <= uint32(ao) {
		goto c0
	}
	aV = *(*int32)(unsafe.Add(a, uint32(cY)))
	e6 = 0
	if W|base.B2i32(e6 <= aV) == e6 {
		goto c1
	}
	b1 = ao&1023 + 448
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == aV {
		c0 = b1
		goto av
	}
	aW = k + 1
	if l5 != 0 {
		goto c2
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(0+k))))
	e7 = base.I32_extend8_s(b2)
	if 0 <= e7 {
		b3 = b2
		goto aw
	}
	if base.B2i32(aW == aV)|base.B2i32(uint32((e7+58)&255) < 252) != 0 {
		goto ax
	}
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	if -65 < e8 {
		goto ax
	}
	X = e8&255 + b2<<6 - 12416
	ap = k + 2
u:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(d+b1<<1))))
	fc = b1
	fd = ih
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(uint32(fd)>>9) + fc
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(d+cZ<<1))))
	ff = fe & 511
	if ff < X {
		fc = cZ
		fd = fe
		goto c3
	}
	if X != ff {
		c0 = b1
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	c0 = cZ
av:
	c1 = 1
	c2 = d + c0<<(uint(c1)%32)
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	fg = int32(uint32(ii) >> 9)
	if fg == c1 {
		w = c1
		goto g
	}
	fh = 2
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(c2+fh))))
	if fg == fh {
		w = fi
		goto g
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(c2+4))))
	w = ij<<16 | fi
g:
	G = w
ay:
	if uint32(G) <= 65535 {
		goto c4
	}
	fk = G & 65535
	if uint32(fk) <= 4095 {
		goto c5
	}
	goto cZ
br:
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+W<<1))))
	aU = h8
	goto L
bs:
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+W<<1-15616))))
	aU = h9
	goto L
bt:
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(d+W<<1-15616))))
	aU = ia
	goto L
bu:
	e3 = 64680
	goto bv
bw:
	e4 = cX + 32
	goto bx
c0:
	ib = *(*int32)(unsafe.Add(a, uint32(d+ao&1023<<1+896)))
	G = ib
	goto ay
c1:
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ic - 1
	G = 2
	goto ay
aw:
	if b3 != 0 {
		goto c6
	}
	if 0 <= aV {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = k
	X = -1
	ap = aW
	goto u
c2:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(l5+k<<1))))
	if uint32(bv) < 384 {
		b3 = bv
		goto aw
	}
	if bv&65472 == 8192 {
		goto c8
	}
	if 65533 < uint32(bv) {
		X = -1
		ap = aW
		goto u
	}
	w = 1
	goto g
c8:
	X = bv - 7808
	ap = aW
	goto u
ax:
	aX = 1
	if base.B2i32(aV <= k+2)&base.B2i32(0 <= aV) != 0 {
		w = aX
		goto g
	}
	e9 = b2 - 226
	if e9 != 0 {
		goto c9
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if id != 128 {
		w = aX
		goto g
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	if -65 < fa {
		w = aX
		goto g
	}
	fb = fa&255 | 256
da:
	X = fb
	ap = k + 3
	goto u
db:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if ie != 191 {
		w = aX
		goto g
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if ig&254 != 190 {
		w = aX
		goto g
	}
	fb = -1
	goto da
c9:
	if e9 == 13 {
		goto db
	}
	w = aX
	goto g
c6:
	X = b3
	ap = aW
	goto u
c7:
	X = b3
	ap = aW
	goto u
c4:
	if 4096 <= uint32(G) {
		goto dc
	}
	if uint32(e) < uint32(G) {
		x = e5
		goto m
	}
	if uint32(G) <= 3071 {
		goto dd
	}
	c4 = 0
de:
	if c4 == 0 {
		goto U
	}
	x = c4
	goto m
dc:
	c3 = G & 992
	if uint32(c3) < 384 {
		goto df
	}
	fj = c3<<16 + 2097344
dg:
	x = fj
	goto m
df:
	fj = c3 + 32
	goto dg
dd:
	c4 = G
	goto de
c5:
	if uint32(e) < uint32(fk) {
		goto dh
	}
	c5 = 0
di:
	if c5 == 0 {
		goto U
	}
	x = c5
	goto m
dh:
	c5 = 12583104
	goto di
by:
	c6 = 0
	if base.B2i32(j == 2) == c6 {
		bW = c6
		bX = c6
		goto R
	}
	goto J
bz:
	if l2&2048 == 0 {
		goto cC
	}
	f = -2
	goto a
cD:
	fp = -1
	goto cE
M:
	if uint32(dX) < 8192 {
		goto dj
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(c))) = f4
	a8 = l2 & 1536
	iG = base.B2i32(a8 == 512)
	if a8 == 512 {
		goto dk
	}
	dn = 32
dl:
	if a8 == 512 {
		goto dm
	}
	do = 458759
dn:
	if a8 == 512 {
		goto do
	}
	dp = 2097184
dp:
	f5 = 0
	cd = f5
	ce = f5
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd != 0 {
		s = cd
		goto n
	}
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dq == iH {
		goto dr
	}
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dq + f6
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l3+dq<<(uint(f6)%32)))))
	if uint32(aw) <= 383 {
		goto ds
	}
	if aw&65472 == 8192 {
		goto dt
	}
	if aw == 65534 {
		a9 = 3
		goto du
	}
	if aw == 65535 {
		goto dv
	}
	f7 = 1
dw:
	bA = f7
aA:
	if 3071 < uint32(bA) {
		N = bA
		goto dx
	}
	a9 = bA
du:
	dr = c + 4
	ds = c + 12
	if uint32(a9-3072) < 4294965248 {
		A = a9
		goto h
	}
	if 2048 <= uint32(a9) {
		goto dy
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ds)))
	f8 = 0
	if aw|base.B2i32(f8 <= ba) == f8 {
		goto dz
	}
	cf = a9&1023 + 448
	o = *(*int32)(unsafe.Add(a, uint32(dr)))
	if o == ba {
		du = cf
		goto aB
	}
	bb = o + 1
	if l3 != 0 {
		goto dA
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(0+o))))
	f9 = base.I32_extend8_s(cg)
	if 0 <= f9 {
		ch = cg
		goto aC
	}
	if base.B2i32(bb == ba)|base.B2i32(uint32((f9+58)&255) < 252) != 0 {
		goto aD
	}
	ga = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	if -65 < ga {
		goto aD
	}
	ad = ga&255 + cg<<6 - 12416
	ax = o + 2
v:
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(d+cf<<1))))
	ge = cf
	gf = iP
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(uint32(gf)>>9) + ge
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(d+dt<<1))))
	gh = gg & 511
	if gh < ad {
		ge = dt
		gf = gg
		goto dB
	}
	if ad != gh {
		du = cf
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = ax
	du = dt
aB:
	dv = 1
	dw = d + du<<(uint(dv)%32)
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	gi = int32(uint32(iQ) >> 9)
	if gi == dv {
		A = dv
		goto h
	}
	gj = 2
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(dw+gj))))
	if gi == gj {
		A = gk
		goto h
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(dw+4))))
	A = iR<<16 | gk
h:
	ay = A
aE:
	if 65535 < uint32(ay) {
		goto dC
	}
	N = ay
dx:
	if 4096 <= uint32(N) {
		goto dD
	}
	if uint32(N) <= uint32(e) {
		goto dE
	}
	s = N&7 | dn
n:
	if ce != 0 {
		I = ce
		goto o
	}
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dy == iS {
		goto dG
	}
	gr = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + gr
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l5+dy<<(uint(gr)%32)))))
	if uint32(az) <= 383 {
		goto dH
	}
	if az&65472 == 8192 {
		goto dI
	}
	if az == 65534 {
		bd = 3
		goto dJ
	}
	if az == 65535 {
		goto dK
	}
	gs = 1
dL:
	bC = gs
aF:
	if 3071 < uint32(bC) {
		O = bC
		goto dM
	}
	bd = bC
dJ:
	dz = c + 8
	if uint32(bd-3072) < 4294965248 {
		B = bd
		goto i
	}
	if 2048 <= uint32(bd) {
		goto dN
	}
	be = *(*int32)(unsafe.Add(a, uint32(dz)))
	gt = 0
	if az|base.B2i32(gt <= be) == gt {
		goto dO
	}
	ci = bd&1023 + 448
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == be {
		dB = ci
		goto aG
	}
	bf = p + 1
	if l5 != 0 {
		goto dP
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(0+p))))
	gu = base.I32_extend8_s(cj)
	if 0 <= gu {
		ck = cj
		goto aH
	}
	if base.B2i32(bf == be)|base.B2i32(uint32((gu+58)&255) < 252) != 0 {
		goto aI
	}
	gv = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if -65 < gv {
		goto aI
	}
	ae = gv&255 + cj<<6 - 12416
	aA = p + 2
w:
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ci<<1))))
	gz = ci
	gA = i0
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(uint32(gA)>>9) + gz
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(d+dA<<1))))
	gC = gB & 511
	if gC < ae {
		gz = dA
		gA = gB
		goto dQ
	}
	if ae != gC {
		dB = ci
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	dB = dA
aG:
	dC = 1
	dD = d + dB<<(uint(dC)%32)
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	gD = int32(uint32(i1) >> 9)
	if gD == dC {
		B = dC
		goto i
	}
	gE = 2
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(dD+gE))))
	if gD == gE {
		B = gF
		goto i
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(dD+4))))
	B = i2<<16 | gF
i:
	aB = B
aJ:
	if 65535 < uint32(aB) {
		goto dR
	}
	O = aB
dM:
	if 4096 <= uint32(O) {
		goto dS
	}
	if uint32(O) <= uint32(e) {
		goto dT
	}
	I = O&7 | dn
o:
	if s == I {
		goto dU
	}
	gL = 65535
	bE = s & gL
	bF = I & gL
	if bE != bF {
		goto dV
	}
	if s == 2 {
		goto aK
	}
	gR = 16
	cd = int32(uint32(s) >> (uint(gR) % 32))
	ce = int32(uint32(I) >> (uint(gR) % 32))
	goto az
dW:
	H = a2
	goto B
b7:
	H = 2
	goto B
D:
	if a2 == 0 {
		goto b6
	}
	goto dW
ck:
	if uint32(as) <= 3071 {
		goto dX
	}
	fH = 0
dY:
	a2 = fH
	goto D
ci:
	fG = Z & 65535
	if 4096 <= uint32(fG) {
		goto dZ
	}
	if uint32(fG) <= uint32(e) {
		a2 = 0
		goto D
	}
	H = 524296
	goto B
b8:
	il = int32(*(*uint16)(unsafe.Add(a, uint32(d+aq<<1))))
	bw = il
	goto ah
b9:
	im = int32(*(*uint16)(unsafe.Add(a, uint32(d+aq<<1-15616))))
	bw = im
	goto ah
cb:
	fr = 64680
	goto cc
ce:
	in = *(*int32)(unsafe.Add(a, uint32(d+aY&1023<<1+896)))
	Z = in
	goto al
cf:
	io = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = io - 1
	Z = 2
	goto al
aj:
	if b9 != 0 {
		goto d0
	}
	if 0 <= aZ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = l
	Y = -1
	ar = a0
	goto r
cg:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l3+l<<1))))
	if uint32(bx) < 384 {
		b9 = bx
		goto aj
	}
	if bx&65472 == 8192 {
		goto d2
	}
	if 65533 < uint32(bx) {
		Y = -1
		ar = a0
		goto r
	}
	y = 1
	goto d
d2:
	Y = bx - 7808
	ar = a0
	goto r
ak:
	a1 = 1
	if base.B2i32(aZ <= l+2)&base.B2i32(0 <= aZ) != 0 {
		y = a1
		goto d
	}
	fv = b8 - 226
	if fv != 0 {
		goto d3
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if ip != 128 {
		y = a1
		goto d
	}
	fw = int32(*(*int8)(unsafe.Add(a, uint32(l+2))))
	if -65 < fw {
		y = a1
		goto d
	}
	fx = fw&255 | 256
d4:
	Y = fx
	ar = l + 3
	goto r
d5:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if iq != 191 {
		y = a1
		goto d
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if ir&254 != 190 {
		y = a1
		goto d
	}
	fx = -1
	goto d4
d3:
	if fv == 13 {
		goto d5
	}
	y = a1
	goto d
d0:
	Y = b9
	ar = a0
	goto r
d1:
	Y = b9
	ar = a0
	goto r
cj:
	fF = as & 24
	if base.B2i32(bt == 0)|base.B2i32(uint32(as&896) < 384) != 0 {
		a2 = fF
		goto D
	}
	H = fF | 524288
	goto B
dZ:
	if bt|base.B2i32(67108863 < uint32(Z)) == 0 {
		a2 = Z & 24
		goto D
	}
	a2 = Z & 1572888
	goto D
dX:
	fH = as
	goto dY
d6:
	ac = a7
	goto C
cm:
	ac = 2
	goto C
E:
	if a7 == 0 {
		goto cl
	}
	goto d6
cz:
	if uint32(av) <= 3071 {
		goto d7
	}
	fZ = 0
d8:
	a7 = fZ
	goto E
cx:
	fY = ab & 65535
	if 4096 <= uint32(fY) {
		goto d9
	}
	if uint32(fY) <= uint32(e) {
		a7 = 0
		goto E
	}
	ac = 524296
	goto C
cn:
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(d+at<<1))))
	by = iw
	goto am
co:
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(d+at<<1-15616))))
	by = ix
	goto am
cq:
	fJ = 64680
	goto cr
ct:
	iy = *(*int32)(unsafe.Add(a, uint32(d+a3&1023<<1+896)))
	ab = iy
	goto aq
cu:
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(df))) = iz - 1
	ab = 2
	goto aq
ao:
	if cc != 0 {
		goto ea
	}
	if 0 <= a4 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = n
	aa = -1
	au = a5
	goto s
cv:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l5+n<<1))))
	if uint32(bz) < 384 {
		cc = bz
		goto ao
	}
	if bz&65472 == 8192 {
		goto ec
	}
	if 65533 < uint32(bz) {
		aa = -1
		au = a5
		goto s
	}
	z = 1
	goto e
ec:
	aa = bz - 7808
	au = a5
	goto s
ap:
	a6 = 1
	if base.B2i32(a4 <= n+2)&base.B2i32(0 <= a4) != 0 {
		z = a6
		goto e
	}
	fN = cb - 226
	if fN != 0 {
		goto ed
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if iA != 128 {
		z = a6
		goto e
	}
	fO = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	if -65 < fO {
		z = a6
		goto e
	}
	fP = fO&255 | 256
ee:
	aa = fP
	au = n + 3
	goto s
ef:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if iB != 191 {
		z = a6
		goto e
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if iC&254 != 190 {
		z = a6
		goto e
	}
	fP = -1
	goto ee
ed:
	if fN == 13 {
		goto ef
	}
	z = a6
	goto e
ea:
	aa = cc
	au = a5
	goto s
eb:
	aa = cc
	au = a5
	goto s
cy:
	fX = av & 24
	if base.B2i32(bt == 0)|base.B2i32(uint32(av&896) < 384) != 0 {
		a7 = fX
		goto E
	}
	ac = fX | 524288
	goto C
d9:
	if bt|base.B2i32(67108863 < uint32(ab)) == 0 {
		a7 = ab & 24
		goto E
	}
	a7 = ab & 1572888
	goto E
d7:
	fZ = av
	goto d8
cA:
	dk = 0
	if base.B2i32(H == 2) == dk {
		b5 = dk
		b6 = dk
		goto ag
	}
	goto M
cB:
	if l2&256 == 0 {
		goto eg
	}
	if uint32(dl) < uint32(dm) {
		goto eh
	}
	f2 = -1
ei:
	f = f2
	goto a
eg:
	if uint32(dl) < uint32(dm) {
		goto ej
	}
	f1 = 1
ek:
	f = f1
	goto a
ej:
	f1 = -1
	goto ek
eh:
	f2 = 1
	goto ei
dj:
	f = 0
	goto a
dk:
	dn = 40
	goto dl
dm:
	do = 2031647
	goto dn
do:
	dp = 2621480
	goto dp
el:
	if uint32(dX) < 12288 {
		goto em
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = cl
	cn = cl
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn != 0 {
		J = cn
		goto F
	}
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dG == i3 {
		goto eo
	}
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dG + gS
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l3+dG<<(uint(gS)%32)))))
	if uint32(aC) <= 383 {
		goto ep
	}
	if aC&65472 == 8192 {
		goto eq
	}
	if aC == 65534 {
		bh = 3
		goto er
	}
	if aC == 65535 {
		goto es
	}
	gT = 1
et:
	bG = gT
aM:
	if 3071 < uint32(bG) {
		aE = bG
		goto eu
	}
	bh = bG
er:
	dH = c + 4
	dI = c + 12
	if uint32(bh-3072) < 4294965248 {
		C = bh
		goto j
	}
	if 2048 <= uint32(bh) {
		goto ev
	}
	bi = *(*int32)(unsafe.Add(a, uint32(dI)))
	gU = 0
	if aC|base.B2i32(gU <= bi) == gU {
		goto ew
	}
	co = bh&1023 + 448
	q = *(*int32)(unsafe.Add(a, uint32(dH)))
	if q == bi {
		dK = co
		goto aN
	}
	bj = q + 1
	if l3 != 0 {
		goto ex
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(0+q))))
	gV = base.I32_extend8_s(cp)
	if 0 <= gV {
		cq = cp
		goto aO
	}
	if base.B2i32(bj == bi)|base.B2i32(uint32((gV+58)&255) < 252) != 0 {
		goto aP
	}
	gW = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	if -65 < gW {
		goto aP
	}
	af = gW&255 + cp<<6 - 12416
	aD = q + 2
x:
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(d+co<<1))))
	g0 = co
	g1 = jb
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(uint32(g1)>>9) + g0
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+dJ<<1))))
	g3 = g2 & 511
	if g3 < af {
		g0 = dJ
		g1 = g2
		goto ey
	}
	if af != g3 {
		dK = co
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = aD
	dK = dJ
aN:
	dL = 1
	dM = d + dK<<(uint(dL)%32)
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	g4 = int32(uint32(jc) >> 9)
	if g4 == dL {
		C = dL
		goto j
	}
	g5 = 2
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(dM+g5))))
	if g4 == g5 {
		C = g6
		goto j
	}
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(dM+4))))
	C = jd<<16 | g6
j:
	bl = C
aQ:
	if 65535 < uint32(bl) {
		goto ez
	}
	aE = bl
eu:
	if 4096 <= uint32(aE) {
		goto eA
	}
	if uint32(aE) <= uint32(e) {
		goto eB
	}
	J = 64512
F:
	if cm != 0 {
		ah = cm
		goto G
	}
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	je = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dO == je {
		goto eD
	}
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + g9
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l5+dO<<(uint(g9)%32)))))
	if uint32(aF) <= 383 {
		goto eE
	}
	if aF&65472 == 8192 {
		goto eF
	}
	if aF == 65534 {
		bm = 3
		goto eG
	}
	if aF == 65535 {
		goto eH
	}
	ha = 1
eI:
	bI = ha
aR:
	if 3071 < uint32(bI) {
		aH = bI
		goto eJ
	}
	bm = bI
eG:
	dP = c + 8
	if uint32(bm-3072) < 4294965248 {
		D = bm
		goto k
	}
	if 2048 <= uint32(bm) {
		goto eK
	}
	bn = *(*int32)(unsafe.Add(a, uint32(dP)))
	hb = 0
	if aF|base.B2i32(hb <= bn) == hb {
		goto eL
	}
	cr = bm&1023 + 448
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == bn {
		dR = cr
		goto aS
	}
	bo = r + 1
	if l5 != 0 {
		goto eM
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(0+r))))
	hc = base.I32_extend8_s(cs)
	if 0 <= hc {
		ct = cs
		goto aT
	}
	if base.B2i32(bo == bn)|base.B2i32(uint32((hc+58)&255) < 252) != 0 {
		goto aU
	}
	hd = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	if -65 < hd {
		goto aU
	}
	ag = hd&255 + cs<<6 - 12416
	aG = r + 2
y:
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(d+cr<<1))))
	hh = cr
	hi = jm
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(uint32(hi)>>9) + hh
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(d+dQ<<1))))
	hk = hj & 511
	if hk < ag {
		hh = dQ
		hi = hj
		goto eN
	}
	if ag != hk {
		dR = cr
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	dR = dQ
aS:
	dS = 1
	dT = d + dR<<(uint(dS)%32)
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	hl = int32(uint32(jn) >> 9)
	if hl == dS {
		D = dS
		goto k
	}
	hm = 2
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(dT+hm))))
	if hl == hm {
		D = hn
		goto k
	}
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(dT+4))))
	D = jo<<16 | hn
k:
	bq = D
aV:
	if 65535 < uint32(bq) {
		goto eO
	}
	aH = bq
eJ:
	if 4096 <= uint32(aH) {
		goto eP
	}
	if uint32(aH) <= uint32(e) {
		goto eQ
	}
	ah = 64512
G:
	if ah == J {
		goto eR
	}
	hq = 65535
	hr = J & hq
	hs = ah & hq
	if hr != hs {
		goto eS
	}
	if J == 2 {
		goto aW
	}
	hu = 16
	cm = int32(uint32(ah) >> (uint(hu) % 32))
	cn = int32(uint32(J) >> (uint(hu) % 32))
	goto aL
eT:
	s = dx
	goto n
dr:
	s = 2
	goto n
aX:
	if dx == 0 {
		goto dq
	}
	goto eT
dE:
	if uint32(N) <= 3071 {
		goto eU
	}
	gq = 0
eV:
	dx = gq
	goto aX
dC:
	gp = ay & 65535
	if 4096 <= uint32(gp) {
		goto eW
	}
	if uint32(gp) <= uint32(e) {
		dx = 0
		goto aX
	}
	s = ay&458759 | dp
	goto n
ds:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(d+aw<<1))))
	bA = iI
	goto aA
dt:
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+aw<<1-15616))))
	bA = iJ
	goto aA
dv:
	f7 = 64680
	goto dw
dy:
	iK = *(*int32)(unsafe.Add(a, uint32(d+a9&1023<<1+896)))
	ay = iK
	goto aE
dz:
	iL = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = iL - 1
	ay = 2
	goto aE
aC:
	if ch != 0 {
		goto eX
	}
	if 0 <= ba {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = o
	ad = -1
	ax = bb
	goto v
dA:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l3+o<<1))))
	if uint32(bB) < 384 {
		ch = bB
		goto aC
	}
	if bB&65472 == 8192 {
		goto eZ
	}
	if 65533 < uint32(bB) {
		ad = -1
		ax = bb
		goto v
	}
	A = 1
	goto h
eZ:
	ad = bB - 7808
	ax = bb
	goto v
aD:
	bc = 1
	if base.B2i32(ba <= o+2)&base.B2i32(0 <= ba) != 0 {
		A = bc
		goto h
	}
	gb = cg - 226
	if gb != 0 {
		goto e0
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if iM != 128 {
		A = bc
		goto h
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	if -65 < gc {
		A = bc
		goto h
	}
	gd = gc&255 | 256
e1:
	ad = gd
	ax = o + 3
	goto v
e2:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if iN != 191 {
		A = bc
		goto h
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if iO&254 != 190 {
		A = bc
		goto h
	}
	gd = -1
	goto e1
e0:
	if gb == 13 {
		goto e2
	}
	A = bc
	goto h
eX:
	ad = ch
	ax = bb
	goto v
eY:
	ad = ch
	ax = bb
	goto v
dD:
	gl = N & 896
	if a8 == 512 {
		goto e3
	}
	if 383 < uint32(gl) {
		goto e4
	}
	gn = 32
e5:
	s = N&7 | gn
	goto n
e3:
	if 383 < uint32(gl) {
		goto e6
	}
	gm = 32
e7:
	s = N&31 | gm
	goto n
e6:
	gm = 2621472
	goto e7
e4:
	gn = 2097184
	goto e5
eW:
	s = ay&do | 2097184
	goto n
eU:
	gq = N
	goto eV
e8:
	I = dE
	goto o
dG:
	I = 2
	goto o
aY:
	if dE == 0 {
		goto dF
	}
	goto e8
dT:
	if uint32(O) <= 3071 {
		goto e9
	}
	gK = 0
fa:
	dE = gK
	goto aY
dR:
	gJ = aB & 65535
	if 4096 <= uint32(gJ) {
		goto fb
	}
	if uint32(gJ) <= uint32(e) {
		dE = 0
		goto aY
	}
	I = aB&458759 | dp
	goto o
dH:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(d+az<<1))))
	bC = iT
	goto aF
dI:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(d+az<<1-15616))))
	bC = iU
	goto aF
dK:
	gs = 64680
	goto dL
dN:
	iV = *(*int32)(unsafe.Add(a, uint32(d+bd&1023<<1+896)))
	aB = iV
	goto aJ
dO:
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = iW - 1
	aB = 2
	goto aJ
aH:
	if ck != 0 {
		goto fc
	}
	if 0 <= be {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = p
	ae = -1
	aA = bf
	goto w
dP:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l5+p<<1))))
	if uint32(bD) < 384 {
		ck = bD
		goto aH
	}
	if bD&65472 == 8192 {
		goto fe
	}
	if 65533 < uint32(bD) {
		ae = -1
		aA = bf
		goto w
	}
	B = 1
	goto i
fe:
	ae = bD - 7808
	aA = bf
	goto w
aI:
	bg = 1
	if base.B2i32(be <= p+2)&base.B2i32(0 <= be) != 0 {
		B = bg
		goto i
	}
	gw = cj - 226
	if gw != 0 {
		goto ff
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if iX != 128 {
		B = bg
		goto i
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	if -65 < gx {
		B = bg
		goto i
	}
	gy = gx&255 | 256
fg:
	ae = gy
	aA = p + 3
	goto w
fh:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if iY != 191 {
		B = bg
		goto i
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if iZ&254 != 190 {
		B = bg
		goto i
	}
	gy = -1
	goto fg
ff:
	if gw == 13 {
		goto fh
	}
	B = bg
	goto i
fc:
	ae = ck
	aA = bf
	goto w
fd:
	ae = ck
	aA = bf
	goto w
dS:
	gG = O & 896
	if a8 == 512 {
		goto fi
	}
	if 383 < uint32(gG) {
		goto fj
	}
	gI = 32
fk:
	I = O&7 | gI
	goto o
fi:
	if 383 < uint32(gG) {
		goto fl
	}
	gH = 32
fm:
	I = O&31 | gH
	goto o
fl:
	gH = 2621472
	goto fm
fj:
	gI = 2097184
	goto fk
fb:
	I = aB&do | 2097184
	goto o
e9:
	gK = O
	goto fa
aK:
	goto el
dU:
	dF = 0
	if base.B2i32(s == 2) == dF {
		cd = dF
		ce = dF
		goto az
	}
	goto aK
dV:
	if l2&1792 == 768 {
		goto fn
	}
	gO = bE
	gP = bF
fo:
	if uint32(gO) < uint32(gP) {
		goto fp
	}
	gQ = 1
fq:
	f = gQ
	goto a
fn:
	if 3 < uint32(bE) {
		goto fr
	}
	gM = bE
fs:
	if 3 < uint32(bF) {
		goto ft
	}
	gN = bF
fu:
	gO = gM
	gP = gN
	goto fo
fr:
	gM = bE ^ 24
	goto fs
ft:
	gN = bF ^ 24
	goto fu
fp:
	gQ = -1
	goto fq
em:
	f = 0
	goto a
aW:
	f = 0
	goto a
fv:
	J = dN
	goto F
eo:
	J = 2
	goto F
aZ:
	if dN == 0 {
		goto en
	}
	goto fv
eB:
	if 3071 < uint32(aE) {
		goto fw
	}
	g8 = aE
fx:
	dN = g8
	goto aZ
ez:
	if uint32(bl&65535) <= uint32(e) {
		dN = bl & -458760
		goto aZ
	}
	J = -67044352
	goto F
ep:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+aC<<1))))
	bG = i4
	goto aM
eq:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+aC<<1-15616))))
	bG = i5
	goto aM
es:
	gT = 64680
	goto et
ev:
	i6 = *(*int32)(unsafe.Add(a, uint32(d+bh&1023<<1+896)))
	bl = i6
	goto aQ
ew:
	i7 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = i7 - 1
	bl = 2
	goto aQ
aO:
	if cq != 0 {
		goto fy
	}
	if 0 <= bi {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = q
	af = -1
	aD = bj
	goto x
ex:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l3+q<<1))))
	if uint32(bH) < 384 {
		cq = bH
		goto aO
	}
	if bH&65472 == 8192 {
		goto fA
	}
	if 65533 < uint32(bH) {
		af = -1
		aD = bj
		goto x
	}
	C = 1
	goto j
fA:
	af = bH - 7808
	aD = bj
	goto x
aP:
	bk = 1
	if base.B2i32(bi <= q+2)&base.B2i32(0 <= bi) != 0 {
		C = bk
		goto j
	}
	gX = cp - 226
	if gX != 0 {
		goto fB
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if i8 != 128 {
		C = bk
		goto j
	}
	gY = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	if -65 < gY {
		C = bk
		goto j
	}
	gZ = gY&255 | 256
fC:
	af = gZ
	aD = q + 3
	goto x
fD:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if i9 != 191 {
		C = bk
		goto j
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if ja&254 != 190 {
		C = bk
		goto j
	}
	gZ = -1
	goto fC
fB:
	if gX == 13 {
		goto fD
	}
	C = bk
	goto j
fy:
	af = cq
	aD = bj
	goto x
fz:
	af = cq
	aD = bj
	goto x
eA:
	if 383 < uint32(aE&896) {
		goto fE
	}
	g7 = 64512
fF:
	J = g7
	goto F
fE:
	g7 = -67044352
	goto fF
fw:
	g8 = aE & 4088
	goto fx
fG:
	ah = dU
	goto G
eD:
	ah = 2
	goto G
a0:
	if dU == 0 {
		goto eC
	}
	goto fG
eQ:
	if 3071 < uint32(aH) {
		goto fH
	}
	hp = aH
fI:
	dU = hp
	goto a0
eO:
	if uint32(bq&65535) <= uint32(e) {
		dU = bq & -458760
		goto a0
	}
	ah = -67044352
	goto G
eE:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(d+aF<<1))))
	bI = jf
	goto aR
eF:
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(d+aF<<1-15616))))
	bI = jg
	goto aR
eH:
	ha = 64680
	goto eI
eK:
	jh = *(*int32)(unsafe.Add(a, uint32(d+bm&1023<<1+896)))
	bq = jh
	goto aV
eL:
	ji = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ji - 1
	bq = 2
	goto aV
aT:
	if ct != 0 {
		goto fJ
	}
	if 0 <= bn {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = r
	ag = -1
	aG = bo
	goto y
eM:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(l5+r<<1))))
	if uint32(bJ) < 384 {
		ct = bJ
		goto aT
	}
	if bJ&65472 == 8192 {
		goto fL
	}
	if 65533 < uint32(bJ) {
		ag = -1
		aG = bo
		goto y
	}
	D = 1
	goto k
fL:
	ag = bJ - 7808
	aG = bo
	goto y
aU:
	bp = 1
	if base.B2i32(bn <= r+2)&base.B2i32(0 <= bn) != 0 {
		D = bp
		goto k
	}
	he = cs - 226
	if he != 0 {
		goto fM
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if jj != 128 {
		D = bp
		goto k
	}
	hf = int32(*(*int8)(unsafe.Add(a, uint32(r+2))))
	if -65 < hf {
		D = bp
		goto k
	}
	hg = hf&255 | 256
fN:
	ag = hg
	aG = r + 3
	goto y
fO:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if jk != 191 {
		D = bp
		goto k
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if jl&254 != 190 {
		D = bp
		goto k
	}
	hg = -1
	goto fN
fM:
	if he == 13 {
		goto fO
	}
	D = bp
	goto k
fJ:
	ag = ct
	aG = bo
	goto y
fK:
	ag = ct
	aG = bo
	goto y
eP:
	if 383 < uint32(aH&896) {
		goto fP
	}
	ho = 64512
fQ:
	ah = ho
	goto G
fP:
	ho = -67044352
	goto fQ
fH:
	hp = aH & 4088
	goto fI
eR:
	cu = 0
	if base.B2i32(J == 2) == cu {
		cm = cu
		cn = cu
		goto aL
	}
	f = cu
	goto a
eS:
	if uint32(hr) < uint32(hs) {
		goto fR
	}
	ht = 1
fS:
	f = ht
	goto a
fR:
	ht = -1
	goto fS
	goto aW
}
func Fn17631(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var eb, h, ae, c, w, cd, ec, ed, ce, f, E, ee, ef, eg, ao, K int32
	var g, x, F, L, o, cf, cg, N, ch, aX, aB, ci, ba, cj, eh, ap int32
	var bb, aY, aC, aD, ck, aZ, ei, bc, cl, cm, cn, e, O, W, af, co int32
	var ej, cp, ek, el, em, en, eo, ep, eq, er, A, cq, cr, bd, aq, es int32
	var cs, be, ct, bf, aE, bg, et, cu, bh, eu, cv, S, cw, cx, bi, P int32
	var cy, cz, bj, cA, cB, bk, bl, a0, cC, bm, ar, ev, cD, bn, aF, bo int32
	var cE, bp, ew, cF, bq, ex, cG, as, at, au, a1, br, ag, G, k, ey int32
	var ez, eA, eB, eC, eD, eE, eF, B, eG, cH, cI, bs, av, eH, cJ, bt int32
	var cK, bu, aG, bv, eI, cL, bw, eJ, cM, eK, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, H, T, cX, aH, cY, bx, cZ, by, aw, eL, c0, bz int32
	var c1, bA, aI, bB, eM, c2, bC, eN, c3, c4, c5, c6, X, C, bD, i int32
	var s, p, d, c7, bE, a2, I, j, c8, c9, da, eO, db, dc, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, D, dd, de, bF, ax, eX, df, bG, dg, bH int32
	var aJ, bI, eY, dh, bJ, eZ, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, J, U, dt, aK, du, bK, dv, bL, ay, e0, dw, bM, dx, bN, aL int32
	var bO, e1, dy, bP, e2, dz, e3, dA, e4, e5, e6, e7, e8, e9, fa, fb int32
	var y, aM, aN, dB, bQ, az, fc, dC, bR, aO, bS, dD, bT, fd, dE, bU int32
	var fe, dF, ff, fg, fh, fi, fj, fk, fl, fm, dG, Q, dH, fn, V, dI int32
	var dJ, bV, R, dK, bW, dL, dM, bX, bY, a3, dN, bZ, aA, fo, dO, b0 int32
	var aP, b1, dP, b2, fp, dQ, b3, fq, dR, fr, dS, dT, dU, dV, aQ, aR int32
	var aS, aT, aU, aV, aW, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, l, t, u, z, n, r, v, q, fs, b4, ft, b5, d8, fu, ah int32
	var b6, a4, ai, a5, a6, a7, b7, a8, fv, b8, fw, b9, fx, d9, ca, a9 int32
	var ea, fy, cb, fz, cc, Y, Z, aa, ab, ac, ad, aj, ak, al, am, an int32
	eb = m.G0
	h = eb - 16
	m.G0 = h
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	w = c + 32
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	ec = *(*int32)(unsafe.Add(a, uint32(w+cd<<2)))
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c + 76
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	ao = ef
	K = ee
	g = cd
	x = ec
	F = ce
	L = ed - ce
	o = eg
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 0
	cg = base.B2i32(ao != cf) & base.B2i32(cf < L)
	if o != 0 {
		goto J
	}
	if cg == 0 {
		goto K
	}
	as = ao
	at = K
	au = F
	a1 = L
L:
	if uint32(E) <= uint32(at) {
		goto M
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if br&64512 != 56320 {
		goto N
	}
	ag = at + 2
	G = as<<10 + br
	k = G - 56613888
	ey = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(k-ey) < 128 {
		B = 0
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(k-ez) < 128 {
		B = 1
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(k-eA) < 128 {
		B = 2
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(k-eB) < 128 {
		B = 3
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(k-eC) < 128 {
		B = 4
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(k-eD) < 128 {
		B = 5
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(k-eE) < 128 {
		B = 6
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(k-eF) {
		goto s
	}
	B = 7
g:
	if uint32(ag) < uint32(E) {
		goto O
	}
P:
	cH = *(*int32)(unsafe.Add(a, uint32(w+B<<2)))
	cI = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bs = cI
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs <= 0 {
		goto R
	}
	av = bs - 1
S:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f+av))))
	if eH != B {
		bs = av
		goto Q
	}
	cJ = av + 1
	if cJ != 8 {
		goto T
	}
	bt = 0
U:
	if cI != bt {
		goto V
	}
	cM = av
W:
	*(*uint8)(unsafe.Add(a, uint32(cM+f))) = uint8(B)
	l = k - cH | B<<8 | 57472
	t = ag
	u = B
	z = cH
	n = au
	r = a1
	v = 1
	q = 2
a:
	if uint32(r) < uint32(q) {
		goto X
	}
	switch q - 3 {
	case 0:
		b4 = n
		goto t
	case 1:
		goto Y
	default:
		b5 = n
	}
Z:
	d8 = 8
	fu = l<<(uint(d8)%32) | int32(uint32(l&65280)>>(uint(d8)%32))
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(fu)
	ao = 0
	K = t
	g = u
	x = z
	F = b5 + 2
	L = r - q
	o = v
	goto I
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	m.G0 = h + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	aj = Y
	ak = Z
	al = aa
	am = ac
	an = ad
	goto h
aa:
	b7 = ae + 76
	a8 = b6 - a5
	switch a8 - 1 {
	case 0:
		d9 = b7
		goto u
	case 1:
		b9 = b7
		goto v
	case 2:
		b8 = b7
		goto w
	case 3:
		goto ab
	default:
	}
ac:
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a8)
	ca = 0
	if a8 != 4 {
		goto ad
	}
	a9 = ca
ae:
	ea = 15
	switch a5 - 1 {
	case 0:
		cc = ai
		goto x
	case 1:
		cb = ai
		goto y
	case 2:
		goto af
	default:
		Y = ca
		Z = a7
		aa = a4
		ab = ea
		ac = ai
		ad = a6
		goto b
	}
o:
	goto aa
p:
	l = d | 917504
	t = p
	u = g
	z = x
	n = i
	r = s
	v = o
	q = 3
	goto a
z:
	l = d4
	t = d5
	u = g
	z = x
	n = d6
	r = d7
	v = 0
	q = 3
	goto a
A:
	l = d1
	t = O
	u = d2
	z = d3
	n = W
	r = af
	v = 1
	q = 2
	goto a
B:
	l = dW<<16 | dX
	t = dY
	u = g
	z = x
	n = dZ
	r = d0
	v = 0
	q = 4
	goto a
m:
	l = aQ
	t = aR
	u = aS
	z = aT
	n = aU
	r = aV
	v = aW
	q = 2
	goto a
C:
	Y = dS
	Z = dT
	aa = g
	ab = 12
	ac = dU
	ad = dV
	goto b
D:
	X = ao
	C = K
	bD = c6
	i = F
	s = L
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bD == 0 {
		goto ag
	}
	if uint32(E) <= uint32(C) {
		aj = X
		ak = C
		al = g
		am = i
		an = o
		goto h
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bE&64512 != 56320 {
		goto ah
	}
	a2 = C + 2
	I = X<<10 + bE
	j = I - 56613888
	c8 = j - x
	if 128 <= uint32(c8) {
		goto ai
	}
	c9 = a2
	da = c8
aj:
	eO = da | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(eO)
	db = c9
ak:
	dc = 1
	X = 0
	C = db
	bD = 0
	i = i + dc
	s = s - dc
	goto E
al:
	c6 = 1
	goto D
J:
	if cg != 0 {
		goto al
	}
	c6 = 0
	goto D
am:
	c5 = 2
	ah = aD
	b6 = c5
	a4 = g
	ai = aC + c5
	a5 = ba
	a6 = N
	a7 = aY + 4
	goto o
an:
	c4 = 2
	Y = 0
	Z = aY + c4
	aa = g
	ab = ch
	ac = aC + c4
	ad = N
	goto b
ao:
	d4 = e | 15728640
	d5 = O
	d6 = W
	d7 = af
	goto z
K:
	if uint32(E) <= uint32(K) {
		goto ap
	}
	N = 0
	ch = 15
	if L <= N {
		Y = ao
		Z = K
		aa = g
		ab = ch
		ac = F
		ad = N
		goto b
	}
	aX = K + 2
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ci = aB - 13312
	if uint32(ci) <= 41983 {
		goto aq
	}
	e = aB
	O = aX
	W = F
	af = L
	co = ci
ar:
	if 48896 <= uint32(co) {
		goto as
	}
	if 57343 < uint32(e) {
		goto ao
	}
	if e&1024 != 0 {
		dS = e
		dT = O
		dU = W
		dV = N
		goto C
	}
	as = e
	at = O
	au = W
	a1 = af
	goto L
ap:
	aj = ao
	ak = K
	al = g
	am = F
	an = 0
	goto h
aq:
	ba = 1
	if L == ba {
		goto at
	}
	cj = 8
	eh = aB<<(uint(cj)%32) | int32(uint32(aB)>>(uint(cj)%32))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(eh)
	if uint32(E) <= uint32(aX) {
		goto au
	}
	ap = 0
	bb = L
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = K + ap
	aC = ap + F
	if bb < 3 {
		goto an
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aY+2))))
	ck = aD - 13312
	if 41983 < uint32(ck) {
		goto aw
	}
	if ap == L-3 {
		goto am
	}
	aZ = 2
	ei = int32(uint32(aD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aC+aZ))) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint32(aC+3))) = uint8(aD)
	bc = ap + aZ
	cl = K + bc
	if uint32(cl+aZ) < uint32(E) {
		ap = bc
		bb = bb - aZ
		goto av
	}
	cm = 2
	aj = 0
	ak = cl + cm
	al = g
	am = bc + F + cm
	an = N
	goto h
at:
	ah = aB
	b6 = 2
	a4 = g
	ai = F
	a5 = ba
	a6 = N
	a7 = aX
	goto o
au:
	aj = 0
	ak = aX
	al = g
	am = F + 2
	an = N
	goto h
aw:
	cn = 2
	e = aD
	O = aY + 4
	W = aC + cn
	af = L - ap - cn
	co = ck
	goto ar
as:
	if uint32(E) <= uint32(O) {
		goto ax
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if !(41984 <= uint32((ej-13312)&65535)) {
		l = e
		t = O
		u = g
		z = x
		n = W
		r = af
		v = N
		q = 2
		goto a
	}
ax:
	cp = 65535
	if base.B2i32(25 < uint32((e&65503-65)&cp))&base.B2i32(10 <= uint32((e-48)&cp)) == 0 {
		goto ay
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(e-ek) < 128 {
		A = 0
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(e-el) < 128 {
		A = 1
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(e-em) < 128 {
		A = 2
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(e-en) < 128 {
		A = 3
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(e-eo) < 128 {
		A = 4
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(e-ep) < 128 {
		A = 5
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(e-eq) < 128 {
		A = 6
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(e-er) {
		goto az
	}
	A = 7
i:
	cq = *(*int32)(unsafe.Add(a, uint32(w+A<<2)))
	cr = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bd = cr
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd <= 0 {
		goto aB
	}
	aq = bd - 1
aC:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(f+aq))))
	if es != A {
		bd = aq
		goto aA
	}
	cs = aq + 1
	if cs != 8 {
		goto aD
	}
	be = 0
aE:
	if cr != be {
		goto aF
	}
	cv = aq
aG:
	*(*uint8)(unsafe.Add(a, uint32(cv+f))) = uint8(A)
	d1 = e - cq | A<<8 | 57472
	d2 = A
	d3 = cq
	goto A
ay:
	d1 = g&255<<8 + 57344 | e
	d2 = g
	d3 = x
	goto A
az:
	S = h + 12
	if uint32(e-192) <= 127 {
		goto aH
	}
	if uint32(e-592) < 128 {
		goto aI
	}
	if uint32(e-880) < 128 {
		goto aJ
	}
	if uint32(e-1328) < 128 {
		goto aK
	}
	if uint32(e-12352) < 128 {
		goto aL
	}
	if uint32(e-12448) < 128 {
		goto aM
	}
	if uint32(e-65376) < 128 {
		goto aN
	}
	cw = -1
	if uint32(e) < 128 {
		bi = cw
		goto F
	}
	cx = 0
	if base.B2i32(base.B2i32(uint32(e-118784) < 12288)|base.B2i32(uint32(e) < 13312) == cx)&base.B2i32(e&-16384 != 65536) == cx {
		goto aO
	}
	if base.B2i32(e == 65279)|base.B2i32(8175 < uint32(e-57344)) != 0 {
		bi = cw
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e & 65408
	bi = int32(uint32(e-44032) >> 7)
F:
	P = bi
c:
	if P < 0 {
		aQ = e
		aR = O
		aS = g
		aT = x
		aU = W
		aV = af
		aW = N
		goto m
	}
	cy = 1
	cz = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f+cz))))
	cA = cz + cy
	if cA&255 != 8 {
		goto aP
	}
	cB = 0
aQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(cB)
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(w+bj<<2))) = bk
	bl = base.I32_extend8_s(bj)
	a0 = c + 76
	cC = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bm = cC
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm <= 0 {
		goto aS
	}
	ar = bm - 1
aT:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a0+ar))))
	if ev != bl&255 {
		bm = ar
		goto aR
	}
	cD = ar + 1
	if cD != 8 {
		goto aU
	}
	bn = 0
aV:
	if cC != bn {
		goto aW
	}
	cG = ar
aX:
	*(*uint8)(unsafe.Add(a, uint32(cG+a0))) = uint8(bl)
	l = e - bk | (bj<<16 + 15204352 | P<<8) | 128
	t = O
	u = bl
	z = bk
	n = W
	r = af
	v = cy
	q = 3
	goto a
aB:
	aq = 7
	goto aC
aD:
	be = cs
	goto aE
aF:
	bf = aq
	bg = be
	ct = bf
	aE = bg
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(f+aE))))
	*(*uint8)(unsafe.Add(a, uint32(ct+f))) = uint8(et)
	cu = aE + 1
	if cu != 8 {
		goto aZ
	}
	bh = 0
a0:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bh != eu {
		bf = aE
		bg = bh
		ct = bf
		aE = bg
		goto aY
	}
	cv = aE
	goto aG
aZ:
	bh = cu
	goto a0
aH:
	*(*int32)(unsafe.Add(a, uint32(S))) = 192
	P = 249
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(S))) = 592
	P = 250
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(S))) = 880
	P = 251
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(S))) = 1328
	P = 252
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(S))) = 12352
	P = 253
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(S))) = 12448
	P = 254
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(S))) = 65376
	P = 255
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(S))) = e & 130944
	P = int32(uint32(e) >> 7)
	goto c
aP:
	cB = cA
	goto aQ
aS:
	ar = 7
	goto aT
aU:
	bn = cD
	goto aV
aW:
	bo = bn
	bp = ar
	aF = bo
	cE = bp
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(a0+aF))))
	*(*uint8)(unsafe.Add(a, uint32(cE+a0))) = uint8(ew)
	cF = aF + 1
	if cF != 8 {
		goto a2
	}
	bq = 0
a3:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bq != ex {
		bo = bq
		bp = aF
		aF = bo
		cE = bp
		goto a1
	}
	cG = aF
	goto aX
a2:
	bq = cF
	goto a3
M:
	aj = as
	ak = at
	al = g
	am = au
	an = 0
	goto h
N:
	Y = as
	Z = at
	aa = g
	ab = 12
	ac = au
	ad = 0
	goto b
s:
	if uint32(E) <= uint32(ag) {
		goto n
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if eK != as&65535 {
		goto n
	}
	if uint32(G-56614080) <= 127 {
		goto a4
	}
	if uint32(G-56614480) < 128 {
		goto a5
	}
	if uint32(G-56614768) < 128 {
		goto a6
	}
	if uint32(G-56615216) < 128 {
		goto a7
	}
	if uint32(G-56626240) < 128 {
		goto a8
	}
	if uint32(G-56626336) < 128 {
		goto a9
	}
	if uint32(G-56679264) < 128 {
		goto ba
	}
	if uint32(k) < 128 {
		goto n
	}
	cU = 0
	if base.B2i32(base.B2i32(uint32(G-56732672) < 12288)|base.B2i32(uint32(k) < 13312) == cU)&base.B2i32(k&-16384 != 65536) == cU {
		goto bb
	}
	if base.B2i32(k == 65279)|base.B2i32(8175 < uint32(G-56671232)) != 0 {
		goto n
	}
	cW = k & 65408
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cW
	H = cW
	T = int32(uint32(G-56657920) >> 7)
d:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f+cX))))
	*(*int32)(unsafe.Add(a, uint32(w+aH<<2))) = H
	cY = cX + 1
	if cY&255 != 8 {
		goto bc
	}
	bx = 0
bd:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(bx)
	cZ = base.I32_extend8_s(bx)
	by = cZ
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by <= 0 {
		goto bf
	}
	aw = by - 1
bg:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(f+aw))))
	if eL != aH {
		by = aw
		goto be
	}
	c0 = aw + 1
	if c0 != 8 {
		goto bh
	}
	bz = 0
bi:
	if cZ != bz {
		goto bj
	}
	c3 = aw
bk:
	*(*uint8)(unsafe.Add(a, uint32(c3+f))) = uint8(aH)
	l = k - H | (T<<8 + 268304384 | aH<<21) | -251658112
	t = ag
	u = aH
	z = H
	n = au
	r = a1
	v = 1
	q = 4
	goto a
O:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if uint32((eG-13312)&65535) < 41984 {
		goto s
	}
	goto P
R:
	av = 7
	goto S
T:
	bt = cJ
	goto U
V:
	bu = av
	bv = bt
	cK = bu
	aG = bv
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(f+aG))))
	*(*uint8)(unsafe.Add(a, uint32(cK+f))) = uint8(eI)
	cL = aG + 1
	if cL != 8 {
		goto bm
	}
	bw = 0
bn:
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bw != eJ {
		bu = aG
		bv = bw
		cK = bu
		aG = bv
		goto bl
	}
	cM = aG
	goto W
bm:
	bw = cL
	goto bn
n:
	dW = as
	dX = br
	dY = ag
	dZ = au
	d0 = a1
	goto B
a4:
	cN = 192
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cN
	H = cN
	T = 249
	goto d
a5:
	cO = 592
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cO
	H = cO
	T = 250
	goto d
a6:
	cP = 880
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cP
	H = cP
	T = 251
	goto d
a7:
	cQ = 1328
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cQ
	H = cQ
	T = 252
	goto d
a8:
	cR = 12352
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cR
	H = cR
	T = 253
	goto d
a9:
	cS = 12448
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cS
	H = cS
	T = 254
	goto d
ba:
	cT = 65376
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cT
	H = cT
	T = 255
	goto d
bb:
	cV = k & 130944
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cV
	H = cV
	T = int32(uint32(k) >> 7)
	goto d
bc:
	bx = cY
	goto bd
bf:
	aw = 7
	goto bg
bh:
	bz = c0
	goto bi
bj:
	bA = aw
	bB = bz
	c1 = bA
	aI = bB
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(f+aI))))
	*(*uint8)(unsafe.Add(a, uint32(c1+f))) = uint8(eM)
	c2 = aI + 1
	if c2 != 8 {
		goto bp
	}
	bC = 0
bq:
	eN = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bC != eN {
		bA = aI
		bB = bC
		c1 = bA
		aI = bB
		goto bo
	}
	c3 = aI
	goto bk
bp:
	bC = c2
	goto bq
br:
	if uint32(d) <= 159 {
		goto bs
	}
	if base.B2i32(d == 65279)|base.B2i32(65520 <= uint32(d)) != 0 {
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(d-e4) < 128 {
		y = 0
		goto j
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(d-e5) < 128 {
		y = 1
		goto j
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(d-e6) < 128 {
		y = 2
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(d-e7) < 128 {
		y = 3
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(d-e8) < 128 {
		y = 4
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(d-e9) < 128 {
		y = 5
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(d-fa) < 128 {
		y = 6
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(d-fb) {
		goto bt
	}
	y = 7
j:
	aM = *(*int32)(unsafe.Add(a, uint32(w+y<<2)))
	if uint32(E) <= uint32(p) {
		goto q
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32(aM+127) < uint32(aN) {
		goto r
	}
	if uint32(aM) <= uint32(aN) {
		goto q
	}
	if 127 < uint32(aN) {
		goto r
	}
	if 31 < uint32(aN) {
		goto q
	}
	if int32(1)<<(uint(aN)%32)&9729 == 0 {
		goto r
	}
q:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bQ = dB
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ <= 0 {
		goto bv
	}
	az = bQ - 1
bw:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f+az))))
	if fc != y {
		bQ = az
		goto bu
	}
	dC = az + 1
	if dC != 8 {
		goto bx
	}
	bR = 0
by:
	if dB != bR {
		goto bz
	}
	dF = az
bA:
	*(*uint8)(unsafe.Add(a, uint32(dF+f))) = uint8(y)
	l = d - aM | y<<8 | 4224
	t = p
	u = y
	z = aM
	n = i
	r = s
	v = o
	q = 2
	goto a
ai:
	eP = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(j-eP) < 128 {
		D = 0
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(j-eQ) < 128 {
		D = 1
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(j-eR) < 128 {
		D = 2
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(j-eS) < 128 {
		D = 3
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(j-eT) < 128 {
		D = 4
		goto k
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(j-eU) < 128 {
		D = 5
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(j-eV) < 128 {
		D = 6
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(j-eW) {
		goto bB
	}
	D = 7
k:
	dd = *(*int32)(unsafe.Add(a, uint32(w+D<<2)))
	de = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bF = de
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF <= 0 {
		goto bD
	}
	ax = bF - 1
bE:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f+ax))))
	if eX != D {
		bF = ax
		goto bC
	}
	df = ax + 1
	if df != 8 {
		goto bF
	}
	bG = 0
bG:
	if de != bG {
		goto bH
	}
	di = ax
bI:
	*(*uint8)(unsafe.Add(a, uint32(di+f))) = uint8(D)
	aQ = j - dd | D<<8 | 4224
	aR = a2
	aS = D
	aT = dd
	aU = i
	aV = s
	aW = o
	goto m
ag:
	if uint32(E) <= uint32(C) {
		aj = X
		ak = C
		al = g
		am = i
		an = o
		goto h
	}
	if s <= 0 {
		goto bJ
	}
	p = C + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 95 < uint32((d-32)&65535) {
		goto bK
	}
bL:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(d)
	db = p
	goto ak
bJ:
	Y = X
	Z = C
	aa = g
	ab = 15
	ac = i
	ad = o
	goto b
bM:
	c7 = d - x
	if uint32(c7) < 128 {
		c9 = p
		da = c7
		goto aj
	}
	if d&63488 != 55296 {
		goto br
	}
	if d&1024 != 0 {
		dS = d
		dT = p
		dU = i
		dV = o
		goto C
	}
	X = d
	C = p
	bD = 1
	goto E
bN:
	aQ = d | 256
	aR = p
	aS = g
	aT = x
	aU = i
	aV = s
	aW = o
	goto m
bK:
	if 31 < uint32(d) {
		goto bM
	}
	if int32(1)<<(uint(d)%32)&9729 == 0 {
		goto bN
	}
	goto bL
ah:
	Y = X
	Z = C
	aa = g
	ab = 12
	ac = i
	ad = o
	goto b
bB:
	if uint32(I-56614080) <= 127 {
		goto bO
	}
	if uint32(I-56614480) < 128 {
		goto bP
	}
	if uint32(I-56614768) < 128 {
		goto bQ
	}
	if uint32(I-56615216) < 128 {
		goto bR
	}
	if uint32(I-56626240) < 128 {
		goto bS
	}
	if uint32(I-56626336) < 128 {
		goto bT
	}
	if uint32(I-56679264) < 128 {
		goto bU
	}
	if uint32(j) < 128 {
		goto G
	}
	dq = 0
	if base.B2i32(base.B2i32(uint32(I-56732672) < 12288)|base.B2i32(uint32(j) < 13312) == dq)&base.B2i32(j&-16384 != 65536) == dq {
		goto bV
	}
	if base.B2i32(j == 65279)|base.B2i32(8175 < uint32(I-56671232)) != 0 {
		goto G
	}
	ds = j & 65408
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ds
	J = ds
	U = int32(uint32(I-56657920) >> 7)
e:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f+dt))))
	*(*int32)(unsafe.Add(a, uint32(w+aK<<2))) = J
	du = dt + 1
	if du&255 != 8 {
		goto bW
	}
	bK = 0
bX:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(bK)
	dv = base.I32_extend8_s(bK)
	bL = dv
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL <= 0 {
		goto bZ
	}
	ay = bL - 1
b0:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ay))))
	if e0 != aK {
		bL = ay
		goto bY
	}
	dw = ay + 1
	if dw != 8 {
		goto b1
	}
	bM = 0
b2:
	if dv != bM {
		goto b3
	}
	dz = ay
b4:
	*(*uint8)(unsafe.Add(a, uint32(dz+f))) = uint8(aK)
	l = j - J | (U<<8 - 131072 | aK<<21) | 184549504
	t = a2
	u = aK
	z = J
	n = i
	r = s
	v = o
	q = 4
	goto a
bD:
	ax = 7
	goto bE
bF:
	bG = df
	goto bG
bH:
	bH = ax
	bI = bG
	dg = bH
	aJ = bI
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(dg+f))) = uint8(eY)
	dh = aJ + 1
	if dh != 8 {
		goto b6
	}
	bJ = 0
b7:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bJ != eZ {
		bH = aJ
		bI = bJ
		dg = bH
		aJ = bI
		goto b5
	}
	di = aJ
	goto bI
b6:
	bJ = dh
	goto b7
G:
	e3 = 15
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e3)
	dA = 1
	dW = X
	dX = bE
	dY = a2
	dZ = i + dA
	d0 = s - dA
	goto B
bO:
	dj = 192
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dj
	J = dj
	U = 249
	goto e
bP:
	dk = 592
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dk
	J = dk
	U = 250
	goto e
bQ:
	dl = 880
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dl
	J = dl
	U = 251
	goto e
bR:
	dm = 1328
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dm
	J = dm
	U = 252
	goto e
bS:
	dn = 12352
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dn
	J = dn
	U = 253
	goto e
bT:
	do = 12448
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = do
	J = do
	U = 254
	goto e
bU:
	dp = 65376
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dp
	J = dp
	U = 255
	goto e
bV:
	dr = j & 130944
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dr
	J = dr
	U = int32(uint32(j) >> 7)
	goto e
bW:
	bK = du
	goto bX
bZ:
	ay = 7
	goto b0
b1:
	bM = dw
	goto b2
b3:
	bN = ay
	bO = bM
	dx = bN
	aL = bO
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+aL))))
	*(*uint8)(unsafe.Add(a, uint32(dx+f))) = uint8(e1)
	dy = aL + 1
	if dy != 8 {
		goto b9
	}
	bP = 0
ca:
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bP != e2 {
		bN = aL
		bO = bP
		dx = bN
		aL = bO
		goto b8
	}
	dz = aL
	goto b4
b9:
	bP = dy
	goto ca
bs:
	aQ = d&127 | 512
	aR = p
	aS = g
	aT = x
	aU = i
	aV = s
	aW = o
	goto m
r:
	aQ = y<<8 + 384 | (d - aM)
	aR = p
	aS = g
	aT = x
	aU = i
	aV = s
	aW = o
	goto m
bt:
	ff = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(d-ff) < 128 {
		goto cb
	}
	fg = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(d-fg) < 128 {
		goto cc
	}
	fh = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(d-fh) < 128 {
		goto cd
	}
	fi = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(d-fi) < 128 {
		goto ce
	}
	fj = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(d-fj) < 128 {
		goto cf
	}
	fk = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(d-fk) < 128 {
		goto cg
	}
	fl = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(d-fl) < 128 {
		goto ch
	}
	fm = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(d-fm) < 128 {
		goto ci
	}
	dG = -1
cj:
	Q = dG
l:
	if 0 <= Q {
		goto ck
	}
	V = h + 12
	if uint32(d-192) <= 127 {
		goto cl
	}
	if uint32(d-592) < 128 {
		goto cm
	}
	if uint32(d-880) < 128 {
		goto cn
	}
	if uint32(d-1328) < 128 {
		goto co
	}
	if uint32(d-12352) < 128 {
		goto cp
	}
	if uint32(d-12448) < 128 {
		goto cq
	}
	if uint32(d-65376) < 128 {
		goto cr
	}
	dI = -1
	if uint32(d) < 128 {
		bV = dI
		goto H
	}
	dJ = 0
	if base.B2i32(base.B2i32(uint32(d-118784) < 12288)|base.B2i32(uint32(d) < 13312) == dJ)&base.B2i32(d&-16384 != 65536) == dJ {
		goto cs
	}
	if base.B2i32(d == 65279)|base.B2i32(8175 < uint32(d-57344)) != 0 {
		bV = dI
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d & 65408
	bV = int32(uint32(d-44032) >> 7)
H:
	R = bV
f:
	if 0 <= R {
		goto ct
	}
	if 41983 < uint32((d-13312)&65535) {
		goto p
	}
	if uint32(p) < uint32(E) {
		goto cu
	}
cv:
	d4 = d | 983040
	d5 = p
	d6 = i
	d7 = s
	goto z
bv:
	az = 7
	goto bw
bx:
	bR = dC
	goto by
bz:
	bS = bR
	bT = az
	aO = bS
	dD = bT
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f+aO))))
	*(*uint8)(unsafe.Add(a, uint32(dD+f))) = uint8(fd)
	dE = aO + 1
	if dE != 8 {
		goto cx
	}
	bU = 0
cy:
	fe = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bU != fe {
		bS = bU
		bT = aO
		aO = bS
		dD = bT
		goto cw
	}
	dF = aO
	goto bA
cx:
	bU = dE
	goto cy
cb:
	Q = 0
	goto l
cc:
	Q = 1
	goto l
cd:
	Q = 2
	goto l
ce:
	Q = 3
	goto l
cf:
	Q = 4
	goto l
cg:
	Q = 5
	goto l
ch:
	Q = 6
	goto l
ci:
	dG = 7
	goto cj
ck:
	dH = 2
	fn = *(*int32)(unsafe.Add(a, uint32(Q<<(uint(dH)%32))+uint32(_consts[12])))
	l = Q<<8 + 256 | (d - fn)
	t = p
	u = g
	z = x
	n = i
	r = s
	v = o
	q = dH
	goto a
cl:
	*(*int32)(unsafe.Add(a, uint32(V))) = 192
	R = 249
	goto f
cm:
	*(*int32)(unsafe.Add(a, uint32(V))) = 592
	R = 250
	goto f
cn:
	*(*int32)(unsafe.Add(a, uint32(V))) = 880
	R = 251
	goto f
co:
	*(*int32)(unsafe.Add(a, uint32(V))) = 1328
	R = 252
	goto f
cp:
	*(*int32)(unsafe.Add(a, uint32(V))) = 12352
	R = 253
	goto f
cq:
	*(*int32)(unsafe.Add(a, uint32(V))) = 12448
	R = 254
	goto f
cr:
	*(*int32)(unsafe.Add(a, uint32(V))) = 65376
	R = 255
	goto f
cs:
	*(*int32)(unsafe.Add(a, uint32(V))) = d & 130944
	R = int32(uint32(d) >> 7)
	goto f
ct:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f+dK))))
	dL = dK + 1
	if dL&255 != 8 {
		goto cz
	}
	dM = 0
cA:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(dM)
	bX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(w+bW<<2))) = bX
	bY = base.I32_extend8_s(bW)
	a3 = c + 76
	dN = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bZ = dN
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ <= 0 {
		goto cC
	}
	aA = bZ - 1
cD:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a3+aA))))
	if fo != bY&255 {
		bZ = aA
		goto cB
	}
	dO = aA + 1
	if dO != 8 {
		goto cE
	}
	b0 = 0
cF:
	if dN != b0 {
		goto cG
	}
	dR = aA
cH:
	*(*uint8)(unsafe.Add(a, uint32(dR+a3))) = uint8(bY)
	l = d - bX | (bW<<16 + 1572864 | R<<8) | 128
	t = p
	u = bY
	z = bX
	n = i
	r = s
	v = o
	q = 3
	goto a
cz:
	dM = dL
	goto cA
cC:
	aA = 7
	goto cD
cE:
	b0 = dO
	goto cF
cG:
	b1 = b0
	b2 = aA
	aP = b1
	dP = b2
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a3+aP))))
	*(*uint8)(unsafe.Add(a, uint32(dP+a3))) = uint8(fp)
	dQ = aP + 1
	if dQ != 8 {
		goto cJ
	}
	b3 = 0
cK:
	fq = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if b3 != fq {
		b1 = b3
		b2 = aP
		aP = b1
		dP = b2
		goto cI
	}
	dR = aP
	goto cH
cJ:
	b3 = dQ
	goto cK
cu:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 41983 < uint32((fr-13312)&65535) {
		goto p
	}
	goto cv
X:
	ah = l
	b6 = q
	a4 = u
	ai = n
	a5 = r
	a6 = v
	a7 = t
	goto o
t:
	ft = int32(uint32(l) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(ft)
	b5 = b4 + 1
	goto Z
Y:
	fs = int32(uint32(l) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(fs)
	b4 = n + 1
	goto t
u:
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(ah)
	goto ac
v:
	fx = int32(uint32(ah) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fx)
	d9 = b9 + 1
	goto u
w:
	fw = int32(uint32(ah) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(fw)
	b9 = b8 + 1
	goto v
ab:
	fv = int32(uint32(ah) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ae)+76)) = uint8(fv)
	b8 = ae + 77
	goto w
ad:
	a9 = int32(uint32(ah) >> (uint(a8<<3) % 32))
	goto ae
x:
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(a9)
	Y = ca
	Z = a7
	aa = a4
	ab = ea
	ac = cc + 1
	ad = a6
	goto b
y:
	fz = int32(uint32(a9) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(fz)
	cc = cb + 1
	goto x
af:
	fy = int32(uint32(a9) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(fy)
	cb = ai + 1
	goto y
}
func Fn18222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, gz, c, gA, gB, cS, gC, gD, cT, gE, gF, gG, bH, cU, gH, bI int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, bJ, cV, gT, cW, cX int32
	var au, aU, aV, gU, gV, gW, gX, cY, gY, gZ, bK, cZ, g0, c0, c1, O int32
	var aW, g1, g2, g3, g4, c2, g5, g6, c3, g7, g8, g9, ha, hb, c4, hc int32
	var hd, n, he, hf, c5, c6, hg, c7, bL, o, c8, c9, bM, hh, bN, bO int32
	var hi, bP, da, t, db, dc, dd, P, de, df, aX, hj, hk, aa, hl, dg int32
	var dh, ab, di, dj, dk, hm, aY, E, dl, hn, dm, dn, av, ho, do, aZ int32
	var dp, dq, p, hp, dr, ds, hq, bQ, bR, hr, bS, dt, u, du, dv, dw int32
	var Q, bT, dx, hs, ht, hu, hv, dy, dz, hw, hx, hy, hz, dA, hA, dB int32
	var dC, hB, hC, bU, bV, hD, hE, hF, a0, aw, hG, dD, dE, hH, hI, hJ int32
	var hK, dF, hL, hM, hN, hO, dG, bW, ax, bX, bY, hP, hQ, hR, a1, hS int32
	var bZ, hT, hU, hV, dH, hW, hX, hY, hZ, h0, h1, h2, h3, b0, dI, dJ int32
	var h4, dK, dL, h5, dM, a2, b1, dN, dO, f, h6, dP, dQ, dR, b2, h7 int32
	var h8, h9, ia, ib, v, ay, q, az, ic, id, dS, ie, ig, ih, ii, ij int32
	var ik, dT, il, im, in, dU, dV, b3, io, dW, dX, ac, dY, dZ, d0, ip int32
	var a3, F, d1, iq, d2, d3, aA, ir, d4, a4, d5, d6, b4, b5, e, is int32
	var a5, it, iu, iv, iw, d7, ix, iy, d8, a6, iz, iA, iB, iC, d9, iD int32
	var iE, ea, h, iF, eb, a7, iG, iH, iI, iJ, ec, iK, iL, ed, R, iM int32
	var iN, w, iO, iP, ee, ef, eg, iQ, iR, iS, eh, b6, k, i, iT, iU int32
	var iV, ei, iW, ej, ek, iX, iY, iZ, i0, r, i1, i2, i3, i4, b7, i5 int32
	var b8, b9, i6, ca, el, x, em, en, eo, S, ep, i7, i8, i9, ja, jb int32
	var jc, a8, eq, a9, ba, er, jd, je, es, jf, jg, jh, et, ji, jj, jk int32
	var eu, y, ev, jl, jm, jn, jo, jp, jq, ew, cb, jr, cc, cd, js, ce int32
	var ex, z, ey, ez, eA, T, bb, bc, eB, eC, cf, jt, eD, eE, ad, eF int32
	var eG, eH, ju, bd, G, eI, jv, eJ, eK, aB, jw, eL, be, eM, eN, bf int32
	var jx, eO, eP, H, aC, ae, jy, cg, ch, jz, ci, eQ, A, eR, eS, eT int32
	var U, bg, eU, jA, eV, eW, af, eX, eY, eZ, jB, bh, I, e0, jC, e1 int32
	var e2, aD, jD, e3, bi, e4, e5, bj, jE, e6, e7, aE, e8, jF, jG, e9 int32
	var jH, fa, cj, J, fb, jI, jJ, jK, jL, jM, jN, V, ck, jO, fc, fd int32
	var ag, fe, ff, fg, jP, bk, K, fh, jQ, fi, fj, aF, jR, fk, bl, fl int32
	var fm, cl, fn, jS, jT, jU, jV, jW, jX, d, jY, jZ, j0, j1, bm, j2 int32
	var fo, j3, j4, j5, fp, j6, fq, j7, bn, j8, j9, ka, kb, fr, kc, kd int32
	var fs, ke, bo, kf, kg, ft, B, cm, aG, cn, aH, co, W, g, cp, kh int32
	var fu, fv, ah, aI, ki, ai, L, fw, kj, fx, fy, aJ, kk, fz, bp, fA int32
	var fB, fC, cq, aK, fD, bq, kl, km, fE, aj, j, cr, kn, fF, fG, ak int32
	var aL, ko, al, N, fH, kp, fI, fJ, aM, kq, fK, br, fL, fM, fN, cs int32
	var aN, fO, bs, kr, ks, fP, am, an, ct, kt, ku, fQ, cu, bt, fR, fS int32
	var bu, fT, fU, fV, cv, fW, fX, fY, ao, fZ, f0, kv, f1, f2, f3, f4 int32
	var f5, kw, kx, ky, kz, f6, f7, cw, cx, f8, cy, kA, cz, cA, aO, f9 int32
	var bv, kB, kC, ga, ap, aq, kD, cB, cC, kE, cD, gb, C, gc, gd, ge int32
	var X, bw, gf, kF, cE, cF, kG, cG, gg, D, gh, gi, gj, Y, bx, kH int32
	var kI, kJ, kK, kL, kM, by, kN, kO, kP, kQ, gk, kR, kS, kT, kU, ar int32
	var kV, kW, gl, bz, bA, bB, kX, kY, kZ, k0, gm, k1, k2, k3, k4, gn int32
	var l, cH, k5, k6, gp, bC, k7, k8, k9, la, gq, lb, lc, bD, cI, gr int32
	var gs, cJ, cK, aP, ld, le, lf, aQ, cL, cM, lg, lh, li, Z, lj, lk int32
	var ll, lm, bE, ln, lo, lp, lq, gt, lr, ls, aR, cN, gu, as, lt, lu int32
	var aS, lv, lw, gv, lx, ly, gw, aT, lz, lA, lB, lC, lD, lE, lF, lG int32
	var lH, lI, at, cO, lJ, lK, lL, cP, lM, lN, cQ int32
	var cR, bF, gx, lO, lP, bG, lQ, lR, lS, gy, lT, lU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gR, hj, hy, hB, hW, hY, h0, h2, h8, jV, kH, kJ, kL, kT, lz, lB
	_, _, _, _ = lD, lF, lH, lM
	s = 0
	gz = m.G0
	c = gz - 400
	m.G0 = c
	if l3 <= l2 {
		cQ = s
		goto r
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gA {
		cQ = s
		goto r
	}
	gB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(gB)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 11519572
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = cS
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if gC&4 == cS {
		goto af
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	bF = base.I64_extend_i32_s(l2)
	if bF < cR {
		bG = bF
		goto n
	}
	gx = base.I64_extend_i32_s(l3)
	lO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if lO < gx {
		bG = bF
		goto n
	}
	lP = int64(*(*int32)(unsafe.Add(a, uint32(l1)+28)))
	if lP < gx-cR {
		bG = bF
		goto n
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = gD + l2<<(uint(cT)%32) - base.I32_wrap_i64(cR)<<(uint(cT)%32)
	m.StepsLeft = b - 1
	Fn15600(m, c+336, 0, c+328, l3-l2)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	g7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+44))
	m.StepsLeft = b - 1
	g9 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, c3, c+336, l6)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 == 0 {
		goto ag
	}
ah:
	b0 = c + 336
	dI = 0
	dJ = 2147483647
	h4 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+4)))
	if dK&2 != 0 {
		goto ai
	}
	dL = h4
aj:
	h5 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	dM = base.I32_extend16_s(dK)
	if dM < 0 {
		goto ak
	}
	a2 = dM >> 5
al:
	if dI < a2 {
		goto am
	}
	b1 = a2
an:
	dN = a2 - b1
	if dJ < dN {
		goto ao
	}
	dO = dN
ap:
	m.StepsLeft = b - 1
	f = Fn15543(m, dL+b1<<1, dO)
	a = m.M
	b = m.StepsLeft
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	dP = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if dP < 0 {
		goto aq
	}
	dQ = dP >> 5
ar:
	if f == dQ {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if dR == 0 {
		goto as
	}
at:
	v = 0
	ay = s
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+332))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dR != 0 {
		goto av
	}
	if -1 <= az {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	ii = Fn16017(m, q, az+1, l6)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii == 0 {
		goto B
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dT = ik
ay:
	il = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(il+dT<<2))) = l2 + v
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = im + 1
B:
	in = *(*int32)(unsafe.Add(a, uint32(c)+344))
	dU = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if dU < 0 {
		goto az
	}
	dV = dU >> 5
aA:
	if v == dV {
		goto A
	}
	b3 = c + 336
	io = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+4)))
	dX = base.I32_extend16_s(dW)
	if dX < 0 {
		goto aB
	}
	ac = dX >> 5
aC:
	if v < ac {
		goto aD
	}
	dY = ac
aE:
	dZ = 0
	if dZ <= v {
		goto aF
	}
	d0 = dZ
aG:
	ip = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if dW&2 != 0 {
		goto aH
	}
	a3 = ip
aI:
	F = d0
	d1 = 2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F < ac {
		goto aK
	}
	if 0 <= ac {
		b4 = F
		goto C
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+F<<1))))
	if d2 == 0 {
		b4 = F
		goto C
	}
	d3 = d2
aL:
	aA = F + 1
	if d3&64512 != 55296 {
		a4 = aA
		goto D
	}
	if aA == ac {
		a4 = aA
		goto D
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(a3+aA<<1))))
	if ir&64512 == 56320 {
		goto aM
	}
	d4 = aA
aN:
	a4 = d4
D:
	d5 = 1
	d6 = d1 - d5
	if d5 < d6 {
		F = a4
		d1 = d6
		goto aJ
	}
	b4 = a4
C:
	v = b4
	ay = ay + 1
	goto au
r:
	m.G0 = c + 400
	m.StepsLeft = b
	return cQ
s:
	m.StepsLeft = b - 1
	lM = Fn15607(m, c+336)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	cQ = cP
	goto r
k:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if cO == 0 {
		cP = at
		goto s
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	m.StepsLeft = b - 1
	m.T0[lK].(func(*base.Module, int32))(m, cO)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	cP = at
	goto s
n:
	m.StepsLeft = b - 1
	Fn18113(m, l1, bG)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lQ = Fn18111(m, l1)
	a = m.M
	b = m.StepsLeft
	if lQ < base.I64_extend_i32_s(l3) {
		goto aO
	}
	bH = l3
aP:
	m.StepsLeft = b - 1
	cU = Fn15493(m, 20)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if cU != 0 {
		goto aQ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gK {
		at = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	cP = s
	goto s
af:
	bG = base.I64_extend_i32_s(l2)
	goto n
a:
	m.StepsLeft = b
	return 0
aO:
	m.StepsLeft = b - 1
	lR = Fn18111(m, l1)
	a = m.M
	b = m.StepsLeft
	bH = base.I32_wrap_i64(lR)
	goto aP
E:
	m.StepsLeft = b - 1
	lS = Fn18112(m, l1)
	a = m.M
	b = m.StepsLeft
	gy = base.I64_extend_i32_s(bH)
	if lS < gy {
		goto F
	}
aR:
	O = *(*int32)(unsafe.Add(a, uint32(c)+332))
	aW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if -1 <= aW {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	g2 = Fn16017(m, O, aW+1, l6)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 == 0 {
		goto z
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c2 = g4
aU:
	g5 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(g5+c2<<2))) = bH
	g6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g6 + 1
	goto z
aV:
	gL = *(*int32)(unsafe.Add(a, uint32(bI)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	m.StepsLeft = b - 1
	m.T0[gM].(func(*base.Module, int32))(m, bI)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gO {
		at = s
		goto k
	}
	goto E
aQ:
	m.StepsLeft = b - 1
	bI = Fn16009(m, cU, l6)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = bI
	goto E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lT = Fn18112(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gP = Fn18109(m, l1)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gR = Fn15618(m, c+336, gP)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cV = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+344))
	cW = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if cW < 0 {
		goto aW
	}
	cX = cW >> 5
aX:
	if cV < cX {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	lU = Fn18112(m, l1)
	a = m.M
	b = m.StepsLeft
	if lU < gy {
		goto F
	}
	goto aR
aW:
	cX = gT
	goto aX
aY:
	au = cV
	aU = bJ
	aV = bJ + 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 <= au {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	gV = Fn16017(m, aU, au+1, l6)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if gV == 0 {
		goto a3
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aV)))
	cY = gX
a4:
	gY = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(gY+cY<<2))) = base.I32_wrap_i64(lT)
	gZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = gZ + 1
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cZ = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	c0 = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if c0 < 0 {
		goto a5
	}
	c1 = c0 >> 5
a6:
	if cZ < c1 {
		au = cZ
		aU = bK
		aV = bK + 4
		goto a0
	}
	goto aZ
a1:
	gU = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if au < gU {
		cY = au
		goto a4
	}
	goto a2
a5:
	c1 = g0
	goto a6
aS:
	g1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aW < g1 {
		c2 = aW
		goto aU
	}
	goto aT
G:
	m.StepsLeft = b - 1
	Fn18121(m, c+24)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn16010(m, c+4, b5, l6)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if f < 0 {
		goto t
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if jZ <= f {
		goto t
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0+f<<2)))
	if j1 != -1 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= bm {
		goto a7
	}
a8:
	fo = 1
	m.StepsLeft = b - 1
	j3 = Fn16017(m, d, bm+fo, l6)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if j3 == 0 {
		l = fo
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fp = j5
a9:
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j6+fp<<2))) = f
	fq = 1
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j7 + fq
	l = fq
b:
	cH = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cH != 0 {
		goto ba
	}
bb:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= bC {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	k8 = Fn16017(m, d, bC+1, l6)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if k8 == 0 {
		goto be
	}
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gq = la
bf:
	lb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(lb+gq<<2))) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lc + 1
be:
	bD = l + 1
bg:
	cI = 0
	if cI < bD {
		goto bh
	}
	as = cI
bi:
	m.StepsLeft = b - 1
	lt = Fn18116(m, l1, base.I64_extend_i32_s(l3))
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aS == 0 {
		aT = as
		goto o
	}
	if aS <= 0 {
		goto bj
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	lw = *(*int32)(unsafe.Add(a, uint32(lv+aS<<2-4)))
	gv = lw
bk:
	if gv != l3 {
		aT = as
		goto o
	}
	if l5 != 0 {
		goto bl
	}
	if 0 < aS {
		goto bm
	}
bn:
	aT = as - 1
o:
	m.StepsLeft = b - 1
	lz = Fn16011(m, d)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lB = Fn16011(m, w)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lD = Fn16011(m, R)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lF = Fn16011(m, h)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lH = Fn16011(m, e)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	at = aT
	goto k
u:
	m.StepsLeft = b - 1
	jV = Fn15607(m, c+24)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	at = s
	goto k
bo:
	jS = *(*int32)(unsafe.Add(a, uint32(n)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	m.StepsLeft = b - 1
	m.T0[jT].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto u
ag:
	hb = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(hb)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11519572
	m.StepsLeft = b - 1
	c4 = Fn15493(m, 20)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if c4 == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	n = Fn16009(m, c4, l6)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < hf {
		goto bo
	}
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(c5)
	c6 = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = c6
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c6
	hg = *(*int32)(unsafe.Add(a, uint32(c)+344))
	c7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if c7 < 0 {
		goto bq
	}
	bL = c7 >> 5
br:
	if 0 < bL {
		goto bs
	}
	ax = bL
bt:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if bX != 0 {
		goto bu
	}
	a1 = l2 + ax
v:
	m.StepsLeft = b - 1
	Fn16178(m, n, a1, l6)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if bZ != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = n
	dH = c + 24
	m.StepsLeft = b - 1
	hW = Fn15615(m, c+336, dH)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hY = Fn15607(m, c+200)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h0 = Fn15607(m, c+264)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h2 = Fn15607(m, dH)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto ah
bp:
	hd = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < hd {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto u
bq:
	bL = hg
	goto br
bs:
	o = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+268)))
	if c8&1 != 0 {
		goto by
	}
	c9 = c8 & 30
bz:
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(c9)
	bM = c + 336
	hh = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(bM)+4)))
	if bN < 0 {
		goto bA
	}
	bO = bN >> 5
bB:
	if uint32(bO) <= uint32(o) {
		P = 65535
		goto c
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if bN&2 != 0 {
		goto bC
	}
	bP = hi
bD:
	da = bP + o<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	if t&63488 != 55296 {
		P = t
		goto c
	}
	if t&1024 == 0 {
		goto bE
	}
	if o <= 0 {
		P = t
		goto c
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(da-2))))
	if dd&64512 != 55296 {
		P = t
		goto c
	}
	P = t + dd<<10 - 56613888
c:
	de = P
bF:
	df = de
	aX = o
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hj = Fn15618(m, c+264, df)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	aa = c + 336
	hl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	dh = base.I32_extend16_s(dg)
	if dh < 0 {
		goto bH
	}
	ab = dh >> 5
bI:
	if aX < ab {
		goto bJ
	}
	di = ab
bK:
	dj = 0
	if dj <= aX {
		goto bL
	}
	dk = dj
bM:
	hm = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if dg&2 != 0 {
		goto bN
	}
	aY = hm
bO:
	E = dk
	dl = 2
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E < ab {
		goto bQ
	}
	if 0 <= ab {
		p = E
		goto H
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(aY+E<<1))))
	if dm == 0 {
		p = E
		goto H
	}
	dn = dm
bR:
	av = E + 1
	if dn&64512 != 55296 {
		aZ = av
		goto I
	}
	if av == ab {
		aZ = av
		goto I
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(aY+av<<1))))
	if ho&64512 == 56320 {
		goto bS
	}
	do = av
bT:
	aZ = do
I:
	dp = 1
	dq = dl - dp
	if dp < dq {
		E = aZ
		dl = dq
		goto bP
	}
	p = aZ
H:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+344))
	dr = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if dr < 0 {
		goto bU
	}
	ds = dr >> 5
bV:
	if p == ds {
		goto bW
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(aa)+4)))
	if bQ < 0 {
		goto bX
	}
	bR = bQ >> 5
bY:
	if uint32(bR) <= uint32(p) {
		Q = 65535
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if bQ&2 != 0 {
		goto bZ
	}
	bS = hr
b0:
	dt = bS + p<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	if u&63488 != 55296 {
		Q = u
		goto d
	}
	if u&1024 == 0 {
		goto b1
	}
	if p <= 0 {
		Q = u
		goto d
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dt-2))))
	if dw&64512 != 55296 {
		Q = u
		goto d
	}
	Q = u + dw<<10 - 56613888
d:
	bT = Q
b2:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	hs = *(*int32)(unsafe.Add(a, uint32(dx)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+60))
	m.StepsLeft = b - 1
	hu = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, dx, bT)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 0 {
		df = bT
		aX = p
		goto bG
	}
bW:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	dz = c + 200
	hw = *(*int32)(unsafe.Add(a, uint32(dy)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+12))
	m.StepsLeft = b - 1
	hy = m.T0[hx].(func(*base.Module, int32, int32, int32, int32) int32)(m, dy, c+264, dz, l6)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dA = 0
	hA = *(*int32)(unsafe.Add(a, uint32(c)+208))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(c)+204)))
	if dB < dA {
		goto b3
	}
	dC = dB >> 5
b4:
	m.StepsLeft = b - 1
	hB = Fn15645(m, c+24, dz, dA, dC)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if bU != 0 {
		goto b5
	}
	a0 = l2 + o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if dD < 0 {
		goto b6
	}
	dE = dD >> 5
b7:
	if aw < dE {
		goto b8
	}
b9:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+344))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if dG < 0 {
		goto ca
	}
	bW = dG >> 5
cb:
	if p < bW {
		o = p
		goto bx
	}
	ax = bW
	goto bt
by:
	c9 = 2
	goto bz
bA:
	bO = hh
	goto bB
bC:
	bP = c + 342
	goto bD
bE:
	db = o + 1
	if db == bO {
		P = t
		goto c
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bP+db<<1))))
	if dc&64512 != 56320 {
		P = t
		goto c
	}
	de = t<<10 + dc - 56613888
	goto bF
bH:
	ab = hl
	goto bI
bJ:
	di = aX
	goto bK
bL:
	dk = di
	goto bM
bN:
	aY = c + 342
	goto bO
bQ:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(aY+E<<1))))
	dn = hn
	goto bR
bS:
	do = E + 2
	goto bT
bU:
	ds = hp
	goto bV
bX:
	bR = hq
	goto bY
bZ:
	bS = c + 342
	goto b0
b1:
	du = p + 1
	if du == bR {
		Q = u
		goto d
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bS+du<<1))))
	if dv&64512 != 56320 {
		Q = u
		goto d
	}
	bT = u<<10 + dv - 56613888
	goto b2
b3:
	dC = hA
	goto b4
b5:
	bV = 0
	if o < bV {
		a0 = bV
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if hD <= o {
		a0 = bV
		goto p
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+o<<2)))
	a0 = hF
	goto p
b6:
	dE = hG
	goto b7
b8:
	if -1 <= aw {
		goto cc
	}
cd:
	m.StepsLeft = b - 1
	hI = Fn16017(m, n, aw+1, l6)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI == 0 {
		goto ce
	}
	hK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dF = hK
cf:
	hL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(hL+dF<<2))) = a0
	hM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = hM + 1
ce:
	hN = *(*int32)(unsafe.Add(a, uint32(l6)))
	if hN <= 0 {
		goto p
	}
	goto b9
cc:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aw < hH {
		dF = aw
		goto cf
	}
	goto cd
ca:
	bW = hO
	goto cb
bu:
	bY = 0
	if ax < bY {
		a1 = bY
		goto v
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if hP <= ax {
		a1 = bY
		goto v
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ+ax<<2)))
	a1 = hR
	goto v
bv:
	hT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	m.StepsLeft = b - 1
	m.T0[hU].(func(*base.Module, int32))(m, bZ)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto bw
A:
	b5 = f + 1
	m.StepsLeft = b - 1
	e = Fn16010(m, c+200, b5, l6)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= a5 {
		goto cg
	}
ch:
	m.StepsLeft = b - 1
	iu = Fn16017(m, e, a5+1, l6)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if iu == 0 {
		goto ci
	}
	iw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d7 = iw
cj:
	ix = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ix+d7<<2))) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iy + 1
ci:
	if 0 < f {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	h = Fn16010(m, c+180, b5, l6)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if 0 <= f {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	R = Fn16010(m, c+160, f, l6)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16013(m, R, f)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn16010(m, c+140, f, l6)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16013(m, w, f)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	ee = c + 24
	ef = 112
	base.MemoryFill(m, ee, int32(0), ef)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 878368812
	m.StepsLeft = b - 1
	eg = Fn18123(m, ee, c+336, l6)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l6)))
	if iR <= 0 {
		goto co
	}
cp:
	if f <= 0 {
		goto G
	}
	eh = 0
	b6 = eh
	k = eh
	i = s
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k < iT {
		goto cr
	}
cs:
	ei = c + 24
	m.StepsLeft = b - 1
	Fn18113(m, ei, base.I64_extend_i32_s(i))
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	ek = 0
	iX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(R)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(ej)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+8))
	m.StepsLeft = b - 1
	r = m.T0[i0].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ej, ei, 20, f, ek, iX, iY, ek)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if r == 0 {
		goto J
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if i2 <= 0 {
		goto J
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if i4 == 1 {
		a8 = r
		goto K
	}
J:
	b7 = c + 336
	i5 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(b7)+4)))
	if b8 < 0 {
		goto ct
	}
	b9 = b8 >> 5
cu:
	if uint32(b9) <= uint32(i) {
		S = 65535
		goto e
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if b8&2 != 0 {
		goto cv
	}
	ca = i6
cw:
	el = ca + i<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	if x&63488 != 55296 {
		S = x
		goto e
	}
	if x&1024 == 0 {
		goto cx
	}
	if i <= 0 {
		S = x
		goto e
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(el-2))))
	if eo&64512 != 55296 {
		S = x
		goto e
	}
	S = x + eo<<10 - 56613888
e:
	ep = S
cy:
	m.StepsLeft = b - 1
	i7 = Fn16092(m, l0+156, ep)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 0 {
		a8 = r
		goto K
	}
	if r < 0 {
		goto L
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if i9 <= r {
		goto L
	}
	ja = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(ja+r<<2))) = 255
L:
	if r < 0 {
		goto M
	}
	jb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if jb <= r {
		goto M
	}
	jc = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(jc+r<<2))) = 1
M:
	a8 = r + 1
K:
	if 0 < a8 {
		goto cz
	}
cA:
	cb = c + 336
	jr = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(cb)+4)))
	if cc < 0 {
		goto cB
	}
	cd = cc >> 5
cC:
	if uint32(cd) <= uint32(i) {
		T = 65535
		goto f
	}
	js = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if cc&2 != 0 {
		goto cD
	}
	ce = js
cE:
	ex = ce + i<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	if z&63488 != 55296 {
		T = z
		goto f
	}
	if z&1024 == 0 {
		goto cF
	}
	if i <= 0 {
		T = z
		goto f
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ex-2))))
	if eA&64512 != 55296 {
		T = z
		goto f
	}
	T = z + eA<<10 - 56613888
f:
	bb = T
cG:
	if bb != 12539 {
		goto cH
	}
cI:
	bc = base.B2i32(uint32(bb-65382) < 58)
cJ:
	if bc == 0 {
		goto cK
	}
	eB = 1
	if (b6^eB)&eB == 0 {
		V = bc
		goto g
	}
	eC = 1
	cf = c + 336
	jt = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+4)))
	eE = base.I32_extend16_s(eD)
	if eE < 0 {
		goto cL
	}
	ad = eE >> 5
cM:
	if i < ad {
		goto cN
	}
	eF = ad
cO:
	eG = 0
	if eG <= i {
		goto cP
	}
	eH = eG
cQ:
	ju = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if eD&2 != 0 {
		goto cR
	}
	bd = ju
cS:
	G = eH
	eI = 2
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G < ad {
		goto cU
	}
	if 0 <= ad {
		bf = G
		goto N
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(bd+G<<1))))
	if eJ == 0 {
		bf = G
		goto N
	}
	eK = eJ
cV:
	aB = G + 1
	if eK&64512 != 55296 {
		be = aB
		goto O
	}
	if aB == ad {
		be = aB
		goto O
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(bd+aB<<1))))
	if jw&64512 == 56320 {
		goto cW
	}
	eL = aB
cX:
	be = eL
O:
	eM = 1
	eN = eI - eM
	if eM < eN {
		G = be
		eI = eN
		goto cT
	}
	bf = be
N:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+344))
	eO = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if eO < 0 {
		goto cY
	}
	eP = eO >> 5
cZ:
	if eP <= bf {
		aE = eC
		goto P
	}
	H = bf
	aC = eC
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = c + 336
	jy = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(ae)+4)))
	if cg < 0 {
		goto c1
	}
	ch = cg >> 5
c2:
	if uint32(ch) <= uint32(H) {
		U = 65535
		goto h
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cg&2 != 0 {
		goto c3
	}
	ci = jz
c4:
	eQ = ci + H<<1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	if A&63488 != 55296 {
		U = A
		goto h
	}
	if A&1024 == 0 {
		goto c5
	}
	if H <= 0 {
		U = A
		goto h
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(eQ-2))))
	if eT&64512 != 55296 {
		U = A
		goto h
	}
	U = A + eT<<10 - 56613888
h:
	bg = U
c6:
	if base.B2i32(uint32(bg-65382) < 58)|base.B2i32(bg != 12539)&base.B2i32(uint32(bg-12449) < 94) == 0 {
		aE = aC
		goto P
	}
	eU = aC + 1
	jA = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	eW = base.I32_extend16_s(eV)
	if eW < 0 {
		goto c7
	}
	af = eW >> 5
c8:
	if H < af {
		goto c9
	}
	eX = af
da:
	eY = 0
	if eY <= H {
		goto db
	}
	eZ = eY
dc:
	jB = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if eV&2 != 0 {
		goto dd
	}
	bh = jB
de:
	I = eZ
	e0 = 2
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I < af {
		goto dg
	}
	if 0 <= af {
		bj = I
		goto Q
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(bh+I<<1))))
	if e1 == 0 {
		bj = I
		goto Q
	}
	e2 = e1
dh:
	aD = I + 1
	if e2&64512 != 55296 {
		bi = aD
		goto R
	}
	if aD == af {
		bi = aD
		goto R
	}
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(bh+aD<<1))))
	if jD&64512 == 56320 {
		goto di
	}
	e3 = aD
dj:
	bi = e3
R:
	e4 = 1
	e5 = e0 - e4
	if e4 < e5 {
		I = bi
		e0 = e5
		goto df
	}
	bj = bi
Q:
	jE = *(*int32)(unsafe.Add(a, uint32(c)+344))
	e6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if e6 < 0 {
		goto dk
	}
	e7 = e6 >> 5
dl:
	if base.B2i32(bj < e7)&base.B2i32(uint32(aC) < 19) != 0 {
		H = bj
		aC = eU
		goto c0
	}
	if 18 < uint32(aC) {
		V = 1
		goto g
	}
	aE = eU
P:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k < e8 {
		goto dm
	}
	e9 = 0
dn:
	if uint32(aE) <= 8 {
		goto do
	}
	fa = 8192
dp:
	cj = 1
	J = k + aE
	if e8 <= J {
		V = cj
		goto g
	}
	fb = e9 + fa
	jI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI+J<<2)))
	if uint32(jJ) <= uint32(fb) {
		V = cj
		goto g
	}
	if J < 0 {
		goto S
	}
	jK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if jK <= J {
		goto S
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(jL+J<<2))) = fb
S:
	if J < 0 {
		goto T
	}
	jM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if jM <= J {
		goto T
	}
	jN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(jN+J<<2))) = k
T:
	V = cj
g:
	ck = c + 336
	jO = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(ck)+4)))
	fd = base.I32_extend16_s(fc)
	if fd < 0 {
		goto dq
	}
	ag = fd >> 5
dr:
	if i < ag {
		goto ds
	}
	fe = ag
dt:
	ff = 0
	if ff <= i {
		goto du
	}
	fg = ff
dv:
	jP = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	if fc&2 != 0 {
		goto dw
	}
	bk = jP
dx:
	K = fg
	fh = 2
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K < ag {
		goto dz
	}
	if 0 <= ag {
		cl = K
		goto U
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(bk+K<<1))))
	if fi == 0 {
		cl = K
		goto U
	}
	fj = fi
dA:
	aF = K + 1
	if fj&64512 != 55296 {
		bl = aF
		goto V
	}
	if aF == ag {
		bl = aF
		goto V
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(bk+aF<<1))))
	if jR&64512 == 56320 {
		goto dB
	}
	fk = aF
dC:
	bl = fk
V:
	fl = 1
	fm = fh - fl
	if fl < fm {
		K = bl
		fh = fm
		goto dy
	}
	cl = bl
U:
	fn = k + 1
	if fn != f {
		b6 = V
		k = fn
		i = cl
		goto cq
	}
	goto G
ai:
	dL = c + 342
	goto aj
ak:
	a2 = h5
	goto al
am:
	b1 = dI
	goto an
ao:
	dO = dJ
	goto ap
aq:
	dQ = h6
	goto ar
as:
	m.StepsLeft = b - 1
	b2 = Fn15493(m, 20)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if b2 != 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	Fn17457(m, c+332, b2, l6)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ib {
		at = s
		goto k
	}
	goto at
dD:
	m.StepsLeft = b - 1
	h8 = Fn16009(m, b2, l6)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto dE
av:
	if base.B2i32(v < 0)|base.B2i32(az <= v) != 0 {
		goto dF
	}
	ic = *(*int32)(unsafe.Add(a, uint32(q)+16))
	id = *(*int32)(unsafe.Add(a, uint32(ic+v<<2)))
	dS = id
dG:
	if ay < 0 {
		goto W
	}
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ie <= ay {
		goto W
	}
	ig = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(ig+ay<<2))) = dS
W:
	goto B
dF:
	dS = 0
	goto dG
aw:
	ih = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if az < ih {
		dT = az
		goto ay
	}
	goto ax
az:
	dV = in
	goto aA
aB:
	ac = io
	goto aC
aD:
	dY = v
	goto aE
aF:
	d0 = dY
	goto aG
aH:
	a3 = c + 342
	goto aI
aK:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(a3+F<<1))))
	d3 = iq
	goto aL
aM:
	d4 = F + 2
	goto aN
cg:
	it = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 < it {
		d7 = a5
		goto cj
	}
	goto ch
ck:
	d8 = f
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= a6 {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	iA = Fn16017(m, e, a6+1, l6)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA == 0 {
		goto dK
	}
	iC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d9 = iC
dL:
	iD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(iD+d9<<2))) = -1
	iE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iE + 1
dK:
	ea = d8 - 1
	if ea != 0 {
		d8 = ea
		goto dH
	}
	goto cl
dI:
	iz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a6 < iz {
		d9 = a6
		goto dL
	}
	goto dJ
cm:
	eb = f + 1
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if -1 <= a7 {
		goto dN
	}
dO:
	m.StepsLeft = b - 1
	iH = Fn16017(m, h, a7+1, l6)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if iH == 0 {
		goto dP
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ec = iJ
dQ:
	iK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(iK+ec<<2))) = -1
	iL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = iL + 1
dP:
	ed = eb - 1
	if ed != 0 {
		eb = ed
		goto dM
	}
	goto cn
dN:
	iG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a7 < iG {
		ec = a7
		goto dQ
	}
	goto dO
co:
	iS = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = iS | 8
	goto cp
cr:
	iU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(iU+k<<2)))
	if iV == -1 {
		V = b6
		goto g
	}
	goto cs
ct:
	b9 = i5
	goto cu
cv:
	ca = c + 342
	goto cw
cx:
	em = i + 1
	if em == b9 {
		S = x
		goto e
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(ca+em<<1))))
	if en&64512 != 56320 {
		S = x
		goto e
	}
	ep = x<<10 + en - 56613888
	goto cy
cz:
	eq = 0
	a9 = eq
	ba = eq
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k < er {
		goto dS
	}
	es = 0
dT:
	jf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a9 < jf {
		goto dU
	}
	et = 0
dV:
	ji = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if a9 < ji {
		goto dW
	}
	eu = 0
dX:
	y = eu + k
	if base.B2i32(y < 0)|base.B2i32(er <= y) != 0 {
		goto q
	}
	ev = es + et
	jl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(jl+y<<2)))
	if uint32(jm) <= uint32(ev) {
		goto q
	}
	if y < 0 {
		goto X
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if jn <= y {
		goto X
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(jo+y<<2))) = ev
X:
	if y < 0 {
		goto q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if jp <= y {
		goto q
	}
	jq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(jq+y<<2))) = k
q:
	ew = a9 + 1
	if a8 != ew {
		a9 = ew
		ba = ba + 4
		goto dR
	}
	goto cA
dS:
	jd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	je = *(*int32)(unsafe.Add(a, uint32(jd+k<<2)))
	es = je
	goto dT
dU:
	jg = *(*int32)(unsafe.Add(a, uint32(R)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(jg+ba)))
	et = jh
	goto dV
dW:
	jj = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(jj+ba)))
	eu = jk
	goto dX
cB:
	cd = jr
	goto cC
cD:
	ce = c + 342
	goto cE
cF:
	ey = i + 1
	if ey == cd {
		T = z
		goto f
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ce+ey<<1))))
	if ez&64512 != 56320 {
		T = z
		goto f
	}
	bb = z<<10 + ez - 56613888
	goto cG
cH:
	if uint32(bb-12449) < 94 {
		bc = 1
		goto cJ
	}
	goto cI
cK:
	V = bc
	goto g
cL:
	ad = jt
	goto cM
cN:
	eF = i
	goto cO
cP:
	eH = eF
	goto cQ
cR:
	bd = c + 342
	goto cS
cU:
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(bd+G<<1))))
	eK = jv
	goto cV
cW:
	eL = G + 2
	goto cX
cY:
	eP = jx
	goto cZ
c1:
	ch = jy
	goto c2
c3:
	ci = c + 342
	goto c4
c5:
	eR = H + 1
	if eR == ch {
		U = A
		goto h
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(ci+eR<<1))))
	if eS&64512 != 56320 {
		U = A
		goto h
	}
	bg = A<<10 + eS - 56613888
	goto c6
c7:
	af = jA
	goto c8
c9:
	eX = H
	goto da
db:
	eZ = eX
	goto dc
dd:
	bh = c + 342
	goto de
dg:
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(bh+I<<1))))
	e2 = jC
	goto dh
di:
	e3 = I + 2
	goto dj
dk:
	e7 = jE
	goto dl
dm:
	jF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(jF+k<<2)))
	e9 = jG
	goto dn
do:
	jH = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[20])))
	fa = jH
	goto dp
dq:
	ag = jO
	goto dr
ds:
	fe = i
	goto dt
du:
	fg = fe
	goto dv
dw:
	bk = c + 342
	goto dx
dz:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(bk+K<<1))))
	fj = jQ
	goto dA
dB:
	fk = K + 2
	goto dC
t:
	if l5 == 0 {
		goto dY
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= bn {
		goto dZ
	}
d0:
	m.StepsLeft = b - 1
	j9 = Fn16017(m, d, bn+1, l6)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if j9 == 0 {
		goto d1
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fr = kb
d2:
	kc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kc+fr<<2))) = f
	kd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = kd + 1
d1:
	fs = 0
	ke = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fs < ke {
		l = fs
		goto b
	}
	bo = 1
	if f < 0 {
		l = bo
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if kf <= f {
		l = bo
		goto b
	}
	kg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(kg+f<<2)))
	if ft <= 0 {
		l = bo
		goto b
	}
	cm = ft
	cn = bo
	co = f
	B = cm
	aG = cn
	aH = co
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = c + 264
	g = c + 336
	cp = 0
	kh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	fv = base.I32_extend16_s(fu)
	if fv < cp {
		goto d4
	}
	ah = fv >> 5
d5:
	if cp < ah {
		goto d6
	}
	aI = ah
d7:
	ki = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if fu&2 != 0 {
		goto d8
	}
	ai = ki
d9:
	if 0 < B {
		goto ea
	}
	fC = 0
	if base.B2i32(B == fC)|base.B2i32(aI <= fC) != 0 {
		j = aI
		goto l
	}
	cq = 0 - B
	aK = aI
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = 1
	bq = aK - fD
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(ai+bq<<(uint(fD)%32)))))
	if kl&64512 != 56320 {
		goto ec
	}
	if uint32(aK) < 2 {
		aj = bq
		goto Y
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aK<<1-4))))
	if km&64512 == 55296 {
		goto ed
	}
	fE = bq
ee:
	aj = fE
Y:
	if cq < 2 {
		j = aj
		goto l
	}
	if 0 < aj {
		cq = cq - 1
		aK = aj
		goto eb
	}
	j = aj
l:
	cr = 0
	kn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	fG = base.I32_extend16_s(fF)
	if fG < cr {
		goto ef
	}
	ak = fG >> 5
eg:
	if cr < ak {
		goto eh
	}
	aL = ak
ei:
	ko = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if fF&2 != 0 {
		goto ej
	}
	al = ko
ek:
	if 0 < aH {
		goto el
	}
	fN = 0
	if base.B2i32(aH == fN)|base.B2i32(aL <= fN) != 0 {
		an = aL
		goto m
	}
	cs = 0 - aH
	aN = aL
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 1
	bs = aN - fO
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(al+bs<<(uint(fO)%32)))))
	if kr&64512 != 56320 {
		goto en
	}
	if uint32(aN) < 2 {
		am = bs
		goto Z
	}
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(al+aN<<1-4))))
	if ks&64512 == 55296 {
		goto eo
	}
	fP = bs
ep:
	am = fP
Z:
	if cs < 2 {
		an = am
		goto m
	}
	if 0 < am {
		cs = cs - 1
		aN = am
		goto em
	}
	an = am
m:
	ct = an - j
	kt = m.G0
	ku = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cu = base.I32_extend16_s(fQ)
	if cu < 0 {
		goto eq
	}
	bt = cu >> 5
er:
	if j < bt {
		goto es
	}
	fR = bt
et:
	fS = 0
	if fS <= j {
		goto eu
	}
	bu = fS
ev:
	if fQ&17 == 0 {
		goto ew
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(W))) = 11519572
	fZ = c + 268
	f0 = g + bu<<1 + 6
ey:
	kv = 1
	*(*uint16)(unsafe.Add(a, uint32(fZ))) = uint16(kv)
	f1 = 0
	f3 = f1
	f4 = f1
	f5 = f0
ez:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = f3
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(kt-16)+12)) = f5
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	m.StepsLeft = b - 1
	kx = Fn15734(m, kw, W)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if kx == 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	kT = Fn15607(m, c+264)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	ar = aG
w:
	kV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if kV <= B {
		l = ar
		goto b
	}
	kW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(kW+B<<2)))
	if 0 < gl {
		cm = gl
		cn = ar
		co = B
		B = cm
		aG = cn
		aH = co
		goto d3
	}
	l = ar
	goto b
a7:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bm < j2 {
		fp = bm
		goto a9
	}
	goto a8
eB:
	bz = 1
	bA = f
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= bB {
		goto eD
	}
eE:
	m.StepsLeft = b - 1
	kY = Fn16017(m, d, bB+1, l6)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if kY == 0 {
		goto eF
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = k0
eG:
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k1+gm<<2))) = bA
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k2 + 1
eF:
	k3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k3 <= bA {
		l = bz
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(k4+bA<<2)))
	if 0 < gn {
		bz = bz + 1
		bA = gn
		goto eC
	}
	l = bz
	goto b
dY:
	if 0 < f {
		goto eB
	}
	l = 0
	goto b
dZ:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn < j8 {
		fr = bn
		goto d2
	}
	goto d0
d4:
	ah = kh
	goto d5
d6:
	aI = cp
	goto d7
d8:
	ai = c + 342
	goto d9
ea:
	L = aI
	fw = B + 1
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L < ah {
		goto eI
	}
	if 0 <= ah {
		j = L
		goto l
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(ai+L<<1))))
	if fx == 0 {
		j = L
		goto l
	}
	fy = fx
eJ:
	aJ = L + 1
	if fy&64512 != 55296 {
		bp = aJ
		goto aa
	}
	if aJ == ah {
		bp = aJ
		goto aa
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aJ<<1))))
	if kk&64512 == 56320 {
		goto eK
	}
	fz = aJ
eL:
	bp = fz
aa:
	fA = 1
	fB = fw - fA
	if fA < fB {
		L = bp
		fw = fB
		goto eH
	}
	j = bp
	goto l
eI:
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+L<<1))))
	fy = kj
	goto eJ
eK:
	fz = L + 2
	goto eL
ec:
	aj = bq
	goto Y
ed:
	fE = aK - 2
	goto ee
ef:
	ak = kn
	goto eg
eh:
	aL = cr
	goto ei
ej:
	al = c + 342
	goto ek
el:
	N = aL
	fH = aH + 1
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N < ak {
		goto eN
	}
	if 0 <= ak {
		an = N
		goto m
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(al+N<<1))))
	if fI == 0 {
		an = N
		goto m
	}
	fJ = fI
eO:
	aM = N + 1
	if fJ&64512 != 55296 {
		br = aM
		goto ab
	}
	if aM == ak {
		br = aM
		goto ab
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(al+aM<<1))))
	if kq&64512 == 56320 {
		goto eP
	}
	fK = aM
eQ:
	br = fK
ab:
	fL = 1
	fM = fH - fL
	if fL < fM {
		N = br
		fH = fM
		goto eM
	}
	an = br
	goto m
eN:
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(al+N<<1))))
	fJ = kp
	goto eO
eP:
	fK = N + 2
	goto eQ
en:
	am = bs
	goto Z
eo:
	fP = aN - 2
	goto ep
eq:
	bt = ku
	goto er
es:
	fR = j
	goto et
eu:
	bu = fR
	goto ev
eR:
	if uint32(ao) <= 1023 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	f2 = 65512
eT:
	*(*uint16)(unsafe.Add(a, uint32(fV))) = uint16(f2)
	f3 = ao
	f4 = cv
	f5 = cv
	goto ez
ac:
	*(*int32)(unsafe.Add(a, uint32(W))) = 11519572
	fV = c + 268
	cv = fU + bu<<1
	fW = bt - bu
	if ct < fW {
		goto eU
	}
	fX = fW
eV:
	fY = 0
	if fY <= ct {
		goto eW
	}
	ao = fY
eX:
	if 0 <= ao {
		goto eR
	}
	fZ = fV
	f0 = cv
	goto ey
ew:
	if cu&2 != 0 {
		goto eY
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if fT != 0 {
		fU = fT
		goto ac
	}
	goto ex
eY:
	fU = c + 342
	goto ac
eU:
	fX = ct
	goto eV
eW:
	ao = fX
	goto eX
eS:
	f2 = ao<<5 | 8
	goto eT
eA:
	kz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	f7 = base.I32_extend16_s(f6)
	if f7 < 0 {
		goto eZ
	}
	cw = f7 >> 5
e0:
	if j < cw {
		goto e1
	}
	cx = cw
e2:
	f8 = 0
	if f8 <= j {
		goto e3
	}
	cy = f8
e4:
	kA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f6&2 != 0 {
		goto e5
	}
	cz = kA
e6:
	if 0|base.B2i32(cy <= 0) != 0 {
		aq = cy
		goto ad
	}
	cA = 1
	aO = cx
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = 1
	bv = aO - f9
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(cz+bv<<(uint(f9)%32)))))
	if kB&64512 != 56320 {
		goto e8
	}
	if uint32(aO) < 2 {
		ap = bv
		goto ae
	}
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(cz+aO<<1-4))))
	if kC&64512 == 55296 {
		goto e9
	}
	ga = bv
fa:
	ap = ga
ae:
	if cA < 2 {
		aq = ap
		goto ad
	}
	if 0 < ap {
		cA = cA - 1
		aO = ap
		goto e7
	}
	aq = ap
ad:
	kD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cB = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if cB < 0 {
		goto fb
	}
	cC = cB >> 5
fc:
	if uint32(cC) <= uint32(aq) {
		X = 65535
		goto i
	}
	kE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cB&2 != 0 {
		goto fd
	}
	cD = kE
fe:
	gb = cD + aq<<1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(gb))))
	if C&63488 != 55296 {
		X = C
		goto i
	}
	if C&1024 == 0 {
		goto ff
	}
	if aq <= 0 {
		X = C
		goto i
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(gb-2))))
	if ge&64512 != 55296 {
		X = C
		goto i
	}
	X = C + ge<<10 - 56613888
i:
	bw = X
fg:
	gf = 0
	if base.B2i32(58 <= uint32(bw-65382))&base.B2i32(base.B2i32(bw != 12539)&base.B2i32(uint32(bw-12449) < 94) == gf) == gf {
		goto fh
	}
	m.StepsLeft = b - 1
	kL = Fn15607(m, c+264)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
fi:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= by {
		goto fj
	}
fk:
	m.StepsLeft = b - 1
	kO = Fn16017(m, d, by+1, l6)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if kO == 0 {
		goto fl
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = kQ
fm:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kR+gk<<2))) = B
	kS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = kS + 1
fl:
	ar = aG + 1
	goto w
eZ:
	cw = kz
	goto e0
e1:
	cx = j
	goto e2
e3:
	cy = cx
	goto e4
e5:
	cz = c + 342
	goto e6
e8:
	ap = bv
	goto ae
e9:
	ga = aO - 2
	goto fa
fb:
	cC = kD
	goto fc
fd:
	cD = c + 342
	goto fe
ff:
	gc = aq + 1
	if gc == cC {
		X = C
		goto i
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(cD+gc<<1))))
	if gd&64512 != 56320 {
		X = C
		goto i
	}
	bw = C<<10 + gd - 56613888
	goto fg
fh:
	kF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if cE < 0 {
		goto fn
	}
	cF = cE >> 5
fo:
	if uint32(cF) <= uint32(j) {
		Y = 65535
		goto j
	}
	kG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cE&2 != 0 {
		goto fp
	}
	cG = kG
fq:
	gg = cG + j<<1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(gg))))
	if D&63488 != 55296 {
		Y = D
		goto j
	}
	if D&1024 == 0 {
		goto fr
	}
	if j <= 0 {
		Y = D
		goto j
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(gg-2))))
	if gj&64512 != 55296 {
		Y = D
		goto j
	}
	Y = D + gj<<10 - 56613888
j:
	bx = Y
fs:
	if base.B2i32(bx == 12539)|base.B2i32(93 < uint32(bx-12449)) == 0 {
		goto ft
	}
	m.StepsLeft = b - 1
	kJ = Fn15607(m, c+264)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if 58 <= uint32(bx-65382) {
		goto fi
	}
	ar = aG
	goto w
fn:
	cF = kF
	goto fo
fp:
	cG = c + 342
	goto fq
fr:
	gh = j + 1
	if gh == cF {
		Y = D
		goto j
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cG+gh<<1))))
	if gi&64512 != 56320 {
		Y = D
		goto j
	}
	bx = D<<10 + gi - 56613888
	goto fs
ft:
	m.StepsLeft = b - 1
	kH = Fn15607(m, W)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ar = aG
	goto w
fj:
	kN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by < kN {
		gk = by
		goto fm
	}
	goto fk
eD:
	kX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB < kX {
		gm = bB
		goto eG
	}
	goto eE
ba:
	if cH <= 0 {
		goto fu
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5+cH<<2-4)))
	gp = k6
fv:
	if l2 <= gp {
		bD = l
		goto bg
	}
	goto bb
fu:
	gp = 0
	goto fv
bc:
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bC < k7 {
		gq = bC
		goto bf
	}
	goto bd
bh:
	gr = 0
	gs = -1
	cJ = bD
	cK = bD<<2 - 4
	aP = cI
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cJ <= ld {
		goto fx
	}
	aQ = 0
fy:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if cL != 0 {
		goto fz
	}
	Z = l2 + aQ
x:
	if Z <= gs {
		aR = aP
		goto y
	}
	if l2 == Z {
		goto fA
	}
fB:
	bE = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= bE {
		goto fC
	}
fD:
	m.StepsLeft = b - 1
	lo = Fn16017(m, l4, bE+1, l6)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if lo == 0 {
		goto fE
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gt = lq
fF:
	lr = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(lr+gt<<2))) = Z
	ls = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ls + 1
fE:
	aR = aP + 1
y:
	cN = 1
	gu = cJ - cN
	if uint32(cN) < uint32(gu+cN) {
		gs = Z
		cJ = gu
		cK = cK - 4
		aP = aR
		goto fw
	}
	as = aR
	goto bi
fx:
	le = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(le+cK)))
	aQ = lf
	goto fy
fz:
	cM = 0
	if aQ < cM {
		Z = cM
		goto x
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if lg <= aQ {
		Z = cM
		goto x
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	li = *(*int32)(unsafe.Add(a, uint32(lh+aQ<<2)))
	Z = li
	goto x
fA:
	if base.B2i32(l5 != gr)&base.B2i32(gr < l2) == 0 {
		aR = aP
		goto y
	}
	m.StepsLeft = b - 1
	lj = Fn18116(m, l1, base.I64_extend_i32_u(l2-1))
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ll = Fn16092(m, l0+460, lj)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if ll == 0 {
		aR = aP
		goto y
	}
	goto fB
fC:
	ln = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bE < ln {
		gt = bE
		goto fF
	}
	goto fD
bj:
	gv = 0
	goto bk
bl:
	m.StepsLeft = b - 1
	lx = Fn16092(m, l0+308, lt)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		aT = as
		goto o
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if 0 < gw {
		goto fG
	}
fH:
	aT = as - 1
	goto o
fG:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gw - 1
	goto fH
bm:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aS - 1
	goto bn
}
func Fn19497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fp, c, fq, fr, bU, fs, ft, X, bV, aD, bW, j, e, Y, bX, aE int32
	var D, E, F, h, bY, fu, q, bZ, r, fv, aF, fw, fx, b0, aG, Z int32
	var b1, b2, aa, b3, b4, b5, aH, b6, b7, b8, s, b9, ca, fy, cb, cc int32
	var cd, ce, cf, cg, fz, ab, ch, ci, fA, cj, fB, fC, fD, fE, fF, fG int32
	var ck, cl, fH, fI, fJ, fK, aI, fL, fM, fN, cm, ac, fO, fP, cn, fQ int32
	var fR, fS, fT, co, fU, ad, cp, cq, fV, cr, fW, fX, fY, fZ, f0, f1 int32
	var cs, ct, f2, f3, cu, cv, f4, f5, G, aJ, aK, aL, f6, f7, cw, aM int32
	var ae, cx, cy, af, cz, cA, cB, aN, cC, cD, cE, t, cF, cG, f8, cH int32
	var cI, cJ, cK, cL, k, aO, aP, cM, aQ, f9, ag, ga, aR, aS, gb, H int32
	var cN, aT, cO, gc, aU, ah, aV, cP, cQ, cR, u, gd, cS, aW, ge, I int32
	var gf, aX, aY, cT, cU, aZ, cV, a0, cW, cX, cY, cZ, c0, J, c1, c2 int32
	var c3, a1, c4, gg, gh, gi, gj, gk, c5, d, gl, c6, gm, gn, gp, gq int32
	var gr, c7, gs, ai, c8, c9, gt, da, gu, gv, gw, gx, gy, gz, db, dc int32
	var gA, gB, dd, n, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, o, gM int32
	var gN, de, a2, gO, df, aj, gP, dg, a3, gQ, dh, ak, a4, di, gR, a5 int32
	var dj, dk, dl, a6, al, dm, gS, dn, do, am, dp, dq, a7, gT, dr, an int32
	var gU, ds, a8, gV, dt, ao, a9, du, gW, ba, dv, dw, dx, bb, ap, dy int32
	var gX, dz, dA, aq, dB, gY, f, dC, gZ, g0, g1, g2, dD, dE, g3, dF int32
	var K, g4, g5, g6, dG, g7, g8, g9, dH, ha, ar, dI, dJ, hb, dK, hc int32
	var hd, he, hf, hg, hh, dL, dM, hi, hj, L, dN, hk, hl, dO, dP, as int32
	var hm, hn, dQ, ho, hp, hq, hr, dR, hs, at, dS, dT, ht, dU, hu, hv int32
	var hw, hx, hy, hz, dV, dW, hA, hB, hC, dX, dY, bc, hD, bd, hE, hF int32
	var hG, dZ, hH, d0, p, d1, be, d2, hI, bf, hJ, d3, hK, hL, hM, hN int32
	var hO, hP, d4, d5, au, d6, hQ, d7, v, d8, bg, d9, ea, eb, hR, bh int32
	var bi, av, hS, hT, hU, hV, bj, ec, hW, bk, ed, hX, ee, hY, w, ef int32
	var bl, eg, eh, hZ, x, h0, ei, ej, i, h1, bm, ek, h2, h3, h4, h5 int32
	var bn, el, h6, h7, h8, h9, ia, ib, em, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, in, io, ip, iq, ir, en, is, eo, N, bo, it, l, iu int32
	var g, iv, ep, iw, ix, iy, y, iz, iA, bp, aw, eq, O, iB, er, iC int32
	var bq, br, iD, bs, bt, iE, P, es, bu, et, iF, bv, ax, eu, ev, bw int32
	var ew, ex, ey, z, iG, ez, bx, iH, Q, iI, by, bz, eA, eB, bA, eC int32
	var bB, eD, eE, eF, eG, eH, R, eI, eJ, S, eK, iJ, bC, bD, iK, bE int32
	var bF, iL, T, eL, bG, eM, iM, bH, ay, eN, eO, bI, eP, eQ, eR, A int32
	var iN, eS, bJ, iO, U, iP, bK, bL, eT, eU, bM, eV, bN, eW, eX, eY int32
	var eZ, e0, V, e1, e2, e3, bO, e4, e5, e6, e7, bP, iQ, iR, e8, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, e9, i0, i1, W, i2, i3, fa, i4, fb int32
	var fc, i5, i6, i7, B, i8, fd, bQ, i9, bR, fe, ja, ff, jb, jc, jd int32
	var je, jf, jg, fg, fh, jh, ji, jj, bS, fi, jk, jl, jm, jn, az, aA int32
	var aB, jo int32
	var jp, fj, jq, fk, bT, jr, fl, aC, js, jt float64
	var C, fm, fn, fo int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fD, fH, fR, fY, f2, gi, gp, gw, gA, gM, gZ, g1, g8, he, hi, hp
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hw, hA, hM, h9, id, ig, im, io, iQ, i0, jd, jh, jm
	fp = m.G0
	c = fp - 832
	m.G0 = c
	fq = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < fq {
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	bU = fr + l1<<4
	fs = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+8)))
	X = l0 + 320
	bV = l2 + 120
	aD = l2 + 8
	bW = 532
	j = l0 + bW
	e = l0 + 524
	Y = c + 14
	bX = c + 656
	aE = c + 632
	D = l1
	E = l7
	F = fs + ft
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = D + 1
	bY = h << 4
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	q = bY + fu
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	r = c + 8
	fv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aF = fv - F
	fw = m.G0
	fx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aG = base.I32_extend16_s(b0)
	if aG < 0 {
		goto C
	}
	Z = aG >> 5
D:
	if F < Z {
		goto E
	}
	b1 = Z
F:
	b2 = 0
	if b2 <= F {
		goto G
	}
	aa = b2
H:
	if b0&17 == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = 11519572
	b9 = c + 12
	ca = j + aa<<1 + 6
K:
	fy = 1
	*(*uint16)(unsafe.Add(a, uint32(b9))) = uint16(fy)
	cb = 0
	cd = cb
	ce = cb
	cf = ca
L:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(fw-16)+12)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l6)))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ab&2 != 0 {
		goto M
	}
	ch = fz
N:
	if ab&17 != 0 {
		goto O
	}
	ci = ch
P:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ab < 0 {
		goto Q
	}
	cj = ab >> 5
R:
	fB = *(*int32)(unsafe.Add(a, uint32(cg)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+20))
	m.StepsLeft = b - 1
	fD = m.T0[fC].(func(*base.Module, int32, int32, int32) int32)(m, cg, ci, cj)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ck < 0 {
		goto S
	}
	cl = ck >> 5
T:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = fF + cl
	m.StepsLeft = b - 1
	fH = Fn15607(m, r)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if bZ == 1 {
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	aI = fJ + fK
	switch bZ - 4 {
	case 0:
		goto U
	case 1:
		goto V
	default:
		az = h
		aA = E
		aB = aI
	}
i:
	jo = *(*int32)(unsafe.Add(a, uint32(l8)))
	if jo <= 0 {
		D = az
		E = aA
		F = aB
		goto B
	}
h:
	m.G0 = c + 832
	m.StepsLeft = b
	return
C:
	Z = fx
	goto D
E:
	b1 = F
	goto F
G:
	aa = b1
	goto H
W:
	if uint32(s) <= 1023 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	cc = 65512
Y:
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(cc)
	cd = s
	ce = aH
	cf = aH
	goto L
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = 11519572
	b5 = c + 12
	aH = b4 + aa<<1
	b6 = Z - aa
	if aF < b6 {
		goto Z
	}
	b7 = b6
aa:
	b8 = 0
	if b8 <= aF {
		goto ab
	}
	s = b8
ac:
	if 0 <= s {
		goto W
	}
	b9 = b5
	ca = aH
	goto K
I:
	if aG&2 != 0 {
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b3 != 0 {
		b4 = b3
		goto k
	}
	goto J
ad:
	b4 = l0 + 538
	goto k
Z:
	b7 = aF
	goto aa
ab:
	s = b7
	goto ac
X:
	cc = s<<5 | 8
	goto Y
M:
	ch = Y
	goto N
O:
	ci = 0
	goto P
Q:
	cj = fA
	goto R
a:
	m.StepsLeft = b
	return
S:
	cl = fG
	goto T
b:
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if h < cv {
		goto ae
	}
	bS = h
af:
	fi = jj + bS<<4
	jk = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(fi)+8)))
	m.StepsLeft = b - 1
	jm = Fn15607(m, c+768)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	az = bS
	aA = 0
	aB = jk + jl
	goto i
d:
	W = c + 8
	i2 = 123
	*(*uint16)(unsafe.Add(a, uint32(W)+6)) = uint16(i2)
	i3 = 34
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(i3)
	*(*int32)(unsafe.Add(a, uint32(W))) = 11519572
	fa = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+776))
	fb = int32(*(*int16)(unsafe.Add(a, uint32(c)+772)))
	if fb < fa {
		goto ag
	}
	fc = fb >> 5
ah:
	m.StepsLeft = b - 1
	i5 = Fn15645(m, W, c+768, fa, fc)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	i7 = 125
	*(*uint16)(unsafe.Add(a, uint32(c)+704)) = uint16(i7)
	m.StepsLeft = b - 1
	B = Fn15588(m, i5, c+704, 0, 1)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	bQ = base.I32_extend16_s(fd)
	if fd&17 != 0 {
		bR = 0
		goto l
	}
	if bQ&2 != 0 {
		goto ai
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bR = i9
l:
	fe = *(*int32)(unsafe.Add(a, uint32(l6)))
	ja = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bQ < 0 {
		goto aj
	}
	ff = bQ >> 5
ak:
	jb = *(*int32)(unsafe.Add(a, uint32(fe)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+20))
	m.StepsLeft = b - 1
	jd = m.T0[jc].(func(*base.Module, int32, int32, int32) int32)(m, fe, bR, ff)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fg = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if fg < 0 {
		goto al
	}
	fh = fg >> 5
am:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = jf + fh
	m.StepsLeft = b - 1
	jh = Fn15607(m, W)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l8))) = e9
	m.StepsLeft = b - 1
	i0 = Fn15607(m, c+768)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto h
n:
	e9 = 1
	goto m
an:
	iX = *(*int32)(unsafe.Add(a, uint32(as)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	m.StepsLeft = b - 1
	m.T0[iY].(func(*base.Module, int32))(m, as)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	iU = *(*int32)(unsafe.Add(a, uint32(ac)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	m.StepsLeft = b - 1
	m.T0[iV].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+bY)+12))
	f4 = int32(*(*int16)(unsafe.Add(a, uint32(q)+10)))
	f5 = *(*int32)(unsafe.Add(a, uint32(q)))
	G = c + 768
	aJ = cu + D<<4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+36)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+40))))
	f6 = m.G0
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aM = base.I32_extend16_s(cw)
	if aM < 0 {
		goto ap
	}
	ae = aM >> 5
aq:
	if aK < ae {
		goto ar
	}
	cx = ae
as:
	cy = 0
	if cy <= aK {
		goto at
	}
	af = cy
au:
	if cw&17 == 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(G))) = 11519572
	cF = c + 772
	cG = j + af<<1 + 6
ax:
	f8 = 1
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(f8)
	cH = 0
	cJ = cH
	cK = cH
	cL = cG
ay:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(f6-16)+12)) = cL
	if l4 != 0 {
		goto az
	}
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(aJ+42))))
	if base.B2i32(a1 < 0)|base.B2i32(l5 <= a1) != 0 {
		goto d
	}
	if l3 != 0 {
		c5 = a1
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	gg = *(*int32)(unsafe.Add(a, uint32(c4)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	m.StepsLeft = b - 1
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, c4, 43788854, 4)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = gk + 4
	goto b
U:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+184)))
	if fL != 0 {
		goto aA
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if cm == 0 {
		goto aB
	}
	cn = cm
aC:
	fQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11519572
	m.StepsLeft = b - 1
	fR = Fn16874(m, cn, aD, c+8, l8)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l8)))
	if fT <= 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	f2 = Fn15607(m, c+8)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	az = h
	aA = E
	aB = aI
	goto i
aA:
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	m.StepsLeft = b - 1
	Fn19499(m, l6, fM, aD, bV, l8)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	az = h
	aA = E
	aB = aI
	goto i
aB:
	m.StepsLeft = b - 1
	ac = Fn17931(m, X, l8)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = ac
	fP = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < fP {
		goto ao
	}
	cn = ac
	goto aC
aD:
	co = *(*int32)(unsafe.Add(a, uint32(l6)))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ad&2 != 0 {
		goto aF
	}
	cp = fU
aG:
	if ad&17 != 0 {
		goto aH
	}
	cq = cp
aI:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ad < 0 {
		goto aJ
	}
	cr = ad >> 5
aK:
	fW = *(*int32)(unsafe.Add(a, uint32(co)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+20))
	m.StepsLeft = b - 1
	fY = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, co, cq, cr)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cs = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if cs < 0 {
		goto aL
	}
	ct = cs >> 5
aM:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = f0 + ct
	goto aE
aF:
	cp = Y
	goto aG
aH:
	cq = 0
	goto aI
aJ:
	cr = fV
	goto aK
aL:
	ct = f1
	goto aM
ap:
	ae = f7
	goto aq
ar:
	cx = aK
	goto as
at:
	af = cx
	goto au
aN:
	if uint32(t) <= 1023 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = t
	cI = 65512
aP:
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(cI)
	cJ = t
	cK = aN
	cL = aN
	goto ay
p:
	*(*int32)(unsafe.Add(a, uint32(G))) = 11519572
	cB = c + 772
	aN = cA + af<<1
	cC = ae - af
	if aL < cC {
		goto aQ
	}
	cD = cC
aR:
	cE = 0
	if cE <= aL {
		goto aS
	}
	t = cE
aT:
	if 0 <= t {
		goto aN
	}
	cF = cB
	cG = aN
	goto ax
av:
	if aM&2 != 0 {
		goto aU
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cz != 0 {
		cA = cz
		goto p
	}
	goto aw
aU:
	cA = l0 + 538
	goto p
aQ:
	cD = aL
	goto aR
aS:
	t = cD
	goto aT
aO:
	cI = t<<5 | 8
	goto aP
o:
	d = l3 + c5*96
	if l2 == 0 {
		goto q
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if gl != h {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	jp = *(*float64)(unsafe.Add(a, uint32(l2)+104))
	if base.F64_eq(jp, float64(0)) != 0 {
		goto aV
	}
	gn = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(gn)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11519572
	m.StepsLeft = b - 1
	gp = Fn16874(m, c6, d, c+8, l8)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l8)))
	if gr <= 0 {
		goto aW
	}
aX:
	m.StepsLeft = b - 1
	gA = Fn15607(m, c+8)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto b
aY:
	if l3 == 0 {
		goto d
	}
	c5 = aO
	goto o
az:
	if l5 <= 0 {
		goto d
	}
	k = l4
	aO = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(k+4))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+772)))
	if cM&1 != 0 {
		goto a0
	}
	aQ = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aP < aQ {
		goto a1
	}
	ag = aP >> 5
a2:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+784))
	aR = base.I32_extend16_s(cM)
	if aR&2 != 0 {
		goto a3
	}
	aS = ga
a4:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+776))
	if aR < 0 {
		goto a5
	}
	H = aR >> 5
a6:
	cN = 0
	if cN < H {
		goto a7
	}
	aT = cN
a8:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if cO&1 != 0 {
		J = 255
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = base.I32_extend16_s(cO)
	if aU < 0 {
		goto a9
	}
	ah = aU >> 5
ba:
	if aQ < ah {
		goto bb
	}
	aV = ah
bc:
	cP = ah - aV
	if ag < cP {
		goto bd
	}
	cQ = cP
be:
	cR = 0
	if cR <= ag {
		goto bf
	}
	u = cR
bg:
	if aS == 0 {
		goto bh
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cS = H >> 31 & H << 1
	aW = aS + cS
	if aT < 0 {
		goto bi
	}
	I = aT
bj:
	gf = base.B2i32(u < I)
	aX = base.B2i32(I < u) - gf
	if u < I {
		goto bk
	}
	aY = I
bl:
	if aY <= 0 {
		J = aX
		goto e
	}
	if aU&2 != 0 {
		goto bm
	}
	cT = gd
bn:
	cU = aV<<1 + cT
	if cU == aW {
		J = aX
		goto e
	}
	aZ = cU
	cV = aY + 1
	a0 = aW
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if cW == cX {
		goto bp
	}
	J = int32(uint32(cW-cX)>>15) | 1
e:
	c1 = base.I32_extend8_s(J)
bq:
	c2 = c1
br:
	if c2 == 0 {
		goto aY
	}
	c3 = aO + 1
	if l5 != c3 {
		k = k - -64
		aO = c3
		goto aZ
	}
	goto d
a0:
	c2 = (aP ^ -1) & 1
	goto br
a1:
	ag = f9
	goto a2
a3:
	aS = c + 774
	goto a4
a5:
	H = gb
	goto a6
a7:
	aT = H
	goto a8
a9:
	ah = gc
	goto ba
bb:
	aV = aQ
	goto bc
bd:
	cQ = ag
	goto be
bf:
	u = cQ
	goto bg
bh:
	c1 = base.I32_extend8_s(base.B2i32(u != 0))
	goto bq
bi:
	m.StepsLeft = b - 1
	ge = Fn15534(m, aW+cS)
	a = m.M
	b = m.StepsLeft
	I = ge
	goto bj
bk:
	aY = u
	goto bl
bm:
	cT = k + 6
	goto bn
bp:
	cY = 2
	cZ = 1
	c0 = cV - cZ
	if cZ < c0 {
		aZ = aZ + cY
		cV = c0
		a0 = a0 + cY
		goto bo
	}
	J = aX
	goto e
q:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if dd == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	n = Fn15723(m, dd, h)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	gD = Fn15498(m, n, 43709508, 43788804, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	gF = Fn15498(m, n, 43709508, 43762704, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	gH = Fn15498(m, n, 43709508, 43747544, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	gJ = Fn15498(m, n, 43709508, 43762752, 0)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ == 0 {
		goto bs
	}
r:
	gL = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+708)) = uint16(gL)
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 11519572
	o = c + 704
	m.StepsLeft = b - 1
	gM = Fn16874(m, n, d, o, l8)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	de = 123
	a2 = 0
	gO = *(*int32)(unsafe.Add(a, uint32(c)+712))
	df = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if df < a2 {
		goto bt
	}
	aj = df >> 5
bu:
	gP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dg&2 != 0 {
		goto bv
	}
	a3 = gP
bw:
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dh = base.I32_extend16_s(dg)
	if dh < 0 {
		goto bx
	}
	ak = dh >> 5
by:
	if a2 < ak {
		goto bz
	}
	a4 = ak
bA:
	di = 0
	gR = m.G0
	a5 = gR - 16
	m.G0 = a5
	*(*uint16)(unsafe.Add(a, uint32(a5)+14)) = uint16(de)
	dj = ak - a4
	if aj < dj {
		goto bB
	}
	dk = dj
bC:
	dl = 0
	if dl <= aj {
		goto bD
	}
	a6 = dl
bE:
	if a6 <= 0 {
		am = di
		goto s
	}
	al = a3 + a4<<1
	dm = a6 << 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if de == gS {
		goto bG
	}
	dn = 2
	do = dm - dn
	if do != 0 {
		al = al + dn
		dm = do
		goto bF
	}
	am = di
s:
	m.G0 = a5 + 16
	if am != 0 {
		goto bH
	}
	dp = -1
bI:
	if dp < 0 {
		goto bJ
	}
bK:
	f = c + 8
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+161)) = uint8(dC)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(f))) = 43709416
	*(*int32)(unsafe.Add(a, uint32(f))) = 43788704
	m.StepsLeft = b - 1
	gZ = Fn15943(m, c+328, X)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g1 = Fn18015(m, c+bW, l8)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+13)) = C
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(aE))) = C
	*(*int64)(unsafe.Add(a, uint32(bX))) = C
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = f
	dD = 43789056
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = dD
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+360))
	g3 = m.G0
	dF = 16
	K = g3 - dF
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c + 169
	m.StepsLeft = b - 1
	Fn16688(m, K+8, dE, dE)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + dF
	g4 = *(*int32)(unsafe.Add(a, uint32(f)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+40))
	m.StepsLeft = b - 1
	m.T0[g5].(func(*base.Module, int32, int32, int32))(m, f, c+704, l8)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dG = 0
	m.StepsLeft = b - 1
	Fn19497(m, f, dG, dG, l3, l4, l5, l6, E, l8)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g8 = Fn19477(m, f)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
bL:
	m.StepsLeft = b - 1
	hi = Fn15607(m, c+704)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto b
aV:
	m.StepsLeft = b - 1
	Fn19499(m, l6, c6, aD, bV, l8)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto b
aW:
	c7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ai&2 != 0 {
		goto bM
	}
	c8 = gs
bN:
	if ai&17 != 0 {
		goto bO
	}
	c9 = c8
bP:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai < 0 {
		goto bQ
	}
	da = ai >> 5
bR:
	gu = *(*int32)(unsafe.Add(a, uint32(c7)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+20))
	m.StepsLeft = b - 1
	gw = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, c7, c9, da)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if db < 0 {
		goto bS
	}
	dc = db >> 5
bT:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = gy + dc
	goto aX
bM:
	c8 = Y
	goto bN
bO:
	c9 = 0
	goto bP
bQ:
	da = gt
	goto bR
bS:
	dc = gz
	goto bT
bs:
	m.StepsLeft = b - 1
	Fn19500(m, l6, n, d, l8)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto b
j:
	if uint32(f5-5) < 2 {
		goto bU
	}
	L = 0
bV:
	if L != 0 {
		goto bW
	}
bX:
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	if uint64(fm) < 6 {
		goto bY
	}
	dO = 0
bZ:
	if dO&1 != 0 {
		goto b0
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if hC == 0 {
		goto b1
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if hF != 3 {
		goto b2
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ != 0 {
		goto b3
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l8)))
	if hH <= 0 {
		goto b4
	}
b5:
	d0 = d + 28
b6:
	p = d0
b7:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	be = base.I32_extend16_s(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if d1&17 != 0 {
		bf = 0
		goto t
	}
	if be&2 != 0 {
		bf = p + 6
		goto t
	}
	hI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bf = hI
t:
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if be < 0 {
		goto b8
	}
	d3 = be >> 5
b9:
	hK = *(*int32)(unsafe.Add(a, uint32(d2)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+20))
	m.StepsLeft = b - 1
	hM = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, d2, bf, d3)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if d4 < 0 {
		goto ca
	}
	d5 = d4 >> 5
cb:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hO + d5
	goto b
u:
	dH = *(*int32)(unsafe.Add(a, uint32(l6)))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+720))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if ar&2 != 0 {
		goto cc
	}
	dI = ha
cd:
	if ar&17 != 0 {
		goto ce
	}
	dJ = dI
cf:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if ar < 0 {
		goto cg
	}
	dK = ar >> 5
ch:
	hc = *(*int32)(unsafe.Add(a, uint32(dH)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+20))
	m.StepsLeft = b - 1
	he = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, dH, dJ, dK)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+712))
	dL = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if dL < 0 {
		goto ci
	}
	dM = dL >> 5
cj:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hg + dM
	goto bL
bt:
	aj = gO
	goto bu
bv:
	a3 = c + 710
	goto bw
bx:
	ak = gQ
	goto by
bz:
	a4 = a2
	goto bA
bB:
	dk = aj
	goto bC
bD:
	a6 = dk
	goto bE
bG:
	am = al
	goto s
bH:
	dp = (am - a3) >> 1
	goto bI
bJ:
	dq = 39
	a7 = 0
	gT = *(*int32)(unsafe.Add(a, uint32(c)+712))
	dr = int32(*(*int16)(unsafe.Add(a, uint32(c)+708)))
	if dr < a7 {
		goto ck
	}
	an = dr >> 5
cl:
	gU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if ds&2 != 0 {
		goto cm
	}
	a8 = gU
cn:
	gV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dt = base.I32_extend16_s(ds)
	if dt < 0 {
		goto co
	}
	ao = dt >> 5
cp:
	if a7 < ao {
		goto cq
	}
	a9 = ao
cr:
	du = 0
	gW = m.G0
	ba = gW - 16
	m.G0 = ba
	*(*uint16)(unsafe.Add(a, uint32(ba)+14)) = uint16(dq)
	dv = ao - a9
	if an < dv {
		goto cs
	}
	dw = dv
ct:
	dx = 0
	if dx <= an {
		goto cu
	}
	bb = dx
cv:
	if bb <= 0 {
		aq = du
		goto v
	}
	ap = a8 + a9<<1
	dy = bb << 1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if dq == gX {
		goto cx
	}
	dz = 2
	dA = dy - dz
	if dA != 0 {
		ap = ap + dz
		dy = dA
		goto cw
	}
	aq = du
v:
	m.G0 = ba + 16
	if aq != 0 {
		goto cy
	}
	dB = -1
cz:
	if dB < 0 {
		goto u
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if gY == 1 {
		goto u
	}
	goto bK
ck:
	an = gT
	goto cl
cm:
	a8 = c + 710
	goto cn
co:
	ao = gV
	goto cp
cq:
	a9 = a7
	goto cr
cs:
	dw = an
	goto ct
cu:
	bb = dw
	goto cv
cx:
	aq = ap
	goto v
cy:
	dB = (aq - a8) >> 1
	goto cz
cc:
	dI = c + 710
	goto cd
ce:
	dJ = 0
	goto cf
cg:
	dK = hb
	goto ch
ci:
	dM = hh
	goto cj
w:
	au = D + 3
	if L == 2 {
		goto cA
	}
	switch L - 3 {
	case 0, 2:
		goto cB
	case 1:
		goto cC
	default:
		e9 = 5
		goto m
	}
bU:
	L = f4
	goto bV
bW:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if dN == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	hk = Fn15723(m, dN, h)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		goto w
	}
	goto bX
bY:
	dO = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(fm<<3) % 64)))
	goto bZ
b0:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if dP == 0 {
		goto cD
	}
	dQ = dP
cE:
	ho = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11519572
	m.StepsLeft = b - 1
	hp = Fn16874(m, dQ, d, c+8, l8)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l8)))
	if hr <= 0 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	hA = Fn15607(m, c+8)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto b
cD:
	m.StepsLeft = b - 1
	as = Fn17931(m, X, l8)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = as
	hn = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < hn {
		goto an
	}
	dQ = as
	goto cE
cF:
	dR = *(*int32)(unsafe.Add(a, uint32(l6)))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if at&2 != 0 {
		goto cH
	}
	dS = hs
cI:
	if at&17 != 0 {
		goto cJ
	}
	dT = dS
cK:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at < 0 {
		goto cL
	}
	dU = at >> 5
cM:
	hu = *(*int32)(unsafe.Add(a, uint32(dR)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	m.StepsLeft = b - 1
	hw = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, dR, dT, dU)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if dV < 0 {
		goto cN
	}
	dW = dV >> 5
cO:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hy + dW
	goto cG
cH:
	dS = Y
	goto cI
cJ:
	dT = 0
	goto cK
cL:
	dU = ht
	goto cM
cN:
	dW = hz
	goto cO
b1:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	if dX != 0 {
		bd = dX
		goto x
	}
	dY = 3
	m.StepsLeft = b - 1
	bc = Fn19442(m, dY, dY, X)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = bc
	if bc != 0 {
		bd = bc
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	bd = 0
x:
	m.StepsLeft = b - 1
	Fn19500(m, l6, bd, d, l8)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	goto b
b2:
	hG = *(*int32)(unsafe.Add(a, uint32(l8)))
	if hG <= 0 {
		goto cP
	}
cQ:
	p = d + 28
	goto b7
cP:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto cQ
b3:
	d0 = dZ
	goto b6
b4:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto b5
b8:
	d3 = hJ
	goto b9
ca:
	d5 = hP
	goto cb
cA:
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	if uint64(fn) < 6 {
		goto cR
	}
	d6 = 0
cS:
	if d6&1 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	fj = Fn16981(m, d, l8)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	v = D + 5
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+v<<4)+12))
	if v < d8 {
		goto cT
	}
	bg = v
cU:
	d9 = bg + 1
	ea = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if ea <= d9 {
		x = v
		goto c
	}
	eb = d7 + d9<<4
	hR = *(*int32)(unsafe.Add(a, uint32(eb)))
	if hR == 6 {
		x = v
		goto c
	}
	bh = v
	bi = bg
	av = eb
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(av)))
	switch hS - 12 {
	case 0:
		goto cW
	case 1:
		goto cX
	default:
		fk = float64(-1.23456789e+08)
	}
cY:
	bT = fk
cZ:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ec = *(*int32)(unsafe.Add(a, uint32(bj+bi<<4+36)))
	hW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	if bk < 0 {
		goto c0
	}
	ed = bk >> 5
c1:
	if uint32(ed) <= uint32(ec) {
		goto y
	}
	hX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bk&2 != 0 {
		goto c2
	}
	ee = hX
c3:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<1+ee))))
	if hY != 60 {
		goto y
	}
	if base.F64_gt(fj, bT) != 0 {
		goto z
	}
	x = bh
c:
	m.StepsLeft = b - 1
	Fn19501(m, l0, x, 0, l3, l4, l5, l6, l8)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto b
cR:
	d6 = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(fn<<3) % 64)))
	goto cS
cT:
	bg = d8
	goto cU
c4:
	x = w
	goto c
cX:
	hU = *(*int32)(unsafe.Add(a, uint32(e)+88))
	hV = int32(*(*int16)(unsafe.Add(a, uint32(av)+10)))
	jq = *(*float64)(unsafe.Add(a, uint32(hU+hV<<3)))
	fk = jq
	goto cY
cW:
	hT = int32(*(*int16)(unsafe.Add(a, uint32(av)+10)))
	bT = base.F64_convert_i32_s(hT)
	goto cZ
z:
	w = bi + 3
	ef = *(*int32)(unsafe.Add(a, uint32(bj+w<<4)+12))
	if w < ef {
		goto c5
	}
	bl = w
c6:
	eg = bl + 1
	if ea <= eg {
		x = w
		goto c
	}
	eh = bj + eg<<4
	hZ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if hZ != 6 {
		bh = w
		bi = bl
		av = eh
		goto cV
	}
	goto c4
y:
	if base.F64_ge(fj, bT) == 0 {
		x = bh
		goto c
	}
	goto z
c0:
	ed = hW
	goto c1
c2:
	ee = l0 + 538
	goto c3
c5:
	bl = ef
	goto c6
cC:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if iq != 3 {
		goto c7
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if en != 0 {
		goto c8
	}
	is = *(*int32)(unsafe.Add(a, uint32(l8)))
	if is <= 0 {
		goto c9
	}
da:
	eo = d + 28
db:
	N = eo
dc:
	bo = 0
	it = m.G0
	l = it - 80
	m.G0 = l
	iu = *(*int32)(unsafe.Add(a, uint32(l8)))
	if iu <= bo {
		goto dd
	}
	e8 = bo
de:
	m.G0 = l + 80
	m.StepsLeft = b - 1
	Fn19501(m, l0, e8, 0, l3, l4, l5, l6, l8)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto b
cB:
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(d)+24)))
	if uint64(fo) < 6 {
		goto df
	}
	ei = 0
dg:
	if ei&1 == 0 {
		goto n
	}
	if L == 3 {
		goto dh
	}
	ej = 680
di:
	i = c + 8
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	bm = h1 + au<<4
	ek = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ek&-2 == 12 {
		goto dj
	}
	fl = float64(0)
dk:
	aC = fl
dl:
	h5 = m.G0
	bn = h5 - 96
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c + 768
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	m.StepsLeft = b - 1
	el = Fn16970(m, c+16)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+184)) = uint8(h7)
	h8 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+124)) = uint16(h8)
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 11519572
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = 4294967295
	*(*float64)(unsafe.Add(a, uint32(i)+104)) = aC
	if base.F64_eq(aC, float64(0)) != 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	js = Fn16981(m, d, l8)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	em = Fn16971(m, bn, base.F64_sub(js, aC))
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	id = Fn16974(m, el, em)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ig = Fn16977(m, em)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
dn:
	m.G0 = bn + 96
	m.StepsLeft = b - 1
	jt = Fn16981(m, d, l8)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ij = Fn18038(m, e, au, l0+ej, i, jt, l8)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19501(m, l0, ij, i, l3, l4, l5, l6, l8)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	im = Fn15607(m, c+128)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	io = Fn16977(m, c+16)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto b
df:
	ei = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(fo<<3) % 64)))
	goto dg
dh:
	ej = 664
	goto di
dj:
	if ek != 12 {
		h3 = *(*int32)(unsafe.Add(a, uint32(e)+88))
		h4 = int32(*(*int16)(unsafe.Add(a, uint32(bm)+10)))
		jr = *(*float64)(unsafe.Add(a, uint32(h3+h4<<3)))
		fl = jr
		goto dk
	}
	h2 = int32(*(*int16)(unsafe.Add(a, uint32(bm)+10)))
	aC = base.F64_convert_i32_s(h2)
	goto dl
dm:
	m.StepsLeft = b - 1
	h9 = Fn16974(m, el, d)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto dn
c7:
	ir = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ir <= 0 {
		goto do
	}
dp:
	N = d + 28
	goto dc
do:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto dp
c8:
	eo = en
	goto db
c9:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto da
dd:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 43762740
	g = l + 16
	iv = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	ep = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ep == 0 {
		goto dq
	}
	ix = 168
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ep
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ix)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 5
dr:
	iy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iy
	y = l0 + 532
	iz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	iA = *(*int32)(unsafe.Add(a, uint32(e)+80))
	bp = au
	aw = bo
	eq = iz
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = eq + bp<<4
	iB = *(*int32)(unsafe.Add(a, uint32(O)))
	if iB == 6 {
		bP = aw
		goto A
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if er&1 != 0 {
		goto dt
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(O)+8)))
	iD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bs = base.I32_extend16_s(er)
	if bs&2 != 0 {
		goto du
	}
	bt = iD
dv:
	iE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bs < 0 {
		goto dw
	}
	P = bs >> 5
dx:
	es = 0
	if es < P {
		goto dy
	}
	bu = es
dz:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if et&1 != 0 {
		R = 255
		goto f
	}
	iF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bv = base.I32_extend16_s(et)
	if bv < 0 {
		goto dA
	}
	ax = bv >> 5
dB:
	if bq < ax {
		goto dC
	}
	eu = ax
dD:
	ev = 0
	if ev <= bq {
		goto dE
	}
	bw = ev
dF:
	ew = ax - bw
	if br < ew {
		goto dG
	}
	ex = ew
dH:
	ey = 0
	if ey <= br {
		goto dI
	}
	z = ey
dJ:
	if bt == 0 {
		goto dK
	}
	iG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ez = P >> 31 & P << 1
	bx = bt + ez
	if bu < 0 {
		goto dL
	}
	Q = bu
dM:
	iI = base.B2i32(z < Q)
	by = base.B2i32(Q < z) - iI
	if z < Q {
		goto dN
	}
	bz = Q
dO:
	if bz <= 0 {
		R = by
		goto f
	}
	if bv&2 != 0 {
		goto dP
	}
	eA = iG
dQ:
	eB = bw<<1 + eA
	if eB == bx {
		R = by
		goto f
	}
	bA = eB
	eC = bz + 1
	bB = bx
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if eD == eE {
		goto dS
	}
	R = int32(uint32(eD-eE)>>15) | 1
f:
	eI = base.I32_extend8_s(R)
dT:
	eJ = eI
dU:
	S = bp + 1
	if eJ == 0 {
		goto dV
	}
	if aw == 0 {
		goto dW
	}
	bO = aw
dX:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+S<<4)+12))
	if S < e5 {
		goto dY
	}
	e6 = S
dZ:
	e7 = e6 + 1
	if e7 < iA {
		bp = e7
		aw = bO
		eq = e4
		goto ds
	}
	bP = bO
A:
	m.StepsLeft = b - 1
	iQ = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	e8 = bP
	goto de
dq:
	iw = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(iw)
	goto dr
dt:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	eJ = (iC ^ -1) & 1
	goto dU
du:
	bt = N + 6
	goto dv
dw:
	P = iE
	goto dx
dy:
	bu = P
	goto dz
dA:
	ax = iF
	goto dB
dC:
	eu = bq
	goto dD
dE:
	bw = eu
	goto dF
dG:
	ex = br
	goto dH
dI:
	z = ex
	goto dJ
dK:
	eI = base.I32_extend8_s(base.B2i32(z != 0))
	goto dT
dL:
	m.StepsLeft = b - 1
	iH = Fn15534(m, bx+ez)
	a = m.M
	b = m.StepsLeft
	Q = iH
	goto dM
dN:
	bz = z
	goto dO
dP:
	eA = l0 + 538
	goto dQ
dS:
	eF = 2
	eG = 1
	eH = eC - eG
	if eG < eH {
		bA = bA + eF
		eC = eH
		bB = bB + eF
		goto dR
	}
	R = by
	goto f
dV:
	bP = S
	goto A
dW:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if eK&1 != 0 {
		goto d0
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(O)+8)))
	iK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bE = base.I32_extend16_s(eK)
	if bE&2 != 0 {
		goto d1
	}
	bF = iK
d2:
	iL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bE < 0 {
		goto d3
	}
	T = bE >> 5
d4:
	eL = 0
	if eL < T {
		goto d5
	}
	bG = eL
d6:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if eM&1 != 0 {
		V = 255
		goto g
	}
	iM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = base.I32_extend16_s(eM)
	if bH < 0 {
		goto d7
	}
	ay = bH >> 5
d8:
	if bC < ay {
		goto d9
	}
	eN = ay
ea:
	eO = 0
	if eO <= bC {
		goto eb
	}
	bI = eO
ec:
	eP = ay - bI
	if bD < eP {
		goto ed
	}
	eQ = eP
ee:
	eR = 0
	if eR <= bD {
		goto ef
	}
	A = eR
eg:
	if bF == 0 {
		goto eh
	}
	iN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eS = T >> 31 & T << 1
	bJ = bF + eS
	if bG < 0 {
		goto ei
	}
	U = bG
ej:
	iP = base.B2i32(A < U)
	bK = base.B2i32(U < A) - iP
	if A < U {
		goto ek
	}
	bL = U
el:
	if bL <= 0 {
		V = bK
		goto g
	}
	if bH&2 != 0 {
		goto em
	}
	eT = iN
en:
	eU = bI<<1 + eT
	if eU == bJ {
		V = bK
		goto g
	}
	bM = eU
	eV = bL + 1
	bN = bJ
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if eW == eX {
		goto ep
	}
	V = int32(uint32(eW-eX)>>15) | 1
g:
	e1 = base.I32_extend8_s(V)
eq:
	e2 = e1
er:
	if e2 != 0 {
		goto es
	}
	e3 = S
et:
	bO = e3
	goto dX
d0:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	e2 = (iJ ^ -1) & 1
	goto er
d1:
	bF = l + 22
	goto d2
d3:
	T = iL
	goto d4
d5:
	bG = T
	goto d6
d7:
	ay = iM
	goto d8
d9:
	eN = bC
	goto ea
eb:
	bI = eN
	goto ec
ed:
	eQ = bD
	goto ee
ef:
	A = eQ
	goto eg
eh:
	e1 = base.I32_extend8_s(base.B2i32(A != 0))
	goto eq
ei:
	m.StepsLeft = b - 1
	iO = Fn15534(m, bJ+eS)
	a = m.M
	b = m.StepsLeft
	U = iO
	goto ej
ek:
	bL = A
	goto el
em:
	eT = l0 + 538
	goto en
ep:
	eY = 2
	eZ = 1
	e0 = eV - eZ
	if eZ < e0 {
		bM = bM + eY
		eV = e0
		bN = bN + eY
		goto eo
	}
	V = bK
	goto g
es:
	e3 = 0
	goto et
dY:
	e6 = e5
	goto dZ
ag:
	fc = i4
	goto ah
ai:
	bR = B + 6
	goto l
aj:
	ff = ja
	goto ak
al:
	fh = jg
	goto am
ae:
	bS = cv
	goto af
}
func Fn19501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, b, aB, aC, aD, aE, F, G, aF, aG, H, i, t, d, u, I int32
	var f, J, j, k, K, L, aH, aI, aJ, N, aK, O, P, aL, aM, Q int32
	var l, aN, aO, R, S, v, aP, T, aQ, U, V, aR, aS, aT, aU, aV int32
	var W, aW, aX, X, Y, w, Z, aY, aZ, aa, a0, ab, ac, a1, n, a2 int32
	var a3, o, ad, a4, ae, p, a5, af, x, a6, ag, q, y, ah, a7, z int32
	var ai, aj, ak, A, r, al, a8, am, an, s, ao, a9, ap, ba, bb, g int32
	var bc, aq, ar, bd, as, h, be, bf, bg, bh, B, at, au, bi, bj, bk int32
	var C, bl, bm, bn, bo, bp, av, D, aw, bq, E, br, ax, bs, bt, bu int32
	var bv, bw, bx, ay, az, by, bz, bA, bB, bC int32
	var e int64
	_, _, _, _, _, _, _, _, _, _ = aH, aL, aR, aW, a2, ba, bm, bo, bu, by
	aA = m.G0
	b = aA - 896
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < aB {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aC != 1 {
		goto g
	}
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+764)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = 11519572
	F = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	G = F + l1<<4
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(G)+8)))
	H = l0 + 320
	i = l0 + 532
	t = l1
	d = aF + aG
	u = F
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = 1
	f = t + I
	J = f << 4
	j = u + J
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	switch K - I {
	case 0:
		goto h
	case 1, 3:
		goto i
	default:
		ab = f
		ac = d
	case 4:
		goto j
	}
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	t = ab
	d = ac
	u = a1
	goto c
l:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = c - 1
	m.T0[bB].(func(*base.Module, int32))(m, l)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 896
	m.StepsLeft = c
	return
g:
	m.StepsLeft = c - 1
	Fn19497(m, l0, l1, l2, l3, l4, l5, l6, 0, l7)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
h:
	n = b + 760
	m.StepsLeft = c - 1
	a2 = Fn15645(m, n, i, d, k-d)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = 0
	ad = 123
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+768))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(b)+764)))
	if ae < o {
		goto m
	}
	p = ae >> 5
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if af&2 != 0 {
		goto o
	}
	x = a5
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = base.I32_extend16_s(af)
	if ag < 0 {
		goto q
	}
	q = ag >> 5
r:
	if o < q {
		goto s
	}
	y = q
t:
	ah = 0
	a7 = m.G0
	z = a7 - 16
	m.G0 = z
	*(*uint16)(unsafe.Add(a, uint32(z)+14)) = uint16(ad)
	ai = q - y
	if p < ai {
		goto u
	}
	aj = ai
v:
	ak = 0
	if ak <= p {
		goto w
	}
	A = ak
x:
	if A <= 0 {
		s = ah
		goto d
	}
	r = x + y<<1
	al = A << 1
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ad == a8 {
		goto z
	}
	am = 2
	an = al - am
	if an != 0 {
		r = r + am
		al = an
		goto y
	}
	s = ah
d:
	m.G0 = z + 16
	if s != 0 {
		goto A
	}
	ao = -1
B:
	if 0 <= ao {
		goto C
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+764)))
	D = base.I32_extend16_s(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l6)))
	if av&17 != 0 {
		E = o
		goto e
	}
	if D&2 != 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+776))
	E = bq
e:
	br = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if D < 0 {
		goto E
	}
	ax = D >> 5
F:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	m.StepsLeft = c - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, aw, E, ax)
	a = m.M
	c = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+768))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(b)+764)))
	if ay < 0 {
		goto G
	}
	az = ay >> 5
H:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bw + az
I:
	m.StepsLeft = c - 1
	by = Fn15607(m, b+760)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
j:
	W = b + 760
	m.StepsLeft = c - 1
	aW = Fn15645(m, W, i, d, k-d)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	Y = *(*int32)(unsafe.Add(a, uint32(X+J)+12))
	if f < Y {
		goto J
	}
	w = f
K:
	Z = X + w<<4
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+8)))
	aa = aY + aZ
	m.StepsLeft = c - 1
	Fn18032(m, i, k, aa, W)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = w
	ac = aa
	goto k
i:
	L = b + 760
	m.StepsLeft = c - 1
	aH = Fn15645(m, L, i, d, k-d)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if K != 4 {
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+184)))
	if aJ != 0 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if Q == 0 {
		goto M
	}
	R = Q
N:
	S = b + 760
	m.StepsLeft = c - 1
	v = Fn16874(m, R, l2+8, S, l7)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	T = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if U < T {
		goto O
	}
	V = U >> 5
P:
	m.StepsLeft = c - 1
	aR = Fn15645(m, S, v, T, V)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
f:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	t = f
	d = aT + aU
	u = aV
	goto c
L:
	N = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l2)+124)))
	if O < N {
		goto Q
	}
	P = O >> 5
R:
	m.StepsLeft = c - 1
	aL = Fn15645(m, L, l2+120, N, P)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
Q:
	P = aK
	goto R
M:
	m.StepsLeft = c - 1
	l = Fn17931(m, H, l7)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = l
	aO = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < aO {
		goto l
	}
	R = l
	goto N
O:
	V = aQ
	goto P
J:
	w = Y
	goto K
m:
	p = a4
	goto n
o:
	x = b + 766
	goto p
q:
	q = a6
	goto r
s:
	y = o
	goto t
u:
	aj = p
	goto v
w:
	A = aj
	goto x
z:
	s = r
	goto d
A:
	ao = (s - x) >> 1
	goto B
C:
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+700)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 11519572
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b))) = 43709416
	*(*int32)(unsafe.Add(a, uint32(b))) = 43788704
	m.StepsLeft = c - 1
	ba = Fn15943(m, b+320, H)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	g = Fn18015(m, b+524, l7)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+637)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4294967296
	aq = 43789056
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = b
	ar = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bd = m.G0
	as = 16
	h = bd - as
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 161
	m.StepsLeft = c - 1
	Fn16688(m, h+8, ar, ar)
	a = m.M
	c = m.StepsLeft
	m.G0 = h + as
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+40))
	m.StepsLeft = c - 1
	m.T0[bf].(func(*base.Module, int32, int32, int32))(m, b, b+696, l7)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bh != 1 {
		goto S
	}
T:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	m.StepsLeft = c - 1
	m.T0[bj].(func(*base.Module, int32, int32, int32, int32))(m, b, b+760, b+824, l7)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = c - 1
	Fn19497(m, b, C, C, l3, l4, l5, l6, C, l7)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bm = Fn19477(m, b)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bo = Fn15607(m, b+696)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto I
S:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+95)) = B
	at = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if at&1 != 0 {
		goto U
	}
	au = at & 30
V:
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	goto T
U:
	au = 2
	goto V
D:
	E = b + 766
	goto e
E:
	ax = br
	goto F
G:
	az = bx
	goto H
}
func Fn21405(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cM, q, ad, a1, a2, cN, cO, d, c, h, v, o, ae, r, a3, af int32
	var a4, cP, cQ, cR, cS, cT, cU, cV, cW, A, cX, a5, cY, cZ, c0, c1 int32
	var c2, c3, a6, c4, c5, a7, c6, c7, ag, c8, a8, c9, ah, a9, da, db int32
	var dc, dd, de, df, ba, e, B, f, dg, dh, di, dj, dk, dl, C, dm int32
	var dn, do, dp, bb, dq, bc, dr, bd, be, D, ds, bf, Q, ai, R, aj int32
	var dt, bg, bh, bi, bj, bk, S, bl, T, bm, bn, bo, w, bp, bq, du int32
	var dv, dw, dx, br, dy, dz, dA, dB, ak, al, bs, bt, bu, am, bv, dC int32
	var dD, bw, bx, by, an, ao, U, s, ap, aq, ar, as, x, at, E, au int32
	var t, av, l, aw, F, ax, bz, ay, bA, bB, bC, az, bD, bE, aA, bF int32
	var y, aB, aC, V, dE, dF, aD, aE, dG, bG, bH, bI, bJ, bK, dH, dI int32
	var bL, dJ, dK, dL, dM, W, X, G, bM, bN, bO, bP, bQ, bR, dN, dO int32
	var bS, i, dP, H, dQ, dR, dS, aF, aG, dT, bT, bU, dU, Y, aH, bV int32
	var aI, aJ, aK, Z, bW, aL, aM, bX, bY, bZ, dV, b0, dW, b1, b2, dX int32
	var dY, dZ, d0, b3, d1, d2, d3, d4, b4, d5, d6, d7, d8, b5, d9, ea int32
	var eb, ec, ed, aa, ab, ee, ef, b6, eg, eh, ei, b7, b8, aN, aO, ej int32
	var b9, ek, ca, cb, cc, el, em, en, eo, ep, cd, eq, er, es, aP, ce int32
	var ac, et, eu, ev, ew, ex, ey, ez, cf, eA, cg, eB, ch, ci, I, eC int32
	var cj, ck, eD, cl, eE, eF, eG, eH, eI, cm, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, aQ, cn, ff, fg, co, cp int32
	var fh, cq, fi, fj, cr, n, fk, cs, fl, fm, fn, fo, u, ct, cu, fp int32
	var fq, fr, cv, fs, cw, g, p, J, j, K, L, ft, cx, fu, cy, fv int32
	var aR, N, cz, cA, fw, fx, fy, fz, z, k, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, aS, fS, aT, aU int32
	var fT, aV, fU, fV, aW, fW, cB, fX, aX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, aY, O, P int32
	var f7, aZ, f8 float64
	var a0, f9, cC, ga, gb, cD, cE, cF, cG, cH, cI, cJ, cK, gc, gd, cL int64
	_, _, _, _, _, _, _, _ = cY, c1, dc, eY, ff, fL, fN, f1
	cM = m.G0
	q = cM - 208
	m.G0 = q
	if l0 != 0 {
		goto E
	}
	a1 = 8444257
F:
	a2 = 21
	m.StepsLeft = b - 1
	Fn21352(m, a2, a1, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 95864
	*(*int32)(unsafe.Add(a, uint32(q))) = 8672605
	m.StepsLeft = b - 1
	Fn21352(m, 21, 8808890, q)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	O = q
	P = a2
f:
	m.G0 = O + 208
	m.StepsLeft = b
	return P
G:
	d = l0
	c = q
	h = ad
	v = ad
	o = l0 + 136
	ae = 0
	r = l0 + 104
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+151)))
	if a3 == 2 {
		goto i
	}
	af = a3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = af & 255
	if a4 != 3 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	f9 = *(*int64)(unsafe.Add(a, uint32(d)+136))
	if 0 < f9 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	a8 = Fn21412(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(a9)
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cC
	da = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(da)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cC
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	if a8 == ah {
		goto L
	}
M:
	m.StepsLeft = b - 1
	dc = Fn21413(m, ag, a8)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+151)))
	af = de
	goto o
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto G
	}
	a1 = 8444212
	goto F
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY
	O = p
	P = aY
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = 0
	m.StepsLeft = b - 1
	f5 = Fn21413(m, j, 7)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	aY = f5
	goto p
d:
	ft = *(*int32)(unsafe.Add(a, uint32(h)+72))
	cx = ft & J
	if cx != 17 {
		O = p
		P = cx
		goto f
	}
	if ae == 50 {
		goto O
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	cy = Fn21421(m, g)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if cy != 0 {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	gd = *(*int64)(unsafe.Add(a, uint32(g)+136))
	if 0 < gd {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	cB = Fn21412(m, g)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aX
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+151)) = uint8(fY)
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cL
	fZ = 65282
	*(*uint16)(unsafe.Add(a, uint32(g)+148)) = uint16(fZ)
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = cL
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aX
	if cB == aX {
		goto S
	}
T:
	m.StepsLeft = b - 1
	f1 = Fn21413(m, aW, cB)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
U:
	if 0 <= fu {
		goto V
	}
W:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)))
	d = g
	c = p
	h = f4
	v = j
	o = K
	ae = ae + 1
	r = L
	goto H
i:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	ba = df & 3
	if ba != 0 {
		goto X
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+220))
	*(*int32)(unsafe.Add(a, uint32(h)+220)) = fh + 1
	m.StepsLeft = b - 1
	cq = Fn21420(m, d)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+220))
	*(*int32)(unsafe.Add(a, uint32(h)+220)) = fj - 1
	if cq != 100 {
		n = cq
		goto c
	}
Y:
	cr = 100
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = cr
	O = c
	P = cr
	goto f
I:
	if a4 != 1 {
		goto i
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	if cP != 0 {
		goto Z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+208))
	if cT == 0 {
		goto aa
	}
ab:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+90)))
	if cU&2 == 0 {
		goto g
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+201)))
	if cV != 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if cW == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	if cX < 2 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if a5 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	cY = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, A, o)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+208))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = c3 + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	if a6&16 != 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+216))
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = c4 + 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	a7 = c5
ad:
	if a7&32 != 0 {
		goto ae
	}
af:
	c7 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 17
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+150)))
	if 0 <= cQ {
		g = d
		p = c
		J = 1
		j = v
		K = o
		L = r
		goto d
	}
	m.StepsLeft = b - 1
	cR = Fn21410(m, d)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g = d
	p = c
	J = cR
	j = v
	K = o
	L = r
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+304)) = 0
	goto ab
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+64))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, A, c+184)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(c)+184))
	aZ = base.F64_mul(f7, float64(8.64e+07))
	if base.F64_lt(aZ, float64(-9.223372036854775e+18)) != 0 {
		a0 = int64(-9223372036854775807 - 1)
		goto r
	}
	if base.F64_gt(aZ, float64(9.223372036854775e+18)) != 0 {
		a0 = 9223372036854775807
		goto r
	}
	a0 = base.I64_trunc_sat_f64_s(aZ)
r:
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	goto g
ac:
	a7 = a6
	goto ad
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+212))
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = c6 + 1
	goto af
J:
	m.StepsLeft = b - 1
	Fn21411(m, ag, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto K
L:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+83)))
	if db == 0 {
		af = a9
		goto o
	}
	goto M
c:
	gc = *(*int64)(unsafe.Add(a, uint32(o)))
	if 0 < gc {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 0
	if n == 101 {
		goto ai
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(d)+150)))
	if 0 <= fm {
		u = n
		goto j
	}
	m.StepsLeft = b - 1
	fn = Fn21410(m, d)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	u = fn
j:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = u
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cu == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	fq = Fn21413(m, ct, cu)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 7 {
		g = d
		p = c
		J = u
		j = v
		K = o
		L = r
		goto d
	}
	cv = 7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cv
	fs = int32(*(*int8)(unsafe.Add(a, uint32(d)+150)))
	if fs < 0 {
		goto al
	}
	cw = u
am:
	g = d
	p = c
	J = cw
	j = v
	K = o
	L = r
	goto d
X:
	e = *(*int32)(unsafe.Add(a, uint32(d)+88))
	B = e + 40
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba != 1 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn21360(m, B, 8)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dl != 7 {
		goto s
	}
ao:
	C = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if dm != 0 {
		n = C
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if dn != 0 {
		n = C
		goto c
	}
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if 0 < dp {
		goto ap
	}
aq:
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+316)) = uint16(bb)
	dq = *(*int32)(unsafe.Add(a, uint32(f)+312))
	*(*int32)(unsafe.Add(a, uint32(f)+312)) = dq + 1
	bc = *(*int32)(unsafe.Add(a, uint32(f)+280))
	if bc == bb {
		n = C
		goto c
	}
	m.StepsLeft = b - 1
	Fn21414(m, bc, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+280))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 7
	be = *(*int32)(unsafe.Add(a, uint32(bd)+164))
	if be == 0 {
		n = C
		goto c
	}
	D = be
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 7
	ds = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ds + 1
	bf = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if bf != 0 {
		D = bf
		goto ar
	}
	n = C
	goto c
k:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+32))
	as = ar + 1
	if U <= ar {
		goto as
	}
	at = as
	au = ar
	av = an
	aw = ao
	ax = U
	x = at
	E = au
	t = av
	l = aw
	F = ax
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if E < bz {
		y = E
		aB = r
		goto t
	}
	ay = E - bz
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if ay < bB {
		y = ay
		aB = bA
		goto t
	}
	bC = ay
	az = t + 4
	bD = bB
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bC - bD
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF <= aA {
		bC = aA
		az = az + 4
		bD = bF
		goto au
	}
	y = aA
	aB = bE
t:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aq != 0 {
		W = t
		X = l
		G = F
		goto l
	}
	V = aC + y*20
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if dE != 252 {
		W = t
		X = l
		G = F
		goto l
	}
	if l <= 0 {
		goto av
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aD = t
	aE = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dG == dF {
		bH = aE
		goto u
	}
	bG = aE + 1
	if l != bG {
		aD = aD + 4
		aE = bG
		goto aw
	}
ax:
	bI = l + 1
	bJ = bI << 2
	m.StepsLeft = b - 1
	bK = Fn21415(m, s, bJ, base.B2i32(l != 0))
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bK
	if bK != 0 {
		goto ay
	}
	dI = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bJ
	bL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(bL+l<<2))) = dI
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	dK = dJ&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	W = bL
	X = bI
	G = dM + F
l:
	if ap&3 != 2 {
		bR = as
		goto v
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aC+y*20))))
	if base.B2i32(bM == 192)|base.B2i32(bM == 8)&base.B2i32(0 < E) != 0 {
		goto az
	}
	bN = x + 1
	if x < G {
		at = bN
		au = x
		av = W
		aw = X
		ax = G
		x = at
		E = au
		t = av
		l = aw
		F = ax
		goto at
	}
	bO = bN
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	bP = bO
	bQ = 101
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bP
	n = bQ
	goto c
aC:
	S = *(*int32)(unsafe.Add(a, uint32(Q)+368))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+372))
	T = int32(uint32(bl) >> 2)
	if T == 0 {
		goto aD
	}
	bn = T & 3
	bo = 0
	if 16 <= uint32(bl) {
		goto aE
	}
	bs = bo
	bt = R
aF:
	bu = bn
	am = S + bs<<2
	bv = bt
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	bw = dD + bv
	bx = bu - 1
	if bx != 0 {
		bu = bx
		am = am + 4
		bv = bw
		goto aG
	}
	by = bw
aH:
	an = S
	ao = T
	U = by
	s = ai
	ap = aj
	aq = 0
	goto k
w:
	bk = 0
	an = bk
	ao = bk
	U = bg
	s = bh
	ap = bi
	aq = bj
	goto k
s:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ai = Q + 360
	R = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+376)))
	if dt&16 != 0 {
		goto aC
	}
	bg = R
	bh = ai
	bi = aj
	bj = 0
	goto w
an:
	ga = *(*int64)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	Fn21360(m, B, 8)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dh == 7 {
		goto ao
	}
	if ga&16777216 != 0 {
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+108))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	bg = di
	bh = 0
	bi = dj
	bj = 1
	goto w
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = 1
	goto aq
aD:
	bm = 0
	an = S
	ao = bm
	U = R
	s = ai
	ap = aj
	aq = bm
	goto k
aE:
	w = S
	bp = bo
	bq = R
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(w+12)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(w+8)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	br = 4
	dy = *(*int32)(unsafe.Add(a, uint32(w+br)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	ak = dv + (dx + (dz + (dB + bq)))
	al = bp + br
	if T&1073741820 != al {
		w = w + 16
		bp = al
		bq = ak
		goto aI
	}
	if bn == 0 {
		by = ak
		goto aH
	}
	bs = al
	bt = ak
	goto aF
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bR
	dN = *(*int32)(unsafe.Add(a, uint32(f)+304))
	if dN != 0 {
		goto aJ
	}
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967296000000000
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 0
	i = aC + y*20
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch dP - 240 {
	case 0:
		goto aK
	case 1, 10, 11:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	default:
	case 7:
		goto aQ
	case 8:
		goto aR
	case 12:
		ac = 8610266
		goto x
	case 13:
		goto aS
	case 14:
		goto aT
	}
	aP = i + 16
y:
	ce = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ce == 0 {
		goto b
	}
	ac = ce
x:
	m.StepsLeft = b - 1
	et = Fn23713(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn21367(m, c+184, ac, et&1073741823)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
b:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
	if ev&7 == 0 {
		goto e
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if ew != 0 {
		goto e
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if ex != 0 {
		goto e
	}
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if 0 < ez {
		goto aU
	}
aV:
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+316)) = uint16(cf)
	eA = *(*int32)(unsafe.Add(a, uint32(f)+312))
	*(*int32)(unsafe.Add(a, uint32(f)+312)) = eA + 1
	cg = *(*int32)(unsafe.Add(a, uint32(f)+280))
	if cg == cf {
		goto e
	}
	m.StepsLeft = b - 1
	Fn21414(m, cg, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+280))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = 7
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+164))
	if ci == 0 {
		goto e
	}
	I = ci
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 7
	eC = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = eC + 1
	cj = *(*int32)(unsafe.Add(a, uint32(I)+164))
	if cj != 0 {
		I = cj
		goto aW
	}
e:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ck == 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(ck+eD))) = uint8(cl)
	eE = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if eE == cl {
		goto m
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+205)))
	if eF&4 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	eG = Fn21380(m, c+184)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cm = eG
aX:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	if eJ&3 == 2 {
		goto aY
	}
	cG = base.I64_extend_i32_s(y)
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	if eT&144 != 0 {
		goto aZ
	}
	eV = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(eV)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cG
a0:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	eX = *(*int32)(unsafe.Add(a, uint32(eW<<2)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	eY = Fn21418(m, e+80, eX, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cH = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+137)))
	if e0&144 != 0 {
		goto a1
	}
	e2 = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+136)) = uint16(e2)
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = cH
a2:
	cI = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+177)))
	if e3&144 != 0 {
		goto a3
	}
	e5 = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+176)) = uint16(e5)
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = cI
a4:
	cJ = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+217)))
	if e6&144 != 0 {
		goto a5
	}
	e8 = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+216)) = uint16(e8)
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = cJ
a6:
	cK = int64(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+297)))
	if e9&144 != 0 {
		goto a7
	}
	fb = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+296)) = uint16(fb)
	*(*int64)(unsafe.Add(a, uint32(e)+280)) = cK
a8:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+337)))
	if fc&144 != 0 {
		goto a9
	}
	fe = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+336)) = uint16(fe)
ba:
	aQ = 240
z:
	cn = 1
	m.StepsLeft = b - 1
	ff = Fn21418(m, aQ+e, cm, -1, cn, 14116)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = B
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if co != 0 {
		goto bb
	}
	cp = 0
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cp
	if co != 0 {
		n = cn
		goto c
	}
	goto Y
az:
	bR = x
	goto v
as:
	bO = as
	goto aA
u:
	if bH != l {
		W = t
		X = l
		G = F
		goto l
	}
	goto ax
av:
	bH = 0
	goto u
ay:
	bP = x
	bQ = 1
	goto aB
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 9
	m.StepsLeft = b - 1
	Fn21416(m, d, 8753119, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	n = 1
	goto c
aK:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(cd)))
	er = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eq
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8514264, c+176)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto b
aL:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = ep
	goto y
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto bd
	}
be:
	m.StepsLeft = b - 1
	Fn21367(m, c+184, 8809502, 1)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto b
aO:
	eg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = eh
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8560511, c+144)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
aP:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+16)))
	if ab&2 != 0 {
		goto bf
	}
	if ab&36 != 0 {
		goto bg
	}
	if ab&8 != 0 {
		goto bh
	}
	if ab&1 != 0 {
		goto bi
	}
	b6 = 8977135
bj:
	ac = b6
	goto x
aS:
	ec = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ec
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8790467, c+96)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto b
aM:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(b5))))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d9
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8976140, c+80)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto b
aR:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(b4))))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d5
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8976140, c - -64)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto b
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d1<<2)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d3
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8514249, c+48)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto b
aQ:
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dQ
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8787266, c+32)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if dS != 0 {
		goto bk
	}
bl:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	b2 = b1 + 1
	dX = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(dX) <= uint32(b2) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = b2
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d0 = 41
	*(*uint8)(unsafe.Add(a, uint32(dZ+b1))) = uint8(d0)
	goto b
bk:
	aF = H + 20
	aG = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aG))))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bU != 0 {
		goto bo
	}
	Y = 9059171
bp:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if base.B2i32(aH == 0)|base.B2i32(aH != bV) != 0 {
		aL = aH
		aM = bV
		goto A
	}
	aI = Y + 1
	aJ = 44643681
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if Z == 0 {
		aL = Z
		aM = aK
		goto A
	}
	bW = 1
	if Z == aK {
		aI = aI + bW
		aJ = aJ + bW
		goto bq
	}
	aL = Z
	aM = aK
A:
	if aL-aM != 0 {
		goto br
	}
	bX = 8890530
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bX
	if bT&2 != 0 {
		goto bt
	}
	bY = 9059171
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bY
	if bT&1 != 0 {
		goto bv
	}
	bZ = 9059171
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8511827, c+16)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b0 = aG + 1
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if uint32(b0) < uint32(dW) {
		aF = aF + 4
		aG = b0
		goto bn
	}
	goto bl
bo:
	dU = *(*int32)(unsafe.Add(a, uint32(bU)))
	Y = dU
	goto bp
br:
	bX = Y
	goto bs
bt:
	bY = 8965983
	goto bu
bv:
	bZ = 8966645
	goto bw
bm:
	m.StepsLeft = b - 1
	Fn21367(m, c+184, 8989451, 1)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
bf:
	aP = aa + 8
	goto y
bg:
	gb = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gb
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8740058, c+128)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
bh:
	f8 = *(*float64)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = f8
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8652181, c+112)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto b
bi:
	b6 = 8858585
	goto bj
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cc
	en = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eo = 93
	*(*uint8)(unsafe.Add(a, uint32(en+cb))) = uint8(eo)
	goto b
bd:
	aN = b7 + 4
	aO = 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ej
	if aO == 1 {
		goto bz
	}
	b9 = 44
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = b9
	m.StepsLeft = b - 1
	Fn21372(m, c+184, 8418736, c+160)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ca = aO + 1
	if uint32(ca) <= uint32(b8) {
		aN = aN + 4
		aO = ca
		goto by
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cc = cb + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(cc) < uint32(el) {
		goto bx
	}
	goto be
bz:
	b9 = 91
	goto bA
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = 1
	goto aV
m:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+188))
	cm = eI
	goto aX
aY:
	cD = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	if eK&144 != 0 {
		goto bB
	}
	eM = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(eM)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cD
bC:
	cE = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+97)))
	if eN&144 != 0 {
		goto bD
	}
	eP = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(eP)
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = cE
bE:
	cF = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+137)))
	if eQ&144 != 0 {
		goto bF
	}
	eS = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+136)) = uint16(eS)
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = cF
	aQ = 160
	goto z
bB:
	m.StepsLeft = b - 1
	Fn21417(m, B, cD)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn21417(m, e+80, cE)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn21417(m, e+120, cF)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aQ = 160
	goto z
aZ:
	m.StepsLeft = b - 1
	Fn21417(m, B, cG)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn21417(m, e+120, cH)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn21417(m, e+160, cI)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn21417(m, e+200, cJ)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn21417(m, e+280, cK)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn21419(m, e+320)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto ba
bb:
	cp = 7
	goto bc
ag:
	m.StepsLeft = b - 1
	Fn21411(m, h, d)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto ah
ai:
	cs = 101
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+81)))
	if fl == 0 {
		u = cs
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	u = cs
	goto j
aj:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+83)))
	if fp == 0 {
		g = d
		p = c
		J = u
		j = v
		K = o
		L = r
		goto d
	}
	goto ak
al:
	cw = cv
	goto am
O:
	O = p
	P = 17
	goto f
P:
	aR = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)+296))
	if N == aR {
		z = aR
		goto n
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(N)+16)))
	cA = 514
	if cz&cA != cA {
		goto B
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+18)))
	if fw != 1 {
		goto B
	}
	fx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	z = fx
n:
	k = *(*int32)(unsafe.Add(a, uint32(g)+124))
	if k == 0 {
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)+364))
	if uint32(fA) <= uint32(k) {
		goto C
	}
	fB = *(*int32)(unsafe.Add(a, uint32(j)+356))
	if uint32(fB) <= uint32(k) {
		goto bG
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)+360))
	if uint32(k) < uint32(fD) {
		goto C
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)+344))
	*(*int32)(unsafe.Add(a, uint32(k))) = fE
	*(*int32)(unsafe.Add(a, uint32(j)+344)) = k
h:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if fR != 0 {
		goto N
	}
	aS = 0
	if z == aS {
		aV = aS
		goto D
	}
	m.StepsLeft = b - 1
	fS = Fn23713(m, z)
	a = m.M
	b = m.StepsLeft
	aT = fS + 1
	m.StepsLeft = b - 1
	aU = Fn21377(m, j, base.I64_extend_i32_u(aT))
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if aU == 0 {
		aV = aS
		goto D
	}
	if aT != 0 {
		goto bH
	}
bI:
	aV = aU
D:
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = aV
	m.StepsLeft = b - 1
	fU = Fn21413(m, j, cy)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aY = fU
	goto p
B:
	if cz&1 != 0 {
		z = aR
		goto n
	}
	m.StepsLeft = b - 1
	fy = Fn21370(m, N, 1)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	z = fy
	goto n
C:
	fF = *(*int32)(unsafe.Add(a, uint32(j)+536))
	if fF != 0 {
		goto bJ
	}
	fH = *(*int32)(unsafe.Add(a, _consts[24]))
	if fH != 0 {
		goto bK
	}
bL:
	fP = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[fP].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto h
bG:
	fC = *(*int32)(unsafe.Add(a, uint32(j)+352))
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	*(*int32)(unsafe.Add(a, uint32(j)+352)) = k
	goto h
bJ:
	m.StepsLeft = b - 1
	Fn21357(m, j, k)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto h
bK:
	fI = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = 46129364
	fM = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = fM - fJ
	fN = 46129400
	fO = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = fO - 1
	goto bL
bH:
	base.MemoryCopy(m, aU, z, aT)
	goto bI
Q:
	m.StepsLeft = b - 1
	Fn21411(m, aW, g)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto R
S:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+83)))
	if f0 == 0 {
		goto U
	}
	goto T
V:
	f3 = 254
	*(*uint8)(unsafe.Add(a, uint32(g)+149)) = uint8(f3)
	goto W
}
func Fn21819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, c, e, P, eX, o, aL, eY, eZ, u, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, af, e8, e9, cj, aM, ck, aN, cl, aO, fa, cm, fb, fc int32
	var cn, aP, D, Q, aQ, g, j, co, fd, fe, ag, cp, cq, ff, fg, fh int32
	var fi, fj, fk, aR, cr, fl, fm, fn, fo, R, aS, ah, fp, cs, ct, cu int32
	var S, E, cv, fq, fr, fs, ft, fu, fv, fw, fx, cw, fy, fz, cx, cy int32
	var T, aT, aU, ai, I, aj, cz, fA, aV, h, k, cA, fB, fC, ak, cB int32
	var cC, fD, fE, fF, fG, fH, fI, aW, cD, fJ, fK, fL, fM, U, aX, al int32
	var fN, cE, cF, cG, fO, fP, fQ, fR, fS, fT, fU, cH, fV, fW, fX, cI int32
	var fY, fZ, f0, am, i, l, cJ, f1, f2, an, cK, cL, f3, f4, f5, f6 int32
	var f7, f8, aY, cM, f9, ga, gb, gc, V, aZ, ao, gd, cN, cO, cP, ge int32
	var gf, cQ, cR, gg, a0, a1, cS, gh, a2, a3, gi, gj, ap, F, gk, cT int32
	var cU, a4, gl, W, gm, gn, J, a5, gp, a6, a7, cV, gq, cW, cX, cY int32
	var a8, a9, gr, ba, cZ, bb, bc, c0, gs, bd, aq, c1, be, c2, gt, gu int32
	var gv, bf, gw, c3, c4, bg, ar, bh, bi, c5, c6, bj, c7, c8, c9, da int32
	var db, dc, gx, dd, gy, gz, as, at, gA, gB, de, gC, au, bk, df, dg int32
	var dh, gD, di, av, dj, gE, gF, dk, dl, dm, gG, gH, gI, gJ, gK, dn int32
	var gL, f, n, do, gM, gN, aw, dp, dq, gO, gP, gQ, gR, gS, gT, bl int32
	var dr, gU, gV, gW, gX, X, bm, ax, gY, ds, dt, du, gZ, Y, g0, g1 int32
	var K, bn, g2, bo, bp, dv, g3, dw, dx, dy, bq, br, g4, bs, dz, bt int32
	var bu, dA, g5, bv, g6, g7, g8, bw, dB, bx, w, g9, ha, dC, by, dD int32
	var dE, hb, hc, dF, hd, bz, bA, bB, bC, bD, he, bE, bF, hf, hg, hh int32
	var hi, hj, hk, dG, dH, bG, ay, dI, dJ, dK, hl, hm, az, dL, dM, hn int32
	var ho, bH, dN, dO, hp, hq, dP, bI, dQ, dR, hr, hs, z, dS, Z, G int32
	var bJ, bK, dT, aA, aB, bL, ht, dU, dV, dW, hu, bM, dX, bN, dY, x int32
	var bO, dZ, bP, hv, hw, L, d0, bQ, bR, d1, hx, d2, aa, aC, hy, d3 int32
	var hz, d4, d5, bS, aD, bT, bU, d6, d7, bV, d8, d9, ea, eb, ec, ed int32
	var hA, ee, hB, hC, hD, ef, eg, bW, aE, bX, bY, eh, ei, bZ, ej, ek int32
	var el, em, en, eo, hE, ep, hF, hG, hH, hI, hJ, eq, er, H, A, es int32
	var hK, ab, b0, et, hL, eu, hM, ev, ew, hN, p, B, y, b1, ex, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, ey, hW, hX, hY, hZ, h0, ez, h1, h2 int32
	var eA, h3, eB, eC, h4, h5, h6, h7, h8, q, b2, h9, ia, ib, v, ic int32
	var id, ie, ig, ih, ii, ij, ik, aF, il, eD, b3, im, in, eE, eF, b4 int32
	var io, N, eG, b5, ip, ac, iq, ir, O, b6, is, b7, b8, eH, it, eI int32
	var eJ, eK, b9, ca, iu, cb, eL, cc, cd, eM, iv, ce, aG, eN, cf, eO int32
	var iw, ix, iy, cg, eP, ch, iz, ci, eQ, r, eR, iA, iB, ad, iC, iD int32
	var iE, iF, eS, iG, ae, iH, iI, iJ, iK, eT, iL, s, aH, t, eU int32
	var iM, eV, aI, aJ, iN, eW, aK int64
	_, _, _, _, _ = gm, g0, iq, iD, iI
	C = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch P {
	case 0:
		goto af
	default:
	case 9, 10, 13, 32:
		goto ag
	case 11, 12, 47, 194, 225, 226, 227, 239:
		goto ah
	case 34:
		eq = P
		goto C
	case 39:
		goto ai
	case 43:
		goto aj
	case 44:
		goto ak
	case 45, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		bw = P
		goto D
	case 46:
		goto al
	case 58:
		goto am
	case 91:
		goto an
	case 93:
		goto ao
	case 102:
		goto ap
	case 110:
		goto aq
	case 116:
		goto ar
	case 123:
		goto as
	case 125:
		goto at
	}
E:
	as = C
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = as << 4
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[29]))))
	if gA != P {
		goto av
	}
aw:
	de = int32(*(*int8)(unsafe.Add(a, uint32(at)+uint32(_consts[30]))))
	gC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	au = gC
	bk = e
	df = de + 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dg != 0 {
		goto ay
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[32]))))
	dk = 0
	dl = gF
az:
	if dk != dl {
		goto x
	}
aA:
	dm = c + de
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(d+dm))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+uint32(_consts[33]))))
	if gH&6 != 0 {
		goto x
	}
	if uint32(as) <= 1 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn21844(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
aC:
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(gK)
	t = dm
h:
	m.StepsLeft = b
	return t
o:
	m.StepsLeft = b
	return -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aH
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	m.StepsLeft = b
	return -1
q:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	iI = Fn21845(m, l0, aL, iH-aM)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eT = 1
	iL = iK - eT
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(iL)
	m.StepsLeft = b
	return ae + eT
r:
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	iD = Fn21845(m, l0, b2, iC-b3)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eS = 1
	iG = iF - eS
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(iG)
	m.StepsLeft = b
	return ad + eS
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if iA == b3 {
		ad = eR
		goto r
	}
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(iB)
	ad = eR
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	goto o
an:
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = h8 - c
	eW = base.I64_extend_i32_u(q)
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint64(iN) < uint64(eW+base.I64_extend_i32_u(b2)+9) {
		goto aE
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ib + b2
	if uint32(q) <= 11 {
		goto aF
	}
	if uint32(q) <= 255 {
		goto aG
	}
	if uint32(q) <= 65535 {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(q)
	ih = 235
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ih)
	ii = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(ii)
	ij = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(ij)
	ik = int32(uint32(q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(ik)
	aF = 5
y:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eD = aF + il
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eD
	b3 = eD
aI:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if im != 0 {
		t = -1
		goto h
	}
	in = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eE = in + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(eE)
	if 1000 < uint32(eE&65535) {
		s = c
		goto f
	}
	eF = c + 1
	m.StepsLeft = b - 1
	b4 = Fn21819(m, l0, eF)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if 0 < b4 {
		goto aJ
	}
	ci = b4
	eQ = eF
aK:
	switch ci + 3 {
	case 0:
		goto aD
	default:
		aH = eQ
		goto t
	case 2:
		t = ci
		goto h
	}
C:
	er = c + 1
	H = er
	A = 7
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(H+d))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[34]))))
	if hK == 0 {
		p = H
		B = es
		goto z
	}
	ab = H + 1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = ab + d
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[34]))))
	if hL == 0 {
		p = ab
		B = et
		goto z
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[34]))))
	if hM == 0 {
		goto aM
	}
	ev = ab + 3
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b0+2))))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[34]))))
	if hN != 0 {
		ab = ev
		goto aL
	}
	p = ev - 1
	B = ew
z:
	if B != eq&255 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn21836(m, l0, A&255, base.I64_extend_i32_u(p+(c^-1)), d+er)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.StepsLeft = b
	return p + 1
ai:
	hI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hI)
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eq = hJ
	goto C
ar:
	ef = 8660671
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eg == 0 {
		goto aO
	}
	bW = e + 1
	aE = ef
	bX = 3
	bY = eg
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 0
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if base.B2i32(bX == eh)|(base.B2i32(bY != ei)|base.B2i32(ei == eh)) != 0 {
		el = aE
		em = bY
		goto aQ
	}
	bZ = 1
	ej = aE + bZ
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if ek != 0 {
		bW = bW + bZ
		aE = ej
		bX = bX - bZ
		bY = ek
		goto aP
	}
	el = ej
	em = 0
aQ:
	en = el
	eo = em
aR:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if eo-hE != 0 {
		s = c
		goto f
	}
	ep = c + 4
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d+ep))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[33]))))
	if hG&6 != 0 {
		s = c
		goto f
	}
	m.StepsLeft = b - 1
	Fn21844(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	t = ep
	goto h
ap:
	d4 = 8674610
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d5 == 0 {
		goto aS
	}
	bS = e + 1
	aD = d4
	bT = 4
	bU = d5
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 0
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if base.B2i32(bT == d6)|(base.B2i32(bU != d7)|base.B2i32(d7 == d6)) != 0 {
		ea = aD
		eb = bU
		goto aU
	}
	bV = 1
	d8 = aD + bV
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if d9 != 0 {
		bS = bS + bV
		aD = d8
		bT = bT - bV
		bU = d9
		goto aT
	}
	ea = d8
	eb = 0
aU:
	ec = ea
	ed = eb
aV:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if ed-hA != 0 {
		s = c
		goto f
	}
	ee = c + 5
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d+ee))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[33]))))
	if hC&6 != 0 {
		s = c
		goto f
	}
	m.StepsLeft = b - 1
	Fn21844(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	t = ee
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dB
	goto o
v:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d3 = c + base.B2i32(hy == 43)
	m.StepsLeft = b - 1
	Fn21836(m, l0, (aC+3)&255, base.I64_extend_i32_u(aa-d3), d3+d)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	t = aa
	goto h
n:
	dS = c
	Z = z
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = dS - 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = G + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G+d+3))))
	if 245 < uint32((bK-58)&255) {
		G = bJ
		goto aX
	}
	if bK != 46 {
		goto aY
	}
	dT = G + 3
	if Z&2 == 0 {
		dS = dT
		Z = z | 2
		goto aW
	}
	r = dT
	goto g
aZ:
	if w != 48 {
		z = C
		goto n
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if 246 <= uint32((dO-58)&255) {
		goto F
	}
	if dO|32 != 120 {
		z = C
		goto n
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+uint32(_consts[33]))))
	if hq&8 == 0 {
		z = C
		goto n
	}
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(dP)
	bI = c + 3
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 1
	dR = bI + dQ
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bI+d+dQ))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[33]))))
	if hs&8 != 0 {
		bI = dR
		goto a0
	}
	aa = dR
	aC = dP
	goto v
a1:
	if base.B2i32(w != 105)&base.B2i32(w != 73) != 0 {
		s = c
		goto f
	}
	if w&223 != 73 {
		goto a2
	}
	bz = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	if bA == bz {
		goto a3
	}
	if bA&223 != 78 {
		goto a4
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+2)))
	if bB == 0 {
		goto a5
	}
	if bB&223 == 70 {
		goto a6
	}
	bC = 8653106
	bD = bB + 44640560
G:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = he
	bF = bC
H:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[32]))))
	if bE != hg {
		s = c
		goto f
	}
a6:
	hh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hh)
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if hi == 45 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn21836(m, l0, 5, 5, 8913489)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
a8:
	dG = 4
	dH = e + dG
	if dH == 0 {
		goto a9
	}
	bG = dH
	ay = 8392365
	dI = 6
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dJ == 0 {
		goto bb
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[32]))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[32]))))
	if dK != hm {
		dM = dK
		goto I
	}
	az = 1
	dL = dI - az
	if uint32(az) < uint32(dL) {
		bG = bG + az
		ay = ay + az
		dI = dL
		goto ba
	}
	bH = 0
J:
	if bH != 0 {
		goto bc
	}
	dN = 9
bd:
	m.StepsLeft = b
	return dN + c
K:
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hd)
	z = dF
	goto n
D:
	if 48 < base.I32_extend8_s(bw) {
		z = C
		goto n
	}
	dB = c + 1
	bx = d + dB
	w = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if bw&255 == 48 {
		goto be
	}
	if 245 < uint32((w-58)&255) {
		goto aZ
	}
	if w != 46 {
		goto a1
	}
	dF = 1
	goto K
aj:
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(g7)
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bw = g8
	goto D
al:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if uint32((g6-58)&255) <= 245 {
		s = c
		goto f
	}
	dF = 3
	goto K
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	m.StepsLeft = b
	return -2
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	m.StepsLeft = b
	return -3
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	m.StepsLeft = b
	return -4
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	m.StepsLeft = b
	return -5
ag:
	Y = e + 1
	g0 = 44646864
	g1 = m.G0
	K = g1 - 32
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(K))) = aJ
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bn == 0 {
		goto bf
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if g2 != 0 {
		goto bg
	}
	bu = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = bu + 1
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bu))))
	if g5 == bn {
		bu = dA
		goto bh
	}
	bv = dA - 1
L:
	c = bv + c + 1
	goto B
ah:
	f = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = e + f
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch do - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto bi
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto b
	case 38:
		goto bj
	default:
	}
	switch do - 194 {
	case 0:
		goto bk
	default:
	case 31:
		goto bl
	case 32:
		goto bm
	case 33:
		goto bn
	case 45:
		goto bo
	}
b:
	if f == 0 {
		s = c
		goto f
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(gZ)
	c = c + f
	goto B
bp:
	m.StepsLeft = b - 1
	Fn21844(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	t = dd
	goto h
aq:
	c3 = 8615200
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c4 == 0 {
		goto bq
	}
	bg = e + 1
	ar = c3
	bh = 3
	bi = c4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = 0
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(bh == c5)|(base.B2i32(bi != c6)|base.B2i32(c6 == c5)) != 0 {
		c9 = ar
		da = bi
		goto bs
	}
	bj = 1
	c7 = ar + bj
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if c8 != 0 {
		bg = bg + bj
		ar = c7
		bh = bh - bj
		bi = c8
		goto br
	}
	c9 = c7
	da = 0
bs:
	db = c9
	dc = da
bt:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if dc-gx != 0 {
		goto E
	}
	dd = c + 4
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(d+dd))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[33]))))
	if gz&6 == 0 {
		goto bp
	}
	goto E
af:
	t = 0
	goto h
as:
	iM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = eX - c
	eV = base.I64_extend_i32_u(o)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint64(iM) < uint64(eV+base.I64_extend_i32_u(aL)+9) {
		goto bu
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = eZ + aL
	if uint32(o) <= 11 {
		goto bv
	}
	if uint32(o) <= 255 {
		goto bw
	}
	if uint32(o) <= 65535 {
		goto bx
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(o)
	e4 = 236
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(e4)
	e5 = int32(uint32(o) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(e5)
	e6 = int32(uint32(o) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(e6)
	e7 = int32(uint32(o) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(e7)
	af = 5
A:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + e8
by:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	cj = e9 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(cj)
	if 1001 <= uint32(cj&65535) {
		s = c
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = c
	aN = aM
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = ck + 1
	m.StepsLeft = b - 1
	aO = Fn21819(m, l0, cl)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if aO <= 0 {
		goto bA
	}
	cn = 1
bB:
	aP = cn
	D = aO
	Q = cl
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto bC
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if fY != 0 {
		t = -1
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+aN))))
	if 4294967291 < uint32(f0&15-11) {
		goto bD
	}
	am = d + Q
	i = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = am + i
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch cJ - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto bE
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto c
	case 38:
		goto bF
	default:
	}
	switch cJ - 194 {
	case 0:
		goto bG
	default:
	case 31:
		goto bH
	case 32:
		goto bI
	case 33:
		goto bJ
	case 45:
		goto bK
	}
c:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i+am))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[33]))))
	if gf&66 == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	aP = 0
	D = 0
	goto M
bu:
	m.StepsLeft = b - 1
	Fn21843(m, l0, 12, eV, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY == 0 {
		goto by
	}
a:
	m.StepsLeft = b
	return 0
bv:
	e0 = o<<4 | 12
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(e0)
	af = 1
	goto A
bw:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(o)
	e1 = 204
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(e1)
	af = 2
	goto A
bx:
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(o)
	e2 = 220
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(e2)
	e3 = int32(uint32(o) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(e3)
	af = 3
	goto A
bA:
	if aO != -2 {
		cn = 0
		goto bB
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fb == aM {
		ae = cm
		goto q
	}
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(fc)
	ae = cm
	goto q
bD:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(D+d))))
	if cR == 58 {
		goto bM
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[37]))))
	if gg != 0 {
		goto bN
	}
	a2 = D
bO:
	m.StepsLeft = b - 1
	a3 = Fn21819(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if a3 != -5 {
		goto bP
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ap = gj + 1
N:
	m.StepsLeft = b - 1
	F = Fn21819(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if F <= 0 {
		goto bQ
	}
	cU = F + d
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if a4 == 44 {
		bf = F
		goto O
	}
	if a4 == 125 {
		ae = F
		goto q
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[37]))))
	if gl != 0 {
		goto bR
	}
	be = F
bS:
	m.StepsLeft = b - 1
	c2 = Fn21819(m, l0, be)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if c2 != -4 {
		goto bT
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = gv
O:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = bf
	aN = gw
	goto bz
bL:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	goto o
p:
	cQ = -1
	if D == cQ {
		t = cQ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	goto o
bC:
	aQ = d + Q
	g = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = aQ + g
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch co - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto bU
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto d
	case 38:
		goto bV
	default:
	}
	switch co - 194 {
	case 0:
		goto bW
	default:
	case 31:
		goto bX
	case 32:
		goto bY
	case 33:
		goto bZ
	case 45:
		goto b0
	}
d:
	S = g + Q
	E = d + S
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[33]))))
	if fq&66 == 0 {
		goto b1
	}
	cx = 7
b2:
	cy = cx
	T = S
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 1 - S
	aU = d
	ai = 1
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = aU + T
	aj = I + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[33]))))
	if fA&70 == 0 {
		goto b5
	}
	aV = 1
	h = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = aj + h
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch cA - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto b6
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto e
	case 38:
		goto b7
	default:
	}
	switch cA - 194 {
	case 0:
		goto b8
	default:
	case 31:
		goto b9
	case 32:
		goto ca
	case 33:
		goto cb
	case 45:
		goto cc
	}
e:
	if h == 0 {
		aT = aT + aV
		aU = aU + aV
		ai = ai + aV
		goto b4
	}
b5:
	if cz != 92 {
		goto s
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	if fO != 117 {
		goto s
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[33]))))
	if fQ&8 == 0 {
		goto s
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(I+4))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[33]))))
	if fS&8 == 0 {
		goto s
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[33]))))
	if fU&8 == 0 {
		goto s
	}
	cH = 8
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(I+6))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[33]))))
	if fW&cH != 0 {
		cy = cH
		T = ai + T
		goto b3
	}
s:
	m.StepsLeft = b - 1
	Fn21836(m, l0, cy&255, base.I64_extend_i32_u(aT+T), E)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(cI)
	aP = cI
	D = ai + T
	Q = S
	goto M
cd:
	R = g + 2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = aQ + R
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ah != 226 {
		goto cf
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aS+1))))
	if fp != 128 {
		goto P
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aS+2))))
	if cs&254 == 168 {
		goto cg
	}
P:
	R = R + 1
	goto ce
bW:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if fo != 160 {
		goto d
	}
	g = g + 2
	goto l
bX:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if fm != 154 {
		goto d
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if fn != 128 {
		goto d
	}
	g = g + 3
	goto l
bY:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	switch fk - 128 {
	case 0:
		goto ch
	case 1:
		goto ci
	default:
		goto d
	}
bZ:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if fi != 128 {
		goto d
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if fj != 128 {
		goto d
	}
	g = g + 3
	goto l
b0:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if fg != 187 {
		goto d
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if fh != 191 {
		goto d
	}
	g = g + 3
	goto l
bV:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	switch fd - 42 {
	case 0:
		goto cj
	default:
		goto d
	case 5:
		goto cd
	}
bU:
	g = g + 1
	goto l
cj:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if fe == 0 {
		goto d
	}
	ag = g + 4
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = aQ + ag
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp-1))))
	if cq != 47 {
		goto cl
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cp-2))))
	if ff == 42 {
		g = ag
		goto l
	}
cm:
	ag = ag + 1
	goto ck
cl:
	if cq == 0 {
		goto d
	}
	goto cm
ci:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if fl != 159 {
		goto d
	}
	g = g + 3
	goto l
ch:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if 0 <= base.I32_extend8_s(aR) {
		goto d
	}
	if 139 <= uint32(aR) {
		goto cn
	}
co:
	g = g + 3
	goto l
cn:
	cr = aR - 168
	if base.B2i32(7 < uint32(cr))|base.B2i32(int32(1)<<(uint(cr)%32)&131 == 0) != 0 {
		goto d
	}
	goto co
Q:
	g = cu + base.B2i32(ct != 0)
	goto l
cg:
	ct = cs
	cu = R + 2
	goto Q
cf:
	if base.B2i32(int32(1)<<(uint(ah)%32)&9217 == 0)|base.B2i32(13 < uint32(ah)) != 0 {
		goto P
	}
	ct = ah
	cu = R
	goto Q
b1:
	if cv != 92 {
		goto p
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	if fr != 117 {
		goto p
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+uint32(_consts[33]))))
	if ft&8 == 0 {
		goto p
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[33]))))
	if fv&8 == 0 {
		goto p
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(E+4))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[33]))))
	if fx&8 == 0 {
		goto p
	}
	cw = 8
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[33]))))
	if fz&cw == 0 {
		goto p
	}
	cx = cw
	goto b2
cp:
	U = h + 2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = aj + U
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if al != 226 {
		goto cr
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aX+1))))
	if fN != 128 {
		goto R
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aX+2))))
	if cE&254 == 168 {
		goto cs
	}
R:
	U = U + 1
	goto cq
b8:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fM != 160 {
		goto e
	}
	h = h + 2
	goto m
b9:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fK != 154 {
		goto e
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fL != 128 {
		goto e
	}
	h = h + 3
	goto m
ca:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	switch fI - 128 {
	case 0:
		goto ct
	case 1:
		goto cu
	default:
		goto e
	}
cb:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fG != 128 {
		goto e
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fH != 128 {
		goto e
	}
	h = h + 3
	goto m
cc:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fE != 187 {
		goto e
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fF != 191 {
		goto e
	}
	h = h + 3
	goto m
b7:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	switch fB - 42 {
	case 0:
		goto cv
	default:
		goto e
	case 5:
		goto cp
	}
b6:
	h = h + 1
	goto m
cv:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fC == 0 {
		goto e
	}
	ak = h + 4
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = aj + ak
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB-1))))
	if cC != 47 {
		goto cx
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cB-2))))
	if fD == 42 {
		h = ak
		goto m
	}
cy:
	ak = ak + 1
	goto cw
cx:
	if cC == 0 {
		goto e
	}
	goto cy
cu:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fJ != 159 {
		goto e
	}
	h = h + 3
	goto m
ct:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if 0 <= base.I32_extend8_s(aW) {
		goto e
	}
	if 139 <= uint32(aW) {
		goto cz
	}
cA:
	h = h + 3
	goto m
cz:
	cD = aW - 168
	if base.B2i32(7 < uint32(cD))|base.B2i32(int32(1)<<(uint(cD)%32)&131 == 0) != 0 {
		goto e
	}
	goto cA
S:
	h = cG + base.B2i32(cF != 0)
	goto m
cs:
	cF = cE
	cG = U + 2
	goto S
cr:
	if base.B2i32(int32(1)<<(uint(al)%32)&9217 == 0)|base.B2i32(13 < uint32(al)) != 0 {
		goto R
	}
	cF = al
	cG = U
	goto S
cB:
	V = i + 2
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = am + V
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if ao != 226 {
		goto cD
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if gd != 128 {
		goto T
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+2))))
	if cN&254 == 168 {
		goto cE
	}
T:
	V = V + 1
	goto cC
bG:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if gc != 160 {
		goto c
	}
	i = i + 2
	goto k
bH:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if ga != 154 {
		goto c
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if gb != 128 {
		goto c
	}
	i = i + 3
	goto k
bI:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	switch f8 - 128 {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
		goto c
	}
bJ:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if f6 != 128 {
		goto c
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if f7 != 128 {
		goto c
	}
	i = i + 3
	goto k
bK:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if f4 != 187 {
		goto c
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if f5 != 191 {
		goto c
	}
	i = i + 3
	goto k
bF:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	switch f1 - 42 {
	case 0:
		goto cH
	default:
		goto c
	case 5:
		goto cB
	}
bE:
	i = i + 1
	goto k
cH:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if f2 == 0 {
		goto c
	}
	an = i + 4
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = am + an
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK-1))))
	if cL != 47 {
		goto cJ
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cK-2))))
	if f3 == 42 {
		i = an
		goto k
	}
cK:
	an = an + 1
	goto cI
cJ:
	if cL == 0 {
		goto c
	}
	goto cK
cG:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if f9 != 159 {
		goto c
	}
	i = i + 3
	goto k
cF:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if 0 <= base.I32_extend8_s(aY) {
		goto c
	}
	if 139 <= uint32(aY) {
		goto cL
	}
cM:
	i = i + 3
	goto k
cL:
	cM = aY - 168
	if base.B2i32(7 < uint32(cM))|base.B2i32(int32(1)<<(uint(cM)%32)&131 == 0) != 0 {
		goto c
	}
	goto cM
U:
	i = cP + base.B2i32(cO != 0)
	goto k
cE:
	cO = cN
	cP = V + 2
	goto U
cD:
	if base.B2i32(int32(1)<<(uint(ao)%32)&9217 == 0)|base.B2i32(13 < uint32(ao)) != 0 {
		goto T
	}
	cO = ao
	cP = V
	goto U
bM:
	ap = D + 1
	goto N
bN:
	a0 = D + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 + 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a0+d))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[37]))))
	if gh != 0 {
		a0 = a1
		goto cN
	}
	if cS == 58 {
		ap = a1
		goto N
	}
	a2 = a1 - 1
	goto bO
bP:
	if a3 == -1 {
		t = a3
		goto h
	}
	aH = a2
	goto t
bQ:
	cT = -1
	if F == cT {
		t = cT
		goto h
	}
	aH = ap
	goto t
bR:
	W = cU + 1
	gm = 44646864
	gn = m.G0
	J = gn - 32
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(J))) = aI
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if a5 == 0 {
		goto cO
	}
	gp = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if gp != 0 {
		goto cP
	}
	bc = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = bc + 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(W+bc))))
	if gs == a5 {
		bc = c0
		goto cQ
	}
	bd = c0 - 1
V:
	aq = bd + F + 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aq))))
	if c1 == 44 {
		bf = aq
		goto O
	}
	if c1 == 125 {
		ae = aq
		goto q
	}
	be = aq
	goto bS
cO:
	bd = 0
	goto V
cP:
	a6 = 44646865
	a7 = a5
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = J + int32(uint32(a7)>>3)&28
	gq = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = int32(int64(gq) | int64(cW<<(uint(a7)%32)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cX != 0 {
		a6 = a6 + cW
		a7 = cX
		goto cR
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cY == 0 {
		bb = W
		goto W
	}
	a8 = W
	a9 = cY
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(J+int32(uint32(a9)>>3)&28)))
	if int32(uint32(gr)>>(uint(a9)%32))&1 == 0 {
		bb = a8
		goto W
	}
	ba = a8 + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cZ != 0 {
		a8 = ba
		a9 = cZ
		goto cS
	}
	bb = ba
W:
	bd = bb - W
	goto V
bT:
	if c2 != -2 {
		s = be
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = gu
	goto q
bq:
	db = c3
	dc = 0
	goto bt
cT:
	s = c
	goto f
x:
	dn = as + 1
	if dn != 5 {
		as = dn
		goto au
	}
	goto cT
av:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[38]))))
	if P != gB {
		goto x
	}
	goto aw
ay:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[32]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[32]))))
	if dh != di {
		dk = dh
		dl = di
		goto az
	}
	av = 1
	dj = df - av
	if uint32(av) < uint32(dj) {
		au = au + av
		bk = bk + av
		df = dj
		goto ax
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn21836(m, l0, 5, 5, 8913489)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto aC
cU:
	X = f + 2
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = e + X
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if ax != 226 {
		goto cW
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if gY != 128 {
		goto X
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bm+2))))
	if ds&254 == 168 {
		goto cX
	}
X:
	X = X + 1
	goto cV
bk:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if gX != 160 {
		goto b
	}
	f = f + 2
	goto j
bl:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if gV != 154 {
		goto b
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if gW != 128 {
		goto b
	}
	f = f + 3
	goto j
bm:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	switch gT - 128 {
	case 0:
		goto cY
	case 1:
		goto cZ
	default:
		goto b
	}
bn:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if gR != 128 {
		goto b
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if gS != 128 {
		goto b
	}
	f = f + 3
	goto j
bo:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if gP != 187 {
		goto b
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if gQ != 191 {
		goto b
	}
	f = f + 3
	goto j
bj:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	switch gM - 42 {
	case 0:
		goto c0
	default:
		goto b
	case 5:
		goto cU
	}
bi:
	f = f + 1
	goto j
c0:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if gN == 0 {
		goto b
	}
	aw = f + 4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = e + aw
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp-1))))
	if dq != 47 {
		goto c2
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dp-2))))
	if gO == 42 {
		f = aw
		goto j
	}
c3:
	aw = aw + 1
	goto c1
c2:
	if dq == 0 {
		goto b
	}
	goto c3
cZ:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if gU != 159 {
		goto b
	}
	f = f + 3
	goto j
cY:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if 0 <= base.I32_extend8_s(bl) {
		goto b
	}
	if 139 <= uint32(bl) {
		goto c4
	}
c5:
	f = f + 3
	goto j
c4:
	dr = bl - 168
	if base.B2i32(7 < uint32(dr))|base.B2i32(int32(1)<<(uint(dr)%32)&131 == 0) != 0 {
		goto b
	}
	goto c5
Y:
	f = du + base.B2i32(dt != 0)
	goto j
cX:
	dt = ds
	du = X + 2
	goto Y
cW:
	if base.B2i32(int32(1)<<(uint(ax)%32)&9217 == 0)|base.B2i32(13 < uint32(ax)) != 0 {
		goto X
	}
	dt = ax
	du = X
	goto Y
bf:
	bv = 0
	goto L
bg:
	bo = 44646865
	bp = bn
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = K + int32(uint32(bp)>>3)&28
	g3 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = int32(int64(g3) | int64(dw<<(uint(bp)%32)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if dx != 0 {
		bo = bo + dw
		bp = dx
		goto c6
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dy == 0 {
		bt = Y
		goto Z
	}
	bq = Y
	br = dy
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(br)>>3)&28)))
	if int32(uint32(g4)>>(uint(br)%32))&1 == 0 {
		bt = bq
		goto Z
	}
	bs = bq + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if dz != 0 {
		bq = bs
		br = dz
		goto c7
	}
	bt = bs
Z:
	bv = bt - Y
	goto L
be:
	if w|32 == 120 {
		goto c8
	}
	if uint32((w-58)&255) < 246 {
		z = C
		goto n
	}
	goto F
c8:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[33]))))
	if ha&8 == 0 {
		z = C
		goto n
	}
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(dC)
	by = c + 2
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = 1
	dE = by + dD
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(by+d+dD))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[33]))))
	if hc&8 != 0 {
		by = dE
		goto c9
	}
	aa = dE
	aC = dC
	goto v
a2:
	bC = 8653104
	bD = w + 44640560
	goto G
a3:
	bE = bz
	bF = 8653105
	goto H
a4:
	bC = 8653105
	bD = bA + 44640560
	goto G
a5:
	bE = bz
	bF = 8653106
	goto H
a7:
	m.StepsLeft = b - 1
	Fn21836(m, l0, 5, 6, 8913488)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto a8
a9:
	bH = -1
	goto J
I:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+uint32(_consts[32]))))
	bH = dM - ho
	goto J
bb:
	dM = 0
	goto I
bc:
	dN = dG
	goto bd
aY:
	aA = G + 3
	aB = d + bJ
	bL = int32(*(*int8)(unsafe.Add(a, uint32(aB+1))))
	if bK&223 != 69 {
		goto da
	}
	if bL <= 47 {
		goto db
	}
	dV = Z
dc:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aB+3))))
	switch dW - 43 {
	case 0, 2:
		goto dd
	default:
		bM = aA
		dX = dW
	}
de:
	if uint32((dX-58)&255) < 246 {
		r = bM
		goto g
	}
	bN = bM
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 1
	x = bN + dY
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+d+dY))))
	if 245 < uint32((bO-58)&255) {
		bN = x
		goto df
	}
	if bO == 46 {
		r = x
		goto g
	}
	dZ = x + d
	bP = int32(*(*int8)(unsafe.Add(a, uint32(dZ-1))))
	if bO&223 != 69 {
		goto dg
	}
	if base.B2i32(bP != 46)|base.B2i32(47 < bP)|base.B2i32(uint32(x-2) < uint32(c)) != 0 {
		r = x
		goto g
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dZ-2))))
	if uint32((hv-58)&255) < 246 {
		r = x
		goto g
	}
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hw)
	r = x
	goto g
aa:
	if 48 <= bR {
		aa = L
		aC = bQ
		goto v
	}
	if bR != 46 {
		r = L
		goto g
	}
	d1 = d0 - 1
	if uint32(d1) < uint32(c) {
		r = L
		goto g
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(d1+d))))
	if uint32((hx-58)&255) < 246 {
		r = L
		goto g
	}
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(d2)
	aa = L
	aC = bQ | d2
	goto v
da:
	L = aA
	d0 = G + 2
	bQ = Z
	bR = bL
	goto aa
db:
	if base.B2i32(bL != 46)|base.B2i32(uint32(bJ) < uint32(c)) != 0 {
		r = aA
		goto g
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32((ht-58)&255) < 246 {
		r = aA
		goto g
	}
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(dU)
	dV = Z | dU
	goto dc
dd:
	eU = 4
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aB+eU))))
	bM = G + eU
	dX = hu
	goto de
dg:
	L = x
	d0 = x - 1
	bQ = dV | 2
	bR = bP
	goto aa
aS:
	ec = d4
	ed = 0
	goto aV
aO:
	en = ef
	eo = 0
	goto aR
dh:
	aH = b1
	goto t
aM:
	p = ab + 1
	B = eu
	goto z
i:
	goto dh
w:
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(h7)
	H = p + 2
	A = 9
	goto u
di:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	if h5 != 128 {
		goto i
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	if h6&254 != 168 {
		goto i
	}
	goto w
aN:
	if B == 92 {
		goto dj
	}
	if base.I32_extend8_s(B) <= 31 {
		goto dk
	}
	if B == 34 {
		goto dl
	}
	eB = A
dm:
	eC = eB
dn:
	H = p + 1
	A = eC
	goto u
dj:
	y = p + d
	b1 = p + 1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d+b1))))
	switch ex - 10 {
	case 0, 29, 108:
		goto w
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 83, 84, 85, 86, 87, 89, 90, 91, 93, 94, 95, 96, 97, 98, 99, 101, 102, 103, 105, 109:
		goto i
	case 3:
		goto do
	case 24, 37, 82, 88, 92, 100, 104, 106:
		goto ab
	case 38:
		goto dp
	case 107:
		goto dq
	case 110:
		goto dr
	default:
	}
	if ex == 226 {
		goto di
	}
	goto i
do:
	ez = p + 2
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ez))))
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(h2)
	if h1 == 10 {
		goto ds
	}
	eA = b1
dt:
	H = eA + 1
	A = 9
	goto u
dr:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[33]))))
	if hY&8 == 0 {
		goto i
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[33]))))
	if h0&8 == 0 {
		goto i
	}
	goto w
dp:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	if uint32((hW-58)&255) < 246 {
		goto w
	}
	goto i
ab:
	if A&255 == 7 {
		goto du
	}
	ey = A
dv:
	H = p + 2
	A = ey
	goto u
dq:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[33]))))
	if hP&8 == 0 {
		goto i
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+uint32(_consts[33]))))
	if hR&8 == 0 {
		goto i
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+uint32(_consts[33]))))
	if hT&8 == 0 {
		goto i
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[33]))))
	if hV&8 == 0 {
		goto i
	}
	goto ab
du:
	ey = 8
	goto dv
ds:
	eA = ez
	goto dt
dk:
	if B != 0 {
		h3 = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(h3)
		eC = 9
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	goto o
dl:
	eB = 9
	goto dm
aE:
	m.StepsLeft = b - 1
	Fn21843(m, l0, 11, eW, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = ia
	goto aI
aF:
	ic = q<<4 | 11
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ic)
	aF = 1
	goto y
aG:
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(q)
	id = 203
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(id)
	aF = 2
	goto y
aH:
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(q)
	ie = 219
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ie)
	ig = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(ig)
	aF = 3
	goto y
aJ:
	N = b4
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = N + d
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if b5 == 44 {
		cg = N
		goto ac
	}
	if b5 == 93 {
		ad = N
		goto r
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[37]))))
	if ip != 0 {
		goto dx
	}
	cf = N
dy:
	m.StepsLeft = b - 1
	eO = Fn21819(m, l0, cf)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if eO != -4 {
		goto dz
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cg = iy
ac:
	eP = cg + 1
	m.StepsLeft = b - 1
	ch = Fn21819(m, l0, eP)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if 0 < ch {
		N = ch
		goto dw
	}
	ci = ch
	eQ = eP
	goto aK
dx:
	ac = eG + 1
	iq = 44646864
	ir = m.G0
	O = ir - 32
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(O))) = aK
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if b6 == 0 {
		goto dA
	}
	is = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if is != 0 {
		goto dB
	}
	cd = 0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = cd + 1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ac+cd))))
	if iv == b6 {
		cd = eM
		goto dC
	}
	ce = eM - 1
ad:
	aG = ce + N + 1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d+aG))))
	if eN == 44 {
		cg = aG
		goto ac
	}
	if eN == 93 {
		ad = aG
		goto r
	}
	cf = aG
	goto dy
dA:
	ce = 0
	goto ad
dB:
	b7 = 44646865
	b8 = b6
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = O + int32(uint32(b8)>>3)&28
	it = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(eH))) = int32(int64(it) | int64(eI<<(uint(b8)%32)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if eJ != 0 {
		b7 = b7 + eI
		b8 = eJ
		goto dD
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eK == 0 {
		cc = ac
		goto ae
	}
	b9 = ac
	ca = eK
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(O+int32(uint32(ca)>>3)&28)))
	if int32(uint32(iu)>>(uint(ca)%32))&1 == 0 {
		cc = b9
		goto ae
	}
	cb = b9 + 1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if eL != 0 {
		b9 = cb
		ca = eL
		goto dE
	}
	cc = cb
ae:
	ce = cc - ac
	goto ad
dz:
	if eO != -3 {
		r = cf
		goto g
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = ix
	goto r
}
func Fn21875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c6, h, e, c7, c8, c9, bo, da, bp, db, dc, bq, br, dd, ah int32
	var bs, ai, aj, de, df, dg, bt, dh, bu, di, dj, dk, dl, dm, dn, do int32
	var dp, bv, bw, ak, bx, by, dq, bz, bA, dr, c, ds, dt, du, al, bB int32
	var bC, C, D, dv, bD, dw, dx, am, an, ao, bE, dy, dz, bF, bG, L int32
	var bH, bI, dA, dB, dC, z, bJ, dD, bK, dE, bL, dF, ap, bM, bN, dG int32
	var g, dH, dI, dJ, dK, aq, bO, dL, dM, bP, dN, dO, bQ, dP, bR, ar int32
	var dQ, dR, dS, bS, bT, bU, bV, bW, as, bX, dT, dU, dV, dW, at, bY int32
	var dX, dY, dZ, d0, d1, d, q, au, av, aw, ax, ay, az, aA, x, y int32
	var d2, r, s, d3, d4, j, aB, bZ, b0, N, aC, aD, aE, O, P, d5 int32
	var Q, R, d6, d7, aF, aG, aH, aI, aJ, aK, aL, aM, aN, n, o, d8 int32
	var k, l, d9, ea, aO, eb, ec, ed, ee, ef, eg, b1, eh, ei, ej, ek int32
	var el, em, en, eo, b2, t, b3, A, ep, eq, er, es, et, eu, ev, S int32
	var ew, ex, b4, ey, ez, eA, eB, eC, i, T, aP, b5, aQ, b6, b7, b8 int32
	var b9, aR, ca, eD, eE, cb, cc, cd, ce, cf, cg, ch, U, eF, eG, aS int32
	var aT, aU, ci, eH, eI, cj, ck, aV, eJ, cl, aW, eK, eL, cm, eM, E int32
	var aX, eN, eO, eP, eQ, V, cn, W, eR, eS, eT, eU, eV, eW, eX, eY int32
	var X, co, eZ, cp, e0, e1, e2, Y, cq, cr, e3, e4, e5, e6, e7, Z int32
	var cs, aY, e8, ct, e9, cu, fa, fb, cv, fc, fd, cw, aa, fe, ff, fg int32
	var fh, fi, fj, fk, cx, cy, fl, fm, fn, fo, fp, f, aZ, u, cz, fq int32
	var fr, fs, ft, cA, fu, fv, a0, fw, a1, fx, fy, fz, ab, fA, cB, a2 int32
	var fB, cC, cD, p, cE, fC, fD, a3, cF, v, a4, F, fE, a5, fF, a6 int32
	var cG, a7, a8, a9, cH, fG, fH, cI, w, cJ, G, fI, fJ, fK, fL, fM int32
	var fN, fO, ba, bb, bc, cK, fP, fQ, cL, H, bd, fR, cM, cN, fS, fT int32
	var fU, fV, fW, fX, fY, cO, cP, be, cQ, bf, cR, bg, ac, bh, cS, bi int32
	var cT, B, cU, fZ, f0, f1, bj, cV, cW, f2, f3, f4, cX, f5, ad, f6 int32
	var cY, f7, f8, f9, ae, bk, ga, gb, gc, gd, cZ, ge, c0, bl, gf, gg int32
	var gh, af, gi, c1, gj, gk, gl, ag, bm, gm, gn, gp, gq, c2, gr, gs int32
	var gt, gu, gv, c3, I, gw, bn, gx, gy, c4, gz, J, gA int32
	var c5 int64
	_, _, _, _, _, _, _, _ = dA, ep, eO, e0, fa, fq, fx, gx
	K = 0
	c6 = m.G0
	h = c6 - 80
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if c7 != 0 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if c8 != 0 {
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+77)))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(da)
	bp = l0 + 4
	db = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+78)))
	if dc&1 == 0 {
		goto I
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 2 <= ah {
		goto K
	}
L:
	if db&1 == 0 {
		goto M
	}
N:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+91)))
	if dj == 0 {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dk | 16
s:
	if l3 != 0 {
		goto O
	}
P:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if do&1 != 0 {
		goto Q
	}
	bA = l1 + 52
R:
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	c = Fn21511(m, l0, l2, dn, dr)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if l3 == 0 {
		goto S
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	du = dt - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+87)) = uint8(du)
	if c != 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if 0 < bB {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn21935(m, l0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn21758(m, e, l1)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m.G0 = h + 80
	m.StepsLeft = b
	return
t:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bL == 0 {
		goto V
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = dF + 12
	bM = -1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = bM + 1
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bL != dG {
		ap = ap + 16
		bM = bN
		goto W
	}
	g = bN
X:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if dH == 1 {
		goto Y
	}
Z:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(dK+g<<4)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dL = *(*int32)(unsafe.Add(a, uint32(bO)+372))
	if dL == 0 {
		goto u
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+201)))
	if dM != 0 {
		goto u
	}
	if g == 1 {
		goto aa
	}
	bP = 8538806
ab:
	m.StepsLeft = b - 1
	dN = Fn21928(m, l0, 9, bP, 0, aq)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto b
	}
u:
	if l2 != 0 {
		goto ac
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if dP == 1 {
		goto ad
	}
	if g == 1 {
		goto ae
	}
	bS = 11
af:
	bT = K
	bU = bS
ag:
	bV = bT
	bW = bU
ah:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(bX)+372))
	if dT == 0 {
		d = as
		goto k
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+201)))
	if dU != 0 {
		d = as
		goto k
	}
	m.StepsLeft = b - 1
	dV = Fn21928(m, l0, bW, as, bV, aq)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(bY)+372))
	if dX == 0 {
		d = at
		goto k
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+201)))
	if dY != 0 {
		d = at
		goto k
	}
	m.StepsLeft = b - 1
	dZ = Fn21928(m, l0, 9, at, 0, aq)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	d = d1
k:
	if d == 0 {
		goto v
	}
	q = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au == q {
		goto ai
	}
	if au&223 != 83 {
		goto aj
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if av == 0 {
		goto ak
	}
	if av&223 != 81 {
		goto al
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aw == 0 {
		goto am
	}
	if aw&223 != 76 {
		goto an
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ax == 0 {
		goto ao
	}
	if ax&223 != 73 {
		goto ap
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay == 0 {
		goto aq
	}
	if ay&223 != 84 {
		goto ar
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if az == 0 {
		goto as
	}
	if az&223 != 69 {
		goto at
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aA == 0 {
		goto au
	}
	if aA == 95 {
		goto av
	}
	x = 8808666
	y = aA + 44640560
g:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	r = d2
	s = x
e:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[32]))))
	if r != d4 {
		goto v
	}
av:
	j = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aB == j {
		goto aw
	}
	bZ = aB + 44640560
	b0 = aB & 223
	if b0 != 83 {
		goto ax
	}
	N = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aC == N {
		goto ay
	}
	if aC&223 != 84 {
		goto az
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aD == 0 {
		goto aA
	}
	if aD&223 != 65 {
		goto aB
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aE == 0 {
		goto aC
	}
	if aE&223 == 84 {
		goto i
	}
	O = aE + 44640560
	P = 8462308
n:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	Q = d5
	R = P
o:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[32]))))
	if Q == d7 {
		goto i
	}
	if b0 != 80 {
		n = bZ
		o = 8481286
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aF == 0 {
		goto aD
	}
	if aF&223 != 65 {
		goto aE
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aG == 0 {
		goto aF
	}
	if aG&223 != 82 {
		goto aG
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aH == 0 {
		goto aH
	}
	if aH&223 != 65 {
		goto aI
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if aI == 0 {
		goto aJ
	}
	if aI&223 != 77 {
		goto aK
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aJ == 0 {
		goto aL
	}
	if aJ&223 != 69 {
		goto aM
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if aK == 0 {
		goto aN
	}
	if aK&223 != 84 {
		goto aO
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if aL == 0 {
		goto aP
	}
	if aL&223 != 69 {
		goto aQ
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if aM == 0 {
		goto aR
	}
	if aM&223 != 82 {
		goto aS
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aN == 0 {
		goto aT
	}
	if aN&223 == 83 {
		goto i
	}
	n = aN + 44640560
	o = 8481295
d:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	k = o
	l = d8
c:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[32]))))
	if l != ea {
		goto l
	}
i:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if l2 != 0 {
		goto aU
	}
	if b1 != 2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8515101, h)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dE + 1
	goto b
I:
	bq = 0
	m.StepsLeft = b - 1
	br = Fn21522(m, e, bq, bp, bq)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if br != 0 {
		bK = br
		goto x
	}
	goto J
a:
	m.StepsLeft = b
	return
K:
	bs = 4
	ai = ah<<(uint(bs)%32) - bs
	aj = ah + 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+16))
	df = *(*int32)(unsafe.Add(a, uint32(de+ai)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df)+78)))
	if dg&1 == 0 {
		goto aW
	}
aX:
	bu = aj - 1
	if 2 < uint32(bu) {
		ai = ai - 16
		aj = bu
		goto aV
	}
	goto L
aW:
	m.StepsLeft = b - 1
	bt = Fn21522(m, e, aj-2, bp, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if bt != 0 {
		bK = bt
		goto x
	}
	goto aX
M:
	di = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = di & -2
	goto N
O:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	dm = dl + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+87)) = uint8(dm)
	goto P
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if bw == 0 {
		goto aY
	}
	ak = bv + 12
	bx = -1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bx + 1
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bw != dq {
		ak = ak + 16
		bx = by
		goto aZ
	}
	bz = by
a0:
	bA = bv + bz<<4
	goto R
aY:
	bz = -32768
	goto a0
S:
	if c == 0 {
		goto b
	}
	goto t
T:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	C = 0
	D = bB
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bD = dv + C<<4
	dw = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if dw == 0 {
		z = D
		goto j
	}
	if bC == 0 {
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bD)))
	am = dx
	an = bC
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ao == bE {
		goto a3
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[32]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[32]))))
	if dy != dz {
		z = D
		goto j
	}
a4:
	bF = 1
	am = am + bF
	an = an + bF
	goto a2
j:
	bJ = C + 1
	if bJ < z {
		C = bJ
		D = z
		goto a1
	}
	goto U
y:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bG != 0 {
		goto a5
	}
	L = l0
a6:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+92))
	bI = int32(1) << (uint(C) % 32)
	if bH&bI != 0 {
		z = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L)+92)) = int32(int64(bH) | int64(bI))
	if C != 1 {
		z = D
		goto j
	}
	m.StepsLeft = b - 1
	dA = Fn21431(m, L)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(al)+20))
	z = dC
	goto j
a3:
	if ao != 0 {
		goto a4
	}
	goto y
a5:
	L = bG
	goto a6
V:
	g = -32768
	goto X
Y:
	m.StepsLeft = b - 1
	dI = Fn21960(m, l0, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto b
	}
	goto Z
aa:
	bP = 8538787
	goto ab
ac:
	if g == 1 {
		goto a7
	}
	bQ = 17
a8:
	bV = K
	bW = bQ
	goto ah
a7:
	bQ = 15
	goto a8
ad:
	bR = c + 52
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bR)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dQ != e {
		bR = ar + 24
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bT = dS
	bU = 30
	goto ag
ae:
	bS = 13
	goto af
l:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = d
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8764605, h - -64)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
v:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aO&4096 == 0 {
		goto m
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if eb&16 == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e)+412))
	if ec != 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if ed != 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+392))
	if aO&32768|base.B2i32(ee <= 0) != 0 {
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+416))
	if ef == 0 {
		goto i
	}
	goto l
ai:
	r = q
	s = 8808660
	goto e
aj:
	x = 8808660
	y = au + 44640560
	goto g
ak:
	r = q
	s = 8808661
	goto e
al:
	x = 8808661
	y = av + 44640560
	goto g
am:
	r = q
	s = 8808662
	goto e
an:
	x = 8808662
	y = aw + 44640560
	goto g
ao:
	r = q
	s = 8808663
	goto e
ap:
	x = 8808663
	y = ax + 44640560
	goto g
aq:
	r = q
	s = 8808664
	goto e
ar:
	x = 8808664
	y = ay + 44640560
	goto g
as:
	r = q
	s = 8808665
	goto e
at:
	x = 8808665
	y = az + 44640560
	goto g
au:
	r = q
	s = 8808666
	goto e
aw:
	k = 8481286
	l = j
	goto c
ax:
	O = bZ
	P = 8462305
	goto n
ay:
	Q = N
	R = 8462306
	goto o
az:
	O = aC + 44640560
	P = 8462306
	goto n
aA:
	Q = N
	R = 8462307
	goto o
aB:
	O = aD + 44640560
	P = 8462307
	goto n
aC:
	Q = N
	R = 8462308
	goto o
aD:
	k = 8481287
	l = j
	goto c
aE:
	n = aF + 44640560
	o = 8481287
	goto d
aF:
	k = 8481288
	l = j
	goto c
aG:
	n = aG + 44640560
	o = 8481288
	goto d
aH:
	k = 8481289
	l = j
	goto c
aI:
	n = aH + 44640560
	o = 8481289
	goto d
aJ:
	k = 8481290
	l = j
	goto c
aK:
	n = aI + 44640560
	o = 8481290
	goto d
aL:
	k = 8481291
	l = j
	goto c
aM:
	n = aJ + 44640560
	o = 8481291
	goto d
aN:
	k = 8481292
	l = j
	goto c
aO:
	n = aK + 44640560
	o = 8481292
	goto d
aP:
	k = 8481293
	l = j
	goto c
aQ:
	n = aL + 44640560
	o = 8481293
	goto d
aR:
	k = 8481294
	l = j
	goto c
aS:
	n = aM + 44640560
	o = 8481294
	goto d
aT:
	k = 8481295
	l = j
	goto c
m:
	if aO&32768 == 0 {
		goto i
	}
	goto l
w:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ej == 0 {
		goto ba
	}
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b2 != 0 {
		goto bc
	}
	t = l0
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	A = int32(1) << (uint(g) % 32)
	if b3&A != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = int32(int64(b3) | int64(A))
	if g != 1 {
		goto z
	}
	m.StepsLeft = b - 1
	ep = Fn21431(m, t)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
z:
	er = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = int32(int64(er) | int64(A))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	et = es | 1
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(et)
	if l2 == 0 {
		goto be
	}
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cy == 0 {
		goto bg
	}
	f = cy
	aZ = cx
bh:
	if aZ != 0 {
		goto bi
	}
	u = l0
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if cz&A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u)+92)) = int32(int64(cz) | int64(A))
	if g != 1 {
		goto A
	}
	m.StepsLeft = b - 1
	fq = Fn21431(m, u)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
A:
	fs = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = int32(int64(fs) | int64(A))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	cA = 1
	fu = ft | cA
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if fv != cA {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if fw <= a0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = a0 + 1
	fz = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ab = fz + a0*20
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+1)) = c5
	fA = 174
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(ab)+9)) = c5
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 0
B:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cB != 0 {
		goto bl
	}
	a2 = l0
bm:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+27)))
	if fB&8 != 0 {
		goto bn
	}
	p = 0
bo:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(fD)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	if cF != 0 {
		goto bp
	}
	G = cE
bq:
	if p == 0 {
		goto br
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if fI == 151 {
		goto bs
	}
	fL = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fL == fM {
		goto C
	}
	H = G
p:
	if H != 0 {
		goto bt
	}
bu:
	cN = g<<4 + fk
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if fS&8 != 0 {
		goto bv
	}
bw:
	fW = *(*int32)(unsafe.Add(a, uint32(cN)))
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = fX
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fW
	m.StepsLeft = b - 1
	Fn21944(m, l0, 8992404, h+16)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if l2 != 0 {
		goto bx
	}
	if cO == 1 {
		goto by
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = be - 1
	if uint32(cP) <= uint32(cQ) {
		goto bz
	}
	bf = 0
bA:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cR != 0 {
		goto bB
	}
	B = bf
bC:
	if B != 0 {
		goto bD
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	cX = f4
bE:
	if cX&255 != 1 {
		goto bF
	}
by:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+108))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if f6 <= ad {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ad + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ae = f9 + ad*20
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ae))) = 176
	bk = ad
bH:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+83)))
	if gb == 0 {
		goto bI
	}
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c0 != 0 {
		goto bK
	}
	bl = l0
bL:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+27)))
	gg = gf | 2
	*(*uint16)(unsafe.Add(a, uint32(bl)+27)) = uint16(gg)
bF:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if gi <= af {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = af + 1
	gl = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ag = gl + af*20
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ag))) = 156
	bm = af
bN:
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+83)))
	if gn == 0 {
		goto bO
	}
bP:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+g<<4)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	c3 = gv + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if gw <= bn {
		goto bQ
	}
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = bn + c4
	gz = *(*int32)(unsafe.Add(a, uint32(I)+104))
	J = gz + bn*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J))) = 101
	goto b
aU:
	if b1 == 2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = d
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8518296, h+48)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
ba:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ek == 0 {
		goto bR
	}
bS:
	m.StepsLeft = b - 1
	en = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	goto bb
bR:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	em = el | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(em)
	goto bS
bc:
	t = b2
	goto bd
be:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn21961(m, l0, g, 8618703, eu)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(S)+33)))
	if ew&64 == 0 {
		goto f
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if ex != 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b4 == 0 {
		goto bT
	}
	i = b4
bU:
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if b5 != 0 {
		goto bV
	}
	aR = K
bW:
	ca = *(*int32)(unsafe.Add(a, uint32(T)+68))
	if ca != 0 {
		goto bX
	}
	cc = T + 60
	cd = T - -64
bY:
	ce = 46129756
	cf = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cf == 0 {
		aV = ce
		goto q
	}
	cg = cd
	ch = cf
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(cg)))
	eF = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if aR != eF {
		goto E
	}
	eG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aS = aP
	aT = eG
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if aU == ci {
		goto b1
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[32]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[32]))))
	if eH != eI {
		goto E
	}
b2:
	cj = 1
	aS = aS + cj
	aT = aT + cj
	goto b0
f:
	goto bf
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ey == 0 {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	eB = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	i = eB
	goto bU
b3:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	eA = ez | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(eA)
	goto b4
bV:
	aQ = aP + 1
	b6 = b5
	b7 = K
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = (b7 + b6&223) * -1640531535
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if b9 != 0 {
		aQ = aQ + 1
		b6 = b9
		b7 = b8
		goto b5
	}
	aR = b8
	goto bW
bX:
	eD = *(*int32)(unsafe.Add(a, uint32(T)+56))
	eE = base.I32_rem_u_s(aR, eD)
	cb = ca + eE<<3
	cc = cb
	cd = cb + 4
	goto bY
q:
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if eJ != 0 {
		W = 0
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cl == 0 {
		goto f
	}
	aW = cl
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+24)))
	if eK != 0 {
		goto F
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+34)))
	if eL&8 != 0 {
		goto F
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cm != 0 {
		aW = cm
		goto b6
	}
	goto f
b7:
	aV = ce
	goto q
E:
	ck = ch - 1
	if ck != 0 {
		cg = U
		ch = ck
		goto bZ
	}
	goto b7
b1:
	if aU != 0 {
		goto b2
	}
	aV = U
	goto q
r:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	eS = eR | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(eS)
	m.StepsLeft = b - 1
	eT = Fn22078(m, S, l1, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21890(m, l0, eT, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	eX = eW & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+34)))
	if eY&8 != 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+108))
	co = X + 2
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if eZ <= X {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = X + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	Y = e2 + X*20
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(Y))) = 50
b9:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cr == 0 {
		goto ca
	}
	Z = cr
cb:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cs != 0 {
		goto cc
	}
	aY = l0
cd:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+27)))
	ct = 2
	e9 = e8 | ct
	*(*uint16)(unsafe.Add(a, uint32(aY)+27)) = uint16(e9)
	cu = 0
	m.StepsLeft = b - 1
	fa = Fn21925(m, Z, 71, 787, ct, cu, cu, -1)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+108))
	if cv <= 0 {
		goto G
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	fd = 4
	*(*uint16)(unsafe.Add(a, uint32(fc+cv*20-18))) = uint16(fd)
G:
	if W == 0 {
		goto f
	}
	cw = W ^ -1
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	ff = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	if fe+ff < 0 {
		goto ce
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	fi = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(fh+cw<<2))) = fi
	goto f
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = eM - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = E
	aX = *(*int32)(unsafe.Add(a, uint32(i)+108))
	eN = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if eN <= aX {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = aX + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+104))
	V = eQ + aX*20
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(V))) = 4294967346
	W = E
	goto r
F:
	goto cf
cg:
	m.StepsLeft = b - 1
	eO = Fn21529(m, i, 50, 1, E, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	W = E
	goto r
b8:
	cp = 0
	m.StepsLeft = b - 1
	e0 = Fn21529(m, i, 50, cp, co, cp)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto b9
ca:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e3 == 0 {
		goto ch
	}
ci:
	m.StepsLeft = b - 1
	e6 = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	Z = e6
	goto cb
ch:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	e5 = e4 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(e5)
	goto ci
cc:
	aY = cs
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn22073(m, aa, i, cw)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto f
bg:
	if cx == 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	fn = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = fn
	aZ = fp
	goto bh
cj:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	fm = fl | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(fm)
	goto ck
bi:
	u = aZ
	goto bj
bk:
	a1 = 0
	m.StepsLeft = b - 1
	fx = Fn21529(m, f, 174, a1, a1, a1)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto B
bl:
	a2 = cB
	goto bm
bn:
	cC = *(*int32)(unsafe.Add(a, uint32(a2)+176))
	if cC != 0 {
		goto cl
	}
	cD = 0
cm:
	p = cD
	goto bo
cl:
	cD = cC + 8
	goto cm
bp:
	v = cE
	a4 = cF
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+10)))
	if fE != 0 {
		w = v
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a5 != fF {
		w = v
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cG != 0 {
		goto co
	}
	if a6|base.B2i32(a3 == a5) != 0 {
		w = v
		goto h
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = v
	w = F
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cJ != 0 {
		v = w
		a4 = cJ
		goto cn
	}
	G = w
	goto bq
co:
	if a6 == 0 {
		w = v
		goto h
	}
	a7 = a6
	a8 = cG
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a9 == cH {
		goto cr
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[32]))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[32]))))
	if fG != fH {
		w = v
		goto h
	}
cs:
	cI = 1
	a7 = a7 + cI
	a8 = a8 + cI
	goto cq
cr:
	if a9 != 0 {
		goto cs
	}
	if a3 != a5 {
		goto cp
	}
	w = v
	goto h
br:
	H = G
	goto p
C:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	fO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ba = fN
	bb = fO
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bc == cK {
		goto cu
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[32]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[32]))))
	if fP == fQ {
		goto H
	}
	H = G
	goto p
bs:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = fK
	goto C
H:
	cL = 1
	ba = ba + cL
	bb = bb + cL
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = G
	H = p
	goto p
cu:
	if bc == 0 {
		goto cv
	}
	goto H
bt:
	bd = H
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn21963(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bd)+36))
	if cM != 0 {
		bd = cM
		goto cw
	}
	goto bu
bv:
	fT = *(*int32)(unsafe.Add(a, uint32(cN)))
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fU
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = fT
	m.StepsLeft = b - 1
	Fn21944(m, l0, 8846600, h+32)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto bw
bx:
	cX = cO
	goto bE
bz:
	bf = cP
	goto bA
bB:
	bg = cR
	ac = bf
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	if uint32(ac) < uint32(bh) {
		goto cy
	}
	cS = ac
cz:
	if uint32(cQ) < uint32(bh) {
		goto cA
	}
	bi = cS
cB:
	cT = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if cT != 0 {
		bg = cT
		ac = bi
		goto cx
	}
	B = bi
	goto bC
cy:
	cS = bh
	goto cz
cA:
	bi = ac
	goto cB
bD:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cU == 0 {
		goto cC
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+16))
	bj = f1 + 12
	cV = -1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = cV + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cU != f2 {
		bj = bj + 16
		cV = cW
		goto cD
	}
	m.StepsLeft = b - 1
	Fn21964(m, l0, B, cW)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	be = B
	goto D
cC:
	m.StepsLeft = b - 1
	Fn21964(m, l0, B, -32768)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	be = B
	goto D
bG:
	cY = 0
	m.StepsLeft = b - 1
	f7 = Fn21529(m, f, 176, g, cY, cY)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	bk = f7
	goto bH
bI:
	gc = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bk < 0 {
		goto cE
	}
	cZ = bk
cF:
	m.StepsLeft = b - 1
	Fn21519(m, f, gc+cZ*20, f5, 0)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto bJ
cE:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+108))
	cZ = gd - 1
	goto cF
bK:
	bl = c0
	goto bL
bM:
	c1 = 0
	m.StepsLeft = b - 1
	gj = Fn21529(m, f, 156, g, c1, c1)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	bm = gj
	goto bN
bO:
	gp = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bm < 0 {
		goto cG
	}
	c2 = bm
cH:
	m.StepsLeft = b - 1
	Fn21519(m, f, gp+c2*20, gh, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto bP
cG:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+108))
	c2 = gq - 1
	goto cH
bQ:
	m.StepsLeft = b - 1
	gx = Fn21529(m, I, 101, g, 1, c3)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, be, bf, bg, bh, bi, c, bj, v, bk, bl, bm, y, bn, bo, bp int32
	var bq, br, bs, bt, bu, d, bv, bw, bx, e, by, bz, bA, bB, bC, z int32
	var bD, f, bE, bF, bG, bH, bI, A, B, bJ, g, bK, bL, bM, bN, bO int32
	var C, D, E, bP, h, bQ, bR, bS, bT, bU, F, bV, i, bW, bX, bY int32
	var bZ, b0, G, H, b1, j, b2, b3, b4, b5, b6, I, b7, k, b8, b9 int32
	var ca, cb, cc, J, cd, l, ce, cf, cg, ch, ci, K, L, N, cj, n int32
	var ck, cl, cm, cn, co, O, P, cp, o, cq, cr, cs, ct, cu, Q, cv int32
	var p, cw, cx, cy, cz, cA, R, cB, q, cC, cD, cE, cF, cG, S, cH int32
	var r, cI, cJ, cK, cL, cM, T, U, cN, s, cO, cP, cQ, cR, cS, V int32
	var cT, t, cU, cV, cW, cX, cY, W, X, cZ, u, c0, c1, c2, c3, c4 int32
	var Y, c5, Z, c6, c7, aa, c8, ab, c9, da, db, dc, dd, w, de, df int32
	var dg, x, dh, di, dj, ac, dk, dl, ad, dm, ae, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, af, ag, dw, dx, ah, ai, dy, dz, aj, ak, dA, dB int32
	var al, am, dC, dD, an, ao, dE, dF, ap, aq, dG, dH, ar, as, dI, dJ int32
	var at, au, dK, dL, av, aw, dM, dN, ax, ay, dO, dP, az, aA, dQ, dR int32
	var aB, aC, dS, dT, aD, aE, dU, dV, aF, aG, dW, dX, aH, aI, dY, dZ int32
	var aJ, aK, d0, d1, aL, aM, d2, d3, aN, aO, d4, d5, aP, aQ, d6, d7 int32
	var aR, aS, d8, d9, aT, aU, ea, eb, aV, aW, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var eo, ep, eq, er, es, et, eu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bg, bz, bF, bL, bR, bX, b3, b9, cf, cl, cr, cx, cD, cJ, cP
	_, _, _, _ = cV, c1, c9, dn
	m.StepsLeft = b - 1
	Fn332(m, 44680368, l1, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 46103032
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[40])) = bf
	*(*int32)(unsafe.Add(a, _consts[39])) = 14644
	bg = 46099612
	bh = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = 14645
	*(*int32)(unsafe.Add(a, _consts[42])) = bh
	bi = m.G0
	c = bi - 880
	m.G0 = c
	bj = *(*int32)(unsafe.Add(a, _consts[43]))
	v = c + 548
	base.MemoryFill(m, v, int32(0), int32(332))
	bk = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, 8572266, 13, 1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = bl
	m.StepsLeft = b - 1
	bn = Fn781(m, v, bj, y)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = bn
	bp = *(*int32)(unsafe.Add(a, _consts[46]))
	bq = *(*int32)(unsafe.Add(a, _consts[47]))
	br = *(*int32)(unsafe.Add(a, _consts[48]))
	base.MemoryFill(m, v, int32(0), int32(332))
	bs = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, 8553141, 4, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = 44667136
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = bt
	m.StepsLeft = b - 1
	d = Fn781(m, v, br, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bp
	m.StepsLeft = b - 1
	Fn783(m, d, 2, c+144)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 8192
	bx = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	e = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, 8941246, 3, 1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = aX
	m.StepsLeft = b - 1
	bz = Fn805(m, d, e, c+528, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bB&64 != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	z = bC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 4096
	bD = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	f = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, 8809831, 2, 1)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = aY
	m.StepsLeft = b - 1
	bF = Fn805(m, d, f, c+504, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bH&64 != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	A = bI - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23726(m, f)
	a = m.M
	b = m.StepsLeft
c:
	B = 4
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	g = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, 8875757, B, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = aZ
	m.StepsLeft = b - 1
	bL = Fn805(m, d, g, c+480, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bN&64 != 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	C = bO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn23726(m, g)
	a = m.M
	b = m.StepsLeft
d:
	D = 4
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = D
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = E
	bP = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	h = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, 8846226, D, E)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	a0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = a0
	m.StepsLeft = b - 1
	bR = Fn805(m, d, h, c+456, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bT&64 != 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	F = bU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn23726(m, h)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 2
	bV = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	i = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, 8846133, 3, 1)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = a1
	m.StepsLeft = b - 1
	bX = Fn805(m, d, i, c+432, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bZ&64 != 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	G = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn23726(m, i)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 4
	H = 3
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = H
	b1 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	j = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, 8847822, H, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = a2
	m.StepsLeft = b - 1
	b3 = Fn805(m, d, j, c+408, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b5&64 != 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	I = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn23726(m, j)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 61440
	b7 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	k = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, 8884212, 10, 1)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = a3
	m.StepsLeft = b - 1
	b9 = Fn805(m, d, k, c+384, 1, 0, c+88)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cb&64 != 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	J = cc - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn23726(m, k)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 0
	cd = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	l = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, 8848418, 3, 1)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = a4
	m.StepsLeft = b - 1
	cf = Fn805(m, d, l, c+360, 1, 0, c+80)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ch&64 != 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	K = ci - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn23726(m, l)
	a = m.M
	b = m.StepsLeft
i:
	L = 4
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = L
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = N
	cj = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	n = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, 8833974, L, N)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = a5
	m.StepsLeft = b - 1
	cl = Fn805(m, d, n, c+336, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cn&64 != 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	O = co - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn23726(m, n)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 4
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = P
	cp = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	o = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, 8928544, 3, P)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = a6
	m.StepsLeft = b - 1
	cr = Fn805(m, d, o, c+312, 1, 0, c - -64)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ct&64 != 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = cu - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn23726(m, o)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 16
	cv = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	p = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, 8856769, 7, 1)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = a7
	m.StepsLeft = b - 1
	cx = Fn805(m, d, p, c+288, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cz&64 != 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	R = cA - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn23726(m, p)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 17
	cB = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	q = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, 8922358, 14, 1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = a8
	m.StepsLeft = b - 1
	cD = Fn805(m, d, q, c+264, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cF&64 != 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	S = cG - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn23726(m, q)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 18
	cH = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	r = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, 8943575, 14, 1)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = a9
	m.StepsLeft = b - 1
	cJ = Fn805(m, d, r, c+240, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cL&64 != 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	T = cM - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn23726(m, r)
	a = m.M
	b = m.StepsLeft
n:
	U = 4
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 2
	cN = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	s = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, 8951619, U, 1)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ba = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = ba
	m.StepsLeft = b - 1
	cP = Fn805(m, d, s, c+216, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cR&64 != 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	V = cS - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn23726(m, s)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 3
	cT = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	t = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, 8924919, 6, 1)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bb
	m.StepsLeft = b - 1
	cV = Fn805(m, d, t, c+192, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cX&64 != 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	W = cY - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = W
	if W != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn23726(m, t)
	a = m.M
	b = m.StepsLeft
p:
	X = 4
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = X
	cZ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	u = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, 8943813, 6, 1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = bc
	m.StepsLeft = b - 1
	c1 = Fn805(m, d, u, c+168, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if c3&64 != 0 {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn23726(m, u)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	c5 = Fn4552(m, d+44, 8607010, 21)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+328))
	aa = 0
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = 2
	m.StepsLeft = b - 1
	c9 = Fn266(m, Z+32, c7, aa, base.B2i32(c8 != ab), ab, aa)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = d
	db = *(*int32)(unsafe.Add(a, _consts[46]))
	dc = *(*int32)(unsafe.Add(a, _consts[47]))
	dd = *(*int32)(unsafe.Add(a, _consts[48]))
	w = c + 548
	base.MemoryFill(m, w, int32(0), int32(332))
	de = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, 8803284, 8, 1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = 44670736
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = df
	m.StepsLeft = b - 1
	x = Fn781(m, w, dd, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	m.StepsLeft = b - 1
	Fn783(m, x, 2, c)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dj = Fn4552(m, x+44, 8607010, 21)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+328))
	ad = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = 2
	m.StepsLeft = b - 1
	dn = Fn266(m, ac+32, dl, ad, base.B2i32(dm != ae), ae, ad)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = x
	dp = *(*int32)(unsafe.Add(a, _consts[51]))
	base.MemoryFill(m, w, int32(0), int32(332))
	dq = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, 8566645, 12, 1)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+868)) = 44672848
	*(*int32)(unsafe.Add(a, uint32(c)+788)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = dr
	m.StepsLeft = b - 1
	dt = Fn781(m, w, dp, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = dt
	m.G0 = c + 880
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	dv = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	af = Fn4552(m, dv, 8599987, 5)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	dx = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ah = Fn4552(m, dx, 8469442, 17)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	dz = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aj = Fn4552(m, dz, 8698989, 7)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	dB = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	al = Fn4552(m, dB, 8623291, 7)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	dD = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	an = Fn4552(m, dD, 8536372, 6)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	dF = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ap = Fn4552(m, dF, 8536237, 7)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	dH = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ar = Fn4552(m, dH, 8466779, 11)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	at = Fn4552(m, dJ, 8489639, 9)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	dL = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	av = Fn4552(m, dL, 8711555, 9)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	dN = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ax = Fn4552(m, dN, 8655379, 8)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	dP = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	az = Fn4552(m, dP, 8542295, 9)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	dR = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aB = Fn4552(m, dR, 8555593, 9)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	dT = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aD = Fn4552(m, dT, 8691086, 9)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	dV = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aF = Fn4552(m, dV, 8690922, 9)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	dX = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aH = Fn4552(m, dX, 8691076, 9)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aJ = Fn4552(m, dZ, 8680634, 8)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aL = Fn4552(m, d1, 8702159, 11)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aN = Fn4552(m, d3, 8705381, 11)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aP = Fn4552(m, d5, 8702044, 13)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aR = Fn4552(m, d7, 8462261, 5)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aT = Fn4552(m, d9, 8462305, 4)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	eb = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aV = Fn4552(m, eb, 8698908, 8)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto ah
	}
ai:
	ed = 0
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[77])) = ee
	eo = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[78])) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[79])) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[80])) = eq
	er = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[81])) = er
	es = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, _consts[82])) = es
	et = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[83])) = et
	eu = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, _consts[84])) = eu
	ef = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ef
	eg = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[86])) = eg
	eh = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[87])) = eh
	ei = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ei
	ej = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ej
	ek = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ek
	el = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[91])) = el
	m.StepsLeft = b - 1
	em = Fn3200(m, 8553036, 44673584)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en == 0 {
		m.StepsLeft = b
		return em
	}
a:
	m.StepsLeft = b
	return 0
r:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	dw = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, _consts[53])) = dw
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = 14520
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	dy = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, _consts[55])) = dy
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = 14521
	goto u
v:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	dA = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, _consts[56])) = dA
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = 14522
	goto w
x:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	dC = *(*int32)(unsafe.Add(a, uint32(am)+56))
	*(*int32)(unsafe.Add(a, _consts[57])) = dC
	*(*int32)(unsafe.Add(a, uint32(am)+56)) = 14523
	goto y
z:
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	dE = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	*(*int32)(unsafe.Add(a, _consts[58])) = dE
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = 14524
	goto A
B:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	dG = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	*(*int32)(unsafe.Add(a, _consts[59])) = dG
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = 14525
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)+56))
	*(*int32)(unsafe.Add(a, _consts[60])) = dI
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = 14526
	goto E
F:
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	dK = *(*int32)(unsafe.Add(a, uint32(au)+56))
	*(*int32)(unsafe.Add(a, _consts[61])) = dK
	*(*int32)(unsafe.Add(a, uint32(au)+56)) = 14527
	goto G
H:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	dM = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	*(*int32)(unsafe.Add(a, _consts[62])) = dM
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = 14528
	goto I
J:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	*(*int32)(unsafe.Add(a, _consts[63])) = dO
	*(*int32)(unsafe.Add(a, uint32(ay)+56)) = 14529
	goto K
L:
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	*(*int32)(unsafe.Add(a, _consts[64])) = dQ
	*(*int32)(unsafe.Add(a, uint32(aA)+56)) = 14530
	goto M
N:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	dS = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	*(*int32)(unsafe.Add(a, _consts[65])) = dS
	*(*int32)(unsafe.Add(a, uint32(aC)+56)) = 14531
	goto O
P:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	dU = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	*(*int32)(unsafe.Add(a, _consts[66])) = dU
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = 14532
	goto Q
R:
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	dW = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	*(*int32)(unsafe.Add(a, _consts[67])) = dW
	*(*int32)(unsafe.Add(a, uint32(aG)+56)) = 14533
	goto S
T:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	*(*int32)(unsafe.Add(a, _consts[68])) = dY
	*(*int32)(unsafe.Add(a, uint32(aI)+56)) = 14534
	goto U
V:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	*(*int32)(unsafe.Add(a, _consts[69])) = d0
	*(*int32)(unsafe.Add(a, uint32(aK)+56)) = 14535
	goto W
X:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	*(*int32)(unsafe.Add(a, _consts[70])) = d2
	*(*int32)(unsafe.Add(a, uint32(aM)+56)) = 14536
	goto Y
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	*(*int32)(unsafe.Add(a, _consts[71])) = d4
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = 14537
	goto aa
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	*(*int32)(unsafe.Add(a, _consts[72])) = d6
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = 14538
	goto ac
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	*(*int32)(unsafe.Add(a, _consts[73])) = d8
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = 14539
	goto ae
af:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	*(*int32)(unsafe.Add(a, _consts[74])) = ea
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = 14540
	goto ag
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ec = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	*(*int32)(unsafe.Add(a, _consts[75])) = ec
	*(*int32)(unsafe.Add(a, uint32(aW)+56)) = 14541
	goto ai
}
func Fn23617(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = x*-24 + bn
	k = *(*int32)(unsafe.Add(a, _consts[92]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[93])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 44856920
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+44856912+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
