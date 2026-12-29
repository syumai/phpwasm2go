//go:build !arm64 && !amd64

package p24

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p18"
	"unsafe"
)

func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	ag = Fn9549(m)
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
	F = Fn9575(m, ak)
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
	aX = Fn2074(m)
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
	aZ = Fn2074(m)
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
	a1 = Fn2078(m)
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
	Fn2102(m, c, 8552944)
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
	Fn2102(m, c, 8661002)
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
	Fn2083(m, aW)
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
	af = Fn2036(m, c)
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
	x = Fn2103(m, c+76, 12)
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
	Fn2102(m, c, 8556999)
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
	Fn9527(m, af)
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
	bw = Fn2036(m, c)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bw
	C = c + 76
	m.StepsLeft = b - 1
	dT = Fn2104(m, C, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = dT
	m.StepsLeft = b - 1
	dU = Fn2104(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dU
	m.StepsLeft = b - 1
	dV = Fn2104(m, C, 2)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dV
	m.StepsLeft = b - 1
	dW = Fn2104(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dW
	m.StepsLeft = b - 1
	dX = Fn2104(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dX
	m.StepsLeft = b - 1
	dY = Fn2104(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	m.StepsLeft = b - 1
	Fn9527(m, bw)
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
	Fn9527(m, c0)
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
	Fn2083(m, bo)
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
	Fn2075(m, bp)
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
	Fn2075(m, bq)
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
	Fn1470(m, br)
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
	bb = Fn2036(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	z = c + 76
	m.StepsLeft = b - 1
	dN = Fn2103(m, z, 4)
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
	dO = Fn2103(m, z, 2)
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
	dP = Fn2103(m, z, 2)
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
	dQ = Fn2103(m, z, 2)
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
	dR = Fn2103(m, z, 2)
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
	dS = Fn2103(m, z, 2)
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
	Fn9527(m, bb)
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
	a6 = Fn2036(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6 + 1
	m.StepsLeft = b - 1
	dM = Fn2103(m, c+76, 9)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(dM)
	m.StepsLeft = b - 1
	Fn9527(m, a6)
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
	Fn2102(m, c, 8436811)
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
func Fn9774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, he, hf, hg, hh, hi, hj, b9, hk, ca, cb, hl, c, hm, s, cc int32
	var hn, cd, ho, aj, hp, hq, hr, hs, ce, cf, ht, hu, Z, z, hv, hw int32
	var hx, p, hy, a7, hz, cg, ch, ci, cj, hA, ck, hB, hC, cl, a8, hD int32
	var S, T, cm, hE, a9, cn, co, hF, cp, hG, cq, cr, ak, al, cs, ba int32
	var ct, hH, hI, hJ, cu, cv, hK, bb, hL, hM, cw, hN, cx, hO, hP, am int32
	var hQ, cy, hR, hS, hT, hU, hV, hW, cz, hX, cA, hY, hZ, bc, cB, f int32
	var h0, h1, h2, cC, h3, cD, h4, h5, h6, cE, h7, cF, h8, h9, ia, cG int32
	var an, ib, cH, ic, id, ie, ig, ih, ii, cI, ij, cJ, ik, il, cK, cL int32
	var im, in, io, ip, iq, ir, cM, is, cN, it, iu, iv, cO, iw, cP, ix int32
	var iy, iz, cQ, cR, iA, iB, iC, cS, cT, cU, bd, iD, iE, cV, iF, cW int32
	var iG, iH, be, iI, cX, iJ, iK, iL, ao, iM, ap, iN, cY, cZ, c0, iO int32
	var iP, aq, iQ, iR, iS, c1, iT, iU, ar, iV, iW, c2, c3, iX, as, iY int32
	var iZ, at, c4, i0, c5, i1, i2, i3, i4, i5, i6, i7, i8, c6, i9, c7 int32
	var ja, jb, jc, jd, c8, je, c9, jf, da, jg, jh, au, ji, db, jj, dc int32
	var jk, jl, dd, jm, jn, jo, de, bf, jp, jq, jr, js, df, jt, ju, dg int32
	var jv, aa, jw, jx, jy, dh, jz, jA, jB, jC, jD, bg, I, jE, di, jF int32
	var jG, jH, jI, bh, jJ, jK, jL, jM, dj, jN, jO, jP, jQ, jR, jS, bi int32
	var jT, jU, jV, jW, dk, jX, jY, dl, jZ, j0, j1, j2, dm, j3, j4, dn int32
	var j5, j6, j7, do, av, dp, j8, j9, ka, kb, kc, kd, ke, kf, kg, dq int32
	var kh, dr, ki, kj, kk, kl, ds, km, dt, kn, du, ko, kp, aw, kq, dv int32
	var kr, dw, ks, kt, dx, ku, kv, kw, kx, ky, dy, kz, kA, kB, dz, kC int32
	var dA, kD, kE, dB, kF, kG, kH, kI, dC, kJ, dD, kK, kL, dE, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, dF, kU, dG, kV, kW, dH, dI, kX, kY, kZ int32
	var bj, k0, k1, dJ, k2, dK, k3, k4, dL, k5, k6, k7, bk, k8, k9, dM int32
	var la, dN, lb, lc, ld, le, lf, ax, lg, ay, lh, li, lj, lk, ll, dO int32
	var dP, lm, dQ, ln, lo, lp, bl, lq, lr, x, bm, dR, ls, lt, az, dS int32
	var lu, dT, lv, lw, lx, ly, lz, dU, lA, dV, lB, dW, lC, dX, lD, lE int32
	var lF, dY, dZ, lG, d0, lH, lI, lJ, lK, lL, lM, d1, lN, d2, lO, lP int32
	var lQ, d3, d4, lR, d5, lS, lT, d6, lU, lV, lW, d7, lX, lY, lZ, l5 int32
	var d8, l6, d9, l7, l8, l9, ea, ma, eb, ec, mb, mc, ed, md, q, me int32
	var mf, mg, mh, ee, mi, mj, ef, mk, ml, mm, mn, eg, mo, eh, mp, mq int32
	var mr, ms, mt, mu, ei, mv, ej, mw, mx, my, ek, mz, el, mA, mB, mC int32
	var mD, mE, em, mF, en, mG, mH, mI, eo, mJ, ep, mK, mL, eq, mM, mN int32
	var er, mO, mP, es, mQ, et, mR, mS, mT, eu, mU, ev, mV, mW, mX, aA int32
	var mY, mZ, m0, ew, m1, ex, m2, m3, m4, ey, m5, ez, m6, m7, bn, m8 int32
	var eA, m9, na, eB, nb, eC, nc, nd, aB, ne, eD, nf, eE, ng, nh, ni int32
	var nj, nk, v, nl, nm, eF, w, aC, bo, bp, nn, no, bq, np, aD, eG int32
	var nq, nr, ns, eH, eI, br, eJ, eK, nt, aE, eL, nu, aF, eM, nv, nw int32
	var nx, r, ny, bs, nz, nA, bt, nB, aG, eN, nC, nD, y, nE, eO, nF int32
	var eP, eQ, eR, aH, ab, eS, nG, eT, nH, nI, eU, nJ, nK, nL, eV, nM int32
	var nN, l, eW, nO, nP, eX, nQ, nR, nS, nT, nU, nV, nW, nX, eY, nY int32
	var bu, eZ, g, A, aI, nZ, n0, e0, n1, n2, n3, e1, n4, n5, e2, e3 int32
	var e4, bv, n6, bw, n7, n8, U, e5, aJ, V, bx, j, n9, aK, e6, oa int32
	var e7, e8, ob, e9, oc, fa, od, by, aL, fb, aM, fc, oe, of, og, aN int32
	var oh, oi, oj, ok, ol, fd, om, fe, ff, fg, on, fh, oo, op, oq, or int32
	var os, bz, bA, aO, fi, ot, ou, fj, ov, fk, fl, ow, B, bB, ox, oy int32
	var oz, fm, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN int32
	var C, oO, oP, J, oQ, oR, fn, oS, oT, oU, oV, oW, fo, oX, oY, oZ int32
	var fp, o0, o1, o2, D, bC, o3, o4, o5, fq, o6, o7, o8, o9, pa, pb int32
	var pc, pd, pe, pf, pg, ph, pi, fr, ac, ad, bD, pj, fs, pk, pl, pm int32
	var pn, E, ft, po, ae, pp, bE, bF, pq, bG, aP, pr, ps, pt, pu, aQ int32
	var fu, pv, pw, px, py, pz, pA, pB, pC, pD, fv, pE, pF, fw, pG, fx int32
	var pH, aR, pI, pJ, af, pK, pL, fy, K, bH, aS, bI, pM, pN, pO, pP int32
	var bJ, bK, pQ, pR, fz, pS, pT, fA, pU, fB, pV, bL, pW, pX, bM, bN int32
	var pY, pZ, p0, p1, fC, p2, p3, p4, p5, p6, L, p7, p8, p9, fD, qa int32
	var qb, fE, qc, fF, qd, qe, qf, qg, qh, qi, qj, qk, ql, fG, qm, fH int32
	var fI, qn, aT, qo, fJ, qp, fK, qq, fL, qr, qs, aU, qt, fM, fN, fO int32
	var qu, qv, aV, qw, fP, qx, fQ, qy, qz, qA, ag, qB, qC, qD, qE, fR int32
	var qF, qG, fS, qH, fT, qI, qJ, fU, qK, qL, qM, qN, qO, fV, qP, fW int32
	var qQ, qR, bO, qS, t, F, h, aW, fX, fY, fZ, f0, bP, aX, e, u int32
	var qT, qU, bQ, qV, qW, f1, qX, qY, qZ, q0, q1, q2, q3, q4, q5, f2 int32
	var q6, q7, q8, q9, ra, rb, rc, rd, f3, re, rf, rg, rh, ri, rj, f4 int32
	var rk, rl, rm, rn, ro, rp, W, G, f5, f6, f7, f8, rq, f9, rr, ga int32
	var rs, gb, N, rt, ru, rv, O, rw, gc, gd, ge, rx, bR, gf, ry, aY int32
	var rz, rA, ah, gg, rB, rC, bS, bT, rD, gh, rE, rF, gi, rG, rH, aZ int32
	var gj, gk, rI, gl, bU, rJ, rK, rL, rM, gm, a0, rN, rO, gn, k, P int32
	var rP, rQ, H, bV, bW, rR, a1, gp, ai, rS, bX, bY, gq, gr, X, a2 int32
	var rT, rU, gs, Y, rV, rW, rX, rY, rZ, gt, r0, gu, r1, n, gv, r2 int32
	var r3, bZ, b0, r4, gw, b1, gx, a3, a4, r5, gy, r6, r7, gz, b2, gA int32
	var b3, b4, gB, r8, r9, sa, sb, sc, sd, gC, Q, se, sf, b5, sg, gD int32
	var sh, gE, gF, a5, si, sj, b6, gG, sk, sl, sm, sn, gH, so, sp, sq int32
	var sr, ss, st, i, gI, gJ, gK, su, b7, gL, sv, a6, sw, sx, gM, sy int32
	var gN, sz, sA, sB, gO, sC, gP, sD, sE, sF, gQ, sG, sH, gR, sI, gS int32
	var sJ, sK, sL, gT, sM, gU, sN, sO, sP, gV, gW, sQ, gX, sR, sS, gY int32
	var gZ, sT, sU, g0, sV, g1, sW, sX, sY, g2, g3, sZ, g4, s0, s1, g5 int32
	var s2, g6, s3, s4, g7, s5, s6, g8, s7, g9, s8, s9, ta, d int32
	var tb, tc, td, te, tf, tg, th, ti, tj, tk int64
	var tl, ha, hb, R, hc, b8, hd float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = he, hh, h0, in, ip, lv, oi, ow, oB, oD, oH, oJ, o2, o7, o9, pd
	_, _, _, _, _ = pf, pC, qg, qj, r2
	o = 0
	if l2 != 0 {
		goto aN
	}
	ca = o
	cb = o
aO:
	hl = m.G0
	c = hl - 80
	m.G0 = c
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(hm)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch s - 512 {
	case 0:
		goto aP
	case 1, 2:
		goto aQ
	case 3, 6, 7, 8, 14, 16, 17:
		goto I
	case 4:
		goto J
	case 5:
		goto aR
	case 9:
		goto aS
	case 10, 11:
		goto aT
	case 12:
		goto aU
	case 13:
		goto aV
	case 15:
		goto aW
	case 18:
		goto aX
	default:
	}
	switch s + -64 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	switch s - 259 {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
	}
	switch s - 770 {
	case 0:
		goto J
	case 1:
		goto a4
	default:
	}
	if s == 2 {
		goto a5
	}
	if s == 129 {
		goto a6
	}
	if s == 269 {
		goto a7
	}
	if s == 275 {
		goto a8
	}
	if s != 1028 {
		goto I
	}
	cc = -1
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if hn != 0 {
		d = cc
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ce
	if cd != 0 {
		goto a9
	}
	Z = ce
ba:
	m.StepsLeft = b - 1
	z = Fn10215(m, hs)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	p = Fn9575(m, (hw-int32(uint32(hx^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a7 = p + 8
	m.StepsLeft = b - 1
	Fn11811(m, a7, z)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if ch == cg {
		goto K
	}
	ci = p + 40
	cj = ch << 4
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+19)))
	if hA&2 == 0 {
		goto L
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)+176))
	if ck == 0 {
		goto L
	}
	hB = *(*int32)(unsafe.Add(a, _consts[1]))
	hC = *(*int32)(unsafe.Add(a, uint32(hB+ck)))
	cl = hC
bb:
	a8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if hD != 1 {
		goto bc
	}
	ak = a8
	al = ci
	cs = cj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(al))) = tc
	ba = 16
	ct = cs - ba
	if ct != 0 {
		ak = ak + ba
		al = al + ba
		cs = ct
		goto bd
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	*(*int32)(unsafe.Add(a, uint32(p))) = hq
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = aj
	hH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = hH | 16
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if hI&64 == 0 {
		goto be
	}
	cu = 6
bf:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = cu
	if Z != 0 {
		goto bg
	}
bh:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if hM == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hN = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = hN - 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if cx != 0 {
		goto d
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, hO)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
d:
	d = 0
b:
	m.G0 = c + 80
	if l2 != 0 {
		goto bi
	}
bj:
	m.StepsLeft = b
	return d
aN:
	he = 75659244
	hf = *(*int32)(unsafe.Add(a, _consts[2]))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = hg
	hh = 75659248
	hi = *(*int32)(unsafe.Add(a, _consts[3]))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if hj&65534 == 64 {
		goto bk
	}
	b9 = 4
bl:
	hk = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	*(*int32)(unsafe.Add(a, _consts[3])) = hk
	ca = hf
	cb = hi
	goto aO
bk:
	b9 = 20
	goto bl
f:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if s6 == 0 {
		goto M
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s7 = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = s7 - 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	if g9 != 0 {
		goto M
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, s8)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
M:
	ta = *(*int32)(unsafe.Add(a, _consts[4]))
	if ta != 0 {
		d = dd
		goto b
	}
	goto d
k:
	m.StepsLeft = b - 1
	g5 = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g5
	m.StepsLeft = b - 1
	g6 = Fn11485(m, g5, 0, c+56)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+9)))
	if s4 == 0 {
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	s5 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = s5 + 1
	goto f
c:
	d = -1
	goto b
N:
	gZ = 0
	m.StepsLeft = b - 1
	Fn12112(m, gZ, gY, gZ)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if sU == 0 {
		goto O
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sV = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = sV - 1
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	if g1 != 0 {
		goto O
	}
	sW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, sW)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
O:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if sY == 0 {
		goto c
	}
	g2 = -1
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	sZ = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(g3))) = g4
	if g4 != 0 {
		d = g2
		goto b
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12036(m, s0)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	d = g2
	goto b
P:
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if sH == 0 {
		goto Q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sI = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = sI - 1
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	if gS != 0 {
		goto Q
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, sJ)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
Q:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if sL == 0 {
		goto R
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sM = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = sM - 1
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if gU != 0 {
		goto R
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, sN)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
R:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if sP == 0 {
		goto c
	}
	gV = -1
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	sQ = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = sQ - 1
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	if gX != 0 {
		d = gV
		goto b
	}
	sR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12036(m, sR)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	d = gV
	goto b
aP:
	qA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if qA != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8668435, 0)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	p5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+8))
	L = -1
	p7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	p8 = Fn9774(m, c+40, p7, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if p8 != 0 {
		d = L
		goto b
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if fD != 6 {
		goto bn
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l2 != 0 {
		goto bo
	}
	fH = l4
	fI = s
bp:
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	aT = Fn10133(m, p6, qf, l2, qn)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if l2 != 0 {
		goto bq
	}
br:
	if aT == 0 {
		goto bs
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	qt = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qt
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	if fM&65280 == 0 {
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if fN&15 != 8 {
		goto bt
	}
	fO = 0
bu:
	if fO == 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn12041(m, l0)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
S:
	aV = 0
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if qw == aV {
		d = aV
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qx = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = qx - 1
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	if fQ != 0 {
		d = aV
		goto b
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, qy)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	d = aV
	goto b
aW:
	bD = -1
	pj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fs = Fn9776(m, pj, l2)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if fs == 0 {
		d = bD
		goto b
	}
	m.StepsLeft = b - 1
	pl = Fn9661(m, l0, fs)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	if pl != 0 {
		d = bD
		goto b
	}
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(pn)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(E)+8))
	po = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	if po != 0 {
		goto bw
	}
	af = ft << 4
	if 32769 <= uint32(af) {
		goto bx
	}
	fy = c - (af+15)&-16
	m.G0 = fy
	K = fy
by:
	bH = E + 12
	aS = 0
	bI = K
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(aS) < uint32(pM) {
		goto bA
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	pS = *(*int32)(unsafe.Add(a, uint32(fz)+20))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+64))
	m.StepsLeft = b - 1
	fA = m.T0[pT].(func(*base.Module, int32) int32)(m, fz)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if fA != 0 {
		goto bB
	}
bC:
	bM = K
	bN = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(pY) <= uint32(bN) {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn12037(m, bM)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	bM = bM + 16
	bN = bN + 1
	goto bD
J:
	v = -1
	nl = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if nl != 0 {
		d = v
		goto b
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nm != 516 {
		goto bF
	}
	eF = 12
bG:
	w = *(*int32)(unsafe.Add(a, uint32(eF+l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if s == 516 {
		goto bH
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	r = Fn9776(m, nx, l2)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if r == 0 {
		d = v
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bs&1 != 0 {
		goto bI
	}
	bt = bs
bJ:
	if bt != 0 {
		g = bt
		A = r
		goto i
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(nB)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(r)+260))
	if eN != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	y = Fn11435(m, r+44, aG)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if y != 0 {
		goto bL
	}
	nL = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if nL != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn10261(m, r, aG)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	d = v
	goto b
a0:
	ni = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if ni != 0 {
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn9926(m, l0, nj, l2, l2, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	d = o
	goto b
aQ:
	q = -1
	me = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	mf = Fn9774(m, c+56, me, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf != 0 {
		d = q
		goto b
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if mh == 1 {
		goto bN
	}
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mi != 514 {
		goto T
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if mj != 1 {
		goto T
	}
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ef
	goto d
I:
	ed = 0
	m.StepsLeft = b - 1
	Fn12112(m, ed, 8600639, ed)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto c
a6:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ld == 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	le = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = le
	ax = o
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(lg) <= uint32(ax) {
		d = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1+12+ax<<2)))
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if lh == 258 {
		goto bQ
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if dX != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
bS:
	lJ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lK = Fn9774(m, c+40, lJ, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK != 0 {
		goto bT
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if lU == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	lY = Fn9684(m, d6, c+56, c+40)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if lY == -1 {
		goto P
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if l5 == 0 {
		goto U
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l6 = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = l6 - 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	if d9 != 0 {
		goto U
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, l7)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
U:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if l9 == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ma = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = ma - 1
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	if eb != 0 {
		goto l
	}
	ec = c + 40
bV:
	mb = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.StepsLeft = b - 1
	Fn12036(m, mb)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
l:
	ax = ax + 1
	goto bP
a2:
	dL = c + 40
	k5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	k6 = Fn9774(m, dL, k5, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	m.StepsLeft = b - 1
	bk = Fn11876(m, l0, c+56, dL)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if k9 == 0 {
		d = bk
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	la = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = la - 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		d = bk
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, lb)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	d = bk
	goto b
a1:
	dI = c + 40
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	kY = Fn9774(m, dI, kX, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if kY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	m.StepsLeft = b - 1
	bj = Fn11871(m, l0, c+56, dI)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if k1 == 0 {
		d = bj
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k2 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = k2 - 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		d = bj
		goto b
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, k3)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	d = bj
	goto b
aX:
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	kN = Fn9774(m, c+56, kM, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		goto c
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if 2 <= uint32(kP) {
		goto bW
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	kR = Fn9774(m, l0, kQ, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kT == 0 {
		goto V
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kU = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = kU - 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if dG != 0 {
		goto V
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, kV)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
V:
	if kR != 0 {
		goto bX
	}
	dH = 0
bY:
	d = dH
	goto b
a4:
	dx = c + 56
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	kv = Fn9774(m, dx, ku, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	kx = Fn11884(m, dx)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if kx != 0 {
		goto bZ
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	kG = Fn9774(m, l0, kF, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kI == 0 {
		goto W
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = kJ - 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	if dD != 0 {
		goto W
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, kK)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
W:
	if kG != 0 {
		goto b0
	}
	dE = 0
b1:
	d = dE
	goto b
aV:
	av = -1
	dp = c + 56
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j9 = Fn9774(m, dp, j8, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if j9 != 0 {
		d = av
		goto b
	}
	m.StepsLeft = b - 1
	kb = Fn11884(m, dp)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb != 0 {
		goto b2
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ke = Fn9774(m, c+40, kd, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	kk = Fn11884(m, c+40)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk != 0 {
		goto b4
	}
	ds = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ds
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if km == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kn = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = kn - 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	if du != 0 {
		goto s
	}
	ko = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, ko)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
s:
	aw = 0
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kq == aw {
		d = aw
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = kr - 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	if dw != 0 {
		d = aw
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, ks)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	d = aw
	goto b
a3:
	dd = -1
	jm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	jn = Fn9774(m, c+56, jm, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn != 0 {
		d = dd
		goto b
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if de == bf {
		goto b6
	}
	switch de - 5 {
	case 0:
		goto b7
	case 1:
		goto b8
	case 2:
		goto b9
	case 3:
		goto ca
	case 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto cb
	case 13:
		goto cc
	default:
	}
	m.StepsLeft = b - 1
	jq = Fn11857(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = jq
	goto f
aU:
	at = -1
	c4 = c + 56
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = c + 76
	m.StepsLeft = b - 1
	i1 = Fn9774(m, c4, i0, l2, c5, l4)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 != 0 {
		d = at
		goto b
	}
	m.StepsLeft = b - 1
	i3 = Fn11884(m, c4)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
t:
	au = 0
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if ji == au {
		d = au
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jj = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = jj - 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	if dc != 0 {
		d = au
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, jk)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	d = au
	goto b
a8:
	if l2 == 0 {
		goto ce
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if iU == 1 {
		goto cf
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 0 {
		goto cg
	}
	as = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if iY&64 != 0 {
		goto ch
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto d
a5:
	if l2 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	iS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = iS
	d = o
	goto b
aZ:
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	ao = Fn10134(m, iK, l2, iL)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if ao != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto c
aY:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iI
	*(*int32)(unsafe.Add(a, uint32(l0))) = be
	if cX&65280 == 0 {
		d = o
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = iJ + 1
	d = o
	goto b
a7:
	cR = c + 56
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	iB = Fn9774(m, cR, iA, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB != 0 {
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if cS == 14 {
		goto ck
	}
	cT = 0
cl:
	if cS == 13 {
		goto cm
	}
	cU = cT
cn:
	m.StepsLeft = b - 1
	bd = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, l0, cR)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if iE == 0 {
		d = bd
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iF = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = iF - 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cW != 0 {
		d = bd
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, iG)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	d = bd
	goto b
aT:
	an = -1
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cH = c + 76
	m.StepsLeft = b - 1
	ic = Fn9774(m, c+56, ib, l2, cH, l4)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic != 0 {
		d = an
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ig = Fn9774(m, c+40, ie, l2, cH, l4)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig != 0 {
		goto co
	}
	cK = c + 40
	cL = c + 56
	im = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if im == 522 {
		goto cp
	}
	m.StepsLeft = b - 1
	ip = Fn11914(m, l0, cK, cL)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
cq:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if ir == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	is = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = is - 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	if cN != 0 {
		goto X
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, it)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
X:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if iv == 0 {
		goto Y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iw = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = iw - 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cP != 0 {
		goto Y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, ix)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
Y:
	iz = *(*int32)(unsafe.Add(a, _consts[4]))
	if iz != 0 {
		goto cr
	}
	cQ = 0
cs:
	d = cQ
	goto b
aS:
	am = -1
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = c + 76
	m.StepsLeft = b - 1
	hR = Fn9774(m, c+56, hQ, l2, cy, l4)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR != 0 {
		d = am
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	hU = Fn9774(m, c+40, hT, l2, cy, l4)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if hU != 0 {
		goto ct
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch bc - 1 {
	case 0:
		cB = 7821
		goto Z
	case 1:
		goto cu
	case 2:
		goto cv
	case 3:
		goto cw
	case 4:
		goto cx
	case 5:
		goto cy
	case 6:
		goto cz
	case 7:
		goto aa
	case 8:
		goto cA
	case 9:
		goto cB
	case 10:
		goto cC
	case 11:
		goto cD
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto cE
	case 14:
		goto cF
	case 15:
		goto cG
	case 16:
		goto cH
	case 17, 47:
		goto cI
	case 18:
		goto cJ
	case 19:
		goto cK
	case 20:
		goto cL
	default:
	}
	if bc == 53 {
		goto aa
	}
	if bc == 170 {
		goto cM
	}
cG:
	f = 7958
e:
	m.StepsLeft = b - 1
	h0 = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+56, c+40)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if h2 == 0 {
		goto ab
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = h3 - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto ab
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, h4)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
ab:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if h6 == 0 {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = h7 - 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		goto ac
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, h8)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
ac:
	ia = *(*int32)(unsafe.Add(a, _consts[4]))
	if ia != 0 {
		goto cN
	}
	cG = 0
cO:
	d = cG
	goto b
a9:
	cf = c + 56
	m.StepsLeft = b - 1
	ht = Fn9774(m, cf, cd, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht != 0 {
		d = cc
		goto b
	}
	Z = cf
	goto ba
a:
	m.StepsLeft = b
	return 0
L:
	cl = z + 32
	goto bb
bc:
	S = a8
	T = ci
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = 4
	hE = *(*int32)(unsafe.Add(a, uint32(S+cm)))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	cn = 8
	co = *(*int32)(unsafe.Add(a, uint32(S+cn)))
	*(*int32)(unsafe.Add(a, uint32(T+cn))) = co
	*(*int32)(unsafe.Add(a, uint32(T+cm))) = hE
	*(*int32)(unsafe.Add(a, uint32(T))) = a9
	if co&65280 != 0 {
		goto cQ
	}
cR:
	cp = 12
	hG = *(*int32)(unsafe.Add(a, uint32(S+cp)))
	*(*int32)(unsafe.Add(a, uint32(T+cp))) = hG
	cq = 16
	cr = S + cq
	if cr != a8+cj {
		S = cr
		T = T + cq
		goto cP
	}
	goto K
cQ:
	hF = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = hF + 1
	goto cR
be:
	hJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = hJ + 1
	cu = 262
	goto bf
bg:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = cv
	hK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = hK
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = bb
	if cv&65280 != 0 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 0
	goto bh
cS:
	hL = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = hL + 1
	goto cT
ct:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if hW == 0 {
		d = am
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hX = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = hX - 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA != 0 {
		d = am
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, hY)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	d = am
	goto b
Z:
	f = cB
	goto e
cu:
	cB = 7822
	goto Z
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	f = 7963
	goto e
cC:
	f = 7831
	goto e
cB:
	f = 7830
	goto e
cA:
	f = 7829
	goto e
cM:
	f = 7962
	goto e
cL:
	f = 6693
	goto e
cK:
	f = 6692
	goto e
cJ:
	f = 7961
	goto e
cI:
	f = 7960
	goto e
cH:
	f = 7959
	goto e
aa:
	f = 7828
	goto e
cz:
	f = 7827
	goto e
cy:
	f = 7826
	goto e
cx:
	f = 7825
	goto e
cw:
	f = 7824
	goto e
cD:
	f = 7832
	goto e
cv:
	f = 7823
	goto e
cN:
	cG = -1
	goto cO
co:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if ii == 0 {
		d = an
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ij = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = ij - 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	if cJ != 0 {
		d = an
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, ik)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	d = an
	goto b
cp:
	m.StepsLeft = b - 1
	in = Fn11913(m, l0, cK, cL)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto cq
cr:
	cQ = -1
	goto cs
ck:
	cT = 7957
	goto cl
cm:
	cU = 7956
	goto cn
cj:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	iN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	if cY&65280 == 0 {
		d = o
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if cZ&15 != 8 {
		goto cU
	}
	c0 = 0
cV:
	if c0 == 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	Fn12041(m, l0)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	d = o
	goto b
cU:
	c0 = cZ & 128
	goto cV
cW:
	iO = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = iO + 1
	d = o
	goto b
ci:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if iQ&64 == 0 {
		iR = *(*int32)(unsafe.Add(a, uint32(aq)))
		*(*int32)(unsafe.Add(a, uint32(aq))) = iR + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto d
ce:
	c1 = 0
	m.StepsLeft = b - 1
	Fn12112(m, c1, 8677161, c1)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto c
cf:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if iV&64 == 0 {
		iW = *(*int32)(unsafe.Add(a, uint32(ar)))
		*(*int32)(unsafe.Add(a, uint32(ar))) = iW + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto d
cg:
	c3 = 0
	m.StepsLeft = b - 1
	Fn12112(m, c3, 8445265, c3)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto c
ch:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto d
cd:
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	i6 = Fn9774(m, c+40, i5, l2, c5, l4)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i6 != 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	jc = Fn11884(m, c+40)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if jc != 0 {
		goto cY
	}
	c8 = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c8
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if je == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jf = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = jf - 1
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	if da != 0 {
		goto t
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, jg)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto t
cX:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if i8 == 0 {
		d = at
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = i9 - 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	if c7 != 0 {
		d = at
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, ja)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	d = at
	goto b
cY:
	c8 = 3
	goto cZ
b6:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jp
	td = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = td
	goto d
cc:
	m.StepsLeft = b - 1
	j6 = Fn11884(m, c+56)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 0 {
		goto c0
	}
	do = 2
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = do
	goto f
cb:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	jO = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	jP = Fn11817(m, jO)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = jP
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	switch jR - 1 {
	case 0:
		goto f
	default:
	case 4:
		goto c2
	case 6:
		goto c3
	}
ad:
	m.StepsLeft = b - 1
	dl = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j0)+24)) = dl
	j1 = *(*int32)(unsafe.Add(a, _consts[7]))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	m.StepsLeft = b - 1
	dm = Fn11472(m, dl, j2, c+56)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+9)))
	if j4 == 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	j5 = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = j5 + 1
	goto f
b9:
	switch bf - 5 {
	case 0:
		goto c4
	case 1, 2:
		goto k
	case 3:
		goto c5
	default:
	}
	if bf != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24013224
	goto f
b8:
	m.StepsLeft = b - 1
	df = Fn11870(m, c+56)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = df
	ju = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if ju&64 != 0 {
		goto c6
	}
	dg = 262
c7:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dg
	goto f
b7:
	m.StepsLeft = b - 1
	tl = Fn11869(m, c+56)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = tl
	goto f
c6:
	dg = 6
	goto c7
c5:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jw = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	jx = *(*int32)(unsafe.Add(a, _consts[8]))
	if jw == jx {
		goto k
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if jy != 0 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(dh)+100))
	if jz != 0 {
		goto q
	}
	jA = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if jA != 3203 {
		goto q
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if jB&-1073741824 == 1073741824 {
		goto q
	}
	m.StepsLeft = b - 1
	jC = Fn11750(m, aa)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = jC
	goto f
c4:
	ha = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(ha, ha) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11860(m, 7)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto k
q:
	bg = 1
	m.StepsLeft = b - 1
	I = Fn11806(m, c+56, bg)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 24013224
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jF = *(*int32)(unsafe.Add(a, uint32(di)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+24))
	if jG != 0 {
		bh = bg
		goto ae
	}
	jH = *(*int32)(unsafe.Add(a, uint32(di)+20))
	if jH != 24074648 {
		bh = bg
		goto ae
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bh = int32(uint32(jI&32) >> 5)
ae:
	m.StepsLeft = b - 1
	jJ = Fn11529(m, I, bh)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if jL&64 != 0 {
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(I)))
	dj = jM - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = dj
	if dj != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11500(m, I)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto f
c2:
	hb = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(hb, hb) != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn11860(m, 8)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto ad
c3:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bi = Fn11528(m, jS)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if jU&64 != 0 {
		goto c8
	}
	dk = bi
c9:
	jX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jX)+24)) = dk
	goto f
c8:
	m.StepsLeft = b - 1
	jV = Fn11466(m, bi)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	dk = jV
	goto c9
c0:
	do = 3
	goto c1
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto s
b3:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kg == 0 {
		d = av
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = kh - 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	if dr != 0 {
		d = av
		goto b
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, ki)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	d = av
	goto b
b4:
	ds = 3
	goto b5
bZ:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dy == 0 {
		goto da
	}
	m.StepsLeft = b - 1
	kz = Fn9774(m, l0, dy, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kB == 0 {
		goto af
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kC = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = kC - 1
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if dA != 0 {
		goto af
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, kD)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
af:
	if kz != 0 {
		goto db
	}
	dB = 0
dc:
	d = dB
	goto b
da:
	te = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tf
	goto d
db:
	dB = -1
	goto dc
b0:
	dE = -1
	goto b1
bW:
	tg = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = th
	goto d
bX:
	dH = -1
	goto bY
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24013224
	goto d
bQ:
	li = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lj = Fn9774(m, c+56, li, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj != 0 {
		goto dd
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if lp != 7 {
		goto de
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lq = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	lr = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	x = lr
	bm = lq
	dR = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm != 0 {
		goto dg
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if lz == 0 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lA = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = lA - 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	if dV != 0 {
		goto l
	}
	ec = c + 56
	goto bV
dd:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ll == 0 {
		goto c
	}
	dO = -1
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	lm = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = lm - 1
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if dQ != 0 {
		d = dO
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12036(m, ln)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d = dO
	goto b
de:
	gY = 8600588
	goto N
u:
	x = dS
	bm = bm - 1
	dR = az
	goto df
ag:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if lB == 0 {
		goto u
	}
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	lC = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = lC + 1
	goto u
dg:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if ls&4 != 0 {
		goto dh
	}
	lt = *(*int32)(unsafe.Add(a, uint32(x)+20))
	az = lt
	dS = x + 24
di:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if lu == 0 {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	lx = Fn11486(m, dT, x)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto ag
	}
	gY = 8799051
	goto N
dh:
	az = dR
	dS = x + 16
	goto di
dj:
	m.StepsLeft = b - 1
	lv = Fn11470(m, dT, az, x)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto ag
bR:
	m.StepsLeft = b - 1
	lD = Fn9774(m, c+56, dX, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD == 0 {
		goto bS
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if lF == 0 {
		goto c
	}
	dY = -1
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	lG = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = lG - 1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	if d0 != 0 {
		d = dY
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12036(m, lH)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	d = dY
	goto b
bT:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if lM == 0 {
		goto ah
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lN = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = lN - 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d2 != 0 {
		goto ah
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, lO)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
ah:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if lQ == 0 {
		goto c
	}
	d3 = -1
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lR = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = lR - 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if d5 != 0 {
		d = d3
		goto b
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12036(m, lS)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	d = d3
	goto b
bU:
	m.StepsLeft = b - 1
	lV = Fn11486(m, d6, c+40)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 0 {
		goto l
	}
	d7 = 0
	m.StepsLeft = b - 1
	Fn12112(m, d7, 8799051, d7)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto P
bN:
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ee
	goto d
T:
	mk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ml = Fn9774(m, c+40, mk, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml != 0 {
		goto dk
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if mr == 6 {
		goto ai
	}
	m.StepsLeft = b - 1
	ms = Fn11865(m, c+40)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if ms != 0 {
		goto ai
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mu == 0 {
		goto aj
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mv = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = mv - 1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	if ej != 0 {
		goto aj
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, mw)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
aj:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if my == 0 {
		d = q
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mz = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = mz - 1
	*(*int32)(unsafe.Add(a, uint32(ek))) = el
	if el != 0 {
		d = q
		goto b
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, mA)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	d = q
	goto b
dk:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mn == 0 {
		d = q
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mo = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = mo - 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	if eh != 0 {
		d = q
		goto b
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, mp)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	d = q
	goto b
ai:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if mC != 8 {
		goto dl
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mM = *(*int32)(unsafe.Add(a, uint32(eq)+16))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+19)))
	if mN&16 == 0 {
		goto dm
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	aA = Fn9745(m, l2, eq, mX, 0, l0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[4]))
	if mZ != 0 {
		goto dn
	}
	if aA == l0 {
		goto ak
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aA)))
	m8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = m8
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	if eA&65280 == 0 {
		goto ak
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = m9 + 1
ak:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if na == 0 {
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	nb = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = nb - 1
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	if eC != 0 {
		goto al
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, nc)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
al:
	aB = 0
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if ne == aB {
		d = aB
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nf = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = nf - 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	if eE != 0 {
		d = aB
		goto b
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, ng)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	d = aB
	goto b
dl:
	m.StepsLeft = b - 1
	Fn9608(m, c+56, c+40)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mE == 0 {
		goto am
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mF = *(*int32)(unsafe.Add(a, uint32(em)))
	en = mF - 1
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	if en != 0 {
		goto am
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, mG)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
am:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if mI == 0 {
		goto an
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = mJ - 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	if ep != 0 {
		goto an
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, mK)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
dm:
	er = 0
	m.StepsLeft = b - 1
	Fn12112(m, er, 8770988, er)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mP == 0 {
		goto ao
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mQ = *(*int32)(unsafe.Add(a, uint32(es)))
	et = mQ - 1
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	if et != 0 {
		goto ao
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, mR)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
ao:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if mT == 0 {
		d = q
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mU = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = mU - 1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	if ev != 0 {
		d = q
		goto b
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, mV)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	d = q
	goto b
dn:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if m0 == 0 {
		goto ap
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = m1 - 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	if ex != 0 {
		goto ap
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, m2)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
ap:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if m4 == 0 {
		d = q
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m5 = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ez != 0 {
		d = q
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, m6)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	d = q
	goto b
bF:
	eF = 16
	goto bG
i:
	aI = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aI != 1 {
		goto aq
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(nZ)+2)))
	if n0 != 1 {
		goto aq
	}
	e0 = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn9914(m, l0, g, n1, A, e0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	d = e0
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bu
	g = bu
	A = eZ
	goto i
bH:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bp&1 != 0 {
		goto do
	}
	bq = bp
dp:
	if bq != 0 {
		g = bq
		A = bo
		goto i
	}
	np = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(np)+8))
	m.StepsLeft = b - 1
	eG = Fn10284(m, aD)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if eG == 0 {
		goto dq
	}
	aF = eG
dr:
	eM = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if eM&1 == 0 {
		bu = aF
		eZ = bo
		goto ar
	}
	nv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(nv+eM))) = aF
	g = aF
	A = bo
	goto i
do:
	nn = *(*int32)(unsafe.Add(a, _consts[1]))
	no = *(*int32)(unsafe.Add(a, uint32(nn+bp)))
	bq = no
	goto dp
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	m.StepsLeft = b - 1
	Fn12112(m, 0, 9027962, c+16)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	d = v
	goto b
dq:
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(nr)+2)))
	if ns == 0 {
		goto v
	}
	eH = aD + 16
	eI = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	br = eI
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 0 {
		goto dt
	}
	eJ = br - 1
	eK = eJ + eH
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if nt != 92 {
		br = eJ
		goto ds
	}
	aE = eK
du:
	if aE == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	eL = Fn10285(m, aE+1, eH+eI+(aE^-1))
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if eL == 0 {
		goto v
	}
	aF = eL
	goto dr
dt:
	aE = 0
	goto du
bI:
	nz = *(*int32)(unsafe.Add(a, _consts[1]))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+bs)))
	bt = nA
	goto bJ
r:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eW&16 == 0 {
		goto dv
	}
	if eW&64 != 0 {
		goto dw
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+16)))
	if nQ&2 != 0 {
		goto dx
	}
dy:
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(nV)+2)))
	if 3 < uint32(nW) {
		g = l
		A = r
		goto i
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if nX&1 == 0 {
		g = l
		A = r
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if eY&1 == 0 {
		bu = l
		eZ = r
		goto ar
	}
	nY = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(nY+eY))) = l
	g = l
	A = r
	goto i
bK:
	m.StepsLeft = b - 1
	nC = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, r, aG)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	l = nC
	goto r
bL:
	eO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eO&1 != 0 {
		l = y
		goto r
	}
	nF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if nF == l2 {
		l = y
		goto r
	}
	if eO&4 == 0 {
		goto dz
	}
dA:
	nI = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if nI != 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	Fn11792(m, y, aG, l2)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	d = v
	goto b
dz:
	eP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if eP != 0 {
		goto dC
	}
	eQ = y
dD:
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	aH = eR
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		goto dF
	}
	if l2 != aH {
		goto dG
	}
	eT = 1
dH:
	if eT != 0 {
		l = y
		goto r
	}
	goto dA
dC:
	eQ = eP
	goto dD
dG:
	nH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = nH
	goto dE
dF:
	ab = l2
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 0
	if base.B2i32(ab == eS)|base.B2i32(eR == ab) != 0 {
		eT = base.B2i32(ab != eS)
		goto dH
	}
	nG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ab = nG
	goto dI
dB:
	eU = 0
	m.StepsLeft = b - 1
	Fn12112(m, eU, 8495840, eU)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	d = v
	goto b
bM:
	eV = 0
	m.StepsLeft = b - 1
	Fn12112(m, eV, 8495840, eV)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	d = v
	goto b
dv:
	m.StepsLeft = b - 1
	Fn10262(m, l)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	d = v
	goto b
dw:
	m.StepsLeft = b - 1
	Fn11793(m, l)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	d = v
	goto b
dx:
	nR = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nR
	m.StepsLeft = b - 1
	Fn12106(m, 8192, 8456054, c+32)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, _consts[4]))
	if nU != 0 {
		d = v
		goto b
	}
	goto dy
aq:
	n3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e1 = aI + n3 + 3
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n4 != 1 {
		goto dJ
	}
	e4 = e1
dK:
	bv = e4 << 4
	n6 = *(*int32)(unsafe.Add(a, _consts[9]))
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(n6-bw) < uint32(bv) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = bw + bv
	U = bw
	e5 = 0
dM:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = e5
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	aJ = 1
	V = o
	bx = aC + 12
	j = o
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(aJ-1) < uint32(n9) {
		goto dO
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if C == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+27)))
	if oO&8 != 0 {
		goto dP
	}
	J = 0
dQ:
	oQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fn = 0
	oS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	m.StepsLeft = b - 1
	Fn11937(m, l0, l2, C+16, g, oQ, C+48, J, j, oR, w+4, fn, c+56, oS, oT&2|V, fn)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if j == 0 {
		goto w
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if oV&64 != 0 {
		goto w
	}
	oW = *(*int32)(unsafe.Add(a, uint32(j)))
	fo = oW - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn11500(m, j)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
w:
	if J == 0 {
		goto x
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if oY&64 != 0 {
		goto x
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(J)))
	fp = oZ - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = fp
	if fp != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn11500(m, J)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
x:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+26)))
	if o1&4 != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = C
y:
	pi = *(*int32)(unsafe.Add(a, _consts[4]))
	if pi != 0 {
		goto dS
	}
	fr = 0
dT:
	d = fr
	goto b
dJ:
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(e2) < uint32(aI) {
		goto dU
	}
	e3 = aI
dV:
	e4 = n5 + e1 - e3
	goto dK
dU:
	e3 = e2
	goto dV
dL:
	m.StepsLeft = b - 1
	n7 = Fn10229(m, bv)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	U = n7
	e5 = 262144
	goto dM
m:
	aJ = aJ + 1
	V = ac
	bx = bx + 4
	j = ad
	goto dN
dO:
	aK = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aJ
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if e6 == 549 {
		goto dW
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	od = *(*int32)(unsafe.Add(a, uint32(fa)+28))
	by = aK
	aL = 0
	fb = e6
	aM = fa + od<<4 + 48
dX:
	fc = fb & 65535
	if fc == 4 {
		goto dY
	}
	m.StepsLeft = b - 1
	ok = Fn9774(m, aM, by, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if ok == -1 {
		goto dZ
	}
	if aL != 0 {
		goto d0
	}
d1:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	om = *(*int32)(unsafe.Add(a, uint32(fd)+28))
	*(*int32)(unsafe.Add(a, uint32(fd)+28)) = om + 1
	if fc == 4 {
		ac = V
		ad = j
		goto m
	}
d0:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ff = fe - 1
	fg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(fg) <= uint32(ff) {
		goto d2
	}
	fh = ff
d3:
	oo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo+fh*20)+11)))
	if op&2 == 0 {
		ac = V
		ad = j
		goto m
	}
	m.StepsLeft = b - 1
	Fn10230(m, g, fe)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
as:
	or = *(*int32)(unsafe.Add(a, uint32(c)+40))
	os = *(*int32)(unsafe.Add(a, uint32(or)+28))
	bz = 48
	bA = os
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bA == 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	Fn12037(m, bz+aO)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	bz = bz + 16
	bA = bA - 1
	goto d4
dW:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(oa)+8))
	m.StepsLeft = b - 1
	e8 = Fn10293(m, c+40, e7, c+76, c+56)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if e8 == 0 {
		goto as
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	by = e9
	aL = e7
	fb = oc
	aM = e8
	goto dX
dY:
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(by)+2)))
	if oe == 1 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 20
	if aL == 0 {
		goto d1
	}
	if j == 0 {
		goto d7
	}
	aN = j
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	oh = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oh
	m.StepsLeft = b - 1
	oi = Fn11469(m, aN, aL, c+56)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ac = V
	ad = aN
	goto m
d6:
	ac = 1
	ad = j
	goto m
d7:
	m.StepsLeft = b - 1
	of = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	aN = of
	goto d8
dZ:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	goto as
d2:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if on&64 == 0 {
		ac = V
		ad = j
		goto m
	}
	fh = fg
	goto d3
d5:
	fi = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if fi&134217728 != 0 {
		goto d9
	}
	fk = aO
	fl = fi
ea:
	if fl&262144 != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = fk
z:
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11500(m, j)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto c
d9:
	ot = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	m.StepsLeft = b - 1
	Fn11500(m, ot)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ov = *(*int32)(unsafe.Add(a, uint32(fj)+24))
	fk = fj
	fl = ov
	goto ea
eb:
	ow = 75658288
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, _consts[10])) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, _consts[9])) = oy
	*(*int32)(unsafe.Add(a, _consts[11])) = bB
	oz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fm = oz - B
	if fm == 16384 {
		goto ec
	}
	oF = *(*int32)(unsafe.Add(a, _consts[12]))
	if 31 < uint32(oF) {
		goto at
	}
	oG = *(*int32)(unsafe.Add(a, _consts[13]))
	if fm == oG {
		oH = 75659396
		oI = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = oI
		*(*int32)(unsafe.Add(a, _consts[14])) = B
		oJ = 75659400
		oK = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = oK + 1
		goto z
	}
at:
	m.StepsLeft = b - 1
	Fn9527(m, B)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto z
ec:
	oA = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(oA) {
		goto at
	}
	oB = 75659404
	oC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oC
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	oD = 75659408
	oE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = oE + 1
	goto z
dP:
	oP = *(*int32)(unsafe.Add(a, uint32(C)+44))
	J = oP
	goto dQ
dR:
	o2 = 75658288
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, _consts[10])) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, _consts[9])) = o4
	*(*int32)(unsafe.Add(a, _consts[11])) = bC
	o5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fq = o5 - D
	if fq == 16384 {
		goto ed
	}
	pb = *(*int32)(unsafe.Add(a, _consts[12]))
	if 31 < uint32(pb) {
		goto au
	}
	pc = *(*int32)(unsafe.Add(a, _consts[13]))
	if fq == pc {
		pd = 75659396
		pe = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = pe
		*(*int32)(unsafe.Add(a, _consts[14])) = D
		pf = 75659400
		pg = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = pg + 1
		goto y
	}
au:
	m.StepsLeft = b - 1
	Fn9527(m, D)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto y
ed:
	o6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(o6) {
		goto au
	}
	o7 = 75659404
	o8 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o8
	*(*int32)(unsafe.Add(a, _consts[16])) = D
	o9 = 75659408
	pa = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = pa + 1
	goto y
dS:
	fr = -1
	goto dT
A:
	m.StepsLeft = b - 1
	Fn12037(m, l0)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto c
B:
	p1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if p1 == 0 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = p2 | 256
	m.StepsLeft = b - 1
	Fn12037(m, l0)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	d = bD
	goto b
bw:
	m.StepsLeft = b - 1
	ae = Fn11441(m, ft)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	bE = 0
	bF = E + 12
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bE) < uint32(pq) {
		goto ef
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	pE = *(*int32)(unsafe.Add(a, uint32(fv)+20))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+64))
	m.StepsLeft = b - 1
	fw = m.T0[pF].(func(*base.Module, int32) int32)(m, fv)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if fw != 0 {
		goto eg
	}
eh:
	m.StepsLeft = b - 1
	Fn11500(m, ae)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	goto B
ef:
	bG = c + 56
	aP = *(*int32)(unsafe.Add(a, uint32(bF)))
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if pr != 549 {
		goto ei
	}
	ps = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = pt
	fu = pu
ej:
	m.StepsLeft = b - 1
	pv = Fn9774(m, bG, fu, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	if pv != -1 {
		goto ek
	}
el:
	m.StepsLeft = b - 1
	Fn11500(m, ae)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto A
av:
	bE = bE + 1
	bF = bF + 4
	goto ee
em:
	m.StepsLeft = b - 1
	pC = Fn11486(m, ae, c+56)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto av
ei:
	aQ = 0
	fu = aP
	goto ej
ek:
	if aQ == 0 {
		goto em
	}
	m.StepsLeft = b - 1
	px = Fn11469(m, ae, aQ, bG)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if px != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8445712, c)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, bG)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	goto el
eg:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	pH = *(*int32)(unsafe.Add(a, uint32(fx)+16))
	aR = 0
	m.StepsLeft = b - 1
	Fn10210(m, fw, fx, pH, aR, aR, aR, ae, aR)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto eh
bx:
	m.StepsLeft = b - 1
	pK = Fn9575(m, af)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	K = pK
	goto by
en:
	bH = bH + 4
	aS = aS + 1
	bI = bI + 16
	goto bz
bA:
	pN = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = b - 1
	pO = Fn9774(m, bI, pN, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if pO != -1 {
		goto en
	}
	bJ = K
	bK = aS
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == 0 {
		goto ep
	}
	m.StepsLeft = b - 1
	Fn12037(m, bJ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	bJ = bJ + 16
	bK = bK - 1
	goto eo
ep:
	if uint32(af) <= 32768 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn9527(m, K)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto A
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	pV = *(*int32)(unsafe.Add(a, uint32(fB)+16))
	bL = 0
	pW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	Fn10210(m, fA, fB, pV, bL, pW, K, bL, bL)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	goto bC
bE:
	if uint32(af) <= 32768 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9527(m, K)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto B
bn:
	m.StepsLeft = b - 1
	Fn10239(m, fD)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if qb == 0 {
		d = L
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qc = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = qc - 1
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	if fF != 0 {
		d = L
		goto b
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	d = L
	goto b
bo:
	qg = 75659244
	qh = *(*int32)(unsafe.Add(a, _consts[2]))
	qi = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = qi
	qj = 75659248
	qk = *(*int32)(unsafe.Add(a, _consts[3]))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ql&65534 == 64 {
		goto eq
	}
	fG = 4
er:
	qm = *(*int32)(unsafe.Add(a, uint32(l1+fG)))
	*(*int32)(unsafe.Add(a, _consts[3])) = qm
	fH = qk
	fI = qh
	goto bp
eq:
	fG = 20
	goto er
bq:
	*(*int32)(unsafe.Add(a, _consts[3])) = fH
	*(*int32)(unsafe.Add(a, _consts[2])) = fI
	goto br
bs:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fJ
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if qp == fJ {
		d = L
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qq = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = qq - 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	if fL != 0 {
		d = L
		goto b
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, qr)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	d = L
	goto b
bt:
	fO = fN & 128
	goto bu
bv:
	qu = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = qu + 1
	goto S
bm:
	ag = -1
	qB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	qC = Fn9774(m, c+56, qB, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if qC != 0 {
		d = ag
		goto b
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if qE == 1 {
		goto es
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if qF == 8 {
		goto et
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	qM = Fn9774(m, c+40, qL, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if qM != 0 {
		goto eu
	}
	bO = c + 40
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	t = (0 - qS&1) & 3
	F = m.G0
	h = F + -64
	m.G0 = h
	aW = c + 56
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	switch fX - 7 {
	case 0:
		gn = aW
		goto aw
	default:
		bP = fX
		aX = aW
	case 3:
		goto ev
	}
ew:
	switch bP - 6 {
	case 0:
		goto ex
	default:
	case 2:
		goto ey
	}
	if t != 3 {
		goto ez
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
h:
	m.G0 = h - -64
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if sx == 0 {
		goto ax
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sy = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = sy - 1
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	if gN != 0 {
		goto ax
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, sz)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
ax:
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if sB == 0 {
		goto ay
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sC = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = sC - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto ay
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn12036(m, sD)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
ay:
	sF = *(*int32)(unsafe.Add(a, _consts[4]))
	if sF != 0 {
		goto eB
	}
	gQ = 0
eC:
	d = gQ
	goto b
es:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fR)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fR
	goto d
et:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if qG == 0 {
		goto az
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qH = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = qH - 1
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	if fT != 0 {
		goto az
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, qI)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
az:
	fU = 0
	m.StepsLeft = b - 1
	Fn12112(m, fU, 8600278, fU)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	d = ag
	goto b
eu:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if qO == 0 {
		d = ag
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qP = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = qP - 1
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	if fW != 0 {
		d = ag
		goto b
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn12036(m, qQ)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	d = ag
	goto b
aw:
	k = *(*int32)(unsafe.Add(a, uint32(gn)))
	P = bO
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	switch rP - 4 {
	case 0:
		goto eE
	default:
	case 2:
		goto eF
	case 6:
		goto eG
	}
	if uint32(t-3) <= 4294967293 {
		goto eH
	}
	m.StepsLeft = b - 1
	rY = Fn10270(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	gt = rY
eI:
	switch gt - 4 {
	case 0:
		goto eJ
	default:
	case 2:
		goto eK
	}
	if 2 <= uint32(t-1) {
		goto eL
	}
	gu = 0
eM:
	i = gu
g:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gI&65280 == 0 {
		a6 = i
		goto aA
	}
	if gI&255 == 10 {
		goto eN
	}
	b7 = i
eO:
	gL = *(*int32)(unsafe.Add(a, uint32(b7)))
	sv = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = sv + 1
	a6 = b7
aA:
	tk = *(*int64)(unsafe.Add(a, uint32(a6)))
	sw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sw
	*(*int64)(unsafe.Add(a, uint32(l0))) = tk
	goto h
ev:
	fY = *(*int32)(unsafe.Add(a, uint32(aW)))
	fZ = fY + 8
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+16)))
	if f0 == 7 {
		gn = fZ
		goto aw
	}
	bP = f0
	aX = fZ
	goto ew
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
eP:
	m.StepsLeft = b - 1
	Fn10266(m, u, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
ey:
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	rt = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = rt + 1
	ru = *(*int32)(unsafe.Add(a, uint32(N)+20))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+28))
	m.StepsLeft = b - 1
	O = m.T0[rv].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, bO, t, l0)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if O != 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
n:
	rF = *(*int32)(unsafe.Add(a, uint32(N)))
	gi = rF - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = gi
	if gi != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11809(m, N)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	goto h
ex:
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = bO
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch qT {
	case 0:
		goto eS
	case 1, 2, 3, 5:
		goto D
	case 4:
		goto eT
	case 6:
		goto eU
	default:
		goto eP
	case 10:
		goto eV
	}
aB:
	f5 = 1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f7 = 0
	if G < f7 {
		goto eW
	}
	f8 = G + f5
eX:
	if uint32(f6) < uint32(f8) {
		goto eY
	}
	if G < 0 {
		goto eZ
	}
	f9 = G
e0:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(e+f9+16))))
	ga = rr<<2 + 75663200
e1:
	rs = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = rs
	gb = 6
e2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gb
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = W
	G = W
	goto aB
eT:
	rp = *(*int32)(unsafe.Add(a, uint32(u)))
	W = rp
	goto o
e3:
	m.StepsLeft = b - 1
	rn = Fn11857(m, u, 0)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	W = rn
	goto o
eV:
	rm = *(*int32)(unsafe.Add(a, uint32(u)))
	u = rm + 8
	goto eR
D:
	if t == 3 {
		goto E
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if rf&64 == 0 {
		goto e4
	}
e5:
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8787978, 0)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ri&64 != 0 {
		goto E
	}
	rj = *(*int32)(unsafe.Add(a, uint32(e)))
	f4 = rj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f4
	if f4 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
eS:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q9&64 == 0 {
		goto e6
	}
e7:
	m.StepsLeft = b - 1
	Fn10267(m, 0)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if rc&64 != 0 {
		goto D
	}
	rd = *(*int32)(unsafe.Add(a, uint32(e)))
	f3 = rd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f3
	if f3 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
eU:
	qU = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(qU)
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	qV = int32(*(*int8)(unsafe.Add(a, uint32(bQ)+16)))
	if 57 < qV {
		goto aC
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	f1 = 0
	m.StepsLeft = b - 1
	qX = Fn11850(m, bQ+16, qW, F+-16, f1, 1, f1, F+-4)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if qX != 4 {
		goto aC
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	if qZ != 1 {
		goto F
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q0&64 == 0 {
		goto e8
	}
e9:
	q2 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q2
	m.StepsLeft = b - 1
	Fn12106(m, 2, 9048910, F+-32)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q4&64 != 0 {
		goto F
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(e)))
	f2 = q5 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	if f2 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	goto C
F:
	q8 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	G = q8
	goto aB
aC:
	if t == 3 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10266(m, u, 0)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	goto C
e8:
	q1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q1 + 1
	goto e9
e6:
	ra = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ra + 1
	goto e7
E:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if rl != 5 {
		goto e3
	}
	R = *(*float64)(unsafe.Add(a, uint32(u)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(R)&9223372036854775807) {
		W = 0
		goto o
	}
	if base.F64_lt(R, float64(-2.147483648e+09))|base.F64_gt(R, float64(2.147483647e+09)) != 0 {
		goto fa
	}
	W = base.I32_trunc_sat_f64_s(R)
	goto o
e4:
	rg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = rg + 1
	goto e5
fa:
	hc = float64(4.294967296e+09)
	b8 = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), hc)), R)
	if base.F64_lt(b8, float64(0)) != 0 {
		goto fb
	}
	hd = b8
fc:
	W = base.I32_trunc_sat_f64_u(hd)
	goto o
fb:
	hd = base.F64_add(base.F64_ceil(b8), hc)
	goto fc
eW:
	f8 = f7 - G
	goto eX
eY:
	if t == 3 {
		gb = f5
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8815319, F+-48)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	ga = 75663124
	goto e1
eZ:
	f9 = f6 + G
	goto e0
eQ:
	if O != l0 {
		goto fd
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if rA != 10 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	gg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gg == 1 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gg - 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	rD = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = rD
	*(*int32)(unsafe.Add(a, uint32(l0))) = bT
	if gh&65280 == 0 {
		goto n
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = rE + 1
	goto n
fd:
	gc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if gc&65280 == 0 {
		aY = O
		goto aD
	}
	if gc&255 == 10 {
		goto ff
	}
	bR = O
fg:
	gf = *(*int32)(unsafe.Add(a, uint32(bR)))
	ry = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ry + 1
	aY = bR
aD:
	ti = *(*int64)(unsafe.Add(a, uint32(aY)))
	rz = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rz
	*(*int64)(unsafe.Add(a, uint32(l0))) = ti
	goto n
ff:
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	ge = gd + 8
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+17)))
	if rx == 0 {
		aY = ge
		goto aD
	}
	bR = ge
	goto fg
fe:
	tj = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	rB = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rB
	*(*int64)(unsafe.Add(a, uint32(l0))) = tj
	m.StepsLeft = b - 1
	Fn9571(m, ah)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto n
ez:
	if bP != 0 {
		goto fh
	}
	m.StepsLeft = b - 1
	Fn10268(m, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	aZ = 75657976
fi:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if gj == 10 {
		goto fj
	}
	gl = aZ
	bU = gj
fk:
	switch bU {
	case 0:
		gm = 8631125
		goto aE
	default:
	case 2:
		goto fl
	case 3:
		goto fm
	case 8:
		goto fn
	}
	m.StepsLeft = b - 1
	rM = Fn9610(m, bU)
	a = m.M
	b = m.StepsLeft
	a0 = rM
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8526588, h)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	goto eA
fh:
	aZ = aX
	goto fi
fj:
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+16)))
	gl = gk + 8
	bU = rI
	goto fk
aE:
	a0 = gm
	goto G
fm:
	gm = 8679773
	goto aE
fl:
	a0 = 8694171
	goto G
fn:
	rJ = *(*int32)(unsafe.Add(a, uint32(gl)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+16))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	a0 = rL + 16
	goto G
H:
	sd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gC = sd & 4
	Q = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if t != 1 {
		goto fo
	}
	if gC == 0 {
		goto aF
	}
	sm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(sm) <= uint32(Q) {
		goto aF
	}
	sn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gH = sn + Q<<4
	so = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+8)))
	if so != 0 {
		i = gH
		goto g
	}
aF:
	m.StepsLeft = b - 1
	sp = Fn11490(m, k, Q)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	i = sp
	goto g
p:
	if t != 1 {
		goto fp
	}
	m.StepsLeft = b - 1
	sb = Fn11475(m, k, n)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	i = sb
	goto g
eG:
	rV = *(*int32)(unsafe.Add(a, uint32(P)))
	P = rV + 8
	goto eD
eF:
	H = *(*int32)(unsafe.Add(a, uint32(P)))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(H)+16)))
	if 57 < bV {
		n = H
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bV <= 47 {
		goto fq
	}
fr:
	a1 = H + 16
	gp = F + -4
	ai = 0
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	bX = base.B2i32(rS == 45)
	bY = int32(*(*int8)(unsafe.Add(a, uint32(a1+bX))))
	if base.B2i32(bY == 48)&base.B2i32(2 <= uint32(bW)) != 0 {
		Y = ai
		goto j
	}
	gq = bW - bX
	gr = 10
	if base.B2i32(gr < gq)|base.B2i32(gq == gr)&base.B2i32(51 <= bY) != 0 {
		Y = ai
		goto j
	}
	X = bY - 48
	a2 = bX + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = X
	if bW == a2 {
		goto ft
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2))))
	gs = (rU - 48) & 255
	if 9 < uint32(gs) {
		Y = ai
		goto j
	}
	X = X*10 + gs
	a2 = a2 + 1
	goto fs
eE:
	rQ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = rQ
	goto H
fq:
	if bV != 45 {
		n = H
		goto p
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if uint32((rR-58)&255) < 246 {
		n = H
		goto p
	}
	goto fr
fu:
	if Y != 0 {
		goto H
	}
	n = H
	goto p
j:
	goto fu
ft:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if rT == 45 {
		goto fv
	}
	if X < 0 {
		Y = ai
		goto j
	}
fw:
	Y = 1
	goto j
fv:
	if X-1 < 0 {
		Y = ai
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0 - X
	goto fw
eJ:
	r1 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = r1
	goto H
eK:
	r0 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	n = r0
	goto p
eH:
	m.StepsLeft = b - 1
	rW = Fn10269(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	gt = rW
	goto eI
eL:
	gu = 75657976
	goto eM
fx:
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	gv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gv == 0 {
		goto fy
	}
	bZ = gv
fz:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(b0+(r4|bZ)<<2)))
	if gw == -1 {
		goto aG
	}
	b1 = gw + b0
	gx = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if gx == n {
		b3 = b1
		goto aH
	}
	a3 = b1
	a4 = gx
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if base.B2i32(a4 == 0)|base.B2i32(r5 != bZ) != 0 {
		goto aI
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if gy != r6 {
		goto aI
	}
	m.StepsLeft = b - 1
	r7 = Fn26274(m, a4+16, n+16, gy)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		b3 = a3
		goto aH
	}
aI:
	gz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if gz == -1 {
		goto aG
	}
	b2 = gz + b0
	gA = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if gA != n {
		a3 = b2
		a4 = gA
		goto fA
	}
	b3 = b2
aH:
	b4 = b3
fB:
	if b4 != 0 {
		i = b4
		goto g
	}
	gB = 75657976
	switch t - 1 {
	case 0, 3:
		goto fx
	case 1:
		goto fC
	case 2, 4:
		i = gB
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn10260(m, n)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	i = gB
	goto g
fy:
	m.StepsLeft = b - 1
	r2 = Fn11997(m, n)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = r3
	goto fz
aG:
	b4 = 0
	goto fB
fC:
	m.StepsLeft = b - 1
	r9 = Fn10259(m, k, n)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	i = r9
	goto g
fD:
	sr = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	ss = Fn10257(m, k, sr)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	i = ss
	goto g
fo:
	if gC != 0 {
		goto fE
	}
	gD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	sh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gE = gD + (sh|Q)<<2
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF == -1 {
		goto fG
	}
	a5 = gF + gD
	si = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if Q == si {
		goto fH
	}
fI:
	gE = a5 + 12
	goto fF
aJ:
	switch t {
	case 0:
		goto fJ
	default:
		i = gG
		goto g
	case 2:
		goto fD
	case 3, 5:
		goto aK
	}
aL:
	gG = 0
	goto aJ
fE:
	se = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(se) <= uint32(Q) {
		goto aL
	}
	sf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = sf + Q<<4
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	if sg == 0 {
		gG = b5
		goto aJ
	}
	i = b5
	goto g
fK:
	if b6 != 0 {
		i = b6
		goto g
	}
	goto aL
aM:
	goto fK
fG:
	b6 = 0
	goto aM
fH:
	sj = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if sj == 0 {
		b6 = a5
		goto aM
	}
	goto fI
aK:
	i = 75657976
	goto g
fJ:
	sk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	Fn10258(m, sk)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	goto aK
eN:
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	gK = gJ + 8
	su = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+17)))
	if su == 0 {
		a6 = gK
		goto aA
	}
	b7 = gK
	goto eO
eB:
	gQ = -1
	goto eC
bi:
	*(*int32)(unsafe.Add(a, _consts[3])) = cb
	*(*int32)(unsafe.Add(a, _consts[2])) = ca
	goto bj
}
func Fn13404(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gL, gM, qH, qI, bK, qJ, dn, bL, gN, do, dp, c, qK, dq, gO, qL int32
	var qM, qN, qO, j, qP, qQ, qR, gP, qS, qT, bM, gQ, qU, bN, gR, qV int32
	var qW, gS, qX, dr, qY, ds, Q, qZ, q0, q1, dt, q2, q3, q4, q5, q6 int32
	var gT, q7, gU, gV, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, du, gW, gX, gY int32
	var dv, bO, rw, rx, q, ry, rz, g, au, h, gZ, r, n, G, H, rA int32
	var g0, g1, bP, rB, g2, g3, g4, rC, g5, g6, g7, rD, g8, g9, ha, hb int32
	var rE, hc, hd, he, rF, hf, hg, hh, rG, hi, hj, hk, rH, hl, rI, hm int32
	var R, hn, N, ho, hp, av, aw, aU, rJ, hq, hr, dw, rK, hs, ht, hu int32
	var rL, hv, hw, rM, rN, hx, ax, hy, bQ, bR, dx, bS, rO, hz, hA, dy int32
	var hB, rP, rQ, hC, aV, aW, hD, bT, hE, bU, hF, hG, s, t, u, O int32
	var hH, rR, dz, dA, hI, rS, rT, rU, d, bV, rV, k, dB, hJ, rW, rX int32
	var rY, bW, aX, hK, S, rZ, T, dC, ay, r0, hL, hM, dD, dE, dF, dG int32
	var r1, hN, hO, hP, dH, dI, bX, bY, r2, hQ, r3, hR, hS, aY, r4, r5 int32
	var r6, r7, hT, hU, hV, dJ, aZ, a0, r8, hW, r9, hX, sa, hY, hZ, h0 int32
	var h1, h2, dK, U, V, sb, h3, sc, h4, sd, h5, se, h6, sf, h7, sg int32
	var h8, h9, a1, bZ, sh, si, sj, b0, sk, dL, sl, ia, ib, ic, dM, b1 int32
	var sm, sn, id, so, a2, sp, sq, sr, ie, az, dN, P, I, dO, W, ss int32
	var dP, X, st, ig, ih, su, ii, ij, sv, ik, il, sw, im, in, sx, io int32
	var ip, sy, iq, ir, sz, sA, is, a3, aA, aB, b2, sB, it, sC, iu, iv int32
	var sD, iw, ix, sE, sF, iy, iz, b3, dQ, b4, sG, iA, iB, sH, sI, iC int32
	var iD, v, w, sJ, iE, iF, dR, iG, sK, a4, sL, iH, sM, sN, sO, b5 int32
	var iI, x, iJ, iK, sP, sQ, iL, sR, iM, sS, iN, iO, sT, iP, sU, iQ int32
	var sV, iR, sW, iS, iT, iU, iV, a5, iW, iX, sX, sY, iY, sZ, b6, dS int32
	var y, iZ, i0, i1, s0, i2, s1, i3, i4, dT, i5, s2, aC, i6, b7, dU int32
	var i7, i8, i9, ja, dV, jb, jc, jd, b8, je, jf, jg, dW, dX, jh, ji int32
	var jj, jk, jl, jm, jn, jo, s3, b9, jp, jq, ca, dY, dZ, jr, d0, d1 int32
	var js, aD, d2, jt, s4, ju, jv, jw, jx, jy, jz, jA, jB, jC, a6, d3 int32
	var d4, jD, d5, d6, s5, s6, jE, aE, d7, jF, s7, jG, jH, d8, jI, s8 int32
	var jJ, jK, jL, s9, d9, ta, aj, tb, aF, tc, z, jM, td, jN, te, jO int32
	var tf, jP, tg, jQ, th, ti, jR, jS, ak, tj, tk, tl, J, jT, tm, tn int32
	var jU, to, tp, jV, jW, tq, jX, Y, tr, jY, A, jZ, j0, ts, tt, j1 int32
	var tu, j2, tv, j3, j4, tw, j5, tx, j6, ty, j7, tz, j8, j9, ka, a7 int32
	var kb, kc, kd, tA, tB, ke, a8, kf, tC, kg, kh, tD, ki, kj, ea, tE int32
	var tF, a9, cb, tG, Z, tH, kk, al, kl, tI, cc, tJ, eb, km, tK, tL int32
	var kn, tM, tN, ko, tO, tP, kp, kq, kr, cd, ks, tQ, tR, kt, ku, B int32
	var kv, tS, aa, tT, kw, tU, tV, kx, tW, tX, ky, tY, tZ, kz, t0, t1 int32
	var kA, t2, t3, kB, t4, t5, kC, t6, t7, kD, kE, kF, ba, kG, t8, kH int32
	var t9, kI, kJ, ua, ub, kK, ab, uc, kL, am, kM, ud, ce, ue, kN, kO int32
	var uf, ug, kP, uh, ui, kQ, kR, uj, uk, kS, kT, kU, cf, kV, ul, um int32
	var kW, kX, C, kY, un, ac, uo, kZ, up, uq, k0, ur, us, k1, ut, uu int32
	var k2, uv, uw, k3, ux, uy, k4, k5, uz, uA, k6, uB, uC, k7, k8, k9 int32
	var bb, la, uD, lb, uE, lc, ld, uF, uG, le, lf, uH, ad, ec, l, uI int32
	var lg, D, lh, li, uJ, uK, lj, lk, uL, ll, uM, lm, uN, ln, uO, lo int32
	var uP, lp, uQ, lq, lr, ls, lt, bc, lu, uR, uS, lv, lw, E, lx, ly int32
	var uT, uU, lz, uV, lA, uW, lB, uX, lC, uY, lD, uZ, lE, u0, lF, lG int32
	var lH, lI, bd, lJ, u1, u2, lK, lL, an, u3, lM, u4, lN, u5, lO, u6 int32
	var lP, lQ, be, u7, u8, lR, ao, u9, lS, va, lT, vb, lU, vc, lV, lW int32
	var bf, vd, ve, vf, lX, vg, aG, vh, cg, lY, ap, lZ, vi, ch, vj, l2 int32
	var vk, vl, l3, vm, vn, l4, vo, vp, l5, l6, l7, l8, l9, ci, vq, vr int32
	var ma, mb, vs, ed, ee, mc, md, aq, me, vt, cj, vu, mf, vv, vw, mg int32
	var mh, vx, vy, mi, vz, vA, mj, mk, ml, mm, ck, vB, vC, mn, ef, mo int32
	var mp, mq, F, mr, vD, ae, vE, ms, vF, vG, mt, mu, vH, vI, mv, vJ int32
	var vK, mw, vL, vM, mx, vN, vO, my, vP, vQ, mz, vR, vS, mA, mB, mC int32
	var mD, bg, vT, mE, vU, mF, mG, vV, vW, mH, mI, vX, vY, vZ, v0, cl int32
	var mJ, aH, v1, eg, mK, mL, mM, aI, eh, mN, v2, mO, mP, v3, v4, v5 int32
	var bh, v6, mQ, v7, mR, v8, v9, mS, mT, aJ, wa, mU, wb, wc, wd, mV int32
	var mW, af, mX, we, mY, mZ, wf, bi, ei, wg, wh, m0, m1, m2, wi, m3 int32
	var wj, m4, wk, wl, m5, wm, m6, wn, cm, m7, m8, ej, bj, ag, ar, wo int32
	var wp, ek, wq, el, em, en, m9, na, wr, nb, eo, ep, eq, ws, cn, er int32
	var nc, co, es, nd, et, eu, cp, ev, ne, wt, cq, ew, ex, ey, ez, eA int32
	var eB, wu, cr, wv, cs, ww, ct, eC, nf, cu, eD, cv, eE, eF, eG, eH int32
	var eI, cw, wx, cx, wy, cy, eJ, ng, nh, wz, eK, wA, ni, eL, wB, i int32
	var ah, f, nj, nk, nl, nm, nn, bk, no, np, nq, nr, ns, nt, nu, nv int32
	var nw, eM, nx, ny, nz, eN, nA, nB, nC, nD, nE, eO, nF, nG, nH, nI int32
	var nJ, nK, ai, p, e, bl, eP, eQ, eR, nL, nM, nN, K, L, wC, nO int32
	var wD, nP, wE, nQ, wF, nR, wG, nS, wH, nT, wI, nU, wJ, eS, eT, eU int32
	var nV, nW, nX, nY, eV, eW, wK, eX, nZ, n0, n1, cz, cA, eY, n2, eZ int32
	var e0, n3, wL, cB, e1, wM, wN, n4, n5, n6, n7, n8, n9, oa, aK, ob int32
	var aL, aM, wO, e2, wP, wQ, e3, wR, e4, wS, wT, wU, wV, wW, wX, wY int32
	var wZ, cC, oc, cD, e5, cE, e6, od, oe, of, aN, aO, og, e7, oh, e8 int32
	var oi, e9, oj, fa, ok, ol, om, on, oo, op, oq, or, fb, fc, fd, fe int32
	var os, ot, ou, ov, ow, ff, fg, ox, fh, oy, oz, oA, fi, oB, oC, oD int32
	var cF, fj, fk, oE, fl, fm, fn, fo, w0, w1, fp, oF, oG, cG, cH, cI int32
	var oH, aP, cJ, as, w2, oI, oJ, fq, bm, cK, fr, cL, w3, cM, w4, w5 int32
	var fs, w6, w7, w8, ft, w9, xa, xb, cN, xc, xd, xe, bn, oK, oL, oM int32
	var fu, fv, oN, fw, fx, xf, xg, xh, cO, oO, cP, xi, cQ, xj, fy, fz int32
	var fA, oP, fB, xk, xl, fC, oQ, oR, cR, cS, cT, oS, aQ, cU, bo, xm int32
	var fD, cV, cW, xn, cX, oT, oU, bp, cY, cZ, xo, c0, xp, at, xq, xr int32
	var xs, xt, fE, xu, xv, xw, fF, xx, xy, xz, bq, oV, oW, oX, oY, oZ int32
	var o0, fG, fH, fI, o1, xA, xB, br, xC, o2, o3, o4, o5, bs, bt, bu int32
	var o6, o7, xD, xE, xF, bv, xG, o8, o9, pa, pb, pc, c1, c2, c3, c4 int32
	var pd, xH, aR, xI, xJ, xK, xL, xM, xN, xO, bw, pe, c5, xP, fJ, bx int32
	var c6, xQ, c7, pf, pg, by, ph, pi, xR, pj, xS, bz, fK, xT, xU, fL int32
	var pk, pl, pm, pn, fM, bA, po, pp, pq, pr, fN, fO, fP, xV, xW, fQ int32
	var ps, pt, fR, c8, fS, fT, fU, fV, pu, fW, fX, fY, fZ, xX, xY, xZ int32
	var f0, pv, pw, c9, bB, da, px, db, dc, dd, x0, f1, bC, x1, bD, de int32
	var py, pz, bE, df, dg, x2, dh, x3, x4, f2, x5, x6, x7, f3, x8, x9 int32
	var ya, f4, yb, yc, yd, bF, di, ye, f5, bG, yf, bH, dj, pA, bI, pB int32
	var pC, pD, yg, pE, yh, f6, f7, yi, yj, f8, pF, pG, pH, pI, f9, bJ int32
	var pJ, pK, pL, ga, gb, gc, pM, yk, yl, gd, pN, pO, ge, gf, gg, dk int32
	var gh, gi, gj, gk, gl, gm, gn, pP, ym, gp, pQ, pR, gq, pS, pT, pU int32
	var gr, pV, pW, pX, gs, pY, pZ, p0, p1, gt, p2, p3, dl, aS, gu, p4 int32
	var p5, p6, p7, p8, p9, qa, gv, gw, qb, gx, yn, yo, yp, dm, qc, qd int32
	var qe, qf, gy, gz, gA, gB, gC, qg, gD, gE, gF, yq, gG, qh, qi, gH int32
	var qj, qk, ql, gI, qm, qn, qo, gJ, qp, qq, qr, qs, yr, aT, qt, o int32
	var ys, yt, qu, yu, yv, yw, qv, qw, yx, yy, yz, qx, yA, qy, yB, qz int32
	var yC, yD, yE, yF, yG, qA, qB, qC, qD, qE, gK, qF, qG int32
	_, _ = s4, s7
	gL = 0
	if l0 == gL {
		goto C
	}
	gM = 1
	if l0 == 0 {
		bK = gM
		goto D
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if qH == 0 {
		bK = gM
		goto D
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = qI | 2
	bK = 7
D:
	if bK <= 0 {
		goto C
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	dn = l0
	bL = l1
	gN = qJ
	do = bK
	dp = gL
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN != 0 {
		goto Y
	}
	qC = dn
	qD = bL
	qE = 0
	gK = do
	qF = dp
Z:
	qG = qF + 1
	if qG != gK {
		dn = qC
		bL = qD
		gN = qE
		do = gK
		dp = qG
		goto X
	}
C:
	m.StepsLeft = b
	return
Y:
	c = dn
	qK = bL
	dq = bL
	gO = 0
	qL = do
	qM = dp
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dq)))
	qO = m.G0
	j = qO - 16
	m.G0 = j
	if c == 0 {
		goto j
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if qP != 0 {
		goto v
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if qQ != 0 {
		goto v
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if qR&4 == 0 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+360))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	bM = qS * qT
	if 8 <= uint32(bM) {
		goto ac
	}
	gQ = int32(uint32(gP*bM+7) >> 3)
ad:
	*(*uint8)(unsafe.Add(a, uint32(c)+446)) = uint8(bM)
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(qU)
	bN = gQ + 1
	m.StepsLeft = b - 1
	gR = Fn13330(m, c, bN)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(qW)
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = gR
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	qX = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if qX == 1 {
		goto ae
	}
	dr = gS
af:
	qY = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if qY == 1 {
		goto ag
	}
	ds = dr
ah:
	if ds != 0 {
		goto ai
	}
	Q = 8
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+438)) = uint8(Q)
	if uint32(Q) < 16 {
		goto E
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if qZ != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	q0 = Fn13330(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = q0
	dt = 1
	if uint32(int32(uint32(Q)>>5)&dt+int32(uint32(Q)>>7)+int32(uint32(Q)>>4)&dt+int32(uint32(Q)>>6)&dt) < 2 {
		goto F
	}
	m.StepsLeft = b - 1
	q2 = Fn13330(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = q2
F:
	if uint32(Q) < 32 {
		goto E
	}
	m.StepsLeft = b - 1
	q4 = Fn13329(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = q4
E:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if q6 != 0 {
		goto ak
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = q9
al:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = ra
v:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rb == 0 {
		goto k
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if rc&2 == 0 {
		goto k
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	switch rd {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	default:
	}
k:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+439)))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(rv)
	du = *(*int32)(unsafe.Add(a, uint32(c)+372))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = du
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(gX)
	gY = gX * gW
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(gY)
	dv = gY & 255
	if 8 <= uint32(dv) {
		goto at
	}
	bO = int32(uint32(dv*du+7) >> 3)
au:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bO
	if bO != 0 {
		goto av
	}
aw:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rx == 0 {
		goto p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if 5 < uint32(q) {
		goto p
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if ry&2 == 0 {
		goto p
	}
	rz = *(*int32)(unsafe.Add(a, uint32(c)+396))
	g = rz + 1
	if uint32(q) <= 5 {
		goto ax
	}
ay:
	rS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if rS != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
j:
	m.G0 = j + 16
	qA = gO + 1
	qB = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(qA) < uint32(qB) {
		dq = dq + 4
		gO = qA
		goto aa
	}
	qC = c
	qD = qK
	qE = qB
	gK = qL
	qF = qM
	goto Z
G:
	m.StepsLeft = b - 1
	Fn13313(m, c, 8545207)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn13313(m, c, 8417132)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gQ = gP * int32(uint32(bM)>>3)
	goto ad
a:
	m.StepsLeft = b
	return
ae:
	dr = gS & 31
	goto af
ag:
	ds = dr & 47
	goto ah
ai:
	Q = ds
	goto aj
ak:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+364))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if q7&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+368)) = gT
		goto al
	}
	gU = 7
	gV = 3
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = int32(uint32(gT+gU) >> (uint(gV) % 32))
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = int32(uint32(q8+gU) >> (uint(gV) % 32))
	goto v
as:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rt&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto j
ar:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rq&1 == 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	goto j
aq:
	ro = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if ro&3 == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto j
ap:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rl&3 == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto j
ao:
	rj = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if rj&7 == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto j
an:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rg&7 == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	goto j
am:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if re&7 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	goto j
aD:
	rh = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 4 < uint32(rh) {
		goto k
	}
	goto aE
aB:
	rm = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 2 < uint32(rm) {
		goto k
	}
	goto aC
az:
	rr = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 1 < uint32(rr) {
		goto k
	}
	goto aA
at:
	bO = int32(uint32(dv)>>3) * du
	goto au
av:
	rw = *(*int32)(unsafe.Add(a, uint32(c)+396))
	base.MemoryCopy(m, rw+1, qN, bO)
	goto aw
p:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if rU != 0 {
		goto aF
	}
aG:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	if mI != vX {
		goto G
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	if mI != vY {
		goto G
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+744)))
	if vZ&4 == 0 {
		goto l
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+748)))
	if v0 != 64 {
		goto l
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cl&2 == 0 {
		m6 = cl
		goto aH
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	switch v1 - 8 {
	case 0:
		goto aI
	default:
	case 8:
		goto aJ
	}
l:
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	m6 = wm
aH:
	if m6&255 != 3 {
		goto b
	}
	wn = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if wn < 0 {
		goto b
	}
	cm = j + 4
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+424)))
	if m7 == 0 {
		goto b
	}
	m8 = 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+9)))
	if base.B2i32(m8<<(uint(ej)%32) <= m7)|base.B2i32(base.I32_popcnt(ej) != m8) != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ag = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ar = bj + ag
	wo = *(*int32)(unsafe.Add(a, uint32(cm)))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+11)))
	ek = (0 - wo*wp) & 7
	switch base.I32_ctz(ej) {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	default:
	}
b:
	eL = j + 4
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+11)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	f = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if 33554431 <= uint32(f) {
		goto aO
	}
	nj = 8
	if base.B2i32(ah&nj == 0)|base.B2i32(ah == nj) != 0 {
		ai = -257
		p = ah
		goto q
	}
	if f == 0 {
		goto aP
	}
	nk = f & 3
	nl = 0
	if 4 <= uint32(f) {
		goto aQ
	}
	nB = nl
	nC = i
aR:
	nD = nB
	nE = nk
	eO = nC + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	nG = nF & 255
	if nF < 0 {
		goto aT
	}
	nH = nG
aU:
	nI = nD + nH
	nJ = 1
	nK = nE - nJ
	if nK != 0 {
		nD = nI
		nE = nK
		eO = eO + nJ
		goto aS
	}
	ai = nI
	p = ah
q:
	e = int32(uint32(wB+7) >> 3)
	if p == 16 {
		goto aV
	}
	if p&16 == 0 {
		aP = ai
		cJ = i
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+400))
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(e5)
	cE = i + e5
	e6 = cD + e5
	if e == 0 {
		goto aW
	}
	od = 3
	oe = e & od
	if uint32(e-1) < uint32(od) {
		goto aX
	}
	of = 0
	aN = cE
	aO = e6
	og = e & 60
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(e7)
	oh = 1
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oh))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oh))) = uint8(e8)
	oi = 2
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oi))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oi))) = uint8(e9)
	oj = 3
	fa = int32(*(*int8)(unsafe.Add(a, uint32(aN+oj))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oj))) = uint8(fa)
	ok = e7 & 255
	if e7 < 0 {
		goto aZ
	}
	ol = ok
a0:
	om = e8 & 255
	if e8 < 0 {
		goto a1
	}
	on = om
a2:
	oo = e9 & 255
	if e9 < 0 {
		goto a3
	}
	op = oo
a4:
	oq = fa & 255
	if fa < 0 {
		goto a5
	}
	or = oq
a6:
	fb = of + ol + on + op + or
	fc = 4
	fd = aN + fc
	fe = aO + fc
	os = og - fc
	if os != 0 {
		of = fb
		aN = fd
		aO = fe
		og = os
		goto aY
	}
	if oe == 0 {
		cF = fb
		fj = fd
		fk = fe
		goto I
	}
	ot = fb
	ou = fd
	ov = fe
a7:
	ow = ot
	ff = ou
	fg = ov
	ox = oe
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*int8)(unsafe.Add(a, uint32(ff))))
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(fh)
	oy = fh & 255
	if fh < 0 {
		goto a9
	}
	oz = oy
ba:
	oA = ow + oz
	fi = 1
	oB = ff + fi
	oC = fg + fi
	oD = ox - fi
	if oD != 0 {
		ow = oA
		ff = oB
		fg = oC
		ox = oD
		goto a8
	}
	cF = oA
	fj = oB
	fk = oC
I:
	if uint32(f) <= uint32(e) {
		cI = cF
		goto J
	}
	oE = cF
	fl = cE
	fm = fj
	fn = fk
	fo = e + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	fp = w0 - w1
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(fp)
	oF = fp & 255
	if base.I32_extend8_s(fp) < 0 {
		goto bc
	}
	oG = oF
bd:
	cG = oE + oG
	if uint32(ai) < uint32(cG) {
		cI = cG
		goto J
	}
	cH = 1
	if uint32(fo) < uint32(f) {
		oE = cG
		fl = fl + cH
		fm = fm + cH
		fn = fn + cH
		fo = fo + cH
		goto bb
	}
	cI = cG
J:
	if uint32(ai) <= uint32(cI) {
		aP = ai
		cJ = i
		goto H
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oH != 0 {
		goto be
	}
bf:
	aP = cI
	cJ = cD
H:
	if p == 32 {
		goto bg
	}
	if p&32 == 0 {
		aQ = aP
		cU = cJ
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xi = 2
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(xi)
	if f == 0 {
		goto bh
	}
	cQ = 1
	xj = *(*int32)(unsafe.Add(a, uint32(c)+392))
	fy = xj + cQ
	fz = f - cQ
	fA = cP + cQ
	oP = 0
	fB = i + cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	fC = xk - xl
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(fC)
	oQ = fC & 255
	if base.I32_extend8_s(fC) < 0 {
		goto bj
	}
	oR = oQ
bk:
	cR = oP + oR
	if uint32(aP) < uint32(cR) {
		cT = cR
		goto L
	}
	cS = 1
	if fz != 0 {
		fy = fy + cS
		fz = fz - cS
		fA = fA + cS
		oP = cR
		fB = fB + cS
		goto bi
	}
	cT = cR
L:
	if uint32(aP) <= uint32(cT) {
		aQ = aP
		cU = cJ
		goto K
	}
	oS = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oS != 0 {
		goto bl
	}
bm:
	aQ = cT
	cU = cP
K:
	if p == 64 {
		goto bn
	}
	if p&64 == 0 {
		db = aQ
		dc = cU
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xP = 3
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(xP)
	fJ = 1
	bx = i + fJ
	c6 = c5 + fJ
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+392))
	c7 = xQ + fJ
	if e == 0 {
		goto bo
	}
	if e == 1 {
		goto bp
	}
	pf = 0
	pg = pf
	by = pf
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = by + c6
	pi = bx + by
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(pi))))
	pj = c7 + by
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(pj))))
	bz = 1
	fK = xR - int32(uint32(xS)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph))) = uint8(fK)
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(pi+bz))))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(pj+bz))))
	fL = xT - int32(uint32(xU)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph+bz))) = uint8(fL)
	pk = fK & 255
	if base.I32_extend8_s(fK) < 0 {
		goto br
	}
	pl = pk
bs:
	pm = fL & 255
	if base.I32_extend8_s(fL) < 0 {
		goto bt
	}
	pn = pm
bu:
	fM = pg + pl + pn
	bA = by + 2
	if e&62 != bA {
		pg = fM
		by = bA
		goto bq
	}
	po = c7 + bA
	pp = bA + c6
	pq = bx + bA
	if e&1 == 0 {
		c8 = fM
		fS = po
		fT = pp
		fU = pq
		goto N
	}
	pr = fM
	fN = po
	fO = pq
	fP = pp
bv:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fQ = xV - int32(uint32(xW)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(fQ)
	ps = fQ & 255
	if base.I32_extend8_s(fQ) < 0 {
		goto bw
	}
	pt = ps
bx:
	fR = 1
	c8 = pr + pt
	fS = fN + fR
	fT = fP + fR
	fU = fO + fR
N:
	if uint32(f) <= uint32(e) {
		da = c8
		goto O
	}
	fV = bx
	pu = c8
	fW = fS
	fX = fU
	fY = fT
	fZ = e + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	f0 = xX - int32(uint32(xY+xZ)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(f0)
	pv = f0 & 255
	if base.I32_extend8_s(f0) < 0 {
		goto bz
	}
	pw = pv
bA:
	c9 = pu + pw
	if uint32(aQ) < uint32(c9) {
		da = c9
		goto O
	}
	bB = 1
	if uint32(fZ) < uint32(f) {
		fV = fV + bB
		pu = c9
		fW = fW + bB
		fX = fX + bB
		fY = fY + bB
		fZ = fZ + bB
		goto by
	}
	da = c9
O:
	if uint32(aQ) <= uint32(da) {
		db = aQ
		dc = cU
		goto M
	}
	px = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if px != 0 {
		goto bB
	}
bC:
	db = da
	dc = c5
M:
	if p == 128 {
		goto bD
	}
	if p&128 == 0 {
		o = dc
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+400))
	ye = 4
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ye)
	f5 = 1
	bG = i + f5
	yf = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bH = yf + f5
	dj = di + f5
	if e == 0 {
		goto bE
	}
	if e == 1 {
		goto bF
	}
	pA = 0
	bI = pA
	pB = pA
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = bI + dj
	pD = bI + bG
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(pD))))
	pE = bH + bI
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	f6 = yg - yh
	*(*uint8)(unsafe.Add(a, uint32(pC))) = uint8(f6)
	f7 = 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(pD+f7))))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(pE+f7))))
	f8 = yi - yj
	*(*uint8)(unsafe.Add(a, uint32(pC+f7))) = uint8(f8)
	pF = f6 & 255
	if base.I32_extend8_s(f6) < 0 {
		goto bH
	}
	pG = pF
bI:
	pH = f8 & 255
	if base.I32_extend8_s(f8) < 0 {
		goto bJ
	}
	pI = pH
bK:
	f9 = pB + pG + pI
	bJ = bI + 2
	if e&62 != bJ {
		bI = bJ
		pB = f9
		goto bG
	}
	pJ = bJ + bG
	pK = bJ + dj
	pL = bH + bJ
	if e&1 == 0 {
		gf = pJ
		gg = pK
		dk = f9
		gh = pL
		goto P
	}
	ga = pL
	gb = pJ
	gc = pK
	pM = f9
bL:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	gd = yk - yl
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(gd)
	pN = gd & 255
	if base.I32_extend8_s(gd) < 0 {
		goto bM
	}
	pO = pN
bN:
	ge = 1
	gf = gb + ge
	gg = gc + ge
	dk = pM + pO
	gh = ga + ge
P:
	if uint32(f) <= uint32(e) {
		gu = dk
		goto Q
	}
	gi = bH
	gj = gh
	gk = bG
	gl = gf
	gm = gg
	gn = e + 1
	pP = dk
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	gq = pR - gp
	pS = 31
	pT = gq >> (uint(pS) % 32)
	pU = gq ^ pT - pT
	gr = pQ - gp
	pV = gq + gr
	pW = pV >> (uint(pS) % 32)
	pX = pV ^ pW - pW
	if uint32(pX) < uint32(pU) {
		goto bP
	}
	gs = pQ
bQ:
	pY = gr >> 31
	pZ = gr ^ pY - pY
	if uint32(pX) < uint32(pZ) {
		goto bR
	}
	p0 = pR
bS:
	if uint32(pU) < uint32(pZ) {
		goto bT
	}
	p1 = p0
bU:
	gt = ym - p1
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(gt)
	p2 = gt & 255
	if base.I32_extend8_s(gt) < 0 {
		goto bV
	}
	p3 = p2
bW:
	dl = pP + p3
	if uint32(db) < uint32(dl) {
		gu = dl
		goto Q
	}
	aS = 1
	if uint32(gn) < uint32(f) {
		gi = gi + aS
		gj = gj + aS
		gk = gk + aS
		gl = gl + aS
		gm = gm + aS
		gn = gn + aS
		pP = dl
		goto bO
	}
	gu = dl
Q:
	if uint32(db) <= uint32(gu) {
		o = dc
		goto d
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if p4 != 0 {
		goto bX
	}
bY:
	o = di
d:
	ys = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	m.StepsLeft = b - 1
	Fn13408(m, c, o, ys+1, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if qu != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn13417(m, c)
	a = m.M
	b = m.StepsLeft
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c)+488))
	qv = 1
	qw = yw + qv
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = qw
	yx = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if uint32(yx-qv) < uint32(qw) {
		goto b1
	}
b2:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if qz == 0 {
		goto j
	}
	yC = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	m.StepsLeft = b - 1
	m.T0[qz].(func(*base.Module, int32, int32, int32))(m, c, yC, yD)
	a = m.M
	b = m.StepsLeft
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	goto j
ax:
	au = j + 4
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	switch gZ - 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	case 3:
		goto b5
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))))
	if uint32(h) <= uint32(aV) {
		O = aV
		goto m
	}
	aW = int32(uint32(gZ) >> 3)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))))
	bT = g
	hE = aV
	bU = g + aW*aV
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = 0
	if base.B2i32(aW == hF)|base.B2i32(bT == bU) == hF {
		goto b7
	}
b8:
	hG = hE + hD
	if uint32(hG) < uint32(h) {
		bT = bT + aW
		hE = hG
		bU = aW*hD + bU
		goto b6
	}
	O = aV
m:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))))
	rR = *(*int32)(unsafe.Add(a, uint32(au)))
	dz = base.I32_div_u_s(hH+rR+(O^-1), hH)
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	if 8 <= uint32(dA) {
		goto b9
	}
	hI = int32(uint32(dA*dz+7) >> 3)
ca:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = hI
	goto ay
h:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(u)
	O = t
	goto m
cb:
	s = bR
	t = ax
	u = hA & 240
	goto h
b5:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))))
	if uint32(h) <= uint32(ax) {
		O = ax
		goto m
	}
	hy = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))))
	bR = g
	dx = ax
	bS = ax << (uint(hy) % 32)
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dx)>>1)))))
	hz = 4
	hA = int32(uint32(rO)>>(uint((bS^-1)&hz)%32)) << (uint(hz) % 32)
	dy = dx + bQ
	if uint32(h) <= uint32(dy) {
		goto cb
	}
	hB = 1
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dy)>>(uint(hB)%32))))))
	rQ = int32(uint32(rP)>>(uint((bS+bQ<<(uint(hy)%32)^-1)&4)%32))&15 | hA
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(rQ)
	hC = dy + bQ
	if uint32(hC) < uint32(h) {
		bR = bR + hB
		dx = hC
		bS = bQ<<3 + bS
		goto cc
	}
	O = ax
	goto m
b4:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))))
	if uint32(h) <= uint32(R) {
		O = R
		goto m
	}
	hn = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))))
	ho = N << (uint(hn) % 32)
	hp = 3
	av = g
	aw = R << (uint(hn) % 32)
	aU = R
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>2)))))
	hq = 6
	hr = int32(uint32(rJ)>>(uint((aw^-1)&hq)%32)) << (uint(hq) % 32) & 192
	dw = aU + N
	if uint32(h) <= uint32(dw) {
		s = av
		t = R
		u = hr
		goto h
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dw)>>2)))))
	hs = int32(uint32(rK)>>(uint((aw+ho^-1)&6)%32))<<4&48 | hr
	ht = aU + ho
	if uint32(h) <= uint32(ht) {
		s = av
		t = R
		u = hs
		goto h
	}
	hu = 2
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ht)>>(uint(hu)%32))))))
	hv = int32(uint32(rL)>>(uint((aw+N<<2^-1)&6)%32))<<(uint(hu)%32)&12 | hs
	hw = aU + N*hp
	if uint32(h) <= uint32(hw) {
		s = av
		t = R
		u = hv
		goto h
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hw)>>2)))))
	rN = int32(uint32(rM)>>(uint((aw+N*6^-1)&6)%32))&3 | hv
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(rN)
	hx = N + dw + N + N
	if uint32(hx) < uint32(h) {
		av = av + 1
		aw = aw + N<<(uint(hp)%32)
		aU = hx
		goto cd
	}
	O = R
	goto m
b3:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))))
	if uint32(h) <= uint32(r) {
		O = r
		goto m
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))))
	G = g
	H = r
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(H)>>3)))))
	g0 = 7
	g1 = int32(uint32(rA)>>(uint((H^-1)&g0)%32)) << (uint(g0) % 32) & 128
	bP = H + n
	if uint32(h) <= uint32(bP) {
		s = G
		t = r
		u = g1
		goto h
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(bP)>>3)))))
	g2 = int32(uint32(rB)>>(uint((bP^-1)&7)%32))<<6&64 | g1
	g3 = bP + n
	if uint32(h) <= uint32(g3) {
		s = G
		t = r
		u = g2
		goto h
	}
	g4 = H + n<<1
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g4)>>3)))))
	g5 = g2 | int32(uint32(rC)>>(uint((g4^-1)&7)%32))<<5&32
	g6 = g3 + n
	if uint32(h) <= uint32(g6) {
		s = G
		t = r
		u = g5
		goto h
	}
	g7 = H + n*3
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g7)>>3)))))
	g8 = g5 | int32(uint32(rD)>>(uint((g7^-1)&7)%32))<<4&16
	g9 = g6 + n
	if uint32(h) <= uint32(g9) {
		s = G
		t = r
		u = g8
		goto h
	}
	ha = H + n<<2
	hb = 3
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ha)>>(uint(hb)%32))))))
	hc = g8 | int32(uint32(rE)>>(uint((ha^-1)&7)%32))<<(uint(hb)%32)&8
	hd = g9 + n
	if uint32(h) <= uint32(hd) {
		s = G
		t = r
		u = hc
		goto h
	}
	he = H + n*5
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(he)>>3)))))
	hf = hc | int32(uint32(rF)>>(uint((he^-1)&7)%32))<<2&4
	hg = hd + n
	if uint32(h) <= uint32(hg) {
		s = G
		t = r
		u = hf
		goto h
	}
	hh = H + n*6
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hh)>>3)))))
	hi = hf | int32(uint32(rG)>>(uint((hh^-1)&7)%32))<<1&2
	hj = hg + n
	if uint32(h) <= uint32(hj) {
		s = G
		t = r
		u = hi
		goto h
	}
	hk = H + n*7
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hk)>>3)))))
	hl = 1
	rI = int32(uint32(rH)>>(uint((hk^-1)&7)%32))&hl | hi
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(rI)
	hm = hj + n
	if uint32(hm) < uint32(h) {
		G = G + hl
		H = hm
		goto ce
	}
	O = r
	goto m
b7:
	base.MemoryCopy(m, bT, bU, aW)
	goto b8
b9:
	hI = int32(uint32(dA)>>3) * dz
	goto ca
aF:
	d = j + 4
	bV = 0
	rV = m.G0
	k = rV - 32
	m.G0 = k
	if c == bV {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if dB&1048576 == 0 {
		bW = dB
		goto R
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if hJ == 0 {
		bW = dB
		goto R
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	m.StepsLeft = b - 1
	m.T0[hJ].(func(*base.Module, int32, int32, int32))(m, c, d, rW+1)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bW = rY
R:
	if bW&32768 != 0 {
		goto cf
	}
	dL = bW
cg:
	if dL&65536 != 0 {
		goto ch
	}
	a2 = dL
ci:
	if a2&4 == 0 {
		a4 = a2
		goto w
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sp != 8 {
		a4 = a2
		goto w
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if sq != 1 {
		a4 = a2
		goto w
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ie = 1
	az = sr + ie
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	switch dN - ie {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	case 3:
		goto cl
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(dN)
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	iE = sJ * dN
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(iE)
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = iE & 255
	if 8 <= uint32(dR) {
		goto cm
	}
	iG = int32(uint32(dR*iF+7) >> 3)
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iG
	sK = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a4 = sK
w:
	if a4&16 != 0 {
		goto co
	}
	b6 = a4
cp:
	if b6&8 == 0 {
		d9 = b6
		goto S
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dS == 3 {
		d9 = b6
		goto S
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dS&2 != 0 {
		goto cq
	}
	i2 = 4
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	i3 = s1
	i4 = k | i2
	dT = 1
	i5 = k + 16 | i2
cr:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aC = i3 & 255
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y - aC
	if dS&4 != 0 {
		goto cs
	}
	b7 = dT
ct:
	dU = s2 + 1
	if uint32(y) <= 7 {
		goto cu
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = s3 * b7
	if y == 8 {
		goto cv
	}
	if b9 == 0 {
		goto o
	}
	jB = 0
	jC = jB
	a6 = dU
	d3 = jB
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 0
	jD = d3 << 2
	d5 = *(*int32)(unsafe.Add(a, uint32(jD+(k+16))))
	d6 = *(*int32)(unsafe.Add(a, uint32(jD+k)))
	if d4-d6 < d5 {
		goto cx
	}
	d8 = d4
cy:
	jI = 8
	s8 = d8<<(uint(jI)%32) | int32(uint32(d8&65280)>>(uint(jI)%32))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(s8)
	jJ = d3 + 1
	if jJ != b7 {
		goto cz
	}
	jK = 0
cA:
	jL = jC + 1
	if jL != b9 {
		jC = jL
		a6 = a6 + 2
		d3 = jK
		goto cw
	}
o:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	d9 = s9
S:
	if d9&131072 == 0 {
		goto g
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aj = ta + 1
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tb - 4 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
g:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+226)))
	if tF&8 == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	cb = a9 + 1
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tG - 4 {
	case 0:
		goto cD
	default:
	case 2:
		goto cE
	}
e:
	lf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if lf&1 != 0 {
		goto cF
	}
	lX = lf
cG:
	if lX&32 == 0 {
		goto f
	}
	vg = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aG = vg + 1
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch vh {
	case 0:
		goto cH
	default:
	case 4:
		goto cI
	}
f:
	m.G0 = k + 32
	goto aG
cf:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+396))
	hK = 1
	S = aX + hK
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	T = int32(uint32(rZ^-1)>>7) & hK
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = S + dC
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	switch r0 - 2 {
	case 0:
		goto cJ
	default:
	case 2:
		goto cK
	}
x:
	sk = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dL = sk
	goto cg
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b0 - S
	goto x
cK:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch r7 - 8 {
	case 0:
		goto cL
	default:
		goto x
	case 8:
		goto cM
	}
cJ:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch hL - 8 {
	case 0:
		goto cN
	default:
		goto x
	case 8:
		goto cO
	}
s:
	r4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(r4)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(hL)
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r5 != 4 {
		b0 = aY
		goto r
	}
	r6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r6)
	b0 = aY
	goto r
cO:
	hP = aX + 3
	if T != 0 {
		goto cP
	}
	dH = hP
cQ:
	if T != 0 {
		goto cR
	}
	dI = aX + 5
cS:
	if uint32(ay) <= uint32(dI) {
		aY = dH
		goto s
	}
	bX = dI
	bY = dH
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(r2)
	hQ = 1
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+hQ))))
	*(*uint8)(unsafe.Add(a, uint32(bY+hQ))) = uint8(r3)
	hR = bY + 2
	hS = bX + 4
	if uint32(hS) < uint32(ay) {
		bX = hS
		bY = hR
		goto cT
	}
	aY = hR
	goto s
cN:
	hM = aX + 2
	if T != 0 {
		goto cU
	}
	dD = hM
cV:
	if T != 0 {
		goto cW
	}
	dE = aX + 3
cX:
	if uint32(ay) <= uint32(dE) {
		aY = dD
		goto s
	}
	dF = dE
	dG = dD
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(r1)
	hN = dG + 1
	hO = dF + 2
	if uint32(hO) < uint32(ay) {
		dF = hO
		dG = hN
		goto cY
	}
	aY = hN
	goto s
cU:
	dD = S
	goto cV
cW:
	dE = hM
	goto cX
cP:
	dH = S
	goto cQ
cR:
	dI = hP
	goto cS
t:
	sh = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bZ)
	si = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if si != 6 {
		b0 = a1
		goto r
	}
	sj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(sj)
	b0 = a1
	goto r
cM:
	if T != 0 {
		goto cZ
	}
	h0 = 6
c0:
	h1 = S + h0
	h2 = 48
	if T != 0 {
		goto c1
	}
	dK = 8
c2:
	if uint32(dC) <= uint32(dK) {
		a1 = h1
		bZ = h2
		goto t
	}
	U = S + dK
	V = h1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(sb)
	h3 = 1
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(U+h3))))
	*(*uint8)(unsafe.Add(a, uint32(V+h3))) = uint8(sc)
	h4 = 2
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(U+h4))))
	*(*uint8)(unsafe.Add(a, uint32(V+h4))) = uint8(sd)
	h5 = 3
	se = int32(*(*uint8)(unsafe.Add(a, uint32(U+h5))))
	*(*uint8)(unsafe.Add(a, uint32(V+h5))) = uint8(se)
	h6 = 4
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(U+h6))))
	*(*uint8)(unsafe.Add(a, uint32(V+h6))) = uint8(sf)
	h7 = 5
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(U+h7))))
	*(*uint8)(unsafe.Add(a, uint32(V+h7))) = uint8(sg)
	h8 = V + 6
	h9 = U + 8
	if uint32(h9) < uint32(ay) {
		U = h9
		V = h8
		goto c3
	}
	a1 = h8
	bZ = h2
	goto t
cL:
	if T != 0 {
		goto c4
	}
	hT = 3
c5:
	hU = S + hT
	hV = 24
	if T != 0 {
		goto c6
	}
	dJ = 4
c7:
	if uint32(dC) <= uint32(dJ) {
		a1 = hU
		bZ = hV
		goto t
	}
	aZ = S + dJ
	a0 = hU
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(r8)
	hW = 1
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hW))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hW))) = uint8(r9)
	hX = 2
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hX))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hX))) = uint8(sa)
	hY = a0 + 3
	hZ = aZ + 4
	if uint32(hZ) < uint32(ay) {
		aZ = hZ
		a0 = hY
		goto c8
	}
	a1 = hY
	bZ = hV
	goto t
c4:
	hT = 0
	goto c5
c6:
	dJ = 1
	goto c7
cZ:
	h0 = 0
	goto c0
c1:
	dK = 2
	goto c2
ch:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ia = sl + 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 7 < uint32(ib) {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch ib - 1 {
	case 0:
		dM = 24153056
		goto z
	case 1:
		goto c9
	default:
	case 3:
		goto da
	}
y:
	so = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a2 = so
	goto ci
z:
	if ic == 0 {
		goto y
	}
	b1 = ia
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(dM+sm))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(sn)
	id = b1 + 1
	if uint32(id) < uint32(ia+ic) {
		b1 = id
		goto db
	}
	goto y
da:
	dM = 24153568
	goto z
c9:
	dM = 24153312
	goto z
i:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	goto n
cl:
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	if iz == 0 {
		goto n
	}
	b3 = az
	dQ = iz
	b4 = az
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	iA = sG << 4
	if dQ == 1 {
		goto dd
	}
	iB = 1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b4+iB))))
	sI = sH&15 | iA
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(sI)
	iC = 2
	iD = dQ - iC
	if iD != 0 {
		b3 = b3 + iB
		dQ = iD
		b4 = b4 + iC
		goto dc
	}
	goto n
ck:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 == 0 {
		goto n
	}
	aA = az
	aB = bV
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = az + aB
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	it = sB << 6
	if aB == a3-1 {
		v = it
		w = aA
		goto i
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b2+1))))
	iu = it | sC<<4&48
	if a3-2 == aB {
		v = iu
		w = aA
		goto i
	}
	iv = 2
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(b2+iv))))
	iw = iu | sD<<(uint(iv)%32)&12
	if aB == a3-3 {
		v = iw
		w = aA
		goto i
	}
	ix = 3
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b2+ix))))
	sF = sE&ix | iw
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(sF)
	iy = aB + 4
	if a3 != iy {
		aA = aA + 1
		aB = iy
		goto de
	}
	goto n
cj:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == 0 {
		goto n
	}
	I = bV
	dO = bV
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = az + I
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ss != 0 {
		goto dg
	}
	dP = 0
dh:
	X = az + dO
	if I == P-1 {
		v = dP
		w = X
		goto i
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	if st != 0 {
		goto di
	}
	ig = 0
dj:
	ih = ig | dP
	if I == P-2 {
		v = ih
		w = X
		goto i
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	if su != 0 {
		goto dk
	}
	ii = 0
dl:
	ij = ii | ih
	if I == P-3 {
		v = ij
		w = X
		goto i
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	if sv != 0 {
		goto dm
	}
	ik = 0
dn:
	il = ik | ij
	if I == P-4 {
		v = il
		w = X
		goto i
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(W+4))))
	if sw != 0 {
		goto do
	}
	im = 0
dp:
	in = im | il
	if I == P-5 {
		v = in
		w = X
		goto i
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(W+5))))
	if sx != 0 {
		goto dq
	}
	io = 0
dr:
	ip = io | in
	if P-6 == I {
		v = ip
		w = X
		goto i
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(W+6))))
	if sy != 0 {
		goto ds
	}
	iq = 0
dt:
	ir = iq | ip
	if I == P-7 {
		v = ir
		w = X
		goto i
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(W+7))))
	sA = ir | base.B2i32(sz != 0)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(sA)
	is = I + 8
	if P != is {
		I = is
		dO = dO + 1
		goto df
	}
	goto n
dg:
	dP = 128
	goto dh
di:
	ig = 64
	goto dj
dk:
	ii = 32
	goto dl
dm:
	ik = 16
	goto dn
do:
	im = 8
	goto dp
dq:
	io = 4
	goto dr
ds:
	iq = 2
	goto dt
dd:
	v = iA
	w = b3
	goto i
cm:
	iG = int32(uint32(dR)>>3) * iF
	goto cn
co:
	sL = *(*int32)(unsafe.Add(a, uint32(c)+396))
	iH = sL + 1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sM != 16 {
		goto A
	}
	sN = *(*int32)(unsafe.Add(a, uint32(d)))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	b5 = sN * sO
	if b5 == 0 {
		goto A
	}
	iI = b5 & 3
	if 4 <= uint32(b5) {
		goto du
	}
	iU = iH
dv:
	iV = iI
	a5 = iU
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = 1
	iX = a5 + iW
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(sY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(sX)
	iY = iV - iW
	if iY != 0 {
		iV = iY
		a5 = a5 + 2
		goto dw
	}
A:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	b6 = sZ
	goto cp
du:
	x = iH
	iJ = b5 & -4
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = x + 1
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(sQ)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(sP)
	iL = x + 2
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	iM = x + 3
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(sS)
	*(*uint8)(unsafe.Add(a, uint32(iM))) = uint8(sR)
	iN = 4
	iO = x + iN
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	iP = x + 5
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	*(*uint8)(unsafe.Add(a, uint32(iO))) = uint8(sU)
	*(*uint8)(unsafe.Add(a, uint32(iP))) = uint8(sT)
	iQ = x + 6
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = x + 7
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(sW)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(sV)
	iS = x + 8
	iT = iJ - iN
	if iT != 0 {
		x = iS
		iJ = iT
		goto dx
	}
	if iI == 0 {
		goto A
	}
	iU = iS
	goto dv
cq:
	iZ = 12
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+574)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i0
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+575)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y - i0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y - i1
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	i3 = s0
	i4 = k | iZ
	dT = 3
	i5 = k + 16 | iZ
	goto cr
cs:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6
	*(*int32)(unsafe.Add(a, uint32(i5))) = y - i6
	b7 = dT + 1
	goto ct
cu:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i7 == 0 {
		goto o
	}
	i8 = 255
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if i9 == 3 {
		goto dy
	}
	ja = i8
dz:
	if y != 4 {
		goto dA
	}
	dV = ja
dB:
	if i9 == 1 {
		goto dC
	}
	jb = dV
dD:
	if y == 2 {
		goto dE
	}
	jc = dV
dF:
	jd = 0
	b8 = dU
	je = jd
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = 0
	if y != 0 {
		goto dH
	}
	jm = jf
dI:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(jm)
	jn = 1
	jo = je + jn
	if jo != i7 {
		b8 = b8 + jn
		je = jo
		goto dG
	}
	goto o
dy:
	ja = 17
	goto dz
dA:
	dV = i8
	goto dB
dC:
	jb = 85
	goto dD
dE:
	jc = jb
	goto dF
dH:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dW = y
	dX = aC - y
	jh = jf
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = dW + (jd - aC)
	if 0 < ji {
		goto dK
	}
	jj = int32(uint32(jg)>>(uint(dX)%32)) & jc
dL:
	jk = jh | jj
	jl = dW - aC
	if 0 < jl {
		dW = jl
		dX = dX + aC
		jh = jk
		goto dJ
	}
	jm = jk
	goto dI
dK:
	jj = jg << (uint(ji) % 32)
	goto dL
cv:
	if b9 == 0 {
		goto o
	}
	jp = 0
	jq = jp
	ca = dU
	dY = jp
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 0
	jr = dY << 2
	d0 = *(*int32)(unsafe.Add(a, uint32(jr+(k+16))))
	d1 = *(*int32)(unsafe.Add(a, uint32(jr+k)))
	if dZ-d1 < d0 {
		goto dN
	}
	jw = dZ
dO:
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(jw)
	jx = dY + 1
	if jx != b7 {
		goto dP
	}
	jy = 0
dQ:
	jz = 1
	jA = jq + jz
	if jA != b9 {
		jq = jA
		ca = ca + jz
		dY = jy
		goto dM
	}
	goto o
dN:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aD = d0
	d2 = 0 - d0
	jt = dZ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = base.B2i32(0 < aD)
	if 0 < aD {
		goto dS
	}
	ju = int32(uint32(js) >> (uint(d2) % 32))
dT:
	jv = ju | jt
	if 0 < aD {
		aD = aD - d1
		d2 = d2 + d1
		jt = jv
		goto dR
	}
	jw = jv
	goto dO
dS:
	ju = js << (uint(aD) % 32)
	goto dT
dP:
	jy = jx
	goto dQ
cx:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	jE = s5 | s6<<8
	aE = d5
	d7 = 0 - d5
	jF = d4
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = base.B2i32(0 < aE)
	if 0 < aE {
		goto dV
	}
	jG = int32(uint32(jE) >> (uint(d7) % 32))
dW:
	jH = jG | jF
	if 0 < aE {
		aE = aE - d6
		d7 = d7 + d6
		jF = jH
		goto dU
	}
	d8 = jH
	goto cy
dV:
	jG = jE << (uint(aE) % 32)
	goto dW
cz:
	jK = jJ
	goto cA
cB:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tr == 8 {
		goto dX
	}
	if Y == 0 {
		goto g
	}
	if Y != 1 {
		goto dY
	}
	ea = aj
dZ:
	tE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = base.I32_rotl(tE, int32(16))
	goto g
cC:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tc == 8 {
		goto d0
	}
	if aF == 0 {
		goto g
	}
	J = aj
	jT = aF
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(tn)
	jU = J + 3
	to = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint8)(unsafe.Add(a, uint32(jU))) = uint8(tp)
	jV = 1
	*(*uint16)(unsafe.Add(a, uint32(J+jV))) = uint16(to)
	jW = J + 6
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(jW))))
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(tq)
	*(*uint16)(unsafe.Add(a, uint32(jW))) = uint16(tm)
	jX = jT - jV
	if jX != 0 {
		J = J + 8
		jT = jX
		goto d1
	}
	goto g
d0:
	if aF == 0 {
		goto g
	}
	if aF != 1 {
		goto d2
	}
	ak = aj
d3:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(tk)
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	*(*uint16)(unsafe.Add(a, uint32(ak)+1)) = uint16(tl)
	*(*uint8)(unsafe.Add(a, uint32(ak)+3)) = uint8(tj)
	goto g
d2:
	z = aj
	jM = aF & -2
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	jN = z + 1
	te = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(te)
	jO = 2
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(z+jO))))
	*(*uint16)(unsafe.Add(a, uint32(jN))) = uint16(tf)
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(td)
	jP = z + 4
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = z + 5
	th = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(th)
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(z+6))))
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(ti)
	*(*uint8)(unsafe.Add(a, uint32(z+7))) = uint8(tg)
	jR = z + 8
	jS = jM - jO
	if jS != 0 {
		z = jR
		jM = jS
		goto d4
	}
	if aF&1 == 0 {
		goto g
	}
	ak = jR
	goto d3
dX:
	if Y == 0 {
		goto g
	}
	jY = Y & 3
	if 4 <= uint32(Y) {
		goto d5
	}
	ka = aj
d6:
	a7 = ka
	kb = jY
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = 1
	kd = a7 + kc
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(tA)
	ke = kb - kc
	if ke != 0 {
		a7 = a7 + 2
		kb = ke
		goto d7
	}
	goto g
d5:
	A = aj
	jZ = Y & -4
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = A + 1
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ts)
	j1 = A + 2
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = A + 3
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(tu)
	j3 = 4
	j4 = A + j3
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = A + 5
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(tw)
	j6 = A + 6
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	j7 = A + 7
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(j7))))
	*(*uint8)(unsafe.Add(a, uint32(j6))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(j7))) = uint8(ty)
	j8 = A + 8
	j9 = jZ - j3
	if j9 != 0 {
		A = j8
		jZ = j9
		goto d8
	}
	if jY == 0 {
		goto g
	}
	ka = j8
	goto d6
dY:
	a8 = aj
	kf = Y & -2
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(a8)))
	kg = 16
	*(*int32)(unsafe.Add(a, uint32(a8))) = base.I32_rotl(tC, kg)
	kh = a8 + 4
	tD = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = base.I32_rotl(tD, kg)
	ki = a8 + 8
	kj = kf - 2
	if kj != 0 {
		a8 = ki
		kf = kj
		goto d9
	}
	if Y&1 == 0 {
		goto g
	}
	ea = ki
	goto dZ
cD:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uc == 8 {
		goto ea
	}
	if ab == 0 {
		goto e
	}
	kX = ab & 3
	if 4 <= uint32(ab) {
		goto eb
	}
	k9 = cb
ec:
	bb = k9 + 3
	la = kX
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	lb = -1
	uE = uD ^ lb
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(uE)
	lc = 1
	ld = bb - lc
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	uG = uF ^ lb
	*(*uint8)(unsafe.Add(a, uint32(ld))) = uint8(uG)
	le = la - lc
	if le != 0 {
		bb = bb + 4
		la = le
		goto ed
	}
	goto e
cE:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tH == 8 {
		goto ee
	}
	if Z == 0 {
		goto e
	}
	ku = Z & 3
	if 4 <= uint32(Z) {
		goto ef
	}
	kF = cb
eg:
	ba = kF + 7
	kG = ku
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	kH = -1
	t9 = t8 ^ kH
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(t9)
	kI = 1
	kJ = ba - kI
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	ub = ua ^ kH
	*(*uint8)(unsafe.Add(a, uint32(kJ))) = uint8(ub)
	kK = kG - kI
	if kK != 0 {
		ba = ba + 8
		kG = kK
		goto eh
	}
	goto e
ee:
	if Z == 0 {
		goto e
	}
	kk = Z & 3
	if 4 <= uint32(Z) {
		goto ei
	}
	kr = cb
ej:
	cd = kr + 3
	ks = kk
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	tR = tQ ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(tR)
	kt = ks - 1
	if kt != 0 {
		cd = cd + 4
		ks = kt
		goto ek
	}
	goto e
ei:
	al = a9 + 8
	kl = Z & -4
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cc = -1
	tJ = tI ^ cc
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(tJ)
	eb = 4
	km = al - eb
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	tL = tK ^ cc
	*(*uint8)(unsafe.Add(a, uint32(km))) = uint8(tL)
	kn = al + eb
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	tN = tM ^ cc
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(tN)
	ko = al + 8
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	tP = tO ^ cc
	*(*uint8)(unsafe.Add(a, uint32(ko))) = uint8(tP)
	kp = al + 16
	kq = kl - eb
	if kq != 0 {
		al = kp
		kl = kq
		goto el
	}
	if kk == 0 {
		goto e
	}
	kr = kp - 7
	goto ej
ef:
	B = a9 + 32
	kv = Z & -4
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aa = -1
	tT = tS ^ aa
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(tT)
	kw = B - 25
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	tV = tU ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(tV)
	kx = B - 24
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	tX = tW ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(tX)
	ky = B - 17
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	tZ = tY ^ aa
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(tZ)
	kz = B - 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	t1 = t0 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(t1)
	kA = B - 9
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	t3 = t2 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kA))) = uint8(t3)
	kB = B - 8
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	t5 = t4 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kB))) = uint8(t5)
	kC = B - 1
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	t7 = t6 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kC))) = uint8(t7)
	kD = B + 32
	kE = kv - 4
	if kE != 0 {
		B = kD
		kv = kE
		goto em
	}
	if ku == 0 {
		goto e
	}
	kF = kD - 31
	goto eg
ea:
	if ab == 0 {
		goto e
	}
	kL = ab & 3
	if 4 <= uint32(ab) {
		goto en
	}
	kU = cb
eo:
	cf = kU + 1
	kV = kL
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	um = ul ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(um)
	kW = kV - 1
	if kW != 0 {
		cf = cf + 2
		kV = kW
		goto ep
	}
	goto e
en:
	am = a9 + 4
	kM = ab & -4
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ce = -1
	ue = ud ^ ce
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ue)
	kN = 2
	kO = am - kN
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	ug = uf ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(ug)
	kP = am + kN
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	ui = uh ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(ui)
	kQ = 4
	kR = am + kQ
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	uk = uj ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(uk)
	kS = am + 8
	kT = kM - kQ
	if kT != 0 {
		am = kS
		kM = kT
		goto eq
	}
	if kL == 0 {
		goto e
	}
	kU = kS - 3
	goto eo
eb:
	C = a9 + 16
	kY = ab & -4
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = -1
	uo = un ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(uo)
	kZ = C - 13
	up = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	uq = up ^ ac
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(uq)
	k0 = C - 12
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	us = ur ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(us)
	k1 = C - 9
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	uu = ut ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k1))) = uint8(uu)
	k2 = C - 8
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	uw = uv ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k2))) = uint8(uw)
	k3 = C - 5
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	uy = ux ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(uy)
	k4 = 4
	k5 = C - k4
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	uA = uz ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k5))) = uint8(uA)
	k6 = C - 1
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	uC = uB ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(uC)
	k7 = C + 16
	k8 = kY - k4
	if k8 != 0 {
		C = k7
		kY = k8
		goto er
	}
	if kX == 0 {
		goto e
	}
	k9 = k7 - 15
	goto ec
cF:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ad = uH + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ec&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch uI - 8 {
	case 0:
		goto es
	default:
	case 8:
		goto et
	}
c:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lX = vf
	goto cG
et:
	switch ec - 2 {
	case 0:
		goto eu
	default:
		goto c
	case 4:
		goto ev
	}
es:
	switch ec - 2 {
	case 0:
	default:
		goto c
	case 4:
		goto ew
	}
	if l == 0 {
		goto c
	}
	lw = l & 3
	if 4 <= uint32(l) {
		goto ex
	}
	lH = ad
ey:
	lI = lw
	bd = lH
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = bd + 2
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(lJ))) = uint8(u2)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(u1)
	lK = lI - 1
	if lK != 0 {
		lI = lK
		bd = bd + 3
		goto ez
	}
	goto c
ew:
	if l == 0 {
		goto c
	}
	lg = l & 3
	if 4 <= uint32(l) {
		goto eA
	}
	ls = ad
eB:
	lt = lg
	bc = ls
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = bc + 2
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(lu))) = uint8(uS)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(uR)
	lv = lt - 1
	if lv != 0 {
		lt = lv
		bc = bc + 4
		goto eC
	}
	goto c
eA:
	D = ad
	lh = l & -4
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = D + 2
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(uK)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(uJ)
	lj = 4
	lk = D + lj
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = D + 6
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(uM)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(uL)
	lm = D + 8
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	ln = D + 10
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(uO)
	*(*uint8)(unsafe.Add(a, uint32(ln))) = uint8(uN)
	lo = D + 12
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	lp = D + 14
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	*(*uint8)(unsafe.Add(a, uint32(lo))) = uint8(uQ)
	*(*uint8)(unsafe.Add(a, uint32(lp))) = uint8(uP)
	lq = D + 16
	lr = lh - lj
	if lr != 0 {
		D = lq
		lh = lr
		goto eD
	}
	if lg == 0 {
		goto c
	}
	ls = lq
	goto eB
ex:
	E = ad
	lx = l & -4
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = E + 2
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(uU)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(uT)
	lz = E + 3
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	lA = E + 5
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(uW)
	*(*uint8)(unsafe.Add(a, uint32(lA))) = uint8(uV)
	lB = E + 6
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = E + 8
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(uY)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(uX)
	lD = E + 9
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	lE = E + 11
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	*(*uint8)(unsafe.Add(a, uint32(lD))) = uint8(u0)
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(uZ)
	lF = E + 12
	lG = lx - 4
	if lG != 0 {
		E = lF
		lx = lG
		goto eE
	}
	if lw == 0 {
		goto c
	}
	lH = lF
	goto ey
eu:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eF
	}
	bf = ad
eG:
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(ve)
	*(*uint16)(unsafe.Add(a, uint32(bf)+4)) = uint16(vd)
	goto c
ev:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eH
	}
	be = ad
eI:
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(be)+4)))
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(u8)
	*(*uint16)(unsafe.Add(a, uint32(be)+4)) = uint16(u7)
	goto c
eH:
	lL = l & -2
	an = ad
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	lM = an + 4
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(u4)
	*(*uint16)(unsafe.Add(a, uint32(lM))) = uint16(u3)
	lN = an + 8
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(lN))))
	lO = an + 12
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	*(*uint16)(unsafe.Add(a, uint32(lN))) = uint16(u6)
	*(*uint16)(unsafe.Add(a, uint32(lO))) = uint16(u5)
	lP = an + 16
	lQ = lL - 2
	if lQ != 0 {
		lL = lQ
		an = lP
		goto eJ
	}
	if l&1 == 0 {
		goto c
	}
	be = lP
	goto eI
eF:
	lR = l & -2
	ao = ad
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	lS = ao + 4
	va = int32(*(*uint16)(unsafe.Add(a, uint32(lS))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(va)
	*(*uint16)(unsafe.Add(a, uint32(lS))) = uint16(u9)
	lT = ao + 6
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(lT))))
	lU = ao + 10
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	*(*uint16)(unsafe.Add(a, uint32(lT))) = uint16(vc)
	*(*uint16)(unsafe.Add(a, uint32(lU))) = uint16(vb)
	lV = ao + 12
	lW = lR - 2
	if lW != 0 {
		lR = lW
		ao = lV
		goto eK
	}
	if l&1 == 0 {
		goto c
	}
	bf = lV
	goto eG
cI:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch vs - 8 {
	case 0:
		goto eL
	default:
		goto f
	case 8:
		goto eM
	}
cH:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cg == 0 {
		goto f
	}
	lY = cg & 3
	if 4 <= uint32(cg) {
		goto eN
	}
	l8 = aG
eO:
	l9 = lY
	ci = l8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	vr = vq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(vr)
	ma = 1
	mb = l9 - ma
	if mb != 0 {
		l9 = mb
		ci = ci + ma
		goto eP
	}
	goto f
eN:
	ap = aG
	lZ = cg & -4
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ch = -1
	vj = vi ^ ch
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(vj)
	l2 = ap + 1
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	vl = vk ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(vl)
	l3 = ap + 2
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	vn = vm ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(vn)
	l4 = ap + 3
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	vp = vo ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(vp)
	l5 = 4
	l6 = ap + l5
	l7 = lZ - l5
	if l7 != 0 {
		ap = l6
		lZ = l7
		goto eQ
	}
	if lY == 0 {
		goto f
	}
	l8 = l6
	goto eO
eM:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ef == 0 {
		goto f
	}
	mo = 1
	mp = int32(uint32(ef-mo)>>2) + mo
	mq = mp & 3
	if 13 <= uint32(ef) {
		goto eR
	}
	mC = aG
eS:
	mD = mq
	bg = mC
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	mE = -1
	vU = vT ^ mE
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(vU)
	mF = 1
	mG = bg + mF
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	vW = vV ^ mE
	*(*uint8)(unsafe.Add(a, uint32(mG))) = uint8(vW)
	mH = mD - mF
	if mH != 0 {
		mD = mH
		bg = bg + 4
		goto eT
	}
	goto f
eL:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ed == 0 {
		goto f
	}
	ee = 1
	mc = int32(uint32(ed-ee)>>(uint(ee)%32)) + ee
	md = mc & 3
	if 7 <= uint32(ed) {
		goto eU
	}
	ml = aG
eV:
	mm = md
	ck = ml
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	vC = vB ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(vC)
	mn = mm - 1
	if mn != 0 {
		mm = mn
		ck = ck + 2
		goto eW
	}
	goto f
eU:
	aq = aG
	me = mc & -4
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cj = -1
	vu = vt ^ cj
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(vu)
	mf = aq + 2
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	vw = vv ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(vw)
	mg = 4
	mh = aq + mg
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	vy = vx ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(vy)
	mi = aq + 6
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	vA = vz ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(vA)
	mj = aq + 8
	mk = me - mg
	if mk != 0 {
		aq = mj
		me = mk
		goto eX
	}
	if md == 0 {
		goto f
	}
	ml = mj
	goto eV
eR:
	F = aG
	mr = mp & 2147483644
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ae = -1
	vE = vD ^ ae
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(vE)
	ms = F + 1
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	vG = vF ^ ae
	*(*uint8)(unsafe.Add(a, uint32(ms))) = uint8(vG)
	mt = 4
	mu = F + mt
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	vI = vH ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mu))) = uint8(vI)
	mv = F + 5
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(mv))))
	vK = vJ ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mv))) = uint8(vK)
	mw = F + 8
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	vM = vL ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(vM)
	mx = F + 9
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	vO = vN ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mx))) = uint8(vO)
	my = F + 12
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(my))))
	vQ = vP ^ ae
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(vQ)
	mz = F + 13
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	vS = vR ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(vS)
	mA = F + 16
	mB = mr - mt
	if mB != 0 {
		F = mA
		mr = mB
		goto eY
	}
	if mq == 0 {
		goto f
	}
	mC = mA
	goto eS
aJ:
	switch cl - 2 {
	case 0:
		mV = 6
		goto T
	default:
		goto l
	case 4:
		goto eZ
	}
aI:
	switch cl - 2 {
	case 0:
		eg = 3
	default:
		goto l
	case 4:
		goto e0
	}
e1:
	if aH == 0 {
		goto l
	}
	mK = 1
	mL = mJ + mK
	if aH != mK {
		goto e2
	}
	aJ = mL
e3:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	wb = wa - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(wb)
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	wd = wc - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(wd)
	goto l
e0:
	eg = 4
	goto e1
e2:
	mM = aH & -2
	aI = mL
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 2
	mN = aI + eh
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	mO = 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aI+mO))))
	v3 = v2 - mP
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(v3)
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	v5 = v4 - mP
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(v5)
	bh = eg + aI
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+mO))))
	v7 = v6 - mQ
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(v7)
	mR = bh + eh
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	v9 = v8 - mQ
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(v9)
	mS = eg + bh
	mT = mM - eh
	if mT != 0 {
		mM = mT
		aI = mS
		goto e4
	}
	if aH&1 == 0 {
		goto l
	}
	aJ = mS
	goto e3
T:
	if aH == 0 {
		goto l
	}
	mW = aH
	af = mJ + 3
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = af + 3
	we = int32(*(*uint8)(unsafe.Add(a, uint32(mX))))
	mY = 2
	mZ = af + mY
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	bi = 8
	ei = 1
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(af+ei))))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	m0 = wg | wh<<(uint(bi)%32)
	m1 = we | wf<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(m1)
	m2 = af - ei
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	m3 = af - mY
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = wi | wj<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(m2))) = uint8(m4)
	wk = int32(uint32(m1) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mZ))) = uint8(wk)
	wl = int32(uint32(m4) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(wl)
	m5 = mW - ei
	if m5 != 0 {
		mW = m5
		af = mV + af
		goto e5
	}
	goto l
eZ:
	mV = 8
	goto T
aK:
	if ag == 0 {
		goto b
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if int32(uint32(wz)>>(uint(ek)%32)) != 0 {
		goto e6
	}
e7:
	if ag < 2 {
		goto b
	}
	eK = ar - 1
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if wA != 0 {
		goto e9
	}
fa:
	ni = eK - 1
	if uint32(bj) < uint32(ni) {
		eK = ni
		goto e8
	}
	goto b
aL:
	if ag == 0 {
		goto b
	}
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cq = int32(uint32(wt) >> (uint(ek) % 32))
	ew = int32(uint32(cq) >> 6)
	ex = 3
	ey = int32(uint32(cq)>>4) & ex
	ez = int32(uint32(cq)>>2) & ex
	eA = cq & ex
	eB = *(*int32)(unsafe.Add(a, uint32(c)+428))
	wu = base.B2i32(eB < eA)
	if eB < eA {
		goto fb
	}
	cr = eB
fc:
	wv = base.B2i32(uint32(cr) < uint32(ez))
	if uint32(cr) < uint32(ez) {
		goto fd
	}
	cs = cr
fe:
	ww = base.B2i32(uint32(cs) < uint32(ey))
	if uint32(cs) < uint32(ey) {
		goto ff
	}
	ct = cs
fg:
	if uint32(ct) < uint32(ew) {
		goto fh
	}
	eC = ct
fi:
	nf = 0
	if base.B2i32(ww|(wv|wu) == nf)&base.B2i32(uint32(ew) <= uint32(ct)) == nf {
		goto fj
	}
fk:
	if ag < 2 {
		goto b
	}
	cu = eC
	eD = ar - 1
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eE = int32(uint32(cv) >> 6)
	eF = 3
	eG = int32(uint32(cv)>>4) & eF
	eH = int32(uint32(cv)>>2) & eF
	eI = cv & eF
	if cu < eI {
		goto fm
	}
	cw = cu
fn:
	wx = base.B2i32(uint32(cw) < uint32(eH))
	if uint32(cw) < uint32(eH) {
		goto fo
	}
	cx = cw
fp:
	wy = base.B2i32(uint32(cx) < uint32(eG))
	if uint32(cx) < uint32(eG) {
		goto fq
	}
	cy = cx
fr:
	if uint32(cy) < uint32(eE) {
		goto fs
	}
	eJ = cy
ft:
	ng = 0
	if base.B2i32(wy|(base.B2i32(uint32(cu) < uint32(eI))|wx) == ng)&base.B2i32(uint32(eE) <= uint32(cy)) == ng {
		goto fu
	}
fv:
	nh = eD - 1
	if uint32(bj) < uint32(nh) {
		cu = eJ
		eD = nh
		goto fl
	}
	goto b
aM:
	if ag == 0 {
		goto b
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	nb = int32(uint32(wr) >> (uint(ek) % 32))
	eo = int32(uint32(nb) >> 4)
	ep = nb & 15
	eq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	ws = base.B2i32(eq < ep)
	if eq < ep {
		goto fw
	}
	cn = eq
fx:
	if uint32(cn) < uint32(eo) {
		goto fy
	}
	er = cn
fz:
	nc = 0
	if base.B2i32(ws == nc)&base.B2i32(uint32(eo) <= uint32(cn)) == nc {
		goto fA
	}
fB:
	if ag < 2 {
		goto b
	}
	co = er
	es = ar - 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	et = int32(uint32(nd) >> 4)
	eu = nd & 15
	if co < eu {
		goto fD
	}
	cp = co
fE:
	if uint32(cp) < uint32(et) {
		goto fF
	}
	ev = cp
fG:
	if base.B2i32(uint32(et) <= uint32(cp))&base.B2i32(uint32(eu) <= uint32(co)) == 0 {
		goto fH
	}
fI:
	ne = es - 1
	if uint32(bj) < uint32(ne) {
		co = ev
		es = ne
		goto fC
	}
	goto b
aN:
	if ag == 0 {
		goto b
	}
	wq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	el = ar
	em = wq
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if em < en {
		goto fK
	}
	m9 = em
fL:
	na = el - 1
	if uint32(bj) < uint32(na) {
		el = na
		em = m9
		goto fJ
	}
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = en
	m9 = en
	goto fL
fw:
	cn = ep
	goto fx
fy:
	er = eo
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = er
	goto fB
fD:
	cp = eu
	goto fE
fF:
	ev = et
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = ev
	goto fI
fb:
	cr = eA
	goto fc
fd:
	cs = ez
	goto fe
ff:
	ct = ey
	goto fg
fh:
	eC = ew
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eC
	goto fk
fm:
	cw = eI
	goto fn
fo:
	cx = eH
	goto fp
fq:
	cy = eG
	goto fr
fs:
	eJ = eE
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eJ
	goto fv
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto e7
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto fa
aO:
	ai = -257
	p = ah & (0 - ah)
	goto q
aP:
	ai = 0
	p = ah
	goto q
aQ:
	nm = nl
	nn = f & 33554428
	bk = i
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*int8)(unsafe.Add(a, uint32(bk+1))))
	np = no & 255
	if no < 0 {
		goto fN
	}
	nq = np
fO:
	nr = int32(*(*int8)(unsafe.Add(a, uint32(bk+2))))
	ns = nr & 255
	if nr < 0 {
		goto fP
	}
	nt = ns
fQ:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(bk+3))))
	nv = nu & 255
	if nu < 0 {
		goto fR
	}
	nw = nv
fS:
	eM = bk + 4
	nx = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	ny = nx & 255
	if nx < 0 {
		goto fT
	}
	nz = ny
fU:
	eN = nm + nq + nt + nw + nz
	nA = nn - 4
	if nA != 0 {
		nm = eN
		nn = nA
		bk = eM
		goto fM
	}
	if nk == 0 {
		ai = eN
		p = ah
		goto q
	}
	nB = eN
	nC = eM
	goto aR
fN:
	nq = 256 - np
	goto fO
fP:
	nt = 256 - ns
	goto fQ
fR:
	nw = 256 - nv
	goto fS
fT:
	nz = 256 - ny
	goto fU
aT:
	nH = 256 - nG
	goto aU
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+400))
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(eP)
	eQ = i + eP
	eR = bl + eP
	if e == 0 {
		cz = eR
		cA = eQ
		goto U
	}
	nL = 7
	nM = e & nL
	if uint32(nL) <= uint32(e-1) {
		goto fV
	}
	nW = eR
	nX = eQ
fW:
	nY = nM
	eV = nW
	eW = nX
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(wK)
	eX = 1
	nZ = eW + eX
	n0 = eV + eX
	n1 = nY - eX
	if n1 != 0 {
		nY = n1
		eV = n0
		eW = nZ
		goto fX
	}
	cz = n0
	cA = nZ
U:
	if uint32(f) <= uint32(e) {
		o = bl
		goto d
	}
	eY = (f - e) & 3
	if eY == 0 {
		goto fY
	}
	n2 = eY
	eZ = cz
	e0 = cA
	n3 = i
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	cB = 1
	e1 = n3 + cB
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	wN = wL - wM
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(wN)
	n4 = eZ + cB
	n5 = e0 + cB
	n6 = n2 - cB
	if n6 != 0 {
		n2 = n6
		eZ = n4
		e0 = n5
		n3 = e1
		goto fZ
	}
	n7 = eY + e
	n8 = n4
	n9 = n5
	oa = e1
f0:
	if 4294967292 < uint32(e-f) {
		o = bl
		goto d
	}
	aK = oa + 4
	ob = f - n7
	aL = n8
	aM = n9
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	e2 = 3
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e2))))
	wQ = wO - wP
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(wQ)
	e3 = 1
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e3))))
	e4 = 2
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e4))))
	wT = wR - wS
	*(*uint8)(unsafe.Add(a, uint32(aL+e3))) = uint8(wT)
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e4))))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e3))))
	wW = wU - wV
	*(*uint8)(unsafe.Add(a, uint32(aL+e4))) = uint8(wW)
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e2))))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	wZ = wX - wY
	*(*uint8)(unsafe.Add(a, uint32(aL+e2))) = uint8(wZ)
	cC = 4
	oc = ob - cC
	if oc != 0 {
		aK = aK + cC
		ob = oc
		aL = aL + cC
		aM = aM + cC
		goto f1
	}
	o = bl
	goto d
fV:
	nN = e & 56
	K = eR
	L = eQ
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(wC)
	nO = 1
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(L+nO))))
	*(*uint8)(unsafe.Add(a, uint32(K+nO))) = uint8(wD)
	nP = 2
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(L+nP))))
	*(*uint8)(unsafe.Add(a, uint32(K+nP))) = uint8(wE)
	nQ = 3
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(L+nQ))))
	*(*uint8)(unsafe.Add(a, uint32(K+nQ))) = uint8(wF)
	nR = 4
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(L+nR))))
	*(*uint8)(unsafe.Add(a, uint32(K+nR))) = uint8(wG)
	nS = 5
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(L+nS))))
	*(*uint8)(unsafe.Add(a, uint32(K+nS))) = uint8(wH)
	nT = 6
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(L+nT))))
	*(*uint8)(unsafe.Add(a, uint32(K+nT))) = uint8(wI)
	nU = 7
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+nU))))
	*(*uint8)(unsafe.Add(a, uint32(K+nU))) = uint8(wJ)
	eS = 8
	eT = L + eS
	eU = K + eS
	nV = nN - eS
	if nV != 0 {
		nN = nV
		K = eU
		L = eT
		goto f2
	}
	if nM == 0 {
		cz = eU
		cA = eT
		goto U
	}
	nW = eU
	nX = eT
	goto fW
fY:
	n7 = e
	n8 = cz
	n9 = cA
	oa = i
	goto f0
aW:
	cF = 0
	fj = cE
	fk = e6
	goto I
aX:
	ot = 0
	ou = cE
	ov = e6
	goto a7
aZ:
	ol = 256 - ok
	goto a0
a1:
	on = 256 - om
	goto a2
a3:
	op = 256 - oo
	goto a4
a5:
	or = 256 - oq
	goto a6
a9:
	oz = 256 - oy
	goto ba
bc:
	oG = 256 - oF
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oH
	goto bf
bg:
	as = *(*int32)(unsafe.Add(a, uint32(c)+400))
	w2 = 2
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(w2)
	if f == 0 {
		o = as
		goto d
	}
	oI = 3
	oJ = f & oI
	fq = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if uint32(f-1) < uint32(oI) {
		goto f3
	}
	bm = 0
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = bm + as
	fr = 1
	cL = bm + i
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fr))))
	cM = fq + bm
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fr))))
	w5 = w3 - w4
	*(*uint8)(unsafe.Add(a, uint32(cK+fr))) = uint8(w5)
	fs = 2
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fs))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fs))))
	w8 = w6 - w7
	*(*uint8)(unsafe.Add(a, uint32(cK+fs))) = uint8(w8)
	ft = 3
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+ft))))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(cM+ft))))
	xb = w9 - xa
	*(*uint8)(unsafe.Add(a, uint32(cK+ft))) = uint8(xb)
	cN = 4
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(cL+cN))))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN))))
	xe = xc - xd
	*(*uint8)(unsafe.Add(a, uint32(cK+cN))) = uint8(xe)
	bn = bm + cN
	if f&-4 != bn {
		bm = bn
		goto f4
	}
	if oJ == 0 {
		o = as
		goto d
	}
	oK = fq + bn
	oL = bn + i
	oM = bn + as
f5:
	fu = 1
	fv = oK + fu
	oN = oJ
	fw = oM + fu
	fx = oL + fu
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	xh = xf - xg
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(xh)
	cO = 1
	oO = oN - cO
	if oO != 0 {
		fv = fv + cO
		oN = oO
		fw = fw + cO
		fx = fx + cO
		goto f6
	}
	o = as
	goto d
f3:
	oK = fq
	oL = i
	oM = as
	goto f5
bh:
	cT = 0
	goto L
bj:
	oR = 256 - oQ
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oS
	goto bm
bn:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xm = 3
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(xm)
	fD = 1
	cV = i + fD
	cW = bo + fD
	xn = *(*int32)(unsafe.Add(a, uint32(c)+392))
	cX = xn + fD
	if e == 0 {
		bs = cX
		bt = cW
		bu = cV
		goto V
	}
	oT = 3
	oU = e & oT
	if uint32(oT) <= uint32(e-1) {
		goto f7
	}
	oY = cX
	oZ = cW
	o0 = cV
f8:
	fG = oY
	fH = oZ
	fI = o0
	o1 = oU
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	br = 1
	xC = xA - int32(uint32(xB)>>(uint(br)%32))
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(xC)
	o2 = fI + br
	o3 = fH + br
	o4 = fG + br
	o5 = o1 - br
	if o5 != 0 {
		fG = o4
		fH = o3
		fI = o2
		o1 = o5
		goto f9
	}
	bs = o4
	bt = o3
	bu = o2
V:
	if uint32(f) <= uint32(e) {
		o = bo
		goto d
	}
	o6 = 1
	o7 = e + o6
	if (f-e)&o6 != 0 {
		goto ga
	}
	o8 = bs
	o9 = bt
	pa = bu
	pb = e
	pc = i
gb:
	if o7 == f {
		o = bo
		goto d
	}
	c1 = o8
	c2 = pc + 2
	c3 = o9
	c4 = pa
	pd = f - pb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	aR = 1
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(c2-aR))))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	xK = xH - int32(uint32(xI+xJ)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(xK)
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(c4+aR))))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(c1+aR))))
	xO = xL - int32(uint32(xM+xN)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3+aR))) = uint8(xO)
	bw = 2
	pe = pd - bw
	if pe != 0 {
		c1 = c1 + bw
		c2 = c2 + bw
		c3 = c3 + bw
		c4 = c4 + bw
		pd = pe
		goto gc
	}
	o = bo
	goto d
f7:
	bp = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = bp + cW
	cZ = bp + cV
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = cX + bp
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	at = 1
	xq = xo - int32(uint32(xp)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(xq)
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+at))))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(c0+at))))
	xt = xr - int32(uint32(xs)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+at))) = uint8(xt)
	fE = 2
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fE))))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fE))))
	xw = xu - int32(uint32(xv)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fE))) = uint8(xw)
	fF = 3
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fF))))
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fF))))
	xz = xx - int32(uint32(xy)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fF))) = uint8(xz)
	bq = bp + 4
	if e&60 != bq {
		bp = bq
		goto gd
	}
	oV = cX + bq
	oW = bq + cW
	oX = bq + cV
	if oU == 0 {
		bs = oV
		bt = oW
		bu = oX
		goto V
	}
	oY = oV
	oZ = oW
	o0 = oX
	goto f8
ga:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bv = 1
	xG = xD - int32(uint32(xE+xF)>>(uint(bv)%32))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(xG)
	o8 = bs + bv
	o9 = bt + bv
	pa = bu + bv
	pb = o7
	pc = i + bv
	goto gb
bo:
	c8 = 0
	fS = c7
	fT = c6
	fU = bx
	goto N
bp:
	pr = 0
	fN = c7
	fO = bx
	fP = c6
	goto bv
br:
	pl = 256 - pk
	goto bs
bt:
	pn = 256 - pm
	goto bu
bw:
	pt = 256 - ps
	goto bx
bz:
	pw = 256 - pv
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = px
	goto bC
B:
	if uint32(f) <= uint32(e) {
		o = dd
		goto d
	}
	gB = gy
	gC = bC
	qg = f - e
	gD = gz
	gE = gA
	gF = bD
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	gH = qi - gG
	qj = 31
	qk = gH >> (uint(qj) % 32)
	ql = gH ^ qk - qk
	gI = qh - gG
	qm = gH + gI
	qn = qm >> (uint(qj) % 32)
	qo = qm ^ qn - qn
	if uint32(qo) < uint32(ql) {
		goto gf
	}
	gJ = qh
gg:
	qp = gI >> 31
	qq = gI ^ qp - qp
	if uint32(qo) < uint32(qq) {
		goto gh
	}
	qr = qi
gi:
	if uint32(ql) < uint32(qq) {
		goto gj
	}
	qs = qr
gk:
	yr = yq - qs
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(yr)
	aT = 1
	qt = qg - aT
	if qt != 0 {
		gB = gB + aT
		gC = gC + aT
		qg = qt
		gD = gD + aT
		gE = gE + aT
		gF = gF + aT
		goto ge
	}
	o = dd
	goto d
W:
	gv = p8
	gw = p9
	qb = pz
	gx = qa
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	yp = yn - yo
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(yp)
	dm = 1
	qc = gv + dm
	qd = gx + dm
	qe = gw + dm
	qf = qb - dm
	if qf != 0 {
		gv = qc
		gw = qe
		qb = qf
		gx = qd
		goto gl
	}
	gy = qc
	gz = qe
	gA = qd
	goto B
gm:
	p5 = bF + bC
	p6 = bF + de
	p7 = bF + bD
	if pz == 0 {
		gy = p7
		gz = p5
		gA = p6
		goto B
	}
	p8 = p7
	p9 = p5
	qa = p6
	goto W
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+400))
	x0 = 4
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(x0)
	f1 = 1
	bC = i + f1
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bD = x1 + f1
	de = dd + f1
	if e == 0 {
		goto gn
	}
	py = 3
	pz = e & py
	if uint32(e-1) < uint32(py) {
		goto gp
	}
	bE = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = bE + de
	dg = bE + bC
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	dh = bE + bD
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	x4 = x2 - x3
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(x4)
	f2 = 1
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f2))))
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f2))))
	x7 = x5 - x6
	*(*uint8)(unsafe.Add(a, uint32(df+f2))) = uint8(x7)
	f3 = 2
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f3))))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f3))))
	ya = x8 - x9
	*(*uint8)(unsafe.Add(a, uint32(df+f3))) = uint8(ya)
	f4 = 3
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f4))))
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f4))))
	yd = yb - yc
	*(*uint8)(unsafe.Add(a, uint32(df+f4))) = uint8(yd)
	bF = bE + 4
	if e&60 != bF {
		bE = bF
		goto gq
	}
	goto gm
gn:
	gy = bD
	gz = bC
	gA = de
	goto B
gp:
	p8 = bD
	p9 = bC
	qa = de
	goto W
bE:
	gf = bG
	gg = dj
	dk = 0
	gh = bH
	goto P
bF:
	ga = bH
	gb = bG
	gc = dj
	pM = 0
	goto bL
bH:
	pG = 256 - pF
	goto bI
bJ:
	pI = 256 - pH
	goto bK
bM:
	pO = 256 - pN
	goto bN
bP:
	gs = gp
	goto bQ
bR:
	p0 = gs
	goto bS
bT:
	p1 = gs
	goto bU
bV:
	p3 = 256 - p2
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = p4
	goto bY
gf:
	gJ = gG
	goto gg
gh:
	qr = gJ
	goto gi
gj:
	qs = gJ
	goto gk
bZ:
	yu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = qu
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = yu
	goto b0
b1:
	if c == 0 {
		goto u
	}
	yy = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yz = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if uint32(yz) <= uint32(yy) {
		goto u
	}
	qx = 0
	m.StepsLeft = b - 1
	Fn13408(m, c, qx, qx, 2)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if qy != 0 {
		goto gr
	}
u:
	goto b2
gr:
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn14222(m *base.Module, l0 int32) int32 {
	return 5633
}
func Fn14346(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ks, al, kt, f, c, d, h, n, s, o, p, q, t, ku, kv, kw int32
	var kx, fb, ky, kz, kA, fc, fd, kB, fe, aJ, kC, kD, kE, ff, cP, cQ int32
	var am, aK, kF, kG, kH, kI, kJ, kK, fg, kL, kM, kN, kO, kP, kQ, bm int32
	var kR, kS, kT, X, fh, kU, kV, kW, kX, kY, bn, fi, aL, kZ, bo, k0 int32
	var k1, k2, k3, fj, fk, k4, fl, fm, k5, k6, k7, fn, bp, aM, an, k8 int32
	var k9, fo, cR, aN, la, lb, lc, ld, cS, le, lf, cT, cU, fp, lg, lh int32
	var li, lj, fq, fr, fs, ft, lk, cV, ll, lm, fu, ln, fv, fw, ao, e int32
	var ap, aO, lo, lp, lq, lr, ls, lt, fx, lu, lv, lw, lx, ly, lz, bq int32
	var lA, fy, lB, lC, lD, fz, lE, lF, lG, fA, lH, br, fB, fC, lI, fD int32
	var lJ, lK, lL, g, bs, aP, aq, lM, lN, fE, aQ, ar, lO, lP, fF, lQ int32
	var lR, aR, lS, cW, fG, lT, lU, fH, lV, lW, lX, bt, lY, aS, lZ, bu int32
	var l1, l2, l3, l4, l5, l6, l7, l8, fI, l9, ma, mb, mc, md, me, mf int32
	var mg, mh, fJ, fK, mi, mj, fL, bv, fM, fN, fO, mk, fP, bw, fQ, fR int32
	var fS, fT, fU, ml, mm, mn, mo, cX, mp, mq, fV, fW, aT, mr, bx, ms int32
	var mt, mu, mv, mw, as, mx, by, my, mz, fX, mA, mB, mC, mD, cY, mE int32
	var bz, mF, mG, mH, mI, mJ, mK, mL, cZ, mM, C, mN, c0, bA, fY, fZ int32
	var f0, c1, f1, c2, v, aU, f2, mO, mP, mQ, f3, mR, mS, c3, z, c4 int32
	var bB, f4, f5, f6, H, c5, c6, bC, f7, f8, f9, c7, mT, c8, mU, bD int32
	var mV, c9, mW, ga, gb, gc, mX, da, gd, mY, mZ, m0, m1, ge, gf, m2 int32
	var m3, m4, gg, gh, m5, m6, at, gi, m7, aV, m8, gj, m9, na, nb, gk int32
	var nc, nd, ne, nf, db, gl, gm, ng, gn, dc, I, nh, aW, gp, ae, gq int32
	var dd, bE, J, de, aX, aY, bF, bG, A, af, ni, nj, nk, gr, nl, nm int32
	var bH, gs, nn, gt, bI, bJ, au, gu, gv, av, bK, gw, no, np, df, gx int32
	var nq, gy, nr, dg, dh, bL, gz, gA, ns, nt, di, dj, dk, gB, gC, bM int32
	var gD, bN, bO, nu, gE, nv, nw, nx, dl, gF, gG, gH, dm, gI, dn, do int32
	var gJ, ny, gK, gL, dp, dq, gM, gN, nz, nA, gO, bP, dr, nB, nC, gP int32
	var gQ, gR, gS, aZ, a0, gT, gU, ds, nD, gV, nE, gW, dt, nF, du, nG int32
	var nH, gX, gY, gZ, g0, nI, nJ, nK, dv, g1, g2, g3, nL, a1, g4, bQ int32
	var bR, g5, g6, g7, bS, bT, ag, nM, nN, dw, g8, g9, ha, nO, hb, hc int32
	var nP, hd, nQ, dx, he, hf, nR, nS, nT, nU, hg, hh, nV, hi, hj, Y int32
	var aa, dy, bU, aw, dz, nW, hk, hl, hm, hn, ho, dA, dB, dC, hp, nX int32
	var dD, bV, hq, bW, hr, nY, nZ, hs, ht, dE, hu, n0, n1, hv, dF, n2 int32
	var bX, dG, bY, hw, bZ, hx, b0, hy, n3, n4, hz, hA, dH, a2, hB, n5 int32
	var n6, hC, dI, n7, n8, hD, hE, n9, hF, x, hG, a3, ax, hH, hI, hJ int32
	var hK, oa, hL, hM, hN, hO, ob, hP, dJ, hQ, oc, od, oe, hR, dK, b1 int32
	var dL, b2, a4, hS, hT, of, og, dM, hU, hV, dN, hW, hX, oh, b3, hY int32
	var hZ, dO, h0, ah, b4, b5, dP, b6, h1, ay, a5, oi, oj, ok, ol, om int32
	var on, h2, oo, op, oq, or, os, ot, ab, ou, ov, h3, h4, ow, ox, h5 int32
	var dQ, oy, u, b7, a6, az, oz, oA, h6, a7, h7, oB, oC, oD, oE, dR int32
	var oF, oG, dS, h8, h9, oH, oI, oJ, oK, oL, oM, ia, dT, ib, ic, id int32
	var b8, ie, b9, ca, oN, oO, dU, oP, oQ, ig, oR, oS, ih, oT, oU, dV int32
	var ii, ij, dW, dX, ik, oV, oW, il, im, in, K, io, a8, ip, iq, oX int32
	var oY, oZ, o0, ir, dY, dZ, cb, cc, d0, o1, o2, is, o3, o4, d1, o5 int32
	var o6, o7, o8, d2, it, d3, iu, iv, cd, d4, o9, ce, pa, iw, ix, iy int32
	var pb, pc, pd, pe, iz, pf, iA, pg, j, d5, d6, cf, iB, iC, iD, iE int32
	var ph, iF, pi, pj, pk, pl, d7, cg, pm, pn, ch, iG, Z, ci, iH, cj int32
	var d8, d9, po, ea, iI, eb, iJ, ec, pp, pq, iK, ck, a9, iL, cl, pr int32
	var ed, iM, ai, ee, ps, pt, pu, pv, iN, iO, pw, px, py, iP, pz, pA int32
	var iQ, pB, pC, iR, pD, ef, eg, ba, iS, iT, iU, pE, iV, eh, cm, aj int32
	var iW, iX, aA, iY, iZ, ei, bb, pF, pG, pH, i0, pI, pJ, pK, D, i1 int32
	var pL, pM, pN, bc, bd, ej, cn, pO, ek, el, pP, pQ, i2, i3, aB, em int32
	var co, i4, pR, i5, i6, pS, pT, pU, i7, cp, i8, i9, en, eo, ja, pV int32
	var ep, jb, eq, ac, pW, pX, pY, pZ, p0, p1, p2, p3, jc, jd, er, p4 int32
	var p5, p6, es, cq, aC, cr, aD, et, p7, je, jf, p8, jg, p9, jh, ji int32
	var qa, jj, jk, jl, aE, eu, qb, aF, jm, be, jn, qc, jo, qd, qe, jp int32
	var jq, jr, qf, qg, js, qh, jt, w, y, ad, ju, i, qi, qj, ev, qk int32
	var cs, ew, ql, ex, jv, jw, ct, jx, ey, qm, qn, cu, bf, qo, qp, ez int32
	var eA, cv, qq, jy, cw, eB, jz, qr, qs, eC, jA, bg, eD, jB, jC, qt int32
	var cx, bh, jD, qu, eE, jE, qv, qw, qx, qy, qz, qA, eF, eG, jF, cy int32
	var qB, qC, qD, qE, eH, qF, qG, qH, jG, qI, jH, qJ, qK, qL, qM, qN int32
	var jI, jJ, eI, jK, bi, cz, jL, qO, qP, qQ, qR, qS, jM, qT, qU, qV int32
	var qW, qX, jN, jO, jP, qY, qZ, q0, jQ, q1, aG, q2, q3, q4, q5, q6 int32
	var jR, q7, q8, q9, ra, eJ, rb, eK, jS, jT, rc, jU, jV, rd, re, jW int32
	var rf, aH, jX, eL, eM, jY, eN, rg, rh, ri, rj, eO, jZ, j0, j1, rk int32
	var j2, j3, j4, j5, rl, j6, j7, rm, eP, j8, eQ, j9, k, l, eR, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, cA, aI, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, eS, ka, kb, bj, rx, cM, ry, rz, rA, kc int32
	var eT, kd, ke, bk, rB, cN, rC, rD, rE, kf, eU, eV, eW, eX, L, eY int32
	var eZ, e0, e1, e2, e3, e4, rF, rG, rH, rI, rJ, rK, kg, rL, rM, kh int32
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var E, N, O, F, P, Q, G, R, S, T, U, r3, bl, r4, cO, r5 int32
	var r6, r7, r8, ki, r9, e5, e6, e7, e8, e9, kj, kk, kl, km, kn, ko int32
	var V, W, r, sa, sb, sc, sd, se, sf, kp, sg, sh, kq, si, sj, sk int32
	var sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx int32
	var ak, B, fa, kr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = le, mz, mC, mK, od, oF, qw, rr, rt, rH, rJ, rL, rR, rX, rZ, sc
	_, _, _, _, _ = se, sg, sm, ss, su
	ks = m.G0
	al = ks - 464
	m.G0 = al
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = l0
	c = al
	d = kt
	h = 0
	n = al + 264
	s = l0 + 120
	o = al + 404
	p = al + 316
	q = al + 240
	t = l0 + 72
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 0 <= ku {
		goto p
	}
	m.StepsLeft = b - 1
	kv = Fn14341(m, d)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv == 0 {
		goto p
	}
	V = c
	W = 0
	r = h
c:
	if r == 0 {
		goto q
	}
	sa = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(r) < uint32(sa) {
		goto r
	}
	sb = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(sb) <= uint32(r) {
		goto r
	}
	sc = 75670208
	sd = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(r))) = sd
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	se = 75669844
	sf = *(*int32)(unsafe.Add(a, _consts[22]))
	kp = 1
	*(*int32)(unsafe.Add(a, _consts[22])) = sf - kp
	sg = 75670212
	sh = *(*int32)(unsafe.Add(a, _consts[23]))
	kq = sh + kp
	*(*int32)(unsafe.Add(a, _consts[23])) = kq
	si = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[25])) = base.B2i32(kq < si)
q:
	m.G0 = V + 464
	m.StepsLeft = b
	return W
p:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if kx == 0 {
		goto ae
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if fd != 0 {
		cV = fd
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	if fe != 0 {
		goto af
	}
ag:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	am = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(am)+20))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(am)+28)))
	if kF&4 == cP {
		goto t
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	kH = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(kG) < uint32(kH) {
		goto t
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aK)+104))
	if kI == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	kJ = Fn14013(m, am)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	bm = kJ
u:
	if bm != 0 {
		fs = bm
		goto v
	}
ah:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	kS = Fn14253(m, cQ, c+200, c+416, kR, 0)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = kS
	X = *(*int32)(unsafe.Add(a, uint32(c)+200))
	fh = c + 224
	m.StepsLeft = b - 1
	Fn14380(m, d, X, fh)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+17)))
	if kV != 0 {
		goto ai
	}
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bn != 0 {
		goto ak
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	fj = k3 << 1
	if fj != 0 {
		goto al
	}
am:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	fl = k4 << 2
	if fl != 0 {
		goto an
	}
ao:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(k5)
	k6 = *(*int32)(unsafe.Add(a, uint32(X)+56))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	fn = k7 & 247
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+56))
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	if k8&12 == 0 {
		goto w
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(an)+40))
	fo = k9 - bp
	if fo == 0 {
		goto w
	}
	base.MemoryFill(m, bp+aM, int32(0), fo)
w:
	cR = 0
	aN = bp + aM
	*(*uint8)(unsafe.Add(a, uint32(aN)+7)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(aN)+1)) = cR
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(fn)
	la = *(*int32)(unsafe.Add(a, uint32(an)+40))
	lb = int32(uint32(la) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aN)+5)) = uint8(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(an)+40))
	*(*uint8)(unsafe.Add(a, uint32(aN)+6)) = uint8(lc)
	ld = *(*int32)(unsafe.Add(a, uint32(an)+40))
	cS = bp + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = (ld - cS) & 65535
	m.StepsLeft = b - 1
	le = Fn14244(m, d, fn)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cS + aM
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cT)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(cT)
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cU)
	fp = *(*int32)(unsafe.Add(a, uint32(an)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aM + fp
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aM + lg
	lh = fp - cU
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(lh)
	li = *(*int32)(unsafe.Add(a, uint32(d)+56))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+416))
	fr = 16711935
	*(*int32)(unsafe.Add(a, uint32(li+lj)+8)) = base.I32_rotr(fq&fr, int32(8)) | base.I32_rotr(fq, int32(24))&fr
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+70)) = cT
	*(*uint8)(unsafe.Add(a, uint32(f)+68)) = uint8(cU)
	e5 = f
	e6 = X
	e7 = c
	e8 = cR
	e9 = h
	kj = n
	kk = s
	kl = o
	km = p
	kn = q
	ko = t
ap:
	*(*int32)(unsafe.Add(a, uint32(e5)+116)) = e6
	if e8 == 0 {
		f = e5
		c = e7
		d = e6
		h = e9
		n = kj
		s = kk
		o = kl
		p = km
		q = kn
		t = ko
		goto ad
	}
	V = e7
	W = e8
	r = e9
	goto c
a:
	m.StepsLeft = b
	return 0
s:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+72))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+32))
	if 2 <= lm {
		goto aq
	}
	fv = 1
	fw = base.I32_extend8_s(cV) - fv
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(t+fw<<(uint(fv)%32)))))
	e = *(*int32)(unsafe.Add(a, uint32(s+fw<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	if lo&4 == 0 {
		goto x
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	lq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if uint32(lp) < uint32(lq) {
		goto x
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aO)+104))
	if lr == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	ls = Fn14013(m, ap)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	bq = ls
y:
	if bq != 0 {
		E = f
		N = c
		O = bq
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
ar:
	lA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if lA < 0 {
		goto as
	}
at:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if lC == 0 {
		goto e
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if lD != 1 {
		goto e
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if fz != lE {
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if lF == 1 {
		goto e
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if lG != ao {
		goto e
	}
	if fz == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fB = 0
	m.StepsLeft = b - 1
	fC = Fn14253(m, br, c+200, c+384, fB, fB)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if fC != 0 {
		E = f
		N = c
		O = fC
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fD
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	lK = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, d, fD)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(lK)
	g = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+24)))
	if lM&12 == 0 {
		goto z
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	fE = lN - bs
	if fE == 0 {
		goto z
	}
	base.MemoryFill(m, bs+aP, int32(0), fE)
z:
	aQ = bs + aP
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+7)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(aQ)+1)) = ar
	lO = 13
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(lO)
	lP = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	fF = 8
	lQ = int32(uint32(lP) >> (uint(fF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+5)) = uint8(lQ)
	lR = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+6)) = uint8(lR)
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(ar)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 8587
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 8588
	lS = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(lS)
	cW = bs + fF
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cW + aP
	fG = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+21)))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(fG)+30))
	*(*int32)(unsafe.Add(a, uint32(g)+14)) = lU
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aP + fH
	lV = fH - aR
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(lV)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ar)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(ar)
	lW = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = (lW - cW) & 65535
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = d
	lX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = lX
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = c + 352
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 320
	m.StepsLeft = b - 1
	bt = Fn14381(m, c+224, ar, aR, g)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = bt
	if bt != 0 {
		goto av
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(br)+40))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+18)))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+320)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l3 - (l4 + l5) - 2
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	if l6 == 0 {
		goto A
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	l8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = c + 416
	m.StepsLeft = b - 1
	Fn14262(m, br, l7, 5, l8, fI)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(c)+320)))
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if uint32(ma) <= uint32(mb) {
		goto A
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+352))
	m.StepsLeft = b - 1
	Fn14264(m, g, g, mc, fI)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
A:
	me = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	fJ = 1
	fK = mg + mh<<(uint(fJ)%32)
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fK-2))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(fK-fJ))))
	fL = me + mf&(mi<<8|mj)
	bv = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = bv + fL
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fM + fN
	fO = bv + fN
	mk = int32(*(*int8)(unsafe.Add(a, uint32(fM))))
	if 0 <= mk {
		goto ax
	}
	if uint32(bv) < 8 {
		bv = fO
		goto aw
	}
ax:
	fP = fL + fO
	bw = 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = bw + fP
	fR = fQ - 3
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fR
	fS = int32(*(*int8)(unsafe.Add(a, uint32(fQ-4))))
	*(*uint8)(unsafe.Add(a, uint32(c+187+bw))) = uint8(fS)
	fT = bw + 1
	if 0 <= fS {
		goto az
	}
	if uint32(fR) < uint32(fP+9) {
		bw = fT
		goto ay
	}
az:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if fU == 0 {
		goto aA
	}
	cX = fU
aB:
	mp = *(*int32)(unsafe.Add(a, uint32(e)+56))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+384))
	fW = 16711935
	*(*int32)(unsafe.Add(a, uint32(mp+mq)+8)) = base.I32_rotr(fV&fW, int32(8)) | base.I32_rotr(fV, int32(24))&fW
	aT = *(*int32)(unsafe.Add(a, uint32(g)+72))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+28)))
	if mr&32 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn13978(m, aT)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	E = f
	N = c
	O = cX
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
d:
	r3 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(r3)
	bl = *(*int32)(unsafe.Add(a, uint32(F)+72))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+28)))
	if r4&32 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn13978(m, bl)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
aE:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+68)))
	ki = r8 - 1
	*(*uint8)(unsafe.Add(a, uint32(E)+68)) = uint8(ki)
	r9 = *(*int32)(unsafe.Add(a, uint32(G+base.I32_extend8_s(ki)<<2)))
	e5 = E
	e6 = r9
	e7 = N
	e8 = O
	e9 = P
	kj = Q
	kk = G
	kl = R
	km = S
	kn = T
	ko = U
	goto ap
ae:
	fb = 0
	ky = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+40))
	if ky*3 <= kA<<1 {
		V = c
		W = fb
		r = h
		goto c
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if fc == 0 {
		V = c
		W = fb
		r = h
		goto c
	}
	cV = fc
	goto s
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 83295
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8583516
	ft = 11
	m.StepsLeft = b - 1
	Fn13921(m, ft, 8838205, c+160)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	V = c
	W = ft
	r = h
	goto c
af:
	aJ = fe
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == aJ {
		goto B
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if kC != 0 {
		goto B
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+116))
	kE = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if kD == kE {
		goto aF
	}
B:
	ff = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if ff != 0 {
		aJ = ff
		goto aG
	}
	goto ag
v:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	V = c
	W = fs
	r = h
	goto c
t:
	fg = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if fg != 0 {
		fs = fg
		goto v
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aK)+156))
	kM = *(*int32)(unsafe.Add(a, uint32(aK)+168))
	if uint32(kM) < uint32(kL) {
		goto aH
	}
	m.StepsLeft = b - 1
	kP = Fn14015(m, am)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	bm = kP
	goto u
aH:
	m.StepsLeft = b - 1
	kN = Fn14014(m, am)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bm = kN
	goto u
ai:
	kW = *(*int32)(unsafe.Add(a, uint32(c)+416))
	kX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn14262(m, cQ, kW, 5, kX, fh)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto aj
ak:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = fi
	if X == fi {
		V = c
		W = bn
		r = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+72))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+28)))
	if kZ&32 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn13978(m, aL)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	V = c
	W = bn
	r = h
	goto c
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	*(*int32)(unsafe.Add(a, uint32(bo)+144)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	*(*int32)(unsafe.Add(a, uint32(bo)+128)) = k1 - 1
	V = c
	W = bn
	r = h
	goto c
al:
	fk = 28
	base.MemoryCopy(m, X+fk, d+fk, fj)
	goto am
an:
	fm = 36
	base.MemoryCopy(m, X+fm, d+fm, fl)
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83355
	*(*int32)(unsafe.Add(a, uint32(c))) = 8583516
	fu = 11
	m.StepsLeft = b - 1
	Fn13921(m, fu, 8838205, c)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	V = c
	W = fu
	r = h
	goto c
x:
	fx = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	if fx != 0 {
		E = f
		N = c
		O = fx
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aO)+156))
	lv = *(*int32)(unsafe.Add(a, uint32(aO)+168))
	if uint32(lv) < uint32(lu) {
		goto aJ
	}
	m.StepsLeft = b - 1
	ly = Fn14015(m, ap)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	bq = ly
	goto y
aJ:
	m.StepsLeft = b - 1
	lw = Fn14014(m, ap)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	bq = lw
	goto y
as:
	m.StepsLeft = b - 1
	fy = Fn14341(m, e)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if fy != 0 {
		E = f
		N = c
		O = fy
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	goto at
e:
	mw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(mw)+36))
	mx = *(*int32)(unsafe.Add(a, _consts[26]))
	if mx < as {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, _consts[21]))
	if by == 0 {
		goto C
	}
	my = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, _consts[21])) = my
	mz = 75670212
	fX = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fX - 1
	mA = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[25])) = base.B2i32(fX <= mA)
	mB = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(mB) < uint32(as) {
		goto aK
	}
aL:
	mC = 75669844
	mD = *(*int32)(unsafe.Add(a, _consts[22]))
	cY = mD + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = cY
	mE = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(cY) <= uint32(mE) {
		C = by
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = cY
	C = by
g:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = c0
	*(*uint8)(unsafe.Add(a, uint32(c)+312)) = uint8(c0)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 9223372032559808512
	if C == c0 {
		goto aM
	}
	bA = mN & 1
	fY = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	c1 = fZ + f0
	if 2 <= uint32(c1) {
		goto aN
	}
	v = c1
	aU = 0
aO:
	f2 = aU - f0 + v
	if fZ == f2 {
		goto aP
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f3 = mQ + f2<<1
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+1)))
	c3 = fY + mP&(mR<<8|mS)
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c4 = 1
	bB = v + c4
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f5 = 16711935
	f6 = aU - c4
	H = v << 2
	c5 = (f6 + v) << (uint(c4) % 32)
	c6 = base.I32_rotr(f4&f5, int32(8)) | base.I32_rotr(f4, int32(24))&f5
	bC = v
	f7 = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = c + 448
	f9 = f8 + H
	m.StepsLeft = b - 1
	c7 = Fn14338(m, z, c6, f9, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = c7
	if c7 != 0 {
		eP = c7
		j8 = bC
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f9)))
	mU = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	if 0 <= mU {
		goto E
	}
	m.StepsLeft = b - 1
	bD = Fn14341(m, c8)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = bD
	if bD == 0 {
		goto E
	}
	c9 = 0
	if H == c9 {
		k = bD
		l = c9
		goto b
	}
	base.MemoryFill(m, f8, int32(0), H)
	k = bD
	l = c9
b:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if eR == 0 {
		cA = f
		aI = c
		cB = k
		cC = l
		cD = d
		cE = h
		cF = C
		cG = n
		cH = s
		cI = o
		cJ = p
		cK = q
		cL = t
		goto F
	}
	rn = *(*int32)(unsafe.Add(a, _consts[29]))
	if rn != 0 {
		goto aS
	}
aT:
	rv = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[rv].(func(*base.Module, int32))(m, eR)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	cA = f
	aI = c
	cB = k
	cC = l
	cD = d
	cE = h
	cF = C
	cG = n
	cH = s
	cI = o
	cJ = p
	cK = q
	cL = t
F:
	eS = aI + 448
	ka = bB
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kb == 0 {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	if rx&32 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn13978(m, bj)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
G:
	kc = ka - 1
	if kc != 0 {
		eS = eS + 4
		ka = kc
		goto aU
	}
	if cC <= 0 {
		eU = cA
		eV = aI
		eW = cB
		eX = cD
		L = cE
		eY = cF
		eZ = cG
		e0 = cH
		e1 = cI
		e2 = cJ
		e3 = cK
		e4 = cL
		goto H
	}
	eT = aI + 416
	kd = cC
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eT)))
	if ke == 0 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+28)))
	if rB&32 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn13978(m, bk)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
I:
	kf = kd - 1
	if kf != 0 {
		eT = eT + 4
		kd = kf
		goto aW
	}
	eU = cA
	eV = aI
	eW = cB
	eX = cD
	L = cE
	eY = cF
	eZ = cG
	e0 = cH
	e1 = cI
	e2 = cJ
	e3 = cK
	e4 = cL
H:
	if L == 0 {
		goto J
	}
	rF = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(L) < uint32(rF) {
		goto K
	}
	rG = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(rG) <= uint32(L) {
		goto K
	}
	rH = 75670208
	rI = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(L))) = rI
	*(*int32)(unsafe.Add(a, _consts[21])) = L
	rJ = 75669844
	rK = *(*int32)(unsafe.Add(a, _consts[22]))
	kg = 1
	*(*int32)(unsafe.Add(a, _consts[22])) = rK - kg
	rL = 75670212
	rM = *(*int32)(unsafe.Add(a, _consts[23]))
	kh = rM + kg
	*(*int32)(unsafe.Add(a, _consts[23])) = kh
	rN = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[25])) = base.B2i32(kh < rN)
J:
	E = eU
	N = eV
	O = eW
	F = eX
	P = eY
	Q = eZ
	G = e0
	R = e1
	S = e2
	T = e3
	U = e4
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 82195
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8583516
	fA = 11
	m.StepsLeft = b - 1
	Fn13921(m, fA, 8838205, c+144)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	E = f
	N = c
	O = fA
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
aY:
	m.StepsLeft = b - 1
	Fn13978(m, aS)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	E = f
	N = c
	O = bt
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
av:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+72))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+28)))
	if lZ&32 == 0 {
		goto aY
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	l1 = *(*int32)(unsafe.Add(a, uint32(bu)+144))
	*(*int32)(unsafe.Add(a, uint32(bu)+144)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	*(*int32)(unsafe.Add(a, uint32(bu)+128)) = l2 - 1
	E = f
	N = c
	O = bt
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
aA:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	mm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	mn = Fn14347(m, e, ml, c+187, fT, 0, mm)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	cX = mn
	goto aB
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(bx)+144))
	*(*int32)(unsafe.Add(a, uint32(bx)+144)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	*(*int32)(unsafe.Add(a, uint32(bx)+128)) = mt - 1
	E = f
	N = c
	O = cX
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
C:
	m.StepsLeft = b - 1
	bz = Fn13932(m, base.I64_extend_i32_s(as))
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if bz == 0 {
		goto aZ
	}
	mG = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	mH = m.T0[mG].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(mJ) < uint32(as) {
		goto a0
	}
a1:
	mK = 75669848
	mL = *(*int32)(unsafe.Add(a, _consts[32]))
	cZ = mL + mH
	*(*int32)(unsafe.Add(a, _consts[32])) = cZ
	mM = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(cZ) <= uint32(mM) {
		C = bz
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = cZ
	C = bz
	goto g
aK:
	*(*int32)(unsafe.Add(a, _consts[27])) = as
	goto aL
aZ:
	C = 0
	goto g
a0:
	*(*int32)(unsafe.Add(a, _consts[27])) = as
	goto a1
aM:
	eU = f
	eV = c
	eW = 7
	eX = d
	L = h
	eY = C
	eZ = n
	e0 = s
	e1 = o
	e2 = p
	e3 = q
	e4 = t
	goto H
aN:
	f1 = 0
	if ao == f1 {
		c2 = f1
		goto L
	}
	if c1 == ao {
		c2 = bA + ao - 2
		goto L
	}
	c2 = ao - 1
L:
	v = 2 - bA
	aU = c2
	goto aO
aP:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	c3 = fY + mO + 8
	goto aQ
D:
	eQ = 0
	j9 = j8<<2 + 4
	if j9 == eQ {
		k = eP
		l = eQ
		goto b
	}
	base.MemoryFill(m, c+448, int32(0), j9)
	k = eP
	l = eQ
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = c6
	ng = *(*int32)(unsafe.Add(a, uint32(z)+36))
	gn = ga + 7
	dc = gn & 2147483644
	m.StepsLeft = b - 1
	I = Fn13932(m, base.I64_extend_i32_u(ng+dc*6))
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = I
	if I == 0 {
		goto a3
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = aW
	gp = 2
	ae = I + dc<<(uint(gp)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ae
	gq = ae + dc<<1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	bE = dd << (uint(gp) % 32)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	de = 0
	aX = de
	aY = de
	bF = de
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = aX << 2
	A = *(*int32)(unsafe.Add(a, uint32(bG+(c+448))))
	af = *(*int32)(unsafe.Add(a, uint32(A)+56))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	nj = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	if ni != nk {
		goto a5
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(A)+18)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+26)))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	gt = (gs + nn) << 1
	if gt != 0 {
		goto a6
	}
a7:
	bI = nm + af
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if bJ != 0 {
		goto a8
	}
	dq = bI
	gM = aY
a9:
	gN = I + gM<<2
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(A)+18)))
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	gO = af + nz + nA<<1
	if uint32(dq) < uint32(gO) {
		goto ba
	}
	gR = gN
bb:
	gS = gR - I
	aZ = gS >> 2
	*(*int32)(unsafe.Add(a, uint32(c+352+bG))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aZ
	if base.B2i32(uint32(v) <= uint32(aX))|J != 0 {
		g2 = aZ
		g3 = bF
		goto bc
	}
	a0 = ae + aZ<<1
	gT = *(*int32)(unsafe.Add(a, uint32(c+320+bG)))
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gT)
	gU = bF + gq
	ds = gT & 65535
	if ds != 0 {
		goto bd
	}
be:
	gV = gU + bE
	*(*int32)(unsafe.Add(a, uint32(gS+I))) = gV
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	gW = nE - bE
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gW)
	dt = ds + bF
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if nF == 0 {
		goto bf
	}
	if 3 < uint32(gW&65535) {
		dv = dt
		goto M
	}
	du = dt
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(du+gq))) = uint8(nG)
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	gX = 1
	gY = nH + gX
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gY)
	gZ = du + gX
	if uint32(gY&65535) < 4 {
		du = gZ
		goto bg
	}
	dv = gZ
M:
	g1 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g1
	g2 = g1
	g3 = dv
bc:
	if aX != v {
		aX = aX + 1
		aY = g2
		bF = g3
		goto a4
	}
	nL = *(*int32)(unsafe.Add(a, uint32(z)+40))
	a1 = bE + nL - 12
	g4 = 0
	bQ = g4
	bR = g4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = 2
	g6 = bQ << (uint(g5) % 32)
	g7 = n + g6
	bS = bR << (uint(g5) % 32)
	bT = *(*int32)(unsafe.Add(a, uint32(bS+(c+352))))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(c+448+bS)))
	nM = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	*(*int32)(unsafe.Add(a, uint32(g6+q))) = nM
	if bQ != 0 {
		goto bi
	}
	dw = 0
bj:
	if J == 0 {
		goto bk
	}
	hb = dw
bl:
	hc = c + 320 + bS
	nP = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	hd = a1 - nP
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	if nQ != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c+384+bS))) = bT
	hi = 1
	if base.B2i32(bR == v) == 0 {
		bQ = hb + hi
		bR = bR + hi
		goto bh
	}
	hj = I + gn<<2&-16
	Y = *(*int32)(unsafe.Add(a, uint32(c)+224))
	aa = 0
	dy = bB
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = aa << 2
	aw = bU + (c + 320)
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dz <= a1 {
		goto bp
	}
	hk = 2
	hl = c + 384
	hm = hl + bU
	hn = aa + 1
	ho = hn << (uint(hk) % 32)
	dA = c + 320 + ho
	dB = dz
	dC = dy
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC <= hn {
		goto br
	}
	dD = dC
bs:
	bV = *(*int32)(unsafe.Add(a, uint32(hm)))
	hq = 1
	bW = bV - hq
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(ae+bW<<(uint(hq)%32)))))
	if hr != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	nY = Fn14382(m, c+224, bW)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	hs = nY
bu:
	ht = hs + 2
	dE = dB - ht
	if J != 0 {
		dF = ht
		goto N
	}
	if Y <= bV {
		dF = 0
		goto N
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(ae+bV<<1))))
	if hu != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	n0 = Fn14382(m, c+224, bV)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	hv = n0
bw:
	dF = hv + 2
N:
	*(*int32)(unsafe.Add(a, uint32(hm))) = bW
	n2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = n2 + dF
	if a1 < dE {
		dB = dE
		dC = dD
		goto bq
	}
	bX = bW
	dG = dE
	bY = dD
bx:
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if bX < Y {
		goto by
	}
bz:
	x = aa + 1
bA:
	hG = 1
	a3 = x - hG
	ax = a3
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ax {
		goto bC
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(oh))))
	if x <= 0 {
		goto bD
	}
	hZ = 8
	dO = b3 & hZ
	if dO != 0 {
		goto bE
	}
	h0 = 12
bF:
	ah = 0
	b4 = c + 448
	b5 = c + 416
	dP = c + 352
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ah) <= uint32(v) {
		goto bH
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if bA != 0 {
		goto bI
	}
	h5 = ox
bJ:
	m.StepsLeft = b - 1
	dQ = Fn14253(m, z, c+200, c+316, h5, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = dQ
	if dQ != 0 {
		k = dQ
		l = ah
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+200))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	az = *(*int32)(unsafe.Add(a, uint32(u)+52))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(az)+24)))
	if oz&12 == 0 {
		goto O
	}
	oA = *(*int32)(unsafe.Add(a, uint32(az)+40))
	h6 = oA - b7
	if h6 == 0 {
		goto O
	}
	base.MemoryFill(m, b7+a6, int32(0), h6)
O:
	a7 = b7 + a6
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a7)+7)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(a7)+1)) = h7
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(b3)
	oB = *(*int32)(unsafe.Add(a, uint32(az)+40))
	oC = int32(uint32(oB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a7)+5)) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(az)+40))
	*(*uint8)(unsafe.Add(a, uint32(a7)+6)) = uint8(oD)
	oE = *(*int32)(unsafe.Add(a, uint32(az)+40))
	dR = b7 + h0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = (oE - dR) & 65535
	m.StepsLeft = b - 1
	oF = Fn14244(m, u, b3)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = dR + a6
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(dS)
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(dS)
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(h8)
	*(*int32)(unsafe.Add(a, uint32(b5))) = u
	*(*int32)(unsafe.Add(a, uint32(dP))) = Y
	h9 = *(*int32)(unsafe.Add(a, uint32(az)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = a6 + h9
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = a6 + oH
	oI = h9 - h8
	*(*uint16)(unsafe.Add(a, uint32(u)+26)) = uint16(oI)
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if oJ == dS {
		goto j
	}
	oK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn14262(m, z, oK, 5, oL, c+460)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if ia == 0 {
		goto j
	}
	j2 = ia
bK:
	k = j2
	l = ah + 1
	goto b
E:
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(c8)+24)))
	ga = f7 + mW
	if H == 0 {
		goto a2
	}
	gb = bC + f6
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if gc == 0 {
		goto P
	}
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	if gb != mX {
		goto P
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(H+o))) = da
	gd = *(*int32)(unsafe.Add(a, uint32(da)))
	mY = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	mZ = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, e, da)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(m1)
	*(*int32)(unsafe.Add(a, uint32(H+p))) = mZ
	ge = 16711935
	db = 0
	gl = base.I32_rotr(gd, int32(24))&ge | base.I32_rotr(gd&ge, int32(8))
bL:
	gm = bC - 1
	if db == 0 {
		H = H - 4
		c5 = c5 - 2
		c6 = gl
		bC = gm
		f7 = ga + 4
		goto aR
	}
	eP = db
	j8 = gm
	goto D
P:
	gf = H + o
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	gg = 1
	gh = m4 - gc<<(uint(gg)%32) + c5
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(gh+gg))))
	at = m2 + m3&(m5<<8|m6)
	*(*int32)(unsafe.Add(a, uint32(gf))) = at
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	aV = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H+p))) = aV
	gj = 16711935
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if m9&12 == 0 {
		goto Q
	}
	na = *(*int32)(unsafe.Add(a, uint32(z)+40))
	nb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	gk = at - nb
	if na < gk+aV {
		goto Q
	}
	if aV != 0 {
		goto bM
	}
bN:
	nc = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(gf))) = C + (at - nc)
Q:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn14343(m, e, gb-nd, aV, c+460)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+460))
	db = nf
	gl = base.I32_rotr(gi&gj, int32(8)) | base.I32_rotr(gi, int32(24))&gj
	goto bL
bM:
	base.MemoryCopy(m, gk+C, at, aV)
	goto bN
a3:
	cA = f
	aI = c
	cB = 7
	cC = 0
	cD = d
	cE = h
	cF = C
	cG = n
	cH = s
	cI = o
	cJ = p
	cK = q
	cL = t
	goto F
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 82620
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8583516
	gr = 11
	m.StepsLeft = b - 1
	Fn13921(m, gr, 8838205, c+128)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	k = gr
	l = 0
	goto b
a6:
	base.MemoryFill(m, ae+aY<<1, int32(0), gt)
	goto a7
bf:
	nJ = *(*int32)(unsafe.Add(a, uint32(A)+56))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+8))
	*(*int32)(unsafe.Add(a, uint32(gV))) = nK
	dv = dt
	goto M
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 82644
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8583516
	g0 = 11
	m.StepsLeft = b - 1
	Fn13921(m, g0, 8838205, c+112)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	k = g0
	l = 0
	goto b
a8:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A)+28)))
	if uint32(gs) < uint32(au) {
		goto bO
	}
	if au == 0 {
		di = bI
		goto R
	}
	gu = I + aY<<2
	gv = 0
	if au != 1 {
		goto bP
	}
	bL = bI
	gz = gv
bQ:
	gA = 2
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*int32)(unsafe.Add(a, uint32(gu+gz<<(uint(gA)%32)))) = af + (ns|nt<<8)&bH
	di = bL + gA
R:
	dj = bJ & 3
	dk = aY + au
	if 4 <= uint32(bJ) {
		goto bR
	}
	gH = 0
	dm = dk
bS:
	gI = 2
	dn = I + dm<<(uint(gI)%32)
	do = A + gH<<(uint(gI)%32) + 36
	gJ = dj
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ny
	gK = 4
	gL = gJ - 1
	if gL != 0 {
		dn = dn + gK
		do = do + gK
		gJ = gL
		goto bT
	}
	dp = dm + dj
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dp
	dq = di
	gM = dp
	goto a9
bP:
	av = bI
	bK = gu
	gw = gv
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	df = 8
	*(*int32)(unsafe.Add(a, uint32(bK))) = af + (no|np<<(uint(df)%32))&bH
	gx = 4
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	gy = 2
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(av+gy))))
	*(*int32)(unsafe.Add(a, uint32(bK+gx))) = af + (nq|nr<<(uint(df)%32))&bH
	dg = av + gx
	dh = gw + gy
	if au&65534 != dh {
		av = dg
		bK = bK + df
		gw = dh
		goto bV
	}
	if au&1 == 0 {
		di = dg
		goto R
	}
	bL = dg
	gz = dh
	goto bQ
bR:
	gB = 2
	gC = 0
	bM = gC
	gD = gC
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = bM + (I + dk<<(uint(gB)%32))
	bO = bM + A
	nu = *(*int32)(unsafe.Add(a, uint32(bO+36)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = nu
	gE = 4
	nv = *(*int32)(unsafe.Add(a, uint32(bO+40)))
	*(*int32)(unsafe.Add(a, uint32(bN+gE))) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	*(*int32)(unsafe.Add(a, uint32(bN+8))) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(bO+48)))
	*(*int32)(unsafe.Add(a, uint32(bN+12))) = nx
	dl = gD - gE
	gF = bM + 16
	if bJ<<(uint(gB)%32)&1008 != gF {
		bM = gF
		gD = dl
		goto bW
	}
	gG = dk - dl
	if dj == 0 {
		dp = gG
		goto bU
	}
	gH = 0 - dl
	dm = gG
	goto bS
ba:
	bP = dq
	dr = gN
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(bP+1))))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*int32)(unsafe.Add(a, uint32(dr))) = af + (nB|nC<<8)&bH
	gP = dr + 4
	gQ = bP + 2
	if uint32(gQ) < uint32(gO) {
		bP = gQ
		dr = gP
		goto bX
	}
	gR = gP
	goto bb
bd:
	nD = *(*int32)(unsafe.Add(a, uint32(c+408+bG)))
	base.MemoryCopy(m, gU, nD, ds)
	goto be
bi:
	nN = *(*int32)(unsafe.Add(a, uint32(g7-4)))
	dw = bQ - base.B2i32(bT == nN)
	goto bj
bk:
	g8 = 1
	g9 = dw + g8
	ha = g9 << 2
	nO = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(q+ha))) = nO
	*(*int32)(unsafe.Add(a, uint32(ha+n))) = bT + g8
	hb = g9
	goto bl
bm:
	dx = ag + 36
	he = 0
	hf = hd
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dx)))
	nS = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	m.StepsLeft = b - 1
	nT = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, ag, nR)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	hg = nT + hf + 2
	*(*int32)(unsafe.Add(a, uint32(hc))) = hg
	hh = he + 1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	if uint32(hh) < uint32(nV) {
		dx = dx + 4
		he = hh
		hf = hg
		goto bY
	}
	goto bn
bp:
	nW = *(*int32)(unsafe.Add(a, uint32(c+384+bU)))
	bX = nW
	dG = dz
	bY = dy
	goto bx
br:
	if !(4 <= uint32(aa)) {
		*(*int32)(unsafe.Add(a, uint32(hl+ho))) = Y
		*(*int32)(unsafe.Add(a, uint32(dA))) = 0
		dD = aa + hk
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 82747
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8583516
	hp = 11
	m.StepsLeft = b - 1
	Fn13921(m, hp, 8838205, c+96)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	k = hp
	l = 0
	goto b
bt:
	hs = hr
	goto bu
bv:
	hv = hu
	goto bw
bZ:
	if aa != 0 {
		goto b0
	}
	hD = 0
b1:
	if bZ <= hD {
		goto b2
	}
	hF = aa + 1
	if hF < bY {
		aa = hF
		dy = bY
		goto bo
	}
	x = bY
	goto bA
by:
	hw = c + 384 + bU
	bZ = bX
	hx = dG
	b0 = hj + bX<<1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if hy != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	n3 = Fn14382(m, c+224, bZ)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	hz = n3
b5:
	hA = hz + 2
	dH = hA + hx
	if a1 < dH {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	a2 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(hw))) = a2
	if J != 0 {
		dI = hA
		goto S
	}
	if Y <= a2 {
		dI = 0
		goto S
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(b0+2))))
	if hB != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	n5 = Fn14382(m, c+224, a2)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	hC = n5
b7:
	dI = hC + 2
S:
	n7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = n7 - dI
	if a2 != Y {
		bZ = a2
		hx = dH
		b0 = b0 + 2
		goto b3
	}
	goto bz
b4:
	hz = hy
	goto b5
b6:
	hC = hB
	goto b7
b0:
	n8 = *(*int32)(unsafe.Add(a, uint32(hw-4)))
	hD = n8
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 82780
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8583516
	hE = 11
	m.StepsLeft = b - 1
	Fn13921(m, hE, 8838205, c+80)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	k = hE
	l = 0
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 82824
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8583516
	j7 = 11
	m.StepsLeft = b - 1
	Fn13921(m, j7, 8838205, c+16)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	k = j7
	l = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(hO))) = j4
	*(*int32)(unsafe.Add(a, uint32(hK))) = j5
	if ax != 1 {
		goto b9
	}
	j6 = 0
ca:
	if j6 < j3 {
		ax = hM
		goto bB
	}
	goto b8
U:
	j3 = dL
	j4 = b2
	j5 = b1
	goto T
bC:
	hH = 2
	hI = ax << (uint(hH) % 32)
	hJ = c + 320
	hK = hI + hJ
	oa = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = 1
	hM = ax - hL
	hN = hM << (uint(hH) % 32)
	hO = hJ + hN
	ob = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = c + 384 + hN
	dJ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = dJ - J
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(ae+hQ<<(uint(hL)%32)))))
	if oc == 0 {
		goto cb
	}
cc:
	if ax != a3 {
		goto cd
	}
	hR = 0
ce:
	dK = hj + dJ<<1
	b1 = oa
	dL = dJ
	b2 = ob
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = dL - 1
	hS = dK - 2
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(hS))))
	if hT == 0 {
		goto cg
	}
	dM = hT
ch:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(dK+(0-J<<(uint(hG)%32))))))
	if b1 == 0 {
		goto ci
	}
	if bA != 0 {
		goto U
	}
	hV = hU + b1 + 2
	if b2+hR-dM < hV {
		goto U
	}
	dN = hV
cj:
	*(*int32)(unsafe.Add(a, uint32(hP))) = a4
	hW = b2 - dM - 2
	hX = 1
	if hX < a4+hX {
		dK = hS
		b1 = dN
		dL = a4
		b2 = hW
		goto cf
	}
	j3 = a4
	j4 = hW
	j5 = dN
	goto T
cb:
	m.StepsLeft = b - 1
	od = Fn14382(m, c+224, hQ)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	goto cc
cd:
	hR = -2
	goto ce
cg:
	m.StepsLeft = b - 1
	of = Fn14382(m, c+224, a4)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	dM = of
	goto ch
ci:
	dN = hU + 2
	goto cj
k:
	iB = c + 416
	iC = *(*int32)(unsafe.Add(a, uint32(iB+cf<<2)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	iE = 16711935
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_rotr(iD&iE, int32(8)) | base.I32_rotr(iD, int32(24))&iE
	if d6|base.B2i32(j == bB) == 0 {
		goto ck
	}
cl:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	d7 = 0
	if base.B2i32(pl == d7)|base.B2i32(Y <= d7) == d7 {
		goto cm
	}
	iT = Y
cn:
	if d5 == 0 {
		goto V
	}
	iU = 0
	pE = *(*int32)(unsafe.Add(a, uint32(c)+236))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+232))
	eh = iU
	cm = iU
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = eh + C
	iW = 2
	iX = cm << (uint(iW) % 32)
	aA = *(*int32)(unsafe.Add(a, uint32(iX+(c+384))))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(pE+aA<<1))))
	iZ = iY + bE
	ei = *(*int32)(unsafe.Add(a, uint32(iV+aA<<(uint(iW)%32))))
	bb = *(*int32)(unsafe.Add(a, uint32(c+416+iX)))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if pF == 0 {
		goto cp
	}
	if J != 0 {
		goto cq
	}
	jd = 4
	er = ei - jd
	if iY != jd {
		cq = aj
		aC = er
		cr = aA
		aD = iZ
		goto l
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	p5 = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, e, er)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	cq = aj
	aC = er
	cr = aA
	aD = p5
l:
	et = n
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(et)))
	je = et + 4
	if p7 <= cr {
		et = je
		goto cr
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je-28)))
	if base.B2i32(uint32(aC) < uint32(jf))&base.B2i32(uint32(jf) < uint32(aC+aD)) == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 83063
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8583516
	ji = 11
	m.StepsLeft = b - 1
	Fn13921(m, ji, 8838205, c+32)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	k = ji
	l = j
	goto b
bD:
	hY = 0
	j = hY
	d5 = hY
	d6 = b3 & 8
	cf = -1
	goto k
bE:
	h0 = hZ
	goto bF
ct:
	ic = x & 3
	id = 0
	if 4 <= uint32(x) {
		goto cu
	}
	ii = id
cv:
	ij = ii << 2
	dW = ij + (c + 416)
	dX = c + 288 + ij
	ik = ic
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dW)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+4))
	*(*int32)(unsafe.Add(a, uint32(dX))) = oW
	il = 4
	im = ik - 1
	if im != 0 {
		dW = dW + il
		dX = dX + il
		ik = im
		goto cw
	}
cx:
	in = 1
	if x == in {
		goto cy
	}
	K = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 1
	a8 = K + io
	if (a3-K)&io != 0 {
		goto cA
	}
	dY = a8
	dZ = K
cB:
	if K != x-2 {
		goto cC
	}
	d3 = dZ
cD:
	if K != d3 {
		goto cE
	}
cF:
	if a8 != a3 {
		K = a8
		goto cz
	}
	j = x
	d5 = 1
	d6 = dO
	cf = a3
	goto k
j:
	dT = 4
	ib = ah + 1
	if x != ib {
		ah = ib
		b4 = b4 + dT
		b5 = b5 + dT
		dP = dP + dT
		goto bG
	}
	goto ct
cG:
	if ab != 0 {
		j2 = ab
		goto bK
	}
	goto j
bH:
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = h1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = b6
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+28)))
	if oi&4 == h1 {
		goto W
	}
	oj = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	ok = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if uint32(oj) < uint32(ok) {
		goto W
	}
	ol = *(*int32)(unsafe.Add(a, uint32(a5)+104))
	if ol == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	om = Fn14013(m, ay)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	ab = om
h:
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = ab
	ou = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+32))
	if ah == ao-aU {
		goto cI
	}
	h3 = 1
cJ:
	if base.B2i32(ov == h3)|ab != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 82857
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8583516
	h4 = 11
	m.StepsLeft = b - 1
	Fn13921(m, h4, 8838205, c - -64)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	k = h4
	l = ah + 1
	goto b
W:
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if h2 != 0 {
		ab = h2
		goto h
	}
	oo = *(*int32)(unsafe.Add(a, uint32(a5)+156))
	op = *(*int32)(unsafe.Add(a, uint32(a5)+168))
	if uint32(op) < uint32(oo) {
		goto cK
	}
	m.StepsLeft = b - 1
	os = Fn14015(m, ay)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ab = os
	goto h
cH:
	ab = 0
	goto h
cK:
	m.StepsLeft = b - 1
	oq = Fn14014(m, ay)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	ab = oq
	goto h
cI:
	h3 = 2
	goto cJ
bI:
	h5 = 1
	goto bJ
cu:
	b8 = 0
	ie = id
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = c + 288 + b8
	ca = c + 416 + b8
	oN = *(*int32)(unsafe.Add(a, uint32(ca)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+4))
	*(*int32)(unsafe.Add(a, uint32(b9))) = oO
	dU = 4
	oP = *(*int32)(unsafe.Add(a, uint32(ca+dU)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+dU))) = oQ
	ig = 8
	oR = *(*int32)(unsafe.Add(a, uint32(ca+ig)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+ig))) = oS
	ih = 12
	oT = *(*int32)(unsafe.Add(a, uint32(ca+ih)))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+ih))) = oU
	dV = ie + dU
	if x&2147483644 != dV {
		b8 = b8 + 16
		ie = dV
		goto cL
	}
	if ic == 0 {
		goto cx
	}
	ii = dV
	goto cv
cy:
	j = in
	d5 = 0
	d6 = dO
	cf = 0
	goto k
cA:
	ip = c + 416
	iq = 2
	oX = *(*int32)(unsafe.Add(a, uint32(ip+a8<<(uint(iq)%32))))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(K<<(uint(iq)%32)+ip)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	if uint32(oY) < uint32(o0) {
		goto cM
	}
	ir = K
cN:
	dY = K + 2
	dZ = ir
	goto cB
cM:
	ir = a8
	goto cN
cC:
	cb = dY
	cc = c + 416 + dY<<2
	d0 = dZ
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+4))
	is = c + 416
	o3 = *(*int32)(unsafe.Add(a, uint32(is+d0<<2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+4))
	if uint32(o2) < uint32(o4) {
		goto cP
	}
	d1 = d0
cQ:
	o5 = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(d1<<2+is)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+4))
	if uint32(o6) < uint32(o8) {
		goto cR
	}
	d2 = d1
cS:
	it = cb + 2
	if it != x {
		cb = it
		cc = cc + 8
		d0 = d2
		goto cO
	}
	d3 = d2
	goto cD
cP:
	d1 = cb
	goto cQ
cR:
	d2 = cb + 1
	goto cS
cE:
	iu = c + 416
	iv = 2
	cd = *(*int32)(unsafe.Add(a, uint32(iu+K<<(uint(iv)%32))))
	d4 = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(d4)+28)))
	ce = *(*int32)(unsafe.Add(a, uint32(d3<<(uint(iv)%32)+iu)))
	pa = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(pa)+28)))
	*(*uint16)(unsafe.Add(a, uint32(d4)+28)) = uint16(iw)
	ix = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	pb = *(*int32)(unsafe.Add(a, _consts[34]))
	pc = *(*int32)(unsafe.Add(a, uint32(z)+36))
	pd = base.I32_div_u_s(pb, pc)
	m.StepsLeft = b - 1
	Fn14260(m, d4, pd+1)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	*(*uint16)(unsafe.Add(a, uint32(iz)+28)) = uint16(o9)
	m.StepsLeft = b - 1
	Fn14260(m, iz, iy)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	*(*uint16)(unsafe.Add(a, uint32(iA)+28)) = uint16(iw)
	m.StepsLeft = b - 1
	Fn14260(m, iA, ix)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = iy
	goto cF
ck:
	ph = *(*int32)(unsafe.Add(a, uint32(iC)+56))
	if bB < j {
		goto cT
	}
	iF = c + 448
cU:
	pi = *(*int32)(unsafe.Add(a, uint32(v<<2+iF)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+56))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	*(*int32)(unsafe.Add(a, uint32(ph)+8)) = pk
	goto cl
cT:
	iF = iB
	goto cU
cm:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+416))
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+24)))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+12)))
	ch = 0
	iG = cg
	Z = ch
	ci = ch
	iH = cg
	cj = ch
	d8 = pm + pn
	d9 = Y
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if Z == d8 {
		goto cW
	}
	ck = ci
	a9 = iH
	iL = d8
cX:
	cl = *(*int32)(unsafe.Add(a, uint32(po+Z<<2)))
	pr = *(*int32)(unsafe.Add(a, uint32(c+384+cj<<2)))
	if pr == Z {
		goto cY
	}
	ai = iG
	ee = cj
cZ:
	if j <= ck {
		goto m
	}
	ps = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(c+288+ck<<2)))
	if ps != pt {
		goto m
	}
	pu = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if uint32(cl) < uint32(pu) {
		goto m
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a9)+60))
	if uint32(cl) < uint32(pv) {
		ef = ai
		eg = ee
		ba = d9
		goto X
	}
m:
	if dd == 0 {
		goto c0
	}
c1:
	py = *(*int32)(unsafe.Add(a, uint32(c)+236))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(py+Z<<1))))
	if iP != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	pz = Fn14382(m, c+224, Z)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	iQ = pz
c3:
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+16)))
	if uint32(pB) < uint32(iQ) {
		goto c4
	}
c5:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if iR != 0 {
		k = iR
		l = j
		goto b
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+224))
	ef = ai
	eg = ee
	ba = pD
X:
	iS = Z + 1
	if iS < ba {
		iG = ef
		Z = iS
		ci = ck
		iH = a9
		cj = eg
		d8 = iL
		d9 = ba
		goto cV
	}
	iT = ba
	goto cn
cW:
	ea = ci<<2 + 4
	iI = ci
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = iI + 1
	if eb < j {
		goto c7
	}
	iJ = c + 448
c8:
	ec = *(*int32)(unsafe.Add(a, uint32(iJ+ea)))
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(ec)+24)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+12)))
	iK = Z + base.B2i32(J == ch) + pp + pq
	if Z == iK {
		ea = ea + 4
		iI = eb
		goto c6
	}
	ck = eb
	a9 = ec
	iL = iK
	goto cX
c7:
	iJ = c + 416
	goto c8
cY:
	ed = cj + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c+416+ed<<2)))
	if J == 0 {
		ef = iM
		eg = ed
		ba = d9
		goto X
	}
	ai = iM
	ee = ed
	goto cZ
c0:
	iN = *(*int32)(unsafe.Add(a, uint32(cl)))
	iO = 16711935
	pw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn14262(m, z, base.I32_rotr(iN&iO, int32(8))|base.I32_rotr(iN, int32(24))&iO, 5, pw, c+460)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto c1
c2:
	iQ = iP
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn14264(m, ai, a9, cl, c+460)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto c5
V:
	jj = 1 - j
	if jj < j {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = 0
	if cV != 1 {
		goto n
	}
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if q1 != 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+416))
	q2 = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if q2 < q3 {
		goto n
	}
	m.StepsLeft = b - 1
	q4 = Fn14345(m, aG, -1)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = q4
	m.StepsLeft = b - 1
	Fn14380(m, aG, e, c+460)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if jR != 0 {
		aH = jR
		goto i
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	q8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = b - 1
	q9 = Fn14349(m, q7, aG, q8)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	aH = q9
i:
	if v < j {
		k = aH
		l = j
		goto b
	}
	if v < x {
		goto db
	}
	jX = v
dc:
	eL = c + 448 + j<<2
	eM = aH
	jY = jX + 1
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eM == 0 {
		goto de
	}
	eO = eM
df:
	jZ = jY - 1
	if j != jZ {
		eL = eL + 4
		eM = eO
		jY = jZ
		goto dd
	}
	k = eO
	l = j
	goto b
cp:
	pG = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	pH = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(pG)+8)) = pH
	cq = aj
	aC = ei
	cr = aA
	aD = iZ
	goto l
o:
	cq = 0
	aC = aj
	cr = i0
	aD = es
	goto l
cq:
	i0 = aA - 1
	pI = *(*int32)(unsafe.Add(a, uint32(iV+i0<<2)))
	pJ = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	m.StepsLeft = b - 1
	m.T0[pJ].(func(*base.Module, int32, int32, int32))(m, bb, pI, c+200)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	D = aj + 4
	B = *(*int64)(unsafe.Add(a, uint32(c)+200))
	if uint64(B) <= 127 {
		goto dg
	}
	if uint64(B) <= 16383 {
		goto dh
	}
	if uint64(B) <= 72057594037927935 {
		goto di
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(B)
	eq = base.I32_wrap_i64(B)
	ac = 128
	pW = int32(uint32(eq)>>8) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(pW)
	pX = int32(uint32(eq)>>15) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(pX)
	pY = int32(uint32(eq)>>22) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(pY)
	pZ = base.I32_wrap_i64(int64(uint64(B)>>29)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(pZ)
	p0 = base.I32_wrap_i64(int64(uint64(B)>>36)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(p0)
	p1 = base.I32_wrap_i64(int64(uint64(B)>>43)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(p1)
	p2 = base.I32_wrap_i64(int64(uint64(B)>>50)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(p2)
	p3 = base.I32_wrap_i64(int64(uint64(B)>>57)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(p3)
	jc = 9
dj:
	es = jc + 4
	goto o
dg:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(B)
	es = 5
	goto o
dh:
	i1 = base.I32_wrap_i64(B)
	pL = i1 & 127
	*(*uint8)(unsafe.Add(a, uint32(aj)+5)) = uint8(pL)
	pM = int32(uint32(i1)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(pM)
	es = 6
	goto o
di:
	pN = m.G0
	bc = pN - 16
	fa = B
	bd = 1
	ej = bc + 3
	cn = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = base.I32_wrap_i64(fa) | 128
	*(*uint8)(unsafe.Add(a, uint32(cn+(bc+6)))) = uint8(pO)
	ek = 1
	el = cn + ek
	kr = int64(uint64(fa) >> 7)
	if kr != 0 {
		fa = kr
		bd = bd + ek
		ej = ej + ek
		cn = el
		goto dk
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+6)))
	pQ = pP & 127
	*(*uint8)(unsafe.Add(a, uint32(bc)+6)) = uint8(pQ)
	i2 = bd & 3
	i3 = 0
	if 4 <= uint32(bd) {
		goto dl
	}
	i8 = cn
	i9 = i3
dm:
	en = D + i9
	eo = bc + 6 + i8
	ja = i2
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(pV)
	ep = 1
	jb = ja - ep
	if jb != 0 {
		en = en + ep
		eo = eo - ep
		ja = jb
		goto dn
	}
do:
	jc = el
	goto dj
dl:
	aB = ej
	em = i3
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = D + em
	i4 = 3
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i4))))
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(pR)
	i5 = 1
	i6 = 2
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i6))))
	*(*uint8)(unsafe.Add(a, uint32(co+i5))) = uint8(pS)
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i5))))
	*(*uint8)(unsafe.Add(a, uint32(co+i6))) = uint8(pT)
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(co+i4))) = uint8(pU)
	i7 = 4
	cp = em + i7
	if bd&-4 != cp {
		aB = aB - i7
		em = cp
		goto dp
	}
	if i2 == 0 {
		goto do
	}
	i8 = cp ^ -1 + el
	i9 = cp
	goto dm
cs:
	p8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	jg = Fn14347(m, e, cm+aU, aC, aD, cq, p8)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if jg != 0 {
		k = jg
		l = j
		goto b
	}
	jh = cm + 1
	if jh == cf {
		goto V
	}
	eh = eh + aD
	cm = jh
	goto co
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8583516
	j1 = 11
	m.StepsLeft = b - 1
	Fn13921(m, j1, 8838205, c+48)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	k = j1
	l = j
	goto b
c9:
	jk = base.B2i32(J == 0)
	jl = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+228))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+236))
	qb = *(*int32)(unsafe.Add(a, uint32(c)+384))
	aF = jj
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = aF >> 31
	be = aF ^ jm - jm
	jn = be + (c + 308)
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	if qc != 0 {
		goto Z
	}
	if aF < 0 {
		goto dr
	}
	if aF != 0 {
		goto aa
	}
	jp = 0
	w = qb
	y = jp
	ad = jp
ds:
	ju = be << 2
	i = *(*int32)(unsafe.Add(a, uint32(ju+(c+416))))
	qi = *(*int32)(unsafe.Add(a, uint32(i)+64))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+56))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	if y <= ad {
		ct = cs
		goto ab
	}
	m.StepsLeft = b - 1
	ew = Fn14383(m, i, ad, y-ad, c+224)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if cs < ew {
		goto dt
	}
	ex = cs - ew
	jv = ex << 1
	if jv == 0 {
		ct = ex
		goto ab
	}
	jw = *(*int32)(unsafe.Add(a, uint32(i)+64))
	base.MemoryCopy(m, jw, jw+ew<<1, jv)
	ct = ex
ab:
	jx = cs + ad + qk
	ey = w + y
	if ey < jx {
		goto du
	}
	cu = ct
dv:
	bf = qj + ev
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+5)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+6)))
	ez = 1
	eA = ev + (qo<<8|qp-ez)&65535 + ez
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eA
	cv = qi + w<<(uint(ez)%32)
	if uint32(eA) < uint32(cv) {
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(qq) < uint32(eA) {
		goto f
	}
	if y < ad {
		goto dw
	}
	eC = cu
dx:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if jA != 0 {
		goto dy
	}
	cy = eC
dz:
	qB = *(*int32)(unsafe.Add(a, uint32(i)+64))
	m.StepsLeft = b - 1
	qC = Fn14384(m, i, cv, c+200, qB+cy<<1, cy+y, w-cy, c+224)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if qC != 0 {
		goto f
	}
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(qE)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(w)
	eH = 8
	qF = int32(uint32(w) >> (uint(eH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bf)+3)) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+4)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jG = qH - ev
	qI = jG<<(uint(eH)%32) | int32(uint32(jG&65280)>>(uint(eH)%32))
	*(*uint16)(unsafe.Add(a, uint32(bf)+5)) = uint16(qI)
dA:
	qZ = 1
	*(*uint8)(unsafe.Add(a, uint32(jn))) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c+320+ju)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a1 - q0
Z:
	jQ = aF + 1
	if jQ != j {
		aF = jQ
		goto dq
	}
	goto da
aa:
	jq = be << 2
	jr = jq + (c + 384)
	qf = *(*int32)(unsafe.Add(a, uint32(jr)))
	qg = *(*int32)(unsafe.Add(a, uint32(jr-4)))
	js = qg + jk
	if uint32(be) <= uint32(v) {
		goto dB
	}
	jt = iT
dC:
	w = qf - js
	y = js
	ad = jt
	goto ds
dr:
	jo = be<<2 - 4
	qd = *(*int32)(unsafe.Add(a, uint32(jo+(c+352))))
	qe = *(*int32)(unsafe.Add(a, uint32(c+384+jo)))
	if qd < qe {
		goto Z
	}
	goto aa
dB:
	qh = *(*int32)(unsafe.Add(a, uint32(c+jq+348)))
	jt = qh + jk
	goto dC
dt:
	j0 = 82077
	goto Y
du:
	m.StepsLeft = b - 1
	qm = Fn14383(m, i, ey, jx-ey, c+224)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	cu = ct - qm
	goto dv
f:
	if w <= 0 {
		goto dD
	}
	if w&1 != 0 {
		goto dE
	}
	jJ = w
	eI = y
dF:
	if w != 1 {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	jP = Fn14381(m, c+224, y, w, i)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if jP != 0 {
		k = jP
		l = j
		goto b
	}
	goto dA
dw:
	jy = ad - y
	if w < jy {
		goto dI
	}
	cw = jy
dJ:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+64))
	jz = cu << 1
	if jz != 0 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	qr = Fn14384(m, i, cv, c+200, eB, y, cw, c+224)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if qr != 0 {
		goto f
	}
	eC = cu + cw
	goto dx
dI:
	cw = w
	goto dJ
dK:
	base.MemoryCopy(m, eB+cw<<1, eB, jz)
	goto dL
dy:
	bg = eC
	eD = i + 28
	jB = 0
	jC = jA
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	cx = ad + qt
	bh = cx - y
	jD = 0
	if base.B2i32(bh < jD)|base.B2i32(w <= bh) == jD {
		goto dN
	}
	eF = bg
	eG = jC
dO:
	jF = jB + 1
	if uint32(jF) < uint32(eG) {
		bg = eF
		eD = eD + 2
		jB = jF
		jC = eG
		goto dM
	}
	cy = eF
	goto dz
dN:
	qu = *(*int32)(unsafe.Add(a, uint32(i)+64))
	eE = qu + bh<<1
	if bg <= bh {
		goto ac
	}
	jE = (bg - bh) << 1
	if jE == 0 {
		goto ac
	}
	base.MemoryCopy(m, eE+2, eE, jE)
ac:
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(eu+cx<<1))))
	if qv == 0 {
		goto dP
	}
dQ:
	m.StepsLeft = b - 1
	qy = Fn14384(m, i, cv, c+200, eE, cx, 1, c+224)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if qy != 0 {
		goto f
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	eF = bg + 1
	eG = qA
	goto dO
dP:
	m.StepsLeft = b - 1
	qw = Fn14382(m, c+224, cx)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	goto dQ
dD:
	j0 = 82155
	goto Y
dE:
	jH = eu + y<<1
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(jH))))
	if qJ == 0 {
		goto dR
	}
dS:
	jI = 1
	jJ = w - jI
	eI = y + jI
	goto dF
dR:
	qK = *(*int32)(unsafe.Add(a, uint32(jl+y<<2)))
	qL = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qM = m.T0[qL].(func(*base.Module, int32, int32) int32)(m, aE, qK)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jH))) = uint16(qM)
	goto dS
dG:
	jK = 2
	bi = eu + eI<<1
	cz = jl + eI<<(uint(jK)%32)
	jL = jJ + jK
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if qO == 0 {
		goto dU
	}
dV:
	jM = bi + 2
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(jM))))
	if qT == 0 {
		goto dW
	}
dX:
	jN = 2
	jO = jL - jN
	if jN < jO {
		bi = bi + 4
		cz = cz + 8
		jL = jO
		goto dT
	}
	goto dH
dU:
	qP = *(*int32)(unsafe.Add(a, uint32(cz)))
	qQ = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qR = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, aE, qP)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(qR)
	goto dV
dW:
	qU = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	qV = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qW = m.T0[qV].(func(*base.Module, int32, int32) int32)(m, aE, qU)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jM))) = uint16(qW)
	goto dX
n:
	eJ = 0
	if x <= eJ {
		aH = eJ
		goto i
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if base.B2i32(rb == 0)|dd != 0 {
		aH = eJ
		goto i
	}
	eK = c + 416
	jS = j
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eK)))
	rc = *(*int32)(unsafe.Add(a, uint32(jT)+56))
	jU = *(*int32)(unsafe.Add(a, uint32(rc)+8))
	jV = 16711935
	rd = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	m.StepsLeft = b - 1
	Fn14262(m, z, base.I32_rotr(jU&jV, int32(8))|base.I32_rotr(jU, int32(24))&jV, 5, rd, c+460)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	jW = jS - 1
	if jW != 0 {
		eK = eK + 4
		jS = jW
		goto dY
	}
	rf = *(*int32)(unsafe.Add(a, uint32(c)+460))
	aH = rf
	goto i
db:
	jX = x
	goto dc
de:
	eN = *(*int32)(unsafe.Add(a, uint32(eL)))
	rg = *(*int32)(unsafe.Add(a, uint32(eN)+52))
	rh = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	m.StepsLeft = b - 1
	ri = Fn14349(m, rg, eN, rh)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	eO = ri
	goto df
b9:
	rl = *(*int32)(unsafe.Add(a, uint32(c+hI+376)))
	j6 = rl
	goto ca
aS:
	ro = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	rp = m.T0[ro].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = 75669840
	rs = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = rs - rp
	rt = 75669876
	ru = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = ru - 1
	goto aT
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	ry = *(*int32)(unsafe.Add(a, uint32(cM)+144))
	*(*int32)(unsafe.Add(a, uint32(cM)+144)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	*(*int32)(unsafe.Add(a, uint32(cM)+128)) = rz - 1
	goto G
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	rC = *(*int32)(unsafe.Add(a, uint32(cN)+144))
	*(*int32)(unsafe.Add(a, uint32(cN)+144)) = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = rC
	rD = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	*(*int32)(unsafe.Add(a, uint32(cN)+128)) = rD - 1
	goto I
K:
	rO = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	rP = m.T0[rO].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	rR = 75669848
	rS = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = rS - rP
	rT = *(*int32)(unsafe.Add(a, _consts[29]))
	if rT != 0 {
		goto dZ
	}
d0:
	r1 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[r1].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto J
dZ:
	rU = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	rV = m.T0[rU].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = 75669840
	rY = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = rY - rV
	rZ = 75669876
	r0 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = r0 - 1
	goto d0
aD:
	cO = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	r5 = *(*int32)(unsafe.Add(a, uint32(cO)+144))
	*(*int32)(unsafe.Add(a, uint32(cO)+144)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	*(*int32)(unsafe.Add(a, uint32(cO)+128)) = r6 - 1
	goto aE
r:
	sj = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	sk = m.T0[sj].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	sm = 75669848
	sn = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = sn - sk
	so = *(*int32)(unsafe.Add(a, _consts[29]))
	if so != 0 {
		goto d1
	}
d2:
	sw = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[sw].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	goto q
d1:
	sp = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	sq = m.T0[sp].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	ss = 75669840
	st = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = st - sq
	su = 75669876
	sv = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = sv - 1
	goto d2
}
func Fn14499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, mq, s, J, mr, ms, mt, mu, mv, mw, mx, my, gz, o, Q, mz int32
	var mA, mB, gA, gB, gC, dY, gD, mC, gE, gF, mD, d, mE, cb, gG, mF int32
	var mG, gH, mH, mI, mJ, mK, mL, gI, gJ, cc, mM, dZ, d0, d1, gK, mN int32
	var mO, gL, gM, gN, mP, mQ, mR, gO, gP, gQ, d2, gR, mS, U, gS, mT int32
	var mU, gT, mV, mW, mX, mY, mZ, m0, m1, m2, gU, m3, m4, gV, m5, m6 int32
	var aj, bp, m7, m8, m9, na, nb, gW, nc, nd, ne, gX, nf, ao, ng, nh int32
	var ni, gY, ak, gZ, d3, nj, nk, nl, nm, nn, g0, d4, no, np, nq, nr int32
	var g1, cd, ce, ns, nt, nu, nv, nw, nx, ny, nz, g2, nA, nB, nC, Y int32
	var d5, nD, nE, nF, g3, g4, g5, d6, g6, nG, g7, g8, nH, l, nI, nJ int32
	var nK, nL, nM, g9, ha, nN, hb, nO, nP, nQ, d7, nR, hc, nS, hd, d8 int32
	var d9, nT, cf, nU, he, ea, hf, hg, hh, hi, bq, nV, ap, hj, hk, nW int32
	var hl, hm, nX, aq, nY, aJ, eb, nZ, hn, ec, n0, n1, br, ed, n2, ee int32
	var n3, n4, bs, n5, n6, ho, n7, n8, hp, ef, hq, hr, n9, hs, eg, ht int32
	var eh, hu, hv, oa, hw, cg, hx, ei, ej, ek, hy, ob, oc, hz, hA, hB int32
	var el, od, oe, of, bt, em, og, en, oh, oi, al, eo, oj, ep, ok, hC int32
	var hD, hE, hF, eq, hG, hH, er, es, et, ch, hI, eu, ev, hJ, ol, hK int32
	var bu, hL, hM, om, ew, ci, on, oo, hN, op, oq, or, os, hO, ot, ou int32
	var hP, hQ, ov, ow, hR, ox, ae, bv, cj, aK, hS, oy, ck, hT, hU, hV int32
	var oz, hW, oA, hX, oB, oC, oD, oE, hY, oF, oG, hZ, ex, h0, cl, ey int32
	var h1, oH, oI, oJ, aL, oK, oL, cm, ez, h2, h3, h4, eA, h5, h6, eB int32
	var h7, oM, oN, h8, h9, ia, ib, ic, id, ie, cn, oO, oP, eC, eD, eE int32
	var ig, oQ, oR, ih, ii, eF, oS, oT, ij, ik, oU, oV, il, oW, eG, im int32
	var in, oX, io, ip, oY, oZ, eH, o0, o1, o2, iq, ir, eI, o3, o4, o5 int32
	var o6, o7, is, o8, it, o9, eJ, iu, iv, pa, bw, g, pb, pc, I, pd int32
	var pe, iw, pf, ix, iy, pg, ar, K, ph, pi, iz, pj, iA, iB, pk, aa int32
	var pl, iC, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, iD, co, px int32
	var py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, iE, pM int32
	var pN, pO, pP, pQ, pR, pS, eK, pT, pU, pV, iF, pW, pX, pY, pZ, p0 int32
	var p1, iG, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, iH, qc, qd, qe int32
	var eL, iI, aM, iJ, iK, cp, qf, qg, iL, aN, qh, qi, qj, qk, ql, qm int32
	var qn, qo, iM, qp, qq, iN, qr, qs, eM, qt, bx, iO, cq, eN, iP, iQ int32
	var qu, qv, qw, qx, iR, eO, qy, qz, qA, qB, eP, qC, qD, iS, qE, qF int32
	var iT, qG, qH, qI, qJ, qK, qL, qM, iU, qN, qO, qP, qQ, iV, qR, qS int32
	var qT, qU, iW, eQ, qV, eR, qW, qX, qY, iX, qZ, q0, q1, q2, q3, q4 int32
	var iY, q5, q6, cr, cs, ct, cu, eS, cv, eT, eU, eV, cw, cx, cy, cz int32
	var eW, eX, cA, eY, eZ, e0, e1, c, G, t, r, e2, x, e3, k, u int32
	var e, v, iZ, i0, y, cB, cC, cD, i1, q7, i2, i3, aO, i4, i5, q8 int32
	var aP, i6, e4, q9, i7, e5, e6, as, ra, cE, cF, cG, cH, cI, cJ, cK int32
	var i8, i9, ja, at, jb, jc, jd, af, cL, je, e7, jf, jg, rb, jh, ji int32
	var cM, rc, jj, jk, jl, jm, rd, re, e8, e9, fa, jn, rf, rg, jo, jp int32
	var jq, jr, cN, js, rh, ri, fb, fc, fd, jt, rj, rk, ju, jv, au, cO int32
	var fe, jw, rl, rm, cP, ff, jx, rn, ro, cQ, fg, jy, rp, rq, jz, rr int32
	var rs, rt, jA, ru, rv, jB, rw, jC, rx, ry, jD, fh, fi, fj, jE, rz int32
	var rA, cR, cS, R, by, cT, rB, rC, rD, fk, rE, bz, rF, rG, cU, rH int32
	var rI, jF, jG, rJ, rK, jH, cV, fl, jI, rL, rM, rN, jJ, rO, rP, rQ int32
	var rR, rS, rT, rU, rV, rW, rX, jK, rY, rZ, am, av, aw, ax, ag, jL int32
	var r0, r1, r2, r3, r4, cW, jM, r5, jN, jO, r6, cX, r7, jP, cY, r8 int32
	var r9, fm, sa, bA, jQ, sb, jR, sc, sd, jS, fn, se, jT, jU, cZ, ay int32
	var fo, sf, jV, jW, jX, jY, jZ, sg, j0, j1, j2, j3, j4, sh, bB, bC int32
	var si, sj, sk, j5, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw int32
	var j6, fp, sx, fq, sy, sz, sA, sB, j7, j8, j9, ka, kb, kc, kd, bD int32
	var bE, bF, bG, bH, ab, bI, ke, sC, kf, c0, az, sD, kg, fr, kh, sE int32
	var ki, kj, kk, sF, kl, c1, c2, aQ, km, c3, kn, aR, ko, sG, c4, c5 int32
	var sH, sI, sJ, fs, ft, kp, kq, kr, fu, ks, sK, kt, ku, kv, sL, sM int32
	var c6, c7, c8, kw, sN, c9, aS, sO, sP, sQ, sR, sS, fv, sT, sU, aT int32
	var kx, aA, sV, bJ, sW, fw, ky, kz, kA, da, kB, kC, kD, kE, sX, kF int32
	var sY, kG, sZ, kH, s0, db, kI, fx, kJ, kK, kL, kM, s1, s2, s3, kN int32
	var fy, fz, kO, aU, s4, s5, s6, s7, fA, dc, s8, dd, kP, kQ, de, s9 int32
	var kR, kS, kT, kU, ta, df, kV, tb, ah, ac, aV, aW, aX, aB, V, aY int32
	var aZ, a0, a1, a2, aC, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, aD, aE, tc, kW, td, i, fB, Z, dg, kX, fC, kY, te int32
	var tf, tg, th, ti, dh, di, kZ, tj, tk, k0, tl, tm, k1, tn, to, k2 int32
	var k3, L, tp, k4, tq, k5, k6, tr, ts, tt, ai, bK, tu, tv, tw, k7 int32
	var tx, fD, ty, fE, fF, k8, tz, tA, tB, k9, dj, la, fG, tC, lb, fH int32
	var fI, fJ, fK, tD, tE, tF, lc, tG, fL, tH, fM, tI, tJ, ld, le, bL int32
	var tK, tL, lf, tM, lg, tN, tO, tP, lh, tQ, tR, tS, li, dk, bM, bN int32
	var bO, dl, bP, dm, dn, do, bQ, dp, bR, dq, dr, ds, bS, dt, du, bT int32
	var dv, dw, bU, dx, dy, dz, dA, dB, dC, dD, dE, fN, fO, fP, fQ, fR int32
	var fS, lj, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, lk, ll, lm, h, dF, an, bh, bi, bV, j int32
	var dG, bj, f, N, dH, bk, ad, bl, O, aF, bW, ln, bm, aG, dI, bX int32
	var bn, gd, lo, tT, tU, tV, lp, tW, lq, tX, tY, tZ, dJ, dK, lr, ls int32
	var lt, lu, lv, ge, q, dL, aH, gf, t0, t1, t2, t3, dM, gg, bY, t4 int32
	var t5, t6, t7, t8, gh, lw, t9, ua, ub, uc, ud, ue, bo, dN, uf, ug int32
	var uh, ui, lx, ly, uj, uk, lz, ul, um, W, X, lA, lB, lC, lD, lE int32
	var un, bZ, lF, b0, lG, uo, lH, lI, up, lJ, lK, lL, P, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, lM, uE, uF, lN, gi int32
	var uG, uH, gj, gk, uI, uJ, uK, uL, uM, uN, uO, uP, gl, gm, uQ, uR int32
	var uS, uT, uU, uV, uW, lO, uX, lP, uY, uZ, u0, u1, u2, u3, u4, u5 int32
	var u6, u7, u8, u9, va, vb, vc, lQ, vd, ve, vf, vg, vh, lR, gn, vi int32
	var vj, lS, vk, lT, vl, vm, vn, vo, vp, dO, vq, vr, vs, vt, gp, lU int32
	var dP, vu, lV, gq, vv, vw, vx, vy, lW, vz, lX, lY, gr, vA, vB, gs int32
	var lZ, l6, vC, vD, gt, vE, vF, vG, l7, vH, vI, vJ, l8, vK, vL, vM int32
	var vN, vO, vP, vQ, vR, vS, l9, vT, vU, vV, vW, vX, vY, vZ, ma, aI int32
	var b1, b2, b3, b4, b5, dQ, b6, b7, b8, b9, ca, v0, v1, v2, v3, v4 int32
	var H, z, A, B, C, D, w, E, F, v5, mb, mc, md, me, mf, gu int32
	var mg, mh, v6, dR, dS, dT, S, gv, p, T, v7, v8, v9, wa, wb, wc int32
	var wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws int32
	var wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH int32
	var gw, wI, mi, mj, dU, gx, mk, ml, dV, dW, dX, mm, mn, mo, gy, mp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nj, ph, pU, pW, pY, p3, p5, p7, qi, qm, qy, qA, qC, qE, qH, qN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qP, qZ, q5, rL, si, sm, so, sq, sT, tQ, tY, t1, t4, uf, uh, ul
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uq, us, uy, uE, uJ, uT, uV, u0, u7, ve, vg, vl, vo, vx, vI, vN
	_, _, _, _, _ = vT, wl, wn, wC, wE
	n = 0
	mq = m.G0
	s = mq - 192
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if mr != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = 0
	if l2 != 0 {
		goto aV
	}
	gz = n
aW:
	o = 0
	Q = gz
u:
	mz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if mA&1 != 0 {
		goto aX
	}
	gF = l1 + 52
aY:
	mD = *(*int32)(unsafe.Add(a, uint32(gF)))
	m.StepsLeft = b - 1
	d = Fn14107(m, l0, 0, mz, mD)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cb == 0 {
		goto W
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	mF = *(*int32)(unsafe.Add(a, uint32(gG)+536))
	if mF == 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn13923(m, gG, cb)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	mJ = mI | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(mJ)
	if d == 0 {
		cE = l1
		cF = o
		cG = l3
		cH = l5
		cI = s
		cJ = J
		cK = Q
		goto k
	}
	mK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mK + 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if mL&2 == 0 {
		goto X
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gJ != 0 {
		goto a1
	}
a2:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = gN
	*(*int32)(unsafe.Add(a, uint32(s)+96)) = gI
	m.StepsLeft = b - 1
	Fn13985(m, l0, 8528897, s+96)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	mR = mQ | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(mR)
	H = l1
	z = o
	A = l3
	B = l5
	C = gN
	D = s
	w = J
	E = n
	F = Q
c:
	m.StepsLeft = b - 1
	Fn14362(m, w, H)
	a = m.M
	b = m.StepsLeft
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	if F == 0 {
		dR = z
		dS = A
		dT = B
		S = C
		gv = D
		p = w
		T = E
		goto Y
	}
	mb = z
	mc = A
	md = B
	me = C
	mf = D
	gu = w
	mg = E
	mh = F
a3:
	m.StepsLeft = b - 1
	Fn14131(m, gu, mh)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	dR = mb
	dS = mc
	dT = md
	S = me
	gv = mf
	p = gu
	T = mg
Y:
	if dT != 0 {
		goto a4
	}
a5:
	if dR != 0 {
		goto a6
	}
a7:
	if dS == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn13928(m, p, dS)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	if T == 0 {
		goto g
	}
	if p == 0 {
		goto Z
	}
	wa = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(wa) <= uint32(T) {
		goto aa
	}
	wb = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(wb) <= uint32(T) {
		goto a8
	}
	wd = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if uint32(T) < uint32(wd) {
		goto aa
	}
	we = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(T))) = we
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = T
g:
	if S == 0 {
		goto l
	}
	wr = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(wr) <= uint32(S) {
		goto ab
	}
	ws = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(ws) <= uint32(S) {
		goto a9
	}
	wu = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if uint32(S) < uint32(wu) {
		goto ab
	}
	wv = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(S))) = wv
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = S
l:
	m.G0 = gv + 192
	m.StepsLeft = b
	return
aU:
	m.StepsLeft = b - 1
	Fn14362(m, J, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms == 0 {
		dR = l2
		dS = l3
		dT = l5
		S = n
		gv = s
		p = J
		T = n
		goto Y
	}
a:
	m.StepsLeft = b
	return
aV:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if mt&2 == 0 {
		o = l2
		Q = n
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if mu != 0 {
		o = l2
		Q = n
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	if mw != 0 {
		o = l2
		Q = n
		goto u
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	m.StepsLeft = b - 1
	Fn14363(m, J, l2, 1)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	gz = mx
	goto aW
aX:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)))
	gA = *(*int32)(unsafe.Add(a, uint32(mB)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if gB == 0 {
		goto ba
	}
	gC = -1
	dY = gA + 12
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = gC + 1
	mC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if mC != gB {
		gC = gD
		dY = dY + 16
		goto bb
	}
	gE = gD
bc:
	gF = gA + gE<<4
	goto aY
ba:
	gE = -32768
	goto bc
aZ:
	mG = *(*int32)(unsafe.Add(a, uint32(cb)+24))
	gH = mG - 1
	*(*int32)(unsafe.Add(a, uint32(cb)+24)) = gH
	if gH != 0 {
		goto W
	}
	goto a0
m:
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+18)))
	if v0 != 0 {
		goto v
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(aI)+116))
	if v1 != 0 {
		goto v
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	if v2&2 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn14644(m, aI)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
v:
	if b9 == 0 {
		H = b1
		z = b2
		A = b3
		B = b4
		C = b5
		D = b6
		w = b7
		E = b8
		F = ca
		goto c
	}
	m.StepsLeft = b - 1
	Fn14645(m, dQ, b9, 8777065)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	H = b1
	z = b2
	A = b3
	B = b4
	C = b5
	D = b6
	w = b7
	E = b8
	F = ca
	goto c
w:
	by = aP + 1
	if t != 0 {
		goto bd
	}
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = dU
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = dU
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = dU
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = dU
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = c
	if y != 0 {
		goto be
	}
	j7 = i0
bf:
	j8 = 0
	j9 = by
	ka = aO
	kb = aP
	kc = j7
	kd = -1
bg:
	bD = j8
	bE = j9
	bF = ka
	bG = kb
	bH = kd
	ab = kc
	bI = 1
x:
	ke = 0
	if r|base.B2i32(ab <= ke) == ke {
		goto bh
	}
	if r == 0 {
		c9 = cR
		goto y
	}
	kv = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab == kv {
		c9 = cR
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = kv
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab
	m.StepsLeft = b - 1
	Fn13985(m, c, 8496670, e+32)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = R
	F = y
	goto c
bi:
	i9 = base.I32_wrap_i64(mi)
	if i9 != 0 {
		goto bj
	}
bk:
	ja = *(*int32)(unsafe.Add(a, uint32(r)))
	if ja <= 0 {
		cR = e6
		cS = e5
		R = as
		goto w
	}
	at = 0
	jb = e6
	jc = e5
	jd = ja
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+4+at<<2)))
	cL = 0
	if af == cL {
		cM = cL
		goto ac
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if je == 0 {
		cM = cL
		goto ac
	}
	e7 = af + 1
	jf = je
	jg = cL
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jf&255)+uint32(_consts[37]))))
	jh = rb + jg
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if ji != 0 {
		e7 = e7 + 1
		jf = ji
		jg = jh
		goto bm
	}
	cM = jh
ac:
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	jj = cM & 255
	jk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(k+cM&15)+64)))
	jm = jk + jl*12
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+7)))
	if jj != rd {
		goto ad
	}
	re = *(*int32)(unsafe.Add(a, uint32(jm)))
	e8 = af
	e9 = re
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if fa == jn {
		goto bo
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[37]))))
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+uint32(_consts[37]))))
	if rf != rg {
		goto ad
	}
bp:
	jo = 1
	e8 = e8 + jo
	e9 = e9 + jo
	goto bn
k:
	i8 = 0
	H = cE
	z = cF
	A = cG
	B = cH
	C = i8
	D = cI
	w = cJ
	E = i8
	F = cK
	goto c
X:
	gO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if gP == 0 {
		goto bq
	}
	gQ = -1
	d2 = gO + 12
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = gQ + 1
	mS = *(*int32)(unsafe.Add(a, uint32(d2)))
	if mS != gP {
		gQ = gR
		d2 = d2 + 16
		goto br
	}
	U = gR
bs:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	mT = *(*int32)(unsafe.Add(a, uint32(gS)+372))
	if mT == 0 {
		goto ae
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+201)))
	if mU != 0 {
		goto ae
	}
	gT = 0
	mV = *(*int32)(unsafe.Add(a, uint32(d)))
	mW = *(*int32)(unsafe.Add(a, uint32(gO+U<<4)))
	m.StepsLeft = b - 1
	mX = Fn14532(m, l0, 18, mV, gT, mW)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if mX != 0 {
		H = l1
		z = o
		A = l3
		B = l5
		C = gT
		D = s
		w = J
		E = n
		F = Q
		goto c
	}
ae:
	mZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if m0 == 0 {
		goto bt
	}
bu:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if m4&1 == 0 {
		goto bv
	}
af:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(s)+152)) = gV
	aj = gV
bw:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if bp != 1 {
		goto bx
	}
by:
	m.StepsLeft = b - 1
	m8 = Fn14564(m, l0, d)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	if m8 != 0 {
		cE = l1
		cF = o
		cG = l3
		cH = l5
		cI = s
		cJ = J
		cK = Q
		goto k
	}
bz:
	m.StepsLeft = b - 1
	na = Fn14636(m, l0, d, aj)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if na != 0 {
		cE = l1
		cF = o
		cG = l3
		cH = l5
		cI = s
		cJ = J
		cK = Q
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gW == 0 {
		goto bA
	}
	ao = gW
bB:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ng == 0 {
		goto bC
	}
bD:
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if gY != 0 {
		goto bE
	}
	ak = l0
bF:
	gZ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	d3 = int32(1) << (uint(U) % 32)
	if gZ&d3 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+92)) = int32(int64(gZ) | int64(d3))
	if U != 1 {
		goto ag
	}
	m.StepsLeft = b - 1
	nj = Fn14003(m, ak)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
ag:
	nl = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = int32(int64(nl) | int64(d3))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+20)))
	nn = nm | base.B2i32(o|aj != 0)
	*(*uint8)(unsafe.Add(a, uint32(ak)+20)) = uint8(nn)
	g0 = 0
	if aj|(l3|base.B2i32(o == g0)) == g0 {
		goto bG
	}
	c = l0
	G = l1
	t = o
	r = l3
	e2 = l4
	x = l5
	e3 = U
	k = d
	u = ao
	e = s
	v = J
	iZ = n
	i0 = n
	y = Q
	cB = aj
	cC = n
	cD = bp
bH:
	m.StepsLeft = b - 1
	i1 = Fn14659(m, c, e3, k)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i3 = 1
	aO = i2 + i3
	i4 = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	i5 = aO + i4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i5
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	if q8 == i3 {
		goto bI
	}
	aP = aO
bJ:
	i6 = G + 8
	e4 = mZ & 128
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+28)))
	i7 = 0
	e5 = base.B2i32(q9&1088 == i7)
	e6 = -1
	if r == i7 {
		cR = e6
		cS = e5
		R = iZ
		goto w
	}
	mi = base.I64_extend_i32_s(i4) << 2
	m.StepsLeft = b - 1
	as = Fn13946(m, v, mi&4294967292)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	if as != 0 {
		goto bi
	}
	cE = G
	cF = t
	cG = r
	cH = x
	cI = e
	cJ = v
	cK = y
	goto k
a1:
	cc = gJ
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cc)))
	dZ = gI
	d0 = mM
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if d1 == gK {
		goto bM
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[37]))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[37]))))
	if mN != mO {
		goto bN
	}
bO:
	gL = 1
	dZ = dZ + gL
	d0 = d0 + gL
	goto bL
bN:
	gM = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if gM != 0 {
		cc = gM
		goto bK
	}
	goto a2
bM:
	if d1 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cc
	goto X
bq:
	U = -32768
	goto bs
bv:
	m.StepsLeft = b - 1
	m5 = Fn14634(m, l0, d, 128, 0, s+152)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	aj = m5
	goto bw
bt:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(m2)+28))
	if gU == 0 {
		goto af
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(gU)+48))
	if m3 == 0 {
		goto af
	}
	goto bu
bx:
	m7 = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if 0 < m7 {
		goto bz
	}
	goto by
bA:
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if nc == 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	gX = Fn14112(m, l0)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if gX == 0 {
		H = l1
		z = o
		A = l3
		B = l5
		C = 0
		D = s
		w = J
		E = n
		F = Q
		goto c
	}
	ao = gX
	goto bB
bP:
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ne = nd | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ne)
	goto bQ
bC:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+153)))
	ni = nh | 4
	*(*uint8)(unsafe.Add(a, uint32(ao)+153)) = uint8(ni)
	goto bD
bE:
	ak = gY
	goto bF
bG:
	d4 = 0
	no = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if no != 0 {
		goto b
	}
	np = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if np != 0 {
		goto b
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if nq == 1 {
		goto b
	}
	if l4 != 11 {
		cd = l4
		goto ah
	}
	nr = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= nr {
		goto bR
	}
bS:
	cd = 2
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ns = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ns != 1 {
		goto b
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+21)))
	if nt&6 != 0 {
		goto b
	}
	nu = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if nu != 0 {
		goto b
	}
	nv = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if nv != 0 {
		goto b
	}
	nw = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if nw != 0 {
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if nx != 0 {
		goto b
	}
	ny = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if ny != 0 {
		goto b
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if nz&1 != 0 {
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	nA = *(*int32)(unsafe.Add(a, uint32(g2)))
	if nA != 1 {
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	if nC != 180 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = ce + 8
	nD = *(*int32)(unsafe.Add(a, uint32(d5)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+15)))
	if nE&1 != 0 {
		goto bT
	}
	g8 = ce + 52
bU:
	nH = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.StepsLeft = b - 1
	l = Fn14107(m, l0, 0, nD, nH)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if nJ == nK {
		goto bV
	}
bW:
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if (g9^ha)&128 != 0 {
		goto b
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if nN != 0 {
		goto b
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(l)+34)))
	if hb != nO {
		goto b
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+32)))
	if nP != nQ {
		goto b
	}
	d7 = base.I32_extend16_s(hb)
	if ha&65536 != 0 {
		goto bX
	}
bY:
	if d7 <= 0 {
		goto z
	}
	hh = 0
	hi = hh
	bq = hh
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = nV + bq
	hj = 10
	hk = ap + hj
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	hl = 96
	hm = nW & hl
	nX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = nX + bq
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(aq+hj))))
	if hm != nY&hl {
		goto e
	}
	if hm != 0 {
		goto b0
	}
b1:
	ho = 5
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+ho))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+ho))))
	if n7 != n8 {
		goto e
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+10)))
	if hp&512 != 0 {
		goto b2
	}
	eg = 0
b3:
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+10)))
	if ht&512 != 0 {
		goto b4
	}
	cg = 0
b5:
	if eg == 0 {
		goto b6
	}
	if cg == 0 {
		goto b7
	}
	ei = eg
	ej = cg
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if ek == hy {
		goto b9
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[37]))))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[37]))))
	hz = ob - oc
	if hz != 0 {
		hB = hz
		goto ai
	}
ca:
	hA = 1
	ei = ei + hA
	ej = ej + hA
	goto b8
A:
	if e1 != 0 {
		aI = cr
		b1 = cs
		b2 = ct
		b3 = cu
		b4 = cv
		b5 = eV
		dQ = cw
		b6 = cx
		b7 = cy
		b8 = cz
		b9 = eX
		ca = cA
		goto m
	}
	c = cr
	G = cs
	t = ct
	r = cu
	e2 = eS
	x = cv
	e3 = eT
	k = eU
	u = cw
	e = cx
	v = cy
	iZ = cz
	i0 = eW
	y = cA
	cB = eY
	cC = eZ
	cD = e0
	goto bH
e:
	cr = l0
	cs = l1
	ct = o
	cu = l3
	eS = l4
	cv = l5
	eT = U
	eU = d
	eV = d4
	cw = ao
	cx = s
	cy = J
	cz = n
	eW = n
	eX = n
	cA = Q
	eY = aj
	eZ = n
	e0 = bp
	e1 = 0
	goto A
b:
	cr = l0
	cs = l1
	ct = o
	cu = l3
	eS = l4
	cv = l5
	eT = U
	eU = d
	eV = d4
	cw = ao
	cx = s
	cy = J
	cz = n
	eW = n
	eX = n
	cA = Q
	eY = aj
	eZ = n
	e0 = bp
	e1 = 0
	goto A
bR:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if g1 != 11 {
		cd = g1
		goto ah
	}
	goto bS
bT:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(nF)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
	if g4 == 0 {
		goto cb
	}
	g5 = -1
	d6 = g3 + 12
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = g5 + 1
	nG = *(*int32)(unsafe.Add(a, uint32(d6)))
	if g4 != nG {
		g5 = g6
		d6 = d6 + 16
		goto cc
	}
	g7 = g6
cd:
	g8 = g3 + g7<<4
	goto bU
cb:
	g7 = -32768
	goto cd
bV:
	nL = *(*int32)(unsafe.Add(a, uint32(l)+60))
	nM = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if nL == nM {
		goto b
	}
	goto bW
z:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hK == 0 {
		goto ce
	}
	bu = hK
	hL = 0
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hM == 0 {
		goto e
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+54)))
	if om != 0 {
		goto cg
	}
	ew = hL
ch:
	ci = hM
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	on = Fn14843(m, bu, ci)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if on != 0 {
		goto cj
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if hN != 0 {
		ci = hN
		goto ci
	}
	goto e
bX:
	if g9&65536 == 0 {
		goto b
	}
	if d7 <= 0 {
		goto z
	}
	nR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = 4
	nS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hd = d7
	d8 = nR + hc
	d9 = nS + hc
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	cf = int32(uint32(nT) >> 4)
	if cf == 1 {
		goto aj
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	he = 4
	ea = int32(uint32(nU) >> (uint(he) % 32))
	if base.B2i32(cf == ea)|base.B2i32(cf == 3)&base.B2i32(ea == he) != 0 {
		goto aj
	}
	if base.B2i32(cf != 4)|base.B2i32(ea != 3) != 0 {
		goto b
	}
aj:
	hf = 12
	hg = hd - 1
	if hg != 0 {
		hd = hg
		d8 = d8 + hf
		d9 = d9 + hf
		goto ck
	}
	goto bY
b0:
	aJ = 0
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(aq+8))))
	if eb == aJ {
		br = aJ
		goto n
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if nZ != 0 {
		br = 0
		goto n
	}
	hn = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if ec == hn {
		br = hn
		goto n
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if n0 < eb {
		br = 0
		goto n
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ec+eb<<4-8)))
	br = n1
n:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ap+8))))
	if ed == 0 {
		bs = aJ
		goto o
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if n2 != 0 {
		bs = aJ
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ee == 0 {
		bs = aJ
		goto o
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if n3 < ed {
		bs = aJ
		goto o
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ee+ed<<4-8)))
	bs = n4
o:
	m.StepsLeft = b - 1
	n5 = Fn14712(m, 0, br, bs, -1)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	if n5 != 0 {
		goto b
	}
	goto b1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	hq = Fn26287(m, ef)
	a = m.M
	b = m.StepsLeft
	if hp&4 != 0 {
		goto cl
	}
	hs = ef + hq
cm:
	eg = hs + 1
	goto b3
cl:
	hr = ef + hq + 1
	m.StepsLeft = b - 1
	n9 = Fn26287(m, hr)
	a = m.M
	b = m.StepsLeft
	hs = n9 + hr
	goto cm
b4:
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	hu = Fn26287(m, eh)
	a = m.M
	b = m.StepsLeft
	if ht&4 != 0 {
		goto cn
	}
	hw = eh + hu
co:
	cg = hw + 1
	goto b5
cn:
	hv = eh + hu + 1
	m.StepsLeft = b - 1
	oa = Fn26287(m, hv)
	a = m.M
	b = m.StepsLeft
	hw = oa + hv
	goto co
B:
	if el != 0 {
		goto e
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(ap+4))))
	if od&15 == 0 {
		goto ak
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if oe&15 != 0 {
		goto ak
	}
	goto e
ai:
	el = hB
	goto B
b6:
	if cg != 0 {
		goto cp
	}
	hx = 0
cq:
	hB = hx
	goto ai
cp:
	hx = -1
	goto cq
b7:
	el = 1
	goto B
b9:
	if ek != 0 {
		goto ca
	}
	el = 0
	goto B
ak:
	if bq == 0 {
		goto p
	}
	of = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	if of&96 != 0 {
		goto p
	}
	bt = 0
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ap+8))))
	if em == bt {
		al = bt
		goto q
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if og != 0 {
		al = bt
		goto q
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if en == 0 {
		al = bt
		goto q
	}
	oh = *(*int32)(unsafe.Add(a, uint32(en)))
	if oh < em {
		al = bt
		goto q
	}
	oi = *(*int32)(unsafe.Add(a, uint32(en+em<<4-8)))
	al = oi
q:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(aq+8))))
	if eo == 0 {
		goto C
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if oj != 0 {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if ep == 0 {
		goto C
	}
	ok = *(*int32)(unsafe.Add(a, uint32(ep)))
	if eo <= ok {
		goto cr
	}
C:
	if al != 0 {
		goto e
	}
p:
	hJ = hi + 1
	ol = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if hJ < ol {
		hi = hJ
		bq = bq + 12
		goto bZ
	}
	goto z
cr:
	hC = 0
	hD = *(*int32)(unsafe.Add(a, uint32(ep+eo<<4-8)))
	if base.B2i32(al == hC) == base.B2i32(hD != hC) {
		goto b
	}
	if al == 0 {
		goto p
	}
	hE = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if base.B2i32(eq == 0)|base.B2i32(eq != hG) != 0 {
		eu = eq
		ev = hG
		goto al
	}
	hH = 1
	er = hE + hH
	es = hF + hH
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if ch == 0 {
		eu = ch
		ev = et
		goto al
	}
	hI = 1
	if ch == et {
		er = er + hI
		es = es + hI
		goto cs
	}
	eu = ch
	ev = et
al:
	if eu-ev != 0 {
		goto b
	}
	goto p
am:
	ov = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ov == 0 {
		goto D
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if ow&4 != 0 {
		goto D
	}
	hR = 0
	ox = m.G0
	ae = ox - 32
	m.G0 = ae
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bv|cj == hR {
		goto E
	}
	aK = 0
	if base.B2i32(bv == aK)|base.B2i32(cj == aK) != 0 {
		aL = aK
		goto h
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bv)))
	oy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if hS != oy {
		aL = aK
		goto h
	}
	if hS <= 0 {
		goto E
	}
	ck = 0
	hT = hR
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = ck + bv
	hV = 16
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(hU+hV))))
	hW = ck + cj
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(hW+hV))))
	if oz == oA {
		goto cu
	}
	aL = aK
h:
	m.G0 = ae + 32
	if aL != 0 {
		goto D
	}
	goto e
ce:
	hQ = 0
	goto am
cv:
	hQ = ew
	goto am
cg:
	ew = 1
	goto ch
cj:
	op = *(*int32)(unsafe.Add(a, uint32(ci)+44))
	oq = *(*int32)(unsafe.Add(a, uint32(bu)+44))
	if op != oq {
		goto an
	}
	or = *(*int32)(unsafe.Add(a, uint32(l)+60))
	os = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if or != os {
		goto an
	}
	hO = *(*int32)(unsafe.Add(a, _consts[38]))
	if hO == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ot = m.T0[hO].(func(*base.Module, int32) int32)(m, 411)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot == 0 {
		goto b
	}
an:
	hP = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if hP != 0 {
		bu = hP
		hL = ew
		goto cf
	}
	goto cv
D:
	oK = *(*int32)(unsafe.Add(a, uint32(l0)))
	wI = *(*int64)(unsafe.Add(a, uint32(oK)+32))
	if wI&16384 == 0 {
		goto F
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if oL != 0 {
		goto F
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if h2 == 0 {
		goto cw
	}
	h3 = h2
	h4 = 0
	eA = ez + 1
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = (h4 + h3&223) * -1640531535
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if h6 != 0 {
		h3 = h6
		h4 = h5
		eA = eA + 1
		goto cx
	}
	eB = h5
cy:
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)+68))
	if h7 != 0 {
		goto cz
	}
	h9 = cm + 60
	ia = cm - -64
cA:
	ib = 75670236
	ic = *(*int32)(unsafe.Add(a, uint32(h9)))
	if ic == 0 {
		eF = ib
		goto G
	}
	id = ia
	ie = ic
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(id)))
	oO = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if eB != oO {
		goto ao
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	eC = oP
	eD = ez
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if eE == ig {
		goto cD
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[37]))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+uint32(_consts[37]))))
	if oQ != oR {
		goto ao
	}
cE:
	ih = 1
	eC = eC + ih
	eD = eD + ih
	goto cC
E:
	oG = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= oG {
		goto r
	}
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = gw
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = hZ
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = gw
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 8683
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ex == hZ {
		goto r
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if h0 <= 0 {
		goto r
	}
	cl = h0
	ey = ex + 8
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if h1 != 0 {
		goto cG
	}
	if cl < 2 {
		goto H
	}
cH:
	cl = cl - 1
	ey = ey + 16
	goto cF
cu:
	hX = 8
	oB = *(*int32)(unsafe.Add(a, uint32(hU+hX)))
	oC = *(*int32)(unsafe.Add(a, uint32(hW+hX)))
	m.StepsLeft = b - 1
	oD = Fn14712(m, 0, oB, oC, -1)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	if oD != 0 {
		aL = aK
		goto h
	}
	hY = hT + 1
	oF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if hY < oF {
		ck = ck + 16
		hT = hY
		goto ct
	}
	goto E
r:
	aL = 1
	goto h
cI:
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+20)))
	if oJ != 0 {
		aL = 0
		goto h
	}
	goto r
H:
	goto cI
cG:
	m.StepsLeft = b - 1
	oH = Fn14111(m, ae, h1)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if oH != 0 {
		goto H
	}
	if 1 < cl {
		goto cH
	}
	goto H
ap:
	if ik != 0 {
		goto b
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+36)))
	if oU&1 != 0 {
		goto b
	}
	oV = *(*int32)(unsafe.Add(a, uint32(Y)+372))
	if oV == 0 {
		goto aq
	}
	il = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if il == 0 {
		goto cJ
	}
	oW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eG = oW + 12
	im = -1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = im + 1
	oX = *(*int32)(unsafe.Add(a, uint32(eG)))
	if il != oX {
		eG = eG + 16
		im = in
		goto cK
	}
	io = in
cL:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)))
	oY = *(*int32)(unsafe.Add(a, uint32(ip)+372))
	if oY == 0 {
		goto ar
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+201)))
	if oZ != 0 {
		goto ar
	}
	eH = 0
	m.StepsLeft = b - 1
	o0 = Fn14532(m, l0, 21, eH, eH, eH)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if o0 != 0 {
		goto b
	}
ar:
	o2 = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if o2 <= 0 {
		goto aq
	}
	iq = 0
	ir = iq
	eI = iq
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(l)))
	o4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4+eI)))
	m.StepsLeft = b - 1
	o6 = Fn14743(m, l0, o3, o5, io)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if o6 != 0 {
		goto b
	}
	is = ir + 1
	o8 = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if is < o8 {
		ir = is
		eI = eI + 12
		goto cM
	}
aq:
	it = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if it == 0 {
		goto cN
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eJ = o9 + 12
	iu = -1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = iu + 1
	pa = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if it != pa {
		eJ = eJ + 16
		iu = iv
		goto cO
	}
	bw = iv
cP:
	m.StepsLeft = b - 1
	g = Fn14528(m, l0)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14538(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I + 2
	m.StepsLeft = b - 1
	pd = Fn14659(m, l0, U, d)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if iw == 0 {
		goto cQ
	}
	iy = iw - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(iy)
	pg = *(*int32)(unsafe.Add(a, uint32(l0+iy&255<<2)+132))
	ar = pg
cR:
	K = I + 1
	m.StepsLeft = b - 1
	ph = Fn14398(m, g, 76, 0, ar)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if iz == 0 {
		goto cS
	}
	iB = iz - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(iB)
	pk = *(*int32)(unsafe.Add(a, uint32(l0+iB&255<<2)+132))
	aa = pk
cT:
	m.StepsLeft = b - 1
	Fn14530(m, l0, K, U, d, 114)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	iC = 0
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pm&4 != 0 {
		co = iC
		goto as
	}
	pn = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if pn < 0 {
		goto cU
	}
cV:
	if hQ != 0 {
		goto at
	}
	if 4294967293 < uint32(cd-3) {
		co = iC
		goto as
	}
at:
	m.StepsLeft = b - 1
	pp = Fn14398(m, g, 35, K, 0)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pr = Fn14536(m, g, 9)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(g)+108))
	pu = *(*int32)(unsafe.Add(a, uint32(g)))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(pu)+83)))
	if pv != 0 {
		goto cW
	}
	pw = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iD = pw + pp*20
cX:
	*(*int32)(unsafe.Add(a, uint32(iD)+8)) = pt
	co = pr
as:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if px&128 == 0 {
		goto cY
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qa = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn14616(m, l0, U, p9, 1, qa)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	iH = 0
	qc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	qd = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn14616(m, l0, bw, qc, iH, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	eL = iH
cZ:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iI != 0 {
		goto c0
	}
c1:
	if eL != 0 {
		goto c2
	}
c3:
	if aa == 0 {
		goto au
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(eQ) {
		goto au
	}
	qV = eQ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(qV)
	*(*int32)(unsafe.Add(a, uint32(l0+eQ<<2)+132)) = aa
au:
	if ar == 0 {
		goto av
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(eR) {
		goto av
	}
	qW = eR + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(qW)
	*(*int32)(unsafe.Add(a, uint32(l0+eR<<2)+132)) = ar
av:
	if co == 0 {
		cr = l0
		cs = l1
		ct = o
		cu = l3
		eS = l4
		cv = l5
		eT = U
		eU = d
		eV = d4
		cw = ao
		cx = s
		cy = J
		cz = n
		eW = n
		eX = n
		cA = Q
		eY = aj
		eZ = n
		e0 = bp
		e1 = 1
		goto A
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if qX&2 != 0 {
		goto c4
	}
c5:
	iX = 0
	m.StepsLeft = b - 1
	qZ = Fn14398(m, g, 71, iX, iX)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	q2 = *(*int32)(unsafe.Add(a, uint32(g)))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+83)))
	if q3 != 0 {
		goto c6
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iY = q4 + co*20
c7:
	*(*int32)(unsafe.Add(a, uint32(iY)+8)) = q1
	m.StepsLeft = b - 1
	q5 = Fn14398(m, g, 123, K, 0)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	goto b
aw:
	ik = ij
	goto ap
F:
	ij = 0
	goto aw
c8:
	if oT != 0 {
		ij = 1
		goto aw
	}
	goto F
cw:
	eB = 0
	goto cy
cz:
	oM = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	oN = base.I32_rem_u_s(eB, oM)
	h8 = h7 + oN<<3
	h9 = h8
	ia = h8 + 4
	goto cA
G:
	oS = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if oS != 0 {
		goto c9
	}
	oT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	goto c8
da:
	eF = ib
	goto G
ao:
	ii = ie - 1
	if ii != 0 {
		id = cn
		ie = ii
		goto cB
	}
	goto da
cD:
	if eE != 0 {
		goto cE
	}
	eF = cn
	goto G
c9:
	ik = 1
	goto ap
cJ:
	io = -32768
	goto cL
cN:
	bw = -32768
	goto cP
cQ:
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ix = pf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ix
	ar = ix
	goto cR
cS:
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	iA = pj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = iA
	aa = iA
	goto cT
cU:
	po = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if po != 0 {
		goto at
	}
	goto cV
cW:
	iD = 75670256
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn14530(m, l0, I, bw, l, 113)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pz = Fn14398(m, g, 35, I, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if 0 <= pB {
		goto db
	}
	pN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pN != 0 {
		goto ax
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pO&8 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	pP = Fn14398(m, g, 128, K, aa)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	eK = pP
ay:
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pT&4 != 0 {
		goto dc
	}
	iF = 169
dd:
	m.StepsLeft = b - 1
	pW = Fn14399(m, g, 130, K, I, aa)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pY = Fn14399(m, g, 129, K, ar, aa)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if p0&4 == 0 {
		goto de
	}
df:
	iG = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < iG {
		goto dg
	}
dh:
	m.StepsLeft = b - 1
	p3 = Fn14398(m, g, 39, I, eK)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p5 = Fn14398(m, g, 123, I, 0)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p7 = Fn14398(m, g, 123, K, 0)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	eL = pz
	goto cZ
db:
	m.StepsLeft = b - 1
	pC = Fn14398(m, g, 136, I, aa)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if pE&4 == 0 {
		goto di
	}
dj:
	m.StepsLeft = b - 1
	Fn14663(m, l0, pd, aa)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	eK = pC
	goto ay
di:
	m.StepsLeft = b - 1
	pF = Fn14399(m, g, 30, K, 0, aa)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14841(m, l0, cd, d)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	pI = *(*int32)(unsafe.Add(a, uint32(g)+108))
	pJ = *(*int32)(unsafe.Add(a, uint32(g)))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+83)))
	if pK != 0 {
		goto dk
	}
	pL = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iE = pL + pF*20
dl:
	*(*int32)(unsafe.Add(a, uint32(iE)+8)) = pI
	goto dj
dk:
	iE = 75670256
	goto dl
ax:
	m.StepsLeft = b - 1
	pR = Fn14398(m, g, 136, I, aa)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	eK = pR
	goto ay
dc:
	m.StepsLeft = b - 1
	pU = Fn14537(m, g, 139, K)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	iF = 152
	goto dd
de:
	m.StepsLeft = b - 1
	Fn14128(m, g, d, -5)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto df
dg:
	p2 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*uint16)(unsafe.Add(a, uint32(p2+iG*20-18))) = uint16(iF)
	goto dh
c0:
	aM = iI
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iK == iJ {
		aN = iJ
		goto az
	}
	cp = iK
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qf = Fn14843(m, aM, cp)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if qf != 0 {
		aN = cp
		goto az
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if iL != 0 {
		cp = iL
		goto dn
	}
	aN = 0
az:
	qh = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	m.StepsLeft = b - 1
	qi = Fn14399(m, g, 113, I, qh, bw)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14638(m, l0, aN)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	m.StepsLeft = b - 1
	qm = Fn14399(m, g, 114, K, ql, U)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14638(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < iM {
		goto do
	}
dp:
	m.StepsLeft = b - 1
	iN = Fn14398(m, g, 35, I, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if qs&4 != 0 {
		goto dq
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if qw&128 == 0 {
		goto dr
	}
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+55)))
	if qx&3 == 2 {
		goto ds
	}
	iR = 8
dt:
	eP = iR
aA:
	m.StepsLeft = b - 1
	qC = Fn14399(m, g, 135, I, ar, 1)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	iS = eP
du:
	m.StepsLeft = b - 1
	qE = Fn14398(m, g, 140, K, ar)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if 0 < iT {
		goto dv
	}
dw:
	m.StepsLeft = b - 1
	qH = Fn14398(m, g, 39, I, iN+1)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(g)+108))
	qK = *(*int32)(unsafe.Add(a, uint32(g)))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+83)))
	if qL != 0 {
		goto dx
	}
	qM = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iU = qM + iN*20
dy:
	*(*int32)(unsafe.Add(a, uint32(iU)+8)) = qJ
	m.StepsLeft = b - 1
	qN = Fn14398(m, g, 123, I, 0)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qP = Fn14398(m, g, 123, K, 0)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if iV != 0 {
		aM = iV
		goto dm
	}
	goto c1
do:
	qp = *(*int32)(unsafe.Add(a, uint32(g)+104))
	qq = 1
	*(*uint16)(unsafe.Add(a, uint32(qp+iM*20-18))) = uint16(qq)
	goto dp
aB:
	m.StepsLeft = b - 1
	qy = Fn14537(m, g, 139, K)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qA = Fn14398(m, g, 130, K, I)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	iS = 152
	goto du
I:
	if eO == eM {
		goto aB
	}
	eP = 8
	goto aA
dq:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+52)))
	if eM == 0 {
		goto dz
	}
	qt = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	bx = 0
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(qt+bx<<2)))
	if iO == 0 {
		eO = bx
		goto I
	}
	cq = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[39]))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cq+iO))))
	if eN == iP {
		goto dC
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[37]))))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[37]))))
	if qu != qv {
		eO = bx
		goto I
	}
dD:
	cq = cq + 1
	goto dB
dz:
	eO = 0
	goto I
dC:
	if eN != 0 {
		goto dD
	}
	iQ = bx + 1
	if iQ != eM {
		bx = iQ
		goto dA
	}
	goto aB
dr:
	eP = 8
	goto aA
ds:
	iR = 9
	goto dt
dv:
	qG = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*uint16)(unsafe.Add(a, uint32(qG+iT*20-18))) = uint16(iS)
	goto dw
dx:
	iU = 75670256
	goto dy
c2:
	qR = *(*int32)(unsafe.Add(a, uint32(g)+108))
	qS = *(*int32)(unsafe.Add(a, uint32(g)))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(qS)+83)))
	if qT != 0 {
		goto dE
	}
	qU = *(*int32)(unsafe.Add(a, uint32(g)+104))
	iW = qU + eL*20
dF:
	*(*int32)(unsafe.Add(a, uint32(iW)+8)) = qR
	goto c3
dE:
	iW = 75670256
	goto dF
c4:
	m.StepsLeft = b - 1
	Fn14644(m, l0)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	goto c5
c6:
	iY = 75670256
	goto c7
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i5 + 1
	aP = i2 + 2
	goto bJ
bj:
	base.MemoryFill(m, as, int32(0), i9)
	goto bk
dG:
	rz = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = rz
	m.StepsLeft = b - 1
	Fn13985(m, c, 9045741, e - -64)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = as
	F = y
	goto c
aC:
	jE = at + 1
	if jE < fi {
		at = jE
		jb = fj
		jc = fh
		jd = fi
		goto bl
	}
	cR = fj
	cS = fh
	R = as
	goto w
dH:
	if au < 0 {
		goto dI
	}
	jA = as + au<<2
	ru = *(*int32)(unsafe.Add(a, uint32(jA)))
	if ru == 0 {
		goto dJ
	}
dK:
	rv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jB = rv + au*12
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+10)))
	if rw&96 != 0 {
		goto dG
	}
	if at == au {
		goto dL
	}
	jC = 0
dM:
	rx = *(*int32)(unsafe.Add(a, uint32(r)))
	ry = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if au == ry {
		goto dN
	}
	jD = jb
dO:
	fh = jC
	fi = rx
	fj = jD
	goto aC
J:
	goto dH
ad:
	jp = 1
	jq = base.I32_extend16_s(rc)
	if jq <= jp {
		goto dP
	}
	jr = jq
dQ:
	cN = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = jk + cN*12
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(js)+7)))
	if rh != jj {
		goto aD
	}
	ri = *(*int32)(unsafe.Add(a, uint32(js)))
	fb = af
	fc = ri
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if fd == jt {
		goto dT
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[37]))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+uint32(_consts[37]))))
	if rj != rk {
		goto aD
	}
dU:
	ju = 1
	fb = fb + ju
	fc = fc + ju
	goto dS
bo:
	if fa != 0 {
		goto bp
	}
	au = jl
	goto J
dP:
	jr = jp
	goto dQ
dV:
	au = -1
	goto J
aD:
	jv = cN + 1
	if jv != jr {
		cN = jv
		goto dR
	}
	goto dV
dT:
	if fd != 0 {
		goto dU
	}
	au = cN
	goto J
dI:
	cO = 0
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cO+af))))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[40]))))
	if fe == jw {
		goto dX
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[37]))))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+uint32(_consts[37]))))
	if rl == rm {
		goto aE
	}
	cP = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cP+af))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[41]))))
	if ff == jx {
		goto dZ
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[37]))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[37]))))
	if rn == ro {
		goto aF
	}
	cQ = 0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+af))))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[42]))))
	if fg == jy {
		goto d1
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[37]))))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+uint32(_consts[37]))))
	if rp != rq {
		goto aG
	}
d2:
	cQ = cQ + 1
	goto d0
aE:
	cO = cO + 1
	goto dW
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = i6
	m.StepsLeft = b - 1
	Fn13985(m, c, 8528251, e+80)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	rt = rs | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(rt)
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = as
	F = y
	goto c
K:
	jz = 0
	if e4 == jz {
		fh = jz
		fi = jd
		fj = at
		goto aC
	}
	goto aG
dX:
	if fe == 0 {
		goto K
	}
	goto aE
aF:
	cP = cP + 1
	goto dY
dZ:
	if ff == 0 {
		goto K
	}
	goto aF
d1:
	if fg != 0 {
		goto d2
	}
	goto K
dJ:
	*(*int32)(unsafe.Add(a, uint32(jA))) = at + 1
	goto dK
dL:
	jC = jc
	goto dM
dN:
	jD = at
	goto dO
y:
	aS = 0
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if sO&1 == aS {
		aT = aS
		goto s
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if sP != 0 {
		aT = aS
		goto s
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if sQ != 0 {
		aT = aS
		goto s
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if sR&8 != 0 {
		aT = aS
		goto s
	}
	sS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fv = sS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fv
	m.StepsLeft = b - 1
	sT = Fn14398(m, u, 72, 0, fv)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	aT = fv
s:
	if cD != 2 {
		goto d3
	}
	aU = aS
d4:
	if x != 0 {
		goto d5
	}
	h = c
	dF = G
	an = t
	bh = r
	bi = e2
	bV = x
	j = k
	dG = bD
	bj = aU
	f = u
	N = e
	dH = bE
	bk = bF
	ad = c9
	bl = v
	O = bG
	aF = bH
	bW = R
	ln = ab
	bm = aT
	aG = y
	dI = cB
	bX = i1
	bn = bI
	gd = cD
	lo = e4
d6:
	if bn == 0 {
		goto d7
	}
	if an == 0 {
		goto d8
	}
	tW = *(*int32)(unsafe.Add(a, uint32(N)+160))
	m.StepsLeft = b - 1
	lq = Fn14537(m, f, 12, tW)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if 0 <= ad {
		goto d9
	}
ea:
	dJ = lq
	dK = lq
aH:
	lr = 0
	ls = *(*int32)(unsafe.Add(a, uint32(N)+152))
	lt = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if lt <= lr {
		goto eb
	}
	lu = ls & 1
	lv = 0
	ge = bW
	q = dH
	dL = lv
	aH = lv
	gf = lr
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	if t0 == dL {
		goto ed
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dM = t3 + gf
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(dM+10))))
	if gg&98 != 0 {
		goto ee
	}
	if bh == 0 {
		goto ef
	}
	gh = aH
eg:
	lw = *(*int32)(unsafe.Add(a, uint32(ge)))
	if lw == 0 {
		goto eh
	}
	bo = gh
	dN = lw - 1
ei:
	if bn == 0 {
		goto ej
	}
	if an != 0 {
		goto ek
	}
	lx = *(*int32)(unsafe.Add(a, uint32(aG+8+dN<<4)))
	m.StepsLeft = b - 1
	ly = Fn14662(m, h, lx, q)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if ly == q {
		W = q
		X = bo
		goto d
	}
	uk = *(*int32)(unsafe.Add(a, uint32(lx)+4))
	if uk&4194304 != 0 {
		goto el
	}
	lz = 82
em:
	m.StepsLeft = b - 1
	ul = Fn14398(m, f, lz, ly, q)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	W = q
	X = bo
d:
	lA = 1
	lB = dL + lA
	lC = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if lB < lC {
		ge = ge + 4
		q = W + lA
		dL = lB
		aH = X
		gf = gf + 12
		goto ec
	}
	lD = lu
	lE = lC
en:
	un = *(*int32)(unsafe.Add(a, uint32(h)+64))
	bZ = un - 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bZ
	if lD == 0 {
		goto i
	}
	lF = 1
	b0 = lE + lF
	if b0 == lF {
		goto eo
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if b0 <= lJ {
		goto ep
	}
	lL = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = lL + b0
	P = lL + 1
L:
	if ad < 0 {
		goto eq
	}
	if bn == 0 {
		goto er
	}
	uu = *(*int32)(unsafe.Add(a, uint32(aG+ad<<4)+8))
	m.StepsLeft = b - 1
	Fn14531(m, h, uu, P)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
es:
	m.StepsLeft = b - 1
	uw = Fn14537(m, f, 52, P)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uy = Fn14398(m, f, 72, -1, P)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	uA = *(*int32)(unsafe.Add(a, uint32(f)+108))
	uB = *(*int32)(unsafe.Add(a, uint32(f)))
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(uB)+83)))
	if uC != 0 {
		goto et
	}
	uD = *(*int32)(unsafe.Add(a, uint32(f)+104))
	lM = uD + uw*20
eu:
	*(*int32)(unsafe.Add(a, uint32(lM)+8)) = uA
	m.StepsLeft = b - 1
	uE = Fn14537(m, f, 13, P)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if lN != 0 {
		goto ev
	}
	gi = h
ew:
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(gi)+27)))
	uH = uG | 2
	*(*uint16)(unsafe.Add(a, uint32(gi)+27)) = uint16(uH)
ex:
	gj = 1
	gk = P + gj
	uI = int32(*(*int16)(unsafe.Add(a, uint32(j)+36)))
	m.StepsLeft = b - 1
	uJ = Fn14399(m, f, 81, O+gj, gk, uI-gj)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if uL&96 != 0 {
		goto ey
	}
ez:
	if gd != 2 {
		goto eA
	}
eB:
	uO = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	m.StepsLeft = b - 1
	Fn14653(m, h, dI, 128, 0, 1, j, P+(uO^-1), bi, bZ)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	gl = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if gl == 0 {
		goto eC
	}
	uR = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if gl < uR {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = gl + 1
i:
	if gd == 2 {
		goto aI
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if uS == 1 {
		goto eD
	}
eE:
	if 0 <= ad {
		goto eF
	}
	lS = 0
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if base.B2i32(lo == lS)&base.B2i32(vk != 1) == lS {
		goto eG
	}
	vn = *(*int32)(unsafe.Add(a, uint32(N)+188))
	m.StepsLeft = b - 1
	vo = Fn14399(m, f, 128, vn, O, bX)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	dO = 1
M:
	m.StepsLeft = b - 1
	Fn14663(m, h, bX, O)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if vr&96 != 0 {
		goto eH
	}
eI:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if vt == 1 {
		goto eJ
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(N)+116)) = gs
	lZ = *(*int32)(unsafe.Add(a, uint32(N)+188))
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+184))
	m.StepsLeft = b - 1
	Fn14654(m, h, j, bj, lZ, l6, bk, gs, int32(uint32(ad^-1)>>31), bi&255, bZ, N+116, gs, bV)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+33)))
	if vD&64 != 0 {
		goto eK
	}
eL:
	vF = *(*int32)(unsafe.Add(a, uint32(N)+116))
	if vF != 0 {
		goto eM
	}
	l7 = 0
eN:
	m.StepsLeft = b - 1
	Fn14657(m, h, j, lZ, l6, bk, bj, 0, dO, base.B2i32(l7 == 0))
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
aI:
	if bm != 0 {
		goto eO
	}
eP:
	if dI != 0 {
		goto eQ
	}
eR:
	m.StepsLeft = b - 1
	Fn14600(m, f, bZ)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	if bn == 0 {
		goto eS
	}
	if an == 0 {
		aI = h
		b1 = dF
		b2 = an
		b3 = bh
		b4 = bV
		b5 = bj
		dQ = f
		b6 = N
		b7 = bl
		b8 = bW
		b9 = bm
		ca = aG
		goto m
	}
	m.StepsLeft = b - 1
	Fn14547(m, f, dK)
	a = m.M
	b = m.StepsLeft
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	vW = *(*int32)(unsafe.Add(a, uint32(f)+108))
	vX = *(*int32)(unsafe.Add(a, uint32(f)))
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(vX)+83)))
	if vY != 0 {
		goto eT
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ma = vZ + dJ*20
eU:
	*(*int32)(unsafe.Add(a, uint32(ma)+8)) = vW
	aI = h
	b1 = dF
	b2 = an
	b3 = bh
	b4 = bV
	b5 = bj
	dQ = f
	b6 = N
	b7 = bl
	b8 = bW
	b9 = bm
	ca = aG
	goto m
t:
	kw = c6 - c7
	if ab == kw {
		c9 = c8
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i6
	m.StepsLeft = b - 1
	Fn13985(m, c, 8799302, e+16)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = R
	F = y
	goto c
eV:
	c6 = kl
	c7 = 0
	c8 = az
	goto t
eW:
	m.StepsLeft = b - 1
	Fn14362(m, v, G)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	mb = t
	mc = r
	md = x
	me = 0
	mf = e
	gu = v
	mg = R
	mh = y
	goto a3
bd:
	cT = *(*int32)(unsafe.Add(a, uint32(t)+24))
	rB = *(*int32)(unsafe.Add(a, uint32(cT)))
	if rB != 1 {
		goto N
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+21)))
	if rC&64 == 0 {
		goto N
	}
	rD = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if rD != 0 {
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cT)+52))
	rE = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = rE
	bz = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	rF = *(*int32)(unsafe.Add(a, uint32(fk)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cT + 8
	m.StepsLeft = b - 1
	Fn14595(m, c, 0, 8870315, e+48)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if cS&255 == 0 {
		am = bz
		av = by
		aw = aO
		ax = aP
		ag = cU
		goto O
	}
	rI = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if cU != rI {
		am = bz
		av = by
		aw = aO
		ax = aP
		ag = cU
		goto O
	}
	jF = 1
	jG = bz - jF
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	am = bz
	av = bz
	aw = jG - base.B2i32(rJ == jF)
	ax = jG
	ag = cU
O:
	if cB != 0 {
		goto aJ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jL == 0 {
		goto eX
	}
	cW = jL
eY:
	jM = *(*int32)(unsafe.Add(a, uint32(cW)+108))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	if r5 != 1 {
		cY = 0
		goto P
	}
	jN = 0
	jO = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if jO == jN {
		cY = jN
		goto P
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = jO
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if r6 == r7 {
		cY = cX
		goto P
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cX)+24))
	if jP != 0 {
		cX = jP
		goto eZ
	}
	cY = 0
P:
	if 2 <= jM {
		goto e0
	}
e1:
	cZ = 0
Q:
	if cZ != 0 {
		goto aJ
	}
	j8 = am
	j9 = av
	ka = aw
	kb = ax
	kc = ag
	kd = 0
	goto bg
N:
	rK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jH = 1
	cV = rK + jH
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cV
	fl = 0
	jI = *(*int32)(unsafe.Add(a, uint32(u)+108))
	m.StepsLeft = b - 1
	rL = Fn14399(m, u, 11, cV, fl, jI+jH)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	mj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+164)) = mj
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = mj
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = cV
	rN = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+156)) = uint8(rN)
	if cS&255 != 0 {
		goto e2
	}
	jJ = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = jJ
	rO = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = rO
	m.StepsLeft = b - 1
	rP = Fn14480(m, c, t, e+156)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if rP != 0 {
		H = G
		z = t
		A = r
		B = x
		C = fl
		D = e
		w = v
		E = R
		F = y
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if rR != 0 {
		H = G
		z = t
		A = r
		B = x
		C = fl
		D = e
		w = v
		E = R
		F = y
		goto c
	}
	rS = *(*int32)(unsafe.Add(a, uint32(e)+168))
	m.StepsLeft = b - 1
	Fn14545(m, u, cV)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(u)+108))
	rV = *(*int32)(unsafe.Add(a, uint32(u)))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(rV)+83)))
	if rW != 0 {
		goto e4
	}
	rX = *(*int32)(unsafe.Add(a, uint32(u)+104))
	jK = rX + jI*20
e5:
	*(*int32)(unsafe.Add(a, uint32(jK)+8)) = rU
	rY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	am = rS
	av = by
	aw = aO
	ax = aP
	ag = rZ
	goto O
e2:
	jJ = by
	goto e3
e4:
	jK = 75670256
	goto e5
aJ:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if fo == 0 {
		goto e6
	}
	jW = fo - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jW)
	jX = c + 132
	jY = jW & 255
	jZ = *(*int32)(unsafe.Add(a, uint32(jX+jY<<2)))
	if jY != 0 {
		goto e7
	}
	sg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j0 = sg
	j1 = jZ
e8:
	j2 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j2
	bB = j2
	bC = j1
e9:
	m.StepsLeft = b - 1
	si = Fn14398(m, u, 119, ay, ag)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	sk = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	j5 = Fn14537(m, u, 12, sk)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sm = Fn14399(m, u, 98, am, ag, bC)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	so = Fn14398(m, u, 128, ay, bB)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sq = Fn14399(m, u, 129, ay, bC, bB)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14547(m, u, j5)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	st = *(*int32)(unsafe.Add(a, uint32(u)+108))
	su = *(*int32)(unsafe.Add(a, uint32(u)))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(su)+83)))
	if sv != 0 {
		goto fa
	}
	sw = *(*int32)(unsafe.Add(a, uint32(u)+104))
	j6 = sw + j5*20
fb:
	*(*int32)(unsafe.Add(a, uint32(j6)+8)) = st
	if bC == 0 {
		goto aK
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(fp) {
		goto aK
	}
	sx = fp + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(sx)
	*(*int32)(unsafe.Add(a, uint32(c+fp<<2)+132)) = bC
aK:
	if bB == 0 {
		bD = am
		bE = av
		bF = aw
		bG = ax
		bH = ay
		ab = ag
		bI = cC
		goto x
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(fq) {
		bD = am
		bE = av
		bF = aw
		bG = ax
		bH = ay
		ab = ag
		bI = cC
		goto x
	}
	sy = fq + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(sy)
	*(*int32)(unsafe.Add(a, uint32(c+fq<<2)+132)) = bB
	bD = am
	bE = av
	bF = aw
	bG = ax
	bH = ay
	ab = ag
	bI = cC
	goto x
eX:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if r0 == 0 {
		goto fc
	}
fd:
	m.StepsLeft = b - 1
	r3 = Fn14112(m, c)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	cW = r3
	goto eY
fc:
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	r2 = r1 | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(r2)
	goto fd
e0:
	r8 = *(*int32)(unsafe.Add(a, uint32(cW)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8)+83)))
	fm = 1
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r9 == 0 {
		goto ff
	}
	bA = 75670256
fg:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if jQ != 177 {
		goto fh
	}
	sd = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if sd != cY {
		goto j
	}
	cZ = 1
	goto Q
ff:
	sa = *(*int32)(unsafe.Add(a, uint32(cW)+104))
	bA = sa + fm*20
	goto fg
j:
	jU = fm + 1
	if jU != jM {
		fm = jU
		goto fe
	}
	goto e1
fi:
	jS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jS == 0 {
		goto j
	}
	fn = jS
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = *(*int32)(unsafe.Add(a, uint32(fn)+44))
	if se != jR {
		goto fk
	}
	cZ = 1
	goto Q
fh:
	if jQ != 113 {
		goto j
	}
	sb = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if sb != e3 {
		goto j
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	sc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if jR != sc {
		goto fi
	}
	cZ = 1
	goto Q
fk:
	jT = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	if jT != 0 {
		fn = jT
		goto fj
	}
	goto j
e7:
	j3 = 2
	j4 = fo - j3
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(j4)
	sh = *(*int32)(unsafe.Add(a, uint32(jX+j4&255<<(uint(j3)%32))))
	bB = sh
	bC = jZ
	goto e9
e6:
	sf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jV = sf + 1
	j0 = jV
	j1 = jV
	goto e8
fa:
	j6 = 75670256
	goto fb
be:
	sz = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	sA = Fn14541(m, e+116, y)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if sA != 0 {
		goto eW
	}
	j7 = sz
	goto bf
bh:
	sC = *(*int32)(unsafe.Add(a, uint32(k)+28))
	kf = sC & 98
	c0 = 0
	az = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if base.B2i32(kf == c0)|(base.B2i32(az < c0)|base.B2i32(az == c0)) == c0 {
		goto fl
	}
	kl = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if kf == 0 {
		goto eV
	}
	c1 = az
	c2 = kl
fm:
	aQ = base.I32_extend16_s(c2)
	if aQ <= 0 {
		goto fn
	}
	km = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c3 = 0
	if 4 <= uint32(c2&65535) {
		goto fo
	}
	kp = c3
	kq = c3
fp:
	kr = kp
	fu = kq*12 + km + 10
	ks = aQ & 3
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	kt = kr + base.B2i32(sK&98 != 0)
	ku = ks - 1
	if ku != 0 {
		kr = kt
		fu = fu + 12
		ks = ku
		goto fq
	}
	c6 = aQ
	c7 = kt
	c8 = c1
	goto t
fl:
	sD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kg = az + 1
	fr = sD + az*12 - 2
	kh = az
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	ki = kh - base.B2i32(sE&98 != 0)
	kj = 1
	kk = kg - kj
	if uint32(kj) < uint32(kk) {
		kg = kk
		fr = fr - 12
		kh = ki
		goto fr
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	c1 = ki
	c2 = sF
	goto fm
fn:
	c6 = aQ
	c7 = 0
	c8 = c1
	goto t
fo:
	kn = c3
	aR = km + 46
	ko = c3
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(aR-36))))
	c4 = 98
	c5 = 0
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(aR-24))))
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(aR-12))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fs = kn + base.B2i32(sG&c4 != c5) + base.B2i32(sH&c4 != c5) + base.B2i32(sI&c4 != c5) + base.B2i32(sJ&c4 != c5)
	ft = ko + 4
	if aQ&32764 != ft {
		kn = fs
		aR = aR + 48
		ko = ft
		goto fs
	}
	if c2&3 == 0 {
		c6 = aQ
		c7 = fs
		c8 = c1
		goto t
	}
	kp = fs
	kq = ft
	goto fp
d3:
	kx = 0
	m.StepsLeft = b - 1
	aA = Fn14640(m, c, k, 114, kx, -1, kx, e+188, e+184)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bJ = Fn13946(m, v, base.I64_extend_i32_u(aA<<2+8))
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	if bJ == 0 {
		goto ft
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aA <= 0 {
		goto fu
	}
	ky = k + 8
	kz = 0
	if aA != 1 {
		goto fv
	}
	kJ = ky
	kK = fw
	kL = kz
fw:
	kM = kK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kM
	*(*int32)(unsafe.Add(a, uint32(bJ+kL<<2))) = kM
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s2 = *(*int32)(unsafe.Add(a, uint32(kJ)))
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(s2)+52)))
	kN = s1 + s3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kN
	fy = kN
	fz = aA
aL:
	kO = fy + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kO
	*(*int32)(unsafe.Add(a, uint32(bJ+fz<<2))) = kO
	aU = bJ
	goto d4
ft:
	H = G
	z = t
	A = r
	B = x
	C = 0
	D = e
	w = v
	E = R
	F = y
	goto c
fu:
	fy = fw
	fz = 0
	goto aL
fv:
	kA = ky
	da = bJ
	kB = fw
	kC = kz
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 1
	kE = kB + kD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kE
	*(*int32)(unsafe.Add(a, uint32(da))) = kE
	sX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kF = *(*int32)(unsafe.Add(a, uint32(kA)))
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(kF)+52)))
	kG = sX + sY + kD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kG
	*(*int32)(unsafe.Add(a, uint32(da+4))) = kG
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kH = *(*int32)(unsafe.Add(a, uint32(kF)+20))
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(kH)+52)))
	db = sZ + s0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = db
	kI = kH + 20
	fx = kC + 2
	if aA&2147483646 != fx {
		kA = kI
		da = da + 8
		kB = db
		kC = fx
		goto fx
	}
	if aA&1 == 0 {
		fy = db
		fz = aA
		goto aL
	}
	kJ = kI
	kK = db
	kL = fx
	goto fw
d5:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	switch s4 - 1 {
	case 0:
		goto fy
	case 1:
		goto fz
	default:
	}
	fA = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = 0
	s8 = m.G0
	dd = s8 - 16
	m.G0 = dd
	if fA == dc {
		df = dc
		goto R
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fA)))
	if kP <= 0 {
		df = dc
		goto R
	}
	kQ = kP
	de = fA + 16
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(de+1))))
	if s9&32 == 0 {
		goto fB
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if kS == 3 {
		goto fC
	}
	kT = 8847988
fD:
	if kS != 0 {
		goto fE
	}
	kU = 8847443
fF:
	*(*int32)(unsafe.Add(a, uint32(dd))) = kU
	m.StepsLeft = b - 1
	Fn13985(m, c, 8528653, dd)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	df = 1
R:
	m.G0 = dd + 16
	if df != 0 {
		H = G
		z = t
		A = r
		B = x
		C = aU
		D = e
		w = v
		E = R
		F = y
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = kV
	tb = *(*int32)(unsafe.Add(a, uint32(e)+184))
	ah = c
	ac = G
	aV = t
	aW = r
	aX = e2
	aB = x
	V = x
	aY = k
	aZ = bD
	a0 = aU
	a1 = u
	a2 = e
	aC = bE
	a3 = bF
	a4 = c9
	a5 = v
	a6 = bG
	a7 = bH
	a8 = R
	a9 = ab
	ba = aT
	bb = y
	bc = cB
	bd = i1
	be = bI
	bf = cD
	bg = e4
	aD = kV
	aE = tb
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = ac
	tc = *(*int32)(unsafe.Add(a, uint32(V)))
	if tc != 0 {
		goto fH
	}
	fN = ah
	fO = ac
	fP = aV
	fQ = aW
	fR = aX
	fS = aB
	lj = V
	fT = aY
	fU = aZ
	fV = a0
	fW = a1
	fX = a2
	fY = aC
	fZ = a3
	f0 = a4
	f1 = a5
	f2 = a6
	f3 = a7
	f4 = a8
	f5 = a9
	f6 = ba
	f7 = bb
	f8 = bc
	f9 = bd
	ga = be
	gb = bf
	gc = bg
	lk = aD
	ll = aE
fI:
	lm = *(*int32)(unsafe.Add(a, uint32(lj)+16))
	if lm != 0 {
		ah = fN
		ac = fO
		aV = fP
		aW = fQ
		aX = fR
		aB = fS
		V = lm
		aY = fT
		aZ = fU
		a0 = fV
		a1 = fW
		a2 = fX
		aC = fY
		a3 = fZ
		a4 = f0
		a5 = f1
		a6 = f2
		a7 = f3
		a8 = f4
		a9 = f5
		ba = f6
		bb = f7
		bc = f8
		bd = f9
		be = ga
		bf = gb
		bg = gc
		aD = lk
		aE = ll
		goto fG
	}
	h = fN
	dF = fO
	an = fP
	bh = fQ
	bi = fR
	bV = fS
	j = fT
	dG = fU
	bj = fV
	f = fW
	N = fX
	dH = fY
	bk = fZ
	ad = f0
	bl = f1
	O = f2
	aF = f3
	bW = f4
	ln = f5
	bm = f6
	aG = f7
	dI = f8
	bX = f9
	bn = ga
	gd = gb
	lo = gc
	goto d6
fz:
	m.StepsLeft = b - 1
	Fn13985(m, c, 8418379, 0)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = aU
	D = e
	w = v
	E = R
	F = y
	goto c
fy:
	s5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s5
	m.StepsLeft = b - 1
	Fn13985(m, c, 9047427, e)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	H = G
	z = t
	A = r
	B = x
	C = aU
	D = e
	w = v
	E = R
	F = y
	goto c
fB:
	kR = kQ - 1
	if kR != 0 {
		kQ = kR
		de = de + 16
		goto fA
	}
	df = dc
	goto R
fC:
	kT = 8847443
	goto fD
fE:
	kU = kT
	goto fF
fH:
	kW = 0
	td = m.G0
	i = td - 192
	m.G0 = i
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(i)+164)) = gx
	*(*int64)(unsafe.Add(a, uint32(i)+172)) = gx
	*(*int64)(unsafe.Add(a, uint32(i)+180)) = gx
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = kW
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = ah
	fB = i + 100
	Z = V
	dg = kW
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if kX != 0 {
		goto fK
	}
fL:
	dk = ah
	bM = ac
	bN = aV
	bO = aW
	dl = aX
	bP = aB
	dm = V
	dn = aY
	do = aZ
	bQ = a0
	dp = a1
	bR = a2
	dq = aC
	dr = a3
	ds = a4
	bS = a5
	dt = a6
	du = a7
	bT = a8
	dv = a9
	dw = ba
	bU = bb
	dx = bc
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = 0
	dD = aD
	dE = aE
S:
	m.G0 = i + 192
	if dC != 0 {
		H = bM
		z = bN
		A = bO
		B = bP
		C = bQ
		D = bR
		w = bS
		E = bT
		F = bU
		goto c
	}
	fN = dk
	fO = bM
	fP = bN
	fQ = bO
	fR = dl
	fS = bP
	lj = dm
	fT = dn
	fU = do
	fV = bQ
	fW = dp
	fX = bR
	fY = dq
	fZ = dr
	f0 = ds
	f1 = bS
	f2 = dt
	f3 = du
	f4 = bT
	f5 = dv
	f6 = dw
	f7 = bU
	f8 = dx
	f9 = dy
	ga = dz
	gb = dA
	gc = dB
	lk = dD
	ll = dE
	goto fI
fK:
	fC = 1
	kY = i + 156
	m.StepsLeft = b - 1
	te = Fn14541(m, kY, kX)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if te != 0 {
		dk = ah
		bM = ac
		bN = aV
		bO = aW
		dl = aX
		bP = aB
		dm = V
		dn = aY
		do = aZ
		bQ = a0
		dp = a1
		bR = a2
		dq = aC
		dr = a3
		ds = a4
		bS = a5
		dt = a6
		du = a7
		bT = a8
		dv = a9
		dw = ba
		bU = bb
		dx = bc
		dy = bd
		dz = be
		dA = bf
		dB = bg
		dC = fC
		dD = aD
		dE = aE
		goto S
	}
	tg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.StepsLeft = b - 1
	th = Fn14542(m, kY, tg)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	if th != 0 {
		dk = ah
		bM = ac
		bN = aV
		bO = aW
		dl = aX
		bP = aB
		dm = V
		dn = aY
		do = aZ
		bQ = a0
		dp = a1
		bR = a2
		dq = aC
		dr = a3
		ds = a4
		bS = a5
		dt = a6
		du = a7
		bT = a8
		dv = a9
		dw = ba
		bU = bb
		dx = bc
		dy = bd
		dz = be
		dA = bf
		dB = bg
		dC = fC
		dD = aD
		dE = aE
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+28)))
	if tj&128 != 0 {
		goto T
	}
	tk = *(*int32)(unsafe.Add(a, uint32(di)))
	if tk != 1 {
		goto T
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	if tl != 168 {
		goto T
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(k0)+32)))
	if tm == 65535 {
		goto aM
	}
T:
	k1 = 0
	base.MemoryFill(m, i+48, k1, int32(104))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = dh
	tn = 168
	*(*uint8)(unsafe.Add(a, uint32(i)+100)) = uint8(tn)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fB
	to = 114
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(to)
	k2 = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	if k2 == k1 {
		goto U
	}
	k3 = di + 8
	L = k2
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+54)))
	if tp == 0 {
		goto f
	}
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+50)))
	tq = *(*int32)(unsafe.Add(a, uint32(di)))
	if k4 != tq {
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if k5 != 0 {
		goto fN
	}
	ai = k4
fO:
	if ai == 0 {
		goto fP
	}
	bK = 0
	mk = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tu = *(*int32)(unsafe.Add(a, uint32(L)+32))
	tv = *(*int32)(unsafe.Add(a, uint32(tu+bK<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(tw+bK<<1))))
	if k7 == 65534 {
		goto fR
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+132)) = uint16(k7)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fB
	fE = i + 48
aN:
	ml = 0
	fF = k3
	k8 = 0
	dV = ml
	dW = ml
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.StepsLeft = b - 1
	tA = Fn14712(m, 0, tz, fE, dh)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if 1 < uint32(tA) {
		dj = k8
		dX = dW
		goto aO
	}
	k9 = 1
	if 63 < uint64(dV) {
		dj = k9
		dX = dW
		goto aO
	}
	dj = k9
	dX = int64(1)<<(uint(dV)%64) | dW
aO:
	mm = dV + 1
	if base.I64_extend_i32_u(ai) != mm {
		fF = fF + 16
		k8 = dj
		dV = mm
		dW = dX
		goto fS
	}
	if dj == 0 {
		goto f
	}
	mn = mk | dX
	la = bK + 1
	if la != ai {
		bK = la
		mk = mn
		goto fQ
	}
	mo = mn
fT:
	gy = -1
	if 64 <= uint32(ai) {
		goto fU
	}
	mp = gy<<(uint(base.I64_extend_i32_u(ai))%64) ^ gy
fV:
	if mo != mp {
		goto f
	}
	if 65 <= uint32(ai) {
		goto fW
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = L
	bL = aB
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if tK == 0 {
		goto aP
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	if tL == L {
		goto aP
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if lf != 0 {
		bL = lf
		goto fY
	}
fZ:
	tM = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+21)) = uint8(tM)
U:
	tN = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if tN != 0 {
		goto aM
	}
	if dg != 0 {
		goto aQ
	}
	tO = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if tO != 0 {
		goto aQ
	}
	tP = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(tP)
f0:
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 32
	m.StepsLeft = b - 1
	Fn13985(m, ah, 8441947, i)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	dk = ah
	bM = ac
	bN = aV
	bO = aW
	dl = aX
	bP = aB
	dm = V
	dn = aY
	do = aZ
	bQ = a0
	dp = a1
	bR = a2
	dq = aC
	dr = a3
	ds = a4
	bS = a5
	dt = a6
	du = a7
	bT = a8
	dv = a9
	dw = ba
	bU = bb
	dx = bc
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = fC
	dD = aD
	dE = aE
	goto S
aM:
	li = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if li != 0 {
		Z = li
		dg = dg + 1
		goto fJ
	}
	goto fL
f:
	lg = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if lg != 0 {
		L = lg
		goto fM
	}
	goto U
fN:
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if k6 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tr = Fn14712(m, ah, k6, k5, dh)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	if tr != 0 {
		goto f
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(L)+50)))
	ai = tt
	goto fO
fP:
	mo = 0
	goto fT
fR:
	tx = *(*int32)(unsafe.Add(a, uint32(L)+40))
	fD = *(*int32)(unsafe.Add(a, uint32(tx+bK<<4)+8))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if ty == 114 {
		fE = fD
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fD
	fE = i + 48
	goto aN
fU:
	mp = gy
	goto fV
fW:
	fG = 64
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(k3+fG<<4)))
	lb = 0
	fH = lb
	fI = ai
	fJ = 8
	fK = lb
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(L)+32))
	tE = *(*int32)(unsafe.Add(a, uint32(tD+fK)))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(tF+fH))))
	if lc == 65534 {
		goto f3
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+132)) = uint16(lc)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fB
	fM = i + 48
aR:
	m.StepsLeft = b - 1
	tI = Fn14712(m, 0, tC, fM, dh)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if 2 <= uint32(tI) {
		goto f4
	}
	if fI == 0 {
		goto f
	}
	le = fG + 1
	if le != ai {
		fG = le
		goto f1
	}
	goto fX
f3:
	tG = *(*int32)(unsafe.Add(a, uint32(L)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(tG+fJ)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if tH == 114 {
		fM = fL
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = fL
	fM = i + 48
	goto aR
f4:
	ld = fI - 1
	if ld != 0 {
		fH = fH + 2
		fI = ld
		fJ = fJ + 16
		fK = fK + 4
		goto f2
	}
	goto f
f5:
	if bL == Z {
		goto U
	}
	goto fZ
aP:
	goto f5
aQ:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dg + 1
	lh = 16
	m.StepsLeft = b - 1
	tQ = Fn13952(m, lh, i+32, 9056048, i+lh)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto f0
d7:
	m.StepsLeft = b - 1
	tT = Fn14537(m, f, 35, aF)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	tV = *(*int32)(unsafe.Add(a, uint32(f)+108))
	dJ = tT
	dK = tV
	goto aH
d8:
	lp = 0
	dJ = lp
	dK = lp
	goto aH
d9:
	m.StepsLeft = b - 1
	tY = Fn14398(m, f, 81, dG+ad, O)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	goto ea
eb:
	lD = ls & 1
	lE = lt
	goto en
ed:
	m.StepsLeft = b - 1
	t1 = Fn14537(m, f, 77, q)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	W = q
	X = aH
	goto d
ef:
	if ln == 0 {
		goto f6
	}
	bo = aH
	dN = dL - aH
	goto ei
ee:
	bY = aH + 1
	if gg&32 != 0 {
		goto f7
	}
	if gg&64 != 0 {
		goto f8
	}
	if bh != 0 {
		gh = bY
		goto eg
	}
	m.StepsLeft = b - 1
	t6 = Fn14660(m, j, dM, h)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14661(m, h, t6, q)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	W = q
	X = bY
	goto d
f7:
	W = q - 1
	X = bY
	goto d
f8:
	if lu == 0 {
		W = q
		X = bY
		goto d
	}
	m.StepsLeft = b - 1
	t4 = Fn14537(m, f, 77, q)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	W = q
	X = bY
	goto d
eh:
	m.StepsLeft = b - 1
	t9 = Fn14660(m, j, dM, h)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14661(m, h, t9, q)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	W = q
	X = gh
	goto d
f6:
	m.StepsLeft = b - 1
	uc = Fn14660(m, j, dM, h)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14661(m, h, uc, q)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	W = q
	X = aH
	goto d
ej:
	m.StepsLeft = b - 1
	uf = Fn14399(m, f, 95, aF, dN, q)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	W = q
	X = bo
	goto d
ek:
	if dG == dH {
		W = q
		X = bo
		goto d
	}
	m.StepsLeft = b - 1
	uh = Fn14398(m, f, 82, dG+dN, q)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	W = q
	X = bo
	goto d
el:
	lz = 81
	goto em
eo:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if lG != 0 {
		lI = lG - 1
		*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(lI)
		up = *(*int32)(unsafe.Add(a, uint32(h+lI&255<<2)+132))
		P = up
		goto L
	}
	uo = *(*int32)(unsafe.Add(a, uint32(h)+48))
	lH = uo + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = lH
	P = lH
	goto L
ep:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = lJ - b0
	lK = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = lK + b0
	P = lK
	goto L
eq:
	m.StepsLeft = b - 1
	uq = Fn14398(m, f, 72, -1, P)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	goto ex
er:
	m.StepsLeft = b - 1
	us = Fn14399(m, f, 95, aF, ad, P)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto es
et:
	lM = 75670256
	goto eu
ev:
	gi = lN
	goto ew
ey:
	m.StepsLeft = b - 1
	Fn14652(m, h, gk, j)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn14546(m, f, j, gk)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	goto eB
eC:
	if P == 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if 7 < uint32(gm) {
		goto i
	}
	uQ = gm + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(uQ)
	*(*int32)(unsafe.Add(a, uint32(h+gm<<2)+132)) = P
	goto i
eD:
	m.StepsLeft = b - 1
	uT = Fn14398(m, f, 76, 0, bk)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	goto eE
eF:
	if bn == 0 {
		goto f9
	}
	if an != 0 {
		goto V
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aG+ad<<4)+8))
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	if uX != 122 {
		goto aS
	}
	lP = 1
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if uY == lP {
		goto aS
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(N)+188))
	m.StepsLeft = b - 1
	u0 = Fn14399(m, f, 128, uZ, O, bX)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	dO = lP
	goto M
V:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if u3 != 1 {
		goto ga
	}
	vd = *(*int32)(unsafe.Add(a, uint32(f)+108))
	m.StepsLeft = b - 1
	ve = Fn14398(m, f, 51, O, vd+2)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
gb:
	m.StepsLeft = b - 1
	vg = Fn14537(m, f, 13, O)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if lR != 0 {
		goto gc
	}
	gn = h
gd:
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(gn)+27)))
	vj = vi | 2
	*(*uint16)(unsafe.Add(a, uint32(gn)+27)) = uint16(vj)
	dO = 0
	goto M
f9:
	m.StepsLeft = b - 1
	uV = Fn14399(m, f, 95, aF, ad, O)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	goto V
aS:
	m.StepsLeft = b - 1
	Fn14531(m, h, lO, O)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	goto V
ga:
	m.StepsLeft = b - 1
	u4 = Fn14537(m, f, 52, O)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(N)+188))
	m.StepsLeft = b - 1
	u7 = Fn14399(m, f, 128, u6, O, bX)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	va = *(*int32)(unsafe.Add(a, uint32(f)))
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(va)+83)))
	if vb != 0 {
		goto ge
	}
	vc = *(*int32)(unsafe.Add(a, uint32(f)+104))
	lQ = vc + u4*20
gf:
	*(*int32)(unsafe.Add(a, uint32(lQ)+8)) = u9
	goto gb
ge:
	lQ = 75670256
	goto gf
gc:
	gn = lR
	goto gd
eG:
	lT = 0
	m.StepsLeft = b - 1
	vl = Fn14398(m, f, 76, lT, O)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	dO = lT
	goto M
eH:
	m.StepsLeft = b - 1
	Fn14652(m, h, O+1, j)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	goto eI
eJ:
	gp = 0
	lU = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if lU == gp {
		gq = gp
		goto aT
	}
	dP = lU
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vu = *(*int32)(unsafe.Add(a, uint32(dP)))
	if bl == vu {
		goto gh
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dP)+24))
	if lV != 0 {
		dP = lV
		goto gg
	}
	gq = gp
aT:
	m.StepsLeft = b - 1
	Fn14642(m, h, j)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	vw = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	m.StepsLeft = b - 1
	vx = Fn14529(m, f, 7, 1, vw+2, bk, gq, -12)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < lW {
		goto gi
	}
gj:
	lY = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if lY != 0 {
		goto gk
	}
	gr = h
gl:
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+27)))
	vB = vA | 2
	*(*uint16)(unsafe.Add(a, uint32(gr)+27)) = uint16(vB)
	goto aI
gh:
	gq = dP
	goto aT
gi:
	vz = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bi == 11 {
		goto gm
	}
	lX = bi
gn:
	*(*uint16)(unsafe.Add(a, uint32(vz+lW*20-18))) = uint16(lX)
	goto gj
gm:
	lX = 2
	goto gn
gk:
	gr = lY
	goto gl
eK:
	gt = 0
	m.StepsLeft = b - 1
	Fn14655(m, h, j, gt, bk, gt, gt)
	a = m.M
	b = m.StepsLeft
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	goto eL
eM:
	vG = *(*int32)(unsafe.Add(a, uint32(f)+228))
	l7 = vG
	goto eN
eO:
	m.StepsLeft = b - 1
	vI = Fn14398(m, f, 87, bm, 1)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	goto eP
eQ:
	l8 = 2
	vK = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	m.StepsLeft = b - 1
	Fn14653(m, h, dI, 128, 0, l8, j, dH-vK-l8, bi, bZ)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	goto eR
eS:
	m.StepsLeft = b - 1
	vN = Fn14398(m, f, 39, aF, dK)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	vP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	vQ = *(*int32)(unsafe.Add(a, uint32(f)))
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(vQ)+83)))
	if vR != 0 {
		goto gp
	}
	vS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	l9 = vS + dJ*20
gq:
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = vP
	m.StepsLeft = b - 1
	vT = Fn14537(m, f, 123, aF)
	a = m.M
	b = m.StepsLeft
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	aI = h
	b1 = dF
	b2 = an
	b3 = bh
	b4 = bV
	b5 = bj
	dQ = f
	b6 = N
	b7 = bl
	b8 = bW
	b9 = bm
	ca = aG
	goto m
gp:
	l9 = 75670256
	goto gq
eT:
	ma = 75670256
	goto eU
a4:
	m.StepsLeft = b - 1
	Fn14463(m, p, dT)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn14363(m, p, dR, 1)
	a = m.M
	b = m.StepsLeft
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	goto a7
Z:
	wh = *(*int32)(unsafe.Add(a, _consts[29]))
	if wh != 0 {
		goto gr
	}
gs:
	wp = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[wp].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	goto g
aa:
	wf = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if wf == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn13926(m, p, T)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	goto g
a8:
	wc = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(T))) = wc
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = T
	goto g
gr:
	wi = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	wj = m.T0[wi].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	wl = 75669840
	wm = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = wm - wj
	wn = 75669876
	wo = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = wo - 1
	goto gs
ab:
	ww = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if ww != 0 {
		goto gt
	}
	wy = *(*int32)(unsafe.Add(a, _consts[29]))
	if wy != 0 {
		goto gu
	}
gv:
	wG = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[wG].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	goto l
a9:
	wt = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(S))) = wt
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = S
	goto l
gt:
	m.StepsLeft = b - 1
	Fn13926(m, p, S)
	a = m.M
	b = m.StepsLeft
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	goto l
gu:
	wz = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	wA = m.T0[wz].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
	wC = 75669840
	wD = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = wD - wA
	wE = 75669876
	wF = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = wF - 1
	goto gv
}
func Fn20904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, ks, u1, kt, u2, ku, u3, u4, kv, u5, kw, u6, kx, fI, fJ, fK int32
	var ky, kz, fL, fM, av, cL, bt, kA, fN, kB, fO, kC, kD, kE, kF, kG int32
	var fP, kH, u7, u8, u9, fQ, fR, fS, fT, bu, va, vb, fU, fV, fW, cM int32
	var fX, fY, kI, fZ, f0, kJ, aX, cN, bv, kK, kL, kM, cO, cP, f1, cQ int32
	var cR, kN, f2, kO, cS, f3, kP, kQ, f4, kR, f5, f6, cT, kS, f7, f8 int32
	var f9, kT, ga, kU, kV, vc, aY, aE, kW, kX, gb, bw, bx, cU, cV, cW int32
	var kY, kZ, gc, vd, k0, k1, aZ, by, k2, gd, ve, k3, k4, cX, bz, k5 int32
	var ge, k6, cY, cZ, k7, vf, vg, k8, aF, k9, gf, c0, la, aG, c1, vh int32
	var lb, c2, lc, w, E, a0, vi, gg, F, vj, gh, vk, vl, vm, ld, c3 int32
	var vn, le, gi, vo, lf, vp, vq, bA, lg, lh, G, H, li, gj, gk, lj int32
	var vr, lk, ll, c4, lm, ln, vs, lo, c5, lp, c6, vt, vu, gl, lq, bB int32
	var lr, ls, gm, gn, gp, c7, gq, bC, lt, gr, vv, gs, c8, vw, lu, lv int32
	var lw, vx, vy, gt, gu, lx, vz, gv, c9, vA, ly, lz, da, lA, lB, lC int32
	var lD, db, dc, gw, dd, de, lE, gx, lF, df, gy, lG, lH, gz, lI, gA int32
	var gB, dg, lJ, gC, gD, gE, lK, gF, lL, lM, vB, a1, lN, gG, dh, lO int32
	var aH, gH, vC, lP, di, lQ, x, I, a2, vD, gI, J, vE, gJ, vF, vG int32
	var vH, lR, dj, vI, lS, gK, vJ, lT, vK, vL, bD, lU, lV, K, L, lW int32
	var gL, gM, lX, vM, lY, lZ, dk, l4, l5, vN, l6, gN, l7, dl, vO, vP int32
	var vQ, bE, l8, l9, gO, gP, gQ, dm, gR, bF, ma, gS, vR, mb, dn, vS int32
	var mc, do, md, me, mf, mg, dp, dq, gT, dr, ds, mh, gU, mi, dt, gV int32
	var mj, mk, gW, ml, gX, gY, du, mm, gZ, g0, g1, mn, g2, mo, mp, vT int32
	var a3, mq, g3, a4, mr, bG, g4, vU, ms, dv, mt, y, N, a5, vV, g5 int32
	var O, vW, g6, vX, vY, vZ, mu, dw, v0, mv, g7, v1, mw, v2, v3, bH int32
	var mx, my, P, Q, mz, g8, g9, v4, mA, mB, mC, dx, mD, mE, v5, mF int32
	var ha, mG, dy, v6, v7, v8, bI, mH, mI, hb, hc, hd, dz, bJ, he, mJ int32
	var hf, v9, mK, dA, wa, mL, mM, wb, mN, wc, bK, bL, bM, mO, dB, wd int32
	var mP, mQ, hg, mR, dC, we, mS, mT, hh, dD, mU, wf, mV, mW, hi, dE int32
	var mX, wg, mY, mZ, aI, aJ, aK, aL, hj, wh, wi, wj, hk, wk, wl, wm int32
	var wn, wo, aw, m0, m1, wp, wq, hl, m2, dF, wr, m3, ws, wt, m4, wu int32
	var m5, wv, hm, m6, dG, ww, m7, wx, wy, m8, m9, na, wz, wA, hn, nb int32
	var dH, wB, nc, wC, wD, nd, wE, ne, wF, ho, nf, dI, wG, ng, wH, wI int32
	var nh, ac, wJ, wK, wL, hp, ni, aM, hq, nj, nk, wM, wN, nl, nm, nn int32
	var a6, ax, no, dJ, dK, hr, np, nq, hs, wO, wP, ht, nr, ns, nt, a7 int32
	var aN, wQ, a8, a9, nu, wR, nv, nw, nx, ay, R, ad, ny, wS, nz, bN int32
	var z, c, A, B, ba, i, u, C, nA, hu, dL, dM, j, wT, ae, nB int32
	var wU, wV, wW, wX, wY, nC, S, bb, bO, dN, hv, hw, nD, t, nE, nF int32
	var wZ, w0, w1, nG, bP, nH, nI, w2, nJ, nK, nL, nM, w3, nN, w4, nO int32
	var nP, nQ, nR, nS, bQ, hx, w5, nT, aO, dO, nU, nV, hy, bR, w6, nW int32
	var k, dP, dQ, nX, bS, nY, nZ, n0, n1, n2, dR, n3, n4, n5, dS, w7 int32
	var bT, w8, hz, n6, dT, hA, n7, n8, n9, oa, ob, oc, od, bU, oe, of int32
	var og, oh, oi, hB, oj, ok, ol, om, af, w9, hC, on, oo, op, oq, hD int32
	var or, os, ot, bc, xa, xb, hE, xc, hF, ou, hG, T, ov, ow, hH, xd int32
	var ox, bV, oy, bW, dU, oz, oA, r, ag, v, dV, aP, l, xe, oB, xf int32
	var oC, aQ, oD, dW, xg, dX, hI, bX, xh, oE, e, dY, dZ, oF, bY, oG int32
	var oH, oI, oJ, oK, d0, oL, oM, oN, d1, xi, bZ, xj, hJ, oO, d2, hK int32
	var oP, oQ, oR, oS, oT, oU, oV, b0, oW, oX, oY, oZ, o0, U, o1, o2 int32
	var o3, o4, o5, o6, o7, o8, ah, xk, hL, o9, pa, pb, pc, hM, pd, pe int32
	var pf, bd, xl, xm, hN, xn, hO, pg, hP, n, ph, pi, hQ, xo, be, xp int32
	var s, d3, xq, d4, hR, b1, xr, pj, f, d5, d6, pk, b2, pl, pm, pn int32
	var po, pp, d7, pq, pr, ps, d8, xs, b3, xt, hS, pt, d9, hT, pu, pv int32
	var pw, px, py, pz, pA, b4, pB, pC, pD, pE, pF, V, pG, pH, pI, pJ int32
	var pK, pL, pM, pN, ai, xu, hU, pO, pP, pQ, pR, hV, pS, pT, pU, b5 int32
	var xv, xw, hW, xx, hX, pV, hY, o, pW, pX, az, pY, xy, hZ, pZ, xz int32
	var p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, xA, qb, h0, qc, qd int32
	var ea, xB, eb, h1, b6, xC, qe, g, ec, ed, qf, b7, qg, qh, qi, qj int32
	var qk, ee, ql, qm, qn, ef, xD, b8, xE, h2, qo, eg, h3, qp, qq, qr int32
	var qs, qt, qu, qv, b9, qw, qx, qy, qz, qA, W, qB, qC, qD, qE, qF int32
	var qG, qH, qI, aj, xF, h4, qJ, qK, qL, qM, h5, qN, qO, qP, bf, xG int32
	var xH, h6, xI, h7, qQ, h8, p, qR, qS, h9, xJ, xK, xL, ak, eh, qT int32
	var ei, ia, ca, xM, qU, h, ej, ek, qV, cb, qW, qX, qY, qZ, q0, el int32
	var q1, q2, q3, em, xN, cc, xO, ib, q4, en, ic, q5, q6, q7, q8, q9 int32
	var ra, rb, cd, rc, rd, re, rf, rg, X, rh, ri, rj, rk, rl, rm, rn int32
	var ro, al, xP, id, rp, rq, rr, rs, ie, rt, ru, rv, ce, xQ, xR, ig int32
	var xS, ih, rw, ii, q, rx, ry, D, xT, rz, cf, rA, xU, rB, rC, rD int32
	var rE, rF, rG, rH, rI, rJ, ij, rK, rL, rM, rN, rO, rP, rQ, rR, rS int32
	var rT, rU, ik, rV, rW, rX, rY, xV, xW, xX, eo, rZ, r0, xY, r1, r2 int32
	var Y, Z, r3, r4, il, im, r5, r6, in, r7, xZ, x0, bg, x1, r8, r9 int32
	var x2, x3, x4, sa, io, bh, x5, x6, x7, x8, x9, ya, yb, ip, d, iq int32
	var aA, ir, cg, sb, sc, ch, sd, se, yc, ci, sf, yd, ep, ye, eq, is int32
	var sg, yf, er, yg, es, it, et, cj, sh, yh, eu, yi, ev, ew, si, yj int32
	var ex, yk, ey, ez, iu, iv, iw, eA, eB, eC, ix, ck, sj, yl, eD, ym int32
	var eE, iy, sk, yn, eF, yo, eG, iz, sl, iA, iB, sm, yp, yq, sn, aR int32
	var so, yr, cl, iC, ys, iD, sp, iE, yt, iF, yu, iG, eH, eI, yv, iH int32
	var iI, sq, iJ, sr, ss, st, yw, yx, yy, yz, eJ, am, an, iK, yA, cm int32
	var su, yB, sv, sw, aS, yC, iL, sx, yD, yE, sy, sz, ao, sA, sB, eK int32
	var iM, sC, cn, sD, yF, yG, sE, co, yH, yI, sF, cp, sG, yJ, yK, sH int32
	var cq, yL, yM, sI, sJ, yN, sK, yO, sL, iN, iO, iP, sM, sN, iQ, iR int32
	var eL, sO, sP, eM, cr, bi, iS, aT, sQ, sR, sS, yP, yQ, yR, iT, iU int32
	var iV, iW, cs, yS, yT, iX, iY, iZ, eN, i0, i1, sT, i2, i3, sU, aB int32
	var sV, sW, ap, sX, sY, eO, ct, sZ, s0, s1, eP, eQ, i4, eR, eS, s2 int32
	var i5, s3, eT, i6, s4, s5, i7, s6, i8, i9, eU, s7, ja, jb, jc, s8 int32
	var jd, s9, ta, yU, bj, aU, tb, je, cu, cv, eV, eW, eX, tc, td, jf int32
	var yV, te, tf, bk, cw, tg, jg, yW, th, ti, eY, cx, tj, jh, yX, yY int32
	var tk, eZ, ji, e0, e1, tl, e2, jj, tm, e3, jk, tn, to, jl, tp, e4 int32
	var jm, jn, tq, tr, ts, e5, tt, yZ, e6, tu, e7, tv, y0, y1, tw, bl int32
	var bm, cy, aq, jo, tx, ty, jp, jq, jr, e8, js, e9, y2, y3, fa, fb int32
	var tz, fc, fd, jt, aC, tA, tB, tC, tD, ju, jv, jw, jx, cz, cA, cB int32
	var cC, tE, aV, tF, jy, aW, bn, jz, jA, jB, bo, jC, y4, jD, y5, tG int32
	var tH, tI, fe, tJ, tK, tL, tM, jE, jF, jG, tN, tO, tP, ff, fg, fh int32
	var fi, jH, tQ, jI, tR, fj, jJ, tS, tT, jK, tU, jL, jM, fk, tV, jN int32
	var jO, jP, tW, jQ, tX, tY, y6, fl, tZ, y7, y8, fm, t0, t1, y9, cD int32
	var t2, jR, t3, t4, jS, t5, t6, jT, jU, t7, za, jV, fn, zb, t8, t9 int32
	var jW, jX, ua, zc, jY, fo, zd, ub, uc, bp, ud, fp, fq, fr, fs, jZ int32
	var ft, fu, ue, j0, uf, fv, j1, ug, uh, j2, ui, fw, j3, cE, uj, uk int32
	var ul, j4, um, ze, bq, un, uo, up, j5, j6, j7, fx, j8, fy, zf, zg int32
	var fz, fA, uq, fB, fC, j9, aD, ur, us, ut, uu, ka, kb, kc, kd, cF int32
	var cG, cH, cI, uv, uw, cJ, zh, cK, ke, kf, br, kg, zi, kh, zj, ux int32
	var uy, uz, fD, uA, uB, uC, zk, ki, uD, uE, kj, uF, zl, kk, kl, zm int32
	var uG, km, fE, zn, uH, uI, ar, aa, ab, as, at, au, uJ, kn, ko, uK int32
	var uL, zo, zp, fF, kp, kq, uM, uN, uO, uP, uQ, uR, fG int32
	var zq, uS, kr, uT, uU, uV, uW, fH, uX, uY, uZ, u0, zr, zs int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vd, ve, wQ, w7, w8, xi, xj, xs, xt, xz, xD, xE, xN, xO, xU, yc
	_, _, _ = yv, yV, yW
	bs = 0
	m.StepsLeft = b - 1
	ks = Fn20883(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto n
	}
	if ks != 0 {
		fG = ks
		goto z
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+2748))
	if kt&1 != 0 {
		goto aT
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	m.StepsLeft = b - 1
	ku = Fn20905(m, l1, u2, l3+60, 0)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto n
	}
	if ku != 0 {
		fG = ku
		goto z
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(l1)+2748))
	kv = u4
aU:
	if kv&2 != 0 {
		bN = bs
		goto q
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	m.StepsLeft = b - 1
	kw = Fn20739(m, l0, u5)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto n
	}
	if kw == 0 {
		goto aV
	}
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	fI = 0
	fJ = 934
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(uint32(fI+fJ) >> 1)
	ky = fK << 3
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[43])))
	if uint32(kz) < uint32(kx) {
		goto aX
	}
	if uint32(kz) <= uint32(kx) {
		goto aY
	}
	fL = fI
	fM = fK - 1
aZ:
	if uint32(fL) <= uint32(fM) {
		fI = fL
		fJ = fM
		goto aW
	}
aV:
	bt = 1
	kA = 0
	fN = kA
	kB = bt
	fO = bs
	kC = bt
	kD = bt
	kE = bs
	kF = bt
	kG = bt
	fP = kA
a0:
	if fO|fP|fN == 0 {
		goto N
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if kH <= 0 {
		goto N
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	u8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	u9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fQ = bs
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = -2147483648
	fS = 2147483647
	fT = fQ << 2
	bu = *(*int32)(unsafe.Add(a, uint32(u9+fT)))
	if bu == 0 {
		fZ = fR
		f0 = fS
		goto O
	}
	va = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	vb = *(*int32)(unsafe.Add(a, uint32(va)+32))
	if vb == bu {
		fZ = fR
		f0 = fS
		goto O
	}
	fU = bu
	fV = fR
	fW = fS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	if fV < cM {
		goto a3
	}
	fX = fV
a4:
	if cM < fW {
		goto a5
	}
	fY = fW
a6:
	kI = *(*int32)(unsafe.Add(a, uint32(fU)+32))
	if kI != bu {
		fU = kI
		fV = fX
		fW = fY
		goto a2
	}
	fZ = fX
	f0 = fY
O:
	*(*int32)(unsafe.Add(a, uint32(fT+u8))) = f0
	*(*int32)(unsafe.Add(a, uint32(fT+u7))) = fZ
	kJ = fQ + 1
	if kJ != kH {
		fQ = kJ
		goto a1
	}
N:
	if fN == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aX < 3 {
		aF = 0
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	kK = aX - 1
	if kK == 0 {
		goto a7
	}
	kM = 0
	cO = -2147483648
	cP = kM
	f1 = 2147483647
	cQ = cN
	cR = bv
	kN = kM
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	kO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if base.B2i32(f2 <= cO)&(base.B2i32(cO != f2)|base.B2i32(kO <= f1)) == 0 {
		goto a9
	}
	cS = cO
	f3 = f1
	kP = kN
ba:
	kQ = 4
	f4 = *(*int32)(unsafe.Add(a, uint32(cQ+kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(cR+kQ)))
	if base.B2i32(f4 <= cS)&(base.B2i32(cS != f4)|base.B2i32(kR <= f3)) == 0 {
		goto bb
	}
	f5 = cS
	f6 = f3
	cT = kP
bc:
	kS = 8
	f7 = cP + 2
	if aX&2147483646 != f7 {
		cO = f5
		cP = f7
		f1 = f6
		cQ = cQ + kS
		cR = cR + kS
		kN = cT
		goto a8
	}
	if aX&1 == 0 {
		aY = cT
		goto A
	}
	f8 = f5
	f9 = f7
	kT = f6
	ga = cT
bd:
	kU = f9 << 2
	kV = *(*int32)(unsafe.Add(a, uint32(cN+kU)))
	if kV <= f8 {
		goto be
	}
bf:
	aY = f9
A:
	aE = *(*int32)(unsafe.Add(a, uint32(bv+aY<<2)))
	if kK == 0 {
		goto bg
	}
	kX = 1
	gb = 0
	bw = kX
	bx = -2147483648
	cU = cN
	cV = bv
	cW = gb
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = bw + (gb - aY)
	if kY == 1 {
		aZ = bx
		by = cW
		goto Q
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if kZ <= bx {
		aZ = bx
		by = cW
		goto Q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cV)))
	vd = base.B2i32(gc < aE)
	if gc < aE {
		goto bi
	}
	k0 = cW
bj:
	if gc < aE {
		goto bk
	}
	k1 = bx
bl:
	aZ = k1
	by = k0
Q:
	if kY == 0 {
		cX = aZ
		bz = by
		goto R
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	if k2 <= aZ {
		cX = aZ
		bz = by
		goto R
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	ve = base.B2i32(gd < aE)
	if gd < aE {
		goto bm
	}
	k3 = by
bn:
	if gd < aE {
		goto bo
	}
	k4 = aZ
bp:
	cX = k4
	bz = k3
R:
	k5 = 8
	ge = bw + 2
	if gb-aX&2147483646+ge != 1 {
		bw = ge
		bx = cX
		cU = cU + k5
		cV = cV + k5
		cW = bz
		goto bh
	}
	if aX&kX == 0 {
		aF = bz
		goto r
	}
	k6 = cX
	cY = bz
	cZ = ge - 1
bq:
	if aY == cZ {
		aF = cY
		goto r
	}
	k7 = cZ << 2
	vf = *(*int32)(unsafe.Add(a, uint32(cN+k7)))
	if vf <= k6 {
		aF = cY
		goto r
	}
	vg = *(*int32)(unsafe.Add(a, uint32(k7+bv)))
	if vg < aE {
		goto br
	}
	k8 = cY
bs:
	aF = k8
r:
	k9 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gf = aF << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(k9+gf)))
	la = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(la+gf)))
	if c0 == aG {
		goto bt
	}
	c1 = c0 - aG
	vh = base.I32_div_s(c1, int32(8))
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(lb+gf)))
	lc = c2
	w = 2147483647
	E = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(lc)+32))
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if vi&3 != 0 {
		G = w
		H = E
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	vj = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if base.B2i32(F != vj)|base.B2i32(F == c0)|base.B2i32(F == aG) != 0 {
		G = w
		H = E
		goto e
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	vk = *(*int32)(unsafe.Add(a, uint32(gh)+20))
	if vk != F {
		G = w
		H = E
		goto e
	}
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if vl&3 == 0 {
		G = w
		H = E
		goto e
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if vm&3 == 0 {
		G = w
		H = E
		goto e
	}
	ld = gg
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ld)+36))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if vn&3 != 0 {
		ld = c3
		goto bv
	}
	le = gh
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(le)+32))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if vo&3 != 0 {
		le = gi
		goto bw
	}
	lf = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	if lf <= F {
		goto S
	}
	vp = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if vp <= F {
		goto S
	}
	bA = F - aG
bx:
	if bA < vh {
		G = w
		H = E
		goto e
	}
	if bA < w {
		goto by
	}
	lg = w
bz:
	if E != 0 {
		goto bA
	}
	lh = bA
bB:
	G = lh
	H = 1
e:
	if a0 != c2 {
		lc = a0
		w = G
		E = H
		goto bu
	}
	li = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < li {
		goto bC
	}
bD:
	if H != 0 {
		goto bE
	}
	c5 = 64
bF:
	if c5 <= c1 {
		goto bG
	}
	lp = c2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(lp)+32))
	vt = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	vu = base.I32_div_s((vt-aG)*c5, c1)
	*(*int32)(unsafe.Add(a, uint32(c6)+20)) = vu + aG
	if c6 != c2 {
		lp = c6
		goto bH
	}
	gl = c5 - c1
T:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(lq+aF<<2)))
	lr = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	ls = bB
	gm = lr
	gn = lr
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ls)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(gp)+20))
	if gn < c7 {
		goto bJ
	}
	gq = gn
bK:
	if c7 < gm {
		goto bL
	}
	bC = gm
bM:
	if gp != bB {
		ls = gp
		gm = bC
		gn = gq
		goto bI
	}
	lt = (bC+32)&-64 - bC
	gr = gq - bC
	if gr <= 191 {
		goto bN
	}
	gs = lt
bO:
	c8 = bB
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vw = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = vw + gs
	lu = *(*int32)(unsafe.Add(a, uint32(c8)+32))
	if lu != bB {
		c8 = lu
		goto bP
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if lv <= 0 {
		goto P
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	vx = *(*int32)(unsafe.Add(a, uint32(lw+aF<<2)))
	vy = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gt = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = gt << 2
	lx = *(*int32)(unsafe.Add(a, uint32(lw+gu)))
	if lx <= vx {
		goto B
	}
	vz = *(*int32)(unsafe.Add(a, uint32(gu+vy)))
	if vz <= lx {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu+lq)))
	if gv == 0 {
		goto B
	}
	c9 = gv
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vA = *(*int32)(unsafe.Add(a, uint32(c9)+20))
	*(*int32)(unsafe.Add(a, uint32(c9)+20)) = gs + gl + vA
	ly = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	if ly != gv {
		c9 = ly
		goto bR
	}
B:
	lz = gt + 1
	if lz != lv {
		gt = lz
		goto bQ
	}
P:
	if fP != 0 {
		goto bS
	}
bT:
	if fO != 0 {
		goto bU
	}
bV:
	mM = 0
	wb = *(*int32)(unsafe.Add(a, uint32(l3)+572))
	m.StepsLeft = b - 1
	mN = Fn20905(m, l1, wb, l3+576, 1)
	a = m.M
	b = m.StepsLeft
	wc = m.ExcPending
	if wc != 0 {
		goto n
	}
	if kG != 0 {
		ac = mM
		goto o
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+2756))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+780))
	if bM == bK {
		aI = bK
		aJ = bK
		aK = bK
		aL = bK
		goto U
	}
	mO = bM
	dB = bL + 784
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wd = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	mP = 3
	if wd&mP == mP {
		hg = dB
		goto bX
	}
	mQ = mO - 1
	if mQ != 0 {
		mO = mQ
		dB = dB + 36
		goto bW
	}
	hg = 0
bX:
	mR = bM
	dC = bL + 784
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	we = *(*int32)(unsafe.Add(a, uint32(dC+32)))
	mS = 33
	if we&mS == mS {
		hh = dC
		goto bZ
	}
	mT = mR - 1
	if mT != 0 {
		mR = mT
		dC = dC + 36
		goto bY
	}
	hh = 0
bZ:
	dD = bL + 784
	mU = bM
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wf = *(*int32)(unsafe.Add(a, uint32(dD+32)))
	mV = 17
	if wf&mV == mV {
		hi = dD
		goto b1
	}
	mW = mU - 1
	if mW != 0 {
		dD = dD + 36
		mU = mW
		goto b0
	}
	hi = 0
b1:
	dE = bL + 784
	mX = bM
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = *(*int32)(unsafe.Add(a, uint32(dE+32)))
	mY = 65
	if wg&mY == mY {
		aI = hi
		aJ = hh
		aK = hg
		aL = dE
		goto U
	}
	mZ = mX - 1
	if mZ != 0 {
		dE = dE + 36
		mX = mZ
		goto b2
	}
	aI = hi
	aJ = hh
	aK = hg
	aL = 0
U:
	if kE != 0 {
		aw = mM
		goto C
	}
	hj = 0
	if base.B2i32(aI == hj)|base.B2i32(aL == hj) == hj {
		goto b3
	}
	hk = 0
	if base.B2i32(aK == hk)|base.B2i32(aJ == hk) == hk {
		goto b4
	}
	zq = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	wn = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	wo = base.I32_div_u_s(wn<<2, int32(10))
	uS = zq * base.I64_extend_i32_u(wo)
	aw = base.I32_wrap_i64(int64(uint64(uS+uS>>63+32768) >> 16))
C:
	m0 = 0
	if base.B2i32(aK == m0)|base.B2i32(aJ == m0) != 0 {
		goto s
	}
	if kD != 0 {
		goto D
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	wp = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	wq = base.I32_div_s(m1-wp, int32(7))
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hl == 0 {
		goto D
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if m2 == 0 {
		goto D
	}
	dF = hl
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wr = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	if m1+wq+16 < wr {
		goto b6
	}
b7:
	m4 = dF + 44
	if uint32(m4) < uint32(hl+m2*44) {
		dF = m4
		goto b5
	}
D:
	if kF != 0 {
		goto s
	}
	wu = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	wv = base.I32_div_s(wu-m5, int32(-7))
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hm == 0 {
		goto s
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if m6 == 0 {
		goto s
	}
	dG = hm
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ww = *(*int32)(unsafe.Add(a, uint32(dG+8)))
	if ww < m5+wv-16 {
		goto b9
	}
ca:
	m8 = dG + 44
	if uint32(m8) < uint32(hm+m6*44) {
		dG = m8
		goto b8
	}
s:
	m9 = 0
	if base.B2i32(aI == m9)|base.B2i32(aL == m9) != 0 {
		ac = aw
		goto o
	}
	if kC != 0 {
		goto E
	}
	na = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	wz = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	wA = base.I32_div_s(na-wz, int32(7))
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hn == 0 {
		goto E
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if nb == 0 {
		goto E
	}
	dH = hn
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wB = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	if na+wA+16 < wB {
		goto cc
	}
cd:
	nd = dH + 44
	if uint32(nd) < uint32(hn+nb*44) {
		dH = nd
		goto cb
	}
E:
	if kB != 0 {
		ac = aw
		goto o
	}
	wE = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	ne = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	wF = base.I32_div_s(wE-ne, int32(-7))
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if ho == 0 {
		ac = aw
		goto o
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if nf == 0 {
		ac = aw
		goto o
	}
	dI = ho
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wG = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	if wG < ne+wF-16 {
		goto cf
	}
cg:
	nh = dI + 44
	if uint32(nh) < uint32(ho+nf*44) {
		dI = nh
		goto ce
	}
	ac = aw
o:
	if mN != 0 {
		fG = mN
		goto z
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+8))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(wK+l0<<1)+1)))
	if wL&64 != 0 {
		bN = ac
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hp == 0 {
		bN = ac
		goto q
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if ni == 0 {
		bN = ac
		goto q
	}
	kr = int64(*(*int32)(unsafe.Add(a, uint32(l3)+564)))
	aM = hp
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+12)))
	if hq&16 != 0 {
		goto t
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l3)+780))
	if nj == 0 {
		goto t
	}
	nk = 32
	wM = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	wN = base.I32_div_u_s(wM, int32(40))
	uT = base.I64_extend_i32_u(wN) * kr
	nl = base.I32_wrap_i64(int64(uint64(uT+uT>>63+32768) >> 16))
	if nk <= nl {
		goto ci
	}
	nm = nl
cj:
	nn = 0
	a6 = l3 + 784
	ax = nm
	no = nj
	dJ = nn
	dK = nn
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	if hr&1 == 0 {
		ay = ax
		R = dJ
		ad = dK
		goto l
	}
	np = 0
	nq = base.B2i32(hr&6 != np)
	hs = int32(uint32(hr)>>3) & 1
	if hs == np {
		goto cl
	}
cm:
	ht = int32(*(*int16)(unsafe.Add(a, uint32(aM))))
	nr = *(*int32)(unsafe.Add(a, uint32(a6)))
	ns = ht - nr
	nt = ns >> 31
	uU = base.I64_extend_i32_u(ns^nt-nt) * kr
	a7 = base.I32_wrap_i64(int64(uint64(uU+uU>>63+32768) >> 16))
	if ax < a7 {
		goto cn
	}
	aN = a7
co:
	wQ = base.B2i32(a7 < ax)
	if a7 < ax {
		goto cp
	}
	a8 = dJ
cq:
	if a7 < ax {
		goto cr
	}
	a9 = dK
cs:
	if hs != 0 {
		goto ct
	}
	if base.B2i32(nr <= ht)^nq != 0 {
		goto cu
	}
	if hq&1 == 0 {
		goto cv
	}
	if a7 == 0 {
		goto cw
	}
	nu = a6 + 12
	wR = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = ht - wR
	nw = nv >> 31
	uV = base.I64_extend_i32_u(nv^nw-nw) * kr
	nx = base.I32_wrap_i64(int64(uint64(uV+uV>>63+32768) >> 16))
	if aN <= nx {
		ay = aN
		R = a8
		ad = a9
		goto l
	}
	ay = nx
	R = nu
	ad = 0
l:
	ny = no - 1
	if ny != 0 {
		a6 = a6 + 36
		ax = ay
		no = ny
		dJ = R
		dK = ad
		goto ck
	}
	if R == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = R
	if ad&255 == 0 {
		goto t
	}
	wS = hq | 8
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(wS)
t:
	nz = aM + 44
	if uint32(nz) < uint32(hp+ni*44) {
		aM = nz
		goto ch
	}
	bN = ac
q:
	z = l0
	c = l1
	A = l2
	B = l3
	ba = 1
	i = 0
	u = bN
	C = l1 + 52
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+2748))
	hu = ba & 1
	if hu != 0 {
		goto cx
	}
	if nA&2 != 0 {
		kn = c
		ko = A
		goto cy
	}
cz:
	dL = 0
	dM = C + i*1348
	j = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if j != 0 {
		goto cA
	}
	ae = dL
cB:
	nB = 1
	if ba&nB != 0 {
		bW = nB
		dU = dL
		goto W
	}
	wU = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+8))
	wX = *(*int32)(unsafe.Add(a, uint32(wW<<2)+uint32(_consts[44])))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(wX)+12)))
	nC = base.B2i32(wY == 0)
	if uint32(ae) <= uint32(j) {
		bW = nC
		dU = dL
		goto W
	}
	S = j
	bb = dL
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = S + 12
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if dN&4 != 0 {
		bV = bb
		goto F
	}
	hv = S + 20
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	nD = 0
	t = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if base.B2i32(hw == nD)|base.B2i32(t == nD) != 0 {
		bP = hw
		goto X
	}
	nE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if nE == 0 {
		goto Y
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if nF&8 != 0 {
		goto cD
	}
	if dN&8 == 0 {
		goto Y
	}
	w1 = dN & 243
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(w1)
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(hv))) = nG
	bP = nG
X:
	if bP|base.B2i32(t == 0) != 0 {
		goto cE
	}
	nH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if nH == 0 {
		bV = bb
		goto F
	}
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = nI
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	nJ = w2 | 4
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(nJ)
	nR = t
	nS = nJ
	bQ = S
	hx = nI
cF:
	w5 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	aO = w5 - nT
	dO = hx - nT
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+12)))
	nV = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if nV&4 == 0 {
		hH = aO
		goto Z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	bR = hy + 564
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+212)))
	if w6 != 0 {
		hH = aO
		goto Z
	}
	nW = aO >> 31
	k = aO ^ nW - nW
	if nV&2 != 0 {
		goto cG
	}
	if base.B2i32(nU&2 == 0)|base.B2i32(192 <= uint32(k)) != 0 {
		goto cH
	}
	T = k
f:
	ov = 0
	if aO < ov {
		goto cI
	}
	ow = T
cJ:
	hH = ow
Z:
	xd = nU | 4
	*(*uint8)(unsafe.Add(a, uint32(bQ)+12)) = uint8(xd)
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = hH + hx
aa:
	if bb != 0 {
		goto cK
	}
	ox = S
cL:
	bV = ox
F:
	oy = S + 44
	if uint32(oy) < uint32(ae) {
		S = oy
		bb = bV
		goto cC
	}
	bW = nC
	dU = bV
W:
	oz = 0
	oA = base.B2i32(uint32(ae) <= uint32(j))
	if oA == oz {
		goto cM
	}
	r4 = oz
	il = dU
cN:
	if hu == 0 {
		goto u
	}
	im = ae - j
	if im == 264 {
		goto cO
	}
	if im != 528 {
		goto u
	}
	r5 = 220
	r6 = 396
	in = j + 44
cP:
	r7 = r5 + j
	xZ = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(in)+4))
	bg = r6 + j
	x1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	r8 = xZ<<1 - (x0 + x1)
	r9 = r8 >> 31
	if 7 < uint32(r8^r9-r9) {
		goto u
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	x3 = *(*int32)(unsafe.Add(a, uint32(r7)+8))
	x4 = *(*int32)(unsafe.Add(a, uint32(in)+8))
	sa = x3<<1 - x4
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = sa
	io = x2 - sa
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if bh != 0 {
		goto cQ
	}
cR:
	if im == 528 {
		goto cS
	}
cT:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+12)))
	x9 = x8 | 4
	*(*uint8)(unsafe.Add(a, uint32(bg)+12)) = uint8(x9)
	if bh == 0 {
		goto u
	}
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+12)))
	yb = ya | 4
	*(*uint8)(unsafe.Add(a, uint32(bh)+12)) = uint8(yb)
u:
	ip = 0
	if oA|base.B2i32(r4|base.B2i32(il == ip) == ip) == ip {
		goto cU
	}
cV:
	eK = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if eK == 0 {
		goto v
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dM)))
	sC = eK + iM*44
	if hu == 0 {
		goto cW
	}
	if iM == 0 {
		goto v
	}
	cp = eK
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if sG != 0 {
		goto cY
	}
cZ:
	sI = cp + 44
	if uint32(sI) < uint32(sC) {
		cp = sI
		goto cX
	}
v:
	m.StepsLeft = b - 1
	Fn20888(m, c, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn20889(m, c, i)
	a = m.M
	b = m.StepsLeft
	sJ = 1
	if ba&sJ != 0 {
		ba = 0
		i = sJ
		goto V
	}
	yN = *(*int32)(unsafe.Add(a, uint32(B)+40))
	m.StepsLeft = b - 1
	sK = Fn20739(m, z, yN)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto n
	}
	if sK == 0 {
		goto c0
	}
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	iN = 0
	iO = 934
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(uint32(iN+iO) >> 1)
	sM = iP << 3
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[43])))
	if uint32(sN) < uint32(sL) {
		goto c2
	}
	if uint32(sN) <= uint32(sL) {
		goto c3
	}
	iQ = iN
	iR = iP - 1
c4:
	if uint32(iQ) <= uint32(iR) {
		iN = iQ
		iO = iR
		goto c1
	}
c0:
	eM = 0
	cr = eM
	bi = eM
	iS = eM
	aT = eM
c5:
	if cr|iS != 0 {
		goto c6
	}
c7:
	if aT == 0 {
		goto ab
	}
	sR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if sR < 3 {
		goto ab
	}
	sS = sR
c8:
	yP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iT = 0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = -2147483648
	iV = 2147483647
	iW = iT << 2
	cs = *(*int32)(unsafe.Add(a, uint32(yR+iW)))
	if cs == 0 {
		i2 = iU
		i3 = iV
		goto ac
	}
	yS = *(*int32)(unsafe.Add(a, uint32(cs)+32))
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+32))
	if yT == cs {
		i2 = iU
		i3 = iV
		goto ac
	}
	iX = cs
	iY = iU
	iZ = iV
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(iX)+20))
	if iY < eN {
		goto db
	}
	i0 = iY
dc:
	if eN < iZ {
		goto dd
	}
	i1 = iZ
de:
	sT = *(*int32)(unsafe.Add(a, uint32(iX)+32))
	if sT != cs {
		iX = sT
		iY = i0
		iZ = i1
		goto da
	}
	i2 = i0
	i3 = i1
ac:
	*(*int32)(unsafe.Add(a, uint32(yQ+iW))) = i3
	*(*int32)(unsafe.Add(a, uint32(iW+yP))) = i2
	sU = iT + 1
	if sU != sS {
		iT = sU
		goto c9
	}
ab:
	if cr != 0 {
		goto df
	}
dg:
	if aT == 0 {
		goto w
	}
	sV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 2 < sV {
		ap = sV
		goto ad
	}
w:
	if iS == 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bp < 2 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	ud = 0
	fp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fr = 2147483647
	fs = ud
	jZ = -2147483648
	ft = fq
	fu = fp
	ue = ud
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	uf = *(*int32)(unsafe.Add(a, uint32(fu)))
	if base.B2i32(fr <= j0)&(base.B2i32(fr != j0)|base.B2i32(jZ <= uf)) == 0 {
		goto di
	}
	fv = fr
	j1 = jZ
	ug = ue
dj:
	uh = 4
	j2 = *(*int32)(unsafe.Add(a, uint32(ft+uh)))
	ui = *(*int32)(unsafe.Add(a, uint32(fu+uh)))
	if base.B2i32(fv <= j2)&(base.B2i32(fv != j2)|base.B2i32(j1 <= ui)) == 0 {
		goto dk
	}
	fw = fv
	j3 = j1
	cE = ug
dl:
	uj = 8
	uk = fu + uj
	ul = ft + uj
	j4 = fs + 2
	if bp&2147483646 != j4 {
		fr = fw
		fs = j4
		jZ = j3
		ft = ul
		fu = uk
		ue = cE
		goto dh
	}
	if bp&1 == 0 {
		bq = cE
		goto G
	}
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	if fw <= um {
		goto dm
	}
dn:
	bq = j4
G:
	un = *(*int32)(unsafe.Add(a, uint32(c)+40))
	uo = 2147483647
	up = -2147483648
	j5 = uo
	j6 = up
	j7 = up
	fx = 0
	j8 = uo
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(un+fx<<2)))
	zf = *(*int32)(unsafe.Add(a, uint32(fy)+32))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+32))
	if zg != fy {
		goto dp
	}
	cF = j5
	cG = j6
	cH = j7
	cI = j8
dq:
	uv = fx + 1
	if uv != bp {
		j5 = cF
		j6 = cG
		j7 = cH
		fx = uv
		j8 = cI
		goto do
	}
	if base.B2i32(base.B2i32(cF <= cH)&base.B2i32(cH <= cG)|base.B2i32(cF <= cI)&base.B2i32(cI <= cG) == 0)&(base.B2i32(cF < cI)|base.B2i32(cH < cG)) != 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	uw = bq << 2
	cJ = *(*int32)(unsafe.Add(a, uint32(fp+uw)))
	zh = *(*int32)(unsafe.Add(a, uint32(uw+fq)))
	cK = cJ - zh
	if u < cK {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	ke = 0
	kf = fq
	br = 64
	kg = fp
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ke != bq {
		goto ds
	}
	fD = br
dt:
	uA = 4
	uB = ke + 1
	if bp != uB {
		ke = uB
		kf = kf + uA
		br = fD
		kg = kg + uA
		goto dr
	}
	uC = 0
	zk = base.I32_div_s((cK+32)&-64-cK, int32(2))
	ki = 64 - fD
	if (cJ-ki)&63|(base.B2i32(bi&160 == uC)|base.B2i32(191 < cK)) != 0 {
		goto du
	}
	uD = zk
dv:
	if bi&32 != 0 {
		goto dw
	}
	uE = 0
dx:
	kj = uE + ki
	uF = -2
	if base.B2i32(kj == 0)|base.B2i32(kj < uF)|base.B2i32(fD < uF)&base.B2i32(67 <= kj) != 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	zl = base.I32_div_s(cK, int32(8))
	kk = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = kk << 2
	zm = *(*int32)(unsafe.Add(a, uint32(fq+kl)))
	uG = *(*int32)(unsafe.Add(a, uint32(kl+fp)))
	if base.B2i32(uG <= zm)|base.B2i32(zl+cJ <= uG) != 0 {
		goto ae
	}
	km = *(*int32)(unsafe.Add(a, uint32(kl+un)))
	if km == 0 {
		goto ae
	}
	fE = km
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zn = *(*int32)(unsafe.Add(a, uint32(fE)+20))
	*(*int32)(unsafe.Add(a, uint32(fE)+20)) = zn - ki
	uH = *(*int32)(unsafe.Add(a, uint32(fE)+32))
	if uH != km {
		fE = uH
		goto dz
	}
ae:
	uI = kk + 1
	if uI != bp {
		kk = uI
		goto dy
	}
	ar = z
	aa = c
	ab = A
	as = B
	at = u
	au = C
g:
	uJ = 1
	if ba&uJ != 0 {
		z = ar
		c = aa
		A = ab
		B = as
		ba = 0
		i = uJ
		u = at
		C = au
		goto V
	}
	kn = aa
	ko = ab
cy:
	uK = *(*int32)(unsafe.Add(a, uint32(kn)+24))
	if uK <= 0 {
		goto dA
	}
	uL = *(*int32)(unsafe.Add(a, uint32(kn)+28))
	zo = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	fF = uL
	kp = zo
	kq = zp
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zs = *(*int64)(unsafe.Add(a, uint32(fF+16)))
	*(*int64)(unsafe.Add(a, uint32(kp))) = zs
	uM = 0
	uN = 2
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if uO&uN != 0 {
		goto dC
	}
	uP = 1
dD:
	if uO&1 != 0 {
		goto dE
	}
	uQ = uP
dF:
	*(*uint8)(unsafe.Add(a, uint32(kq))) = uint8(uQ)
	uR = fF + 40
	if uint32(uR) < uint32(uL+uK*40) {
		fF = uR
		kp = kp + 8
		kq = kq + 1
		goto dB
	}
	fG = uM
z:
	m.StepsLeft = b
	return fG
n:
	m.StepsLeft = b
	return 0
aT:
	kv = kt
	goto aU
aY:
	av = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[45])))
	cL = 0
	fN = int32(uint32(av&64) >> 6)
	kB = base.B2i32(av&2048 == cL)
	fO = int32(uint32(av&32) >> 5)
	kC = base.B2i32(av&1024 == cL)
	kD = base.B2i32(av&256 == cL)
	kE = int32(uint32(av&4096) >> 12)
	kF = base.B2i32(av&512 == cL)
	kG = bs
	fP = int32(uint32(av&16) >> 4)
	goto a0
aX:
	fL = fK + 1
	fM = fJ
	goto aZ
a3:
	fX = cM
	goto a4
a5:
	fY = cM
	goto a6
a7:
	kL = 0
	f8 = -2147483648
	f9 = kL
	kT = 2147483647
	ga = kL
	goto bd
a9:
	cS = f2
	f3 = kO
	kP = cP
	goto ba
bb:
	f5 = f4
	f6 = kR
	cT = cP + 1
	goto bc
be:
	if f8 != kV {
		aY = ga
		goto A
	}
	vc = *(*int32)(unsafe.Add(a, uint32(kU+bv)))
	if vc <= kT {
		aY = ga
		goto A
	}
	goto bf
bg:
	kW = 0
	k6 = -2147483648
	cY = kW
	cZ = kW
	goto bq
bi:
	k0 = bw - 1
	goto bj
bk:
	k1 = kZ
	goto bl
bm:
	k3 = bw
	goto bn
bo:
	k4 = k2
	goto bp
br:
	k8 = cZ
	goto bs
bt:
	gl = 0
	goto T
S:
	if F <= lf {
		G = w
		H = E
		goto e
	}
	vq = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if F <= vq {
		G = w
		H = E
		goto e
	}
	bA = c0 - F
	goto bx
by:
	lg = bA
	goto bz
bA:
	lh = lg
	goto bB
bC:
	gj = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = gj << 2
	lj = *(*int32)(unsafe.Add(a, uint32(la+gk)))
	if lj < aG {
		goto af
	}
	vr = *(*int32)(unsafe.Add(a, uint32(gk+k9)))
	if vr <= lj {
		goto af
	}
	lk = *(*int32)(unsafe.Add(a, uint32(gk+lb)))
	ll = lk
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ll)+32))
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	if lm&3 != 0 {
		goto dI
	}
	ln = 72
dJ:
	vs = ln | lm
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(vs)
	if c4 != lk {
		ll = c4
		goto dH
	}
af:
	lo = gj + 1
	if lo != li {
		gj = lo
		goto dG
	}
	goto bD
dI:
	ln = 64
	goto dJ
bE:
	c5 = G - -64
	goto bF
bG:
	gl = 0
	goto T
bJ:
	gq = c7
	goto bK
bL:
	bC = c7
	goto bM
bN:
	vv = base.I32_div_s((gr+32)&-64-gr, int32(2))
	gs = vv + lt
	goto bO
bS:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if da <= 0 {
		goto dK
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if da == 1 {
		goto dL
	}
	lD = 0
	db = -2147483648
	dc = lD
	gw = 2147483647
	dd = lA
	de = lB
	lE = lD
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dd)))
	lF = *(*int32)(unsafe.Add(a, uint32(de)))
	if base.B2i32(gx <= db)&(base.B2i32(db != gx)|base.B2i32(lF <= gw)) == 0 {
		goto dN
	}
	df = db
	gy = gw
	lG = lE
dO:
	lH = 4
	gz = *(*int32)(unsafe.Add(a, uint32(dd+lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(de+lH)))
	if base.B2i32(gz <= df)&(base.B2i32(df != gz)|base.B2i32(lI <= gy)) == 0 {
		goto dP
	}
	gA = df
	gB = gy
	dg = lG
dQ:
	lJ = 8
	gC = dc + 2
	if da&2147483646 != gC {
		db = gA
		dc = gC
		gw = gB
		dd = dd + lJ
		de = de + lJ
		lE = dg
		goto dM
	}
	if da&1 == 0 {
		a1 = dg
		goto x
	}
	gD = gA
	gE = gC
	lK = gB
	gF = dg
dR:
	lL = gE << 2
	lM = *(*int32)(unsafe.Add(a, uint32(lA+lL)))
	if lM <= gD {
		goto dS
	}
dT:
	a1 = gE
x:
	lN = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gG = a1 << 2
	dh = *(*int32)(unsafe.Add(a, uint32(lN+gG)))
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(lO+gG)))
	if dh == aH {
		goto ag
	}
	gH = dh - aH
	vC = base.I32_div_s(gH, int32(8))
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	di = *(*int32)(unsafe.Add(a, uint32(lP+gG)))
	lQ = di
	x = 2147483647
	I = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(lQ)+32))
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if vD&3 != 0 {
		K = x
		L = I
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	J = *(*int32)(unsafe.Add(a, uint32(gI)+20))
	vE = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if base.B2i32(J != vE)|base.B2i32(J == dh)|base.B2i32(J == aH) != 0 {
		K = x
		L = I
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	vF = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	if vF != J {
		K = x
		L = I
		goto h
	}
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if vG&3 == 0 {
		K = x
		L = I
		goto h
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if vH&3 == 0 {
		K = x
		L = I
		goto h
	}
	lR = gI
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(lR)+36))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if vI&3 != 0 {
		lR = dj
		goto dV
	}
	lS = gJ
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(lS)+32))
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if vJ&3 != 0 {
		lS = gK
		goto dW
	}
	lT = *(*int32)(unsafe.Add(a, uint32(gK)+20))
	if lT <= J {
		goto ah
	}
	vK = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if vK <= J {
		goto ah
	}
	bD = J - aH
dX:
	if bD < vC {
		K = x
		L = I
		goto h
	}
	if bD < x {
		goto dY
	}
	lU = x
dZ:
	if I != 0 {
		goto d0
	}
	lV = bD
d1:
	K = lV
	L = 1
h:
	if a2 != di {
		lQ = a2
		x = K
		I = L
		goto dU
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < lW {
		goto d2
	}
d3:
	if L != 0 {
		goto d4
	}
	gN = 64
d5:
	if gN <= gH {
		goto ag
	}
	l7 = di
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	vO = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	vP = base.I32_div_s((vO-aH)*gN, gH)
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = vP + aH
	if dl != di {
		l7 = dl
		goto d6
	}
ag:
	vQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(vQ+a1<<2)))
	l8 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	l9 = bE
	gO = l8
	gP = l8
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l9)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	if gP < dm {
		goto d8
	}
	gR = gP
d9:
	if dm < gO {
		goto ea
	}
	bF = gO
eb:
	if gQ != bE {
		l9 = gQ
		gO = bF
		gP = gR
		goto d7
	}
	ma = (bF+32)&-64 - bF
	gS = gR - bF
	if gS <= 191 {
		goto ec
	}
	mb = ma
ed:
	dn = bE
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vS = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	*(*int32)(unsafe.Add(a, uint32(dn)+20)) = vS + mb
	mc = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if mc != bE {
		dn = mc
		goto ee
	}
	goto bT
dK:
	a1 = 0
	goto x
dL:
	lC = 0
	gD = -2147483648
	gE = lC
	lK = 2147483647
	gF = lC
	goto dR
dN:
	df = gx
	gy = lF
	lG = dc
	goto dO
dP:
	gA = gz
	gB = lI
	dg = dc + 1
	goto dQ
dS:
	if gD != lM {
		a1 = gF
		goto x
	}
	vB = *(*int32)(unsafe.Add(a, uint32(lL+lB)))
	if vB <= lK {
		a1 = gF
		goto x
	}
	goto dT
ah:
	if J <= lT {
		K = x
		L = I
		goto h
	}
	vL = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if J <= vL {
		K = x
		L = I
		goto h
	}
	bD = dh - J
	goto dX
dY:
	lU = bD
	goto dZ
d0:
	lV = lU
	goto d1
d2:
	gL = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = gL << 2
	lX = *(*int32)(unsafe.Add(a, uint32(lO+gM)))
	if lX < aH {
		goto ai
	}
	vM = *(*int32)(unsafe.Add(a, uint32(gM+lN)))
	if vM <= lX {
		goto ai
	}
	lY = *(*int32)(unsafe.Add(a, uint32(gM+lP)))
	lZ = lY
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(lZ)+32))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	if l4&3 != 0 {
		goto eh
	}
	l5 = 72
ei:
	vN = l5 | l4
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(vN)
	if dk != lY {
		lZ = dk
		goto eg
	}
ai:
	l6 = gL + 1
	if l6 != lW {
		gL = l6
		goto ef
	}
	goto d3
eh:
	l5 = 64
	goto ei
d4:
	gN = K - -64
	goto d5
d8:
	gR = dm
	goto d9
ea:
	bF = dm
	goto eb
ec:
	vR = base.I32_div_s((gS+32)&-64-gS, int32(2))
	mb = vR + ma
	goto ed
bU:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if do <= 0 {
		goto ej
	}
	md = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	me = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if do == 1 {
		goto ek
	}
	mg = 0
	dp = 2147483647
	dq = mg
	gT = -2147483648
	dr = md
	ds = me
	mh = mg
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ds)))
	mi = *(*int32)(unsafe.Add(a, uint32(dr)))
	if base.B2i32(dp <= gU)&(base.B2i32(dp != gU)|base.B2i32(gT <= mi)) == 0 {
		goto em
	}
	dt = dp
	gV = gT
	mj = mh
en:
	mk = 4
	gW = *(*int32)(unsafe.Add(a, uint32(ds+mk)))
	ml = *(*int32)(unsafe.Add(a, uint32(dr+mk)))
	if base.B2i32(dt <= gW)&(base.B2i32(dt != gW)|base.B2i32(gV <= ml)) == 0 {
		goto eo
	}
	gX = dt
	gY = gV
	du = mj
ep:
	mm = 8
	gZ = dq + 2
	if do&2147483646 != gZ {
		dp = gX
		dq = gZ
		gT = gY
		dr = dr + mm
		ds = ds + mm
		mh = du
		goto el
	}
	if do&1 == 0 {
		a3 = du
		goto y
	}
	g0 = gX
	g1 = gZ
	mn = gY
	g2 = du
eq:
	mo = g1 << 2
	mp = *(*int32)(unsafe.Add(a, uint32(me+mo)))
	if g0 <= mp {
		goto er
	}
es:
	a3 = g1
y:
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g3 = a3 << 2
	a4 = *(*int32)(unsafe.Add(a, uint32(mq+g3)))
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(mr+g3)))
	if a4 == bG {
		goto aj
	}
	g4 = a4 - bG
	vU = base.I32_div_s(g4, int32(8))
	ms = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(ms+g3)))
	mt = dv
	y = 2147483647
	N = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(mt)+32))
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if vV&3 != 0 {
		P = y
		Q = N
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	O = *(*int32)(unsafe.Add(a, uint32(g5)+20))
	vW = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if base.B2i32(O != vW)|base.B2i32(O == a4)|base.B2i32(O == bG) != 0 {
		P = y
		Q = N
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	vX = *(*int32)(unsafe.Add(a, uint32(g6)+20))
	if vX != O {
		P = y
		Q = N
		goto i
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if vY&3 == 0 {
		P = y
		Q = N
		goto i
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if vZ&3 == 0 {
		P = y
		Q = N
		goto i
	}
	mu = g5
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(mu)+36))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if v0&3 != 0 {
		mu = dw
		goto eu
	}
	mv = g6
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(mv)+32))
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if v1&3 != 0 {
		mv = g7
		goto ev
	}
	mw = *(*int32)(unsafe.Add(a, uint32(g7)+20))
	if mw <= O {
		goto ak
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if v2 <= O {
		goto ak
	}
	bH = O - bG
ew:
	if bH < vU {
		P = y
		Q = N
		goto i
	}
	if bH < y {
		goto ex
	}
	mx = y
ey:
	if N != 0 {
		goto ez
	}
	my = bH
eA:
	P = my
	Q = 1
i:
	if a5 != dv {
		mt = a5
		y = P
		N = Q
		goto et
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < mz {
		goto eB
	}
eC:
	if Q != 0 {
		goto eD
	}
	ha = 64
eE:
	if ha <= g4 {
		goto aj
	}
	mG = dv
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(mG)+32))
	v6 = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	v7 = base.I32_div_s((v6-a4)*ha, g4)
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = v7 + a4
	if dy != dv {
		mG = dy
		goto eF
	}
aj:
	v8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(v8+a3<<2)))
	mH = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	mI = bI
	hb = mH
	hc = mH
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(mI)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(hd)+20))
	if hb < dz {
		goto eH
	}
	bJ = hb
eI:
	if dz < hc {
		goto eJ
	}
	he = hc
eK:
	if hd != bI {
		mI = hd
		hb = bJ
		hc = he
		goto eG
	}
	mJ = (bJ+32)&-64 - bJ
	hf = bJ - he
	if hf <= 191 {
		goto eL
	}
	mK = mJ
eM:
	dA = bI
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wa = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	*(*int32)(unsafe.Add(a, uint32(dA)+20)) = wa + mK
	mL = *(*int32)(unsafe.Add(a, uint32(dA)+32))
	if mL != bI {
		dA = mL
		goto eN
	}
	goto bV
ej:
	a3 = 0
	goto y
ek:
	mf = 0
	g0 = 2147483647
	g1 = mf
	mn = -2147483648
	g2 = mf
	goto eq
em:
	dt = gU
	gV = mi
	mj = dq
	goto en
eo:
	gX = gW
	gY = ml
	du = dq + 1
	goto ep
er:
	if g0 != mp {
		a3 = g2
		goto y
	}
	vT = *(*int32)(unsafe.Add(a, uint32(mo+md)))
	if mn <= vT {
		a3 = g2
		goto y
	}
	goto es
ak:
	if O <= mw {
		P = y
		Q = N
		goto i
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if O <= v3 {
		P = y
		Q = N
		goto i
	}
	bH = a4 - O
	goto ew
ex:
	mx = bH
	goto ey
ez:
	my = mx
	goto eA
eB:
	g8 = 0
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = g8 << 2
	v4 = *(*int32)(unsafe.Add(a, uint32(mr+g9)))
	mA = *(*int32)(unsafe.Add(a, uint32(g9+mq)))
	if base.B2i32(mA <= v4)|base.B2i32(bG < mA) == 0 {
		goto eP
	}
eQ:
	mF = g8 + 1
	if mF != mz {
		g8 = mF
		goto eO
	}
	goto eC
eP:
	mB = *(*int32)(unsafe.Add(a, uint32(g9+ms)))
	mC = mB
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(mC)+32))
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	if mD&3 != 0 {
		goto eS
	}
	mE = 72
eT:
	v5 = mE | mD
	*(*uint16)(unsafe.Add(a, uint32(dx))) = uint16(v5)
	if dx != mB {
		mC = dx
		goto eR
	}
	goto eQ
eS:
	mE = 64
	goto eT
eD:
	ha = P - -64
	goto eE
eH:
	bJ = dz
	goto eI
eJ:
	he = dz
	goto eK
eL:
	v9 = base.I32_div_s((hf+32)&-64-hf, int32(-2))
	mK = v9 + mJ
	goto eM
b3:
	wh = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	wi = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	wj = base.I32_div_s((wh-wi)<<1, int32(3))
	aw = wj
	goto C
b4:
	wk = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	wl = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	wm = base.I32_div_s(wk-wl, int32(2))
	aw = wm
	goto C
b6:
	m3 = dF + 12
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	wt = ws | 16
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(wt)
	goto b7
b9:
	m7 = dG + 12
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	wy = wx | 16
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(wy)
	goto ca
cc:
	nc = dH + 12
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	wD = wC | 16
	*(*uint8)(unsafe.Add(a, uint32(nc))) = uint8(wD)
	goto cd
cf:
	ng = dI + 12
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(ng))))
	wI = wH | 16
	*(*uint8)(unsafe.Add(a, uint32(ng))) = uint8(wI)
	goto cg
ci:
	nm = nk
	goto cj
cl:
	wO = *(*int32)(unsafe.Add(a, uint32(l1)+1424))
	wP = int32(*(*int8)(unsafe.Add(a, uint32(aM)+13)))
	if nq^base.B2i32(wO == wP) == 0 {
		ay = ax
		R = dJ
		ad = dK
		goto l
	}
	goto cm
cn:
	aN = ax
	goto co
cp:
	a8 = a6
	goto cq
cr:
	a9 = hs
	goto cs
ct:
	ay = aN
	R = a8
	ad = a9
	goto l
cu:
	ay = aN
	R = a8
	ad = a9
	goto l
cv:
	ay = aN
	R = a8
	ad = a9
	goto l
cw:
	ay = aN
	R = a8
	ad = a9
	goto l
cx:
	if nA&1 == 0 {
		goto cz
	}
	ar = z
	aa = c
	ab = A
	as = B
	at = u
	au = C
	goto g
cA:
	wT = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	ae = j + wT*44
	goto cB
al:
	if nQ != 0 {
		goto aa
	}
	nR = S
	nS = nO
	bQ = t
	hx = nP
	goto cF
cE:
	if bP == 0 {
		bV = bb
		goto F
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = nM
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	nN = w3 | 4
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(nN)
	if t == 0 {
		goto aa
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	nO = nN
	nP = nM
	nQ = w4
	goto al
Y:
	nK = dN | 4
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(nK)
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = nL
	nO = nK
	nP = nL
	nQ = nE
	goto al
cD:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 0
	wZ = nF & 247
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(wZ)
	w0 = *(*int32)(unsafe.Add(a, uint32(hv)))
	bP = w0
	goto X
cH:
	if uint32(k) < 80 {
		goto eU
	}
	ok = k
eV:
	ol = 56
	if uint32(k) <= uint32(ol) {
		goto eW
	}
	om = k
eX:
	if nS&255&1 != 0 {
		goto eY
	}
	af = om
eZ:
	w9 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if w9 == 0 {
		T = af
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	on = af - hC
	oo = on >> 31
	if uint32(on^oo-oo) <= 39 {
		goto e0
	}
	if uint32(af) <= 191 {
		goto e1
	}
	bc = 0
	if base.B2i32(base.B2i32(bc < aO)&base.B2i32(bc < dO) == bc)&base.B2i32(bc <= aO&dO) != 0 {
		hG = bc
		goto am
	}
	xa = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+88))
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(xb)+12)))
	if 10 <= uint32(hE) {
		goto e2
	}
	hF = dO
e3:
	ou = hF >> 31
	hG = hF ^ ou - ou
am:
	T = (af - hG + 32) & -64
	goto f
cG:
	dP = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if dP != 0 {
		goto e4
	}
	of = (k + 32) & 2147483584
	og = k
e5:
	if k < of|48 {
		goto e6
	}
	oh = k
e7:
	hB = oh
e8:
	oj = 64
	if hB < oj {
		T = oj
		goto f
	}
	T = (hB + 16) & 2147483584
	goto f
e9:
	if oe-48 < k {
		goto fa
	}
	oi = k
fb:
	hB = oi
	goto e8
an:
	oe = (bU + 32) & -64
	if k < bU {
		goto e9
	}
	of = oe
	og = bU
	goto e5
ao:
	oa = *(*int32)(unsafe.Add(a, uint32(bR+n7*12)+16))
	ob = k - oa
	oc = ob >> 31
	if uint32(ob^oc-oc) < uint32(n8) {
		goto fc
	}
	od = n9
fd:
	bU = od
	goto an
fe:
	dQ = hy + 592
	nX = 0
	bS = 98
	nY = k
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	n0 = k - nZ
	n1 = 31
	n2 = n0 >> (uint(n1) % 32)
	dR = n0 ^ n2 - n2
	n3 = *(*int32)(unsafe.Add(a, uint32(dQ-12)))
	n4 = k - n3
	n5 = n4 >> (uint(n1) % 32)
	dS = n4 ^ n5 - n5
	w7 = base.B2i32(uint32(dS) < uint32(bS))
	if uint32(dS) < uint32(bS) {
		goto fg
	}
	bT = bS
fh:
	w8 = base.B2i32(uint32(dR) < uint32(bT))
	if uint32(dR) < uint32(bT) {
		goto fi
	}
	hz = bT
fj:
	if uint32(dS) < uint32(bS) {
		goto fk
	}
	n6 = nY
fl:
	if uint32(dR) < uint32(bT) {
		goto fm
	}
	dT = n6
fn:
	hA = nX + 2
	if dP&-2 != hA {
		dQ = dQ + 24
		nX = hA
		bS = hz
		nY = dT
		goto ff
	}
	if dP&1 == 0 {
		bU = dT
		goto an
	}
	n7 = hA
	n8 = hz
	n9 = dT
	goto ao
e4:
	if dP != 1 {
		goto fe
	}
	n7 = 0
	n8 = 98
	n9 = k
	goto ao
fg:
	bT = dS
	goto fh
fi:
	hz = dR
	goto fj
fk:
	n6 = n3
	goto fl
fm:
	dT = nZ
	goto fn
fc:
	od = oa
	goto fd
e6:
	oh = og
	goto e7
fa:
	oi = bU
	goto fb
eU:
	ok = 64
	goto eV
eW:
	om = ol
	goto eX
eY:
	af = ok
	goto eZ
e0:
	op = 48
	if hC <= op {
		goto fo
	}
	oq = hC
fp:
	T = oq
	goto f
fo:
	oq = op
	goto fp
e1:
	hD = af & 63
	if uint32(hD) < 10 {
		T = af
		goto f
	}
	or = af & 192
	if uint32(hD) <= 31 {
		goto fq
	}
	os = 54
	if uint32(hD) < uint32(os) {
		goto fr
	}
	ot = af
fs:
	T = ot
	goto f
fq:
	T = or | 10
	goto f
fr:
	ot = or | os
	goto fs
e2:
	if 29 < uint32(hE) {
		hG = bc
		goto am
	}
	xc = base.I32_div_s(dO*((30-hE)&65535), int32(20))
	hF = xc
	goto e3
cI:
	ow = ov - T
	goto cJ
cK:
	ox = bb
	goto cL
cM:
	r = j
	ag = 0
	v = dU
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = r + 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if aP&4 != 0 {
		Y = ag
		Z = v
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if l == 0 {
		goto fu
	}
	xe = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if xe != 0 {
		goto fv
	}
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if v == 0 {
		goto fw
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	xK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	xL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = xL - be
	eh = 0
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if ei&4 == eh {
		D = ak
		goto ap
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	ca = ia + i*516 + 48
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+212)))
	if xM != 0 {
		D = ak
		goto ap
	}
	qU = ak >> 31
	h = ak ^ qU - qU
	if i != 0 {
		goto fx
	}
	if ei&1 == 0 {
		goto aq
	}
fy:
	ej = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if ej != 0 {
		goto fz
	}
	rd = (h + 32) & 2147483584
	re = h
fA:
	if h < rd|48 {
		goto fB
	}
	rf = h
fC:
	X = rf
fD:
	if i != 0 {
		goto fE
	}
	if ei&8 != 0 {
		goto fF
	}
	if X <= 47 {
		goto fG
	}
	if uint32(X) <= 127 {
		goto fH
	}
	q = (X + 32) & 2147483584
a:
	rx = 0
	if ak < rx {
		goto fI
	}
	ry = q
fJ:
	D = ry
ap:
	if qT&4 != 0 {
		goto fK
	}
	rz = be - xJ + xK
	cf = rz + ak>>1
	if D <= 95 {
		goto fL
	}
	rL = rz + 32
	rM = -64
	rN = rL & rM
	rO = (rL+ak)&rM - D
	rP = int32(uint32(D) >> 1)
	rQ = rN + rP - cf
	rR = 31
	rS = rQ >> (uint(rR) % 32)
	rT = rO + (rP - cf)
	rU = rT >> (uint(rR) % 32)
	if uint32(rQ^rS-rS) < uint32(rT^rU-rU) {
		goto fM
	}
	ik = rO
fN:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ik
	rV = D + ik
fO:
	rW = rV
	rX = l
fP:
	rY = 4
	xV = aP | rY
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(xV)
	*(*int32)(unsafe.Add(a, uint32(rX)+8)) = rW
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	xX = xW | rY
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(xX)
	if uint32(r) <= uint32(j) {
		Y = ag
		Z = v
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(r-36)))
	rZ = r + 8
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if bW == 0 {
		goto fQ
	}
	if eo <= r0 {
		Y = ag
		Z = v
		goto j
	}
fR:
	xY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r1 = xY - eo
	r2 = r1 >> 31
	if uint32(r1^r2-r2) < 17 {
		Y = ag
		Z = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(rZ))) = eo
	Y = ag
	Z = v
j:
	r3 = r + 44
	if uint32(r3) < uint32(ae) {
		r = r3
		ag = Y
		v = Z
		goto ft
	}
	r4 = base.B2i32(Y&255 != 0)
	il = Z
	goto cN
fu:
	Y = 1
	Z = v
	goto j
fv:
	oB = 4
	xf = *(*int32)(unsafe.Add(a, uint32(r+oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = xf - oC
	oD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dW = oD - oC
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if dX&oB == 0 {
		hQ = aQ
		goto ar
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	bX = hI + i*516 + 48
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+212)))
	if xh != 0 {
		hQ = aQ
		goto ar
	}
	oE = aQ >> 31
	e = aQ ^ oE - oE
	if i != 0 {
		goto fS
	}
	if dX&1 == 0 {
		goto as
	}
fT:
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dY != 0 {
		goto fU
	}
	oX = (e + 32) & 2147483584
	oY = e
fV:
	if e < oX|48 {
		goto fW
	}
	oZ = e
fX:
	U = oZ
fY:
	if i != 0 {
		goto fZ
	}
	if dX&8 != 0 {
		goto f0
	}
	if U <= 47 {
		goto f1
	}
	if uint32(U) <= 127 {
		goto f2
	}
	n = (U + 32) & 2147483584
b:
	ph = 0
	if aQ < ph {
		goto f3
	}
	pi = n
f4:
	hQ = pi
ar:
	xo = aP | 4
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(xo)
	*(*int32)(unsafe.Add(a, uint32(r+8))) = hQ + oD
	Y = ag
	Z = v
	goto j
as:
	if uint32(e) < 80 {
		goto f5
	}
	o6 = e
f6:
	o7 = 56
	if uint32(e) <= uint32(o7) {
		goto f7
	}
	o8 = e
f8:
	if xg&1 != 0 {
		goto f9
	}
	ah = o8
ga:
	xk = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if xk == 0 {
		n = ah
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	o9 = ah - hL
	pa = o9 >> 31
	if uint32(o9^pa-pa) <= 39 {
		goto gb
	}
	if uint32(ah) <= 191 {
		goto gc
	}
	bd = 0
	if base.B2i32(base.B2i32(bd < aQ)&base.B2i32(bd < dW) == bd)&base.B2i32(bd <= aQ&dW) != 0 {
		hP = bd
		goto at
	}
	xl = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+88))
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(xm)+12)))
	if 10 <= uint32(hN) {
		goto gd
	}
	hO = dW
ge:
	pg = hO >> 31
	hP = hO ^ pg - pg
at:
	n = (ah - hP + 32) & -64
	goto b
fS:
	if dX&2 != 0 {
		goto fT
	}
	if base.B2i32(aP&2 == 0)|base.B2i32(192 <= uint32(e)) != 0 {
		goto as
	}
	n = e
	goto b
gf:
	if oW-48 < e {
		goto gg
	}
	o0 = e
gh:
	U = o0
	goto fY
au:
	oW = (b0 + 32) & -64
	if e < b0 {
		goto gf
	}
	oX = oW
	oY = b0
	goto fV
av:
	oS = *(*int32)(unsafe.Add(a, uint32(bX+oP*12)+16))
	oT = e - oS
	oU = oT >> 31
	if uint32(oT^oU-oU) < uint32(oQ) {
		goto gi
	}
	oV = oR
gj:
	b0 = oV
	goto au
gk:
	dZ = i*516 + hI + 76
	oF = 0
	bY = 98
	oG = e
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	oI = e - oH
	oJ = 31
	oK = oI >> (uint(oJ) % 32)
	d0 = oI ^ oK - oK
	oL = *(*int32)(unsafe.Add(a, uint32(dZ-12)))
	oM = e - oL
	oN = oM >> (uint(oJ) % 32)
	d1 = oM ^ oN - oN
	xi = base.B2i32(uint32(d1) < uint32(bY))
	if uint32(d1) < uint32(bY) {
		goto gm
	}
	bZ = bY
gn:
	xj = base.B2i32(uint32(d0) < uint32(bZ))
	if uint32(d0) < uint32(bZ) {
		goto gp
	}
	hJ = bZ
gq:
	if uint32(d1) < uint32(bY) {
		goto gr
	}
	oO = oG
gs:
	if uint32(d0) < uint32(bZ) {
		goto gt
	}
	d2 = oO
gu:
	hK = oF + 2
	if dY&-2 != hK {
		dZ = dZ + 24
		oF = hK
		bY = hJ
		oG = d2
		goto gl
	}
	if dY&1 == 0 {
		b0 = d2
		goto au
	}
	oP = hK
	oQ = hJ
	oR = d2
	goto av
fU:
	if dY != 1 {
		goto gk
	}
	oP = 0
	oQ = 98
	oR = e
	goto av
gm:
	bZ = d1
	goto gn
gp:
	hJ = d0
	goto gq
gr:
	oO = oL
	goto gs
gt:
	d2 = oH
	goto gu
gi:
	oV = oS
	goto gj
fW:
	oZ = oY
	goto fX
gg:
	o0 = b0
	goto gh
fZ:
	o1 = 64
	if U < o1 {
		n = o1
		goto b
	}
	n = (U + 16) & 2147483584
	goto b
f0:
	o2 = 64
	if U < o2 {
		n = o2
		goto b
	}
	n = (U + 32) & 2147483584
	goto b
f1:
	n = (U - -64) >> 1
	goto b
f2:
	o3 = (U + 22) & 192
	o4 = o3 - e
	o5 = o4 >> 31
	if uint32(o4^o5-o5) < 16 {
		n = o3
		goto b
	}
	if !(47 < uint32(e)) {
		n = int32(uint32(e)>>1) | 32
		goto b
	}
	n = e
	goto b
f5:
	o6 = 64
	goto f6
f7:
	o8 = o7
	goto f8
f9:
	ah = o6
	goto ga
gb:
	pb = 48
	if hL <= pb {
		goto gv
	}
	pc = hL
gw:
	n = pc
	goto b
gv:
	pc = pb
	goto gw
gc:
	hM = ah & 63
	if uint32(hM) < 10 {
		n = ah
		goto b
	}
	pd = ah & 192
	if uint32(hM) <= 31 {
		goto gx
	}
	pe = 54
	if uint32(hM) < uint32(pe) {
		goto gy
	}
	pf = ah
gz:
	n = pf
	goto b
gx:
	n = pd | 10
	goto b
gy:
	pf = pd | pe
	goto gz
gd:
	if 29 < uint32(hN) {
		hP = bd
		goto at
	}
	xn = base.I32_div_s(dW*((30-hN)&65535), int32(20))
	hO = xn
	goto ge
f3:
	pi = ph - n
	goto f4
fw:
	xp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = xp - be
	d3 = 0
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if d4&4 == d3 {
		az = s
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	b1 = hR + i*516 + 48
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+212)))
	if xr != 0 {
		az = s
		goto aw
	}
	pj = s >> 31
	f = s ^ pj - pj
	if i != 0 {
		goto gA
	}
	if d4&1 == 0 {
		goto ax
	}
gB:
	d5 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if d5 != 0 {
		goto gC
	}
	pC = (f + 32) & 2147483584
	pD = f
gD:
	if f < pC|48 {
		goto gE
	}
	pE = f
gF:
	V = pE
gG:
	if i != 0 {
		goto gH
	}
	if d4&8 != 0 {
		goto gI
	}
	if V <= 47 {
		goto gJ
	}
	if uint32(V) <= 127 {
		goto gK
	}
	o = (V + 32) & 2147483584
c:
	pW = 0
	if s < pW {
		goto gL
	}
	pX = o
gM:
	az = pX
aw:
	if az <= 95 {
		goto gN
	}
	qb = (be + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(r+8))) = qb
	h0 = qb
gO:
	qc = 4
	qd = aP | qc
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(qd)
	ea = h0 - be
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if eb&qc == 0 {
		h9 = s
		goto ay
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	b6 = h1 + i*516 + 48
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+212)))
	if xC != 0 {
		h9 = s
		goto ay
	}
	qe = s >> 31
	g = s ^ qe - qe
	if i != 0 {
		goto gP
	}
	if eb&1 == 0 {
		goto az
	}
gQ:
	ec = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if ec != 0 {
		goto gR
	}
	qx = (g + 32) & 2147483584
	qy = g
gS:
	if g < qx|48 {
		goto gT
	}
	qz = g
gU:
	W = qz
gV:
	if i != 0 {
		goto gW
	}
	if eb&8 != 0 {
		goto gX
	}
	if W <= 47 {
		goto gY
	}
	if uint32(W) <= 127 {
		goto gZ
	}
	p = (W + 32) & 2147483584
d:
	qR = 0
	if s < qR {
		goto g0
	}
	qS = p
g1:
	h9 = qS
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h9 + h0
	Y = ag
	Z = r
	goto j
ax:
	if uint32(f) < 80 {
		goto g2
	}
	pL = f
g3:
	pM = 56
	if uint32(f) <= uint32(pM) {
		goto g4
	}
	pN = f
g5:
	if aP&1 != 0 {
		goto g6
	}
	ai = pN
g7:
	xu = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if xu == 0 {
		o = ai
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	pO = ai - hU
	pP = pO >> 31
	if uint32(pO^pP-pP) <= 39 {
		goto g8
	}
	if uint32(ai) <= 191 {
		goto g9
	}
	b5 = 0
	if base.B2i32(base.B2i32(b5 < s)&0 == b5)&base.B2i32(b5 <= s&d3) != 0 {
		hY = b5
		goto aA
	}
	xv = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+88))
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(xw)+12)))
	if 10 <= uint32(hW) {
		goto ha
	}
	hX = d3
hb:
	pV = hX >> 31
	hY = hX ^ pV - pV
aA:
	o = (ai - hY + 32) & -64
	goto c
gA:
	if d4&2 != 0 {
		goto gB
	}
	if base.B2i32(xq&2 == 0)|base.B2i32(192 <= uint32(f)) != 0 {
		goto ax
	}
	o = f
	goto c
hc:
	if pB-48 < f {
		goto hd
	}
	pF = f
he:
	V = pF
	goto gG
aB:
	pB = (b4 + 32) & -64
	if f < b4 {
		goto hc
	}
	pC = pB
	pD = b4
	goto gD
aC:
	px = *(*int32)(unsafe.Add(a, uint32(b1+pu*12)+16))
	py = f - px
	pz = py >> 31
	if uint32(py^pz-pz) < uint32(pv) {
		goto hf
	}
	pA = pw
hg:
	b4 = pA
	goto aB
hh:
	d6 = i*516 + hR + 76
	pk = 0
	b2 = 98
	pl = f
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = *(*int32)(unsafe.Add(a, uint32(d6)))
	pn = f - pm
	po = 31
	pp = pn >> (uint(po) % 32)
	d7 = pn ^ pp - pp
	pq = *(*int32)(unsafe.Add(a, uint32(d6-12)))
	pr = f - pq
	ps = pr >> (uint(po) % 32)
	d8 = pr ^ ps - ps
	xs = base.B2i32(uint32(d8) < uint32(b2))
	if uint32(d8) < uint32(b2) {
		goto hj
	}
	b3 = b2
hk:
	xt = base.B2i32(uint32(d7) < uint32(b3))
	if uint32(d7) < uint32(b3) {
		goto hl
	}
	hS = b3
hm:
	if uint32(d8) < uint32(b2) {
		goto hn
	}
	pt = pl
ho:
	if uint32(d7) < uint32(b3) {
		goto hp
	}
	d9 = pt
hq:
	hT = pk + 2
	if d5&-2 != hT {
		d6 = d6 + 24
		pk = hT
		b2 = hS
		pl = d9
		goto hi
	}
	if d5&1 == 0 {
		b4 = d9
		goto aB
	}
	pu = hT
	pv = hS
	pw = d9
	goto aC
gC:
	if d5 != 1 {
		goto hh
	}
	pu = 0
	pv = 98
	pw = f
	goto aC
hj:
	b3 = d8
	goto hk
hl:
	hS = d7
	goto hm
hn:
	pt = pq
	goto ho
hp:
	d9 = pm
	goto hq
hf:
	pA = px
	goto hg
gE:
	pE = pD
	goto gF
hd:
	pF = b4
	goto he
gH:
	pG = 64
	if V < pG {
		o = pG
		goto c
	}
	o = (V + 16) & 2147483584
	goto c
gI:
	pH = 64
	if V < pH {
		o = pH
		goto c
	}
	o = (V + 32) & 2147483584
	goto c
gJ:
	o = (V - -64) >> 1
	goto c
gK:
	pI = (V + 22) & 192
	pJ = pI - f
	pK = pJ >> 31
	if uint32(pJ^pK-pK) < 16 {
		o = pI
		goto c
	}
	if !(47 < uint32(f)) {
		o = int32(uint32(f)>>1) | 32
		goto c
	}
	o = f
	goto c
g2:
	pL = 64
	goto g3
g4:
	pN = pM
	goto g5
g6:
	ai = pL
	goto g7
g8:
	pQ = 48
	if hU <= pQ {
		goto hr
	}
	pR = hU
hs:
	o = pR
	goto c
hr:
	pR = pQ
	goto hs
g9:
	hV = ai & 63
	if uint32(hV) < 10 {
		o = ai
		goto c
	}
	pS = ai & 192
	if uint32(hV) <= 31 {
		goto ht
	}
	pT = 54
	if uint32(hV) < uint32(pT) {
		goto hu
	}
	pU = ai
hv:
	o = pU
	goto c
ht:
	o = pS | 10
	goto c
hu:
	pU = pS | pT
	goto hv
ha:
	if 29 < uint32(hW) {
		hY = b5
		goto aA
	}
	xx = base.I32_div_s(d3*((30-hW)&65535), int32(20))
	hX = xx
	goto hb
gL:
	pX = pW - o
	goto gM
gN:
	pY = r + 8
	xy = base.I32_div_s(az, int32(-2))
	hZ = s>>1 + be
	pZ = (hZ + 32) & -64
	xz = base.B2i32(az < 65)
	if az < 65 {
		goto hw
	}
	p0 = -38
hx:
	p1 = pZ + p0
	if az < 65 {
		goto hy
	}
	p2 = 26
hz:
	p3 = pZ | p2
	p4 = hZ - p1
	p5 = 31
	p6 = p4 >> (uint(p5) % 32)
	p7 = hZ - p3
	p8 = p7 >> (uint(p5) % 32)
	if uint32(p4^p6-p6) < uint32(p7^p8-p8) {
		goto hA
	}
	p9 = p3
hB:
	qa = xy + p9
	*(*int32)(unsafe.Add(a, uint32(pY))) = qa
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az + qa
	xA = *(*int32)(unsafe.Add(a, uint32(pY)))
	h0 = xA
	goto gO
hw:
	p0 = -32
	goto hx
hy:
	p2 = 32
	goto hz
hA:
	p9 = p1
	goto hB
az:
	if uint32(g) < 80 {
		goto hC
	}
	qG = g
hD:
	qH = 56
	if uint32(g) <= uint32(qH) {
		goto hE
	}
	qI = g
hF:
	if qd&1 != 0 {
		goto hG
	}
	aj = qI
hH:
	xF = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if xF == 0 {
		p = aj
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	qJ = aj - h4
	qK = qJ >> 31
	if uint32(qJ^qK-qK) <= 39 {
		goto hI
	}
	if uint32(aj) <= 191 {
		goto hJ
	}
	bf = 0
	if base.B2i32(base.B2i32(bf < s)&base.B2i32(bf < ea) == bf)&base.B2i32(bf <= s&ea) != 0 {
		h8 = bf
		goto aD
	}
	xG = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+88))
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(xH)+12)))
	if 10 <= uint32(h6) {
		goto hK
	}
	h7 = ea
hL:
	qQ = h7 >> 31
	h8 = h7 ^ qQ - qQ
aD:
	p = (aj - h8 + 32) & -64
	goto d
gP:
	if eb&2 != 0 {
		goto gQ
	}
	if base.B2i32(xB&2 == 0)|base.B2i32(192 <= uint32(g)) != 0 {
		goto az
	}
	p = g
	goto d
hM:
	if qw-48 < g {
		goto hN
	}
	qA = g
hO:
	W = qA
	goto gV
aE:
	qw = (b9 + 32) & -64
	if g < b9 {
		goto hM
	}
	qx = qw
	qy = b9
	goto gS
aF:
	qs = *(*int32)(unsafe.Add(a, uint32(b6+qp*12)+16))
	qt = g - qs
	qu = qt >> 31
	if uint32(qt^qu-qu) < uint32(qq) {
		goto hP
	}
	qv = qr
hQ:
	b9 = qv
	goto aE
hR:
	ed = i*516 + h1 + 76
	qf = 0
	b7 = 98
	qg = g
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ed)))
	qi = g - qh
	qj = 31
	qk = qi >> (uint(qj) % 32)
	ee = qi ^ qk - qk
	ql = *(*int32)(unsafe.Add(a, uint32(ed-12)))
	qm = g - ql
	qn = qm >> (uint(qj) % 32)
	ef = qm ^ qn - qn
	xD = base.B2i32(uint32(ef) < uint32(b7))
	if uint32(ef) < uint32(b7) {
		goto hT
	}
	b8 = b7
hU:
	xE = base.B2i32(uint32(ee) < uint32(b8))
	if uint32(ee) < uint32(b8) {
		goto hV
	}
	h2 = b8
hW:
	if uint32(ef) < uint32(b7) {
		goto hX
	}
	qo = qg
hY:
	if uint32(ee) < uint32(b8) {
		goto hZ
	}
	eg = qo
h0:
	h3 = qf + 2
	if ec&-2 != h3 {
		ed = ed + 24
		qf = h3
		b7 = h2
		qg = eg
		goto hS
	}
	if ec&1 == 0 {
		b9 = eg
		goto aE
	}
	qp = h3
	qq = h2
	qr = eg
	goto aF
gR:
	if ec != 1 {
		goto hR
	}
	qp = 0
	qq = 98
	qr = g
	goto aF
hT:
	b8 = ef
	goto hU
hV:
	h2 = ee
	goto hW
hX:
	qo = ql
	goto hY
hZ:
	eg = qh
	goto h0
hP:
	qv = qs
	goto hQ
gT:
	qz = qy
	goto gU
hN:
	qA = b9
	goto hO
gW:
	qB = 64
	if W < qB {
		p = qB
		goto d
	}
	p = (W + 16) & 2147483584
	goto d
gX:
	qC = 64
	if W < qC {
		p = qC
		goto d
	}
	p = (W + 32) & 2147483584
	goto d
gY:
	p = (W - -64) >> 1
	goto d
gZ:
	qD = (W + 22) & 192
	qE = qD - g
	qF = qE >> 31
	if uint32(qE^qF-qF) < 16 {
		p = qD
		goto d
	}
	if !(47 < uint32(g)) {
		p = int32(uint32(g)>>1) | 32
		goto d
	}
	p = g
	goto d
hC:
	qG = 64
	goto hD
hE:
	qI = qH
	goto hF
hG:
	aj = qG
	goto hH
hI:
	qL = 48
	if h4 <= qL {
		goto h1
	}
	qM = h4
h2:
	p = qM
	goto d
h1:
	qM = qL
	goto h2
hJ:
	h5 = aj & 63
	if uint32(h5) < 10 {
		p = aj
		goto d
	}
	qN = aj & 192
	if uint32(h5) <= 31 {
		goto h3
	}
	qO = 54
	if uint32(h5) < uint32(qO) {
		goto h4
	}
	qP = aj
h5:
	p = qP
	goto d
h3:
	p = qN | 10
	goto d
h4:
	qP = qN | qO
	goto h5
hK:
	if 29 < uint32(h6) {
		h8 = bf
		goto aD
	}
	xI = base.I32_div_s(ea*((30-h6)&65535), int32(20))
	h7 = xI
	goto hL
g0:
	qS = qR - p
	goto g1
aq:
	if uint32(h) < 80 {
		goto h6
	}
	rm = h
h7:
	rn = 56
	if uint32(h) <= uint32(rn) {
		goto h8
	}
	ro = h
h9:
	if aP&1 != 0 {
		goto ia
	}
	al = ro
ib:
	xP = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if xP == 0 {
		q = al
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	rp = al - id
	rq = rp >> 31
	if uint32(rp^rq-rq) <= 39 {
		goto ic
	}
	if uint32(al) <= 191 {
		goto id
	}
	ce = 0
	if base.B2i32(base.B2i32(ce < ak)&0 == ce)&base.B2i32(ce <= ak&eh) != 0 {
		ii = ce
		goto aG
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+88))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(xR)+12)))
	if 10 <= uint32(ig) {
		goto ie
	}
	ih = eh
ig:
	rw = ih >> 31
	ii = ih ^ rw - rw
aG:
	q = (al - ii + 32) & -64
	goto a
fx:
	if ei&2 != 0 {
		goto fy
	}
	if base.B2i32(qT&2 == 0)|base.B2i32(192 <= uint32(h)) != 0 {
		goto aq
	}
	q = h
	goto a
ih:
	if rc-48 < h {
		goto ii
	}
	rg = h
ij:
	X = rg
	goto fD
aH:
	rc = (cd + 32) & -64
	if h < cd {
		goto ih
	}
	rd = rc
	re = cd
	goto fA
aI:
	q8 = *(*int32)(unsafe.Add(a, uint32(ca+q5*12)+16))
	q9 = h - q8
	ra = q9 >> 31
	if uint32(q9^ra-ra) < uint32(q6) {
		goto ik
	}
	rb = q7
il:
	cd = rb
	goto aH
im:
	ek = i*516 + ia + 76
	qV = 0
	cb = 98
	qW = h
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ek)))
	qY = h - qX
	qZ = 31
	q0 = qY >> (uint(qZ) % 32)
	el = qY ^ q0 - q0
	q1 = *(*int32)(unsafe.Add(a, uint32(ek-12)))
	q2 = h - q1
	q3 = q2 >> (uint(qZ) % 32)
	em = q2 ^ q3 - q3
	xN = base.B2i32(uint32(em) < uint32(cb))
	if uint32(em) < uint32(cb) {
		goto io
	}
	cc = cb
ip:
	xO = base.B2i32(uint32(el) < uint32(cc))
	if uint32(el) < uint32(cc) {
		goto iq
	}
	ib = cc
ir:
	if uint32(em) < uint32(cb) {
		goto is
	}
	q4 = qW
it:
	if uint32(el) < uint32(cc) {
		goto iu
	}
	en = q4
iv:
	ic = qV + 2
	if ej&-2 != ic {
		ek = ek + 24
		qV = ic
		cb = ib
		qW = en
		goto in
	}
	if ej&1 == 0 {
		cd = en
		goto aH
	}
	q5 = ic
	q6 = ib
	q7 = en
	goto aI
fz:
	if ej != 1 {
		goto im
	}
	q5 = 0
	q6 = 98
	q7 = h
	goto aI
io:
	cc = em
	goto ip
iq:
	ib = el
	goto ir
is:
	q4 = q1
	goto it
iu:
	en = qX
	goto iv
ik:
	rb = q8
	goto il
fB:
	rf = re
	goto fC
ii:
	rg = cd
	goto ij
fE:
	rh = 64
	if X < rh {
		q = rh
		goto a
	}
	q = (X + 16) & 2147483584
	goto a
fF:
	ri = 64
	if X < ri {
		q = ri
		goto a
	}
	q = (X + 32) & 2147483584
	goto a
fG:
	q = (X - -64) >> 1
	goto a
fH:
	rj = (X + 22) & 192
	rk = rj - h
	rl = rk >> 31
	if uint32(rk^rl-rl) < 16 {
		q = rj
		goto a
	}
	if !(47 < uint32(h)) {
		q = int32(uint32(h)>>1) | 32
		goto a
	}
	q = h
	goto a
h6:
	rm = 64
	goto h7
h8:
	ro = rn
	goto h9
ia:
	al = rm
	goto ib
ic:
	rr = 48
	if id <= rr {
		goto iw
	}
	rs = id
ix:
	q = rs
	goto a
iw:
	rs = rr
	goto ix
id:
	ie = al & 63
	if uint32(ie) < 10 {
		q = al
		goto a
	}
	rt = al & 192
	if uint32(ie) <= 31 {
		goto iy
	}
	ru = 54
	if uint32(ie) < uint32(ru) {
		goto iz
	}
	rv = al
iA:
	q = rv
	goto a
iy:
	q = rt | 10
	goto a
iz:
	rv = rt | ru
	goto iA
ie:
	if 29 < uint32(ig) {
		ii = ce
		goto aG
	}
	xS = base.I32_div_s(eh*((30-ig)&65535), int32(20))
	ih = xS
	goto ig
fI:
	ry = rx - q
	goto fJ
fK:
	xT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	rW = xT - D
	rX = r
	goto fP
fL:
	rA = (cf + 32) & -64
	xU = base.B2i32(D < 65)
	if D < 65 {
		goto iB
	}
	rB = -38
iC:
	rC = rA + rB
	if D < 65 {
		goto iD
	}
	rD = 26
iE:
	rE = rA | rD
	rF = cf - rC
	rG = 31
	rH = rF >> (uint(rG) % 32)
	rI = cf - rE
	rJ = rI >> (uint(rG) % 32)
	if uint32(rF^rH-rH) < uint32(rI^rJ-rJ) {
		goto iF
	}
	ij = rE
iG:
	rK = base.I32_div_s(D, int32(2))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ij - rK
	rV = rK + ij
	goto fO
iB:
	rB = -32
	goto iC
iD:
	rD = 32
	goto iE
iF:
	ij = rC
	goto iG
fM:
	ik = rN
	goto fN
fQ:
	if eo < r0 {
		goto fR
	}
	Y = ag
	Z = v
	goto j
cO:
	r5 = 88
	r6 = 176
	in = j
	goto cP
cQ:
	x5 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = x5 - io
	goto cR
cS:
	x6 = *(*int32)(unsafe.Add(a, uint32(j)+360))
	*(*int32)(unsafe.Add(a, uint32(j)+360)) = x6 - io
	x7 = *(*int32)(unsafe.Add(a, uint32(j)+492))
	*(*int32)(unsafe.Add(a, uint32(j)+492)) = x7 - io
	goto cT
cU:
	d = j
	iq = j - 44
	aA = il
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ir&4 != 0 {
		ao = aA
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cg == 0 {
		goto H
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = sb - sc
	sd = ch >> 31
	se = ch ^ sd - sd
	if 95 < uint32(se) {
		goto H
	}
	yc = base.B2i32(ch < 0)
	if ch < 0 {
		goto iI
	}
	ci = cg
iJ:
	sf = *(*int32)(unsafe.Add(a, uint32(ci)+36))
	yd = *(*int32)(unsafe.Add(a, uint32(sf)+36))
	ep = *(*int32)(unsafe.Add(a, uint32(yd)+28))
	ye = *(*int32)(unsafe.Add(a, uint32(sf)+40))
	eq = *(*int32)(unsafe.Add(a, uint32(ye)+28))
	if ep < eq {
		goto iK
	}
	is = eq
iL:
	sg = *(*int32)(unsafe.Add(a, uint32(ci)+40))
	yf = *(*int32)(unsafe.Add(a, uint32(sg)+36))
	er = *(*int32)(unsafe.Add(a, uint32(yf)+28))
	yg = *(*int32)(unsafe.Add(a, uint32(sg)+40))
	es = *(*int32)(unsafe.Add(a, uint32(yg)+28))
	if er < es {
		goto iM
	}
	it = es
iN:
	if is < it {
		goto iO
	}
	et = it
iP:
	if ch < 0 {
		goto iQ
	}
	cj = d
iR:
	sh = *(*int32)(unsafe.Add(a, uint32(cj)+36))
	yh = *(*int32)(unsafe.Add(a, uint32(sh)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(yh)+28))
	yi = *(*int32)(unsafe.Add(a, uint32(sh)+40))
	ev = *(*int32)(unsafe.Add(a, uint32(yi)+28))
	if eu < ev {
		goto iS
	}
	ew = ev
iT:
	si = *(*int32)(unsafe.Add(a, uint32(cj)+40))
	yj = *(*int32)(unsafe.Add(a, uint32(si)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(yj)+28))
	yk = *(*int32)(unsafe.Add(a, uint32(si)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(yk)+28))
	if ex < ey {
		goto iU
	}
	ez = ey
iV:
	if ew < ez {
		goto iW
	}
	if ez <= et {
		iu = ez
		goto aJ
	}
iX:
	iu = et
aJ:
	if eq < ep {
		goto iY
	}
	iv = eq
iZ:
	if es < er {
		goto i0
	}
	iw = es
i1:
	if iw < iv {
		goto i2
	}
	eA = iw
i3:
	if ev < eu {
		goto i4
	}
	eB = ev
i5:
	if ey < ex {
		goto i6
	}
	eC = ey
i7:
	if eC < eB {
		goto i8
	}
	if eA <= eC {
		ix = eC
		goto aK
	}
i9:
	ix = eA
aK:
	if uint32(cj+44) < uint32(ci) {
		goto ja
	}
jb:
	if 79 < uint32(se) {
		goto H
	}
	yp = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	eJ = yp + (sc - sb)
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eJ
	am = eJ
	an = aA
	iK = ir
aM:
	yA = iK | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(yA)
	if uint32(d) <= uint32(j) {
		aS = am
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d-36)))
	if bW == 0 {
		goto jc
	}
	if cm <= am {
		aS = am
		goto p
	}
jd:
	su = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if su == 0 {
		aS = am
		goto p
	}
	yB = *(*int32)(unsafe.Add(a, uint32(su)+8))
	sv = yB - cm
	sw = sv >> 31
	if uint32(sv^sw-sw) < 17 {
		aS = am
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm
	aS = cm
p:
	if uint32(ae) <= uint32(d+44) {
		ao = an
		goto k
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if yC&4 == 0 {
		ao = an
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bW == 0 {
		goto je
	}
	if aS <= iL {
		ao = an
		goto k
	}
jf:
	sx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if sx == 0 {
		ao = an
		goto k
	}
	yD = *(*int32)(unsafe.Add(a, uint32(sx)+8))
	yE = *(*int32)(unsafe.Add(a, uint32(d-36)))
	sy = yD - yE
	sz = sy >> 31
	if uint32(sy^sz-sz) < 17 {
		ao = an
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iL
	ao = an
k:
	sA = 44
	sB = d + sA
	if uint32(sB) < uint32(ae) {
		d = sB
		iq = iq + sA
		aA = ao
		goto iH
	}
	goto cV
H:
	if aA == 0 {
		goto jg
	}
	aR = iq
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	so = base.B2i32(uint32(aR) < uint32(j))
	if so == 0 {
		goto ji
	}
jj:
	cl = d
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = cl + 44
	if uint32(ae) <= uint32(iC) {
		goto aN
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(cl+56))))
	if ys&4 == 0 {
		cl = iC
		goto jk
	}
	if so|base.B2i32(uint32(d) <= uint32(aR))|base.B2i32(uint32(iC) <= uint32(d)) != 0 {
		goto aN
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	sp = *(*int32)(unsafe.Add(a, uint32(cl+48)))
	iE = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if sp == iE {
		eJ = iD
		goto aL
	}
	yt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iF = yt - iE
	yu = *(*int32)(unsafe.Add(a, uint32(cl+52)))
	iG = yu - iD
	eH = sp - iE
	eI = 0
	uW = base.I64_extend_i32_s(eH)
	yv = base.B2i32(eH < eI)
	if eH < eI {
		goto jl
	}
	fH = uW
jm:
	if fH == 0 {
		goto jn
	}
	uX = base.I64_extend_i32_s(iG)
	if iG < 0 {
		goto jo
	}
	uY = uX
jp:
	uZ = base.I64_extend_i32_s(iF)
	if iF < 0 {
		goto jq
	}
	u0 = uZ
jr:
	zr = base.I64_div_u_s(uY*u0+int64(uint64(fH)>>1), fH)
	iH = base.I32_wrap_i64(zr)
js:
	iI = 0
	sq = iF>>31 | 1
	if iG < iI {
		goto jt
	}
	iJ = sq
ju:
	if eH < eI {
		goto jv
	}
	sr = iJ
jw:
	if sr < 0 {
		goto jx
	}
	ss = iH
jy:
	st = ss + iD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = st
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	am = st
	an = aA
	iK = yw
	goto aM
iI:
	ci = d
	goto iJ
iK:
	is = ep
	goto iL
iM:
	it = er
	goto iN
iO:
	et = is
	goto iP
iQ:
	cj = cg
	goto iR
iS:
	ew = eu
	goto iT
iU:
	ez = ex
	goto iV
iW:
	if et < ew {
		goto iX
	}
	iu = ew
	goto aJ
iY:
	iv = ep
	goto iZ
i0:
	iw = er
	goto i1
i2:
	eA = iv
	goto i3
i4:
	eB = eu
	goto i5
i6:
	eC = ex
	goto i7
i8:
	if eB < eA {
		goto i9
	}
	ix = eB
	goto aK
ja:
	ck = cj + 84
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sj = *(*int32)(unsafe.Add(a, uint32(ck-4)))
	yl = *(*int32)(unsafe.Add(a, uint32(sj)+36))
	eD = *(*int32)(unsafe.Add(a, uint32(yl)+28))
	ym = *(*int32)(unsafe.Add(a, uint32(sj)+40))
	eE = *(*int32)(unsafe.Add(a, uint32(ym)+28))
	if eE < eD {
		goto jA
	}
	iy = eE
jB:
	sk = *(*int32)(unsafe.Add(a, uint32(ck)))
	yn = *(*int32)(unsafe.Add(a, uint32(sk)+36))
	eF = *(*int32)(unsafe.Add(a, uint32(yn)+28))
	yo = *(*int32)(unsafe.Add(a, uint32(sk)+40))
	eG = *(*int32)(unsafe.Add(a, uint32(yo)+28))
	if eG < eF {
		goto jC
	}
	iz = eG
jD:
	if iz < iy {
		goto jE
	}
	sl = iz
jF:
	if iu <= sl {
		goto jG
	}
jH:
	if uint32(ck+4) < uint32(ci) {
		ck = ck + 44
		goto jz
	}
	goto jb
jA:
	iy = eD
	goto jB
jC:
	iz = eF
	goto jD
jE:
	sl = iy
	goto jF
jG:
	if eD < eE {
		goto jI
	}
	iA = eE
jJ:
	if eF < eG {
		goto jK
	}
	iB = eG
jL:
	if iA < iB {
		goto jM
	}
	sm = iB
jN:
	if sm <= ix {
		ao = aA
		goto k
	}
	goto jH
jI:
	iA = eD
	goto jJ
jK:
	iB = eF
	goto jL
jM:
	sm = iA
	goto jN
jg:
	yq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sn = (yq + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = sn
	am = sn
	an = d
	iK = ir
	goto aM
ji:
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(aR+12))))
	if yr&4 == 0 {
		aR = aR - 44
		goto jh
	}
	goto jj
aN:
	yx = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	yy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eJ = yx + (yy-yz+16)&-32
	goto aL
jl:
	fH = 0 - uW
	goto jm
jn:
	iH = 2147483647
	goto js
jo:
	uY = 0 - uX
	goto jp
jq:
	u0 = 0 - uZ
	goto jr
jt:
	iJ = iI - sq
	goto ju
jv:
	sr = iI - iJ
	goto jw
jx:
	ss = eI - iH
	goto jy
jc:
	if cm < am {
		goto jd
	}
	aS = am
	goto p
je:
	if aS < iL {
		goto jf
	}
	ao = an
	goto k
cW:
	if iM == 0 {
		goto v
	}
	cn = eK
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sD = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if sD != 0 {
		goto jP
	}
jQ:
	sF = cn + 44
	if uint32(sF) < uint32(sC) {
		cn = sF
		goto jO
	}
	goto v
jP:
	yF = *(*int32)(unsafe.Add(a, uint32(sD)+8))
	yG = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	sE = cn + 36
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = yF
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	yI = yH | 8
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(yI)
	if co != yG {
		sE = co + 32
		goto jR
	}
	goto jQ
cY:
	yJ = *(*int32)(unsafe.Add(a, uint32(sG)+8))
	yK = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	sH = cp + 36
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = yJ
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	yM = yL | 4
	*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(yM)
	if cq != yK {
		sH = cq + 32
		goto jS
	}
	goto cZ
c3:
	eL = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[45])))
	sO = 1
	sP = 2
	cr = eL & sO
	bi = eL
	iS = int32(uint32(eL&sP) >> (uint(sO) % 32))
	aT = int32(uint32(eL&4) >> (uint(sP) % 32))
	goto c5
c2:
	iQ = iP + 1
	iR = iO
	goto c4
c6:
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 1 < sQ {
		sS = sQ
		goto c8
	}
	goto c7
db:
	i0 = eN
	goto dc
dd:
	i1 = eN
	goto de
I:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	tx = 2147483647
	ty = -2147483648
	jp = tx
	jq = ty
	jr = ty
	e8 = 0
	js = tx
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(jo+e8<<2)))
	y2 = *(*int32)(unsafe.Add(a, uint32(e9)+32))
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+32))
	if y3 != e9 {
		goto jU
	}
	cz = jp
	cA = jq
	cB = jr
	cC = js
jV:
	tE = e8 + 1
	if tE != aq {
		jp = cz
		jq = cA
		jr = cB
		e8 = tE
		js = cC
		goto jT
	}
	if base.B2i32(base.B2i32(cz <= cB)&base.B2i32(cB <= cA)|base.B2i32(cz <= cC)&base.B2i32(cC <= cA) == 0)&(base.B2i32(cz < cC)|base.B2i32(cB < cA)) != 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	tF = cy << 2
	jy = *(*int32)(unsafe.Add(a, uint32(aV+tF)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(aW+tF)))
	jz = jy - bn
	if u < jz {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	jA = 0
	jB = aW
	bo = 64
	jC = aV
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jA != cy {
		goto jX
	}
	fe = bo
jY:
	tJ = 4
	tK = jA + 1
	if aq != tK {
		jA = tK
		jB = jB + tJ
		bo = fe
		jC = jC + tJ
		goto jW
	}
	tL = 64
	tM = bi & tL
	jE = bi & 16
	jF = tL - fe
	jG = 0
	if bi&80 == jG {
		cD = jG
		goto aO
	}
	tN = 0
	if base.B2i32(tM != tN)|cr == tN {
		goto jZ
	}
	fm = jz
j0:
	if jE != 0 {
		goto j1
	}
	t0 = bn
j2:
	if aT != 0 {
		goto j3
	}
	t1 = bn
j4:
	if (jF+t1)&63|base.B2i32(191 < fm) != 0 {
		cD = jG
		goto aO
	}
	y9 = base.I32_div_s((fm+32)&-64-fm, int32(2))
	cD = y9
aO:
	if cr != 0 {
		goto j5
	}
	t2 = 0
j6:
	if jE != 0 {
		goto j7
	}
	jR = 0
j8:
	if tM != 0 {
		goto j9
	}
	t3 = jR
ka:
	if aT != 0 {
		goto kb
	}
	t4 = jR
kc:
	jS = t4 + jF
	t5 = -2
	if base.B2i32(jS == 0)|base.B2i32(jS < t5)|base.B2i32(fe < t5)&base.B2i32(67 <= jS) != 0 {
		goto w
	}
	t6 = base.I32_div_s(jz, int32(-8))
	jT = 0
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = jT << 2
	t7 = *(*int32)(unsafe.Add(a, uint32(aW+jU)))
	if t7 <= t6+bn {
		goto J
	}
	za = *(*int32)(unsafe.Add(a, uint32(jU+aV)))
	if za <= t7 {
		goto J
	}
	jV = *(*int32)(unsafe.Add(a, uint32(jU+jo)))
	if jV == 0 {
		goto J
	}
	fn = jV
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zb = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	*(*int32)(unsafe.Add(a, uint32(fn)+20)) = zb + jF
	t8 = *(*int32)(unsafe.Add(a, uint32(fn)+32))
	if t8 != jV {
		fn = t8
		goto ke
	}
J:
	t9 = jT + 1
	if t9 != aq {
		jT = t9
		goto kd
	}
	if base.B2i32(jE == 0)|(aT^1) != 0 {
		goto w
	}
	jW = 0
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = jW << 2
	ua = *(*int32)(unsafe.Add(a, uint32(aW+jX)))
	if ua <= t6+jy {
		goto K
	}
	zc = *(*int32)(unsafe.Add(a, uint32(jX+aV)))
	if zc <= ua {
		goto K
	}
	jY = *(*int32)(unsafe.Add(a, uint32(jX+jo)))
	if jY == 0 {
		goto K
	}
	fo = jY
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zd = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	*(*int32)(unsafe.Add(a, uint32(fo)+20)) = zd + cD
	ub = *(*int32)(unsafe.Add(a, uint32(fo)+32))
	if ub != jY {
		fo = ub
		goto kg
	}
K:
	uc = jW + 1
	if uc != aq {
		jW = uc
		goto kf
	}
	goto w
m:
	cy = bl
	aq = bm
	goto I
aP:
	if e6 == bj {
		bl = e7
		bm = ap
		goto m
	}
	tv = e6 << 2
	y0 = *(*int32)(unsafe.Add(a, uint32(eO+tv)))
	if y0 <= tu {
		bl = e7
		bm = ap
		goto m
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(tv+ct)))
	if y1 < aU {
		goto kh
	}
	tw = e7
ki:
	bl = tw
	bm = ap
	goto m
kj:
	yX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	yY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tk = 0
	eZ = -2147483648
	ji = 2147483647
	e0 = yX
	e1 = yY
	tl = tk
	e2 = tk
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e0)))
	tm = *(*int32)(unsafe.Add(a, uint32(e1)))
	if base.B2i32(jj <= eZ)&(base.B2i32(eZ != jj)|base.B2i32(tm <= ji)) == 0 {
		goto kl
	}
	e3 = eZ
	jk = ji
	tn = tl
km:
	to = 4
	jl = *(*int32)(unsafe.Add(a, uint32(e0+to)))
	tp = *(*int32)(unsafe.Add(a, uint32(e1+to)))
	if base.B2i32(jl <= e3)&(base.B2i32(e3 != jl)|base.B2i32(tp <= jk)) == 0 {
		goto kn
	}
	e4 = e3
	jm = jk
	jn = tn
ko:
	tq = 8
	tr = e0 + tq
	ts = e1 + tq
	e5 = e2 + 2
	if aB&2147483646 != e5 {
		eZ = e4
		ji = jm
		e0 = tr
		e1 = ts
		tl = jn
		e2 = e5
		goto kk
	}
	if aB&1 == 0 {
		goto aQ
	}
	tt = *(*int32)(unsafe.Add(a, uint32(tr)))
	if e4 < tt {
		bl = e5
		bm = aB
		goto m
	}
	if e4 != tt {
		goto aQ
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(ts)))
	if jm < yZ {
		bl = e5
		bm = aB
		goto m
	}
aQ:
	cy = jn
	aq = aB
	goto I
ad:
	sX = 1
	sY = ap & sX
	eO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sZ = ap - sX
	if sZ == 0 {
		goto kp
	}
	s1 = 0
	eP = -2147483648
	eQ = s1
	i4 = 2147483647
	eR = eO
	eS = ct
	s2 = s1
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(eR)))
	s3 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if base.B2i32(i5 <= eP)&(base.B2i32(eP != i5)|base.B2i32(s3 <= i4)) == 0 {
		goto kr
	}
	eT = eP
	i6 = i4
	s4 = s2
ks:
	s5 = 4
	i7 = *(*int32)(unsafe.Add(a, uint32(eR+s5)))
	s6 = *(*int32)(unsafe.Add(a, uint32(eS+s5)))
	if base.B2i32(i7 <= eT)&(base.B2i32(eT != i7)|base.B2i32(s6 <= i6)) == 0 {
		goto kt
	}
	i8 = eT
	i9 = i6
	eU = s4
ku:
	s7 = 8
	ja = eQ + 2
	if ap&2147483646 != ja {
		eP = i8
		eQ = ja
		i4 = i9
		eR = eR + s7
		eS = eS + s7
		s2 = eU
		goto kq
	}
	if sY == 0 {
		bj = eU
		goto L
	}
	jb = i8
	jc = ja
	s8 = i9
	jd = eU
kv:
	s9 = jc << 2
	ta = *(*int32)(unsafe.Add(a, uint32(eO+s9)))
	if ta <= jb {
		goto kw
	}
kx:
	bj = jc
L:
	aU = *(*int32)(unsafe.Add(a, uint32(ct+bj<<2)))
	if sZ == 0 {
		goto ky
	}
	je = 0
	cu = 1
	cv = -2147483648
	eV = eO
	eW = ct
	eX = je
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = cu + (je - bj)
	if tc == 1 {
		bk = cv
		cw = eX
		goto aR
	}
	td = *(*int32)(unsafe.Add(a, uint32(eV)))
	if td <= cv {
		bk = cv
		cw = eX
		goto aR
	}
	jf = *(*int32)(unsafe.Add(a, uint32(eW)))
	yV = base.B2i32(jf < aU)
	if jf < aU {
		goto kA
	}
	te = eX
kB:
	if jf < aU {
		goto kC
	}
	tf = cv
kD:
	bk = tf
	cw = te
aR:
	if tc == 0 {
		eY = bk
		cx = cw
		goto aS
	}
	tg = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	if tg <= bk {
		eY = bk
		cx = cw
		goto aS
	}
	jg = *(*int32)(unsafe.Add(a, uint32(eW+4)))
	yW = base.B2i32(jg < aU)
	if jg < aU {
		goto kE
	}
	th = cw
kF:
	if jg < aU {
		goto kG
	}
	ti = bk
kH:
	eY = ti
	cx = th
aS:
	tj = 8
	jh = cu + 2
	if je-ap&2147483646+jh != 1 {
		cu = jh
		cv = eY
		eV = eV + tj
		eW = eW + tj
		eX = cx
		goto kz
	}
	if sY == 0 {
		bl = cx
		bm = ap
		goto m
	}
	e6 = jh - 1
	tu = eY
	e7 = cx
	goto aP
kI:
	if aT == 0 {
		goto kj
	}
	sW = 2
	if aB == sW {
		cy = 0
		aq = sW
		goto I
	}
	ap = aB
	goto ad
df:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 1 < aB {
		goto kI
	}
	goto dg
kp:
	s0 = 0
	jb = -2147483648
	jc = s0
	s8 = 2147483647
	jd = s0
	goto kv
kr:
	eT = i5
	i6 = s3
	s4 = eQ
	goto ks
kt:
	i8 = i7
	i9 = s6
	eU = eQ + 1
	goto ku
kw:
	if jb != ta {
		bj = jd
		goto L
	}
	yU = *(*int32)(unsafe.Add(a, uint32(s9+ct)))
	if yU <= s8 {
		bj = jd
		goto L
	}
	goto kx
ky:
	tb = 0
	e6 = tb
	tu = -2147483648
	e7 = tb
	goto aP
kA:
	te = cu - 1
	goto kB
kC:
	tf = td
	goto kD
kE:
	th = cu
	goto kF
kG:
	ti = tg
	goto kH
kl:
	e3 = jj
	jk = tm
	tn = e2
	goto km
kn:
	e4 = jl
	jm = tp
	jn = e2 + 1
	goto ko
kh:
	tw = e6
	goto ki
jU:
	fa = jp
	fb = jq
	tz = e9
	fc = jr
	fd = js
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(tz)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(jt)+16))
	if e8 == cy {
		goto kK
	}
	if fb < aC {
		goto kL
	}
	tC = fb
kM:
	if aC < fa {
		goto kN
	}
	tD = fa
kO:
	ju = tD
	jv = tC
	jw = fc
	jx = fd
kP:
	if e9 != jt {
		fa = ju
		fb = jv
		tz = jt
		fc = jw
		fd = jx
		goto kJ
	}
	cz = ju
	cA = jv
	cB = jw
	cC = jx
	goto jV
kK:
	if fc < aC {
		goto kQ
	}
	tA = fc
kR:
	if aC < fd {
		goto kS
	}
	tB = fd
kT:
	ju = fa
	jv = fb
	jw = tA
	jx = tB
	goto kP
kQ:
	tA = aC
	goto kR
kS:
	tB = aC
	goto kT
kL:
	tC = aC
	goto kM
kN:
	tD = aC
	goto kO
jX:
	y4 = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = bn - y4
	y5 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if y5 < bn {
		goto kU
	}
	tG = bo
kV:
	if jD < bo {
		goto kW
	}
	tH = bo
kX:
	if jD < 64 {
		goto kY
	}
	tI = bo
kZ:
	fe = tI
	goto jY
kU:
	tG = jD
	goto kV
kW:
	tH = tG
	goto kX
kY:
	tI = tH
	goto kZ
jZ:
	if aq == 1 {
		goto k0
	}
	tP = 0
	ff = -2147483648
	fg = aV
	fh = tP
	fi = aW
	jH = 2147483647
	tQ = tP
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = *(*int32)(unsafe.Add(a, uint32(fg)))
	tR = *(*int32)(unsafe.Add(a, uint32(fi)))
	if base.B2i32(jI <= ff)&(base.B2i32(ff != jI)|base.B2i32(tR <= jH)) == 0 {
		goto k2
	}
	fj = ff
	jJ = jH
	tS = tQ
k3:
	tT = 4
	jK = *(*int32)(unsafe.Add(a, uint32(fg+tT)))
	tU = *(*int32)(unsafe.Add(a, uint32(fi+tT)))
	if base.B2i32(jK <= fj)&(base.B2i32(fj != jK)|base.B2i32(tU <= jJ)) == 0 {
		goto k4
	}
	jL = fj
	jM = jJ
	fk = tS
k5:
	tV = 8
	jN = fh + 2
	if aq&-2 != jN {
		ff = jL
		fg = fg + tV
		fh = jN
		fi = fi + tV
		jH = jM
		tQ = fk
		goto k1
	}
	if aq&1 == 0 {
		fl = fk
		goto M
	}
	jO = jL
	jP = jN
	tW = jM
	jQ = fk
k6:
	tX = jP << 2
	tY = *(*int32)(unsafe.Add(a, uint32(aV+tX)))
	if tY <= jO {
		goto k7
	}
k8:
	fl = jP
M:
	tZ = fl << 2
	y7 = *(*int32)(unsafe.Add(a, uint32(aV+tZ)))
	y8 = *(*int32)(unsafe.Add(a, uint32(tZ+aW)))
	fm = y7 - y8
	goto j0
k0:
	tO = 0
	jO = -2147483648
	jP = tO
	tW = 2147483647
	jQ = tO
	goto k6
k2:
	fj = jI
	jJ = tR
	tS = fh
	goto k3
k4:
	jL = jK
	jM = tU
	fk = fh + 1
	goto k5
k7:
	if jO != tY {
		fl = jQ
		goto M
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(tX+aW)))
	if y6 <= tW {
		fl = jQ
		goto M
	}
	goto k8
j1:
	t0 = jy
	goto j2
j3:
	t1 = t0
	goto j4
j5:
	t2 = cD
	goto j6
j7:
	jR = t2
	goto j8
j9:
	t3 = cD
	goto ka
kb:
	t4 = t3
	goto kc
di:
	fv = j0
	j1 = uf
	ug = fs
	goto dj
dk:
	fw = j2
	j3 = ui
	cE = fs + 1
	goto dl
dm:
	if fw != um {
		bq = cE
		goto G
	}
	ze = *(*int32)(unsafe.Add(a, uint32(uk)))
	if j3 <= ze {
		bq = cE
		goto G
	}
	goto dn
dp:
	fz = j5
	fA = j6
	uq = fy
	fB = j7
	fC = j8
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(uq)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(j9)+16))
	if fx == bq {
		goto la
	}
	if fA < aD {
		goto lb
	}
	ut = fA
lc:
	if aD < fz {
		goto ld
	}
	uu = fz
le:
	ka = uu
	kb = ut
	kc = fB
	kd = fC
lf:
	if fy != j9 {
		fz = ka
		fA = kb
		uq = j9
		fB = kc
		fC = kd
		goto k9
	}
	cF = ka
	cG = kb
	cH = kc
	cI = kd
	goto dq
la:
	if fB < aD {
		goto lg
	}
	ur = fB
lh:
	if aD < fC {
		goto li
	}
	us = fC
lj:
	ka = fz
	kb = fA
	kc = ur
	kd = us
	goto lf
lg:
	ur = aD
	goto lh
li:
	us = aD
	goto lj
lb:
	ut = aD
	goto lc
ld:
	uu = aD
	goto le
ds:
	zi = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = zi - cJ
	zj = *(*int32)(unsafe.Add(a, uint32(kg)))
	if cJ < zj {
		goto lk
	}
	ux = br
ll:
	if kh < br {
		goto lm
	}
	uy = br
ln:
	if kh < 64 {
		goto lo
	}
	uz = br
lp:
	fD = uz
	goto dt
lk:
	ux = kh
	goto ll
lm:
	uy = ux
	goto ln
lo:
	uz = uy
	goto lp
du:
	uD = uC
	goto dv
dw:
	uE = uD
	goto dx
dA:
	m.StepsLeft = b
	return 0
dC:
	uP = uN
	goto dD
dE:
	uQ = uM
	goto dF
}
func Fn24507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fW, lh, ae, li, lj, lk, fX, ll, lm, ln, fY, lo, fZ, lp, lq, f0 int32
	var lr, q, ls, H, aK, lt, f1, am, lu, lv, lw, bE, f2, bF, lx, f3 int32
	var aL, ly, lz, lA, lB, do, lC, f4, f5, dp, lD, lE, aM, d, c, ax int32
	var e, ay, I, aN, az, aA, lF, lG, D, dq, lH, dr, bk, f6, f7, f8 int32
	var lI, f9, lJ, lK, ds, ga, g, bl, lL, r, lM, gb, bG, lN, dt, gc int32
	var lO, gd, lP, ge, lQ, lR, lS, gf, lT, u, lU, lV, bH, lW, gg, bI int32
	var lX, du, gh, lY, gi, lZ, gj, dv, l3, l4, E, l5, l6, l7, gk, bJ int32
	var l8, dw, gl, l9, gm, ma, gn, mb, mc, bK, md, gp, bL, me, dx, gq int32
	var mf, gr, mg, gs, dy, mh, mi, aB, mj, mk, gt, gu, gv, ml, mm, mn int32
	var gw, gx, mo, gy, mp, af, mq, mr, ms, gz, bM, mt, dz, gA, mu, gB int32
	var mv, dA, mw, mx, bm, my, gC, bN, mz, dB, gD, mA, gE, mB, gF, mC int32
	var mD, dC, mE, gG, bO, mF, dD, gH, mG, gI, mH, gJ, gK, mI, gL, bP int32
	var mJ, dE, gM, mK, gN, mL, gO, gP, mM, mN, gQ, bQ, gR, mO, mP, dF int32
	var mQ, gS, bR, mR, dG, gT, mS, gU, mT, gV, dH, mU, mV, dI, gW, gX int32
	var bS, bT, mW, gY, mX, mY, mZ, m0, bn, gZ, m1, g0, bU, m2, dJ, g1 int32
	var m3, g2, m4, g3, m5, m6, bo, m7, m8, aO, g4, m9, na, nb, g5, g6 int32
	var nc, g7, dK, g8, aC, bV, dL, bW, nd, ne, nf, ng, nh, ni, v, nj int32
	var nk, V, nl, nm, nn, F, no, np, nq, nr, ns, g9, nt, nu, nv, nw int32
	var ha, nx, ny, W, nz, nA, nB, nC, nD, nE, nF, nG, nH, J, hb, nI int32
	var hc, nJ, nK, hd, nL, nM, nN, he, an, hf, nO, ao, hg, nP, nQ, hh int32
	var nR, nS, nT, nU, nV, nW, bX, dM, hi, nX, hj, nY, nZ, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, hk, hl, hm, n9, oa, ob, oc, od, oe, of int32
	var hn, og, oh, oi, oj, ok, ho, ol, om, on, oo, op, oq, or, os, hp int32
	var hq, ot, l, ou, ov, aP, dN, ow, hr, bY, ox, dO, hs, oy, ht, oz int32
	var hu, oA, oB, T, ag, oC, oD, oE, hv, bZ, oF, dP, hw, oG, hx, oH int32
	var hy, oI, oJ, dQ, b0, oK, hz, b1, oL, dR, hA, oM, hB, oN, hC, hD int32
	var hE, dS, oO, oP, aQ, b2, oQ, oR, hF, hG, hH, oS, oT, ap, oU, oV int32
	var hI, hJ, h, oW, X, oX, w, oY, G, oZ, o0, hK, o1, aR, dT, hL int32
	var o2, dU, hM, o3, o4, o5, hN, o6, dV, hO, o7, o8, hP, o9, pa, pb int32
	var pc, pd, pe, pf, pg, dW, hQ, ph, pi, hR, pj, pk, pl, pm, pn, po int32
	var pp, pq, j, dX, pr, b3, ps, pt, aS, dY, hS, pu, dZ, hT, pv, pw int32
	var px, hU, py, d0, y, pz, pA, aT, pB, b4, pC, hV, hW, pD, pE, pF int32
	var pG, aU, b5, hX, pH, pI, pJ, pK, pL, pM, pN, d1, pO, pP, pQ, pR int32
	var pS, pT, pU, hY, pV, pW, n, d2, pX, b6, pY, pZ, aV, d3, hZ, p0 int32
	var d4, h0, p1, p2, p3, h1, p4, d5, O, p5, p6, aW, p7, b7, p8, h2 int32
	var h3, p9, qa, qb, qc, aX, b8, h4, qd, qe, qf, qg, qh, qi, qj, d6 int32
	var qk, ql, aD, h5, qm, h6, h7, K, qn, qo, P, Y, h8, h9, ia, d7 int32
	var d8, b9, ca, d9, ib, ea, eb, cb, cc, ec, ic, cd, ed, ce, cf, ee int32
	var id, ef, ie, ah, aq, ai, aY, qp, eg, cg, ch, eh, ig, ei, ih, ii int32
	var ej, ci, ek, cj, ij, ik, il, el, em, ck, im, en, in, io, eo, ar int32
	var aE, qq, ip, qr, qs, qt, aj, ep, qu, iq, cl, qv, eq, ir, qw, is int32
	var qx, it, bp, cm, er, es, iu, qy, qz, qA, qB, iv, cn, qC, et, iw int32
	var qD, ix, qE, iy, eu, bq, qF, qG, co, iz, qH, iA, cp, qI, ev, iB int32
	var qJ, iC, qK, iD, iE, ew, iF, qL, qM, ex, ey, as, ez, eA, qN, qO int32
	var qP, qQ, cq, iG, qR, iH, cr, qS, eB, iI, qT, iJ, qU, iK, eC, iL int32
	var qV, qW, cs, at, qX, qY, aZ, a0, iM, qZ, q0, q1, Z, iN, q2, q3 int32
	var aa, q4, q5, iO, q6, q7, q8, q9, ra, rb, rc, s, eD, rd, ct, re int32
	var iP, rf, a1, eE, iQ, rg, eF, iR, rh, ri, rj, iS, rk, eG, Q, rl int32
	var rm, a2, rn, cu, ro, iT, iU, rp, rq, rr, rs, a3, cv, iV, rt, ru int32
	var rv, rw, rx, ry, rz, eH, rA, iW, rB, rC, rD, iX, rE, rF, k, eI int32
	var rG, cw, rH, rI, a4, eJ, iY, rJ, eK, iZ, rK, rL, rM, i0, rN, eL int32
	var R, rO, rP, a5, rQ, cx, rR, i1, i2, rS, rT, rU, rV, a6, cy, i3 int32
	var rW, rX, rY, rZ, r0, r1, r2, eM, z, r3, r4, eN, br, r5, r6, r7 int32
	var r8, r9, sa, sb, sc, sd, se, sf, i4, ab, eO, sg, i5, i6, sh, si int32
	var sj, sk, sl, eP, i7, sm, sn, so, sp, sq, sr, ss, i8, st, bs, i9 int32
	var su, ja, cz, sv, eQ, jb, sw, jc, sx, jd, sy, sz, a7, eR, sA, je int32
	var cA, sB, eS, jf, sC, jg, sD, jh, sE, sF, cB, eT, sG, sH, ji, cC int32
	var jj, sI, eU, sJ, cD, sK, t, eV, sL, a8, eW, jk, sM, eX, jl, sN int32
	var sO, sP, jm, sQ, eY, A, sR, sS, eZ, jn, sT, jo, jp, jq, sU, jr int32
	var js, jt, sV, a9, ac, cE, aF, ju, jv, cF, e0, cG, e1, jw, sW, jx int32
	var e2, jy, e3, e4, jz, jA, jB, jC, jD, cH, e5, cI, e6, sX, jE, jF int32
	var jG, jH, e7, e8, jI, jJ, jK, jL, jM, jN, jO, e9, bt, ba, bu, jP int32
	var jQ, ad, au, sY, fa, fb, jR, fc, L, jS, sZ, cJ, s0, s1, s2, fd int32
	var fe, ff, jT, bb, bv, jU, jV, jW, N, s3, jX, cK, jY, s4, s5, s6 int32
	var fg, fh, jZ, j0, j1, j2, s7, j3, bc, j4, s8, j5, j6, j7, aG, j8 int32
	var s9, j9, ka, ta, tb, kb, kc, ak, fi, bw, tc, td, te, aH, cL, fj int32
	var cM, tf, tg, th, ti, tj, tk, bd, kd, ke, tl, fk, tm, tn, kf, to int32
	var tp, f, kg, tq, kh, cN, tr, fl, ki, ts, kj, tt, kk, tu, tv, cO int32
	var tw, kl, cP, tx, fm, km, ty, kn, tz, ko, fn, tA, tB, B, tC, tD int32
	var tE, kp, cQ, tF, fo, kq, tG, kr, tH, ks, tI, tJ, cR, tK, kt, cS int32
	var tL, fp, ku, tM, kv, tN, kw, fq, tO, tP, S, p, tQ, tR, tS, tT int32
	var tU, tV, tW, tX, tY, tZ, kx, t0, t1, t2, ky, kz, t3, t4, t5, t6 int32
	var av, t7, kA, kB, t8, t9, ua, ub, kC, uc, fr, ud, ue, uf, ug, bx int32
	var kD, uh, ui, U, uj, uk, aw, fs, kE, ul, ft, kF, C, um, be, un int32
	var cT, uo, kG, kH, up, uq, ur, us, bf, cU, kI, ut, kJ, uu, kK, kL int32
	var uv, kM, fu, uw, fv, kN, ux, kO, uy, uz, kP, uA, cV, uB, uC, uD int32
	var uE, cW, uF, kQ, uG, al, fw, aI, fx, cX, fy, fz, kR, fA, fB, kS int32
	var kT, kU, uH, kV, kW, uI, uJ, bg, cY, bh, cZ, c0, c1, c2, fC, c3 int32
	var c4, kX, fD, kY, uK, fE, c5, by, c6, c7, c8, c9, da, db, fF, uL int32
	var uM, fG, fH, fI, dc, fJ, fK, fL, fM, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, uN, x, i, fN, o, dd, fO, uO, uP, uQ, uR, uS, aJ, uT, uU int32
	var bz, de, uV, uW, uX, bA, df, uY, uZ, u0, k7, fP, fQ, k8, k9, u1 int32
	var fR, fS, u2, dg, dh, u3, u4, u5, di, dj, u6, u7, u8, u9, va, vb int32
	var vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr int32
	var vs, vt, vu, vv, vw, vx, fT, la, dk, dl, vy, lb, bi, vz, vA, vB int32
	var vC, fU, lc, dm, dn, vD, ld, bj, vE, vF, vG, vH, vI, vJ, vK, vL int32
	var vM, vN, vO, vP, vQ, vR, le int32
	var fV, bB, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, lf, v4 int64
	var v5, v6, v7, v8, v9, wa, wb, wc, lg, wd, we, wf, wg, wh, wi, wj int64
	var wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz int64
	var wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP int64
	var wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5 int64
	var bC, bD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lk, lu, lA, lJ, nu, nE, o4, o7, pc, pe, pk, pm, po, pw, pH, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pM, pS, p2, qd, qf, qi, ri, rt, rv, ry, rL, rW, rY, r1, sO, td
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tm, uB, uD, uO, uQ, vd, vf, vm, vo, vu, vw, vB, vG, vI, vO, vQ
	fW = 0
	lh = m.G0
	ae = lh - 816
	m.G0 = ae
	li = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fW < li {
		goto s
	}
	lj = *(*int32)(unsafe.Add(a, _consts[46]))
	if lj == 2 {
		goto D
	}
	lk = 75679836
	fX = 0
	ll = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ll == fX {
		goto a1
	}
a2:
	ln = *(*int32)(unsafe.Add(a, _consts[46]))
	if ln == 0 {
		goto a3
	}
	lo = *(*int32)(unsafe.Add(a, _consts[46]))
	if lo != 1 {
		fZ = fX
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = le + 816
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	vI = Fn21985(m, o+600)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24519(m, o+576)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24519(m, o+564)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24404(m, o+552)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24512(m, o+528)
	a = m.M
	b = m.StepsLeft
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vO = Fn24090(m, o+444)
	a = m.M
	b = m.StepsLeft
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vQ = Fn24090(m, o+432)
	a = m.M
	b = m.StepsLeft
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	le = o
	goto F
a4:
	fU = 0
	base.MemoryFill(m, i, fU, int32(400))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 2
	lc = 16
	dm = i + lc
	*(*uint8)(unsafe.Add(a, uint32(dm)+10)) = uint8(lc)
	*(*uint16)(unsafe.Add(a, uint32(dm)+8)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(dm))) = 57572596
	dn = i + 28
	vD = 16
	*(*uint8)(unsafe.Add(a, uint32(dn)+10)) = uint8(vD)
	ld = 0
	*(*uint16)(unsafe.Add(a, uint32(dn)+8)) = uint16(ld)
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = ld
	*(*int32)(unsafe.Add(a, uint32(dn))) = 57572596
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+108)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = -2
	vE = 65533
	*(*uint16)(unsafe.Add(a, uint32(i)+76)) = uint16(vE)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bj
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(i)+168)) = bD
	*(*uint16)(unsafe.Add(a, uint32(i)+164)) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = bD
	*(*int32)(unsafe.Add(a, uint32(i)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+128)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = bD
	vF = 65535
	*(*uint16)(unsafe.Add(a, uint32(i)+100)) = uint16(vF)
	*(*int64)(unsafe.Add(a, uint32(i)+136)) = bD
	*(*int64)(unsafe.Add(a, uint32(i)+144)) = bD
	*(*uint16)(unsafe.Add(a, uint32(i)+152)) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+176)) = 12884901888
	m.StepsLeft = b - 1
	vG = Fn21987(m, i+184)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	goto G
s:
	fT = 0
	base.MemoryFill(m, l0, fT, int32(400))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	la = 16
	dk = l0 + la
	*(*uint8)(unsafe.Add(a, uint32(dk)+10)) = uint8(la)
	*(*uint16)(unsafe.Add(a, uint32(dk)+8)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(dk))) = 57572596
	dl = l0 + 28
	vy = 16
	*(*uint8)(unsafe.Add(a, uint32(dl)+10)) = uint8(vy)
	lb = 0
	*(*uint16)(unsafe.Add(a, uint32(dl)+8)) = uint16(lb)
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(dl))) = 57572596
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	vz = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(vz)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bi
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = bC
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bC
	vA = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(vA)
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = bC
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = 12884901888
	m.StepsLeft = b - 1
	vB = Fn21987(m, l0+184)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	le = ae
	goto F
H:
	lr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lr {
		goto s
	}
	q = ae + 416
	ls = m.G0
	H = ls - 128
	m.G0 = H
	m.StepsLeft = b - 1
	aK = Fn23016(m, H - -64, l1)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	f1 = 32
	*(*uint16)(unsafe.Add(a, uint32(H)+32)) = uint16(f1)
	am = H + f1
	m.StepsLeft = b - 1
	lu = Fn23003(m, aK, am, 0, 1)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int64)(unsafe.Add(a, uint32(H)+54)) = fV
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = fV
	lw = 16
	bE = ae + 432
	*(*uint8)(unsafe.Add(a, uint32(bE)+10)) = uint8(lw)
	f2 = 0
	*(*uint16)(unsafe.Add(a, uint32(bE)+8)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(bE))) = 57572596
	bF = ae + 444
	lx = 16
	*(*uint8)(unsafe.Add(a, uint32(bF)+10)) = uint8(lx)
	f3 = 0
	*(*uint16)(unsafe.Add(a, uint32(bF)+8)) = uint16(f3)
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(bF))) = 57572596
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+108)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = -2
	ly = 65533
	*(*uint16)(unsafe.Add(a, uint32(q)+76)) = uint16(ly)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aL
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(q)+168)) = bB
	*(*uint16)(unsafe.Add(a, uint32(q)+164)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+156)) = bB
	*(*int32)(unsafe.Add(a, uint32(q)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+128)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(q)+112)) = bB
	lz = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+100)) = uint16(lz)
	*(*int64)(unsafe.Add(a, uint32(q)+136)) = bB
	*(*int64)(unsafe.Add(a, uint32(q)+144)) = bB
	*(*uint16)(unsafe.Add(a, uint32(q)+152)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+176)) = 12884901888
	m.StepsLeft = b - 1
	lA = Fn21987(m, ae+600)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(am))) = aK
	lC = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	f4 = int32(*(*int16)(unsafe.Add(a, uint32(aK)+4)))
	*(*uint8)(unsafe.Add(a, uint32(am)+12)) = uint8(do)
	if f4 < do {
		goto a5
	}
	f5 = f4 >> 5
a6:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = -1
	dp = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dp
	lD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if lD-lE <= 0 {
		x = q
		i = l0
		fN = l2
		o = ae
		dd = H
		fO = aK
		goto I
	}
	aM = 0
	d = q
	c = am
	ax = l0
	e = l2
	ay = ae
	I = H
	aN = fW
	az = aK
	aA = ae + 812
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	D = Fn23039(m, lF, lG+aN)
	a = m.M
	b = m.StepsLeft
	dq = 0
	if D < dq {
		dr = dq
		goto J
	}
	if uint32(D) <= 255 {
		goto a8
	}
	if 27 < uint32(D-8206) {
		dr = dq
		goto J
	}
	dr = base.B2i32(uint32(D-8232) < 4294967272)
J:
	bk = dr
a9:
	if bk|base.B2i32(D == 47) == 0 {
		goto ba
	}
	if aN != 0 {
		goto bb
	}
	if aM != 0 {
		fG = d
		fH = c
		fI = ax
		dc = e
		fJ = ay
		fK = I
		fL = az
		fM = aA
		goto t
	}
	bg = 0
	cY = d
	bh = c
	cZ = ax
	c0 = e
	c1 = ay
	c2 = I
	fC = D
	c3 = az
	c4 = aA
	kX = bk
bc:
	if base.B2i32(bg == 0)&base.B2i32(fC == 47) != 0 {
		fG = cY
		fH = bh
		fI = cZ
		dc = c0
		fJ = c1
		fK = c2
		fL = c3
		fM = c4
		goto t
	}
	if kX == 0 {
		goto bd
	}
	if bg == 0 {
		goto be
	}
	if uint32(bg-4) < 9 {
		fG = cY
		fH = bh
		fI = cZ
		dc = c0
		fJ = c1
		fK = c2
		fL = c3
		fM = c4
		goto t
	}
	fD = 0
K:
	if uint32(fC) < 65536 {
		goto bf
	}
	kY = 2
bg:
	uK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = uK + kY
	fE = fD
	c5 = cY
	by = bh
	c6 = cZ
	c7 = c0
	c8 = c1
	c9 = c2
	da = 0
	db = c3
	fF = c4
L:
	uL = *(*int32)(unsafe.Add(a, uint32(by)+8))
	uM = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if da < uL-uM {
		aM = fE
		d = c5
		c = by
		ax = c6
		e = c7
		ay = c8
		I = c9
		aN = da
		az = db
		aA = fF
		goto a7
	}
	x = c5
	i = c6
	fN = c7
	o = c8
	dd = c9
	fO = db
I:
	m.StepsLeft = b - 1
	uO = Fn21970(m, dd+16)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uQ = Fn23022(m, fO)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	m.G0 = dd + 128
	uS = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 0 < uS {
		goto a4
	}
	aJ = o + 16
	m.StepsLeft = b - 1
	Fn24230(m, aJ)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	uU = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = uU
	wX = *(*int64)(unsafe.Add(a, uint32(aJ)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = wX
	bz = i + 16
	de = o + 32
	uV = *(*int32)(unsafe.Add(a, uint32(de)+4))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = uV
	*(*int32)(unsafe.Add(a, uint32(bz))) = 57572596
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(de)+8)))
	*(*uint16)(unsafe.Add(a, uint32(bz)+8)) = uint16(uW)
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(de)+10)))
	*(*uint8)(unsafe.Add(a, uint32(bz)+10)) = uint8(uX)
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 0
	bA = i + 28
	df = o + 44
	uY = *(*int32)(unsafe.Add(a, uint32(df)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = uY
	*(*int32)(unsafe.Add(a, uint32(bA))) = 57572596
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(df)+8)))
	*(*uint16)(unsafe.Add(a, uint32(bA)+8)) = uint16(uZ)
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+10)))
	*(*uint8)(unsafe.Add(a, uint32(bA)+10)) = uint8(u0)
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = 0
	k7 = i + 40
	base.MemoryCopy(m, k7, o+56, int32(69))
	fP = i + 112
	fQ = o + 128
	k8 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = k8
	k9 = 1
	if uint32(k8-k9) <= uint32(k9) {
		goto bh
	}
bi:
	wY = *(*int64)(unsafe.Add(a, uint32(aJ)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(aJ)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = wZ
	fR = i + 136
	fS = o + 152
	w0 = *(*int64)(unsafe.Add(a, uint32(fS)))
	*(*int64)(unsafe.Add(a, uint32(fR))) = w0
	u2 = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	*(*int32)(unsafe.Add(a, uint32(fR)+8)) = u2
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = 0
	dg = i + 148
	dh = o + 164
	u3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = u3
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(dh)+4)))
	*(*uint16)(unsafe.Add(a, uint32(dg)+4)) = uint16(u4)
	u5 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = u5
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = i + 160
	dj = o + 176
	u6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = u6
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(dj)+4)))
	*(*uint16)(unsafe.Add(a, uint32(di)+4)) = uint16(u7)
	u8 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = u8
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(aJ)+180))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = u9
	w1 = *(*int64)(unsafe.Add(a, uint32(aJ)+172))
	*(*int64)(unsafe.Add(a, uint32(i)+172)) = w1
	m.StepsLeft = b - 1
	va = Fn21991(m, i+184, o+200)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	vc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = vc
	w2 = *(*int64)(unsafe.Add(a, uint32(x)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = w2
	m.StepsLeft = b - 1
	vd = Fn24082(m, bz, x+16)
	a = m.M
	b = m.StepsLeft
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vf = Fn24082(m, bA, x+28)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.MemoryCopy(m, k7, x+40, int32(69))
	m.StepsLeft = b - 1
	Fn24510(m, fP, x+112)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(x)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(x)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = w4
	m.StepsLeft = b - 1
	Fn24401(m, fR, x+136)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24516(m, dg, x+148)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24516(m, di, x+160)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(x)+180))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = vl
	w5 = *(*int64)(unsafe.Add(a, uint32(x)+172))
	*(*int64)(unsafe.Add(a, uint32(i)+172)) = w5
	m.StepsLeft = b - 1
	vm = Fn21981(m, va, x+184)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vo = Fn21985(m, o+200)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24519(m, o+176)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24519(m, o+164)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24404(m, o+152)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24512(m, o+128)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vu = Fn24090(m, o+44)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vw = Fn24090(m, o+32)
	a = m.M
	b = m.StepsLeft
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	goto G
D:
	f0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if f0 <= 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f0
	goto s
bj:
	if fZ == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn24502(m, l2)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[49])) = lq
	*(*int32)(unsafe.Add(a, _consts[46])) = 2
	goto H
a1:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	lm = 1
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(lm)
	goto a2
E:
	goto bj
a3:
	fY = 1
	*(*int32)(unsafe.Add(a, _consts[46])) = fY
	fZ = fY
	goto E
a:
	m.StepsLeft = b
	return
a5:
	f5 = lC
	goto a6
M:
	uN = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	*(*int32)(unsafe.Add(a, uint32(k6))) = uN
	x = kZ
	i = k1
	fN = k2
	o = k3
	dd = k4
	fO = k5
	goto I
bk:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 65811
	kZ = fG
	k0 = fH
	k1 = fI
	k2 = dc
	k3 = fJ
	k4 = fK
	k5 = fL
	k6 = fM
	goto M
t:
	goto bk
a8:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[50]))))
	bk = int32(uint32(lH)>>2) & 1
	goto a9
ba:
	if uint32(D) < 65536 {
		goto bl
	}
	f6 = 2
bm:
	f7 = f6 + aN
	if aM != 0 {
		fE = aM
		c5 = d
		by = c
		c6 = ax
		c7 = e
		c8 = ay
		c9 = I
		da = f7
		db = az
		fF = aA
		goto L
	}
	f8 = I + 16
	if 65536 <= D {
		goto bn
	}
	f9 = D
bo:
	m.StepsLeft = b - 1
	lJ = Fn22469(m, f8, f9)
	a = m.M
	b = m.StepsLeft
bp:
	fE = 0
	c5 = d
	by = c
	c6 = ax
	c7 = e
	c8 = ay
	c9 = I
	da = f7
	db = az
	fF = aA
	goto L
bl:
	f6 = 1
	goto bm
bn:
	m.StepsLeft = b - 1
	lI = Fn22469(m, f8, (int32(uint32(D)>>10)+55232)&65535)
	a = m.M
	b = m.StepsLeft
	if lI&1 == 0 {
		goto bp
	}
	f9 = D&1023 | 56320
	goto bo
bb:
	lK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lK + aN
	if aM == 0 {
		goto bq
	}
	X = 0
	oX = m.G0
	w = oX - 80
	m.G0 = w
	switch aM - 1 {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto N
	case 3:
		goto bt
	case 4:
		goto bu
	case 5:
		goto bv
	case 6:
		goto bw
	case 7:
		goto bx
	case 8:
		goto by
	case 9:
		goto bz
	case 10:
		goto bA
	case 11:
		goto bB
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
c:
	al = 0
e:
	m.G0 = w + 80
	fw = d
	aI = c
	fx = ax
	cX = e
	fy = ay
	fz = I
	kR = D
	fA = az
	fB = aA
	kS = bk
	kT = al
bC:
	kU = *(*int32)(unsafe.Add(a, uint32(aI)))
	uH = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	kV = int32(*(*int16)(unsafe.Add(a, uint32(kU)+4)))
	if kV < 0 {
		goto bD
	}
	kW = kV >> 5
bE:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = kW
	uI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 0 < uI {
		kZ = fw
		k0 = aI
		k1 = fx
		k2 = cX
		k3 = fy
		k4 = fz
		k5 = fA
		k6 = fB
		goto M
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = uJ + aN
	bg = kT
	cY = fw
	bh = aI
	cZ = fx
	c0 = cX
	c1 = fy
	c2 = fz
	fC = kR
	c3 = fA
	c4 = fB
	kX = kS
	goto bc
bq:
	ds = I + 16
	ga = 48
	g = I + ga
	bl = 0
	lL = m.G0
	r = lL - ga
	m.G0 = r
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = lM + bl
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	lN = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(bG)+4)))
	if dt < bl {
		goto bF
	}
	gc = dt >> 5
bG:
	if uint32(gb) < uint32(gc) {
		goto bH
	}
	ge = 65535
bI:
	switch ge - 46 {
	case 0:
		goto bJ
	default:
	case 2:
		goto bK
	case 18:
		goto bL
	case 23:
		goto bM
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if g5 != 0 {
		goto bN
	}
	g8 = 0
bO:
	if uint32(g8-4) <= 4294967293 {
		goto bP
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(aC))))
	dL = bV & 65535
	if bV < 0 {
		goto bQ
	}
	if uint32(bV) <= 16447 {
		goto bR
	}
	if uint32(bV) <= 32703 {
		goto bS
	}
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+4)))
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	v = nh | ni<<16
h:
	switch v {
	case 0, 1, 2, 3, 4:
		goto bT
	case 5, 6, 7:
		goto bU
	case 8:
		goto bV
	case 9, 10, 11, 12:
		goto bW
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto bX
	case 24:
		goto bY
	case 25, 26, 27, 28, 29:
		goto bZ
	case 30:
		goto b0
	case 31, 32, 33, 34, 35, 36, 37:
		goto b1
	case 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto b2
	case 47, 48:
		goto b3
	case 49:
		goto b4
	case 50:
		goto b5
	case 51:
		goto b6
	case 52:
		goto b7
	case 53:
		goto b8
	case 54:
		goto b9
	case 55:
		goto ca
	case 56:
		goto cb
	case 57:
		goto cc
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = r + 48
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = -1
	oW = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = oW
	fw = d
	aI = c
	fx = ax
	cX = e
	fy = ay
	fz = I
	kR = D
	fA = az
	fB = aA
	kS = bk
	kT = h
	goto bC
cd:
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(hp)
	hq = 0
	ot = m.G0
	l = ot - 32
	m.G0 = l
	ou = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ou-ov < 2 {
		T = hq
		ag = hp
		goto P
	}
	aP = hq
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = aP + 1
	ow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hr = ow + dN
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	ox = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	dO = int32(*(*int16)(unsafe.Add(a, uint32(bY)+4)))
	if dO < 0 {
		goto cf
	}
	hs = dO >> 5
cg:
	if uint32(hr) < uint32(hs) {
		goto ch
	}
	hu = 65535
ci:
	if hu != 48 {
		goto cj
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP+2 < oA-oB {
		aP = dN
		goto ce
	}
	T = dN
	ag = aP + 2
P:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oC-oD <= ag {
		goto ck
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = oE + ag
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	oF = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	dP = int32(*(*int16)(unsafe.Add(a, uint32(bZ)+4)))
	if dP < 0 {
		goto cl
	}
	hw = dP >> 5
cm:
	if uint32(hv) < uint32(hw) {
		goto cn
	}
	hy = 65535
co:
	if hy&65534 == 42 {
		goto cp
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oI-oJ <= ag {
		goto cq
	}
	dQ = T
	b0 = ag
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = oK + b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	oL = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(b1)+4)))
	if dR < 0 {
		goto cs
	}
	hA = dR >> 5
ct:
	if uint32(hz) < uint32(hA) {
		goto cu
	}
	hC = 65535
cv:
	if hC != 35 {
		aQ = dQ
		b2 = b0
		goto u
	}
	hD = 1
	hE = dQ + hD
	dS = b0 + hD
	oO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dS < oO-oP {
		dQ = hE
		b0 = dS
		goto cr
	}
	aQ = hE
	b2 = dS
u:
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b2 < oQ-oR {
		goto Q
	}
	hF = 0
	if base.B2i32(T < hF)|base.B2i32(aQ < T)|base.B2i32(999 < aQ) == hF {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 65810
	hG = 9
cx:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hH
	*(*int32)(unsafe.Add(a, uint32(l))) = hG
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hH
	wa = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = wc
v:
	m.G0 = l + 32
	h = 2
	goto b
bK:
	gY = 1
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if mX == gY {
		goto cy
	}
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(mY)
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mZ-m0 < 2 {
		bo = gY
		goto R
	}
	bn = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = bn + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = m1 + gZ
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	m2 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(bU)+4)))
	if dJ < 0 {
		goto cA
	}
	g1 = dJ >> 5
cB:
	if uint32(g0) < uint32(g1) {
		goto cC
	}
	g3 = 65535
cD:
	if g3 != 48 {
		bo = bn
		goto R
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bn+2 < m5-m6 {
		bn = gZ
		goto cz
	}
	bo = bn + 2
R:
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bo < m7-m8 {
		goto cE
	}
	aO = r + 16
	if uint32(bo) <= 999 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 65810
	na = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+8)) = uint8(na)
cG:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(nb)
	v2 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = v2
	h = 0
	goto b
bM:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if mo == 1 {
		goto cH
	}
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gy)
	mp = m.G0
	af = mp - 48
	m.G0 = af
	mq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mq-mr == 1 {
		goto f
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = ms + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	mt = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	dz = int32(*(*int16)(unsafe.Add(a, uint32(bM)+4)))
	if dz < 0 {
		goto cI
	}
	gA = dz >> 5
cJ:
	if uint32(gz) < uint32(gA) {
		goto cK
	}
	dA = 65535
cL:
	if dA == 69 {
		goto cM
	}
	bm = gy
cN:
	my = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = my + bm
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	mz = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(bN)+4)))
	if dB < 0 {
		goto cO
	}
	gD = dB >> 5
cP:
	if uint32(gC) < uint32(gD) {
		goto cQ
	}
	gF = 65535
cR:
	if gF == 43 {
		goto cS
	}
	bQ = bm
	gR = bl
cT:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bQ < mO-mP {
		goto cU
	}
	dI = bl
cV:
	if dA == 69 {
		goto cW
	}
	gX = af + 12
	*(*int64)(unsafe.Add(a, uint32(gX)+4)) = 65537
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
cX:
	bS = af + 24
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	vY = int64(*(*uint32)(unsafe.Add(a, uint32(af+12)+4)))
	*(*int64)(unsafe.Add(a, uint32(bS)+4)) = vY | base.I64_extend_i32_u(gR)<<32
	bT = af + 36
	if uint32(dI-1) <= 998 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = 65810
	*(*int32)(unsafe.Add(a, uint32(bT))) = 3
cZ:
	mW = *(*int32)(unsafe.Add(a, uint32(af)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = mW
	v1 = *(*int64)(unsafe.Add(a, uint32(af)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = v1
c0:
	m.G0 = af + 48
	h = 0
	goto b
bL:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if lR == 1 {
		goto c1
	}
	lS = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(lS)
	gf = 0
	lT = m.G0
	u = lT - 32
	m.G0 = u
	lU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lU-lV <= 0 {
		E = gf
		goto S
	}
	bH = gf
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = lW + bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	lX = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	du = int32(*(*int16)(unsafe.Add(a, uint32(bI)+4)))
	if du < 0 {
		goto c3
	}
	gh = du >> 5
c4:
	if uint32(gg) < uint32(gh) {
		goto c5
	}
	gj = 65535
c6:
	if gj != 64 {
		E = bH
		goto S
	}
	dv = bH + 1
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dv < l3-l4 {
		bH = dv
		goto c2
	}
	E = dv
S:
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l5-l6 <= E {
		aB = E
		goto w
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = l7 + E
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	l8 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	dw = int32(*(*int16)(unsafe.Add(a, uint32(bJ)+4)))
	if dw < 0 {
		goto c7
	}
	gl = dw >> 5
c8:
	if uint32(gk) < uint32(gl) {
		goto c9
	}
	gn = 65535
da:
	if gn&65534 == 42 {
		goto db
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mb-mc <= E {
		aB = E
		goto w
	}
	bK = E
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = md + bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	me = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(bL)+4)))
	if dx < 0 {
		goto dd
	}
	gq = dx >> 5
de:
	if uint32(gp) < uint32(gq) {
		goto df
	}
	gs = 65535
dg:
	if gs != 35 {
		aB = bK
		goto w
	}
	dy = bK + 1
	mh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dy < mh-mi {
		bK = dy
		goto dc
	}
	aB = dy
w:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB < mj-mk {
		goto T
	}
	gt = 0
	if base.B2i32(E <= gt)|base.B2i32(aB < E)|base.B2i32(999 < aB) == gt {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 65810
	gu = 9
di:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = gv
	*(*int32)(unsafe.Add(a, uint32(u))) = gu
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gv
	vS = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = vU
U:
	m.G0 = u + 32
	h = 3
	goto b
bJ:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if lQ != 1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
bF:
	gc = lN
	goto bG
bH:
	lO = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if dt&2 != 0 {
		goto dj
	}
	gd = lO
dk:
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(gb<<1+gd))))
	ge = lP
	goto bI
dj:
	gd = bG + 6
	goto dk
c1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
c3:
	gh = lX
	goto c4
c5:
	lY = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if du&2 != 0 {
		goto dl
	}
	gi = lY
dm:
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(gg<<1+gi))))
	gj = lZ
	goto c6
dl:
	gi = bI + 6
	goto dm
dn:
	if uint32(E-1) <= 998 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 65810
	gw = 9
dp:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = gx
	*(*int32)(unsafe.Add(a, uint32(u))) = gw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gx
	vV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = vX
	goto U
T:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto U
db:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ml-mm <= E+1 {
		goto dn
	}
	goto T
c7:
	gl = l8
	goto c8
c9:
	l9 = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if dw&2 != 0 {
		goto dq
	}
	gm = l9
dr:
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(gk<<1+gm))))
	gn = ma
	goto da
dq:
	gm = bJ + 6
	goto dr
dd:
	gq = me
	goto de
df:
	mf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if dx&2 != 0 {
		goto ds
	}
	gr = mf
dt:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(gp<<1+gr))))
	gs = mg
	goto dg
ds:
	gr = bL + 6
	goto dt
dh:
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	gu = 3
	goto di
do:
	mn = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(mn)
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	gw = 3
	goto dp
cH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto c0
cI:
	gA = mt
	goto cJ
cK:
	mu = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if dz&2 != 0 {
		goto du
	}
	gB = mu
dv:
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(gz<<1+gB))))
	dA = mv
	goto cL
du:
	gB = bM + 6
	goto dv
cM:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mw-mx == 2 {
		goto f
	}
	bm = 2
	goto cN
cO:
	gD = mz
	goto cP
cQ:
	mA = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	if dB&2 != 0 {
		goto dw
	}
	gE = mA
dx:
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(gC<<1+gE))))
	gF = mB
	goto cR
dw:
	gE = bN + 6
	goto dx
cS:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = bm + 1
	if mC-mD == dC {
		goto f
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = mE + dC
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	mF = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(bO)+4)))
	if dD < 0 {
		goto dy
	}
	gH = dD >> 5
dz:
	if uint32(gG) < uint32(gH) {
		goto dA
	}
	gJ = 65535
dB:
	if gJ != 33 {
		goto dC
	}
	gP = 1
dD:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gQ = bm + 2
	if mM-mN == gQ {
		goto f
	}
	bQ = gQ
	gR = gP
	goto cT
dy:
	gH = mF
	goto dz
dA:
	mG = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	if dD&2 != 0 {
		goto dE
	}
	gI = mG
dF:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(gG<<1+gI))))
	gJ = mH
	goto dB
dE:
	gI = bO + 6
	goto dF
dC:
	gK = 5
	mI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = mI + dC
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	dE = int32(*(*int16)(unsafe.Add(a, uint32(bP)+4)))
	if dE < 0 {
		goto dG
	}
	gM = dE >> (uint(gK) % 32)
dH:
	if uint32(gL) < uint32(gM) {
		goto dI
	}
	gO = 65535
dJ:
	if gO != 63 {
		goto f
	}
	gP = gK
	goto dD
dG:
	gM = mJ
	goto dH
dI:
	mK = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if dE&2 != 0 {
		goto dK
	}
	gN = mK
dL:
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(gL<<1+gN))))
	gO = mL
	goto dJ
dK:
	gN = bP + 6
	goto dL
cU:
	dF = bl
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = mQ + (bQ + dF)
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	mR = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(bR)+4)))
	if dG < 0 {
		goto dN
	}
	gT = dG >> 5
dO:
	if uint32(gS) < uint32(gT) {
		goto dP
	}
	gV = 65535
dQ:
	if gV != 48 {
		goto f
	}
	dH = dF + 1
	mU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bQ+dH < mU-mV {
		dF = dH
		goto dM
	}
	dI = dH
	goto cV
dN:
	gT = mR
	goto dO
dP:
	mS = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if dG&2 != 0 {
		goto dR
	}
	gU = mS
dS:
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1+gU))))
	gV = mT
	goto dQ
dR:
	gU = bR + 6
	goto dS
cW:
	gW = af + 12
	*(*int64)(unsafe.Add(a, uint32(gW)+4)) = 65539
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	goto cX
cY:
	vZ = int64(*(*uint16)(unsafe.Add(a, uint32(bS)+4)))
	v0 = int64(*(*uint32)(unsafe.Add(a, uint32(bS)+8)))
	*(*int64)(unsafe.Add(a, uint32(bT)+4)) = vZ | (base.I64_extend_i32_u(dI<<16) | v0<<32)
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	goto cZ
cy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
cA:
	g1 = m2
	goto cB
cC:
	m3 = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if dJ&2 != 0 {
		goto dT
	}
	g2 = m3
dU:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1+g2))))
	g3 = m4
	goto cD
dT:
	g2 = bU + 6
	goto dU
cE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
cF:
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+4)) = uint8(g4)
	m9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(aO)+2)) = uint16(m9)
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(bo)
	*(*uint8)(unsafe.Add(a, uint32(aO)+8)) = uint8(g4)
	goto cG
bN:
	g6 = 1
	nc = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if 0 <= nc {
		dK = g6
		goto V
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g5))))
	if uint32(g7) < 64 {
		dK = g6
		goto V
	}
	dK = int32(uint32(g7)>>15) ^ 3
V:
	g8 = dK
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
bQ:
	bW = dL & 32767
	if uint32(bW) < 16384 {
		v = bW
		goto h
	}
	if bW == 32767 {
		ne = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+4)))
		nf = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
		v = ne | nf<<16
		goto h
	}
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	v = nd | bW<<16 - 1073741824
	goto h
bR:
	v = int32(uint32(dL)>>6) - 1
	goto h
bS:
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	v = ng | dL<<10&33488896 - 16842752
	goto h
cc:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if or == 1 {
		goto dV
	}
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(os)
	h = 12
	goto b
cb:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if op == 1 {
		goto dW
	}
	oq = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(oq)
	h = 11
	goto b
ca:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if on == 1 {
		goto dX
	}
	oo = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(oo)
	h = 10
	goto b
b9:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ok == 1 {
		goto dY
	}
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ho)
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ol == ho {
		goto dZ
	}
	om = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(om)
	h = 9
	goto b
b8:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if oi == 1 {
		goto d0
	}
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(oj)
	h = 8
	goto b
b7:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if of == 1 {
		goto d1
	}
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(hn)
	og = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if og == hn {
		goto d2
	}
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(oh)
	h = 7
	goto b
b6:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if od == 1 {
		goto d3
	}
	oe = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(oe)
	h = 6
	goto b
b5:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ob == 1 {
		goto d4
	}
	oc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(oc)
	h = 5
	goto b
b4:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n9 == 1 {
		goto d5
	}
	oa = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(oa)
	h = 4
	goto b
b3:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if n8 == 1 {
		goto d6
	}
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(hk)
	if v == 48 {
		goto d7
	}
	hl = 2
d8:
	if v != 47 {
		goto d9
	}
	hm = 0
ea:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = hm
	h = 0
	goto b
b2:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if n6 == 1 {
		goto eb
	}
	n7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(n7)
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = v - 38
	h = 0
	goto b
b1:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if n4 == 1 {
		goto ec
	}
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(n5)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = v - 31
	h = 0
	goto b
b0:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if nZ == 1 {
		goto ed
	}
	n0 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(n0)
	m.StepsLeft = b - 1
	n1 = Fn24696(m, 8580529, e)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24513(m, d+112, n1)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	h = 0
	goto b
bZ:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if nV == 1 {
		goto ee
	}
	nW = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(nW)
	bX = r + 16
	dM = v - 25
	if 5 <= uint32(dM) {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dM
	hi = dM << 1
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(hi)+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(bX)+4)) = uint16(nX)
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi)+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(bX)+2)) = uint16(hj)
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(hj)
	nY = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = nY
	v9 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = v9
	h = 0
	goto b
bY:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if nM == 1 {
		goto eg
	}
	nN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(nN)
	he = 0
	an = r + 4
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(hf)
	nO = 65535
	*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(nO)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(he)
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(hf)
	ao = r + 16
	hg = 0
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if nP == 1 {
		goto eh
	}
	hh = int32(*(*int16)(unsafe.Add(a, uint32(an))))
	if base.B2i32(hg < hh)|0 == 0 {
		goto ei
	}
	nS = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(nS)
	*(*int32)(unsafe.Add(a, uint32(ao))) = 65810
W:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(nU)
	v8 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = v8
	h = he
	goto b
bX:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if nJ == 1 {
		goto ej
	}
	nK = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(nK)
	hd = v - 13
	if 11 <= uint32(hd) {
		goto ek
	}
	nL = *(*int32)(unsafe.Add(a, uint32(hd<<2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = nL
	h = 0
	goto b
bW:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nG == 1 {
		goto el
	}
	nH = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(nH)
	J = r + 16
	switch v - 9 {
	case 0:
		goto em
	case 1:
		goto en
	case 2:
		goto eo
	case 3:
		goto ep
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if nw == 1 {
		goto eq
	}
	ha = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(ha)
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if nx == ha {
		goto er
	}
	ny = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ny)
	W = r + 16
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	m.StepsLeft = b - 1
	Fn24403(m, d+136, W)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24404(m, W)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = 3
	*(*uint8)(unsafe.Add(a, uint32(W)+10)) = uint8(nB)
	nC = 6
	*(*uint16)(unsafe.Add(a, uint32(W)+8)) = uint16(nC)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 57572596
	m.StepsLeft = b - 1
	Fn24088(m, d+16, W)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nE = Fn24090(m, W)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	h = 0
	goto b
bU:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if nm == 1 {
		goto es
	}
	nn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(nn)
	F = r + 16
	switch v - 5 {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if nj == 1 {
		goto ew
	}
	nk = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(nk)
	V = r + 16
	switch v {
	case 0:
		goto ex
	case 1:
		goto ey
	case 2:
		goto ez
	case 3:
		goto eA
	case 4:
		goto eB
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
i:
	nl = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = nl
	v3 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = v3
	h = base.B2i32(v&-2 == 2)
	goto b
ex:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	goto i
eB:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	goto i
eA:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65539
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	goto i
ez:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65537
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	goto i
ey:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	goto i
es:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
x:
	m.StepsLeft = b - 1
	Fn24088(m, d+16, F)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nu = Fn24090(m, F)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	h = 0
	goto b
et:
	ns = 16
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(ns)
	g9 = 0
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(g9)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(F))) = 57572596
	goto x
ev:
	nq = 3
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(nq)
	nr = 7
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(nr)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 57572596
	goto x
eu:
	no = 3
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(no)
	np = 6
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(np)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 57572596
	goto x
eq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
er:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
el:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
m:
	nI = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = nI
	v4 = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = v6
	if v == 9 {
		goto eC
	}
	hc = 3
eD:
	h = hc
	goto b
em:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	goto m
ep:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = 8
	goto m
eo:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = hb
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = hb
	*(*int32)(unsafe.Add(a, uint32(J))) = 8
	goto m
en:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	lf = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = lf
	*(*int64)(unsafe.Add(a, uint32(J)+13)) = lf
	goto m
eC:
	hc = 2
	goto eD
ej:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
ek:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
eh:
	nQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = nQ
	v7 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = v7
	goto W
eE:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(hh)
	nT = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(nT)
	goto W
ei:
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+4)) = uint8(nR)
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(hg)
	goto eE
ee:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
ef:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
ec:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
eb:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d7:
	hl = hk
	goto d8
d9:
	hm = hl
	goto ea
d5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dY:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dV:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
cj:
	T = aP
	ag = aP + 1
	goto P
cf:
	hs = ox
	goto cg
ch:
	oy = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	if dO&2 != 0 {
		goto eF
	}
	ht = oy
eG:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(hr<<1+ht))))
	hu = oz
	goto ci
eF:
	ht = bY + 6
	goto eG
eH:
	ap = d + 40
	if T == 0 {
		goto eI
	}
	if uint32(T) <= 999 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 65810
	hI = 9
eK:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hJ
	*(*int32)(unsafe.Add(a, uint32(l))) = hI
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = hJ
	wg = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = wi
	goto v
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto v
cp:
	oS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oS-oT <= ag+1 {
		goto eH
	}
	goto Q
ck:
	aQ = T
	b2 = ag
	goto u
cl:
	hw = oF
	goto cm
cn:
	oG = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if dP&2 != 0 {
		goto eL
	}
	hx = oG
eM:
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(hv<<1+hx))))
	hy = oH
	goto co
eL:
	hx = bZ + 6
	goto eM
cq:
	aQ = T
	b2 = ag
	goto u
cs:
	hA = oL
	goto ct
cu:
	oM = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if dR&2 != 0 {
		goto eN
	}
	hB = oM
eO:
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(hz<<1+hB))))
	hC = oN
	goto cv
eN:
	hB = b1 + 6
	goto eO
cw:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l)+10)) = uint16(aQ)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(T)
	hG = 2
	goto cx
eI:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	lg = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = lg
	*(*int64)(unsafe.Add(a, uint32(l)+13)) = lg
	oU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = oU
	wd = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = wf
	goto v
eJ:
	oV = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(oV)
	*(*int32)(unsafe.Add(a, uint32(l)+10)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(T)
	hI = 2
	goto eK
N:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = 57583596
	ui = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(ui)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 25677816
	wP = *(*int64)(unsafe.Add(a, uint32(w)+72))
	*(*int64)(unsafe.Add(a, uint32(w))) = wP
	U = w + 8
	m.StepsLeft = b - 1
	Fn23061(m, U, w)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = m.G0
	aw = uk - 80
	m.G0 = aw
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(fs)+4)))
	if kE&17 != 0 {
		ft = 0
		goto X
	}
	if kE&2 != 0 {
		ft = fs + 6
		goto X
	}
	ul = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	ft = ul
X:
	kF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = ft + kF<<1
	C = aw + 12
	um = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = um - kF
	un = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(un)
	*(*int32)(unsafe.Add(a, uint32(C))) = 25677816
	cT = *(*int32)(unsafe.Add(a, uint32(aw+76)))
	if cT == 0 {
		goto eP
	}
	kG = -1
	kH = base.B2i32(be == kG)
	if kH&1|base.B2i32(be < kG) != 0 {
		goto Y
	}
	if kH|1 != 0 {
		goto eQ
	}
	up = int32(*(*uint16)(unsafe.Add(a, uint32(cT+be<<1))))
	if up != 0 {
		goto Y
	}
	bf = be
	cU = 8
Z:
	if bf <= 1023 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bf
	kI = cU | -32
eS:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cT
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(kI)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bf + 0
aa:
	ut = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ut
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if kJ&1 != 0 {
		goto eT
	}
	kK = 0
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if kL&1 != 0 {
		cV = kK
		goto y
	}
	uv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kM = base.I32_extend16_s(kJ)
	if kM < 0 {
		goto eU
	}
	fu = kM >> 5
eV:
	uw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fv = base.I32_extend16_s(kL)
	if fv < 0 {
		goto eW
	}
	kN = fv >> 5
eX:
	if fu != kN {
		cV = kK
		goto y
	}
	ux = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fv&2 != 0 {
		goto eY
	}
	kO = ux
eZ:
	uy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if uz&2 != 0 {
		goto e0
	}
	kP = uy
e1:
	m.StepsLeft = b - 1
	uA = Fn26274(m, kP, kO, fu<<1)
	a = m.M
	b = m.StepsLeft
	cV = base.B2i32(base.B2i32(uA == 0) != 0)
y:
	m.StepsLeft = b - 1
	uB = Fn23022(m, C)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	m.G0 = aw + 80
	m.StepsLeft = b - 1
	uD = Fn23022(m, U)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if cV != 0 {
		goto e2
	}
	kQ = 0
	uG = *(*int32)(unsafe.Add(a, uint32(e)))
	if kQ < uG {
		al = kQ
		goto e
	}
	goto O
bs:
	tp = m.G0
	f = tp - 32
	m.G0 = f
	kg = 0
	tq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kh = tq + kg
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	tr = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	fl = int32(*(*int16)(unsafe.Add(a, uint32(cN)+4)))
	if fl < kg {
		goto e3
	}
	ki = fl >> 5
e4:
	if uint32(kh) < uint32(ki) {
		goto e5
	}
	kk = 65535
e6:
	if kk != 64 {
		bx = X
		goto n
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tu-tv <= 0 {
		B = X
		goto ab
	}
	cO = X
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kl = tw + cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	tx = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	fm = int32(*(*int16)(unsafe.Add(a, uint32(cP)+4)))
	if fm < 0 {
		goto e8
	}
	km = fm >> 5
e9:
	if uint32(kl) < uint32(km) {
		goto fa
	}
	ko = 65535
fb:
	if ko != 64 {
		B = cO
		goto ab
	}
	fn = cO + 1
	tA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fn < tA-tB {
		cO = fn
		goto e7
	}
	B = fn
ab:
	tC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tC-tD <= B {
		S = B
		goto z
	}
	tE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kp = tE + B
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	tF = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	fo = int32(*(*int16)(unsafe.Add(a, uint32(cQ)+4)))
	if fo < 0 {
		goto fc
	}
	kq = fo >> 5
fd:
	if uint32(kp) < uint32(kq) {
		goto fe
	}
	ks = 65535
ff:
	if ks&65534 == 42 {
		goto fg
	}
	tI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tI-tJ <= B {
		S = B
		goto z
	}
	cR = B
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = tK + cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	tL = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	fp = int32(*(*int16)(unsafe.Add(a, uint32(cS)+4)))
	if fp < 0 {
		goto fi
	}
	ku = fp >> 5
fj:
	if uint32(kt) < uint32(ku) {
		goto fk
	}
	kw = 65535
fl:
	if kw != 35 {
		S = cR
		goto z
	}
	fq = cR + 1
	tO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fq < tO-tP {
		cR = fq
		goto fh
	}
	S = fq
z:
	p = d + 40
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tQ-tR <= S {
		goto fm
	}
	tS = *(*int32)(unsafe.Add(a, uint32(c)))
	tT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	tU = Fn23039(m, tS, tT+S)
	a = m.M
	b = m.StepsLeft
	if tU != 114 {
		goto fn
	}
	kx = 0
fo:
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S+1 < t0-t1 {
		goto o
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if t2 == 9 {
		goto fp
	}
	ky = 0
	if base.B2i32(S < B)|base.B2i32(B <= ky)|base.B2i32(999 < S) == ky {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 65810
ac:
	t6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t6
	wy = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(p))) = wA
	bx = 1
n:
	m.G0 = f + 32
	if bx != 0 {
		al = 3
		goto e
	}
	kD = 0
	uh = *(*int32)(unsafe.Add(a, uint32(e)))
	if kD < uh {
		al = kD
		goto e
	}
	goto N
br:
	i8 = 1
	st = m.G0
	bs = st - 16
	m.G0 = bs
	i9 = 0
	su = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ja = su + i9
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	sv = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(cz)+4)))
	if eQ < i9 {
		goto fr
	}
	jb = eQ >> 5
fs:
	if uint32(ja) < uint32(jb) {
		goto ft
	}
	jd = 65535
fu:
	if jd&65534 != 42 {
		eU = X
		goto ad
	}
	sy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if sy-sz < 2 {
		cB = X
		eT = 1
		goto ae
	}
	a7 = X
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = a7 + 1
	sA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	je = sA + eR
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	sB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	eS = int32(*(*int16)(unsafe.Add(a, uint32(cA)+4)))
	if eS < 0 {
		goto fw
	}
	jf = eS >> 5
fx:
	if uint32(je) < uint32(jf) {
		goto fy
	}
	jh = 65535
fz:
	if jh != 101 {
		goto fA
	}
	sE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7+2 < sE-sF {
		a7 = eR
		goto fv
	}
	cB = eR
	eT = a7 + 2
ae:
	sG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eT < sG-sH {
		eU = X
		goto ad
	}
	ji = 4
	cC = bs + ji
	jj = d + ji
	if uint32(cB-1) <= 998 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = 65810
	*(*int32)(unsafe.Add(a, uint32(cC))) = 3
fC:
	sI = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = sI
	wr = *(*int64)(unsafe.Add(a, uint32(bs)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = wr
	eU = 1
ad:
	m.G0 = bs + 16
	if eU != 0 {
		al = i8
		goto e
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < sJ {
		goto c
	}
	cD = 0
	sK = m.G0
	t = sK - 96
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = cD
	eV = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = eV
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eV
	sL = m.G0
	a8 = sL - 16
	m.G0 = a8
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(eW)+4)))
	if jk&17 != 0 {
		eX = cD
		goto af
	}
	if jk&2 != 0 {
		eX = eW + 6
		goto af
	}
	sM = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	eX = sM
af:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eX + jl<<1
	sN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	sO = Fn23012(m, t+12, 0, a8+12, sN-jl)
	a = m.M
	b = m.StepsLeft
	sP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = sP
	m.G0 = a8 + 16
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	if jm&17 != 0 {
		eY = 0
		goto ag
	}
	if jm&2 != 0 {
		eY = t + 18
		goto ag
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eY = sQ
ag:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = eY
	A = t + 80
	sR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = sR - sS
	jn = *(*int32)(unsafe.Add(a, uint32(t+76)))
	if eZ < 0 {
		goto fD
	}
	if eZ != 0 {
		goto ah
	}
fE:
	jo = 0
	jp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if jp == jo {
		bw = jo
		goto p
	}
	jq = 1
	sU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 0 <= sU {
		ak = jq
		goto d
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	if uint32(jr) < 64 {
		ak = jq
		goto d
	}
	fi = jr
ai:
	bw = int32(uint32(fi)>>15) ^ 3
p:
	tc = *(*int32)(unsafe.Add(a, uint32(t)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = tc
	m.StepsLeft = b - 1
	td = Fn23022(m, t+12)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	if uint32(bw-4) < 4294967294 {
		fk = cD
		goto aj
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+88))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(aH))))
	fj = cL & 65535
	if cL < 0 {
		goto fF
	}
	if uint32(cL) <= 16447 {
		goto fG
	}
	if uint32(cL) <= 32703 {
		goto fH
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	bd = tj | tk<<16
j:
	kd = bd - 38
	if 8 < uint32(kd) {
		fk = cD
		goto aj
	}
	ke = t + 12
	*(*int32)(unsafe.Add(a, uint32(ke))) = 0
	ws = int64(*(*uint32)(unsafe.Add(a, uint32(d+4)+4)))
	*(*int64)(unsafe.Add(a, uint32(ke)+4)) = ws | base.I64_extend_i32_u(kd)<<32
	tl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = tl
	wt = *(*int64)(unsafe.Add(a, uint32(t)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = wt
	fk = 1
aj:
	m.StepsLeft = b - 1
	tm = Fn21970(m, t+80)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	m.G0 = t + 96
	if fk != 0 {
		al = i8
		goto e
	}
	kf = 0
	to = *(*int32)(unsafe.Add(a, uint32(e)))
	if to <= kf {
		goto O
	}
	al = kf
	goto e
bB:
	rF = m.G0
	k = rF - 224
	m.G0 = k
	eI = k + 168
	rG = 0
	*(*uint8)(unsafe.Add(a, uint32(eI)+8)) = uint8(rG)
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(eI))) = k + 177
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(k)+220)) = cw
	rH = *(*int32)(unsafe.Add(a, uint32(k)+168))
	*(*uint8)(unsafe.Add(a, uint32(rH))) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = cw
	rI = m.G0
	a4 = rI - 16
	m.G0 = a4
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(eJ)+4)))
	if iY&17 != 0 {
		eK = cw
		goto ak
	}
	if iY&2 != 0 {
		eK = eJ + 6
		goto ak
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(eJ)+16))
	eK = rJ
ak:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = eK + iZ<<1
	rK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	rL = Fn23012(m, k+32, 0, a4+12, rK-iZ)
	a = m.M
	b = m.StepsLeft
	rM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = rM
	m.G0 = a4 + 16
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+36)))
	if i0&17 != 0 {
		eL = 0
		goto al
	}
	if i0&2 != 0 {
		eL = k + 38
		goto al
	}
	rN = *(*int32)(unsafe.Add(a, uint32(k)+48))
	eL = rN
al:
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = eL
	R = k + 100
	rO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = rO - rP
	rQ = 8
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(rQ)
	*(*int32)(unsafe.Add(a, uint32(R))) = 25677816
	cx = *(*int32)(unsafe.Add(a, uint32(k+96)))
	if cx == 0 {
		goto fI
	}
	i1 = -1
	i2 = base.B2i32(a5 == i1)
	if i2&1|base.B2i32(a5 < i1) != 0 {
		goto am
	}
	if i2|1 != 0 {
		goto fJ
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(cx+a5<<1))))
	if rS != 0 {
		goto am
	}
	a6 = a5
	cy = 8
an:
	if a6 <= 1023 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a6
	i3 = cy | -32
fL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cx
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(i3)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a6 + 0
ao:
	m.StepsLeft = b - 1
	rW = Fn21881(m, k+168, R, k+164)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rY = Fn23022(m, R)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(k)+96))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r0
	m.StepsLeft = b - 1
	r1 = Fn23022(m, k+32)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if eM == 26 {
		i4 = 65811
		goto ap
	}
	if 0 < eM {
		i4 = eM
		goto ap
	}
	m.StepsLeft = b - 1
	z = Fn21883(m, 88)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	if z == 0 {
		goto fM
	}
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(eN)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(z))) = z + 12
	br = z + 60
	*(*uint8)(unsafe.Add(a, uint32(br)+24)) = uint8(eN)
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(br))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = eN
	r5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if r5 <= 0 {
		goto fN
	}
fO:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if sc != 0 {
		goto fP
	}
fQ:
	m.StepsLeft = b - 1
	Fn23075(m, z)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn21835(m, k+168)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	m.G0 = k + 224
	goto c
bA:
	rc = m.G0
	s = rc - 208
	m.G0 = s
	eD = s + 152
	rd = 0
	*(*uint8)(unsafe.Add(a, uint32(eD)+8)) = uint8(rd)
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(eD))) = s + 161
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(s)+204)) = ct
	re = *(*int32)(unsafe.Add(a, uint32(s)+152))
	*(*uint8)(unsafe.Add(a, uint32(re))) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(s)+148)) = ct
	iP = 16
	rf = m.G0
	a1 = rf - iP
	m.G0 = a1
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(eE)+4)))
	if iQ&17 != 0 {
		eF = ct
		goto aq
	}
	if iQ&2 != 0 {
		eF = eE + 6
		goto aq
	}
	rg = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	eF = rg
aq:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eF + iR<<1
	rh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ri = Fn23012(m, s+iP, 0, a1+12, rh-iR)
	a = m.M
	b = m.StepsLeft
	rj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = rj
	m.G0 = a1 + 16
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+20)))
	if iS&17 != 0 {
		eG = 0
		goto ar
	}
	if iS&2 != 0 {
		eG = s + 22
		goto ar
	}
	rk = *(*int32)(unsafe.Add(a, uint32(s)+32))
	eG = rk
ar:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = eG
	Q = s + 84
	rl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = rl - rm
	rn = 8
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(rn)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25677816
	cu = *(*int32)(unsafe.Add(a, uint32(s+80)))
	if cu == 0 {
		goto fR
	}
	iT = -1
	iU = base.B2i32(a2 == iT)
	if iU&1|base.B2i32(a2 < iT) != 0 {
		goto as
	}
	if iU|1 != 0 {
		goto fS
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(cu+a2<<1))))
	if rp != 0 {
		goto as
	}
	a3 = a2
	cv = 8
at:
	if a3 <= 1023 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	iV = cv | -32
fU:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cu
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(iV)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a3 + 0
au:
	m.StepsLeft = b - 1
	rt = Fn21881(m, s+152, Q, s+148)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rv = Fn23022(m, Q)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	rx = *(*int32)(unsafe.Add(a, uint32(s)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = rx
	m.StepsLeft = b - 1
	ry = Fn23022(m, s+16)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)+148))
	if eH == 26 {
		iX = 65811
		goto av
	}
	if 0 < eH {
		iX = eH
		goto av
	}
	rA = *(*int32)(unsafe.Add(a, uint32(s)+152))
	m.StepsLeft = b - 1
	iW = Fn24696(m, rA, e)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	if iW != 0 {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
aw:
	m.StepsLeft = b - 1
	Fn21835(m, s+152)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	m.G0 = s + 208
	goto c
bz:
	qt = m.G0
	aj = qt - 32
	m.G0 = aj
	ep = 0
	qu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iq = qu + ep
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	qv = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	eq = int32(*(*int16)(unsafe.Add(a, uint32(cl)+4)))
	if eq < ep {
		goto fX
	}
	ir = eq >> 5
fY:
	if uint32(iq) < uint32(ir) {
		goto fZ
	}
	it = 65535
f0:
	bp = it & 65534
	cm = base.B2i32(bp == 42)
	if bp == 42 {
		goto f1
	}
	er = ep
f2:
	es = 42
	iu = base.B2i32(bp != es)
	qy = base.B2i32(bp == es)
	qz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qy|base.B2i32(qz-qA <= cm) != 0 {
		as = cm
		ez = iu
		eA = er
		goto ax
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iv = qB + cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	qC = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	et = int32(*(*int16)(unsafe.Add(a, uint32(cn)+4)))
	if et < 0 {
		goto f3
	}
	iw = et >> 5
f4:
	if uint32(iv) < uint32(iw) {
		goto f5
	}
	iy = 65535
f6:
	if iy != 35 {
		as = cm
		ez = iu
		eA = er
		goto ax
	}
	eu = 1
	if bp == es {
		goto f7
	}
	bq = eu
f8:
	qF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qF-qG <= bq {
		ex = bq
		ey = eu
		goto ay
	}
	co = eu
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = bq + co
	qH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iA = qH + (iz - 1)
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	qI = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ev = int32(*(*int16)(unsafe.Add(a, uint32(cp)+4)))
	if ev < 0 {
		goto ga
	}
	iB = ev >> 5
gb:
	if uint32(iA) < uint32(iB) {
		goto gc
	}
	iD = 65535
gd:
	if iD != 35 {
		goto ge
	}
	iE = 1
	ew = co + iE
	iF = bq + ew
	qL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iF-iE < qL-qM {
		co = ew
		goto f9
	}
	ex = iF - 1
	ey = ew
ay:
	as = ex
	ez = 1
	eA = ey
ax:
	qN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qN-qO <= as {
		goto gf
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qP-qQ <= as {
		goto gg
	}
	cq = X
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = as + cq
	qR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = qR + iG
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	qS = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(cr)+4)))
	if eB < 0 {
		goto gi
	}
	iI = eB >> 5
gj:
	if uint32(iH) < uint32(iI) {
		goto gk
	}
	iK = 65535
gl:
	if iK != 48 {
		cs = iG
		at = cq
		goto A
	}
	eC = cq + 1
	iL = as + eC
	qV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iL < qV-qW {
		cq = eC
		goto gh
	}
	cs = iL
	at = eC
A:
	qX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cs < qX-qY {
		goto gm
	}
	if ez != 0 {
		goto gn
	}
	aZ = -1
gp:
	if aZ == -1 {
		goto gq
	}
	Z = aj + 8
	if uint32(at) <= 999 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 65810
	q3 = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(q3)
gs:
	aa = aj + 20
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if q4 == 1 {
		goto gt
	}
	iO = int32(*(*int16)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(aZ < iO)|base.B2i32(999 < uint32(aZ)) == 0 {
		goto gu
	}
	if aZ == -1 {
		goto gv
	}
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(q9)
	*(*int32)(unsafe.Add(a, uint32(aa))) = 65810
az:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+28)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(rb)
	wn = *(*int64)(unsafe.Add(a, uint32(aj)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = wn
aA:
	m.G0 = aj + 32
	goto c
bt:
	m.StepsLeft = b - 1
	Fn24481(m, c, d+40, e)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	al = 3
	goto e
bx:
	pW = m.G0
	n = pW - 224
	m.G0 = n
	d2 = n + 168
	pX = 0
	*(*uint8)(unsafe.Add(a, uint32(d2)+8)) = uint8(pX)
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d2))) = n + 177
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+220)) = b6
	pY = *(*int32)(unsafe.Add(a, uint32(n)+168))
	*(*uint8)(unsafe.Add(a, uint32(pY))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(n)+164)) = b6
	pZ = m.G0
	aV = pZ - 16
	m.G0 = aV
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(d3)+4)))
	if hZ&17 != 0 {
		d4 = b6
		goto aB
	}
	if hZ&2 != 0 {
		d4 = d3 + 6
		goto aB
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	d4 = p0
aB:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d4 + h0<<1
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p2 = Fn23012(m, n+32, 0, aV+12, p1-h0)
	a = m.M
	b = m.StepsLeft
	p3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = p3
	m.G0 = aV + 16
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	if h1&17 != 0 {
		d5 = 0
		goto aC
	}
	if h1&2 != 0 {
		d5 = n + 38
		goto aC
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	d5 = p4
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = d5
	O = n + 100
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = p5 - p6
	p7 = 8
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(p7)
	*(*int32)(unsafe.Add(a, uint32(O))) = 25677816
	b7 = *(*int32)(unsafe.Add(a, uint32(n+96)))
	if b7 == 0 {
		goto gw
	}
	h2 = -1
	h3 = base.B2i32(aW == h2)
	if h3&1|base.B2i32(aW < h2) != 0 {
		goto aD
	}
	if h3|1 != 0 {
		goto gx
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+aW<<1))))
	if p9 != 0 {
		goto aD
	}
	aX = aW
	b8 = 8
aE:
	if aX <= 1023 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aX
	h4 = b8 | -32
gz:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = b7
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(h4)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aX + 0
aF:
	m.StepsLeft = b - 1
	qd = Fn21881(m, n+168, O, n+164)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qf = Fn23022(m, O)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	qh = *(*int32)(unsafe.Add(a, uint32(n)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = qh
	m.StepsLeft = b - 1
	qi = Fn23022(m, n+32)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+164))
	if d6 == 26 {
		ip = 65811
		goto aG
	}
	if 0 < d6 {
		ip = d6
		goto aG
	}
	qk = *(*int32)(unsafe.Add(a, uint32(n)+220))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(n)+168))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ql
	wk = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = wk
	aD = d + 148
	h5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if h5 != 0 {
		goto gA
	}
gB:
	h6 = n + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	*(*uint16)(unsafe.Add(a, uint32(aD)+4)) = uint16(h7)
	m.StepsLeft = b - 1
	K = Fn21883(m, base.I32_extend16_s(h7)+1)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	if K == 0 {
		goto gC
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(aD)+4)))
	if 0 < P {
		goto gD
	}
gE:
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(P+K))) = uint8(qq)
aH:
	m.StepsLeft = b - 1
	Fn21835(m, n+168)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	m.G0 = n + 224
	goto c
bw:
	pq = m.G0
	j = pq - 224
	m.G0 = j
	dX = j + 168
	pr = 0
	*(*uint8)(unsafe.Add(a, uint32(dX)+8)) = uint8(pr)
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(dX))) = j + 177
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = b3
	ps = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*uint8)(unsafe.Add(a, uint32(ps))) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = b3
	pt = m.G0
	aS = pt - 16
	m.G0 = aS
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+4)))
	if hS&17 != 0 {
		dZ = b3
		goto aI
	}
	if hS&2 != 0 {
		dZ = dY + 6
		goto aI
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	dZ = pu
aI:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dZ + hT<<1
	pv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	pw = Fn23012(m, j+32, 0, aS+12, pv-hT)
	a = m.M
	b = m.StepsLeft
	px = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = px
	m.G0 = aS + 16
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+36)))
	if hU&17 != 0 {
		d0 = 0
		goto aJ
	}
	if hU&2 != 0 {
		d0 = j + 38
		goto aJ
	}
	py = *(*int32)(unsafe.Add(a, uint32(j)+48))
	d0 = py
aJ:
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = d0
	y = j + 100
	pz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = pz - pA
	pB = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pB)
	*(*int32)(unsafe.Add(a, uint32(y))) = 25677816
	b4 = *(*int32)(unsafe.Add(a, uint32(j+96)))
	if b4 == 0 {
		goto gF
	}
	hV = -1
	hW = base.B2i32(aT == hV)
	if hW&1|base.B2i32(aT < hV) != 0 {
		goto aK
	}
	if hW|1 != 0 {
		goto gG
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(b4+aT<<1))))
	if pD != 0 {
		goto aK
	}
	aU = aT
	b5 = 8
aL:
	if aU <= 1023 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aU
	hX = b5 | -32
gI:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b4
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aU + 0
aM:
	m.StepsLeft = b - 1
	pH = Fn21881(m, j+168, y, j+164)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pJ = Fn23022(m, y)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(j)+96))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = pL
	m.StepsLeft = b - 1
	pM = Fn23022(m, j+32)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if d1 == 26 {
		hY = 65811
		goto aN
	}
	if 0 < d1 {
		hY = d1
		goto aN
	}
	pO = *(*int32)(unsafe.Add(a, uint32(j)+220))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = pP
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 25348092
	wj = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = wj
	m.StepsLeft = b - 1
	Fn24283(m, y, j+8, j+36)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24088(m, d+16, y)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pS = Fn24090(m, y)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if 0 < pU {
		goto gJ
	}
aO:
	m.StepsLeft = b - 1
	Fn21835(m, j+168)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	m.G0 = j + 224
	goto c
bv:
	dW = d + 16
	m.StepsLeft = b - 1
	hQ = Fn24081(m, w+8, dW)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24504(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	hR = 0
	pj = *(*int32)(unsafe.Add(a, uint32(e)))
	if pj <= hR {
		goto gK
	}
gL:
	m.StepsLeft = b - 1
	po = Fn24090(m, hQ)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	al = hR
	goto e
bu:
	m.StepsLeft = b - 1
	Fn24504(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto c
by:
	oY = m.G0
	G = oY - 80
	m.G0 = G
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oZ-o0 != 3 {
		goto gM
	}
	hK = 16
	o1 = m.G0
	aR = o1 - hK
	m.G0 = aR
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dT)+4)))
	if hL&17 != 0 {
		dU = 0
		goto aP
	}
	if hL&2 != 0 {
		dU = dT + 6
		goto aP
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	dU = o2
aP:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = dU + hM<<1
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	o4 = Fn23012(m, G+hK, 0, aR+12, o3-hM)
	a = m.M
	b = m.StepsLeft
	o5 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = o5
	m.G0 = aR + 16
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(G)+20)))
	if hN&17 != 0 {
		dV = 0
		goto aQ
	}
	if hN&2 != 0 {
		dV = G + 22
		goto aQ
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dV = o6
aQ:
	hO = G + 16
	m.StepsLeft = b - 1
	o7 = Fn23022(m, hO)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dV
	m.StepsLeft = b - 1
	hP = Fn23591(m, hO, G+8, G+12)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if 0 < pb {
		goto gN
	}
	m.StepsLeft = b - 1
	pc = Fn24082(m, d+16, hP)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
gO:
	m.StepsLeft = b - 1
	pe = Fn24090(m, hP)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
gP:
	m.G0 = G + 80
	goto c
gM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto gP
gN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto gO
gK:
	m.StepsLeft = b - 1
	pk = Fn24082(m, d+28, dW)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pm = Fn24082(m, dW, hQ)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto gL
gF:
	pC = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pC)
	goto aM
gG:
	if aT != -1 {
		aU = aT
		b5 = 8
		goto aL
	}
	m.StepsLeft = b - 1
	pF = Fn23271(m, b4)
	a = m.M
	b = m.StepsLeft
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	aU = pF
	b5 = pG
	goto aL
aK:
	pE = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pE)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	goto aM
gH:
	hX = b5&31 | aU<<5
	goto gI
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = hY
	goto aO
gJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto aO
gw:
	p8 = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(p8)
	goto aF
gx:
	if aW != -1 {
		aX = aW
		b8 = 8
		goto aE
	}
	m.StepsLeft = b - 1
	qb = Fn23271(m, b7)
	a = m.M
	b = m.StepsLeft
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	aX = qb
	b8 = qc
	goto aE
aD:
	qa = 1
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(qa)
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	goto aF
gy:
	h4 = b8&31 | aX<<5
	goto gz
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = ip
	goto aH
gA:
	m.StepsLeft = b - 1
	Fn21885(m, h5)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 7
	qo = 0
	*(*uint16)(unsafe.Add(a, uint32(aD)+4)) = uint16(qo)
	goto aH
gD:
	Y = *(*int32)(unsafe.Add(a, uint32(h6)))
	if (K^Y)&3 != 0 {
		goto gQ
	}
	h8 = 0
	h9 = base.B2i32(P != h8)
	if Y&3 == h8 {
		goto gR
	}
	if P == 0 {
		goto gS
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ia)
	if ia == 0 {
		goto gT
	}
	d7 = 1
	d8 = K + d7
	b9 = P - d7
	ca = 0
	d9 = Y + d7
	if base.B2i32(d9&3 == ca)|base.B2i32(b9 == ca) == ca {
		goto gU
	}
	ah = b9
	aq = d9
	ai = d8
	aY = base.B2i32(b9 != ca)
k:
	if aY == 0 {
		eo = ai
		goto aR
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if qp == 0 {
		goto gV
	}
	if uint32(ah) < 4 {
		ci = ah
		ek = aq
		cj = ai
		goto aS
	}
	eg = ah
	cg = aq
	ch = ai
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cg)))
	ig = -2139062144
	if (16843008-eh|eh)&ig != ig {
		ij = eg
		ik = cg
		il = ch
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eh
	ei = 4
	ih = ch + ei
	ii = cg + ei
	ej = eg - ei
	if 3 < uint32(ej) {
		eg = ej
		cg = ii
		ch = ih
		goto gW
	}
	ci = ej
	ek = ii
	cj = ih
aS:
	if ci == 0 {
		eo = cj
		goto aR
	}
	ij = ci
	ik = ek
	il = cj
gX:
	el = ij
	em = ik
	ck = il
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(im)
	if im == 0 {
		goto gZ
	}
	en = 1
	in = ck + en
	io = el - en
	if io != 0 {
		el = io
		em = em + en
		ck = in
		goto gY
	}
	eo = in
aR:
	ar = 0
	aE = eo
g:
	if ar != 0 {
		goto g0
	}
g1:
	goto gE
gQ:
	ci = P
	ek = Y
	cj = K
	goto aS
gR:
	ah = P
	aq = Y
	ai = K
	aY = h9
	goto k
gS:
	ah = P
	aq = Y
	ai = K
	aY = h9
	goto k
gT:
	ar = P
	aE = K
	goto g
gU:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(ib)
	if ib == 0 {
		ar = b9
		aE = d8
		goto g
	}
	ea = 2
	eb = K + ea
	cb = P - ea
	cc = 0
	ec = Y + ea
	if base.B2i32(ec&3 == cc)|base.B2i32(cb == cc) != cc {
		ah = cb
		aq = ec
		ai = eb
		aY = base.B2i32(cb != cc)
		goto k
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(ic)
	if ic == 0 {
		ar = cb
		aE = eb
		goto g
	}
	cd = 3
	ed = K + cd
	ce = P - cd
	cf = 0
	ee = Y + cd
	if base.B2i32(ee&cd == cf)|base.B2i32(ce == cf) != cf {
		ah = ce
		aq = ee
		ai = ed
		aY = base.B2i32(ce != cf)
		goto k
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(id)
	if id == 0 {
		ar = ce
		aE = ed
		goto g
	}
	ef = 4
	ie = P - ef
	ah = ie
	aq = Y + ef
	ai = K + ef
	aY = base.B2i32(ie != 0)
	goto k
gV:
	ar = ah
	aE = ai
	goto g
gZ:
	ar = el
	aE = ck
	goto g
g0:
	base.MemoryFill(m, aE, int32(0), ar)
	goto g1
fX:
	ir = qv
	goto fY
fZ:
	qw = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	if eq&2 != 0 {
		goto g2
	}
	is = qw
g3:
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(iq<<1+is))))
	it = qx
	goto f0
g2:
	is = cl + 6
	goto g3
f1:
	er = -1
	goto f2
f3:
	iw = qC
	goto f4
f5:
	qD = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if et&2 != 0 {
		goto g4
	}
	ix = qD
g5:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<1+ix))))
	iy = qE
	goto f6
g4:
	ix = cn + 6
	goto g5
f7:
	bq = 2
	goto f8
ge:
	ex = iz - 1
	ey = co
	goto ay
ga:
	iB = qI
	goto gb
gc:
	qJ = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if ev&2 != 0 {
		goto g6
	}
	iC = qJ
g7:
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(iA<<1+iC))))
	iD = qK
	goto gd
g6:
	iC = cp + 6
	goto g7
gf:
	cs = as
	at = X
	goto A
gg:
	cs = as
	at = X
	goto A
gi:
	iI = qS
	goto gj
gk:
	qT = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if eB&2 != 0 {
		goto g8
	}
	iJ = qT
g9:
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1+iJ))))
	iK = qU
	goto gl
g8:
	iJ = cr + 6
	goto g9
gm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto aA
gn:
	aZ = eA + at
	goto gp
gq:
	a0 = aj + 20
	if uint32(at) <= 999 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = 65810
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+8)) = uint8(q0)
hb:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+28)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(q1)
	wl = *(*int64)(unsafe.Add(a, uint32(aj)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = wl
	goto aA
ha:
	iM = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+4)) = uint8(iM)
	qZ = 65535
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(qZ)
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(at)
	*(*uint8)(unsafe.Add(a, uint32(a0)+8)) = uint8(iM)
	goto hb
gr:
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+4)) = uint8(iN)
	q2 = 65535
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(q2)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(at)
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(iN)
	goto gs
gt:
	q5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = q5
	wm = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = wm
	goto az
aT:
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(iO)
	ra = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(ra)
	goto az
gu:
	q6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(q6)
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(aZ)
	goto aT
gv:
	q7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(q7)
	q8 = 65535
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(q8)
	goto aT
fR:
	ro = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(ro)
	goto au
fS:
	if a2 != -1 {
		a3 = a2
		cv = 8
		goto at
	}
	m.StepsLeft = b - 1
	rr = Fn23271(m, cu)
	a = m.M
	b = m.StepsLeft
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	a3 = rr
	cv = rs
	goto at
as:
	rq = 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(rq)
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	goto au
fT:
	iV = cv&31 | a3<<5
	goto fU
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	goto aw
hc:
	m.StepsLeft = b - 1
	Fn24513(m, d+112, iW)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	goto aw
fV:
	rC = *(*int32)(unsafe.Add(a, uint32(e)))
	if rC <= 0 {
		goto hc
	}
	goto fW
fI:
	rR = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(rR)
	goto ao
fJ:
	if a5 != -1 {
		a6 = a5
		cy = 8
		goto an
	}
	m.StepsLeft = b - 1
	rU = Fn23271(m, cx)
	a = m.M
	b = m.StepsLeft
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	a6 = rU
	cy = rV
	goto an
am:
	rT = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(rT)
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	goto ao
fK:
	i3 = cy&31 | a6<<5
	goto fL
hd:
	ab = k + 100
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if z == eO {
		goto r
	}
	m.StepsLeft = b - 1
	Fn24547(m, z)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	sh = *(*int32)(unsafe.Add(a, uint32(i6)))
	if sh != 1 {
		goto r
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+9)))
	if si != 1 {
		goto r
	}
	sj = *(*int32)(unsafe.Add(a, uint32(i5)))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+8)))
	if int32(uint32(sk)>>7) != 0 {
		goto r
	}
	sl = *(*int32)(unsafe.Add(a, uint32(ab)))
	eP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(eP)))
	sm = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = sl + sm
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+8)))
	if sn != 0 {
		goto he
	}
hf:
	m.StepsLeft = b - 1
	Fn23075(m, eP)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
r:
	m.StepsLeft = b - 1
	Fn24403(m, d+136, ab)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24404(m, ab)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(e))) = i4
	goto q
fM:
	r4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < r4 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto q
fN:
	r6 = *(*int32)(unsafe.Add(a, uint32(k)+220))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(k)+168))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r7
	wo = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = wo
	m.StepsLeft = b - 1
	Fn24544(m, z, k+8, e)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if r9 <= 0 {
		goto hg
	}
hh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto fO
hg:
	sa = *(*int32)(unsafe.Add(a, uint32(z)))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa)+8)))
	if sb&112 == 0 {
		goto hd
	}
	goto hh
fP:
	sd = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn21885(m, sd)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	goto fQ
he:
	m.StepsLeft = b - 1
	Fn21885(m, i7)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto hf
fr:
	jb = sv
	goto fs
ft:
	sw = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	if eQ&2 != 0 {
		goto hi
	}
	jc = sw
hj:
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(ja<<1+jc))))
	jd = sx
	goto fu
hi:
	jc = cz + 6
	goto hj
fA:
	cB = a7
	eT = a7 + 1
	goto ae
fw:
	jf = sB
	goto fx
fy:
	sC = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if eS&2 != 0 {
		goto hk
	}
	jg = sC
hl:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(je<<1+jg))))
	jh = sD
	goto fz
hk:
	jg = cA + 6
	goto hl
fB:
	wp = int64(*(*uint16)(unsafe.Add(a, uint32(jj)+4)))
	wq = int64(*(*uint32)(unsafe.Add(a, uint32(jj)+8)))
	*(*int64)(unsafe.Add(a, uint32(cC)+4)) = wp | (base.I64_extend_i32_u(cB<<16) | wq<<32)
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	goto fC
d:
	bw = ak
	goto p
ah:
	js = 0
	jt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if jt == js {
		bw = js
		goto p
	}
	sV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a9 = jt
	ac = sV
	cE = jn
	aF = eZ
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= aF {
		goto hn
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if jB != 0 {
		goto ho
	}
	e7 = a9
	e8 = ac
hp:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e8
	jI = 1
	if 0 <= e8 {
		ak = jI
		goto d
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	if uint32(jJ) < 64 {
		ak = jI
		goto d
	}
	fi = jJ
	goto ai
fD:
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(jn))))
	if sT == 0 {
		goto fE
	}
	goto ah
hq:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kc
	ak = kc
	goto d
l:
	goto hq
aU:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = jO
	e9 = jK
	bt = jL
	ba = jM
	bu = jN
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	jQ = jP & 63
	ad = jP
	au = e9 + 2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= 47 {
		goto hs
	}
	if uint32(ad) <= 63 {
		goto ht
	}
	if 32768 <= uint32(ad) {
		goto l
	}
	if uint32(ad) < 16448 {
		ad = jQ
		goto aV
	}
	if uint32(ad) <= 32703 {
		goto hu
	}
	kb = au + 4
hv:
	ad = jQ
	au = kb
	goto aV
hw:
	jK = cF
	jL = cG + 2
	jM = 0 - e1
	jN = jw
	jO = jv
	goto aU
hn:
	if aF != 0 {
		goto hx
	}
	e3 = a9
	e4 = ac
hy:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e4
	jz = 1
	if 0 <= e4 {
		ak = jz
		goto d
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if uint32(jA) < 64 {
		ak = jz
		goto d
	}
	fi = jA
	goto ai
hx:
	ju = -1
	if ju <= ac {
		goto hz
	}
	jv = ac
hA:
	cF = a9
	e0 = ac
	cG = cE
	e1 = 1 - aF
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if e0 < 0 {
		goto hw
	}
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if jw != sW {
		goto l
	}
	jx = 2
	e2 = 1
	jy = e1 + e2
	if jy != e2 {
		cF = cF + jx
		e0 = e0 - e2
		cG = cG + jx
		e1 = jy
		goto hB
	}
	e3 = a9 + aF<<1
	e4 = ac - aF
	goto hy
hz:
	jv = ju
	goto hA
ho:
	jC = -1
	if jC <= ac {
		goto hC
	}
	jD = ac
hD:
	cH = a9
	e5 = ac
	cI = cE + 2
	e6 = jB
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e5 < 0 {
		goto hF
	}
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if e6 != sX {
		goto l
	}
	jE = e5 - 1
	jF = 2
	jG = cH + jF
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if jH != 0 {
		cH = jG
		e5 = jE
		cI = cI + jF
		e6 = jH
		goto hE
	}
	e7 = jG
	e8 = jE
	goto hp
hC:
	jD = jC
	goto hD
hF:
	jK = cH
	jL = cI
	jM = aF
	jN = e6
	jO = jD
	goto aU
hs:
	if ad != 0 {
		goto hG
	}
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	fa = sY
	fb = au + 2
hH:
	jR = fa + 1
	if 5 <= fa {
		goto hI
	}
	jU = jR
	jV = fb
hJ:
	jW = jU + 1
	N = jV
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if s3 == bu {
		goto hL
	}
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	j3 = s7 & 32767
	if uint32(j3) < 16384 {
		bc = N + 4
		goto aW
	}
	if j3 != 32767 {
		bc = N + 6
		goto aW
	}
	bc = N + 8
aW:
	j4 = jW - 1
	if 2 < j4 {
		jW = j4
		N = bc
		goto hK
	}
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if s8 == bu {
		goto hM
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j6
	j7 = j6
hN:
	aG = j7
B:
	if aG == 0 {
		bw = 0
		goto p
	}
	if ba < 0 {
		goto hO
	}
	if ba == 0 {
		ak = aG
		goto d
	}
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	j9 = ba - 1
	ka = s9
hP:
	if aG == 2 {
		goto l
	}
	ta = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e9 = ta
	bt = bt + 2
	ba = j9
	bu = ka
	goto hr
hG:
	fa = ad
	fb = au
	goto hH
hI:
	fc = jR
	L = fb
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(uint32(fc) >> 1)
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bu < sZ {
		goto hR
	}
	ff = fc - jS
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if uint32(jT) < 64512 {
		goto hS
	}
	if jT == 65535 {
		goto hT
	}
	bb = ff
	bv = L + 6
C:
	if 5 < bb {
		fc = bb
		L = bv
		goto hQ
	}
	jU = bb
	jV = bv
	goto hJ
hR:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if uint32(cJ) < 64512 {
		fd = cJ
		fe = L + 4
		goto aX
	}
	if cJ == 65535 {
		goto hU
	}
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	fd = s2 | cJ<<16 + 67108864
	fe = L + 6
aX:
	bb = jS
	bv = fe + fd<<1
	goto C
hU:
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	fd = s0 | s1<<16
	fe = L + 8
	goto aX
hS:
	bb = ff
	bv = L + 4
	goto C
hT:
	bb = ff
	bv = L + 8
	goto C
hL:
	jX = N + 2
	cK = int32(*(*int16)(unsafe.Add(a, uint32(jX))))
	if cK < 0 {
		goto hV
	}
	jY = cK & 65535
	if uint32(cK) < 16384 {
		fg = jY
		fh = N + 4
		goto aY
	}
	if cK != 32767 {
		goto hW
	}
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	fg = s5 | s6<<16
	fh = N + 8
aY:
	jZ = 1
	j0 = fh + fg<<(uint(jZ)%32)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(j0))))
	if 64 <= uint32(j1) {
		goto hX
	}
	j2 = jZ
hY:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j0
	aG = j2
	goto B
hV:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = jX
	aG = 2
	goto B
hW:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	fg = s4 | jY<<16 - 1073741824
	fh = N + 6
	goto aY
hX:
	j2 = int32(uint32(j1)>>15) ^ 3
	goto hY
hM:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bc + 2
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+2)))
	if uint32(j5) < 64 {
		j7 = 1
		goto hN
	}
	aG = int32(uint32(j5)>>15) ^ 3
	goto B
hO:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if j8 == 0 {
		ak = aG
		goto d
	}
	j9 = ba
	ka = j8
	goto hP
ht:
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if bu != tb {
		goto l
	}
	a9 = au + 2
	ac = ad - 49
	cE = bt
	aF = ba
	goto hm
hu:
	kb = au + 2
	goto hv
fF:
	cM = fj & 32767
	if uint32(cM) < 16384 {
		bd = cM
		goto j
	}
	if cM == 32767 {
		tg = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
		th = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
		bd = tg | th<<16
		goto j
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	bd = tf | cM<<16 - 1073741824
	goto j
fG:
	bd = int32(uint32(fj)>>6) - 1
	goto j
fH:
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	bd = ti | fj<<10&33488896 - 16842752
	goto j
e3:
	ki = tr
	goto e4
e5:
	ts = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if fl&2 != 0 {
		goto hZ
	}
	kj = ts
h0:
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(kh<<1+kj))))
	kk = tt
	goto e6
hZ:
	kj = cN + 6
	goto h0
e8:
	km = tx
	goto e9
fa:
	ty = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if fm&2 != 0 {
		goto h1
	}
	kn = ty
h2:
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(kl<<1+kn))))
	ko = tz
	goto fb
h1:
	kn = cP + 6
	goto h2
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	bx = 0
	goto n
fm:
	kC = 1
	if B == kC {
		goto h3
	}
	goto o
h4:
	av = d + 40
	t7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if t7 == 9 {
		goto h5
	}
	if uint32(B-1) <= 998 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 65810
aZ:
	ub = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ub
	wF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = wH
	bx = 1
	goto n
fn:
	tX = *(*int32)(unsafe.Add(a, uint32(c)))
	tY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	tZ = Fn23039(m, tX, tY+S)
	a = m.M
	b = m.StepsLeft
	if tZ != 115 {
		goto o
	}
	kx = 1
	goto fo
fg:
	tV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tV-tW <= B+1 {
		goto h4
	}
	goto o
fc:
	kq = tF
	goto fd
fe:
	tG = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	if fo&2 != 0 {
		goto h7
	}
	kr = tG
h8:
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(kp<<1+kr))))
	ks = tH
	goto ff
h7:
	kr = cQ + 6
	goto h8
fi:
	ku = tL
	goto fj
fk:
	tM = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	if fp&2 != 0 {
		goto h9
	}
	kv = tM
ia:
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(kt<<1+kv))))
	kw = tN
	goto fl
h9:
	kv = cS + 6
	goto ia
fp:
	wu = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = wx
	goto ac
fq:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = kz
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(kz)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kx
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(t3)
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+23)))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(t4)
	t5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t5
	goto ac
h5:
	wB = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(f))) = wE
	goto aZ
h6:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = kA
	kB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(kB)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kA
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(kB)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(av)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(t8)
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+23)))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(t9)
	ua = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ua
	goto aZ
h3:
	uc = *(*int32)(unsafe.Add(a, uint32(p)))
	if uc == 9 {
		goto ib
	}
	if uint32(S-1) <= 998 {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 65810
a0:
	ug = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ug
	wM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(p))) = wO
	bx = kC
	goto n
ib:
	wI = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = wL
	goto a0
ic:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fr
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(p)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(ud)
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(p)+23)))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(ue)
	uf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = uf
	goto a0
eP:
	uo = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(uo)
	goto aa
eQ:
	if be != -1 {
		bf = be
		cU = 8
		goto Z
	}
	m.StepsLeft = b - 1
	ur = Fn23271(m, cT)
	a = m.M
	b = m.StepsLeft
	us = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	bf = ur
	cU = us
	goto Z
Y:
	uq = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(uq)
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	goto aa
eR:
	kI = cU&31 | bf<<5
	goto eS
eT:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	cV = uu & 1
	goto y
eU:
	fu = uv
	goto eV
eW:
	kN = uw
	goto eX
eY:
	kO = w + 14
	goto eZ
e0:
	kP = aw + 18
	goto e1
e2:
	cW = d + 40
	wQ = *(*int64)(unsafe.Add(a, uint32(cW)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(U))) = wT
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 1
	uF = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = uF
	wU = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = wW
	goto c
bD:
	kW = uH
	goto bE
bd:
	fD = bg
	goto K
be:
	fD = bg
	goto K
bf:
	kY = 1
	goto bg
bh:
	u1 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = u1
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = 0
	goto bi
}
